package models

import "time"

const (
	ProjectEstadoIdea          = "Idea"
	ProjectEstadoNoListado     = "No Listado"
	ProjectEstadoPendiente     = "Pendiente"
	ProjectEstadoEnProceso     = "En Proceso"
	ProjectEstadoPausado       = "Pausado"
	ProjectEstadoMantenimiento = "Mantenimiento"
	ProjectEstadoLegacy        = "Legacy"
	ProjectEstadoCompletado    = "Completado"
	ProjectEstadoCancelado     = "Cancelado"
)

// IsValidProjectEstado indica si el estado está permitido por proyectos_estado_check.
func IsValidProjectEstado(estado string) bool {
	switch estado {
	case ProjectEstadoIdea,
		ProjectEstadoNoListado,
		ProjectEstadoPendiente,
		ProjectEstadoEnProceso,
		ProjectEstadoPausado,
		ProjectEstadoMantenimiento,
		ProjectEstadoLegacy,
		ProjectEstadoCompletado,
		ProjectEstadoCancelado:
		return true
	}
	return false
}

// IsProjectEstadoQuieto indica si el proyecto está quieto a propósito para revisión y analíticas
// (no dispara alertas de estancamiento ni desalineación).
func IsProjectEstadoQuieto(estado string) bool {
	switch estado {
	case ProjectEstadoIdea,
		ProjectEstadoPausado,
		ProjectEstadoMantenimiento,
		ProjectEstadoLegacy,
		ProjectEstadoCompletado,
		ProjectEstadoCancelado:
		return true
	}
	return false
}

// definir la entidad completa
type Projects struct {
	ID                   int        `json:"id"`
	Nombre               string     `json:"nombre"`
	FechaCreacion        time.Time  `json:"fecha_creacion"`
	FechaTerminado       *time.Time `json:"fecha_terminado,omitempty"`
	Eliminado            bool       `json:"eliminado"`
	Descripcion          string     `json:"descripcion"`
	Comentario           string     `json:"comentario"`
	UserID               int        `json:"user_id"`
	Estado               string     `json:"estado"`
	PorQue               string     `json:"por_que"`
	ParaQue              string     `json:"para_que"`
	CriterioFinalizacion string     `json:"criterio_finalizacion"`
	// Pre-mortem: "¿por qué podría fracasar?", escrito al crear el proyecto.
	Premortem       string     `json:"premortem"`
	Prioridad       string     `json:"prioridad"`
	FechaLimite     *time.Time `json:"fecha_limite"`
	FechaInicio     *time.Time `json:"fecha_inicio"`
	ProyectoPadreID *int       `json:"proyecto_padre_id"`
	PersonaID       *int       `json:"persona_id,omitempty"`
}

// definir los datos que se espera recibir la creacion de un proyecto
type ProjectRequest struct {
	Nombre               string     `json:"nombre"`
	Descripcion          string     `json:"descripcion"`
	Comentario           string     `json:"comentario"`
	Estado               string     `json:"estado,omitempty"`
	UserID               int        `json:"user_id"`
	PorQue               string     `json:"por_que"`
	ParaQue              string     `json:"para_que"`
	CriterioFinalizacion string     `json:"criterio_finalizacion"`
	Premortem            string     `json:"premortem"`
	Prioridad            string     `json:"prioridad"`
	FechaLimite          *time.Time `json:"fecha_limite"`
	FechaInicio          *time.Time `json:"fecha_inicio"`
	ProyectoPadreID      *int       `json:"proyecto_padre_id"`
	PersonaID            *int       `json:"persona_id,omitempty"`
}

// datos que devuelva la creacion de un proyecto
type ProjectResponse struct {
	ID                   int        `json:"id"`
	Nombre               string     `json:"nombre"`
	Descripcion          string     `json:"descripcion"`
	Comentario           string     `json:"comentario"`
	FechaCreacion        time.Time  `json:"fecha_creacion"`
	FechaTerminado       *time.Time `json:"fecha_terminado,omitempty"`
	FechaActualizacion   *time.Time `json:"fecha_actualizacion,omitempty"`
	Estado               string     `json:"estado"`
	PorQue               string     `json:"por_que"`
	ParaQue              string     `json:"para_que"`
	CriterioFinalizacion string     `json:"criterio_finalizacion"`
	Premortem            string     `json:"premortem"`
	Prioridad            string     `json:"prioridad"`
	FechaLimite          *time.Time `json:"fecha_limite"`
	FechaInicio          *time.Time `json:"fecha_inicio"`
	ProyectoPadreID      *int       `json:"proyecto_padre_id"`
	PersonaID            *int       `json:"persona_id,omitempty"`
	PersonaNombre        *string    `json:"persona_nombre,omitempty"`
	SubproyectosCount    int        `json:"subproyectos_count"`
	NombrePadre          *string    `json:"nombre_padre,omitempty"`
	// Último evento del proyecto o de lo que cuelga de él (tareas, notas, documentos, logs).
	UltimaActividad *time.Time `json:"ultima_actividad,omitempty"`
}

// el * hace opcional el parametro
type ProjectUpdateRequest struct {
	Nombre               *string    `json:"nombre"`
	Descripcion          *string    `json:"descripcion"`
	Comentario           *string    `json:"comentario"`
	Estado               *string    `json:"estado"`
	PorQue               *string    `json:"por_que"`
	ParaQue              *string    `json:"para_que"`
	CriterioFinalizacion *string    `json:"criterio_finalizacion"`
	Premortem            *string    `json:"premortem"`
	Prioridad            *string    `json:"prioridad"`
	FechaLimite          *time.Time `json:"fecha_limite"`
	FechaInicio          *time.Time `json:"fecha_inicio"`
	ProyectoPadreID      *int       `json:"proyecto_padre_id"`
	PersonaID            *int       `json:"persona_id,omitempty"`
	ClearPersonaID       *bool      `json:"clear_persona_id,omitempty"`
	// true quita la fecha (con COALESCE no se puede mandar null).
	ClearFechaInicio *bool `json:"clear_fecha_inicio,omitempty"`
	ClearFechaLimite *bool `json:"clear_fecha_limite,omitempty"`
}

type ProjectUpdateResponse struct {
	ID                   int        `json:"id"`
	Nombre               string     `json:"nombre"`
	Descripcion          string     `json:"descripcion"`
	Comentario           string     `json:"comentario"`
	Estado               string     `json:"estado"`
	FechaTerminado       *time.Time `json:"fecha_terminado,omitempty"`
	PorQue               string     `json:"por_que"`
	ParaQue              string     `json:"para_que"`
	CriterioFinalizacion string     `json:"criterio_finalizacion"`
	Premortem            string     `json:"premortem"`
	Prioridad            string     `json:"prioridad"`
	FechaLimite          *time.Time `json:"fecha_limite"`
	FechaInicio          *time.Time `json:"fecha_inicio"`
	ProyectoPadreID      *int       `json:"proyecto_padre_id"`
	PersonaID            *int       `json:"persona_id,omitempty"`
	PersonaNombre        *string    `json:"persona_nombre,omitempty"`
}

// IntegrationProject es la ficha breve de un proyecto que ve una integración (listar_proyectos).
type IntegrationProject struct {
	ID              int        `json:"id"`
	Nombre          string     `json:"nombre"`
	Estado          string     `json:"estado"`
	Prioridad       string     `json:"prioridad"`
	FechaLimite     *string    `json:"fecha_limite"`
	ProyectoPadreID *int       `json:"proyecto_padre_id"`
	UltimaActividad *time.Time `json:"ultima_actividad"`
}

type IntegrationProjectList struct {
	Proyectos []IntegrationProject `json:"proyectos"`
	// TodosProyectos indica que la key también alcanza los proyectos que se creen después.
	TodosProyectos bool `json:"todos_proyectos"`
}
