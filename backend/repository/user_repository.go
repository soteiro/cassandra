package repository

import (
	"cassandra/internal/crmcrypto"
	"cassandra/models"
	"context"
	"fmt"
	"log"

	"github.com/jackc/pgx/v5/pgxpool"
)

// UserRepository se encarga de hablar con la base de datos para la tabla 'users'
type UserRepository struct {
	db     *pgxpool.Pool
	cipher *crmcrypto.Cipher
}

// NewUserRepository es el constructor del repositorio
func NewUserRepository(db *pgxpool.Pool, cipher *crmcrypto.Cipher) *UserRepository {
	return &UserRepository{db: db, cipher: cipher}
}

// Create inserta un nuevo usuario en la base de datos y crea automáticamente su perfil en persona con es_yo = true
func (r *UserRepository) Create(ctx context.Context, req *models.UserRequest) (*models.UserResponse, error) {
	if r.cipher == nil {
		return nil, crmcrypto.ErrCipherNotConfigured
	}
	tx, err := r.db.Begin(ctx)
	if err != nil {
		log.Printf("[REPO:User.Create] Error al iniciar transacción: %v", err)
		return nil, fmt.Errorf("error al iniciar transacción: %w", err)
	}
	defer tx.Rollback(ctx)

	var user models.UserResponse

	queryUser := `
		INSERT INTO users (nombre, alias, email, password)
		VALUES ($1, NULLIF($2, ''), $3, $4)
		RETURNING id, nombre, COALESCE(alias, ''), email, fecha_creacion
	`

	err = tx.QueryRow(
		ctx,
		queryUser,
		req.Nombre,
		req.Alias,
		req.Email,
		req.Password,
	).Scan(
		&user.ID,
		&user.Nombre,
		&user.Alias,
		&user.Email,
		&user.FechaCreacion,
	)

	if err != nil {
		log.Printf("[REPO:User.Create] Error en SQL INSERT user: %v | email=%s", err, req.Email)
		return nil, err
	}

	encNombre, err := r.cipher.Encrypt(crmcrypto.FieldContext("persona", "nombre", user.ID), user.Nombre)
	if err != nil {
		log.Printf("[REPO:User.Create] Error al cifrar nombre de perfil personal: %v | user_id=%d", err, user.ID)
		return nil, fmt.Errorf("error al cifrar perfil personal para el usuario: %w", err)
	}
	encAlias, err := r.cipher.EncryptOptional(crmcrypto.FieldContext("persona", "alias", user.ID), user.Alias)
	if err != nil {
		log.Printf("[REPO:User.Create] Error al cifrar alias de perfil personal: %v | user_id=%d", err, user.ID)
		return nil, fmt.Errorf("error al cifrar perfil personal para el usuario: %w", err)
	}
	encEntorno, err := r.cipher.EncryptOptional(crmcrypto.FieldContext("persona", "entorno", user.ID), "Personal")
	if err != nil {
		log.Printf("[REPO:User.Create] Error al cifrar entorno de perfil personal: %v | user_id=%d", err, user.ID)
		return nil, fmt.Errorf("error al cifrar perfil personal para el usuario: %w", err)
	}
	encInfo, err := r.cipher.EncryptOptional(crmcrypto.FieldContext("persona", "informacion", user.ID), "Mi espacio de reflexiones y notas personales")
	if err != nil {
		log.Printf("[REPO:User.Create] Error al cifrar informacion de perfil personal: %v | user_id=%d", err, user.ID)
		return nil, fmt.Errorf("error al cifrar perfil personal para el usuario: %w", err)
	}

	queryPersona := `
		INSERT INTO persona (user_id, nombre, alias, entorno, informacion, es_yo)
		VALUES ($1, $2, $3, $4, $5, true)
	`
	_, err = tx.Exec(ctx, queryPersona, user.ID, encNombre, encAlias, encEntorno, encInfo)
	if err != nil {
		log.Printf("[REPO:User.Create] Error en SQL INSERT persona para usuario: %v | user_id=%d", err, user.ID)
		return nil, fmt.Errorf("error al crear perfil personal para el usuario: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		log.Printf("[REPO:User.Create] Error al confirmar transacción: %v | user_id=%d", err, user.ID)
		return nil, fmt.Errorf("error al confirmar creación de usuario: %w", err)
	}

	return &user, nil
}

// GetAll obtiene todos los usuarios de la base de datos
func (r *UserRepository) GetAll(ctx context.Context) ([]models.UserResponse, error) {
	query := "SELECT id, nombre, COALESCE(alias, ''), email, fecha_creacion FROM users WHERE eliminado = false"
	rows, err := r.db.Query(ctx, query)
	if err != nil {
		log.Printf("[REPO:User.GetAll] Error en SQL SELECT: %v", err)
		return nil, err
	}
	defer rows.Close()

	var users []models.UserResponse

	for rows.Next() {
		var u models.UserResponse
		err := rows.Scan(&u.ID, &u.Nombre, &u.Alias, &u.Email, &u.FechaCreacion)
		if err != nil {
			log.Printf("[REPO:User.GetAll] Error al escanear fila: %v", err)
			return nil, err
		}
		users = append(users, u)
	}

	if err = rows.Err(); err != nil {
		log.Printf("[REPO:User.GetAll] Error al iterar filas: %v", err)
		return nil, err
	}

	return users, nil
}

// seleccionar usuario por id
func (r *UserRepository) GetById(ctx context.Context, id int) (*models.UserResponse, error) {
	var user models.UserResponse
	query := "SELECT id, nombre, COALESCE(alias, ''), email, fecha_creacion FROM users WHERE id = $1 AND eliminado is false"
	err := r.db.QueryRow(ctx, query, id).Scan(
		&user.ID,
		&user.Nombre,
		&user.Alias,
		&user.Email,
		&user.FechaCreacion,
	)
	if err != nil {
		log.Printf("[REPO:User.GetById] Error en SQL SELECT: %v | id=%d", err, id)
		return nil, err
	}

	return &user, nil
}

func (r *UserRepository) GetByEmail(ctx context.Context, email string) (*models.User, error) {
	var user models.User

	query := "SELECT id, nombre, COALESCE(alias, ''), email, password, fecha_creacion FROM users WHERE email = $1 AND eliminado is false"

	err := r.db.QueryRow(ctx, query, email).Scan(
		&user.ID,
		&user.Nombre,
		&user.Alias,
		&user.Email,
		&user.Password,
		&user.FechaCreacion,
	)

	if err != nil {
		log.Printf("[REPO:User.GetByEmail] Error en SQL SELECT: %v | email=%s", err, email)
		return nil, err
	}

	return &user, nil
}

// eliminar user por id
// Delete marca al usuario como eliminado y revoca todas sus sesiones (refresh tokens).
func (r *UserRepository) Delete(ctx context.Context, id int) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return fmt.Errorf("error al iniciar transacción: %w", err)
	}
	defer tx.Rollback(ctx)

	result, err := tx.Exec(ctx, "UPDATE users SET eliminado = true WHERE id = $1 AND eliminado = false", id)
	if err != nil {
		log.Printf("[REPO:User.Delete] Error en SQL UPDATE: %v | id=%d", err, id)
		return err
	}
	if result.RowsAffected() == 0 {
		log.Printf("[REPO:User.Delete] Registro no encontrado o sin permisos | id=%d", id)
		return fmt.Errorf("%w: no se encontro el usuario con el id %d", ErrNoEncontrado, id)
	}

	if _, err := tx.Exec(ctx, "DELETE FROM refresh_tokens WHERE user_id = $1", id); err != nil {
		log.Printf("[REPO:User.Delete] Error al revocar sesiones: %v | id=%d", err, id)
		return err
	}
	return tx.Commit(ctx)
}

// IsActive indica si el usuario existe y no está eliminado. Lo usa el middleware de
// autenticación: un token válido de un usuario eliminado no debe dar acceso.
func (r *UserRepository) IsActive(ctx context.Context, id int) (bool, error) {
	var active bool
	err := r.db.QueryRow(ctx,
		"SELECT EXISTS (SELECT 1 FROM users WHERE id = $1 AND eliminado = false)", id).Scan(&active)
	return active, err
}

// Update user
func (r *UserRepository) Update(ctx context.Context, id int, req *models.UserUpdateRequest) (*models.UserResponse, error) {
	var user models.UserResponse

	query := `
	UPDATE users
	SET nombre  = $1, alias = NULLIF($2, ''), email = $3
	WHERE id  = $4 AND eliminado = false
	RETURNING id, nombre, COALESCE(alias, ''), email, fecha_creacion	
	`

	err := r.db.QueryRow(
		ctx,
		query,
		req.Nombre,
		req.Alias,
		req.Email,
		id,
	).Scan(
		&user.ID,
		&user.Nombre,
		&user.Alias,
		&user.Email,
		&user.FechaCreacion,
	)

	if err != nil {
		log.Printf("[REPO:User.Update] Error en SQL UPDATE: %v | id=%d", err, id)
		return nil, err
	}

	return &user, nil
}

// UpdatePasswordByEmail reemplaza el hash de la contraseña de un usuario activo.
// Devuelve cuántas filas cambió (0 si no existe el email).
func (r *UserRepository) UpdatePasswordByEmail(ctx context.Context, email, passwordHash string) (int64, error) {
	tag, err := r.db.Exec(ctx,
		`UPDATE users SET password = $1 WHERE email = $2 AND eliminado = false`,
		passwordHash, email)
	if err != nil {
		log.Printf("[REPO:User.UpdatePasswordByEmail] Error en SQL UPDATE: %v | email=%s", err, email)
		return 0, err
	}
	return tag.RowsAffected(), nil
}
