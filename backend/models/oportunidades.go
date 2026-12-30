package models

import "time"

const (
	OportunidadEtapaExploracion      = "exploracion"
	OportunidadEtapaPropuestaEnviada = "propuesta_enviada"
	OportunidadEtapaNegociacion      = "negociacion"
	OportunidadEtapaGanada           = "ganada"
	OportunidadEtapaPerdida          = "perdida"
	OportunidadEtapaDescartada       = "descartada"
)

// IsValidOportunidadEtapa indica si etapa cumple oportunidades_etapa_check.
func IsValidOportunidadEtapa(etapa string) bool {
	switch etapa {
	case OportunidadEtapaExploracion,
		OportunidadEtapaPropuestaEnviada,
		OportunidadEtapaNegociacion,
		OportunidadEtapaGanada,
		OportunidadEtapaPerdida,
		OportunidadEtapaDescartada:
		return true
	}
	return false
}

// IsOportunidadCerrada indica si la oportunidad se encuentra en un estado terminal.
func IsOportunidadCerrada(etapa string) bool {
	switch etapa {
	case OportunidadEtapaGanada, OportunidadEtapaPerdida, OportunidadEtapaDescartada:
		return true
	}
	return false
}

// IsValidMotivoCierre indica si motivo_cierre cumple oportunidades_motivo_cierre_check.
func IsValidMotivoCierre(motivo string) bool {
	switch motivo {
	case "",
		"sin_seguimiento",
		"tarde_en_cotizar",
		"precio",
		"alcance",
		"eligieron_otro",
		"mal_fit",
		"timing",
		"valor_propuesta",
		"confianza_referido",
		"otro":
		return true
	}
	return false
}

// OportunidadRequest representa el payload para crear una oportunidad comercial.
type OportunidadRequest struct {
	UserID                  int     `json:"user_id"`
	PersonaID               int     `json:"persona_id"`
	ProyectoID              *int    `json:"proyecto_id,omitempty"`
	Titulo                  string  `json:"titulo"`
	Etapa                   string  `json:"etapa"`
	MontoEstimado           int     `json:"monto_estimado"`
	Origen                  string  `json:"origen"`
	ProximoSeguimientoFecha *string `json:"proximo_seguimiento_fecha"`
	ProximoSeguimientoNota  string  `json:"proximo_seguimiento_nota"`
	MotivoCierre            string  `json:"motivo_cierre"`
	AprendizajeCierre       string  `json:"aprendizaje_cierre"`
	Notas                   string  `json:"notas"`
	FechaInicio             *string `json:"fecha_inicio,omitempty"`
	FechaPropuesta          *string `json:"fecha_propuesta,omitempty"`
	FechaCierre             *string `json:"fecha_cierre,omitempty"`
}

// OportunidadResponse representa la respuesta de una oportunidad comercial.
type OportunidadResponse struct {
	ID                      int        `json:"id"`
	UserID                  int        `json:"user_id"`
	PersonaID               int        `json:"persona_id"`
	PersonaNombre           string     `json:"persona_nombre"`
	PersonaOrganizacion     string     `json:"persona_organizacion"`
	ProyectoID              *int       `json:"proyecto_id,omitempty"`
	ProyectoNombre          *string    `json:"proyecto_nombre,omitempty"`
	Titulo                  string     `json:"titulo"`
	Etapa                   string     `json:"etapa"`
	MontoEstimado           int        `json:"monto_estimado"`
	Origen                  string     `json:"origen"`
	ProximoSeguimientoFecha *string    `json:"proximo_seguimiento_fecha"`
	ProximoSeguimientoNota  string     `json:"proximo_seguimiento_nota"`
	MotivoCierre            string     `json:"motivo_cierre"`
	AprendizajeCierre       string     `json:"aprendizaje_cierre"`
	Notas                   string     `json:"notas"`
	FechaInicio             string     `json:"fecha_inicio"`
	FechaPropuesta          *string    `json:"fecha_propuesta"`
	FechaCierre             *string    `json:"fecha_cierre"`
	FechaEtapa              time.Time  `json:"fecha_etapa"`
	DiasEnEtapa             int        `json:"dias_en_etapa"`
	DiasCiclo               int        `json:"dias_ciclo"`
	FechaCreacion           time.Time  `json:"fecha_creacion"`
	FechaActualizacion      *time.Time `json:"fecha_actualizacion"`
	Eliminado               bool       `json:"eliminado"`
}

// OportunidadUpdateRequest representa el payload para actualizar una oportunidad comercial.
type OportunidadUpdateRequest struct {
	PersonaID                    *int    `json:"persona_id,omitempty"`
	ProyectoID                   *int    `json:"proyecto_id,omitempty"`
	ClearProyectoID              *bool   `json:"clear_proyecto_id,omitempty"`
	Titulo                       *string `json:"titulo"`
	Etapa                        *string `json:"etapa"`
	MontoEstimado                *int    `json:"monto_estimado"`
	Origen                       *string `json:"origen"`
	ProximoSeguimientoFecha      *string `json:"proximo_seguimiento_fecha"`
	ClearProximoSeguimientoFecha *bool   `json:"clear_proximo_seguimiento_fecha,omitempty"`
	ProximoSeguimientoNota       *string `json:"proximo_seguimiento_nota"`
	MotivoCierre                 *string `json:"motivo_cierre"`
	AprendizajeCierre            *string `json:"aprendizaje_cierre"`
	Notas                        *string `json:"notas"`
	FechaInicio                  *string `json:"fecha_inicio,omitempty"`
	FechaPropuesta               *string `json:"fecha_propuesta,omitempty"`
	ClearFechaPropuesta          *bool   `json:"clear_fecha_propuesta,omitempty"`
	FechaCierre                  *string `json:"fecha_cierre,omitempty"`
	ClearFechaCierre             *bool   `json:"clear_fecha_cierre,omitempty"`
}
