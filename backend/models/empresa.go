package models

import "time"

// Empresa representa una organización registrada en el CRM de un usuario.
type Empresa struct {
	ID                 int       `json:"id"`
	UserID             int       `json:"user_id"`
	Nombre             string    `json:"nombre"`
	FechaCreacion      time.Time `json:"fecha_creacion"`
	FechaActualizacion time.Time `json:"fecha_actualizacion"`
	Eliminado          bool      `json:"eliminado"`
}

// EmpresaRequest representa el payload para crear una empresa.
type EmpresaRequest struct {
	Nombre string `json:"nombre"`
	UserID int    `json:"user_id"`
}

// EmpresaUpdateRequest representa el payload para renombrar una empresa.
type EmpresaUpdateRequest struct {
	Nombre *string `json:"nombre"`
}

// EmpresaResponse representa la respuesta de empresa incluyendo el conteo de contactos activos.
type EmpresaResponse struct {
	ID                 int       `json:"id"`
	UserID             int       `json:"user_id"`
	Nombre             string    `json:"nombre"`
	TotalContactos     int       `json:"total_contactos"`
	FechaCreacion      time.Time `json:"fecha_creacion"`
	FechaActualizacion time.Time `json:"fecha_actualizacion"`
	Eliminado          bool      `json:"eliminado"`
}
