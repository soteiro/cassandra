package models

import (
	"encoding/json"
	"time"
)

// Revision es una revisión semanal guardada.
type Revision struct {
	ID            int             `json:"id"`
	Nota          string          `json:"nota"`
	Resumen       json.RawMessage `json:"resumen"`
	FechaCreacion time.Time       `json:"fecha_creacion"`
}

type RevisionRequest struct {
	Nota    string          `json:"nota"`
	Resumen json.RawMessage `json:"resumen"`
}

// TareaEstancada: tarea abierta de un proyecto activo que no cambia hace días.
type TareaEstancada struct {
	ID                  int       `json:"id"`
	Nombre              string    `json:"nombre"`
	Estado              string    `json:"estado"`
	Prioridad           string    `json:"prioridad"`
	ProyectoID          int       `json:"proyecto_id"`
	ProyectoNombre      string    `json:"proyecto_nombre"`
	TareaPadreID        *int      `json:"tarea_padre_id,omitempty"`
	FechaActualizacion  time.Time `json:"fecha_actualizacion"`
	DiasSinCambios      int       `json:"dias_sin_cambios"`
	RevisionesSinAvance int       `json:"revisiones_sin_avance"`
}

// PulsoRevision agrupa los indicadores sistémicos para la revisión semanal.
type PulsoRevision struct {
	FlujoSemanal      []FlujoSemana         `json:"flujo_semanal"`
	WIP               PulsoWIP              `json:"wip"`
	Capacidad14d      PulsoCapacidad14d     `json:"capacidad_14d"`
	EsfuerzoProyectos []EsfuerzoProyectoSem `json:"esfuerzo_proyectos"`
}

type FlujoSemana struct {
	Desde        string `json:"desde"`
	Hasta        string `json:"hasta"`
	Creadas      int    `json:"creadas"`
	Terminadas   int    `json:"terminadas"`
	StockAbierto int    `json:"stock_abierto"`
}

type PulsoWIP struct {
	EnCurso       int               `json:"en_curso"`
	LimiteEnCurso int               `json:"limite_en_curso"`
	MasAntiguas   []TareaWIPAntigua `json:"mas_antiguas"`
}

type PulsoCapacidad14d struct {
	MinutosLibres              int `json:"minutos_libres"`
	MinutosEstimadosPendientes int `json:"minutos_estimados_pendientes"`
	TareasSinEstimacion        int `json:"tareas_sin_estimacion"`
}

type EsfuerzoProyectoSem struct {
	ProyectoID           int    `json:"proyecto_id"`
	Nombre               string `json:"nombre"`
	Prioridad            string `json:"prioridad"`
	TerminadasSemana     int    `json:"terminadas_semana"`
	MinutosBloquesSemana int    `json:"minutos_bloques_semana"`
}

// Preferencias del usuario que también le sirven al agente.
type Preferencias struct {
	// 0 = domingo … 6 = sábado.
	DiaRevision   int `json:"dia_revision"`
	LimiteEnCurso int `json:"limite_en_curso"`
	// Capa de deadlines oculta en el calendario.
	OcultarDeadlines bool `json:"ocultar_deadlines"`
}

type PreferenciasUpdate struct {
	DiaRevision      *int  `json:"dia_revision"`
	LimiteEnCurso    *int  `json:"limite_en_curso"`
	OcultarDeadlines *bool `json:"ocultar_deadlines"`
}
