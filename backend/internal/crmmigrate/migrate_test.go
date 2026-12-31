package crmmigrate

import (
	"bytes"
	"context"
	"encoding/base64"
	"errors"
	"strings"
	"testing"
	"time"

	"cassandra/internal/crmcrypto"
	"cassandra/internal/testdb"
	"cassandra/repository"

	"github.com/jackc/pgx/v5/pgxpool"
)

func keyB64(seed byte) string {
	return base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{seed}, crmcrypto.KeySize))
}

func cipherWith(t *testing.T, spec, active string) *crmcrypto.Cipher {
	t.Helper()
	c, err := crmcrypto.ParseKeyRing(spec, active)
	if err != nil {
		t.Fatal(err)
	}
	return c
}

// seedPlaintextCRM inserta datos legacy en claro (activos, es_yo, eliminados lógicamente,
// campos vacíos y NULL) conservando fechas explícitas para comprobar que no se alteran.
func seedPlaintextCRM(t *testing.T, db *pgxpool.Pool) (userID int, fixedTime time.Time) {
	t.Helper()
	ctx := context.Background()
	fixedTime = time.Date(2025, 6, 15, 10, 30, 0, 0, time.UTC)

	if err := db.QueryRow(ctx,
		`INSERT INTO users (nombre, alias, email, password) VALUES ('Ana', 'ana', 'ana@legacy.test', 'hash') RETURNING id`,
	).Scan(&userID); err != nil {
		t.Fatal(err)
	}

	// 1. Perfil propio es_yo = true.
	var pYo, pActiva, pBorrada, pVacia int
	if err := db.QueryRow(ctx, `
		INSERT INTO persona (user_id, nombre, alias, entorno, informacion, es_yo, eliminado, fecha_creacion)
		VALUES ($1, 'Ana', 'ana', 'Personal', 'Mi espacio personal', true, false, $2) RETURNING id`,
		userID, fixedTime).Scan(&pYo); err != nil {
		t.Fatal(err)
	}
	// 2. Contacto activo completo.
	if err := db.QueryRow(ctx, `
		INSERT INTO persona (user_id, nombre, alias, entorno, informacion, es_yo, eliminado, fecha_creacion)
		VALUES ($1, 'Carla Soto', 'Carlita', 'Trabajo', 'Le gusta el té verde', false, false, $2) RETURNING id`,
		userID, fixedTime).Scan(&pActiva); err != nil {
		t.Fatal(err)
	}
	// 3. Contacto eliminado lógicamente (también debe cifrarse).
	if err := db.QueryRow(ctx, `
		INSERT INTO persona (user_id, nombre, alias, entorno, informacion, es_yo, eliminado, fecha_creacion)
		VALUES ($1, 'Diego Borrado', 'Dieguito', 'Universidad', 'Nota antigua confidencial', false, true, $2) RETURNING id`,
		userID, fixedTime).Scan(&pBorrada); err != nil {
		t.Fatal(err)
	}
	// 4. Contacto con opcionales NULL y "".
	if err := db.QueryRow(ctx, `
		INSERT INTO persona (user_id, nombre, alias, entorno, informacion, es_yo, eliminado, fecha_creacion)
		VALUES ($1, 'Elena SinOpcionales', NULL, '', NULL, false, false, $2) RETURNING id`,
		userID, fixedTime).Scan(&pVacia); err != nil {
		t.Fatal(err)
	}

	// Interacciones (activa y eliminada lógicamente).
	if _, err := db.Exec(ctx, `
		INSERT INTO interacciones (user_id, persona_id, interaccion, fecha_creacion, fecha_actualizacion, eliminado)
		VALUES
			($1, $2, 'Café con Carla en la oficina', $4, $4, false),
			($1, $3, 'Llamada histórica borrada', $4, NULL, true)`,
		userID, pActiva, pBorrada, fixedTime); err != nil {
		t.Fatal(err)
	}

	// Reflexiones (activas y eliminada lógicamente).
	if _, err := db.Exec(ctx, `
		INSERT INTO reflexiones (user_id, reflexion, tipo, fecha_creacion, fecha_actualizacion, eliminado)
		VALUES
			($1, 'Reflexión íntima activa', 'reflexion', $2, $2, false),
			($1, 'Evento importante', 'evento', $2, NULL, false),
			($1, 'Memoria borrada pero confidencial', 'memoria', $2, $2, true)`,
		userID, fixedTime); err != nil {
		t.Fatal(err)
	}

	// Empresas (activa y eliminada lógicamente).
	if _, err := db.Exec(ctx, `
		INSERT INTO empresas (user_id, nombre, fecha_creacion, fecha_actualizacion, eliminado)
		VALUES
			($1, 'Acme Legacy SpA', $2, $2, false),
			($1, 'Empresa Borrada Confidencial', $2, $2, true)`,
		userID, fixedTime); err != nil {
		t.Fatal(err)
	}

	_ = pYo
	_ = pVacia
	return userID, fixedTime
}

func TestMigrateEmpresasRegresivoYRotacion(t *testing.T) {
	db := testdb.New(t, "crmmigrate")
	ctx := context.Background()
	userID, _ := seedPlaintextCRM(t, db)
	k1 := keyB64(0x41)
	k2 := keyB64(0x42)
	c1 := cipherWith(t, "k1:"+k1, "k1")
	c12 := cipherWith(t, "k1:"+k1+",k2:"+k2, "k2")
	c2Only := cipherWith(t, "k2:"+k2, "k2")

	// --check detecta empresas en claro antes de migrar.
	repCheck, err := Run(ctx, db, c1, Options{Check: true})
	if !errors.Is(err, ErrPlaintextRemaining) {
		t.Fatalf("--check antes de migrar: err=%v, se esperaba ErrPlaintextRemaining", err)
	}
	if repCheck.Empresas.FieldsPlaintext != 2 {
		t.Fatalf("repCheck.Empresas.FieldsPlaintext = %d, se esperaba 2", repCheck.Empresas.FieldsPlaintext)
	}

	// --dry-run no modifica empresas.
	repDry, err := Run(ctx, db, c1, Options{DryRun: true, BatchSize: 1})
	if err != nil {
		t.Fatalf("--dry-run: %v", err)
	}
	if repDry.Empresas.RowsUpdated != 2 {
		t.Fatalf("repDry.Empresas.RowsUpdated = %d, se esperaba 2", repDry.Empresas.RowsUpdated)
	}

	// Migrar e idempotencia.
	rep, err := Run(ctx, db, c1, Options{BatchSize: 1})
	if err != nil {
		t.Fatalf("Run migrate: %v", err)
	}
	if rep.Empresas.RowsUpdated != 2 {
		t.Fatalf("rep.Empresas.RowsUpdated = %d, se esperaba 2", rep.Empresas.RowsUpdated)
	}
	if _, err := Run(ctx, db, c1, Options{Check: true}); err != nil {
		t.Fatalf("--check tras migrar: %v", err)
	}
	rep2, err := Run(ctx, db, c1, Options{BatchSize: 1})
	if err != nil || rep2.Empresas.RowsUpdated != 0 {
		t.Fatalf("segunda ejecución empresas = %+v, err=%v", rep2.Empresas, err)
	}

	// Rotar k1 -> k2 y leer con solo k2.
	repRot, err := Run(ctx, db, c12, Options{Rotate: true, BatchSize: 1})
	if err != nil || repRot.Empresas.FieldsRotated != 2 {
		t.Fatalf("rotación empresas = %+v, err=%v", repRot.Empresas, err)
	}
	if _, err := Run(ctx, db, c2Only, Options{Check: true}); err != nil {
		t.Fatalf("--check con solo k2 tras rotar: %v", err)
	}
	eRepo := repository.NewEmpresaRepository(db, c2Only)
	emps, err := eRepo.GetAll(ctx, userID)
	if err != nil || len(emps) != 1 || emps[0].Nombre != "Acme Legacy SpA" {
		t.Fatalf("empresas recuperadas tras rotar = %+v, err=%v", emps, err)
	}
}

func TestMigrateRegresivaIdempotenteYPreservaTodo(t *testing.T) {
	db := testdb.New(t, "crmmigrate")
	ctx := context.Background()
	userID, fixedTime := seedPlaintextCRM(t, db)
	c1 := cipherWith(t, "k1:"+keyB64(0x11), "k1")

	var eventosAntes int
	if err := db.QueryRow(ctx, `SELECT count(*) FROM eventos`).Scan(&eventosAntes); err != nil {
		t.Fatal(err)
	}

	// 1. --check detecta texto en claro antes de migrar.
	repCheck, err := Run(ctx, db, c1, Options{Check: true})
	if !errors.Is(err, ErrPlaintextRemaining) {
		t.Fatalf("--check antes de migrar: err=%v, se esperaba ErrPlaintextRemaining", err)
	}
	if repCheck.Persona.FieldsPlaintext == 0 || repCheck.Interacciones.FieldsPlaintext != 2 || repCheck.Reflexiones.FieldsPlaintext != 3 {
		t.Errorf("--check conteo inesperado: %+v", repCheck)
	}

	// 2. --dry-run no modifica nada en BD.
	repDry, err := Run(ctx, db, c1, Options{DryRun: true, BatchSize: 2})
	if err != nil {
		t.Fatalf("--dry-run: %v", err)
	}
	if repDry.Persona.RowsUpdated != 4 || repDry.Interacciones.RowsUpdated != 2 || repDry.Reflexiones.RowsUpdated != 3 {
		t.Errorf("--dry-run conteos inesperados: %+v", repDry)
	}
	var rawNombre string
	if err := db.QueryRow(ctx, `SELECT nombre FROM persona WHERE es_yo = true`).Scan(&rawNombre); err != nil {
		t.Fatal(err)
	}
	if rawNombre != "Ana" {
		t.Fatalf("--dry-run modificó la BD: nombre=%q", rawNombre)
	}

	// 3. Migración real (lotes pequeños para ejercer paginación).
	rep, err := Run(ctx, db, c1, Options{BatchSize: 2})
	if err != nil {
		t.Fatalf("Run migrate: %v", err)
	}
	if rep.Persona.RowsUpdated != 4 || rep.Interacciones.RowsUpdated != 2 || rep.Reflexiones.RowsUpdated != 3 {
		t.Errorf("migración conteos inesperados: %+v", rep)
	}

	// No debe generar eventos falsos.
	var eventosDespues int
	if err := db.QueryRow(ctx, `SELECT count(*) FROM eventos`).Scan(&eventosDespues); err != nil {
		t.Fatal(err)
	}
	if eventosDespues != eventosAntes {
		t.Errorf("la migración generó eventos: antes=%d despues=%d", eventosAntes, eventosDespues)
	}

	// 4. --check ahora pasa sin errores.
	if _, err := Run(ctx, db, c1, Options{Check: true}); err != nil {
		t.Fatalf("--check tras migrar falló: %v", err)
	}

	// 5. Repetir la migración es 100% idempotente (0 filas actualizadas, no cifra dos veces).
	rep2, err := Run(ctx, db, c1, Options{BatchSize: 2})
	if err != nil {
		t.Fatalf("segunda ejecución: %v", err)
	}
	if rep2.Persona.RowsUpdated != 0 || rep2.Interacciones.RowsUpdated != 0 || rep2.Reflexiones.RowsUpdated != 0 {
		t.Errorf("segunda ejecución modificó filas: %+v", rep2)
	}

	// 6. Verificar por SQL directo que ningún dato (incluidos eliminados) quedó en claro.
	for _, q := range []string{
		`SELECT nombre, COALESCE(alias,''), COALESCE(entorno,''), COALESCE(informacion,'') FROM persona`,
	} {
		rows, err := db.Query(ctx, q)
		if err != nil {
			t.Fatal(err)
		}
		for rows.Next() {
			var a, b, c, d string
			if err := rows.Scan(&a, &b, &c, &d); err != nil {
				t.Fatal(err)
			}
			joined := a + " " + b + " " + c + " " + d
			for _, forbidden := range []string{"Ana", "Carla", "Diego", "Elena", "Personal", "Trabajo", "Universidad", "confidencial"} {
				if strings.Contains(joined, forbidden) {
					t.Errorf("texto en claro %q encontrado en persona: %q", forbidden, joined)
				}
			}
		}
		rows.Close()
	}

	// Verificar NULL conservado en Elena y fechas conservadas en interacciones/reflexiones.
	var aliasNil, infoNil *string
	var entornoEmpty string
	if err := db.QueryRow(ctx, `SELECT alias, entorno, informacion FROM persona WHERE es_yo = false AND eliminado = false ORDER BY id DESC LIMIT 1`).
		Scan(&aliasNil, &entornoEmpty, &infoNil); err != nil {
		t.Fatal(err)
	}
	if aliasNil != nil || infoNil != nil || entornoEmpty != "" {
		t.Errorf("opcionales alterados: alias=%v entorno=%q info=%v", aliasNil, entornoEmpty, infoNil)
	}

	var fechaAct time.Time
	if err := db.QueryRow(ctx, `SELECT fecha_actualizacion FROM interacciones WHERE eliminado = false LIMIT 1`).Scan(&fechaAct); err != nil {
		t.Fatal(err)
	}
	if !fechaAct.Equal(fixedTime) {
		t.Errorf("fecha_actualizacion alterada: got=%v want=%v", fechaAct, fixedTime)
	}

	// 7. Verificar recuperación íntegra por repositorios (activos) y descifrado directo de eliminados.
	pRepo := repository.NewPersonaRepository(db, c1)
	personas, err := pRepo.GetAll(ctx, userID)
	if err != nil {
		t.Fatalf("PersonaRepository.GetAll: %v", err)
	}
	if len(personas) != 3 {
		t.Fatalf("personas activas = %d, se esperaban 3", len(personas))
	}
	if !personas[0].EsYo || personas[0].Nombre != "Ana" || personas[0].Entorno != "Personal" {
		t.Errorf("perfil propio recuperado incorrecto: %+v", personas[0])
	}

	iRepo := repository.NewInteraccionesRepository(db, c1)
	interacciones, err := iRepo.GetAll(ctx, userID)
	if err != nil || len(interacciones) != 1 || interacciones[0].Interaccion != "Café con Carla en la oficina" {
		t.Fatalf("interacciones recuperadas = %+v, err=%v", interacciones, err)
	}

	rRepo := repository.NewReflexionesRepository(db, c1)
	reflexiones, err := rRepo.GetAll(ctx, userID, "")
	if err != nil || len(reflexiones) != 2 {
		t.Fatalf("reflexiones recuperadas = %+v, err=%v", reflexiones, err)
	}

	// Registro eliminado lógicamente también es descifrable con integridad exacta.
	var encBorrada string
	if err := db.QueryRow(ctx, `SELECT reflexion FROM reflexiones WHERE eliminado = true LIMIT 1`).Scan(&encBorrada); err != nil {
		t.Fatal(err)
	}
	plainBorrada, err := c1.Decrypt(crmcrypto.FieldContext("reflexiones", "reflexion", userID), encBorrada)
	if err != nil || plainBorrada != "Memoria borrada pero confidencial" {
		t.Errorf("reflexión eliminada tras migrar = (%q, %v)", plainBorrada, err)
	}
}

func TestMigrateReanudableTrasInterrupcion(t *testing.T) {
	db := testdb.New(t, "crmmigrate")
	ctx := context.Background()
	userID, _ := seedPlaintextCRM(t, db)
	c1 := cipherWith(t, "k1:"+keyB64(0x21), "k1")

	errBoom := errors.New("interrupción simulada")
	batches := 0
	rep1, err := Run(ctx, db, c1, Options{
		BatchSize: 1,
		OnBatchProcessed: func(table string, lastID int) error {
			batches++
			if batches == 2 {
				return errBoom
			}
			return nil
		},
	})
	if !errors.Is(err, errBoom) {
		t.Fatalf("se esperaba errBoom, got: %v", err)
	}
	if rep1.Persona.RowsUpdated != 2 {
		t.Fatalf("se esperaban 2 personas migradas antes de la interrupción, hay %d", rep1.Persona.RowsUpdated)
	}

	// Reanudar: solo actualiza las 2 personas pendientes + interacciones + reflexiones.
	rep2, err := Run(ctx, db, c1, Options{BatchSize: 2})
	if err != nil {
		t.Fatalf("reanudación falló: %v", err)
	}
	if rep2.Persona.RowsUpdated != 2 || rep2.Interacciones.RowsUpdated != 2 || rep2.Reflexiones.RowsUpdated != 3 {
		t.Errorf("reanudación conteos inesperados: %+v", rep2)
	}

	if _, err := Run(ctx, db, c1, Options{Check: true}); err != nil {
		t.Fatalf("--check tras reanudar falló: %v", err)
	}

	personas, err := repository.NewPersonaRepository(db, c1).GetAll(ctx, userID)
	if err != nil || len(personas) != 3 {
		t.Fatalf("GetAll tras reanudar = %d, err=%v", len(personas), err)
	}
}

func TestRotateKeysYRetiroDeLlaveAnterior(t *testing.T) {
	db := testdb.New(t, "crmmigrate")
	ctx := context.Background()
	userID, _ := seedPlaintextCRM(t, db)

	k1 := keyB64(0x31)
	k2 := keyB64(0x32)
	c1 := cipherWith(t, "k1:"+k1, "k1")
	c12 := cipherWith(t, "k1:"+k1+",k2:"+k2, "k2")
	c2Only := cipherWith(t, "k2:"+k2, "k2")

	// Migrar primero con k1.
	if _, err := Run(ctx, db, c1, Options{}); err != nil {
		t.Fatalf("migración inicial k1: %v", err)
	}

	// Con solo k2 todavía falla porque los registros están con k1.
	if _, err := Run(ctx, db, c2Only, Options{Check: true}); !errors.Is(err, crmcrypto.ErrUnknownKey) {
		t.Fatalf("--check con solo k2 antes de rotar: err=%v, se esperaba ErrUnknownKey", err)
	}

	// Rotar de k1 -> k2 con ambas llaves cargadas.
	repRot, err := Run(ctx, db, c12, Options{Rotate: true, BatchSize: 2})
	if err != nil {
		t.Fatalf("rotación k1->k2: %v", err)
	}
	if repRot.Persona.FieldsRotated == 0 || repRot.Interacciones.FieldsRotated != 2 || repRot.Reflexiones.FieldsRotated != 3 {
		t.Errorf("rotación conteos inesperados: %+v", repRot)
	}

	// Repetir rotación es no-op (todo ya está en k2).
	repRot2, err := Run(ctx, db, c12, Options{Rotate: true})
	if err != nil {
		t.Fatalf("segunda rotación: %v", err)
	}
	if repRot2.Persona.FieldsRotated != 0 || repRot2.Interacciones.FieldsRotated != 0 || repRot2.Reflexiones.FieldsRotated != 0 {
		t.Errorf("segunda rotación modificó filas: %+v", repRot2)
	}

	// Ahora con SOLO k2 todo se lee y --check pasa (incluyendo eliminados).
	if _, err := Run(ctx, db, c2Only, Options{Check: true}); err != nil {
		t.Fatalf("--check con solo k2 tras rotar falló: %v", err)
	}
	personas, err := repository.NewPersonaRepository(db, c2Only).GetAll(ctx, userID)
	if err != nil || len(personas) != 3 || personas[0].Nombre != "Ana" {
		t.Fatalf("lectura con solo k2 falló: personas=%+v err=%v", personas, err)
	}
}
