package repository

import (
	"context"
	"errors"
	"fmt"
	"log"
	"time"
	"unicode/utf8"

	"cassandra/internal/crmcrypto"
	"cassandra/models"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	MaxPersonaNombreLen          = 100
	MaxPersonaAliasLen           = 100
	MaxPersonaEntornoLen         = 200
	MaxPersonaOrganizacionLen    = 150
	MaxPersonaCargoLen           = 120
	MaxPersonaEmailLen           = 200
	MaxPersonaTelefonoLen        = 50
	MaxPersonaEnlaceLen          = 300
	MaxPersonaOrigenLen          = 60
	MaxPersonaSeguimientoNotaLen = 300
)

// ErrCampoMuyLargo indica que un campo de texto supera su límite funcional antes de cifrarlo.
var ErrCampoMuyLargo = errors.New("algún texto supera el largo permitido")

type PersonaRepository struct {
	db          *pgxpool.Pool
	cipher      *crmcrypto.Cipher
	empresaRepo *EmpresaRepository
}

func NewPersonaRepository(db *pgxpool.Pool, cipher *crmcrypto.Cipher) *PersonaRepository {
	return &PersonaRepository{
		db:          db,
		cipher:      cipher,
		empresaRepo: NewEmpresaRepository(db, cipher),
	}
}

func validarLongitudesPersona(
	nombre, alias, entorno, organizacion, cargo, email, telefono, enlace, origen, seguimientoNota *string,
) error {
	checks := []struct {
		val *string
		max int
	}{
		{nombre, MaxPersonaNombreLen},
		{alias, MaxPersonaAliasLen},
		{entorno, MaxPersonaEntornoLen},
		{organizacion, MaxPersonaOrganizacionLen},
		{cargo, MaxPersonaCargoLen},
		{email, MaxPersonaEmailLen},
		{telefono, MaxPersonaTelefonoLen},
		{enlace, MaxPersonaEnlaceLen},
		{origen, MaxPersonaOrigenLen},
		{seguimientoNota, MaxPersonaSeguimientoNotaLen},
	}
	for _, c := range checks {
		if c.val != nil && utf8.RuneCountInString(*c.val) > c.max {
			return ErrCampoMuyLargo
		}
	}
	return nil
}

func (r *PersonaRepository) decryptPersona(p *models.PersonaResponse, empresaNombre string) error {
	if r.cipher == nil {
		return crmcrypto.ErrCipherNotConfigured
	}
	var err error
	if p.Nombre, err = r.cipher.Decrypt(crmcrypto.FieldContext("persona", "nombre", p.UserID), p.Nombre); err != nil {
		return fmt.Errorf("descifrando nombre: %w", err)
	}
	optFields := []struct {
		col string
		dst *string
	}{
		{"alias", &p.Alias},
		{"entorno", &p.Entorno},
		{"informacion", &p.Informacion},
		{"organizacion", &p.Organizacion},
		{"cargo", &p.Cargo},
		{"email", &p.Email},
		{"telefono", &p.Telefono},
		{"enlace", &p.Enlace},
		{"proximo_seguimiento_nota", &p.ProximoSeguimientoNota},
	}
	for _, f := range optFields {
		*f.dst, err = r.cipher.DecryptOptional(crmcrypto.FieldContext("persona", f.col, p.UserID), *f.dst)
		if err != nil {
			return fmt.Errorf("descifrando %s: %w", f.col, err)
		}
	}
	if p.EmpresaID != nil && empresaNombre != "" {
		canonico, err := r.cipher.Decrypt(crmcrypto.FieldContext("empresas", "nombre", p.UserID), empresaNombre)
		if err != nil {
			return fmt.Errorf("descifrando empresa_nombre: %w", err)
		}
		p.Organizacion = canonico
	}
	populateDiasSinContacto(p)
	return nil
}

func populateDiasSinContacto(p *models.PersonaResponse) {
	if p.UltimaInteraccion == nil {
		p.DiasSinContacto = nil
		return
	}
	dias := int(time.Since(*p.UltimaInteraccion).Hours() / 24)
	if dias < 0 {
		dias = 0
	}
	p.DiasSinContacto = &dias
}

func (r *PersonaRepository) encryptOptionalPtr(col string, userID int, val *string) (*string, error) {
	if val == nil {
		return nil, nil
	}
	enc, err := r.cipher.EncryptOptional(crmcrypto.FieldContext("persona", col, userID), *val)
	if err != nil {
		return nil, err
	}
	return &enc, nil
}

// Create inserta una nueva persona con sus campos protegidos cifrados.
func (r *PersonaRepository) Create(ctx context.Context, req *models.PersonaRequest) (*models.PersonaResponse, error) {
	if r.cipher == nil {
		return nil, crmcrypto.ErrCipherNotConfigured
	}
	if err := validarLongitudesPersona(
		&req.Nombre, &req.Alias, &req.Entorno,
		&req.Organizacion, &req.Cargo, &req.Email, &req.Telefono, &req.Enlace,
		&req.Origen, &req.ProximoSeguimientoNota,
	); err != nil {
		return nil, err
	}

	tipoRelacion := req.TipoRelacion
	if tipoRelacion == "" {
		tipoRelacion = models.PersonaTipoProspecto
	}

	var empresaID *int
	organizacion := CleanEmpresaNombre(req.Organizacion)
	if req.EmpresaID != nil && *req.EmpresaID > 0 {
		emp, err := r.empresaRepo.GetByID(ctx, *req.EmpresaID, req.UserID)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return nil, fmt.Errorf("%w: empresa %d", ErrNoEncontrado, *req.EmpresaID)
			}
			return nil, err
		}
		empresaID = &emp.ID
		organizacion = emp.Nombre
	} else if organizacion != "" {
		emp, err := r.empresaRepo.FindOrCreateByNombre(ctx, req.UserID, organizacion)
		if err != nil {
			return nil, err
		}
		empresaID = &emp.ID
		organizacion = emp.Nombre
	}

	encNombre, err := r.cipher.Encrypt(crmcrypto.FieldContext("persona", "nombre", req.UserID), req.Nombre)
	if err != nil {
		log.Printf("[REPO:Persona.Create] Error de cifrado (nombre): %v | user_id=%d", err, req.UserID)
		return nil, err
	}
	encAlias, err := r.cipher.EncryptOptional(crmcrypto.FieldContext("persona", "alias", req.UserID), req.Alias)
	if err != nil {
		log.Printf("[REPO:Persona.Create] Error de cifrado (alias): %v | user_id=%d", err, req.UserID)
		return nil, err
	}
	encEntorno, err := r.cipher.EncryptOptional(crmcrypto.FieldContext("persona", "entorno", req.UserID), req.Entorno)
	if err != nil {
		log.Printf("[REPO:Persona.Create] Error de cifrado (entorno): %v | user_id=%d", err, req.UserID)
		return nil, err
	}
	encInfo, err := r.cipher.EncryptOptional(crmcrypto.FieldContext("persona", "informacion", req.UserID), req.Informacion)
	if err != nil {
		log.Printf("[REPO:Persona.Create] Error de cifrado (informacion): %v | user_id=%d", err, req.UserID)
		return nil, err
	}
	encOrg, err := r.cipher.EncryptOptional(crmcrypto.FieldContext("persona", "organizacion", req.UserID), organizacion)
	if err != nil {
		log.Printf("[REPO:Persona.Create] Error de cifrado (organizacion): %v | user_id=%d", err, req.UserID)
		return nil, err
	}
	encCargo, err := r.cipher.EncryptOptional(crmcrypto.FieldContext("persona", "cargo", req.UserID), req.Cargo)
	if err != nil {
		log.Printf("[REPO:Persona.Create] Error de cifrado (cargo): %v | user_id=%d", err, req.UserID)
		return nil, err
	}
	encEmail, err := r.cipher.EncryptOptional(crmcrypto.FieldContext("persona", "email", req.UserID), req.Email)
	if err != nil {
		log.Printf("[REPO:Persona.Create] Error de cifrado (email): %v | user_id=%d", err, req.UserID)
		return nil, err
	}
	encTel, err := r.cipher.EncryptOptional(crmcrypto.FieldContext("persona", "telefono", req.UserID), req.Telefono)
	if err != nil {
		log.Printf("[REPO:Persona.Create] Error de cifrado (telefono): %v | user_id=%d", err, req.UserID)
		return nil, err
	}
	encEnlace, err := r.cipher.EncryptOptional(crmcrypto.FieldContext("persona", "enlace", req.UserID), req.Enlace)
	if err != nil {
		log.Printf("[REPO:Persona.Create] Error de cifrado (enlace): %v | user_id=%d", err, req.UserID)
		return nil, err
	}
	encSegNota, err := r.cipher.EncryptOptional(crmcrypto.FieldContext("persona", "proximo_seguimiento_nota", req.UserID), req.ProximoSeguimientoNota)
	if err != nil {
		log.Printf("[REPO:Persona.Create] Error de cifrado (proximo_seguimiento_nota): %v | user_id=%d", err, req.UserID)
		return nil, err
	}

	var p models.PersonaResponse
	query := `
	INSERT INTO persona (
		user_id, nombre, alias, entorno, informacion,
		organizacion, empresa_id, cargo, email, telefono, enlace,
		tipo_relacion, origen, proximo_seguimiento_fecha, proximo_seguimiento_nota,
		es_yo
	)
	VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14::date, $15, $16)
	RETURNING
		id, user_id, nombre,
		COALESCE(alias, ''), COALESCE(entorno, ''), COALESCE(informacion, ''),
		COALESCE(organizacion, ''), empresa_id, COALESCE(cargo, ''), COALESCE(email, ''), COALESCE(telefono, ''), COALESCE(enlace, ''),
		tipo_relacion, origen,
		to_char(proximo_seguimiento_fecha, 'YYYY-MM-DD'),
		COALESCE(proximo_seguimiento_nota, ''),
		fecha_creacion, eliminado, es_yo
	`

	err = r.db.QueryRow(
		ctx,
		query,
		req.UserID,
		encNombre,
		encAlias,
		encEntorno,
		encInfo,
		encOrg,
		empresaID,
		encCargo,
		encEmail,
		encTel,
		encEnlace,
		tipoRelacion,
		req.Origen,
		req.ProximoSeguimientoFecha,
		encSegNota,
		req.EsYo,
	).Scan(
		&p.ID,
		&p.UserID,
		&p.Nombre,
		&p.Alias,
		&p.Entorno,
		&p.Informacion,
		&p.Organizacion,
		&p.EmpresaID,
		&p.Cargo,
		&p.Email,
		&p.Telefono,
		&p.Enlace,
		&p.TipoRelacion,
		&p.Origen,
		&p.ProximoSeguimientoFecha,
		&p.ProximoSeguimientoNota,
		&p.FechaCreacion,
		&p.Eliminado,
		&p.EsYo,
	)

	if err != nil {
		log.Printf("[REPO:Persona.Create] Error en SQL INSERT: %v | user_id=%d", err, req.UserID)
		return nil, fmt.Errorf("error al crear persona: %w", err)
	}

	if err := r.decryptPersona(&p, ""); err != nil {
		log.Printf("[REPO:Persona.Create] Error de descifrado: %v | id=%d user_id=%d", err, p.ID, req.UserID)
		return nil, err
	}

	return &p, nil
}

// GetAll obtiene todas las personas activas de un usuario junto con su última interacción.
func (r *PersonaRepository) GetAll(ctx context.Context, userID int) ([]*models.PersonaResponse, error) {
	if r.cipher == nil {
		return nil, crmcrypto.ErrCipherNotConfigured
	}
	query := `
	SELECT
		p.id, p.user_id, p.nombre,
		COALESCE(p.alias, ''), COALESCE(p.entorno, ''), COALESCE(p.informacion, ''),
		COALESCE(p.organizacion, ''), e.id, COALESCE(e.nombre, ''),
		COALESCE(p.cargo, ''), COALESCE(p.email, ''), COALESCE(p.telefono, ''), COALESCE(p.enlace, ''),
		p.tipo_relacion, p.origen,
		to_char(p.proximo_seguimiento_fecha, 'YYYY-MM-DD'),
		COALESCE(p.proximo_seguimiento_nota, ''),
		ia.ultima_interaccion,
		COALESCE(ia.total_interacciones, 0),
		p.fecha_creacion, p.eliminado, p.es_yo
	FROM persona p
	LEFT JOIN empresas e
		ON e.id = p.empresa_id
	   AND e.user_id = p.user_id
	   AND e.eliminado = false
	LEFT JOIN LATERAL (
		SELECT MAX(i.fecha_interaccion) AS ultima_interaccion, COUNT(*)::int AS total_interacciones
		FROM interacciones i
		WHERE i.persona_id = p.id
		  AND i.user_id = p.user_id
		  AND i.eliminado = false
	) ia ON true
	WHERE p.user_id = $1
	  AND p.eliminado = false
	ORDER BY p.es_yo DESC, p.id DESC
	`

	rows, err := r.db.Query(ctx, query, userID)
	if err != nil {
		log.Printf("[REPO:Persona.GetAll] Error en SQL SELECT: %v | user_id=%d", err, userID)
		return nil, fmt.Errorf("error al obtener personas: %w", err)
	}
	defer rows.Close()

	personas := make([]*models.PersonaResponse, 0)

	for rows.Next() {
		var p models.PersonaResponse
		var empresaNombre string
		err := rows.Scan(
			&p.ID,
			&p.UserID,
			&p.Nombre,
			&p.Alias,
			&p.Entorno,
			&p.Informacion,
			&p.Organizacion,
			&p.EmpresaID,
			&empresaNombre,
			&p.Cargo,
			&p.Email,
			&p.Telefono,
			&p.Enlace,
			&p.TipoRelacion,
			&p.Origen,
			&p.ProximoSeguimientoFecha,
			&p.ProximoSeguimientoNota,
			&p.UltimaInteraccion,
			&p.TotalInteracciones,
			&p.FechaCreacion,
			&p.Eliminado,
			&p.EsYo,
		)
		if err != nil {
			log.Printf("[REPO:Persona.GetAll] Error al escanear fila: %v | user_id=%d", err, userID)
			return nil, fmt.Errorf("error al escanear persona: %w", err)
		}
		if err := r.decryptPersona(&p, empresaNombre); err != nil {
			log.Printf("[REPO:Persona.GetAll] Error de descifrado: %v | id=%d user_id=%d", err, p.ID, userID)
			return nil, err
		}
		personas = append(personas, &p)
	}

	if err = rows.Err(); err != nil {
		log.Printf("[REPO:Persona.GetAll] Error al iterar filas: %v | user_id=%d", err, userID)
		return nil, err
	}

	return personas, nil
}

// GetById obtiene una persona específica por ID junto con su última interacción.
func (r *PersonaRepository) GetById(ctx context.Context, id int, userID int) (*models.PersonaResponse, error) {
	if r.cipher == nil {
		return nil, crmcrypto.ErrCipherNotConfigured
	}
	var p models.PersonaResponse
	var empresaNombre string
	query := `
	SELECT
		p.id, p.user_id, p.nombre,
		COALESCE(p.alias, ''), COALESCE(p.entorno, ''), COALESCE(p.informacion, ''),
		COALESCE(p.organizacion, ''), e.id, COALESCE(e.nombre, ''),
		COALESCE(p.cargo, ''), COALESCE(p.email, ''), COALESCE(p.telefono, ''), COALESCE(p.enlace, ''),
		p.tipo_relacion, p.origen,
		to_char(p.proximo_seguimiento_fecha, 'YYYY-MM-DD'),
		COALESCE(p.proximo_seguimiento_nota, ''),
		ia.ultima_interaccion,
		COALESCE(ia.total_interacciones, 0),
		p.fecha_creacion, p.eliminado, p.es_yo
	FROM persona p
	LEFT JOIN empresas e
		ON e.id = p.empresa_id
	   AND e.user_id = p.user_id
	   AND e.eliminado = false
	LEFT JOIN LATERAL (
		SELECT MAX(i.fecha_interaccion) AS ultima_interaccion, COUNT(*)::int AS total_interacciones
		FROM interacciones i
		WHERE i.persona_id = p.id
		  AND i.user_id = p.user_id
		  AND i.eliminado = false
	) ia ON true
	WHERE p.id = $1
	  AND p.user_id = $2
	  AND p.eliminado = false
	`

	err := r.db.QueryRow(ctx, query, id, userID).Scan(
		&p.ID,
		&p.UserID,
		&p.Nombre,
		&p.Alias,
		&p.Entorno,
		&p.Informacion,
		&p.Organizacion,
		&p.EmpresaID,
		&empresaNombre,
		&p.Cargo,
		&p.Email,
		&p.Telefono,
		&p.Enlace,
		&p.TipoRelacion,
		&p.Origen,
		&p.ProximoSeguimientoFecha,
		&p.ProximoSeguimientoNota,
		&p.UltimaInteraccion,
		&p.TotalInteracciones,
		&p.FechaCreacion,
		&p.Eliminado,
		&p.EsYo,
	)

	if err != nil {
		log.Printf("[REPO:Persona.GetById] Error en SQL SELECT: %v | id=%d user_id=%d", err, id, userID)
		return nil, err
	}

	if err := r.decryptPersona(&p, empresaNombre); err != nil {
		log.Printf("[REPO:Persona.GetById] Error de descifrado: %v | id=%d user_id=%d", err, id, userID)
		return nil, err
	}

	return &p, nil
}

// Update actualiza una persona con COALESCE cifrando los campos enviados.
func (r *PersonaRepository) Update(ctx context.Context, id int, userID int, req *models.PersonaUpdateRequest) (*models.PersonaResponse, error) {
	if r.cipher == nil {
		return nil, crmcrypto.ErrCipherNotConfigured
	}
	if err := validarLongitudesPersona(
		req.Nombre, req.Alias, req.Entorno,
		req.Organizacion, req.Cargo, req.Email, req.Telefono, req.Enlace,
		req.Origen, req.ProximoSeguimientoNota,
	); err != nil {
		return nil, err
	}

	var (
		clearEmpresaID  bool
		updateEmpresaID bool
		empresaIDVal    *int
		organizacionVal = req.Organizacion
	)
	if req.EmpresaID != nil && *req.EmpresaID > 0 {
		emp, err := r.empresaRepo.GetByID(ctx, *req.EmpresaID, userID)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return nil, fmt.Errorf("%w: empresa %d", ErrNoEncontrado, *req.EmpresaID)
			}
			return nil, err
		}
		updateEmpresaID = true
		empresaIDVal = &emp.ID
		canonico := emp.Nombre
		organizacionVal = &canonico
	} else if req.ClearEmpresaID != nil && *req.ClearEmpresaID {
		clearEmpresaID = true
		empty := ""
		organizacionVal = &empty
	} else if req.Organizacion != nil {
		cleanOrg := CleanEmpresaNombre(*req.Organizacion)
		if cleanOrg == "" {
			clearEmpresaID = true
			empty := ""
			organizacionVal = &empty
		} else {
			emp, err := r.empresaRepo.FindOrCreateByNombre(ctx, userID, cleanOrg)
			if err != nil {
				return nil, err
			}
			updateEmpresaID = true
			empresaIDVal = &emp.ID
			canonico := emp.Nombre
			organizacionVal = &canonico
		}
	}

	var encNombre *string
	if req.Nombre != nil {
		v, err := r.cipher.Encrypt(crmcrypto.FieldContext("persona", "nombre", userID), *req.Nombre)
		if err != nil {
			log.Printf("[REPO:Persona.Update] Error de cifrado (nombre): %v | id=%d user_id=%d", err, id, userID)
			return nil, err
		}
		encNombre = &v
	}
	encAlias, err := r.encryptOptionalPtr("alias", userID, req.Alias)
	if err != nil {
		log.Printf("[REPO:Persona.Update] Error de cifrado (alias): %v | id=%d user_id=%d", err, id, userID)
		return nil, err
	}
	encEntorno, err := r.encryptOptionalPtr("entorno", userID, req.Entorno)
	if err != nil {
		log.Printf("[REPO:Persona.Update] Error de cifrado (entorno): %v | id=%d user_id=%d", err, id, userID)
		return nil, err
	}
	encInfo, err := r.encryptOptionalPtr("informacion", userID, req.Informacion)
	if err != nil {
		log.Printf("[REPO:Persona.Update] Error de cifrado (informacion): %v | id=%d user_id=%d", err, id, userID)
		return nil, err
	}
	encOrg, err := r.encryptOptionalPtr("organizacion", userID, organizacionVal)
	if err != nil {
		log.Printf("[REPO:Persona.Update] Error de cifrado (organizacion): %v | id=%d user_id=%d", err, id, userID)
		return nil, err
	}
	encCargo, err := r.encryptOptionalPtr("cargo", userID, req.Cargo)
	if err != nil {
		log.Printf("[REPO:Persona.Update] Error de cifrado (cargo): %v | id=%d user_id=%d", err, id, userID)
		return nil, err
	}
	encEmail, err := r.encryptOptionalPtr("email", userID, req.Email)
	if err != nil {
		log.Printf("[REPO:Persona.Update] Error de cifrado (email): %v | id=%d user_id=%d", err, id, userID)
		return nil, err
	}
	encTel, err := r.encryptOptionalPtr("telefono", userID, req.Telefono)
	if err != nil {
		log.Printf("[REPO:Persona.Update] Error de cifrado (telefono): %v | id=%d user_id=%d", err, id, userID)
		return nil, err
	}
	encEnlace, err := r.encryptOptionalPtr("enlace", userID, req.Enlace)
	if err != nil {
		log.Printf("[REPO:Persona.Update] Error de cifrado (enlace): %v | id=%d user_id=%d", err, id, userID)
		return nil, err
	}
	encSegNota, err := r.encryptOptionalPtr("proximo_seguimiento_nota", userID, req.ProximoSeguimientoNota)
	if err != nil {
		log.Printf("[REPO:Persona.Update] Error de cifrado (proximo_seguimiento_nota): %v | id=%d user_id=%d", err, id, userID)
		return nil, err
	}

	clearSegFecha := req.ClearProximoSeguimientoFecha != nil && *req.ClearProximoSeguimientoFecha

	var p models.PersonaResponse
	var empresaNombre string
	query := `
	WITH updated AS (
		UPDATE persona
		SET
			nombre = COALESCE($1, nombre),
			alias = COALESCE($2, alias),
			entorno = COALESCE($3, entorno),
			informacion = COALESCE($4, informacion),
			organizacion = COALESCE($5, organizacion),
			empresa_id = CASE
				WHEN $19::boolean THEN NULL
				WHEN $20::boolean THEN $21::int
				ELSE empresa_id
			END,
			cargo = COALESCE($6, cargo),
			email = COALESCE($7, email),
			telefono = COALESCE($8, telefono),
			enlace = COALESCE($9, enlace),
			tipo_relacion = COALESCE($10, tipo_relacion),
			origen = COALESCE($11, origen),
			proximo_seguimiento_fecha = CASE
				WHEN $13::boolean THEN NULL
				ELSE COALESCE($12::date, proximo_seguimiento_fecha)
			END,
			proximo_seguimiento_nota = COALESCE($14, proximo_seguimiento_nota),
			eliminado = COALESCE($15, eliminado),
			es_yo = COALESCE($16, es_yo)
		WHERE id = $17
		  AND user_id = $18
		  AND eliminado = false
		RETURNING
			id, user_id, nombre,
			COALESCE(alias, '') AS alias,
			COALESCE(entorno, '') AS entorno,
			COALESCE(informacion, '') AS informacion,
			COALESCE(organizacion, '') AS organizacion,
			empresa_id,
			COALESCE(cargo, '') AS cargo,
			COALESCE(email, '') AS email,
			COALESCE(telefono, '') AS telefono,
			COALESCE(enlace, '') AS enlace,
			tipo_relacion,
			origen,
			to_char(proximo_seguimiento_fecha, 'YYYY-MM-DD') AS proximo_seguimiento_fecha,
			COALESCE(proximo_seguimiento_nota, '') AS proximo_seguimiento_nota,
			fecha_creacion, eliminado, es_yo
	)
	SELECT
		u.id, u.user_id, u.nombre,
		u.alias, u.entorno, u.informacion,
		u.organizacion, e.id, COALESCE(e.nombre, ''),
		u.cargo, u.email, u.telefono, u.enlace,
		u.tipo_relacion, u.origen, u.proximo_seguimiento_fecha, u.proximo_seguimiento_nota,
		ia.ultima_interaccion,
		COALESCE(ia.total_interacciones, 0),
		u.fecha_creacion, u.eliminado, u.es_yo
	FROM updated u
	LEFT JOIN empresas e
		ON e.id = u.empresa_id
	   AND e.user_id = u.user_id
	   AND e.eliminado = false
	LEFT JOIN LATERAL (
		SELECT MAX(i.fecha_interaccion) AS ultima_interaccion, COUNT(*)::int AS total_interacciones
		FROM interacciones i
		WHERE i.persona_id = u.id
		  AND i.user_id = u.user_id
		  AND i.eliminado = false
	) ia ON true
	`

	err = r.db.QueryRow(
		ctx,
		query,
		encNombre,
		encAlias,
		encEntorno,
		encInfo,
		encOrg,
		encCargo,
		encEmail,
		encTel,
		encEnlace,
		req.TipoRelacion,
		req.Origen,
		req.ProximoSeguimientoFecha,
		clearSegFecha,
		encSegNota,
		req.Eliminado,
		req.EsYo,
		id,
		userID,
		clearEmpresaID,
		updateEmpresaID,
		empresaIDVal,
	).Scan(
		&p.ID,
		&p.UserID,
		&p.Nombre,
		&p.Alias,
		&p.Entorno,
		&p.Informacion,
		&p.Organizacion,
		&p.EmpresaID,
		&empresaNombre,
		&p.Cargo,
		&p.Email,
		&p.Telefono,
		&p.Enlace,
		&p.TipoRelacion,
		&p.Origen,
		&p.ProximoSeguimientoFecha,
		&p.ProximoSeguimientoNota,
		&p.UltimaInteraccion,
		&p.TotalInteracciones,
		&p.FechaCreacion,
		&p.Eliminado,
		&p.EsYo,
	)

	if err != nil {
		log.Printf("[REPO:Persona.Update] Error en SQL UPDATE: %v | id=%d user_id=%d", err, id, userID)
		return nil, err
	}

	if err := r.decryptPersona(&p, empresaNombre); err != nil {
		log.Printf("[REPO:Persona.Update] Error de descifrado: %v | id=%d user_id=%d", err, id, userID)
		return nil, err
	}

	return &p, nil
}

// Delete realiza el borrado lógico (soft delete) protegiendo el perfil propio.
func (r *PersonaRepository) Delete(ctx context.Context, id int, userID int) error {
	query := `
	UPDATE persona
	SET eliminado = true
	WHERE id = $1
	  AND user_id = $2
	  AND es_yo = false
	  AND eliminado = false
	`

	res, err := r.db.Exec(ctx, query, id, userID)
	if err != nil {
		log.Printf("[REPO:Persona.Delete] Error en SQL UPDATE: %v | id=%d user_id=%d", err, id, userID)
		return fmt.Errorf("error al eliminar persona: %w", err)
	}

	if res.RowsAffected() == 0 {
		log.Printf("[REPO:Persona.Delete] Registro no encontrado, sin permisos o es el perfil personal | id=%d user_id=%d", id, userID)
		return fmt.Errorf("%w: no se encontró la persona con id %d, no tiene permisos o no se puede eliminar el perfil personal", ErrNoEncontrado, id)
	}

	return nil
}
