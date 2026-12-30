package repository

import (
	"cassandra/internal/crmcrypto"
	"cassandra/models"
	"context"
	"fmt"
	"log"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	tareaSelectColumns        = `id, nombre, COALESCE(descripcion, ''), COALESCE(comentario, ''), fecha_creacion, fecha_terminado, fecha_actualizacion, estado, COALESCE(prioridad, 'normal'), user_id, proyecto_id, tarea_padre_id, persona_id, fecha_inicio, fecha_limite, estimacion_min, tiempo_real_min`
	tareaSelectColumnsAliased = `t.id, t.nombre, COALESCE(t.descripcion, ''), COALESCE(t.comentario, ''), t.fecha_creacion, t.fecha_terminado, t.fecha_actualizacion, t.estado, COALESCE(t.prioridad, 'normal'), t.user_id, t.proyecto_id, t.tarea_padre_id, t.persona_id, t.fecha_inicio, t.fecha_limite, t.estimacion_min, t.tiempo_real_min`
)

const (
	fechaTerminadoSinCambio = iota
	fechaTerminadoCompletar
	fechaTerminadoLimpiar
)

type rowScanner interface {
	Scan(dest ...any) error
}

type TareasRepository struct {
	db     *pgxpool.Pool
	cipher *crmcrypto.Cipher
}

// NewTareasRepository crea el repositorio de tareas.
func NewTareasRepository(db *pgxpool.Pool) *TareasRepository {
	return &TareasRepository{db: db}
}

// WithCRMCipher configura el cifrador del CRM para descifrar persona_nombre en respuestas
// autenticadas de la API (nunca se usa en endpoints de integración MCP).
func (r *TareasRepository) WithCRMCipher(cipher *crmcrypto.Cipher) *TareasRepository {
	r.cipher = cipher
	return r
}

func scanTarea(row rowScanner, extras ...any) (models.TareaResponse, error) {
	var t models.TareaResponse
	dest := make([]any, 0, 17+len(extras))
	dest = append(dest,
		&t.ID,
		&t.Nombre,
		&t.Descripcion,
		&t.Comentario,
		&t.FechaCreacion,
		&t.FechaTerminado,
		&t.FechaActualizacion,
		&t.Estado,
		&t.Prioridad,
		&t.UserID,
		&t.ProjectID,
		&t.TareaPadreID,
		&t.PersonaID,
		&t.FechaInicio,
		&t.FechaLimite,
		&t.EstimacionMin,
		&t.TiempoRealMin,
	)
	dest = append(dest, extras...)
	return t, row.Scan(dest...)
}

func isEstadoCompletado(estado string) bool {
	return estado == "Terminado" || estado == "Completado"
}

func boolFlag(v *bool) bool {
	return v != nil && *v
}

// Create inserta una nueva tarea y resuelve persona_nombre cuando aplica.
func (r *TareasRepository) Create(ctx context.Context, req *models.TareaRequest) (*models.TareaResponse, error) {
	tarea, err := insertTarea(ctx, r.db, req)
	if err != nil {
		return nil, err
	}
	if tarea.PersonaID != nil && r.cipher != nil {
		var encNombre *string
		if err := r.db.QueryRow(ctx,
			`SELECT nombre FROM persona WHERE id = $1 AND user_id = $2 AND eliminado = false`,
			*tarea.PersonaID, req.UserID,
		).Scan(&encNombre); err == nil {
			if tarea.PersonaNombre, err = decryptPersonaNombreOpt(r.cipher, req.UserID, encNombre); err != nil {
				return nil, err
			}
		}
	}
	return tarea, nil
}

// El mismo INSERT sirve a la API y a la transacción idempotente de integración.
func insertTarea(ctx context.Context, db interface {
	QueryRow(context.Context, string, ...any) pgx.Row
}, req *models.TareaRequest) (*models.TareaResponse, error) {
	var fechaTerminado *time.Time
	if req.Estado != nil && isEstadoCompletado(*req.Estado) {
		now := time.Now()
		fechaTerminado = &now
	}

	prioridad := "normal"
	if req.Prioridad != nil && *req.Prioridad != "" {
		prioridad = *req.Prioridad
	}

	estado := "Abierto"
	if req.Estado != nil && *req.Estado != "" {
		estado = *req.Estado
	}

	query := `
		INSERT INTO tareas_proyectos (
			nombre,
			descripcion,
			comentario,
			user_id,
			estado,
			prioridad,
			proyecto_id,
			tarea_padre_id,
			persona_id,
			fecha_terminado,
			fecha_inicio,
			fecha_limite,
			estimacion_min,
			tiempo_real_min
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14)
		RETURNING ` + tareaSelectColumns

	tarea, err := scanTarea(db.QueryRow(
		ctx,
		query,
		req.Nombre,
		req.Descripcion,
		req.Comentario,
		req.UserID,
		estado,
		prioridad,
		req.ProjectID,
		req.TareaPadreID,
		req.PersonaID,
		fechaTerminado,
		req.FechaInicio,
		req.FechaLimite,
		req.EstimacionMin,
		req.TiempoRealMin,
	))
	if err != nil {
		log.Printf("[REPO:Tareas.Create] Error en SQL INSERT: %v | user_id=%d proyect_id=%d", err, req.UserID, req.ProjectID)
		return nil, err
	}
	return &tarea, nil
}

// GetAll obtiene todas las tareas de un usuario específico con filtro opcional por estado.
func (r *TareasRepository) GetAll(ctx context.Context, userID int, estadoFilter string) ([]models.TareaResponse, error) {
	query := `
		SELECT ` + tareaSelectColumnsAliased + `,
			COALESCE(p.nombre, '') AS proyecto_nombre,
			pe.nombre AS persona_nombre
		FROM tareas_proyectos t
		LEFT JOIN proyectos p ON p.id = t.proyecto_id AND p.user_id = t.user_id
		LEFT JOIN persona pe ON pe.id = t.persona_id AND pe.user_id = t.user_id AND pe.eliminado = false
		WHERE t.user_id = $1
		  AND t.eliminado = false
		  AND ($2 = '' OR t.estado ILIKE $2)
		ORDER BY t.id ASC
	`

	rows, err := r.db.Query(ctx, query, userID, estadoFilter)
	if err != nil {
		log.Printf("[REPO:Tareas.GetAll] Error en SQL SELECT: %v | user_id=%d", err, userID)
		return nil, err
	}
	defer rows.Close()

	var tareas []models.TareaResponse
	for rows.Next() {
		var proyectoNombre, encPersonaNombre *string
		tarea, err := scanTarea(rows, &proyectoNombre, &encPersonaNombre)
		if err != nil {
			log.Printf("[REPO:Tareas.GetAll] Error al escanear fila: %v | user_id=%d", err, userID)
			return nil, err
		}
		tarea.ProyectoNombre = proyectoNombre
		if tarea.PersonaNombre, err = decryptPersonaNombreOpt(r.cipher, userID, encPersonaNombre); err != nil {
			return nil, err
		}
		tareas = append(tareas, tarea)
	}

	if err = rows.Err(); err != nil {
		log.Printf("[REPO:Tareas.GetAll] Error al iterar filas: %v | user_id=%d", err, userID)
		return nil, err
	}

	return tareas, nil
}

// GetByPersonaID obtiene todas las tareas activas vinculadas a un contacto del CRM.
func (r *TareasRepository) GetByPersonaID(ctx context.Context, personaID int, userID int) ([]models.TareaResponse, error) {
	query := `
		SELECT ` + tareaSelectColumnsAliased + `,
			COALESCE(p.nombre, '') AS proyecto_nombre,
			pe.nombre AS persona_nombre
		FROM tareas_proyectos t
		LEFT JOIN proyectos p ON p.id = t.proyecto_id AND p.user_id = t.user_id
		LEFT JOIN persona pe ON pe.id = t.persona_id AND pe.user_id = t.user_id AND pe.eliminado = false
		WHERE t.user_id = $1
		  AND t.persona_id = $2
		  AND t.eliminado = false
		ORDER BY
			CASE WHEN t.estado IN ('Terminado', 'Completado') THEN 1 ELSE 0 END ASC,
			CASE WHEN t.estado = 'Bloqueado' THEN 0 ELSE 1 END ASC,
			t.id DESC
	`

	rows, err := r.db.Query(ctx, query, userID, personaID)
	if err != nil {
		log.Printf("[REPO:Tareas.GetByPersonaID] Error en SQL SELECT: %v | persona_id=%d user_id=%d", err, personaID, userID)
		return nil, err
	}
	defer rows.Close()

	tareas := make([]models.TareaResponse, 0)
	for rows.Next() {
		var proyectoNombre, encPersonaNombre *string
		tarea, err := scanTarea(rows, &proyectoNombre, &encPersonaNombre)
		if err != nil {
			return nil, err
		}
		tarea.ProyectoNombre = proyectoNombre
		if tarea.PersonaNombre, err = decryptPersonaNombreOpt(r.cipher, userID, encPersonaNombre); err != nil {
			return nil, err
		}
		tareas = append(tareas, tarea)
	}
	if err = rows.Err(); err != nil {
		return nil, err
	}
	return tareas, nil
}

// GetByProyectoID obtiene las tareas de un proyecto pertenecientes a un usuario agrupadas jerárquicamente con sus subtareas.
func (r *TareasRepository) GetByProyectoID(ctx context.Context, proyectoID int, userID int) ([]models.TareaResponse, error) {
	query := `
		SELECT ` + tareaSelectColumnsAliased + `,
			pe.nombre AS persona_nombre
		FROM tareas_proyectos t
		LEFT JOIN persona pe ON pe.id = t.persona_id AND pe.user_id = t.user_id AND pe.eliminado = false
		WHERE t.proyecto_id = $1
		  AND t.user_id = $2
		  AND t.eliminado = false
		ORDER BY t.id DESC
	`

	rows, err := r.db.Query(ctx, query, proyectoID, userID)
	if err != nil {
		log.Printf("[REPO:Tareas.GetByProyectoID] Error en SQL SELECT: %v | proyecto_id=%d user_id=%d", err, proyectoID, userID)
		return nil, err
	}
	defer rows.Close()

	var todas []models.TareaResponse
	for rows.Next() {
		var encPersonaNombre *string
		tarea, err := scanTarea(rows, &encPersonaNombre)
		if err != nil {
			log.Printf("[REPO:Tareas.GetByProyectoID] Error al escanear fila: %v | proyecto_id=%d user_id=%d", err, proyectoID, userID)
			return nil, err
		}
		if tarea.PersonaNombre, err = decryptPersonaNombreOpt(r.cipher, userID, encPersonaNombre); err != nil {
			return nil, err
		}
		todas = append(todas, tarea)
	}

	if err = rows.Err(); err != nil {
		log.Printf("[REPO:Tareas.GetByProyectoID] Error al iterar filas: %v | proyecto_id=%d user_id=%d", err, proyectoID, userID)
		return nil, err
	}

	return buildTareaHierarchy(todas), nil
}

// buildTareaHierarchy agrupa las subtareas dentro de sus tareas padre y promueve subtareas huérfanas como principales.
func buildTareaHierarchy(todas []models.TareaResponse) []models.TareaResponse {
	tareaMap := make(map[int]*models.TareaResponse, len(todas))
	for i := range todas {
		todas[i].Subtareas = []models.TareaResponse{}
		tareaMap[todas[i].ID] = &todas[i]
	}

	for _, t := range todas {
		if t.TareaPadreID != nil {
			if padre, ok := tareaMap[*t.TareaPadreID]; ok {
				padre.Subtareas = append(padre.Subtareas, t)
			}
		}
	}

	var principales []models.TareaResponse
	for _, t := range todas {
		if t.TareaPadreID == nil {
			principales = append(principales, *tareaMap[t.ID])
		} else if _, ok := tareaMap[*t.TareaPadreID]; !ok {
			principales = append(principales, *tareaMap[t.ID])
		}
	}

	return principales
}

// GetByID obtiene una tarea específica validando que le pertenezca al usuario con sus subtareas.
func (r *TareasRepository) GetByID(ctx context.Context, id int, userID int) (*models.TareaResponse, error) {
	query := `
		SELECT ` + tareaSelectColumnsAliased + `,
			pe.nombre AS persona_nombre
		FROM tareas_proyectos t
		LEFT JOIN persona pe ON pe.id = t.persona_id AND pe.user_id = t.user_id AND pe.eliminado = false
		WHERE t.id = $1
		  AND t.user_id = $2
		  AND t.eliminado = false
	`

	var encPersonaNombre *string
	tarea, err := scanTarea(r.db.QueryRow(ctx, query, id, userID), &encPersonaNombre)
	if err != nil {
		log.Printf("[REPO:Tareas.GetByID] Error en SQL SELECT: %v | id=%d user_id=%d", err, id, userID)
		return nil, err
	}
	if tarea.PersonaNombre, err = decryptPersonaNombreOpt(r.cipher, userID, encPersonaNombre); err != nil {
		return nil, err
	}

	subtareas, err := r.getSubtareas(ctx, id, userID)
	if err != nil {
		return nil, err
	}
	tarea.Subtareas = subtareas

	return &tarea, nil
}

func (r *TareasRepository) getSubtareas(ctx context.Context, tareaID, userID int) ([]models.TareaResponse, error) {
	subQuery := `
		SELECT ` + tareaSelectColumnsAliased + `,
			pe.nombre AS persona_nombre
		FROM tareas_proyectos t
		LEFT JOIN persona pe ON pe.id = t.persona_id AND pe.user_id = t.user_id AND pe.eliminado = false
		WHERE t.tarea_padre_id = $1
		  AND t.user_id = $2
		  AND t.eliminado = false
		ORDER BY t.id ASC
	`

	rows, err := r.db.Query(ctx, subQuery, tareaID, userID)
	if err != nil {
		log.Printf("[REPO:Tareas.GetByID] Error en SQL SELECT de subtareas: %v | tarea_id=%d", err, tareaID)
		return nil, err
	}
	defer rows.Close()

	var subtareas []models.TareaResponse
	var skippedScanErr bool
	for rows.Next() {
		var encPersonaNombre *string
		sub, err := scanTarea(rows, &encPersonaNombre)
		if err != nil {
			log.Printf("[REPO:Tareas.GetByID] Error al leer subtarea: %v | tarea_id=%d", err, tareaID)
			skippedScanErr = true
			continue
		}
		if sub.PersonaNombre, err = decryptPersonaNombreOpt(r.cipher, userID, encPersonaNombre); err != nil {
			return nil, err
		}
		subtareas = append(subtareas, sub)
	}

	if err := rows.Err(); err != nil {
		log.Printf("[REPO:Tareas.GetByID] Error iterando subtareas: %v | tarea_id=%d", err, tareaID)
		if !skippedScanErr {
			return nil, err
		}
	}

	return subtareas, nil
}

// Update actualiza una tarea usando COALESCE y asegurando la pertenencia del usuario.
func (r *TareasRepository) Update(ctx context.Context, id int, userID int, req *models.TareaUpdateRequest) (*models.TareaUpdateResponse, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("error al iniciar transacción: %w", err)
	}
	defer tx.Rollback(ctx)
	tarea, err := updateTarea(ctx, tx, id, userID, req)
	if err != nil {
		return nil, err
	}
	if tarea.PersonaID != nil && r.cipher != nil {
		var encNombre *string
		if err := tx.QueryRow(ctx,
			`SELECT nombre FROM persona WHERE id = $1 AND user_id = $2 AND eliminado = false`,
			*tarea.PersonaID, userID,
		).Scan(&encNombre); err == nil {
			if tarea.PersonaNombre, err = decryptPersonaNombreOpt(r.cipher, userID, encNombre); err != nil {
				return nil, err
			}
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return tarea, nil
}

// updateTarea aplica la actualización dentro de tx (también la usa la integración MCP).
func updateTarea(ctx context.Context, tx pgx.Tx, id int, userID int, req *models.TareaUpdateRequest) (*models.TareaUpdateResponse, error) {
	var tarea models.TareaUpdateResponse
	modoFechaTerminado := fechaTerminadoSinCambio
	if req.Estado != nil {
		if isEstadoCompletado(*req.Estado) {
			modoFechaTerminado = fechaTerminadoCompletar
		} else {
			modoFechaTerminado = fechaTerminadoLimpiar
		}
	}

	query := `
		UPDATE tareas_proyectos
		SET nombre = COALESCE(@nombre, nombre),
			descripcion = COALESCE(@descripcion, descripcion),
			comentario = COALESCE(@comentario, comentario),
			estado = COALESCE(@estado, estado),
			prioridad = COALESCE(@prioridad, prioridad),
			eliminado = COALESCE(@eliminado, eliminado),
			tarea_padre_id = COALESCE(@tarea_padre_id, tarea_padre_id),
			persona_id = CASE WHEN @clear_persona_id THEN NULL ELSE COALESCE(@persona_id, persona_id) END,
			fecha_inicio = CASE WHEN @clear_fecha_inicio THEN NULL ELSE COALESCE(@fecha_inicio, fecha_inicio) END,
			fecha_limite = CASE WHEN @clear_fecha_limite THEN NULL ELSE COALESCE(@fecha_limite, fecha_limite) END,
			estimacion_min = CASE WHEN @clear_estimacion THEN NULL ELSE COALESCE(@estimacion_min, estimacion_min) END,
			tiempo_real_min = CASE WHEN @clear_tiempo_real THEN NULL ELSE COALESCE(@tiempo_real_min, tiempo_real_min) END,
			fecha_terminado = CASE
				WHEN @modo_fecha_terminado = 1 THEN COALESCE(fecha_terminado, NOW())
				WHEN @modo_fecha_terminado = 2 THEN NULL
				ELSE fecha_terminado
			END
		WHERE id = @id AND user_id = @user_id AND eliminado = false
		RETURNING id, nombre, COALESCE(descripcion, ''), COALESCE(comentario, ''), estado, COALESCE(prioridad, 'normal'), fecha_terminado, eliminado, tarea_padre_id, persona_id, fecha_inicio, fecha_limite, estimacion_min, tiempo_real_min
	`

	args := pgx.NamedArgs{
		"nombre":               req.Nombre,
		"descripcion":          req.Descripcion,
		"comentario":           req.Comentario,
		"estado":               req.Estado,
		"prioridad":            req.Prioridad,
		"eliminado":            req.Eliminado,
		"tarea_padre_id":       req.TareaPadreID,
		"clear_persona_id":     boolFlag(req.ClearPersonaID),
		"persona_id":           req.PersonaID,
		"modo_fecha_terminado": modoFechaTerminado,
		"id":                   id,
		"user_id":              userID,
		"clear_fecha_inicio":   boolFlag(req.ClearFechaInicio),
		"fecha_inicio":         req.FechaInicio,
		"clear_fecha_limite":   boolFlag(req.ClearFechaLimite),
		"fecha_limite":         req.FechaLimite,
		"clear_estimacion":     boolFlag(req.ClearEstimacion),
		"estimacion_min":       req.EstimacionMin,
		"clear_tiempo_real":    boolFlag(req.ClearTiempoReal),
		"tiempo_real_min":      req.TiempoRealMin,
	}

	err := tx.QueryRow(ctx, query, args).Scan(
		&tarea.ID,
		&tarea.Nombre,
		&tarea.Descripcion,
		&tarea.Comentario,
		&tarea.Estado,
		&tarea.Prioridad,
		&tarea.FechaTerminado,
		&tarea.Eliminado,
		&tarea.TareaPadreID,
		&tarea.PersonaID,
		&tarea.FechaInicio,
		&tarea.FechaLimite,
		&tarea.EstimacionMin,
		&tarea.TiempoRealMin,
	)
	if err != nil {
		log.Printf("[REPO:Tareas.Update] Error en SQL UPDATE: %v | id=%d user_id=%d", err, id, userID)
		return nil, err
	}

	if modoFechaTerminado == fechaTerminadoCompletar {
		_, err = tx.Exec(ctx, `
			UPDATE tareas_proyectos
			SET estado = $1, fecha_terminado = COALESCE(fecha_terminado, NOW())
			WHERE tarea_padre_id = $2 AND user_id = $3 AND eliminado = false
			  AND estado NOT IN ('Terminado', 'Completado')`,
			*tarea.Estado, id, userID)
		if err != nil {
			log.Printf("[REPO:Tareas.Update] Error al completar subtareas: %v | id=%d user_id=%d", err, id, userID)
			return nil, err
		}
	}

	return &tarea, nil
}

// Delete realiza el borrado lógico de una tarea asegurando la pertenencia del usuario.
func (r *TareasRepository) Delete(ctx context.Context, id int, userID int) error {
	query := `
		UPDATE tareas_proyectos
		SET eliminado = true
		WHERE id = $1 AND user_id = $2 AND eliminado = false
	`

	res, err := r.db.Exec(ctx, query, id, userID)
	if err != nil {
		log.Printf("[REPO:Tareas.Delete] Error en SQL UPDATE: %v | id=%d user_id=%d", err, id, userID)
		return err
	}

	if res.RowsAffected() == 0 {
		log.Printf("[REPO:Tareas.Delete] Registro no encontrado o sin permisos | id=%d user_id=%d", id, userID)
		return fmt.Errorf("%w: no se encontró la tarea o no tienes permisos para eliminarla", ErrNoEncontrado)
	}

	return nil
}
