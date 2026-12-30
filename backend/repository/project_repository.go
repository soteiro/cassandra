package repository

import (
	"cassandra/internal/crmcrypto"
	"cassandra/models"
	"context"
	"fmt"
	"log"

	"github.com/jackc/pgx/v5/pgxpool"
)

type ProjectRepository struct {
	db     *pgxpool.Pool
	cipher *crmcrypto.Cipher
}

// constructor del repo proyectos
func NewProjectRepository(db *pgxpool.Pool) *ProjectRepository {
	return &ProjectRepository{db: db}
}

// WithCRMCipher configura el cifrador del CRM para descifrar persona_nombre en respuestas
// autenticadas de la API (nunca se usa en endpoints de integración MCP).
func (r *ProjectRepository) WithCRMCipher(cipher *crmcrypto.Cipher) *ProjectRepository {
	r.cipher = cipher
	return r
}

func decryptPersonaNombreOpt(cipher *crmcrypto.Cipher, userID int, enc *string) (*string, error) {
	if enc == nil || *enc == "" || cipher == nil {
		return nil, nil
	}
	plain, err := cipher.Decrypt(crmcrypto.FieldContext("persona", "nombre", userID), *enc)
	if err != nil {
		return nil, err
	}
	return &plain, nil
}

// crear un proyecto
func (r *ProjectRepository) Create(ctx context.Context, req *models.ProjectRequest) (*models.ProjectResponse, error) {
	var project models.ProjectResponse
	var encPersonaNombre *string
	query := `
		WITH inserted AS (
			INSERT INTO proyectos (
				nombre, descripcion, comentario, user_id, por_que, para_que, criterio_finalizacion,
				prioridad, fecha_limite, proyecto_padre_id, premortem, fecha_inicio, estado, fecha_terminado,
				persona_id
			)
			VALUES (
				$1, $2, $3, $4, $5, $6, $7,
				$8, $9, $10, NULLIF($11, ''), $12, $13, CASE WHEN $14 THEN NOW() ELSE NULL END,
				$15
			)
			RETURNING *
		)
		SELECT
			p.id, p.nombre, COALESCE(p.descripcion, ''), COALESCE(p.comentario, ''), p.fecha_creacion, p.fecha_terminado,
			p.fecha_actualizacion, COALESCE(p.estado, ''), COALESCE(p.por_que, ''), COALESCE(p.para_que, ''), COALESCE(p.criterio_finalizacion, ''),
			COALESCE(p.premortem, ''), COALESCE(p.prioridad, ''), p.fecha_limite, p.fecha_inicio,
			p.proyecto_padre_id, p.persona_id, pe.nombre
		FROM inserted p
		LEFT JOIN persona pe ON pe.id = p.persona_id AND pe.user_id = p.user_id AND pe.eliminado = false
	`

	if req.Prioridad == "" {
		req.Prioridad = "Media"
	}
	estado := req.Estado
	if estado == "" {
		estado = models.ProjectEstadoNoListado
	}

	err := r.db.QueryRow(
		ctx,
		query,
		req.Nombre,
		req.Descripcion,
		req.Comentario,
		req.UserID,
		req.PorQue,
		req.ParaQue,
		req.CriterioFinalizacion,
		req.Prioridad,
		req.FechaLimite,
		req.ProyectoPadreID,
		req.Premortem,
		req.FechaInicio,
		estado,
		estado == models.ProjectEstadoCompletado,
		req.PersonaID,
	).Scan(
		&project.ID,
		&project.Nombre,
		&project.Descripcion,
		&project.Comentario,
		&project.FechaCreacion,
		&project.FechaTerminado,
		&project.FechaActualizacion,
		&project.Estado,
		&project.PorQue,
		&project.ParaQue,
		&project.CriterioFinalizacion,
		&project.Premortem,
		&project.Prioridad,
		&project.FechaLimite,
		&project.FechaInicio,
		&project.ProyectoPadreID,
		&project.PersonaID,
		&encPersonaNombre,
	)

	if err != nil {
		log.Printf("[REPO:Proyect.Create] Error en SQL INSERT: %v | user_id=%d", err, req.UserID)
		return nil, err
	}
	if project.PersonaNombre, err = decryptPersonaNombreOpt(r.cipher, req.UserID, encPersonaNombre); err != nil {
		log.Printf("[REPO:Proyect.Create] Error descifrando persona_nombre: %v | user_id=%d", err, req.UserID)
		return nil, err
	}
	return &project, nil
}

const projectSelectFull = `
	SELECT
		p.id,
		p.nombre,
		COALESCE(p.descripcion, ''),
		COALESCE(p.comentario, ''),
		p.fecha_creacion,
		p.fecha_terminado,
		p.fecha_actualizacion,
		COALESCE(p.estado, ''),
		COALESCE(p.por_que, ''),
		COALESCE(p.para_que, ''),
		COALESCE(p.criterio_finalizacion, ''),
		COALESCE(p.premortem, ''),
		COALESCE(p.prioridad, ''),
		p.fecha_limite,
		p.fecha_inicio,
		p.proyecto_padre_id,
		p.persona_id,
		pe.nombre,
		(SELECT COUNT(*) FROM proyectos sub WHERE sub.proyecto_padre_id = p.id AND sub.user_id = p.user_id AND sub.eliminado = false) as subproyectos_count,
		padre.nombre as nombre_padre,
		(SELECT max(e.ocurrido_en) FROM eventos e WHERE e.user_id = p.user_id AND e.proyecto_id = p.id) as ultima_actividad
	FROM proyectos p
	LEFT JOIN proyectos padre ON p.proyecto_padre_id = padre.id AND padre.user_id = p.user_id
	LEFT JOIN persona pe ON pe.id = p.persona_id AND pe.user_id = p.user_id AND pe.eliminado = false
`

func (r *ProjectRepository) scanProjectResponse(scan func(dest ...any) error, userID int) (models.ProjectResponse, error) {
	var p models.ProjectResponse
	var encPersonaNombre *string
	err := scan(
		&p.ID,
		&p.Nombre,
		&p.Descripcion,
		&p.Comentario,
		&p.FechaCreacion,
		&p.FechaTerminado,
		&p.FechaActualizacion,
		&p.Estado,
		&p.PorQue,
		&p.ParaQue,
		&p.CriterioFinalizacion,
		&p.Premortem,
		&p.Prioridad,
		&p.FechaLimite,
		&p.FechaInicio,
		&p.ProyectoPadreID,
		&p.PersonaID,
		&encPersonaNombre,
		&p.SubproyectosCount,
		&p.NombrePadre,
		&p.UltimaActividad,
	)
	if err != nil {
		return p, err
	}
	if p.PersonaNombre, err = decryptPersonaNombreOpt(r.cipher, userID, encPersonaNombre); err != nil {
		return p, err
	}
	return p, nil
}

func (r *ProjectRepository) GetAll(ctx context.Context, UserID int) ([]models.ProjectResponse, error) {
	query := projectSelectFull + `
	WHERE p.user_id = $1
	  AND p.eliminado IS false
	ORDER BY p.id DESC
	`

	rows, err := r.db.Query(ctx, query, UserID)
	if err != nil {
		log.Printf("[REPO:Proyect.GetAll] Error en SQL SELECT: %v | user_id=%d", err, UserID)
		return nil, err
	}
	defer rows.Close()

	var projects []models.ProjectResponse
	for rows.Next() {
		p, err := r.scanProjectResponse(rows.Scan, UserID)
		if err != nil {
			log.Printf("[REPO:Proyect.GetAll] Error al escanear fila: %v | user_id=%d", err, UserID)
			return nil, err
		}
		projects = append(projects, p)
	}
	if err = rows.Err(); err != nil {
		log.Printf("[REPO:Proyect.GetAll] Error al iterar filas: %v | user_id=%d", err, UserID)
		return nil, err
	}
	return projects, nil
}

func (r *ProjectRepository) GetByPersonaID(ctx context.Context, personaID int, userID int) ([]models.ProjectResponse, error) {
	query := projectSelectFull + `
	WHERE p.user_id = $1
	  AND p.persona_id = $2
	  AND p.eliminado IS false
	ORDER BY (p.estado IN ('Completado', 'Cancelado', 'Legacy')), p.id DESC
	`

	rows, err := r.db.Query(ctx, query, userID, personaID)
	if err != nil {
		log.Printf("[REPO:Proyect.GetByPersonaID] Error en SQL SELECT: %v | persona_id=%d user_id=%d", err, personaID, userID)
		return nil, err
	}
	defer rows.Close()

	projects := make([]models.ProjectResponse, 0)
	for rows.Next() {
		p, err := r.scanProjectResponse(rows.Scan, userID)
		if err != nil {
			log.Printf("[REPO:Proyect.GetByPersonaID] Error al escanear fila: %v | persona_id=%d user_id=%d", err, personaID, userID)
			return nil, err
		}
		projects = append(projects, p)
	}
	if err = rows.Err(); err != nil {
		return nil, err
	}
	return projects, nil
}

func (r *ProjectRepository) GetSubproyectos(ctx context.Context, parentID int, userID int) ([]models.ProjectResponse, error) {
	query := projectSelectFull + `
	WHERE p.proyecto_padre_id = $1
	  AND p.user_id = $2
	  AND p.eliminado IS false
	ORDER BY p.id ASC
	`

	rows, err := r.db.Query(ctx, query, parentID, userID)
	if err != nil {
		log.Printf("[REPO:Proyect.GetSubproyectos] Error en SQL SELECT: %v | parent_id=%d user_id=%d", err, parentID, userID)
		return nil, err
	}
	defer rows.Close()

	var projects []models.ProjectResponse
	for rows.Next() {
		p, err := r.scanProjectResponse(rows.Scan, userID)
		if err != nil {
			log.Printf("[REPO:Proyect.GetSubproyectos] Error al escanear fila: %v | parent_id=%d user_id=%d", err, parentID, userID)
			return nil, err
		}
		projects = append(projects, p)
	}
	if err = rows.Err(); err != nil {
		log.Printf("[REPO:Proyect.GetSubproyectos] Error al iterar filas: %v | parent_id=%d user_id=%d", err, parentID, userID)
		return nil, err
	}
	return projects, nil
}

func (r *ProjectRepository) Delete(ctx context.Context, id int, user_id int) (*models.ProjectResponse, error) {
	query := `
	UPDATE proyectos
	SET eliminado = true
	WHERE id = $1
	AND user_id = $2
	`

	res, err := r.db.Exec(ctx, query, id, user_id)
	if err != nil {
		log.Printf("[REPO:Proyect.Delete] Error en SQL UPDATE: %v | id=%d user_id=%d", err, id, user_id)
		return nil, err
	}
	if res.RowsAffected() == 0 {
		log.Printf("[REPO:Proyect.Delete] Registro no encontrado o sin permisos | id=%d user_id=%d", id, user_id)
		return nil, fmt.Errorf("%w: no se encontro el proyecto con id: %d", ErrNoEncontrado, id)
	}

	return nil, nil
}

func (r *ProjectRepository) GetById(ctx context.Context, id int, userID int) (*models.ProjectResponse, error) {
	query := projectSelectFull + `
	WHERE p.id = $1
	  AND p.user_id = $2
	  AND p.eliminado IS false
	`
	p, err := r.scanProjectResponse(r.db.QueryRow(ctx, query, id, userID).Scan, userID)
	if err != nil {
		log.Printf("[REPO:Proyect.GetById] Error en SQL SELECT: %v | id=%d user_id=%d", err, id, userID)
		return nil, err
	}
	return &p, nil
}

// Update con COALESCE
func (r *ProjectRepository) Update(ctx context.Context, id int, userID int, req *models.ProjectUpdateRequest) (*models.ProjectUpdateResponse, error) {
	var p models.ProjectUpdateResponse
	var encPersonaNombre *string
	var modoFechaTerminado int // 0 = no change, 1 = completado (NOW si null), 2 = reabierto (NULL)
	if req.Estado != nil {
		if *req.Estado == "Completado" || *req.Estado == "Terminado" {
			modoFechaTerminado = 1
		} else {
			modoFechaTerminado = 2
		}
	}

	query := `
		WITH updated AS (
			UPDATE proyectos
			SET
				nombre = COALESCE($1, nombre),
				descripcion = COALESCE($2, descripcion),
				comentario = COALESCE($3, comentario),
				estado = COALESCE($4, estado),
				por_que = COALESCE($5, por_que),
				para_que = COALESCE($6, para_que),
				criterio_finalizacion = COALESCE($7, criterio_finalizacion),
				prioridad = COALESCE($8, prioridad),
				fecha_limite = CASE WHEN $16 THEN NULL ELSE COALESCE($9, fecha_limite) END,
				fecha_inicio = CASE WHEN $15 THEN NULL ELSE COALESCE($17, fecha_inicio) END,
				proyecto_padre_id = COALESCE($10, proyecto_padre_id),
				persona_id = CASE WHEN $19 THEN NULL ELSE COALESCE($18, persona_id) END,
				premortem = COALESCE($14, premortem),
				fecha_terminado = CASE
					WHEN $11 = 1 THEN COALESCE(fecha_terminado, NOW())
					WHEN $11 = 2 THEN NULL
					ELSE fecha_terminado
				END
			WHERE id = $12
			AND user_id = $13
			AND eliminado = false
			RETURNING *
		)
		SELECT
			u.id, u.nombre, COALESCE(u.descripcion, ''), COALESCE(u.comentario, ''), COALESCE(u.estado, ''), u.fecha_terminado,
			COALESCE(u.por_que, ''), COALESCE(u.para_que, ''), COALESCE(u.criterio_finalizacion, ''), COALESCE(u.premortem, ''),
			COALESCE(u.prioridad, ''), u.fecha_limite, u.fecha_inicio, u.proyecto_padre_id,
			u.persona_id, pe.nombre
		FROM updated u
		LEFT JOIN persona pe ON pe.id = u.persona_id AND pe.user_id = u.user_id AND pe.eliminado = false
	`
	err := r.db.QueryRow(
		ctx,
		query,
		req.Nombre,
		req.Descripcion,
		req.Comentario,
		req.Estado,
		req.PorQue,
		req.ParaQue,
		req.CriterioFinalizacion,
		req.Prioridad,
		req.FechaLimite,
		req.ProyectoPadreID,
		modoFechaTerminado,
		id,
		userID,
		req.Premortem,
		req.ClearFechaInicio != nil && *req.ClearFechaInicio,
		req.ClearFechaLimite != nil && *req.ClearFechaLimite,
		req.FechaInicio,
		req.PersonaID,
		req.ClearPersonaID != nil && *req.ClearPersonaID,
	).Scan(
		&p.ID,
		&p.Nombre,
		&p.Descripcion,
		&p.Comentario,
		&p.Estado,
		&p.FechaTerminado,
		&p.PorQue,
		&p.ParaQue,
		&p.CriterioFinalizacion,
		&p.Premortem,
		&p.Prioridad,
		&p.FechaLimite,
		&p.FechaInicio,
		&p.ProyectoPadreID,
		&p.PersonaID,
		&encPersonaNombre,
	)

	if err != nil {
		log.Printf("[REPO:Proyect.Update] Error en SQL UPDATE: %v | id=%d user_id=%d", err, id, userID)
		return nil, err
	}
	if p.PersonaNombre, err = decryptPersonaNombreOpt(r.cipher, userID, encPersonaNombre); err != nil {
		log.Printf("[REPO:Proyect.Update] Error descifrando persona_nombre: %v | id=%d user_id=%d", err, id, userID)
		return nil, err
	}

	return &p, nil
}

// MaxProyectosIntegracion acota la respuesta de listar_proyectos.
const MaxProyectosIntegracion = 500

// ListIntegracion devuelve la ficha breve de los proyectos no eliminados del usuario.
// Nunca expone datos del CRM.
func (r *ProjectRepository) ListIntegracion(ctx context.Context, userID int, ids []int) ([]models.IntegrationProject, error) {
	rows, err := r.db.Query(ctx, `SELECT p.id, p.nombre, p.estado, p.prioridad,
		to_char((p.fecha_limite AT TIME ZONE 'UTC')::date,'YYYY-MM-DD'), p.proyecto_padre_id,
		(SELECT max(e.ocurrido_en) FROM eventos e WHERE e.user_id = p.user_id AND e.proyecto_id = p.id)
		FROM proyectos p
		WHERE p.user_id = $1 AND p.eliminado = false AND ($2::integer[] IS NULL OR p.id = ANY($2))
		ORDER BY (p.estado IN ('Completado','Cancelado','Legacy')), p.id DESC
		LIMIT $3`, userID, ids, MaxProyectosIntegracion)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []models.IntegrationProject{}
	for rows.Next() {
		var p models.IntegrationProject
		if err := rows.Scan(&p.ID, &p.Nombre, &p.Estado, &p.Prioridad, &p.FechaLimite, &p.ProyectoPadreID, &p.UltimaActividad); err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}
