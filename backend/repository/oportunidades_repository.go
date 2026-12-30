package repository

import (
	"context"
	"fmt"
	"log"
	"time"
	"unicode/utf8"

	"cassandra/internal/crmcrypto"
	"cassandra/models"

	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	MaxOportunidadTituloLen          = 200
	MaxOportunidadOrigenLen          = 60
	MaxOportunidadSeguimientoNotaLen = 300
	MaxOportunidadAprendizajeLen     = 2000
	MaxOportunidadNotasLen           = 4000
)

type OportunidadesRepository struct {
	db     *pgxpool.Pool
	cipher *crmcrypto.Cipher
}

func NewOportunidadesRepository(db *pgxpool.Pool, cipher *crmcrypto.Cipher) *OportunidadesRepository {
	return &OportunidadesRepository{db: db, cipher: cipher}
}

func validarLongitudesOportunidad(titulo, origen, segNota, aprendizaje, notas *string) error {
	checks := []struct {
		val *string
		max int
	}{
		{titulo, MaxOportunidadTituloLen},
		{origen, MaxOportunidadOrigenLen},
		{segNota, MaxOportunidadSeguimientoNotaLen},
		{aprendizaje, MaxOportunidadAprendizajeLen},
		{notas, MaxOportunidadNotasLen},
	}
	for _, c := range checks {
		if c.val != nil && utf8.RuneCountInString(*c.val) > c.max {
			return ErrCampoMuyLargo
		}
	}
	return nil
}

func (r *OportunidadesRepository) decryptOportunidad(o *models.OportunidadResponse) error {
	if r.cipher == nil {
		return crmcrypto.ErrCipherNotConfigured
	}
	var err error
	if o.Titulo, err = r.cipher.Decrypt(crmcrypto.FieldContext("oportunidades", "titulo", o.UserID), o.Titulo); err != nil {
		return fmt.Errorf("descifrando titulo: %w", err)
	}
	if o.ProximoSeguimientoNota, err = r.cipher.DecryptOptional(crmcrypto.FieldContext("oportunidades", "proximo_seguimiento_nota", o.UserID), o.ProximoSeguimientoNota); err != nil {
		return fmt.Errorf("descifrando proximo_seguimiento_nota: %w", err)
	}
	if o.AprendizajeCierre, err = r.cipher.DecryptOptional(crmcrypto.FieldContext("oportunidades", "aprendizaje_cierre", o.UserID), o.AprendizajeCierre); err != nil {
		return fmt.Errorf("descifrando aprendizaje_cierre: %w", err)
	}
	if o.Notas, err = r.cipher.DecryptOptional(crmcrypto.FieldContext("oportunidades", "notas", o.UserID), o.Notas); err != nil {
		return fmt.Errorf("descifrando notas: %w", err)
	}
	if o.PersonaNombre != "" {
		if o.PersonaNombre, err = r.cipher.Decrypt(crmcrypto.FieldContext("persona", "nombre", o.UserID), o.PersonaNombre); err != nil {
			return fmt.Errorf("descifrando persona_nombre: %w", err)
		}
	}
	if o.PersonaOrganizacion, err = r.cipher.DecryptOptional(crmcrypto.FieldContext("persona", "organizacion", o.UserID), o.PersonaOrganizacion); err != nil {
		return fmt.Errorf("descifrando persona_organizacion: %w", err)
	}
	populateDiasOportunidad(o)
	return nil
}

func populateDiasOportunidad(o *models.OportunidadResponse) {
	now := time.Now()
	diasEtapa := int(now.Sub(o.FechaEtapa).Hours() / 24)
	if diasEtapa < 0 {
		diasEtapa = 0
	}
	o.DiasEnEtapa = diasEtapa

	inicio, err := time.Parse("2006-01-02", o.FechaInicio)
	if err != nil {
		o.DiasCiclo = 0
		return
	}
	fin := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
	if o.FechaCierre != nil && *o.FechaCierre != "" {
		if parsed, err := time.Parse("2006-01-02", *o.FechaCierre); err == nil {
			fin = parsed
		}
	}
	diasCiclo := int(fin.Sub(inicio).Hours() / 24)
	if diasCiclo < 0 {
		diasCiclo = 0
	}
	o.DiasCiclo = diasCiclo
}

func (r *OportunidadesRepository) encryptOptionalPtr(col string, userID int, val *string) (*string, error) {
	if val == nil {
		return nil, nil
	}
	enc, err := r.cipher.EncryptOptional(crmcrypto.FieldContext("oportunidades", col, userID), *val)
	if err != nil {
		return nil, err
	}
	return &enc, nil
}

const oportunidadSelectCols = `
	o.id, o.user_id, o.persona_id,
	COALESCE(p.nombre, '') AS persona_nombre,
	COALESCE(p.organizacion, '') AS persona_organizacion,
	o.proyecto_id,
	pr.nombre AS proyecto_nombre,
	o.titulo, o.etapa, o.monto_estimado, o.origen,
	to_char(o.proximo_seguimiento_fecha, 'YYYY-MM-DD') AS proximo_seguimiento_fecha,
	COALESCE(o.proximo_seguimiento_nota, '') AS proximo_seguimiento_nota,
	o.motivo_cierre,
	COALESCE(o.aprendizaje_cierre, '') AS aprendizaje_cierre,
	COALESCE(o.notas, '') AS notas,
	to_char(o.fecha_inicio, 'YYYY-MM-DD') AS fecha_inicio,
	to_char(o.fecha_propuesta, 'YYYY-MM-DD') AS fecha_propuesta,
	to_char(o.fecha_cierre, 'YYYY-MM-DD') AS fecha_cierre,
	o.fecha_etapa,
	o.fecha_creacion,
	o.fecha_actualizacion,
	o.eliminado
`

func scanOportunidad(scan func(dest ...any) error) (*models.OportunidadResponse, error) {
	var o models.OportunidadResponse
	err := scan(
		&o.ID,
		&o.UserID,
		&o.PersonaID,
		&o.PersonaNombre,
		&o.PersonaOrganizacion,
		&o.ProyectoID,
		&o.ProyectoNombre,
		&o.Titulo,
		&o.Etapa,
		&o.MontoEstimado,
		&o.Origen,
		&o.ProximoSeguimientoFecha,
		&o.ProximoSeguimientoNota,
		&o.MotivoCierre,
		&o.AprendizajeCierre,
		&o.Notas,
		&o.FechaInicio,
		&o.FechaPropuesta,
		&o.FechaCierre,
		&o.FechaEtapa,
		&o.FechaCreacion,
		&o.FechaActualizacion,
		&o.Eliminado,
	)
	if err != nil {
		return nil, err
	}
	return &o, nil
}

// Create inserta una nueva oportunidad cifrando sus campos sensibles.
func (r *OportunidadesRepository) Create(ctx context.Context, req *models.OportunidadRequest) (*models.OportunidadResponse, error) {
	if r.cipher == nil {
		return nil, crmcrypto.ErrCipherNotConfigured
	}
	if err := validarLongitudesOportunidad(
		&req.Titulo, &req.Origen, &req.ProximoSeguimientoNota, &req.AprendizajeCierre, &req.Notas,
	); err != nil {
		return nil, err
	}

	etapa := req.Etapa
	if etapa == "" {
		etapa = models.OportunidadEtapaExploracion
	}

	encTitulo, err := r.cipher.Encrypt(crmcrypto.FieldContext("oportunidades", "titulo", req.UserID), req.Titulo)
	if err != nil {
		log.Printf("[REPO:Oportunidades.Create] Error de cifrado (titulo): %v | user_id=%d", err, req.UserID)
		return nil, err
	}
	encSegNota, err := r.cipher.EncryptOptional(crmcrypto.FieldContext("oportunidades", "proximo_seguimiento_nota", req.UserID), req.ProximoSeguimientoNota)
	if err != nil {
		log.Printf("[REPO:Oportunidades.Create] Error de cifrado (proximo_seguimiento_nota): %v | user_id=%d", err, req.UserID)
		return nil, err
	}
	encAprend, err := r.cipher.EncryptOptional(crmcrypto.FieldContext("oportunidades", "aprendizaje_cierre", req.UserID), req.AprendizajeCierre)
	if err != nil {
		log.Printf("[REPO:Oportunidades.Create] Error de cifrado (aprendizaje_cierre): %v | user_id=%d", err, req.UserID)
		return nil, err
	}
	encNotas, err := r.cipher.EncryptOptional(crmcrypto.FieldContext("oportunidades", "notas", req.UserID), req.Notas)
	if err != nil {
		log.Printf("[REPO:Oportunidades.Create] Error de cifrado (notas): %v | user_id=%d", err, req.UserID)
		return nil, err
	}

	fechaPropuesta := req.FechaPropuesta
	if fechaPropuesta == nil && etapa == models.OportunidadEtapaPropuestaEnviada {
		today := time.Now().Format("2006-01-02")
		fechaPropuesta = &today
	}
	fechaCierre := req.FechaCierre
	if fechaCierre == nil && models.IsOportunidadCerrada(etapa) {
		today := time.Now().Format("2006-01-02")
		fechaCierre = &today
	}

	query := `
	WITH inserted AS (
		INSERT INTO oportunidades (
			user_id, persona_id, proyecto_id, titulo, etapa, monto_estimado, origen,
			proximo_seguimiento_fecha, proximo_seguimiento_nota,
			motivo_cierre, aprendizaje_cierre, notas,
			fecha_inicio, fecha_propuesta, fecha_cierre
		)
		VALUES (
			$1, $2, $3, $4, $5, $6, $7,
			$8::date, $9,
			$10, $11, $12,
			COALESCE($13::date, CURRENT_DATE), $14::date, $15::date
		)
		RETURNING *
	)
	SELECT ` + oportunidadSelectCols + `
	FROM inserted o
	JOIN persona p ON p.id = o.persona_id
	LEFT JOIN proyectos pr ON pr.id = o.proyecto_id AND pr.eliminado = false
	`

	o, err := scanOportunidad(r.db.QueryRow(
		ctx,
		query,
		req.UserID,
		req.PersonaID,
		req.ProyectoID,
		encTitulo,
		etapa,
		req.MontoEstimado,
		req.Origen,
		req.ProximoSeguimientoFecha,
		encSegNota,
		req.MotivoCierre,
		encAprend,
		encNotas,
		req.FechaInicio,
		fechaPropuesta,
		fechaCierre,
	).Scan)
	if err != nil {
		log.Printf("[REPO:Oportunidades.Create] Error en SQL INSERT: %v | user_id=%d", err, req.UserID)
		return nil, fmt.Errorf("error al crear oportunidad: %w", err)
	}

	if err := r.decryptOportunidad(o); err != nil {
		log.Printf("[REPO:Oportunidades.Create] Error de descifrado: %v | id=%d user_id=%d", err, o.ID, req.UserID)
		return nil, err
	}
	return o, nil
}

// GetAll devuelve las oportunidades activas del usuario, con filtros opcionales por etapa o persona.
func (r *OportunidadesRepository) GetAll(ctx context.Context, userID int, etapa string, personaID int) ([]*models.OportunidadResponse, error) {
	if r.cipher == nil {
		return nil, crmcrypto.ErrCipherNotConfigured
	}

	query := `
	SELECT ` + oportunidadSelectCols + `
	FROM oportunidades o
	JOIN persona p ON p.id = o.persona_id
	LEFT JOIN proyectos pr ON pr.id = o.proyecto_id AND pr.eliminado = false
	WHERE o.user_id = $1
	  AND o.eliminado = false
	  AND ($2 = '' OR o.etapa = $2)
	  AND ($3 = 0 OR o.persona_id = $3)
	ORDER BY
		CASE WHEN o.etapa IN ('exploracion', 'propuesta_enviada', 'negociacion') THEN 0 ELSE 1 END ASC,
		o.proximo_seguimiento_fecha ASC NULLS LAST,
		o.fecha_etapa DESC,
		o.id DESC
	`

	rows, err := r.db.Query(ctx, query, userID, etapa, personaID)
	if err != nil {
		log.Printf("[REPO:Oportunidades.GetAll] Error en SQL SELECT: %v | user_id=%d", err, userID)
		return nil, fmt.Errorf("error al obtener oportunidades: %w", err)
	}
	defer rows.Close()

	list := make([]*models.OportunidadResponse, 0)
	for rows.Next() {
		o, err := scanOportunidad(rows.Scan)
		if err != nil {
			log.Printf("[REPO:Oportunidades.GetAll] Error al escanear fila: %v | user_id=%d", err, userID)
			return nil, fmt.Errorf("error al escanear oportunidad: %w", err)
		}
		if err := r.decryptOportunidad(o); err != nil {
			log.Printf("[REPO:Oportunidades.GetAll] Error de descifrado: %v | id=%d user_id=%d", err, o.ID, userID)
			return nil, err
		}
		list = append(list, o)
	}
	if err := rows.Err(); err != nil {
		log.Printf("[REPO:Oportunidades.GetAll] Error al iterar filas: %v | user_id=%d", err, userID)
		return nil, err
	}
	return list, nil
}

// GetByID devuelve una oportunidad por ID perteneciente al usuario.
func (r *OportunidadesRepository) GetByID(ctx context.Context, id, userID int) (*models.OportunidadResponse, error) {
	if r.cipher == nil {
		return nil, crmcrypto.ErrCipherNotConfigured
	}

	query := `
	SELECT ` + oportunidadSelectCols + `
	FROM oportunidades o
	JOIN persona p ON p.id = o.persona_id
	LEFT JOIN proyectos pr ON pr.id = o.proyecto_id AND pr.eliminado = false
	WHERE o.id = $1
	  AND o.user_id = $2
	  AND o.eliminado = false
	`

	o, err := scanOportunidad(r.db.QueryRow(ctx, query, id, userID).Scan)
	if err != nil {
		log.Printf("[REPO:Oportunidades.GetByID] Error en SQL SELECT: %v | id=%d user_id=%d", err, id, userID)
		return nil, err
	}
	if err := r.decryptOportunidad(o); err != nil {
		log.Printf("[REPO:Oportunidades.GetByID] Error de descifrado: %v | id=%d user_id=%d", err, id, userID)
		return nil, err
	}
	return o, nil
}

// Update actualiza una oportunidad gestionando transiciones de etapa, fechas y cifrado.
func (r *OportunidadesRepository) Update(ctx context.Context, id, userID int, req *models.OportunidadUpdateRequest) (*models.OportunidadResponse, error) {
	if r.cipher == nil {
		return nil, crmcrypto.ErrCipherNotConfigured
	}
	if err := validarLongitudesOportunidad(
		req.Titulo, req.Origen, req.ProximoSeguimientoNota, req.AprendizajeCierre, req.Notas,
	); err != nil {
		return nil, err
	}

	var encTitulo *string
	if req.Titulo != nil {
		v, err := r.cipher.Encrypt(crmcrypto.FieldContext("oportunidades", "titulo", userID), *req.Titulo)
		if err != nil {
			log.Printf("[REPO:Oportunidades.Update] Error de cifrado (titulo): %v | id=%d user_id=%d", err, id, userID)
			return nil, err
		}
		encTitulo = &v
	}
	encSegNota, err := r.encryptOptionalPtr("proximo_seguimiento_nota", userID, req.ProximoSeguimientoNota)
	if err != nil {
		log.Printf("[REPO:Oportunidades.Update] Error de cifrado (proximo_seguimiento_nota): %v | id=%d user_id=%d", err, id, userID)
		return nil, err
	}
	encAprend, err := r.encryptOptionalPtr("aprendizaje_cierre", userID, req.AprendizajeCierre)
	if err != nil {
		log.Printf("[REPO:Oportunidades.Update] Error de cifrado (aprendizaje_cierre): %v | id=%d user_id=%d", err, id, userID)
		return nil, err
	}
	encNotas, err := r.encryptOptionalPtr("notas", userID, req.Notas)
	if err != nil {
		log.Printf("[REPO:Oportunidades.Update] Error de cifrado (notas): %v | id=%d user_id=%d", err, id, userID)
		return nil, err
	}

	clearProyecto := req.ClearProyectoID != nil && *req.ClearProyectoID
	clearSegFecha := req.ClearProximoSeguimientoFecha != nil && *req.ClearProximoSeguimientoFecha
	clearFechaProp := req.ClearFechaPropuesta != nil && *req.ClearFechaPropuesta
	clearFechaCierre := req.ClearFechaCierre != nil && *req.ClearFechaCierre

	query := `
	WITH updated AS (
		UPDATE oportunidades
		SET
			persona_id = COALESCE($1, persona_id),
			proyecto_id = CASE
				WHEN $3::boolean THEN NULL
				ELSE COALESCE($2, proyecto_id)
			END,
			titulo = COALESCE($4, titulo),
			fecha_etapa = CASE
				WHEN $5::text IS NOT NULL AND $5::text <> etapa THEN CURRENT_TIMESTAMP
				ELSE fecha_etapa
			END,
			fecha_propuesta = CASE
				WHEN $16::boolean THEN NULL
				WHEN $15::date IS NOT NULL THEN $15::date
				WHEN $5::text = 'propuesta_enviada' AND fecha_propuesta IS NULL THEN CURRENT_DATE
				ELSE fecha_propuesta
			END,
			fecha_cierre = CASE
				WHEN $18::boolean THEN NULL
				WHEN $17::date IS NOT NULL THEN $17::date
				WHEN $5::text IN ('ganada', 'perdida', 'descartada') AND fecha_cierre IS NULL THEN CURRENT_DATE
				WHEN $5::text IN ('exploracion', 'propuesta_enviada', 'negociacion') THEN NULL
				ELSE fecha_cierre
			END,
			etapa = COALESCE($5, etapa),
			monto_estimado = COALESCE($6, monto_estimado),
			origen = COALESCE($7, origen),
			proximo_seguimiento_fecha = CASE
				WHEN $9::boolean THEN NULL
				ELSE COALESCE($8::date, proximo_seguimiento_fecha)
			END,
			proximo_seguimiento_nota = COALESCE($10, proximo_seguimiento_nota),
			motivo_cierre = COALESCE($11, motivo_cierre),
			aprendizaje_cierre = COALESCE($12, aprendizaje_cierre),
			notas = COALESCE($13, notas),
			fecha_inicio = COALESCE($14::date, fecha_inicio),
			fecha_actualizacion = CURRENT_TIMESTAMP
		WHERE id = $19
		  AND user_id = $20
		  AND eliminado = false
		RETURNING *
	)
	SELECT ` + oportunidadSelectCols + `
	FROM updated o
	JOIN persona p ON p.id = o.persona_id
	LEFT JOIN proyectos pr ON pr.id = o.proyecto_id AND pr.eliminado = false
	`

	o, err := scanOportunidad(r.db.QueryRow(
		ctx,
		query,
		req.PersonaID,
		req.ProyectoID,
		clearProyecto,
		encTitulo,
		req.Etapa,
		req.MontoEstimado,
		req.Origen,
		req.ProximoSeguimientoFecha,
		clearSegFecha,
		encSegNota,
		req.MotivoCierre,
		encAprend,
		encNotas,
		req.FechaInicio,
		req.FechaPropuesta,
		clearFechaProp,
		req.FechaCierre,
		clearFechaCierre,
		id,
		userID,
	).Scan)
	if err != nil {
		log.Printf("[REPO:Oportunidades.Update] Error en SQL UPDATE: %v | id=%d user_id=%d", err, id, userID)
		return nil, err
	}

	if err := r.decryptOportunidad(o); err != nil {
		log.Printf("[REPO:Oportunidades.Update] Error de descifrado: %v | id=%d user_id=%d", err, id, userID)
		return nil, err
	}
	return o, nil
}

// Delete realiza un soft-delete de una oportunidad.
func (r *OportunidadesRepository) Delete(ctx context.Context, id, userID int) error {
	query := `
	UPDATE oportunidades
	SET eliminado = true, fecha_actualizacion = CURRENT_TIMESTAMP
	WHERE id = $1 AND user_id = $2 AND eliminado = false
	`
	res, err := r.db.Exec(ctx, query, id, userID)
	if err != nil {
		log.Printf("[REPO:Oportunidades.Delete] Error en SQL UPDATE: %v | id=%d user_id=%d", err, id, userID)
		return fmt.Errorf("error al eliminar oportunidad: %w", err)
	}
	if res.RowsAffected() == 0 {
		return fmt.Errorf("%w: no se encontró la oportunidad con id %d", ErrNoEncontrado, id)
	}
	return nil
}
