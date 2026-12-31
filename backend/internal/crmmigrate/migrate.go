// Package crmmigrate convierte de forma controlada, idempotente y reanudable los
// registros existentes del CRM (persona, interacciones y reflexiones — incluyendo
// perfiles propios y registros eliminados lógicamente) al formato cifrado versionado,
// y permite rotar manualmente el cifrado hacia una nueva llave activa.
//
// Cada lote se ejecuta dentro de una transacción con SET LOCAL cassandra.omitir_eventos = '1'
// para conservar intactos los historiales, fechas, IDs, relaciones y estados sin generar
// eventos falsos ni exponer datos protegidos o llaves en logs/errores.
package crmmigrate

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"cassandra/internal/crmcrypto"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	// DefaultBatchSize define cuántas filas por tabla se procesan en cada transacción.
	DefaultBatchSize = 100
	// advisoryLockID evita ejecuciones concurrentes de migración/rotación sobre la misma BD.
	advisoryLockID int64 = 154_2026_01
)

// Options configura el modo de ejecución del migrador.
type Options struct {
	// DryRun calcula cambios y valida descifrado sin escribir en PostgreSQL.
	DryRun bool
	// Rotate re-cifra también valores ya cifrados cuyo key_id difiere de cipher.ActiveKeyID().
	Rotate bool
	// Check verifica en modo solo lectura que no existan valores en claro ni ciphertexts ilegibles.
	Check bool
	// BatchSize controla el tamaño de cada lote transaccional (0 usa DefaultBatchSize).
	BatchSize int
	// OnBatchProcessed (opcional, útil en tests) se invoca tras completar cada lote;
	// si devuelve un error, detiene la migración conservando los lotes ya confirmados.
	OnBatchProcessed func(table string, lastID int) error
}

// TableStats resume el resultado de una tabla del CRM.
type TableStats struct {
	Scanned          int
	RowsUpdated      int
	FieldsEncrypted  int
	FieldsRotated    int
	FieldsAlreadyOK  int
	FieldsPlaintext  int
	FieldsEmptyOrNil int
}

// Report resume el resultado global de la operación.
type Report struct {
	ActiveKeyID            string
	LoadedKeyIDs           []string
	DryRun                 bool
	Rotate                 bool
	Check                  bool
	Persona                TableStats
	Empresas               TableStats
	Interacciones          TableStats
	Reflexiones            TableStats
	Oportunidades          TableStats
	EventosPersonaConClaro int
}

// ErrPlaintextRemaining indica que --check encontró contenido sin cifrar en el CRM o en eventos.
var ErrPlaintextRemaining = errors.New("se detectaron datos del CRM sin cifrar")

// ErrMigrationLocked indica que ya existe otra migración/rotación en ejecución sobre esta BD.
var ErrMigrationLocked = errors.New("ya hay una migración de cifrado del CRM en curso en esta base de datos")

// Run ejecuta la migración, rotación o verificación de cifrado del CRM.
func Run(ctx context.Context, db *pgxpool.Pool, cipher *crmcrypto.Cipher, opts Options) (*Report, error) {
	if cipher == nil {
		return nil, crmcrypto.ErrCipherNotConfigured
	}
	if db == nil {
		return nil, errors.New("conexión a base de datos no configurada")
	}
	if opts.Check && opts.Rotate {
		return nil, errors.New("no se pueden combinar --check y --rotate")
	}
	batchSize := opts.BatchSize
	if batchSize <= 0 {
		batchSize = DefaultBatchSize
	}

	// Validar la llave activa con una prueba en memoria antes de tocar PostgreSQL.
	probeAAD := crmcrypto.FieldContext("crmmigrate", "probe", 0)
	probeEnc, err := cipher.Encrypt(probeAAD, "probe")
	if err != nil {
		return nil, fmt.Errorf("validación previa de llave CRM fallida: %w", err)
	}
	if probePlain, err := cipher.Decrypt(probeAAD, probeEnc); err != nil || probePlain != "probe" {
		return nil, errors.New("validación previa de llave CRM fallida: roundtrip inconsistente")
	}

	readOnly := opts.Check || opts.DryRun
	if !readOnly {
		conn, err := db.Acquire(ctx)
		if err != nil {
			return nil, fmt.Errorf("no se pudo adquirir conexión para bloqueo de migración: %w", err)
		}
		defer conn.Release()

		var locked bool
		if err := conn.QueryRow(ctx, `SELECT pg_try_advisory_lock($1)`, advisoryLockID).Scan(&locked); err != nil {
			return nil, fmt.Errorf("error obteniendo bloqueo de migración: %w", err)
		}
		if !locked {
			return nil, ErrMigrationLocked
		}
		defer func() {
			_, _ = conn.Exec(context.Background(), `SELECT pg_advisory_unlock($1)`, advisoryLockID)
		}()
	}

	report := &Report{
		ActiveKeyID:  cipher.ActiveKeyID(),
		LoadedKeyIDs: cipher.KeyIDs(),
		DryRun:       opts.DryRun,
		Rotate:       opts.Rotate,
		Check:        opts.Check,
	}

	if err := migratePersonas(ctx, db, cipher, opts, batchSize, &report.Persona); err != nil {
		return report, err
	}
	if err := migrateEmpresas(ctx, db, cipher, opts, batchSize, &report.Empresas); err != nil {
		return report, err
	}
	if err := migrateInteracciones(ctx, db, cipher, opts, batchSize, &report.Interacciones); err != nil {
		return report, err
	}
	if err := migrateReflexiones(ctx, db, cipher, opts, batchSize, &report.Reflexiones); err != nil {
		return report, err
	}
	if err := migrateOportunidades(ctx, db, cipher, opts, batchSize, &report.Oportunidades); err != nil {
		return report, err
	}

	eventosConClaro, err := countPlaintextPersonaEvents(ctx, db)
	if err != nil {
		return report, err
	}
	report.EventosPersonaConClaro = eventosConClaro

	if opts.Check {
		totalPlain := report.Persona.FieldsPlaintext +
			report.Empresas.FieldsPlaintext +
			report.Interacciones.FieldsPlaintext +
			report.Reflexiones.FieldsPlaintext +
			report.Oportunidades.FieldsPlaintext
		if totalPlain > 0 || report.EventosPersonaConClaro > 0 {
			return report, fmt.Errorf("%w: campos_en_claro=%d eventos_persona_en_claro=%d",
				ErrPlaintextRemaining, totalPlain, report.EventosPersonaConClaro)
		}
	}

	return report, nil
}

// transformField evalúa un campo individual. Devuelve el nuevo valor, si cambió y cualquier error.
func transformField(
	cipher *crmcrypto.Cipher,
	table, column string,
	rowID, userID int,
	val sql.NullString,
	required bool,
	opts Options,
	stats *TableStats,
) (sql.NullString, bool, error) {
	if !val.Valid || val.String == "" {
		if required {
			return val, false, fmt.Errorf("%s id=%d columna=%s: valor obligatorio vacío", table, rowID, column)
		}
		stats.FieldsEmptyOrNil++
		return val, false, nil
	}

	aad := crmcrypto.FieldContext(table, column, userID)

	if crmcrypto.IsEncrypted(val.String) {
		keyID, _, _ := crmcrypto.ParseEnvelope(val.String)
		plain, err := cipher.Decrypt(aad, val.String)
		if err != nil {
			return val, false, fmt.Errorf("%s id=%d columna=%s key_id=%s: %w", table, rowID, column, keyID, err)
		}
		if opts.Rotate && keyID != cipher.ActiveKeyID() {
			enc, err := cipher.Encrypt(aad, plain)
			if err != nil {
				return val, false, fmt.Errorf("%s id=%d columna=%s: error al rotar: %w", table, rowID, column, err)
			}
			stats.FieldsRotated++
			return sql.NullString{String: enc, Valid: true}, true, nil
		}
		stats.FieldsAlreadyOK++
		return val, false, nil
	}

	// Texto en claro existente.
	if opts.Check {
		stats.FieldsPlaintext++
		return val, false, nil
	}

	enc, err := cipher.Encrypt(aad, val.String)
	if err != nil {
		return val, false, fmt.Errorf("%s id=%d columna=%s: error al cifrar: %w", table, rowID, column, err)
	}
	stats.FieldsEncrypted++
	return sql.NullString{String: enc, Valid: true}, true, nil
}

func beginBatchTx(ctx context.Context, db *pgxpool.Pool, readOnly bool) (pgx.Tx, error) {
	txOpts := pgx.TxOptions{}
	if readOnly {
		txOpts.AccessMode = pgx.ReadOnly
	}
	tx, err := db.BeginTx(ctx, txOpts)
	if err != nil {
		return nil, err
	}
	if !readOnly {
		if _, err := tx.Exec(ctx, `SELECT set_config('cassandra.omitir_eventos', '1', true)`); err != nil {
			_ = tx.Rollback(ctx)
			return nil, fmt.Errorf("no se pudo configurar cassandra.omitir_eventos: %w", err)
		}
	}
	return tx, nil
}

func migratePersonas(ctx context.Context, db *pgxpool.Pool, cipher *crmcrypto.Cipher, opts Options, batchSize int, stats *TableStats) error {
	readOnly := opts.Check || opts.DryRun
	lastID := 0
	for {
		tx, err := beginBatchTx(ctx, db, readOnly)
		if err != nil {
			return err
		}

		query := `
			SELECT id, user_id, nombre, alias, entorno, informacion,
			       organizacion, cargo, email, telefono, enlace, proximo_seguimiento_nota
			FROM persona
			WHERE id > $1
			ORDER BY id ASC
			LIMIT $2`
		if !readOnly {
			query += " FOR UPDATE"
		}

		rows, err := tx.Query(ctx, query, lastID, batchSize)
		if err != nil {
			_ = tx.Rollback(ctx)
			return fmt.Errorf("consultando persona: %w", err)
		}

		type row struct {
			id, userID                   int
			nombre, alias, entorno, info sql.NullString
			org, cargo, email, tel       sql.NullString
			enlace, segNota              sql.NullString
		}
		batch := make([]row, 0, batchSize)
		for rows.Next() {
			var r row
			if err := rows.Scan(
				&r.id, &r.userID, &r.nombre, &r.alias, &r.entorno, &r.info,
				&r.org, &r.cargo, &r.email, &r.tel, &r.enlace, &r.segNota,
			); err != nil {
				rows.Close()
				_ = tx.Rollback(ctx)
				return fmt.Errorf("escaneando persona: %w", err)
			}
			batch = append(batch, r)
		}
		rows.Close()
		if err := rows.Err(); err != nil {
			_ = tx.Rollback(ctx)
			return fmt.Errorf("iterando persona: %w", err)
		}
		if len(batch) == 0 {
			_ = tx.Rollback(ctx)
			return nil
		}

		for _, r := range batch {
			stats.Scanned++
			lastID = r.id

			newNombre, ch1, err := transformField(cipher, "persona", "nombre", r.id, r.userID, r.nombre, true, opts, stats)
			if err != nil {
				_ = tx.Rollback(ctx)
				return err
			}
			newAlias, ch2, err := transformField(cipher, "persona", "alias", r.id, r.userID, r.alias, false, opts, stats)
			if err != nil {
				_ = tx.Rollback(ctx)
				return err
			}
			newEntorno, ch3, err := transformField(cipher, "persona", "entorno", r.id, r.userID, r.entorno, false, opts, stats)
			if err != nil {
				_ = tx.Rollback(ctx)
				return err
			}
			newInfo, ch4, err := transformField(cipher, "persona", "informacion", r.id, r.userID, r.info, false, opts, stats)
			if err != nil {
				_ = tx.Rollback(ctx)
				return err
			}
			newOrg, ch5, err := transformField(cipher, "persona", "organizacion", r.id, r.userID, r.org, false, opts, stats)
			if err != nil {
				_ = tx.Rollback(ctx)
				return err
			}
			newCargo, ch6, err := transformField(cipher, "persona", "cargo", r.id, r.userID, r.cargo, false, opts, stats)
			if err != nil {
				_ = tx.Rollback(ctx)
				return err
			}
			newEmail, ch7, err := transformField(cipher, "persona", "email", r.id, r.userID, r.email, false, opts, stats)
			if err != nil {
				_ = tx.Rollback(ctx)
				return err
			}
			newTel, ch8, err := transformField(cipher, "persona", "telefono", r.id, r.userID, r.tel, false, opts, stats)
			if err != nil {
				_ = tx.Rollback(ctx)
				return err
			}
			newEnlace, ch9, err := transformField(cipher, "persona", "enlace", r.id, r.userID, r.enlace, false, opts, stats)
			if err != nil {
				_ = tx.Rollback(ctx)
				return err
			}
			newSegNota, ch10, err := transformField(cipher, "persona", "proximo_seguimiento_nota", r.id, r.userID, r.segNota, false, opts, stats)
			if err != nil {
				_ = tx.Rollback(ctx)
				return err
			}

			if ch1 || ch2 || ch3 || ch4 || ch5 || ch6 || ch7 || ch8 || ch9 || ch10 {
				stats.RowsUpdated++
				if !readOnly {
					if _, err := tx.Exec(ctx,
						`UPDATE persona
						 SET nombre = $1, alias = $2, entorno = $3, informacion = $4,
						     organizacion = $5, cargo = $6, email = $7, telefono = $8,
						     enlace = $9, proximo_seguimiento_nota = $10
						 WHERE id = $11`,
						newNombre, newAlias, newEntorno, newInfo,
						newOrg, newCargo, newEmail, newTel,
						newEnlace, newSegNota, r.id); err != nil {
						_ = tx.Rollback(ctx)
						return fmt.Errorf("actualizando persona id=%d: %w", r.id, err)
					}
				}
			}
		}

		if err := tx.Commit(ctx); err != nil {
			return fmt.Errorf("confirmando lote persona: %w", err)
		}
		if opts.OnBatchProcessed != nil {
			if err := opts.OnBatchProcessed("persona", lastID); err != nil {
				return err
			}
		}
	}
}

func migrateEmpresas(ctx context.Context, db *pgxpool.Pool, cipher *crmcrypto.Cipher, opts Options, batchSize int, stats *TableStats) error {
	readOnly := opts.Check || opts.DryRun
	lastID := 0
	for {
		tx, err := beginBatchTx(ctx, db, readOnly)
		if err != nil {
			return err
		}

		query := `
			SELECT id, user_id, nombre
			FROM empresas
			WHERE id > $1
			ORDER BY id ASC
			LIMIT $2`
		if !readOnly {
			query += " FOR UPDATE"
		}

		rows, err := tx.Query(ctx, query, lastID, batchSize)
		if err != nil {
			_ = tx.Rollback(ctx)
			return fmt.Errorf("consultando empresas: %w", err)
		}

		type row struct {
			id, userID int
			nombre     sql.NullString
		}
		batch := make([]row, 0, batchSize)
		for rows.Next() {
			var r row
			if err := rows.Scan(&r.id, &r.userID, &r.nombre); err != nil {
				rows.Close()
				_ = tx.Rollback(ctx)
				return fmt.Errorf("escaneando empresas: %w", err)
			}
			batch = append(batch, r)
		}
		rows.Close()
		if err := rows.Err(); err != nil {
			_ = tx.Rollback(ctx)
			return fmt.Errorf("iterando empresas: %w", err)
		}
		if len(batch) == 0 {
			_ = tx.Rollback(ctx)
			return nil
		}

		for _, r := range batch {
			stats.Scanned++
			lastID = r.id

			newNombre, changed, err := transformField(cipher, "empresas", "nombre", r.id, r.userID, r.nombre, true, opts, stats)
			if err != nil {
				_ = tx.Rollback(ctx)
				return err
			}
			if changed {
				stats.RowsUpdated++
				if !readOnly {
					if _, err := tx.Exec(ctx, `UPDATE empresas SET nombre = $1 WHERE id = $2`, newNombre, r.id); err != nil {
						_ = tx.Rollback(ctx)
						return fmt.Errorf("actualizando empresa id=%d: %w", r.id, err)
					}
				}
			}
		}

		if err := tx.Commit(ctx); err != nil {
			return fmt.Errorf("confirmando lote empresas: %w", err)
		}
		if opts.OnBatchProcessed != nil {
			if err := opts.OnBatchProcessed("empresas", lastID); err != nil {
				return err
			}
		}
	}
}

func migrateInteracciones(ctx context.Context, db *pgxpool.Pool, cipher *crmcrypto.Cipher, opts Options, batchSize int, stats *TableStats) error {
	readOnly := opts.Check || opts.DryRun
	lastID := 0
	for {
		tx, err := beginBatchTx(ctx, db, readOnly)
		if err != nil {
			return err
		}

		query := `
			SELECT id, user_id, interaccion
			FROM interacciones
			WHERE id > $1
			ORDER BY id ASC
			LIMIT $2`
		if !readOnly {
			query += " FOR UPDATE"
		}

		rows, err := tx.Query(ctx, query, lastID, batchSize)
		if err != nil {
			_ = tx.Rollback(ctx)
			return fmt.Errorf("consultando interacciones: %w", err)
		}

		type row struct {
			id, userID int
			texto      sql.NullString
		}
		batch := make([]row, 0, batchSize)
		for rows.Next() {
			var r row
			if err := rows.Scan(&r.id, &r.userID, &r.texto); err != nil {
				rows.Close()
				_ = tx.Rollback(ctx)
				return fmt.Errorf("escaneando interacciones: %w", err)
			}
			batch = append(batch, r)
		}
		rows.Close()
		if err := rows.Err(); err != nil {
			_ = tx.Rollback(ctx)
			return fmt.Errorf("iterando interacciones: %w", err)
		}
		if len(batch) == 0 {
			_ = tx.Rollback(ctx)
			return nil
		}

		for _, r := range batch {
			stats.Scanned++
			lastID = r.id

			newTexto, changed, err := transformField(cipher, "interacciones", "interaccion", r.id, r.userID, r.texto, true, opts, stats)
			if err != nil {
				_ = tx.Rollback(ctx)
				return err
			}
			if changed {
				stats.RowsUpdated++
				if !readOnly {
					if _, err := tx.Exec(ctx, `UPDATE interacciones SET interaccion = $1 WHERE id = $2`, newTexto, r.id); err != nil {
						_ = tx.Rollback(ctx)
						return fmt.Errorf("actualizando interaccion id=%d: %w", r.id, err)
					}
				}
			}
		}

		if err := tx.Commit(ctx); err != nil {
			return fmt.Errorf("confirmando lote interacciones: %w", err)
		}
		if opts.OnBatchProcessed != nil {
			if err := opts.OnBatchProcessed("interacciones", lastID); err != nil {
				return err
			}
		}
	}
}

func migrateReflexiones(ctx context.Context, db *pgxpool.Pool, cipher *crmcrypto.Cipher, opts Options, batchSize int, stats *TableStats) error {
	readOnly := opts.Check || opts.DryRun
	lastID := 0
	for {
		tx, err := beginBatchTx(ctx, db, readOnly)
		if err != nil {
			return err
		}

		query := `
			SELECT id, user_id, reflexion
			FROM reflexiones
			WHERE id > $1
			ORDER BY id ASC
			LIMIT $2`
		if !readOnly {
			query += " FOR UPDATE"
		}

		rows, err := tx.Query(ctx, query, lastID, batchSize)
		if err != nil {
			_ = tx.Rollback(ctx)
			return fmt.Errorf("consultando reflexiones: %w", err)
		}

		type row struct {
			id, userID int
			texto      sql.NullString
		}
		batch := make([]row, 0, batchSize)
		for rows.Next() {
			var r row
			if err := rows.Scan(&r.id, &r.userID, &r.texto); err != nil {
				rows.Close()
				_ = tx.Rollback(ctx)
				return fmt.Errorf("escaneando reflexiones: %w", err)
			}
			batch = append(batch, r)
		}
		rows.Close()
		if err := rows.Err(); err != nil {
			_ = tx.Rollback(ctx)
			return fmt.Errorf("iterando reflexiones: %w", err)
		}
		if len(batch) == 0 {
			_ = tx.Rollback(ctx)
			return nil
		}

		for _, r := range batch {
			stats.Scanned++
			lastID = r.id

			newTexto, changed, err := transformField(cipher, "reflexiones", "reflexion", r.id, r.userID, r.texto, true, opts, stats)
			if err != nil {
				_ = tx.Rollback(ctx)
				return err
			}
			if changed {
				stats.RowsUpdated++
				if !readOnly {
					if _, err := tx.Exec(ctx, `UPDATE reflexiones SET reflexion = $1 WHERE id = $2`, newTexto, r.id); err != nil {
						_ = tx.Rollback(ctx)
						return fmt.Errorf("actualizando reflexion id=%d: %w", r.id, err)
					}
				}
			}
		}

		if err := tx.Commit(ctx); err != nil {
			return fmt.Errorf("confirmando lote reflexiones: %w", err)
		}
		if opts.OnBatchProcessed != nil {
			if err := opts.OnBatchProcessed("reflexiones", lastID); err != nil {
				return err
			}
		}
	}
}

func migrateOportunidades(ctx context.Context, db *pgxpool.Pool, cipher *crmcrypto.Cipher, opts Options, batchSize int, stats *TableStats) error {
	readOnly := opts.Check || opts.DryRun
	lastID := 0
	for {
		tx, err := beginBatchTx(ctx, db, readOnly)
		if err != nil {
			return err
		}

		query := `
			SELECT id, user_id, titulo, proximo_seguimiento_nota, aprendizaje_cierre, notas
			FROM oportunidades
			WHERE id > $1
			ORDER BY id ASC
			LIMIT $2`
		if !readOnly {
			query += " FOR UPDATE"
		}

		rows, err := tx.Query(ctx, query, lastID, batchSize)
		if err != nil {
			_ = tx.Rollback(ctx)
			return fmt.Errorf("consultando oportunidades: %w", err)
		}

		type row struct {
			id, userID                     int
			titulo, segNota, aprend, notas sql.NullString
		}
		batch := make([]row, 0, batchSize)
		for rows.Next() {
			var r row
			if err := rows.Scan(&r.id, &r.userID, &r.titulo, &r.segNota, &r.aprend, &r.notas); err != nil {
				rows.Close()
				_ = tx.Rollback(ctx)
				return fmt.Errorf("escaneando oportunidades: %w", err)
			}
			batch = append(batch, r)
		}
		rows.Close()
		if err := rows.Err(); err != nil {
			_ = tx.Rollback(ctx)
			return fmt.Errorf("iterando oportunidades: %w", err)
		}
		if len(batch) == 0 {
			_ = tx.Rollback(ctx)
			return nil
		}

		for _, r := range batch {
			stats.Scanned++
			lastID = r.id

			newTitulo, ch1, err := transformField(cipher, "oportunidades", "titulo", r.id, r.userID, r.titulo, true, opts, stats)
			if err != nil {
				_ = tx.Rollback(ctx)
				return err
			}
			newSegNota, ch2, err := transformField(cipher, "oportunidades", "proximo_seguimiento_nota", r.id, r.userID, r.segNota, false, opts, stats)
			if err != nil {
				_ = tx.Rollback(ctx)
				return err
			}
			newAprend, ch3, err := transformField(cipher, "oportunidades", "aprendizaje_cierre", r.id, r.userID, r.aprend, false, opts, stats)
			if err != nil {
				_ = tx.Rollback(ctx)
				return err
			}
			newNotas, ch4, err := transformField(cipher, "oportunidades", "notas", r.id, r.userID, r.notas, false, opts, stats)
			if err != nil {
				_ = tx.Rollback(ctx)
				return err
			}

			if ch1 || ch2 || ch3 || ch4 {
				stats.RowsUpdated++
				if !readOnly {
					if _, err := tx.Exec(ctx,
						`UPDATE oportunidades
						 SET titulo = $1, proximo_seguimiento_nota = $2, aprendizaje_cierre = $3, notas = $4
						 WHERE id = $5`,
						newTitulo, newSegNota, newAprend, newNotas, r.id); err != nil {
						_ = tx.Rollback(ctx)
						return fmt.Errorf("actualizando oportunidad id=%d: %w", r.id, err)
					}
				}
			}
		}

		if err := tx.Commit(ctx); err != nil {
			return fmt.Errorf("confirmando lote oportunidades: %w", err)
		}
		if opts.OnBatchProcessed != nil {
			if err := opts.OnBatchProcessed("oportunidades", lastID); err != nil {
				return err
			}
		}
	}
}

// countPlaintextPersonaEvents cuenta filas en eventos del CRM que aún exponen
// claves antes/despues en alguno de los campos protegidos.
func countPlaintextPersonaEvents(ctx context.Context, db *pgxpool.Pool) (int, error) {
	var n int
	err := db.QueryRow(ctx, `
		SELECT count(*)
		FROM eventos
		WHERE (
		    entidad = 'persona'
		    AND (
		        (cambios -> 'nombre') ?| ARRAY['antes', 'despues']
		     OR (cambios -> 'alias') ?| ARRAY['antes', 'despues']
		     OR (cambios -> 'entorno') ?| ARRAY['antes', 'despues']
		     OR (cambios -> 'informacion') ?| ARRAY['antes', 'despues']
		     OR (cambios -> 'organizacion') ?| ARRAY['antes', 'despues']
		     OR (cambios -> 'cargo') ?| ARRAY['antes', 'despues']
		     OR (cambios -> 'email') ?| ARRAY['antes', 'despues']
		     OR (cambios -> 'telefono') ?| ARRAY['antes', 'despues']
		     OR (cambios -> 'enlace') ?| ARRAY['antes', 'despues']
		     OR (cambios -> 'proximo_seguimiento_nota') ?| ARRAY['antes', 'despues']
		    )
		) OR (
		    entidad = 'oportunidad'
		    AND (
		        (cambios -> 'titulo') ?| ARRAY['antes', 'despues']
		     OR (cambios -> 'proximo_seguimiento_nota') ?| ARRAY['antes', 'despues']
		     OR (cambios -> 'aprendizaje_cierre') ?| ARRAY['antes', 'despues']
		     OR (cambios -> 'notas') ?| ARRAY['antes', 'despues']
		    )
		) OR (
		    entidad = 'empresas'
		    AND (cambios -> 'nombre') ?| ARRAY['antes', 'despues']
		)`).Scan(&n)
	return n, err
}
