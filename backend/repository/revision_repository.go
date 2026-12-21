package repository

import (
	"context"
	"encoding/json"
	"log"
	"time"

	"cassandra/models"

	"github.com/jackc/pgx/v5/pgxpool"
)

// RevisionRepository guarda las revisiones semanales y lo que necesitan: las tareas
// estancadas, el pulso sistémico y las preferencias del usuario.
type RevisionRepository struct {
	db  *pgxpool.Pool
	cal *CalendarioRepository
}

func NewRevisionRepository(db *pgxpool.Pool, cal *CalendarioRepository) *RevisionRepository {
	return &RevisionRepository{db: db, cal: cal}
}

// Estancadas devuelve las tareas abiertas que no cambian hace al menos `dias` días, de
// proyectos activos (no Idea, Pausado, Mantenimiento, Legacy, Completado ni Cancelado:
// esos están quietos a propósito). Las más antiguas primero.
func (r *RevisionRepository) Estancadas(ctx context.Context, userID, dias int) ([]models.TareaEstancada, error) {
	rows, err := r.db.Query(ctx, `
		SELECT t.id, t.nombre, COALESCE(t.estado, ''), t.prioridad, t.proyecto_id, p.nombre, t.tarea_padre_id,
		       t.fecha_actualizacion, floor(extract(epoch FROM now() - t.fecha_actualizacion) / 86400)::int
		FROM tareas_proyectos t
		JOIN proyectos p ON p.id = t.proyecto_id AND p.user_id = t.user_id
		WHERE t.user_id = $1 AND t.eliminado = false AND p.eliminado = false
		  AND t.estado NOT IN ('Terminado', 'Completado')
		  AND p.estado NOT IN ('Idea', 'Pausado', 'Mantenimiento', 'Legacy', 'Completado', 'Cancelado')
		  AND t.fecha_actualizacion < now() - make_interval(days => $2)
		ORDER BY t.fecha_actualizacion ASC, t.id ASC`, userID, dias)
	if err != nil {
		log.Printf("[REPO:Revision.Estancadas] Error en SQL: %v | user_id=%d", err, userID)
		return nil, err
	}
	defer rows.Close()
	tareas := []models.TareaEstancada{}
	for rows.Next() {
		var t models.TareaEstancada
		if err := rows.Scan(&t.ID, &t.Nombre, &t.Estado, &t.Prioridad, &t.ProyectoID, &t.ProyectoNombre,
			&t.TareaPadreID, &t.FechaActualizacion, &t.DiasSinCambios); err != nil {
			return nil, err
		}
		tareas = append(tareas, t)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if len(tareas) == 0 {
		return tareas, nil
	}

	// Calcular reincidencia consecutiva desde revisiones recientes (tareas_siguen_ids en resumen).
	revRows, err := r.db.Query(ctx, `
		SELECT fecha_creacion, resumen
		FROM revisiones
		WHERE user_id = $1 AND eliminado = false
		ORDER BY fecha_creacion DESC, id DESC
		LIMIT 50`, userID)
	if err != nil {
		log.Printf("[REPO:Revision.Estancadas] Error leyendo revisiones para reincidencia: %v | user_id=%d", err, userID)
		return nil, err
	}
	defer revRows.Close()

	type revSigue struct {
		fecha time.Time
		ids   map[int]struct{}
	}
	var revs []revSigue
	for revRows.Next() {
		var fecha time.Time
		var raw json.RawMessage
		if err := revRows.Scan(&fecha, &raw); err != nil {
			return nil, err
		}
		var parsed struct {
			TareasSiguenIDs []int `json:"tareas_siguen_ids"`
		}
		set := map[int]struct{}{}
		if len(raw) > 0 && json.Unmarshal(raw, &parsed) == nil {
			for _, id := range parsed.TareasSiguenIDs {
				set[id] = struct{}{}
			}
		}
		revs = append(revs, revSigue{fecha: fecha, ids: set})
	}
	if err := revRows.Err(); err != nil {
		return nil, err
	}

	for i := range tareas {
		count := 0
		for _, rev := range revs {
			if !rev.fecha.After(tareas[i].FechaActualizacion) {
				break
			}
			if _, ok := rev.ids[tareas[i].ID]; ok {
				count++
			} else {
				break
			}
		}
		tareas[i].RevisionesSinAvance = count
	}
	return tareas, nil
}

// Pulso calcula el estado sistémico para /revision: flujo semanal vs stock, WIP y edad,
// capacidad próximos 14 días y esfuerzo real por proyecto activo en la semana actual.
func (r *RevisionRepository) Pulso(ctx context.Context, userID, semanas int, ahora time.Time) (*models.PulsoRevision, error) {
	out := &models.PulsoRevision{
		FlujoSemanal:      make([]models.FlujoSemana, 0, semanas),
		WIP:               models.PulsoWIP{MasAntiguas: []models.TareaWIPAntigua{}},
		EsfuerzoProyectos: []models.EsfuerzoProyectoSem{},
	}

	// 1. Flujo semanal (lunes a domingo) en orden cronológico
	weekday := (int(ahora.Weekday()) + 6) % 7 // lunes = 0 … domingo = 6
	lunesActual := time.Date(ahora.Year(), ahora.Month(), ahora.Day()-weekday, 0, 0, 0, 0, ahora.Location())
	domingoActual := lunesActual.AddDate(0, 0, 6)
	finSemanaActual := lunesActual.AddDate(0, 0, 7)

	type rangoSem struct {
		ini time.Time
		fin time.Time
	}
	rangos := make([]rangoSem, 0, semanas)
	for i := semanas - 1; i >= 0; i-- {
		ini := lunesActual.AddDate(0, 0, -7*i)
		fin := ini.AddDate(0, 0, 7)
		rangos = append(rangos, rangoSem{ini: ini, fin: fin})
		out.FlujoSemanal = append(out.FlujoSemanal, models.FlujoSemana{
			Desde: ini.Format("2006-01-02"),
			Hasta: ini.AddDate(0, 0, 6).Format("2006-01-02"),
		})
	}

	rows, err := r.db.Query(ctx, `
		SELECT t.fecha_creacion, t.fecha_terminado, COALESCE(t.estado, '')
		FROM tareas_proyectos t
		JOIN proyectos p ON p.id = t.proyecto_id AND p.user_id = t.user_id
		WHERE t.user_id = $1 AND t.eliminado = false AND p.eliminado = false`, userID)
	if err != nil {
		log.Printf("[REPO:Revision.Pulso] Error en SQL flujo: %v | user_id=%d", err, userID)
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var creada time.Time
		var terminada *time.Time
		var estado string
		if err := rows.Scan(&creada, &terminada, &estado); err != nil {
			return nil, err
		}
		if estado == "En Curso" {
			out.WIP.EnCurso++
		}
		for i, rg := range rangos {
			if !creada.Before(rg.ini) && creada.Before(rg.fin) {
				out.FlujoSemanal[i].Creadas++
			}
			if terminada != nil && !terminada.Before(rg.ini) && terminada.Before(rg.fin) {
				out.FlujoSemanal[i].Terminadas++
			}
			if creada.Before(rg.fin) {
				if terminada != nil {
					if !terminada.Before(rg.fin) {
						out.FlujoSemanal[i].StockAbierto++
					}
				} else if estado != "Terminado" && estado != "Completado" {
					out.FlujoSemanal[i].StockAbierto++
				}
			}
		}
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	// 2. WIP: límite del usuario y top 5 tareas En Curso más antiguas
	if err := r.db.QueryRow(ctx, `SELECT limite_en_curso FROM users WHERE id = $1 AND eliminado = false`, userID).
		Scan(&out.WIP.LimiteEnCurso); err != nil {
		out.WIP.LimiteEnCurso = 5
	}

	wipRows, err := r.db.Query(ctx, `
		WITH ult_en_curso AS (
			SELECT e.entidad_id AS tarea_id, MAX(e.ocurrido_en) AS desde
			FROM eventos e
			WHERE e.user_id = $1 AND e.entidad = 'tarea'
			  AND e.cambios->'estado'->>'despues' = 'En Curso'
			GROUP BY e.entidad_id
		)
		SELECT t.id, t.nombre, t.proyecto_id, p.nombre, t.prioridad,
		       COALESCE(u.desde, t.fecha_actualizacion, t.fecha_creacion) AS desde
		FROM tareas_proyectos t
		JOIN proyectos p ON p.id = t.proyecto_id AND p.user_id = t.user_id
		LEFT JOIN ult_en_curso u ON u.tarea_id = t.id
		WHERE t.user_id = $1 AND t.eliminado = false AND p.eliminado = false
		  AND t.estado = 'En Curso'
		ORDER BY desde ASC, t.id ASC
		LIMIT 5`, userID)
	if err != nil {
		log.Printf("[REPO:Revision.Pulso] Error en SQL WIP: %v | user_id=%d", err, userID)
		return nil, err
	}
	defer wipRows.Close()

	for wipRows.Next() {
		var item models.TareaWIPAntigua
		var desde time.Time
		if err := wipRows.Scan(&item.ID, &item.Nombre, &item.ProyectoID, &item.ProyectoNombre, &item.Prioridad, &desde); err != nil {
			return nil, err
		}
		dias := int(ahora.Sub(desde).Hours() / 24)
		if dias < 0 {
			dias = 0
		}
		item.DiasEnCurso = dias
		out.WIP.MasAntiguas = append(out.WIP.MasAntiguas, item)
	}
	if err := wipRows.Err(); err != nil {
		return nil, err
	}

	// 3. Capacidad próximos 14 días (reusando CalendarioRepository.Disponibilidad)
	hoy := time.Date(ahora.Year(), ahora.Month(), ahora.Day(), 0, 0, 0, 0, ahora.Location())
	hasta14 := hoy.AddDate(0, 0, 13)
	disp, err := r.cal.Disponibilidad(ctx, userID, hoy, hasta14, ahora, nil, nil)
	if err != nil {
		return nil, err
	}
	out.Capacidad14d.MinutosLibres = disp.MinutosLibres

	limite14 := hoy.AddDate(0, 0, 14)
	if err := r.db.QueryRow(ctx, `
		WITH relevantes AS (
			SELECT t.id, t.estimacion_min
			FROM tareas_proyectos t
			JOIN proyectos p ON p.id = t.proyecto_id AND p.user_id = t.user_id
			WHERE t.user_id = $1 AND t.eliminado = false AND p.eliminado = false
			  AND COALESCE(t.estado, '') NOT IN ('Terminado', 'Completado')
			  AND p.estado NOT IN ('Idea', 'Pausado', 'Mantenimiento', 'Legacy', 'Completado', 'Cancelado')
			  AND (t.estado = 'En Curso' OR (t.fecha_limite IS NOT NULL AND t.fecha_limite::date <= $3::date))
		),
		planificados AS (
			SELECT b.tarea_id,
			       COALESCE(SUM(extract(epoch FROM (b.hora_fin - b.hora_inicio)) / 60)::int, 0) AS mins
			FROM calendario_bloques b
			WHERE b.user_id = $1 AND NOT b.liberado AND b.fecha >= $2::date
			GROUP BY b.tarea_id
		)
		SELECT COALESCE(SUM(GREATEST(0, COALESCE(r.estimacion_min, 0) - COALESCE(pl.mins, 0))), 0)::int,
		       COUNT(*) FILTER (WHERE r.estimacion_min IS NULL)::int
		FROM relevantes r
		LEFT JOIN planificados pl ON pl.tarea_id = r.id`, userID, hoy, limite14).
		Scan(&out.Capacidad14d.MinutosEstimadosPendientes, &out.Capacidad14d.TareasSinEstimacion); err != nil {
		return nil, err
	}

	// 4. Esfuerzo real por proyecto activo en la semana actual
	esfRows, err := r.db.Query(ctx, `
		WITH terminadas_sem AS (
			SELECT proyecto_id, COUNT(*)::int AS cant
			FROM tareas_proyectos
			WHERE user_id = $1 AND eliminado = false
			  AND fecha_terminado >= $2 AND fecha_terminado < $3
			GROUP BY proyecto_id
		),
		bloques_sem AS (
			SELECT t.proyecto_id,
			       COALESCE(SUM(extract(epoch FROM (b.hora_fin - b.hora_inicio)) / 60)::int, 0) AS mins
			FROM calendario_bloques b
			JOIN tareas_proyectos t ON t.id = b.tarea_id AND t.user_id = b.user_id AND t.eliminado = false
			WHERE b.user_id = $1 AND b.fecha BETWEEN $4::date AND $5::date
			GROUP BY t.proyecto_id
		)
		SELECT p.id, p.nombre, p.prioridad,
		       COALESCE(ts.cant, 0)::int,
		       COALESCE(bs.mins, 0)::int
		FROM proyectos p
		LEFT JOIN terminadas_sem ts ON ts.proyecto_id = p.id
		LEFT JOIN bloques_sem bs ON bs.proyecto_id = p.id
		WHERE p.user_id = $1 AND p.eliminado = false
		  AND p.estado NOT IN ('Idea', 'Pausado', 'Mantenimiento', 'Legacy', 'Completado', 'Cancelado')
		ORDER BY p.id ASC`, userID, lunesActual, finSemanaActual, lunesActual, domingoActual)
	if err != nil {
		log.Printf("[REPO:Revision.Pulso] Error en SQL esfuerzo_proyectos: %v | user_id=%d", err, userID)
		return nil, err
	}
	defer esfRows.Close()

	for esfRows.Next() {
		var ep models.EsfuerzoProyectoSem
		if err := esfRows.Scan(&ep.ProyectoID, &ep.Nombre, &ep.Prioridad, &ep.TerminadasSemana, &ep.MinutosBloquesSemana); err != nil {
			return nil, err
		}
		out.EsfuerzoProyectos = append(out.EsfuerzoProyectos, ep)
	}
	if err := esfRows.Err(); err != nil {
		return nil, err
	}

	return out, nil
}

func (r *RevisionRepository) Create(ctx context.Context, userID int, req *models.RevisionRequest) (*models.Revision, error) {
	var rev models.Revision
	err := r.db.QueryRow(ctx, `
		INSERT INTO revisiones (user_id, nota, resumen) VALUES ($1, $2, $3)
		RETURNING id, nota, resumen, fecha_creacion`, userID, req.Nota, req.Resumen).
		Scan(&rev.ID, &rev.Nota, &rev.Resumen, &rev.FechaCreacion)
	if err != nil {
		log.Printf("[REPO:Revision.Create] Error en SQL: %v | user_id=%d", err, userID)
		return nil, err
	}
	return &rev, nil
}

// List devuelve las últimas revisiones, la más reciente primero.
func (r *RevisionRepository) List(ctx context.Context, userID, limit int) ([]models.Revision, error) {
	rows, err := r.db.Query(ctx, `
		SELECT id, nota, resumen, fecha_creacion FROM revisiones
		WHERE user_id = $1 AND eliminado = false
		ORDER BY fecha_creacion DESC, id DESC LIMIT $2`, userID, limit)
	if err != nil {
		log.Printf("[REPO:Revision.List] Error en SQL: %v | user_id=%d", err, userID)
		return nil, err
	}
	defer rows.Close()
	revs := []models.Revision{}
	for rows.Next() {
		var rev models.Revision
		if err := rows.Scan(&rev.ID, &rev.Nota, &rev.Resumen, &rev.FechaCreacion); err != nil {
			return nil, err
		}
		revs = append(revs, rev)
	}
	return revs, rows.Err()
}

func (r *RevisionRepository) Preferencias(ctx context.Context, userID int) (*models.Preferencias, error) {
	var p models.Preferencias
	err := r.db.QueryRow(ctx, `SELECT dia_revision, limite_en_curso, calendario_ocultar_deadlines FROM users WHERE id = $1 AND eliminado = false`, userID).
		Scan(&p.DiaRevision, &p.LimiteEnCurso, &p.OcultarDeadlines)
	if err != nil {
		return nil, err
	}
	return &p, nil
}

func (r *RevisionRepository) UpdatePreferencias(ctx context.Context, userID int, req *models.PreferenciasUpdate) (*models.Preferencias, error) {
	var p models.Preferencias
	err := r.db.QueryRow(ctx, `
		UPDATE users SET dia_revision = COALESCE($1, dia_revision), limite_en_curso = COALESCE($2, limite_en_curso),
			calendario_ocultar_deadlines = COALESCE($4, calendario_ocultar_deadlines)
		WHERE id = $3 AND eliminado = false
		RETURNING dia_revision, limite_en_curso, calendario_ocultar_deadlines`, req.DiaRevision, req.LimiteEnCurso, userID, req.OcultarDeadlines).
		Scan(&p.DiaRevision, &p.LimiteEnCurso, &p.OcultarDeadlines)
	if err != nil {
		log.Printf("[REPO:Revision.UpdatePreferencias] Error en SQL: %v | user_id=%d", err, userID)
		return nil, err
	}
	return &p, nil
}
