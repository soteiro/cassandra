package database_test

import (
	"context"
	"io/fs"
	"strings"
	"testing"

	"cassandra/database"
	"cassandra/internal/testdb"

	"github.com/jackc/pgx/v5"
)

func TestCRMEncryptionMigrationSanitizesEventsAndWidensPersonaColumns(t *testing.T) {
	url := testdb.NewEmpty(t, "crm_encryption_migration")
	if err := database.RunMigrationsFrom(url, hasta(t, 38), "migrations"); err != nil {
		t.Fatalf("migraciones hasta 38: %v", err)
	}

	ctx := context.Background()
	conn, err := pgx.Connect(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close(ctx)

	var userID, personaID int
	if err := conn.QueryRow(ctx,
		`INSERT INTO users (nombre, email, password) VALUES ('Ana', 'mig39@cassandra.test', 'hash') RETURNING id`,
	).Scan(&userID); err != nil {
		t.Fatal(err)
	}
	if err := conn.QueryRow(ctx, `
		INSERT INTO persona (user_id, nombre, alias, entorno, informacion, es_yo)
		VALUES ($1, 'NombreMuySecreto', 'AliasMuySecreto', 'EntornoSecreto', 'InfoSecreta', false)
		RETURNING id`, userID).Scan(&personaID); err != nil {
		t.Fatal(err)
	}
	if _, err := conn.Exec(ctx, `
		UPDATE persona
		SET nombre = 'NombreActualizadoSecreto', entorno = 'EntornoNuevoSecreto'
		WHERE id = $1`, personaID); err != nil {
		t.Fatal(err)
	}

	// Antes de 000039, el trigger v24 copiaba nombre/alias/entorno en claro a eventos.cambios.
	var rawBefore string
	if err := conn.QueryRow(ctx, `
		SELECT string_agg(cambios::text, ' ')
		FROM eventos WHERE entidad = 'persona' AND entidad_id = $1`, personaID).Scan(&rawBefore); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rawBefore, "NombreMuySecreto") || !strings.Contains(rawBefore, "EntornoNuevoSecreto") {
		t.Fatalf("precondición inesperada en eventos antes de 000039: %s", rawBefore)
	}

	// Aplicar 000039.
	if err := database.RunMigrations(url); err != nil {
		t.Fatalf("RunMigrations (000039): %v", err)
	}

	// 1. Verificar que nombre, alias y entorno son TEXT.
	for _, col := range []string{"nombre", "alias", "entorno"} {
		var dataType string
		if err := conn.QueryRow(ctx, `
			SELECT data_type FROM information_schema.columns
			WHERE table_name = 'persona' AND column_name = $1`, col).Scan(&dataType); err != nil {
			t.Fatal(err)
		}
		if dataType != "text" {
			t.Errorf("persona.%s tipo = %q, se esperaba text", col, dataType)
		}
	}

	// 2. Verificar que los eventos históricos quedaron sanitizados sin texto en claro.
	var rawAfter string
	if err := conn.QueryRow(ctx, `
		SELECT string_agg(cambios::text, ' ')
		FROM eventos WHERE entidad = 'persona' AND entidad_id = $1`, personaID).Scan(&rawAfter); err != nil {
		t.Fatal(err)
	}
	for _, forbidden := range []string{"NombreMuySecreto", "AliasMuySecreto", "EntornoSecreto", "NombreActualizadoSecreto", "EntornoNuevoSecreto", "InfoSecreta"} {
		if strings.Contains(rawAfter, forbidden) {
			t.Errorf("eventos históricos aún contienen %q tras 000039: %s", forbidden, rawAfter)
		}
	}
	if !strings.Contains(rawAfter, `"modificado": true`) && !strings.Contains(rawAfter, `"modificado":true`) {
		t.Errorf("evento modificado perdió marca modificado=true: %s", rawAfter)
	}

	// 3. Verificar que SET LOCAL cassandra.omitir_eventos = '1' omite eventos en la transacción.
	var evCountBefore int
	if err := conn.QueryRow(ctx, `SELECT count(*) FROM eventos WHERE entidad = 'persona'`).Scan(&evCountBefore); err != nil {
		t.Fatal(err)
	}
	tx, err := conn.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := tx.Exec(ctx, `SELECT set_config('cassandra.omitir_eventos', '1', true)`); err != nil {
		t.Fatal(err)
	}
	if _, err := tx.Exec(ctx, `UPDATE persona SET nombre = 'OtroCambioSilencioso' WHERE id = $1`, personaID); err != nil {
		t.Fatal(err)
	}
	if err := tx.Commit(ctx); err != nil {
		t.Fatal(err)
	}
	var evCountAfter int
	if err := conn.QueryRow(ctx, `SELECT count(*) FROM eventos WHERE entidad = 'persona'`).Scan(&evCountAfter); err != nil {
		t.Fatal(err)
	}
	if evCountAfter != evCountBefore {
		t.Errorf("omitir_eventos no evitó registrar evento: antes=%d despues=%d", evCountBefore, evCountAfter)
	}

	// 4. Probar reversibilidad (.down.sql y volver a aplicar .up.sql).
	downSQL, err := fs.ReadFile(database.MigrationFS(), "migrations/000039_crm_encryption_schema_and_events.down.sql")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := conn.Exec(ctx, string(downSQL)); err != nil {
		t.Fatalf("down.sql falló: %v", err)
	}
	upSQL, err := fs.ReadFile(database.MigrationFS(), "migrations/000039_crm_encryption_schema_and_events.up.sql")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := conn.Exec(ctx, string(upSQL)); err != nil {
		t.Fatalf("reaplicar up.sql tras down.sql falló: %v", err)
	}
}
