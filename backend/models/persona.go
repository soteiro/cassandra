package models

import "time"

const (
	PersonaTipoProspecto = "prospecto"
	PersonaTipoCliente   = "cliente"
	PersonaTipoAliado    = "aliado"
	PersonaTipoExCliente = "ex_cliente"
	PersonaTipoExColega  = "ex_colega"
	PersonaTipoPersonal  = "personal"
	PersonaTipoInactivo  = "inactivo"
)

// IsValidPersonaTipoRelacion indica si tipo_relacion cumple persona_tipo_relacion_check.
func IsValidPersonaTipoRelacion(tipo string) bool {
	switch tipo {
	case PersonaTipoProspecto,
		PersonaTipoCliente,
		PersonaTipoAliado,
		PersonaTipoExCliente,
		PersonaTipoExColega,
		PersonaTipoPersonal,
		PersonaTipoInactivo:
		return true
	}
	return false
}

// Modelo completo de la tabla persona
type Persona struct {
	ID                      int       `json:"id"`
	UserID                  int       `json:"user_id"`
	Nombre                  string    `json:"nombre"`
	Alias                   string    `json:"alias"`
	Entorno                 string    `json:"entorno"`
	Informacion             string    `json:"informacion"`
	Organizacion            string    `json:"organizacion"`
	EmpresaID               *int      `json:"empresa_id"`
	Cargo                   string    `json:"cargo"`
	Email                   string    `json:"email"`
	Telefono                string    `json:"telefono"`
	Enlace                  string    `json:"enlace"`
	TipoRelacion            string    `json:"tipo_relacion"`
	Origen                  string    `json:"origen"`
	ProximoSeguimientoFecha *string   `json:"proximo_seguimiento_fecha"`
	ProximoSeguimientoNota  string    `json:"proximo_seguimiento_nota"`
	FechaCreacion           time.Time `json:"fecha_creacion"`
	Eliminado               bool      `json:"eliminado"`
	EsYo                    bool      `json:"es_yo"`
}

// Request para crear una persona
type PersonaRequest struct {
	Nombre                  string  `json:"nombre"`
	Alias                   string  `json:"alias"`
	Entorno                 string  `json:"entorno"`
	Informacion             string  `json:"informacion"`
	Organizacion            string  `json:"organizacion"`
	EmpresaID               *int    `json:"empresa_id"`
	Cargo                   string  `json:"cargo"`
	Email                   string  `json:"email"`
	Telefono                string  `json:"telefono"`
	Enlace                  string  `json:"enlace"`
	TipoRelacion            string  `json:"tipo_relacion"`
	Origen                  string  `json:"origen"`
	ProximoSeguimientoFecha *string `json:"proximo_seguimiento_fecha"`
	ProximoSeguimientoNota  string  `json:"proximo_seguimiento_nota"`
	UserID                  int     `json:"user_id"`
	EsYo                    bool    `json:"es_yo"`
}

// Response para persona
type PersonaResponse struct {
	ID                      int        `json:"id"`
	UserID                  int        `json:"user_id"`
	Nombre                  string     `json:"nombre"`
	Alias                   string     `json:"alias"`
	Entorno                 string     `json:"entorno"`
	Informacion             string     `json:"informacion"`
	Organizacion            string     `json:"organizacion"`
	EmpresaID               *int       `json:"empresa_id"`
	Cargo                   string     `json:"cargo"`
	Email                   string     `json:"email"`
	Telefono                string     `json:"telefono"`
	Enlace                  string     `json:"enlace"`
	TipoRelacion            string     `json:"tipo_relacion"`
	Origen                  string     `json:"origen"`
	ProximoSeguimientoFecha *string    `json:"proximo_seguimiento_fecha"`
	ProximoSeguimientoNota  string     `json:"proximo_seguimiento_nota"`
	UltimaInteraccion       *time.Time `json:"ultima_interaccion,omitempty"`
	DiasSinContacto         *int       `json:"dias_sin_contacto,omitempty"`
	TotalInteracciones      int        `json:"total_interacciones"`
	FechaCreacion           time.Time  `json:"fecha_creacion"`
	Eliminado               bool       `json:"eliminado"`
	EsYo                    bool       `json:"es_yo"`
}

// Request para actualizar una persona
type PersonaUpdateRequest struct {
	Nombre                       *string `json:"nombre"`
	Alias                        *string `json:"alias"`
	Entorno                      *string `json:"entorno"`
	Informacion                  *string `json:"informacion"`
	Organizacion                 *string `json:"organizacion"`
	EmpresaID                    *int    `json:"empresa_id"`
	ClearEmpresaID               *bool   `json:"clear_empresa_id,omitempty"`
	Cargo                        *string `json:"cargo"`
	Email                        *string `json:"email"`
	Telefono                     *string `json:"telefono"`
	Enlace                       *string `json:"enlace"`
	TipoRelacion                 *string `json:"tipo_relacion"`
	Origen                       *string `json:"origen"`
	ProximoSeguimientoFecha      *string `json:"proximo_seguimiento_fecha"`
	ClearProximoSeguimientoFecha *bool   `json:"clear_proximo_seguimiento_fecha,omitempty"`
	ProximoSeguimientoNota       *string `json:"proximo_seguimiento_nota"`
	Eliminado                    *bool   `json:"eliminado"`
	EsYo                         *bool   `json:"es_yo"`
}
