package repository

import (
	"bytes"
	"context"
	"log"
	"strings"
	"testing"
	"time"

	"cassandra/internal/testdb"
	"cassandra/models"

	"github.com/jackc/pgx/v5/pgxpool"
)

// seedProyecto crea un usuario y un proyecto y devuelve sus ids.
func seedProyecto(t *testing.T, db *pgxpool.Pool) (userID, proyectoID int) {
	t.Helper()
	ctx := context.Background()
	if err := db.QueryRow(ctx,
		`INSERT INTO users (nombre, email, password) VALUES ('Test', 'tareas@cassandra.test', 'x') RETURNING id`,
	).Scan(&userID); err != nil {
		t.Fatal(err)
	}
	if err := db.QueryRow(ctx,
		`INSERT INTO proyectos (user_id, nombre, por_que, para_que, criterio_finalizacion, prioridad)
		 VALUES ($1, 'Proyecto', 'p', 'p', 'c', 'Media') RETURNING id`, userID,
	).Scan(&proyectoID); err != nil {
		t.Fatal(err)
	}
	return userID, proyectoID
}

func TestTareasCreateUsesAbiertoWhenEstadoIsMissing(t *testing.T) {
	db := testdb.New(t, "repository")
	userID, proyectoID := seedProyecto(t, db)
	repo := NewTareasRepository(db)
	vacio := ""

	for name, estado := range map[string]*string{"estado nil": nil, "estado vacío": &vacio} {
		t.Run(name, func(t *testing.T) {
			tarea, err := repo.Create(context.Background(), &models.TareaRequest{
				Nombre: "Tarea " + name, UserID: userID, ProjectID: proyectoID, Estado: estado,
			})
			if err != nil {
				t.Fatal(err)
			}
			if tarea.Estado == nil || *tarea.Estado != "Abierto" {
				t.Errorf("estado = %v, se esperaba \"Abierto\"", tarea.Estado)
			}
		})
	}

	t.Run("respeta un estado explícito", func(t *testing.T) {
		enCurso := "En Curso"
		tarea, err := repo.Create(context.Background(), &models.TareaRequest{
			Nombre: "Explícita", UserID: userID, ProjectID: proyectoID, Estado: &enCurso,
		})
		if err != nil {
			t.Fatal(err)
		}
		if *tarea.Estado != "En Curso" {
			t.Errorf("estado = %q", *tarea.Estado)
		}
	})
}

func TestTareasGetByIDLogsUnreadableSubtasks(t *testing.T) {
	db := testdb.New(t, "repository")
	userID, proyectoID := seedProyecto(t, db)
	repo := NewTareasRepository(db)
	ctx := context.Background()

	padre, err := repo.Create(ctx, &models.TareaRequest{Nombre: "Padre", UserID: userID, ProjectID: proyectoID})
	if err != nil {
		t.Fatal(err)
	}
	for _, nombre := range []string{"Sana", "Rota"} {
		if _, err := repo.Create(ctx, &models.TareaRequest{
			Nombre: nombre, UserID: userID, ProjectID: proyectoID, TareaPadreID: &padre.ID,
		}); err != nil {
			t.Fatal(err)
		}
	}
	// Dato editado a mano: fecha_creacion NULL no se puede leer en un time.Time.
	if _, err := db.Exec(ctx, `UPDATE tareas_proyectos SET fecha_creacion = NULL WHERE nombre = 'Rota'`); err != nil {
		t.Fatal(err)
	}

	var logs bytes.Buffer
	prev := log.Writer()
	log.SetOutput(&logs)
	t.Cleanup(func() { log.SetOutput(prev) })

	tarea, err := repo.GetByID(ctx, padre.ID, userID)
	if err != nil {
		t.Fatal(err)
	}
	if len(tarea.Subtareas) != 1 || tarea.Subtareas[0].Nombre != "Sana" {
		t.Errorf("subtareas = %+v, se esperaba solo \"Sana\"", tarea.Subtareas)
	}
	if !strings.Contains(logs.String(), "Error al leer subtarea") {
		t.Errorf("se esperaba un log de la subtarea omitida; logs:\n%s", logs.String())
	}
}

func TestBuildTareaHierarchy(t *testing.T) {
	padreID := 1
	padreInexistente := 999
	todas := []models.TareaResponse{
		{ID: 3, Nombre: "Huerfana", TareaPadreID: &padreInexistente},
		{ID: 2, Nombre: "Hija", TareaPadreID: &padreID},
		{ID: 1, Nombre: "Padre"},
	}

	got := buildTareaHierarchy(todas)
	if len(got) != 2 {
		t.Fatalf("len(principales) = %d, se esperaban 2 (%+v)", len(got), got)
	}
	if got[0].ID != 3 || len(got[0].Subtareas) != 0 {
		t.Errorf("primera principal = %+v, se esperaba Huerfana sin subtareas", got[0])
	}
	if got[1].ID != 1 || len(got[1].Subtareas) != 1 || got[1].Subtareas[0].ID != 2 {
		t.Errorf("segunda principal = %+v, se esperaba Padre con subtarea 2", got[1])
	}
}

func TestTareasGetAllFiltersByEstado(t *testing.T) {
	db := testdb.New(t, "repository")
	userID, proyectoID := seedProyecto(t, db)
	repo := NewTareasRepository(db)
	ctx := context.Background()

	enCurso := "En Curso"
	if _, err := repo.Create(ctx, &models.TareaRequest{
		Nombre: "Abierta", UserID: userID, ProjectID: proyectoID,
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := repo.Create(ctx, &models.TareaRequest{
		Nombre: "Activa", UserID: userID, ProjectID: proyectoID, Estado: &enCurso,
	}); err != nil {
		t.Fatal(err)
	}

	todas, err := repo.GetAll(ctx, userID, "")
	if err != nil {
		t.Fatal(err)
	}
	if len(todas) != 2 {
		t.Fatalf("GetAll sin filtro = %d tareas, se esperaban 2", len(todas))
	}
	if todas[0].ProyectoNombre == nil || *todas[0].ProyectoNombre != "Proyecto" {
		t.Errorf("ProyectoNombre = %v, se esperaba \"Proyecto\"", todas[0].ProyectoNombre)
	}

	filtradas, err := repo.GetAll(ctx, userID, "en curso")
	if err != nil {
		t.Fatal(err)
	}
	if len(filtradas) != 1 || filtradas[0].Nombre != "Activa" {
		t.Errorf("GetAll filtrado = %+v, se esperaba solo \"Activa\"", filtradas)
	}
}

func TestTareasUpdateFieldsClearFlagsAndSubtasks(t *testing.T) {
	db := testdb.New(t, "repository")
	userID, proyectoID := seedProyecto(t, db)
	repo := NewTareasRepository(db)
	ctx := context.Background()

	inicio := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	limite := time.Date(2026, 12, 10, 0, 0, 0, 0, time.UTC)
	est, realMin := 60, 45
	padre, err := repo.Create(ctx, &models.TareaRequest{
		Nombre:        "Padre",
		UserID:        userID,
		ProjectID:     proyectoID,
		FechaInicio:   &inicio,
		FechaLimite:   &limite,
		EstimacionMin: &est,
		TiempoRealMin: &realMin,
	})
	if err != nil {
		t.Fatal(err)
	}
	hija, err := repo.Create(ctx, &models.TareaRequest{
		Nombre: "Hija", UserID: userID, ProjectID: proyectoID, TareaPadreID: &padre.ID,
	})
	if err != nil {
		t.Fatal(err)
	}

	clearTrue := true
	terminado := "Terminado"
	upd, err := repo.Update(ctx, padre.ID, userID, &models.TareaUpdateRequest{
		Estado:           &terminado,
		ClearFechaInicio: &clearTrue,
		ClearFechaLimite: &clearTrue,
		ClearEstimacion:  &clearTrue,
		ClearTiempoReal:  &clearTrue,
	})
	if err != nil {
		t.Fatal(err)
	}
	if upd.FechaInicio != nil || upd.FechaLimite != nil || upd.EstimacionMin != nil || upd.TiempoRealMin != nil {
		t.Errorf("los campos limpiados deberían ser nil: %+v", upd)
	}
	if upd.FechaTerminado == nil {
		t.Errorf("fecha_terminado debería haberse fijado al completar")
	}

	hijaReload, err := repo.GetByID(ctx, hija.ID, userID)
	if err != nil {
		t.Fatal(err)
	}
	if hijaReload.Estado == nil || *hijaReload.Estado != "Terminado" {
		t.Errorf("subtarea no se completó en cascada: %+v", hijaReload.Estado)
	}

	abierto := "Abierto"
	reabierta, err := repo.Update(ctx, padre.ID, userID, &models.TareaUpdateRequest{Estado: &abierto})
	if err != nil {
		t.Fatal(err)
	}
	if reabierta.FechaTerminado != nil {
		t.Errorf("fecha_terminado debería limpiarse al reabrir")
	}
	hijaDespues, err := repo.GetByID(ctx, hija.ID, userID)
	if err != nil {
		t.Fatal(err)
	}
	if hijaDespues.Estado == nil || *hijaDespues.Estado != "Terminado" {
		t.Errorf("reabrir el padre no debería reabrir la subtarea: %+v", hijaDespues.Estado)
	}
}
