package handlers

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"

	"cassandra/middleware"
	"cassandra/models"
	"cassandra/repository"
)

type PersonaHandler struct {
	repo *repository.PersonaRepository
}

func NewPersonaHandler(repo *repository.PersonaRepository) *PersonaHandler {
	return &PersonaHandler{repo: repo}
}

func trimStringPtr(p *string) *string {
	if p == nil {
		return nil
	}
	trimmed := strings.TrimSpace(*p)
	return &trimmed
}

func validateFechaSeguimiento(raw string) error {
	_, err := time.Parse("2006-01-02", raw)
	return err
}

// Create atiende POST /api/personas
func (h *PersonaHandler) Create(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserIDFromContext(r.Context())
	if !ok {
		log.Printf("[HANDLER:Persona.Create] Acceso no autorizado")
		http.Error(w, "Usuario no autenticado", http.StatusUnauthorized)
		return
	}

	var req models.PersonaRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		log.Printf("[HANDLER:Persona.Create] JSON inválido | user_id=%d", userID)
		http.Error(w, "JSON inválido", http.StatusBadRequest)
		return
	}

	req.Nombre = strings.TrimSpace(req.Nombre)
	req.Alias = strings.TrimSpace(req.Alias)
	req.Entorno = strings.TrimSpace(req.Entorno)
	req.Informacion = strings.TrimSpace(req.Informacion)
	req.Organizacion = strings.TrimSpace(req.Organizacion)
	req.Cargo = strings.TrimSpace(req.Cargo)
	req.Email = strings.TrimSpace(req.Email)
	req.Telefono = strings.TrimSpace(req.Telefono)
	req.Enlace = strings.TrimSpace(req.Enlace)
	req.TipoRelacion = strings.ToLower(strings.TrimSpace(req.TipoRelacion))
	req.Origen = strings.TrimSpace(req.Origen)
	req.ProximoSeguimientoNota = strings.TrimSpace(req.ProximoSeguimientoNota)

	if req.Nombre == "" {
		log.Printf("[HANDLER:Persona.Create] Validación fallida: nombre es obligatorio | user_id=%d", userID)
		http.Error(w, "El nombre de la persona es obligatorio", http.StatusBadRequest)
		return
	}
	if req.EmpresaID != nil && *req.EmpresaID <= 0 {
		http.Error(w, "ID de empresa inválido", http.StatusBadRequest)
		return
	}

	if req.TipoRelacion == "" {
		req.TipoRelacion = models.PersonaTipoProspecto
	} else if !models.IsValidPersonaTipoRelacion(req.TipoRelacion) {
		log.Printf("[HANDLER:Persona.Create] Validación fallida: tipo_relacion inválido | user_id=%d", userID)
		http.Error(w, "Tipo de relación inválido", http.StatusBadRequest)
		return
	}

	if req.ProximoSeguimientoFecha != nil {
		trimmed := strings.TrimSpace(*req.ProximoSeguimientoFecha)
		if trimmed == "" {
			req.ProximoSeguimientoFecha = nil
		} else if err := validateFechaSeguimiento(trimmed); err != nil {
			log.Printf("[HANDLER:Persona.Create] Validación fallida: proximo_seguimiento_fecha inválida | user_id=%d", userID)
			http.Error(w, "La fecha de próximo seguimiento debe tener formato YYYY-MM-DD", http.StatusBadRequest)
			return
		} else {
			req.ProximoSeguimientoFecha = &trimmed
		}
	}

	req.UserID = userID
	// La persona "yo" la crea el sistema junto con el usuario; el cliente no puede crear otra.
	req.EsYo = false

	persona, err := h.repo.Create(r.Context(), &req)
	if err != nil {
		log.Printf("[HANDLER:Persona.Create] Error en repositorio: %v | user_id=%d", err, userID)
		dbError(w, "Error al crear la persona", err)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	log.Printf("[HANDLER:Persona.Create] Éxito: persona creada | id=%d user_id=%d", persona.ID, userID)
	json.NewEncoder(w).Encode(persona)
}

// GetAll atiende GET /api/personas
func (h *PersonaHandler) GetAll(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserIDFromContext(r.Context())
	if !ok {
		log.Printf("[HANDLER:Persona.GetAll] Acceso no autorizado")
		http.Error(w, "Usuario no autenticado", http.StatusUnauthorized)
		return
	}

	personas, err := h.repo.GetAll(r.Context(), userID)
	if err != nil {
		log.Printf("[HANDLER:Persona.GetAll] Error en repositorio: %v | user_id=%d", err, userID)
		dbError(w, "Error al obtener personas", err)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	log.Printf("[HANDLER:Persona.GetAll] Éxito: %d personas obtenidas | user_id=%d", len(personas), userID)
	json.NewEncoder(w).Encode(personas)
}

// GetByID atiende GET /api/personas/{id}
func (h *PersonaHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserIDFromContext(r.Context())
	if !ok {
		log.Printf("[HANDLER:Persona.GetByID] Acceso no autorizado")
		http.Error(w, "Usuario no autenticado", http.StatusUnauthorized)
		return
	}

	idStr := chi.URLParam(r, "id")
	id, err := atoi32(idStr)
	if err != nil || id <= 0 {
		log.Printf("[HANDLER:Persona.GetByID] ID inválido: %s | user_id=%d", idStr, userID)
		http.Error(w, "ID inválido", http.StatusBadRequest)
		return
	}

	persona, err := h.repo.GetById(r.Context(), id, userID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			log.Printf("[HANDLER:Persona.GetByID] No encontrada | id=%d user_id=%d", id, userID)
			dbError(w, "Persona no encontrada", err)
			return
		}
		log.Printf("[HANDLER:Persona.GetByID] Error en repositorio: %v | id=%d user_id=%d", err, id, userID)
		dbError(w, "Error al obtener la persona", err)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	log.Printf("[HANDLER:Persona.GetByID] Éxito: persona obtenida | id=%d user_id=%d", persona.ID, userID)
	json.NewEncoder(w).Encode(persona)
}

// Update atiende PUT /api/personas/{id}
func (h *PersonaHandler) Update(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserIDFromContext(r.Context())
	if !ok {
		log.Printf("[HANDLER:Persona.Update] Acceso no autorizado")
		http.Error(w, "Usuario no autenticado", http.StatusUnauthorized)
		return
	}

	idStr := chi.URLParam(r, "id")
	id, err := atoi32(idStr)
	if err != nil || id <= 0 {
		log.Printf("[HANDLER:Persona.Update] ID inválido: %s | user_id=%d", idStr, userID)
		http.Error(w, "ID inválido", http.StatusBadRequest)
		return
	}

	var req models.PersonaUpdateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		log.Printf("[HANDLER:Persona.Update] JSON inválido | id=%d user_id=%d", id, userID)
		http.Error(w, "JSON inválido", http.StatusBadRequest)
		return
	}

	if req.Nombre != nil {
		trimmed := strings.TrimSpace(*req.Nombre)
		if trimmed == "" {
			log.Printf("[HANDLER:Persona.Update] Validación fallida: nombre vacío tras trim | id=%d user_id=%d", id, userID)
			http.Error(w, "El nombre no puede quedar vacío", http.StatusBadRequest)
			return
		}
		req.Nombre = &trimmed
	}
	req.Alias = trimStringPtr(req.Alias)
	req.Entorno = trimStringPtr(req.Entorno)
	req.Informacion = trimStringPtr(req.Informacion)
	req.Organizacion = trimStringPtr(req.Organizacion)
	if req.EmpresaID != nil && *req.EmpresaID <= 0 {
		http.Error(w, "ID de empresa inválido", http.StatusBadRequest)
		return
	}
	req.Cargo = trimStringPtr(req.Cargo)
	req.Email = trimStringPtr(req.Email)
	req.Telefono = trimStringPtr(req.Telefono)
	req.Enlace = trimStringPtr(req.Enlace)
	req.Origen = trimStringPtr(req.Origen)
	req.ProximoSeguimientoNota = trimStringPtr(req.ProximoSeguimientoNota)

	if req.TipoRelacion != nil {
		normalized := strings.ToLower(strings.TrimSpace(*req.TipoRelacion))
		if !models.IsValidPersonaTipoRelacion(normalized) {
			log.Printf("[HANDLER:Persona.Update] Validación fallida: tipo_relacion inválido | id=%d user_id=%d", id, userID)
			http.Error(w, "Tipo de relación inválido", http.StatusBadRequest)
			return
		}
		req.TipoRelacion = &normalized
	}

	if req.ProximoSeguimientoFecha != nil {
		trimmed := strings.TrimSpace(*req.ProximoSeguimientoFecha)
		if trimmed == "" {
			clearFecha := true
			req.ClearProximoSeguimientoFecha = &clearFecha
			req.ProximoSeguimientoFecha = nil
		} else if err := validateFechaSeguimiento(trimmed); err != nil {
			log.Printf("[HANDLER:Persona.Update] Validación fallida: proximo_seguimiento_fecha inválida | id=%d user_id=%d", id, userID)
			http.Error(w, "La fecha de próximo seguimiento debe tener formato YYYY-MM-DD", http.StatusBadRequest)
			return
		} else {
			req.ProximoSeguimientoFecha = &trimmed
		}
	}

	// eliminado y es_yo no se editan por PUT: el borrado va por DELETE (que protege a la
	// persona "yo") y la persona "yo" la define el sistema.
	req.Eliminado = nil
	req.EsYo = nil

	persona, err := h.repo.Update(r.Context(), id, userID, &req)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			log.Printf("[HANDLER:Persona.Update] No encontrada para actualizar | id=%d user_id=%d", id, userID)
			dbError(w, "Persona no encontrada", err)
			return
		}
		log.Printf("[HANDLER:Persona.Update] Error en repositorio: %v | id=%d user_id=%d", err, id, userID)
		dbError(w, "Error al actualizar la persona", err)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	log.Printf("[HANDLER:Persona.Update] Éxito: persona actualizada | id=%d user_id=%d", persona.ID, userID)
	json.NewEncoder(w).Encode(persona)
}

// Delete atiende DELETE /api/personas/{id}
func (h *PersonaHandler) Delete(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserIDFromContext(r.Context())
	if !ok {
		log.Printf("[HANDLER:Persona.Delete] Acceso no autorizado")
		http.Error(w, "Usuario no autenticado", http.StatusUnauthorized)
		return
	}

	idStr := chi.URLParam(r, "id")
	id, err := atoi32(idStr)
	if err != nil || id <= 0 {
		log.Printf("[HANDLER:Persona.Delete] ID inválido: %s | user_id=%d", idStr, userID)
		http.Error(w, "ID inválido", http.StatusBadRequest)
		return
	}

	if err := h.repo.Delete(r.Context(), id, userID); err != nil {
		log.Printf("[HANDLER:Persona.Delete] Error en repositorio: %v | id=%d user_id=%d", err, id, userID)
		dbError(w, "Error al eliminar la persona", err)
		return
	}

	log.Printf("[HANDLER:Persona.Delete] Éxito: persona eliminada | id=%d user_id=%d", id, userID)
	w.WriteHeader(http.StatusNoContent)
}
