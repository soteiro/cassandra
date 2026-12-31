package handlers

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"

	"cassandra/middleware"
	"cassandra/models"
	"cassandra/repository"
)

type EmpresaHandler struct {
	repo *repository.EmpresaRepository
}

func NewEmpresaHandler(repo *repository.EmpresaRepository) *EmpresaHandler {
	return &EmpresaHandler{repo: repo}
}

func empresaError(w http.ResponseWriter, msg string, err error) {
	if errors.Is(err, repository.ErrEmpresaNombreVacio) {
		http.Error(w, "El nombre de la empresa es obligatorio", http.StatusBadRequest)
		return
	}
	if errors.Is(err, repository.ErrEmpresaDuplicada) {
		http.Error(w, "Ya existe una empresa con ese nombre", http.StatusConflict)
		return
	}
	dbError(w, msg, err)
}

// GetAll atiende GET /api/empresas
func (h *EmpresaHandler) GetAll(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserIDFromContext(r.Context())
	if !ok {
		http.Error(w, "Usuario no autenticado", http.StatusUnauthorized)
		return
	}

	empresas, err := h.repo.GetAll(r.Context(), userID)
	if err != nil {
		log.Printf("[HANDLER:Empresa.GetAll] Error en repositorio: %v | user_id=%d", err, userID)
		dbError(w, "Error al obtener empresas", err)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(empresas)
}

// Create atiende POST /api/empresas
func (h *EmpresaHandler) Create(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserIDFromContext(r.Context())
	if !ok {
		http.Error(w, "Usuario no autenticado", http.StatusUnauthorized)
		return
	}

	var req models.EmpresaRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		log.Printf("[HANDLER:Empresa.Create] JSON inválido | user_id=%d", userID)
		http.Error(w, "JSON inválido", http.StatusBadRequest)
		return
	}

	empresa, err := h.repo.Create(r.Context(), userID, req.Nombre)
	if err != nil {
		empresaError(w, "Error al crear la empresa", err)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(empresa)
}

// Update atiende PUT /api/empresas/{id}
func (h *EmpresaHandler) Update(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserIDFromContext(r.Context())
	if !ok {
		http.Error(w, "Usuario no autenticado", http.StatusUnauthorized)
		return
	}

	idStr := chi.URLParam(r, "id")
	id, err := atoi32(idStr)
	if err != nil || id <= 0 {
		http.Error(w, "ID inválido", http.StatusBadRequest)
		return
	}

	var req models.EmpresaUpdateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		log.Printf("[HANDLER:Empresa.Update] JSON inválido | id=%d user_id=%d", id, userID)
		http.Error(w, "JSON inválido", http.StatusBadRequest)
		return
	}
	if req.Nombre == nil {
		http.Error(w, "El nombre de la empresa es obligatorio", http.StatusBadRequest)
		return
	}

	empresa, err := h.repo.Update(r.Context(), id, userID, *req.Nombre)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			dbError(w, "Empresa no encontrada", err)
			return
		}
		empresaError(w, "Error al actualizar la empresa", err)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(empresa)
}

// Delete atiende DELETE /api/empresas/{id}
func (h *EmpresaHandler) Delete(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserIDFromContext(r.Context())
	if !ok {
		http.Error(w, "Usuario no autenticado", http.StatusUnauthorized)
		return
	}

	idStr := chi.URLParam(r, "id")
	id, err := atoi32(idStr)
	if err != nil || id <= 0 {
		http.Error(w, "ID inválido", http.StatusBadRequest)
		return
	}

	if err := h.repo.Delete(r.Context(), id, userID); err != nil {
		dbError(w, "Error al eliminar la empresa", err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
