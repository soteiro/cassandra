package handlers

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"

	"cassandra/middleware"
	"cassandra/models"
	"cassandra/repository"
)

type OportunidadesHandler struct {
	repo  *repository.OportunidadesRepository
	owner *repository.Ownership
}

func NewOportunidadesHandler(repo *repository.OportunidadesRepository, owner *repository.Ownership) *OportunidadesHandler {
	return &OportunidadesHandler{repo: repo, owner: owner}
}

func parseOptionalDateField(val *string, fieldLabel string) (*string, bool, string) {
	if val == nil {
		return nil, false, ""
	}
	trimmed := strings.TrimSpace(*val)
	if trimmed == "" {
		return nil, true, ""
	}
	if err := validateFechaSeguimiento(trimmed); err != nil {
		return nil, false, fieldLabel + " debe tener formato YYYY-MM-DD"
	}
	return &trimmed, false, ""
}

// Create atiende POST /api/oportunidades y POST /api/personas/{persona_id}/oportunidades
func (h *OportunidadesHandler) Create(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserIDFromContext(r.Context())
	if !ok {
		http.Error(w, "Usuario no autenticado", http.StatusUnauthorized)
		return
	}

	var req models.OportunidadRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		log.Printf("[HANDLER:Oportunidades.Create] JSON inválido | user_id=%d", userID)
		http.Error(w, "JSON inválido", http.StatusBadRequest)
		return
	}

	if personaIDStr := chi.URLParam(r, "persona_id"); personaIDStr != "" {
		pID, err := atoi32(personaIDStr)
		if err != nil || pID <= 0 {
			http.Error(w, "ID de persona inválido", http.StatusBadRequest)
			return
		}
		req.PersonaID = pID
	}

	if req.PersonaID <= 0 {
		http.Error(w, "El contacto (persona_id) es obligatorio", http.StatusBadRequest)
		return
	}

	req.Titulo = strings.TrimSpace(req.Titulo)
	if req.Titulo == "" {
		http.Error(w, "El título de la oportunidad es obligatorio", http.StatusBadRequest)
		return
	}

	if req.MontoEstimado < 0 {
		http.Error(w, "El monto estimado no puede ser negativo", http.StatusBadRequest)
		return
	}

	req.Etapa = strings.ToLower(strings.TrimSpace(req.Etapa))
	if req.Etapa == "" {
		req.Etapa = models.OportunidadEtapaExploracion
	} else if !models.IsValidOportunidadEtapa(req.Etapa) {
		http.Error(w, "Etapa de oportunidad inválida", http.StatusBadRequest)
		return
	}

	req.MotivoCierre = strings.ToLower(strings.TrimSpace(req.MotivoCierre))
	if !models.IsValidMotivoCierre(req.MotivoCierre) {
		http.Error(w, "Motivo de cierre inválido", http.StatusBadRequest)
		return
	}

	req.Origen = strings.TrimSpace(req.Origen)
	req.ProximoSeguimientoNota = strings.TrimSpace(req.ProximoSeguimientoNota)
	req.AprendizajeCierre = strings.TrimSpace(req.AprendizajeCierre)
	req.Notas = strings.TrimSpace(req.Notas)

	if parsed, _, errMsg := parseOptionalDateField(req.ProximoSeguimientoFecha, "La fecha de próximo seguimiento"); errMsg != "" {
		http.Error(w, errMsg, http.StatusBadRequest)
		return
	} else {
		req.ProximoSeguimientoFecha = parsed
	}
	if parsed, _, errMsg := parseOptionalDateField(req.FechaInicio, "La fecha de inicio"); errMsg != "" {
		http.Error(w, errMsg, http.StatusBadRequest)
		return
	} else {
		req.FechaInicio = parsed
	}
	if parsed, _, errMsg := parseOptionalDateField(req.FechaPropuesta, "La fecha de propuesta"); errMsg != "" {
		http.Error(w, errMsg, http.StatusBadRequest)
		return
	} else {
		req.FechaPropuesta = parsed
	}
	if parsed, _, errMsg := parseOptionalDateField(req.FechaCierre, "La fecha de cierre"); errMsg != "" {
		http.Error(w, errMsg, http.StatusBadRequest)
		return
	} else {
		req.FechaCierre = parsed
	}

	if req.ProyectoID != nil && *req.ProyectoID <= 0 {
		req.ProyectoID = nil
	}

	if !requireOwned(w, r, h.owner, userID,
		repository.Ref{Recurso: repository.Persona, ID: req.PersonaID},
		repository.Ref{Recurso: repository.Proyecto, ID: idOf(req.ProyectoID)},
	) {
		return
	}

	req.UserID = userID
	oportunidad, err := h.repo.Create(r.Context(), &req)
	if err != nil {
		log.Printf("[HANDLER:Oportunidades.Create] Error en repositorio: %v | user_id=%d", err, userID)
		dbError(w, "Error al crear la oportunidad", err)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(oportunidad)
}

// GetAll atiende GET /api/oportunidades y GET /api/personas/{persona_id}/oportunidades
func (h *OportunidadesHandler) GetAll(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserIDFromContext(r.Context())
	if !ok {
		http.Error(w, "Usuario no autenticado", http.StatusUnauthorized)
		return
	}

	etapa := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("etapa")))
	if etapa != "" && !models.IsValidOportunidadEtapa(etapa) {
		http.Error(w, "Etapa de filtro inválida", http.StatusBadRequest)
		return
	}

	personaID := 0
	if personaIDStr := chi.URLParam(r, "persona_id"); personaIDStr != "" {
		pID, err := atoi32(personaIDStr)
		if err != nil || pID <= 0 {
			http.Error(w, "ID de persona inválido", http.StatusBadRequest)
			return
		}
		personaID = pID
	} else if qPersona := strings.TrimSpace(r.URL.Query().Get("persona_id")); qPersona != "" {
		pID, err := atoi32(qPersona)
		if err != nil || pID <= 0 {
			http.Error(w, "ID de persona inválido", http.StatusBadRequest)
			return
		}
		personaID = pID
	}

	oportunidades, err := h.repo.GetAll(r.Context(), userID, etapa, personaID)
	if err != nil {
		log.Printf("[HANDLER:Oportunidades.GetAll] Error en repositorio: %v | user_id=%d", err, userID)
		dbError(w, "Error al obtener oportunidades", err)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(oportunidades)
}

// GetByID atiende GET /api/oportunidades/{id}
func (h *OportunidadesHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserIDFromContext(r.Context())
	if !ok {
		http.Error(w, "Usuario no autenticado", http.StatusUnauthorized)
		return
	}

	id, err := atoi32(chi.URLParam(r, "id"))
	if err != nil || id <= 0 {
		http.Error(w, "ID de oportunidad inválido", http.StatusBadRequest)
		return
	}

	oportunidad, err := h.repo.GetByID(r.Context(), id, userID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			dbError(w, "Oportunidad no encontrada", err)
			return
		}
		log.Printf("[HANDLER:Oportunidades.GetByID] Error en repositorio: %v | id=%d user_id=%d", err, id, userID)
		dbError(w, "Error al obtener la oportunidad", err)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(oportunidad)
}

// Update atiende PUT /api/oportunidades/{id}
func (h *OportunidadesHandler) Update(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserIDFromContext(r.Context())
	if !ok {
		http.Error(w, "Usuario no autenticado", http.StatusUnauthorized)
		return
	}

	id, err := atoi32(chi.URLParam(r, "id"))
	if err != nil || id <= 0 {
		http.Error(w, "ID de oportunidad inválido", http.StatusBadRequest)
		return
	}

	var req models.OportunidadUpdateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "JSON inválido", http.StatusBadRequest)
		return
	}

	if req.Titulo != nil {
		trimmed := strings.TrimSpace(*req.Titulo)
		if trimmed == "" {
			http.Error(w, "El título no puede quedar vacío", http.StatusBadRequest)
			return
		}
		req.Titulo = &trimmed
	}
	if req.MontoEstimado != nil && *req.MontoEstimado < 0 {
		http.Error(w, "El monto estimado no puede ser negativo", http.StatusBadRequest)
		return
	}
	if req.Etapa != nil {
		normalized := strings.ToLower(strings.TrimSpace(*req.Etapa))
		if !models.IsValidOportunidadEtapa(normalized) {
			http.Error(w, "Etapa de oportunidad inválida", http.StatusBadRequest)
			return
		}
		req.Etapa = &normalized
	}
	if req.MotivoCierre != nil {
		normalized := strings.ToLower(strings.TrimSpace(*req.MotivoCierre))
		if !models.IsValidMotivoCierre(normalized) {
			http.Error(w, "Motivo de cierre inválido", http.StatusBadRequest)
			return
		}
		req.MotivoCierre = &normalized
	}

	req.Origen = trimStringPtr(req.Origen)
	req.ProximoSeguimientoNota = trimStringPtr(req.ProximoSeguimientoNota)
	req.AprendizajeCierre = trimStringPtr(req.AprendizajeCierre)
	req.Notas = trimStringPtr(req.Notas)

	if parsed, cleared, errMsg := parseOptionalDateField(req.ProximoSeguimientoFecha, "La fecha de próximo seguimiento"); errMsg != "" {
		http.Error(w, errMsg, http.StatusBadRequest)
		return
	} else {
		req.ProximoSeguimientoFecha = parsed
		if cleared {
			t := true
			req.ClearProximoSeguimientoFecha = &t
		}
	}
	if parsed, cleared, errMsg := parseOptionalDateField(req.FechaInicio, "La fecha de inicio"); errMsg != "" {
		http.Error(w, errMsg, http.StatusBadRequest)
		return
	} else if cleared {
		http.Error(w, "La fecha de inicio no puede quedar vacía", http.StatusBadRequest)
		return
	} else {
		req.FechaInicio = parsed
	}
	if parsed, cleared, errMsg := parseOptionalDateField(req.FechaPropuesta, "La fecha de propuesta"); errMsg != "" {
		http.Error(w, errMsg, http.StatusBadRequest)
		return
	} else {
		req.FechaPropuesta = parsed
		if cleared {
			t := true
			req.ClearFechaPropuesta = &t
		}
	}
	if parsed, cleared, errMsg := parseOptionalDateField(req.FechaCierre, "La fecha de cierre"); errMsg != "" {
		http.Error(w, errMsg, http.StatusBadRequest)
		return
	} else {
		req.FechaCierre = parsed
		if cleared {
			t := true
			req.ClearFechaCierre = &t
		}
	}

	if req.PersonaID != nil && *req.PersonaID <= 0 {
		http.Error(w, "ID de persona inválido", http.StatusBadRequest)
		return
	}
	if req.ProyectoID != nil && *req.ProyectoID <= 0 {
		t := true
		req.ClearProyectoID = &t
		req.ProyectoID = nil
	}

	if !requireOwned(w, r, h.owner, userID,
		repository.Ref{Recurso: repository.Persona, ID: idOf(req.PersonaID)},
		repository.Ref{Recurso: repository.Proyecto, ID: idOf(req.ProyectoID)},
	) {
		return
	}

	oportunidad, err := h.repo.Update(r.Context(), id, userID, &req)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			dbError(w, "Oportunidad no encontrada", err)
			return
		}
		log.Printf("[HANDLER:Oportunidades.Update] Error en repositorio: %v | id=%d user_id=%d", err, id, userID)
		dbError(w, "Error al actualizar la oportunidad", err)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(oportunidad)
}

// Delete atiende DELETE /api/oportunidades/{id}
func (h *OportunidadesHandler) Delete(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserIDFromContext(r.Context())
	if !ok {
		http.Error(w, "Usuario no autenticado", http.StatusUnauthorized)
		return
	}

	id, err := atoi32(chi.URLParam(r, "id"))
	if err != nil || id <= 0 {
		http.Error(w, "ID de oportunidad inválido", http.StatusBadRequest)
		return
	}

	if err := h.repo.Delete(r.Context(), id, userID); err != nil {
		dbError(w, "Error al eliminar la oportunidad", err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
