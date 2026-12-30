package models

import "time"

const (
	InteraccionTipoCall      = "call"
	InteraccionTipoReunion   = "reunion"
	InteraccionTipoWhatsapp  = "whatsapp"
	InteraccionTipoEmail     = "email"
	InteraccionTipoPropuesta = "propuesta"
	InteraccionTipoOtro      = "otro"
)

// IsValidInteraccionTipo indica si tipo cumple interacciones_tipo_check.
func IsValidInteraccionTipo(tipo string) bool {
	switch tipo {
	case InteraccionTipoCall,
		InteraccionTipoReunion,
		InteraccionTipoWhatsapp,
		InteraccionTipoEmail,
		InteraccionTipoPropuesta,
		InteraccionTipoOtro:
		return true
	}
	return false
}

// Interaccion representa el modelo completo de la tabla interacciones
type Interaccion struct {
	ID                 int        `json:"id"`
	UserID             int        `json:"user_id"`
	PersonaID          int        `json:"persona_id"`
	Interaccion        string     `json:"interaccion"`
	Tipo               string     `json:"tipo"`
	FechaInteraccion   time.Time  `json:"fecha_interaccion"`
	FechaCreacion      time.Time  `json:"fecha_creacion"`
	FechaActualizacion *time.Time `json:"fecha_actualizacion"`
	Eliminado          bool       `json:"eliminado"`
}

// InteraccionRequest representa el payload para crear una interacción
type InteraccionRequest struct {
	PersonaID        int        `json:"persona_id"`
	Interaccion      string     `json:"interaccion"`
	Tipo             string     `json:"tipo"`
	FechaInteraccion *time.Time `json:"fecha_interaccion,omitempty"`
	UserID           int        `json:"user_id"`
}

// InteraccionResponse representa la respuesta de una interacción
type InteraccionResponse struct {
	ID                 int        `json:"id"`
	UserID             int        `json:"user_id"`
	PersonaID          int        `json:"persona_id"`
	Interaccion        string     `json:"interaccion"`
	Tipo               string     `json:"tipo"`
	FechaInteraccion   time.Time  `json:"fecha_interaccion"`
	FechaCreacion      time.Time  `json:"fecha_creacion"`
	FechaActualizacion *time.Time `json:"fecha_actualizacion"`
	Eliminado          bool       `json:"eliminado"`
}

// InteraccionUpdateRequest representa el payload para actualizar una interacción
type InteraccionUpdateRequest struct {
	Interaccion      *string    `json:"interaccion"`
	Tipo             *string    `json:"tipo"`
	FechaInteraccion *time.Time `json:"fecha_interaccion,omitempty"`
	Eliminado        *bool      `json:"eliminado"`
}
