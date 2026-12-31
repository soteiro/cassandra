package repository

import (
	"context"
	"errors"
	"fmt"
	"log"
	"sort"
	"strings"
	"unicode"
	"unicode/utf8"

	"cassandra/internal/crmcrypto"
	"cassandra/models"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	// MaxEmpresaNombreLen define el límite de caracteres Unicode para el nombre de una empresa.
	MaxEmpresaNombreLen = 150
)

// ErrEmpresaDuplicada indica que ya existe una empresa activa con el mismo nombre normalizado para el usuario.
var ErrEmpresaDuplicada = errors.New("ya existe una empresa con ese nombre")

// ErrEmpresaNombreVacio indica que el nombre de la empresa está vacío tras limpiar espacios.
var ErrEmpresaNombreVacio = errors.New("el nombre de la empresa es obligatorio")

// CleanEmpresaNombre recorta extremos y colapsa espacios internos para almacenar un nombre canónico.
func CleanEmpresaNombre(s string) string {
	return strings.Join(strings.Fields(s), " ")
}

// NormalizeEmpresaNombre genera una clave comparable ignorando mayúsculas, acentos y espacios extra.
func NormalizeEmpresaNombre(s string) string {
	clean := CleanEmpresaNombre(strings.ToLower(s))
	if clean == "" {
		return ""
	}
	var b strings.Builder
	b.Grow(len(clean))
	for _, r := range clean {
		if unicode.Is(unicode.Mn, r) {
			continue
		}
		b.WriteRune(stripLatinDiacritic(r))
	}
	return b.String()
}

func stripLatinDiacritic(r rune) rune {
	switch r {
	case 'á', 'à', 'â', 'ã', 'ä', 'å':
		return 'a'
	case 'é', 'è', 'ê', 'ë':
		return 'e'
	case 'í', 'ì', 'î', 'ï':
		return 'i'
	case 'ó', 'ò', 'ô', 'õ', 'ö', 'ø':
		return 'o'
	case 'ú', 'ù', 'û', 'ü':
		return 'u'
	case 'ý', 'ÿ':
		return 'y'
	case 'ñ':
		return 'n'
	case 'ç':
		return 'c'
	default:
		return r
	}
}

func validarNombreEmpresa(raw string) (string, error) {
	clean := CleanEmpresaNombre(raw)
	if clean == "" {
		return "", ErrEmpresaNombreVacio
	}
	if utf8.RuneCountInString(clean) > MaxEmpresaNombreLen {
		return "", ErrCampoMuyLargo
	}
	return clean, nil
}

type EmpresaRepository struct {
	db     *pgxpool.Pool
	cipher *crmcrypto.Cipher
}

func NewEmpresaRepository(db *pgxpool.Pool, cipher *crmcrypto.Cipher) *EmpresaRepository {
	return &EmpresaRepository{db: db, cipher: cipher}
}

func (r *EmpresaRepository) decryptEmpresa(e *models.EmpresaResponse) error {
	if r.cipher == nil {
		return crmcrypto.ErrCipherNotConfigured
	}
	plain, err := r.cipher.Decrypt(crmcrypto.FieldContext("empresas", "nombre", e.UserID), e.Nombre)
	if err != nil {
		return fmt.Errorf("descifrando nombre de empresa: %w", err)
	}
	e.Nombre = plain
	return nil
}

// GetAll devuelve las empresas activas del usuario ordenadas alfabéticamente (case-insensitive) con su conteo de contactos.
func (r *EmpresaRepository) GetAll(ctx context.Context, userID int) ([]*models.EmpresaResponse, error) {
	if r.cipher == nil {
		return nil, crmcrypto.ErrCipherNotConfigured
	}

	query := `
	SELECT
		e.id, e.user_id, e.nombre,
		COUNT(p.id)::int AS total_contactos,
		e.fecha_creacion, e.fecha_actualizacion, e.eliminado
	FROM empresas e
	LEFT JOIN persona p
		ON p.empresa_id = e.id
	   AND p.user_id = e.user_id
	   AND p.eliminado = false
	WHERE e.user_id = $1
	  AND e.eliminado = false
	GROUP BY e.id
	`

	rows, err := r.db.Query(ctx, query, userID)
	if err != nil {
		log.Printf("[REPO:Empresa.GetAll] Error en SQL SELECT: %v | user_id=%d", err, userID)
		return nil, fmt.Errorf("error al obtener empresas: %w", err)
	}
	defer rows.Close()

	empresas := make([]*models.EmpresaResponse, 0)
	for rows.Next() {
		var e models.EmpresaResponse
		if err := rows.Scan(
			&e.ID,
			&e.UserID,
			&e.Nombre,
			&e.TotalContactos,
			&e.FechaCreacion,
			&e.FechaActualizacion,
			&e.Eliminado,
		); err != nil {
			log.Printf("[REPO:Empresa.GetAll] Error al escanear fila: %v | user_id=%d", err, userID)
			return nil, fmt.Errorf("error al escanear empresa: %w", err)
		}
		if err := r.decryptEmpresa(&e); err != nil {
			log.Printf("[REPO:Empresa.GetAll] Error de descifrado: %v | id=%d user_id=%d", err, e.ID, userID)
			return nil, err
		}
		empresas = append(empresas, &e)
	}
	if err := rows.Err(); err != nil {
		log.Printf("[REPO:Empresa.GetAll] Error al iterar filas: %v | user_id=%d", err, userID)
		return nil, err
	}

	sort.Slice(empresas, func(i, j int) bool {
		ni := NormalizeEmpresaNombre(empresas[i].Nombre)
		nj := NormalizeEmpresaNombre(empresas[j].Nombre)
		if ni != nj {
			return ni < nj
		}
		return strings.ToLower(empresas[i].Nombre) < strings.ToLower(empresas[j].Nombre)
	})

	return empresas, nil
}

// GetByID obtiene una empresa activa del usuario junto con su conteo de contactos activos.
func (r *EmpresaRepository) GetByID(ctx context.Context, id int, userID int) (*models.EmpresaResponse, error) {
	if r.cipher == nil {
		return nil, crmcrypto.ErrCipherNotConfigured
	}

	query := `
	SELECT
		e.id, e.user_id, e.nombre,
		COUNT(p.id)::int AS total_contactos,
		e.fecha_creacion, e.fecha_actualizacion, e.eliminado
	FROM empresas e
	LEFT JOIN persona p
		ON p.empresa_id = e.id
	   AND p.user_id = e.user_id
	   AND p.eliminado = false
	WHERE e.id = $1
	  AND e.user_id = $2
	  AND e.eliminado = false
	GROUP BY e.id
	`

	var e models.EmpresaResponse
	err := r.db.QueryRow(ctx, query, id, userID).Scan(
		&e.ID,
		&e.UserID,
		&e.Nombre,
		&e.TotalContactos,
		&e.FechaCreacion,
		&e.FechaActualizacion,
		&e.Eliminado,
	)
	if err != nil {
		if !errors.Is(err, pgx.ErrNoRows) {
			log.Printf("[REPO:Empresa.GetByID] Error en SQL SELECT: %v | id=%d user_id=%d", err, id, userID)
		}
		return nil, err
	}
	if err := r.decryptEmpresa(&e); err != nil {
		log.Printf("[REPO:Empresa.GetByID] Error de descifrado: %v | id=%d user_id=%d", err, e.ID, userID)
		return nil, err
	}
	return &e, nil
}

// Create crea una nueva empresa cifrada validando que no exista otra equivalente normalizada para el usuario.
func (r *EmpresaRepository) Create(ctx context.Context, userID int, nombre string) (*models.EmpresaResponse, error) {
	if r.cipher == nil {
		return nil, crmcrypto.ErrCipherNotConfigured
	}
	clean, err := validarNombreEmpresa(nombre)
	if err != nil {
		return nil, err
	}
	targetNorm := NormalizeEmpresaNombre(clean)

	existing, err := r.GetAll(ctx, userID)
	if err != nil {
		return nil, err
	}
	for _, emp := range existing {
		if NormalizeEmpresaNombre(emp.Nombre) == targetNorm {
			return nil, ErrEmpresaDuplicada
		}
	}

	return r.insertEmpresa(ctx, userID, clean)
}

// FindOrCreateByNombre reutiliza una empresa existente (comparando normalizada) con su nombre canónico o crea una nueva.
func (r *EmpresaRepository) FindOrCreateByNombre(ctx context.Context, userID int, nombre string) (*models.EmpresaResponse, error) {
	if r.cipher == nil {
		return nil, crmcrypto.ErrCipherNotConfigured
	}
	clean, err := validarNombreEmpresa(nombre)
	if err != nil {
		return nil, err
	}
	targetNorm := NormalizeEmpresaNombre(clean)

	existing, err := r.GetAll(ctx, userID)
	if err != nil {
		return nil, err
	}
	for _, emp := range existing {
		if NormalizeEmpresaNombre(emp.Nombre) == targetNorm {
			return emp, nil
		}
	}

	return r.insertEmpresa(ctx, userID, clean)
}

func (r *EmpresaRepository) insertEmpresa(ctx context.Context, userID int, cleanNombre string) (*models.EmpresaResponse, error) {
	encNombre, err := r.cipher.Encrypt(crmcrypto.FieldContext("empresas", "nombre", userID), cleanNombre)
	if err != nil {
		log.Printf("[REPO:Empresa.Create] Error de cifrado (nombre): %v | user_id=%d", err, userID)
		return nil, err
	}

	var e models.EmpresaResponse
	query := `
	INSERT INTO empresas (user_id, nombre)
	VALUES ($1, $2)
	RETURNING id, user_id, nombre, fecha_creacion, fecha_actualizacion, eliminado
	`
	if err := r.db.QueryRow(ctx, query, userID, encNombre).Scan(
		&e.ID,
		&e.UserID,
		&e.Nombre,
		&e.FechaCreacion,
		&e.FechaActualizacion,
		&e.Eliminado,
	); err != nil {
		log.Printf("[REPO:Empresa.Create] Error en SQL INSERT: %v | user_id=%d", err, userID)
		return nil, fmt.Errorf("error al crear empresa: %w", err)
	}
	if err := r.decryptEmpresa(&e); err != nil {
		log.Printf("[REPO:Empresa.Create] Error de descifrado: %v | id=%d user_id=%d", err, e.ID, userID)
		return nil, err
	}
	return &e, nil
}

// Update renombra una empresa existente validando ownership y ausencia de duplicados normalizados.
func (r *EmpresaRepository) Update(ctx context.Context, id int, userID int, nombre string) (*models.EmpresaResponse, error) {
	if r.cipher == nil {
		return nil, crmcrypto.ErrCipherNotConfigured
	}
	clean, err := validarNombreEmpresa(nombre)
	if err != nil {
		return nil, err
	}

	existing, err := r.GetAll(ctx, userID)
	if err != nil {
		return nil, err
	}

	var found *models.EmpresaResponse
	targetNorm := NormalizeEmpresaNombre(clean)
	for _, emp := range existing {
		if emp.ID == id {
			found = emp
			continue
		}
		if NormalizeEmpresaNombre(emp.Nombre) == targetNorm {
			return nil, ErrEmpresaDuplicada
		}
	}
	if found == nil {
		return nil, pgx.ErrNoRows
	}

	encNombre, err := r.cipher.Encrypt(crmcrypto.FieldContext("empresas", "nombre", userID), clean)
	if err != nil {
		log.Printf("[REPO:Empresa.Update] Error de cifrado (nombre): %v | id=%d user_id=%d", err, id, userID)
		return nil, err
	}

	query := `
	UPDATE empresas
	SET nombre = $1,
	    fecha_actualizacion = CURRENT_TIMESTAMP
	WHERE id = $2
	  AND user_id = $3
	  AND eliminado = false
	RETURNING id, user_id, nombre, fecha_creacion, fecha_actualizacion, eliminado
	`
	var updated models.EmpresaResponse
	if err := r.db.QueryRow(ctx, query, encNombre, id, userID).Scan(
		&updated.ID,
		&updated.UserID,
		&updated.Nombre,
		&updated.FechaCreacion,
		&updated.FechaActualizacion,
		&updated.Eliminado,
	); err != nil {
		if !errors.Is(err, pgx.ErrNoRows) {
			log.Printf("[REPO:Empresa.Update] Error en SQL UPDATE: %v | id=%d user_id=%d", err, id, userID)
		}
		return nil, err
	}
	if err := r.decryptEmpresa(&updated); err != nil {
		log.Printf("[REPO:Empresa.Update] Error de descifrado: %v | id=%d user_id=%d", err, updated.ID, userID)
		return nil, err
	}
	updated.TotalContactos = found.TotalContactos
	return &updated, nil
}

// Delete realiza borrado lógico de la empresa y limpia persona.empresa_id en las personas del usuario.
func (r *EmpresaRepository) Delete(ctx context.Context, id int, userID int) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return fmt.Errorf("error iniciando transacción al eliminar empresa: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	res, err := tx.Exec(ctx, `
		UPDATE empresas
		SET eliminado = true,
		    fecha_actualizacion = CURRENT_TIMESTAMP
		WHERE id = $1
		  AND user_id = $2
		  AND eliminado = false
	`, id, userID)
	if err != nil {
		log.Printf("[REPO:Empresa.Delete] Error en SQL UPDATE empresas: %v | id=%d user_id=%d", err, id, userID)
		return fmt.Errorf("error al eliminar empresa: %w", err)
	}
	if res.RowsAffected() == 0 {
		return fmt.Errorf("%w: no se encontró la empresa con id %d", ErrNoEncontrado, id)
	}

	if _, err := tx.Exec(ctx, `
		UPDATE persona
		SET empresa_id = NULL
		WHERE empresa_id = $1
		  AND user_id = $2
	`, id, userID); err != nil {
		log.Printf("[REPO:Empresa.Delete] Error limpiando persona.empresa_id: %v | id=%d user_id=%d", err, id, userID)
		return fmt.Errorf("error al desvincular personas de la empresa: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("error confirmando eliminación de empresa: %w", err)
	}
	return nil
}
