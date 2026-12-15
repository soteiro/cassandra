package repository

import (
	"context"
	"errors"
	"fmt"
	"log"
	"unicode/utf8"

	"cassandra/internal/crmcrypto"
	"cassandra/models"

	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	MaxPersonaNombreLen  = 100
	MaxPersonaAliasLen   = 100
	MaxPersonaEntornoLen = 200
)

// ErrCampoMuyLargo indica que un campo de texto supera su límite funcional antes de cifrarlo.
var ErrCampoMuyLargo = errors.New("algún texto supera el largo permitido")

type PersonaRepository struct {
	db     *pgxpool.Pool
	cipher *crmcrypto.Cipher
}

func NewPersonaRepository(db *pgxpool.Pool, cipher *crmcrypto.Cipher) *PersonaRepository {
	return &PersonaRepository{db: db, cipher: cipher}
}

func validarLongitudesPersona(nombre, alias, entorno *string) error {
	if nombre != nil && utf8.RuneCountInString(*nombre) > MaxPersonaNombreLen {
		return ErrCampoMuyLargo
	}
	if alias != nil && utf8.RuneCountInString(*alias) > MaxPersonaAliasLen {
		return ErrCampoMuyLargo
	}
	if entorno != nil && utf8.RuneCountInString(*entorno) > MaxPersonaEntornoLen {
		return ErrCampoMuyLargo
	}
	return nil
}

func (r *PersonaRepository) decryptPersona(p *models.PersonaResponse) error {
	if r.cipher == nil {
		return crmcrypto.ErrCipherNotConfigured
	}
	var err error
	if p.Nombre, err = r.cipher.Decrypt(crmcrypto.FieldContext("persona", "nombre", p.UserID), p.Nombre); err != nil {
		return fmt.Errorf("descifrando nombre: %w", err)
	}
	if p.Alias, err = r.cipher.DecryptOptional(crmcrypto.FieldContext("persona", "alias", p.UserID), p.Alias); err != nil {
		return fmt.Errorf("descifrando alias: %w", err)
	}
	if p.Entorno, err = r.cipher.DecryptOptional(crmcrypto.FieldContext("persona", "entorno", p.UserID), p.Entorno); err != nil {
		return fmt.Errorf("descifrando entorno: %w", err)
	}
	if p.Informacion, err = r.cipher.DecryptOptional(crmcrypto.FieldContext("persona", "informacion", p.UserID), p.Informacion); err != nil {
		return fmt.Errorf("descifrando informacion: %w", err)
	}
	return nil
}

// Create inserta una nueva persona con sus campos protegidos cifrados.
func (r *PersonaRepository) Create(ctx context.Context, req *models.PersonaRequest) (*models.PersonaResponse, error) {
	if r.cipher == nil {
		return nil, crmcrypto.ErrCipherNotConfigured
	}
	if err := validarLongitudesPersona(&req.Nombre, &req.Alias, &req.Entorno); err != nil {
		return nil, err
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

	var p models.PersonaResponse
	query := `
	INSERT INTO persona (user_id, nombre, alias, entorno, informacion, es_yo)
	VALUES ($1, $2, $3, $4, $5, $6)
	RETURNING id, user_id, nombre, COALESCE(alias, ''), COALESCE(entorno, ''), COALESCE(informacion, ''), fecha_creacion, eliminado, es_yo
	`

	err = r.db.QueryRow(
		ctx,
		query,
		req.UserID,
		encNombre,
		encAlias,
		encEntorno,
		encInfo,
		req.EsYo,
	).Scan(
		&p.ID,
		&p.UserID,
		&p.Nombre,
		&p.Alias,
		&p.Entorno,
		&p.Informacion,
		&p.FechaCreacion,
		&p.Eliminado,
		&p.EsYo,
	)

	if err != nil {
		log.Printf("[REPO:Persona.Create] Error en SQL INSERT: %v | user_id=%d", err, req.UserID)
		return nil, fmt.Errorf("error al crear persona: %w", err)
	}

	if err := r.decryptPersona(&p); err != nil {
		log.Printf("[REPO:Persona.Create] Error de descifrado: %v | id=%d user_id=%d", err, p.ID, req.UserID)
		return nil, err
	}

	return &p, nil
}

// GetAll obtiene todas las personas activas de un usuario.
func (r *PersonaRepository) GetAll(ctx context.Context, userID int) ([]*models.PersonaResponse, error) {
	if r.cipher == nil {
		return nil, crmcrypto.ErrCipherNotConfigured
	}
	query := `
	SELECT id, user_id, nombre, COALESCE(alias, ''), COALESCE(entorno, ''), COALESCE(informacion, ''), fecha_creacion, eliminado, es_yo
	FROM persona
	WHERE user_id = $1
	  AND eliminado = false
	ORDER BY es_yo DESC, id DESC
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
		err := rows.Scan(
			&p.ID,
			&p.UserID,
			&p.Nombre,
			&p.Alias,
			&p.Entorno,
			&p.Informacion,
			&p.FechaCreacion,
			&p.Eliminado,
			&p.EsYo,
		)
		if err != nil {
			log.Printf("[REPO:Persona.GetAll] Error al escanear fila: %v | user_id=%d", err, userID)
			return nil, fmt.Errorf("error al escanear persona: %w", err)
		}
		if err := r.decryptPersona(&p); err != nil {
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

// GetById obtiene una persona específica por ID.
func (r *PersonaRepository) GetById(ctx context.Context, id int, userID int) (*models.PersonaResponse, error) {
	if r.cipher == nil {
		return nil, crmcrypto.ErrCipherNotConfigured
	}
	var p models.PersonaResponse
	query := `
	SELECT id, user_id, nombre, COALESCE(alias, ''), COALESCE(entorno, ''), COALESCE(informacion, ''), fecha_creacion, eliminado, es_yo
	FROM persona
	WHERE id = $1
	  AND user_id = $2
	  AND eliminado = false
	`

	err := r.db.QueryRow(ctx, query, id, userID).Scan(
		&p.ID,
		&p.UserID,
		&p.Nombre,
		&p.Alias,
		&p.Entorno,
		&p.Informacion,
		&p.FechaCreacion,
		&p.Eliminado,
		&p.EsYo,
	)

	if err != nil {
		log.Printf("[REPO:Persona.GetById] Error en SQL SELECT: %v | id=%d user_id=%d", err, id, userID)
		return nil, err
	}

	if err := r.decryptPersona(&p); err != nil {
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
	if err := validarLongitudesPersona(req.Nombre, req.Alias, req.Entorno); err != nil {
		return nil, err
	}

	var encNombre, encAlias, encEntorno, encInfo *string
	if req.Nombre != nil {
		v, err := r.cipher.Encrypt(crmcrypto.FieldContext("persona", "nombre", userID), *req.Nombre)
		if err != nil {
			log.Printf("[REPO:Persona.Update] Error de cifrado (nombre): %v | id=%d user_id=%d", err, id, userID)
			return nil, err
		}
		encNombre = &v
	}
	if req.Alias != nil {
		v, err := r.cipher.EncryptOptional(crmcrypto.FieldContext("persona", "alias", userID), *req.Alias)
		if err != nil {
			log.Printf("[REPO:Persona.Update] Error de cifrado (alias): %v | id=%d user_id=%d", err, id, userID)
			return nil, err
		}
		encAlias = &v
	}
	if req.Entorno != nil {
		v, err := r.cipher.EncryptOptional(crmcrypto.FieldContext("persona", "entorno", userID), *req.Entorno)
		if err != nil {
			log.Printf("[REPO:Persona.Update] Error de cifrado (entorno): %v | id=%d user_id=%d", err, id, userID)
			return nil, err
		}
		encEntorno = &v
	}
	if req.Informacion != nil {
		v, err := r.cipher.EncryptOptional(crmcrypto.FieldContext("persona", "informacion", userID), *req.Informacion)
		if err != nil {
			log.Printf("[REPO:Persona.Update] Error de cifrado (informacion): %v | id=%d user_id=%d", err, id, userID)
			return nil, err
		}
		encInfo = &v
	}

	var p models.PersonaResponse
	query := `
	UPDATE persona
	SET 
		nombre = COALESCE($1, nombre),
		alias = COALESCE($2, alias),
		entorno = COALESCE($3, entorno),
		informacion = COALESCE($4, informacion),
		eliminado = COALESCE($5, eliminado),
		es_yo = COALESCE($6, es_yo)
	WHERE id = $7
	  AND user_id = $8
	  AND eliminado = false
	RETURNING id, user_id, nombre, COALESCE(alias, ''), COALESCE(entorno, ''), COALESCE(informacion, ''), fecha_creacion, eliminado, es_yo
	`

	err := r.db.QueryRow(
		ctx,
		query,
		encNombre,
		encAlias,
		encEntorno,
		encInfo,
		req.Eliminado,
		req.EsYo,
		id,
		userID,
	).Scan(
		&p.ID,
		&p.UserID,
		&p.Nombre,
		&p.Alias,
		&p.Entorno,
		&p.Informacion,
		&p.FechaCreacion,
		&p.Eliminado,
		&p.EsYo,
	)

	if err != nil {
		log.Printf("[REPO:Persona.Update] Error en SQL UPDATE: %v | id=%d user_id=%d", err, id, userID)
		return nil, err
	}

	if err := r.decryptPersona(&p); err != nil {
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
