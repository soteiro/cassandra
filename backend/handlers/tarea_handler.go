package handlers

import (
	"encoding/json"
	"log"
	"net/http"
	"strings"

	"cassandra/middleware"
	"cassandra/models"
	"cassandra/repository"

	"github.com/go-chi/chi/v5"
)

// TareasHandler maneja las solicitudes HTTP para las tareas
type TareasHandler struct {
	repo  *repository.TareasRepository
	owner *repository.Ownership
}

// NewTareasHandler crea un nuevo TareasHandler
func NewTareasHandler(repo *repository.TareasRepository, owner *repository.Ownership) *TareasHandler {
	return &TareasHandler{repo: repo, owner: owner}
}

// CreateTarea atiende la ruta POST /api/tareas
func (h *TareasHandler) CreateTarea(w http.ResponseWriter, r *http.Request) {
	var req models.TareaRequest
	userID, ok := middleware.GetUserIDFromContext(r.Context())
	if !ok {
		log.Printf("[HANDLER:Tareas.CreateTarea] Acceso no autorizado")
		http.Error(w, "Usuario no autenticado", http.StatusUnauthorized)
		return
	}

	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		log.Printf("[HANDLER:Tareas.CreateTarea] JSON inválido: %v | user_id=%d", err, userID)
		http.Error(w, "JSON inválido: "+err.Error(), http.StatusBadRequest)
		return
	}

	// Limpiar espacios con TrimSpace
	req.Nombre = strings.TrimSpace(req.Nombre)
	req.Descripcion = strings.TrimSpace(req.Descripcion)
	req.Comentario = strings.TrimSpace(req.Comentario)

	// Validación básica
	if req.Nombre == "" {
		log.Printf("[HANDLER:Tareas.CreateTarea] Validación fallida: nombre de tarea vacío | user_id=%d", userID)
		http.Error(w, "El nombre de la tarea no puede estar vacío", http.StatusBadRequest)
		return
	}
	if req.ProjectID == 0 {
		log.Printf("[HANDLER:Tareas.CreateTarea] Validación fallida: proyect_id es obligatorio | user_id=%d", userID)
		http.Error(w, "El ID del proyecto (proyect_id) es obligatorio", http.StatusBadRequest)
		return
	}

	// Validación de prioridad (baja, normal, alta, urgente)
	if req.Prioridad != nil {
		p := strings.ToLower(strings.TrimSpace(*req.Prioridad))
		if p != "" {
			switch p {
			case "baja", "normal", "alta", "urgente":
				req.Prioridad = &p
			default:
				log.Printf("[HANDLER:Tareas.CreateTarea] Prioridad inválida: %q | user_id=%d", *req.Prioridad, userID)
				http.Error(w, "Prioridad inválida. Debe ser: baja, normal, alta o urgente", http.StatusBadRequest)
				return
			}
		} else {
			defaultPrioridad := "normal"
			req.Prioridad = &defaultPrioridad
		}
	} else {
		defaultPrioridad := "normal"
		req.Prioridad = &defaultPrioridad
	}

	if req.EstimacionMin != nil && (*req.EstimacionMin < 1 || *req.EstimacionMin > 10080) {
		http.Error(w, "estimacion_min debe estar entre 1 y 10080", http.StatusBadRequest)
		return
	}
	if req.TiempoRealMin != nil && (*req.TiempoRealMin < 1 || *req.TiempoRealMin > 10080) {
		http.Error(w, "tiempo_real_min debe estar entre 1 y 10080", http.StatusBadRequest)
		return
	}

	req.UserID = userID
	if req.PersonaID != nil && *req.PersonaID <= 0 {
		req.PersonaID = nil
	}
	if !requireOwned(w, r, h.owner, userID,
		repository.Ref{Recurso: repository.Proyecto, ID: req.ProjectID},
		repository.Ref{Recurso: repository.Tarea, ID: idOf(req.TareaPadreID)},
		repository.Ref{Recurso: repository.Persona, ID: idOf(req.PersonaID)},
	) {
		return
	}

	tarea, err := h.repo.Create(r.Context(), &req)
	if err != nil {
		log.Printf("[HANDLER:Tareas.CreateTarea] Error en repositorio: %v | user_id=%d proyect_id=%d", err, userID, req.ProjectID)
		dbError(w, "error al crear la tarea", err)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	log.Printf("[HANDLER:Tareas.CreateTarea] Éxito: tarea creada | id=%d user_id=%d proyect_id=%d", tarea.ID, userID, req.ProjectID)
	json.NewEncoder(w).Encode(tarea)
}

// GetAllTareas maneja la ruta GET /api/tareas (lista tareas con filtro opcional por ?estado=...)
func (h *TareasHandler) GetAllTareas(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserIDFromContext(r.Context())
	if !ok {
		log.Printf("[HANDLER:Tareas.GetAllTareas] Acceso no autorizado")
		http.Error(w, "Usuario no autenticado", http.StatusUnauthorized)
		return
	}

	estadoFilter := strings.TrimSpace(r.URL.Query().Get("estado"))

	tareas, err := h.repo.GetAll(r.Context(), userID, estadoFilter)
	if err != nil {
		log.Printf("[HANDLER:Tareas.GetAllTareas] Error en repositorio: %v | user_id=%d", err, userID)
		dbError(w, "error al obtener las tareas", err)
		return
	}

	if tareas == nil {
		tareas = []models.TareaResponse{}
	}

	w.Header().Set("Content-Type", "application/json")
	log.Printf("[HANDLER:Tareas.GetAllTareas] Éxito: %d tareas obtenidas | user_id=%d estado=%q", len(tareas), userID, estadoFilter)
	json.NewEncoder(w).Encode(tareas)
}

// GetTareaByID obtiene una única tarea por su ID si le pertenece al usuario
func (h *TareasHandler) GetTareaByID(w http.ResponseWriter, r *http.Request) {
	tareaIDStr := chi.URLParam(r, "id")
	userID, ok := middleware.GetUserIDFromContext(r.Context())
	if !ok {
		log.Printf("[HANDLER:Tareas.GetTareaByID] Acceso no autorizado")
		http.Error(w, "Usuario no autenticado", http.StatusUnauthorized)
		return
	}

	tareaID, err := atoi32(tareaIDStr)
	if err != nil || tareaID <= 0 {
		log.Printf("[HANDLER:Tareas.GetTareaByID] ID inválido: %s", tareaIDStr)
		http.Error(w, "ID inválido, debe ser un número entero", http.StatusBadRequest)
		return
	}

	tarea, err := h.repo.GetByID(r.Context(), tareaID, userID)
	if err != nil {
		log.Printf("[HANDLER:Tareas.GetTareaByID] Error o no encontrada: %v | id=%d user_id=%d", err, tareaID, userID)
		dbError(w, "Tarea no encontrada o acceso denegado", err)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	log.Printf("[HANDLER:Tareas.GetTareaByID] Éxito: tarea obtenida | id=%d user_id=%d", tarea.ID, userID)
	json.NewEncoder(w).Encode(tarea)
}

// UpdateTarea maneja la ruta PUT /api/tareas/{id}
func (h *TareasHandler) UpdateTarea(w http.ResponseWriter, r *http.Request) {
	tareaIDStr := chi.URLParam(r, "id")
	userID, ok := middleware.GetUserIDFromContext(r.Context())
	if !ok {
		log.Printf("[HANDLER:Tareas.UpdateTarea] Acceso no autorizado")
		http.Error(w, "Usuario no autenticado", http.StatusUnauthorized)
		return
	}

	tareaID, err := atoi32(tareaIDStr)
	if err != nil || tareaID <= 0 {
		log.Printf("[HANDLER:Tareas.UpdateTarea] ID inválido: %s", tareaIDStr)
		http.Error(w, "ID inválido, debe ser un número entero", http.StatusBadRequest)
		return
	}

	var req models.TareaUpdateRequest
	err = json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		log.Printf("[HANDLER:Tareas.UpdateTarea] JSON inválido: %v | id=%d user_id=%d", err, tareaID, userID)
		http.Error(w, "JSON inválido: "+err.Error(), http.StatusBadRequest)
		return
	}

	// Limpiar espacios en campos de actualización opcionales (punteros)
	if req.Nombre != nil {
		*req.Nombre = strings.TrimSpace(*req.Nombre)
		if *req.Nombre == "" {
			log.Printf("[HANDLER:Tareas.UpdateTarea] Validación fallida: nombre vacío tras trim | id=%d user_id=%d", tareaID, userID)
			http.Error(w, "El nombre de la tarea no puede quedar vacío tras eliminar espacios", http.StatusBadRequest)
			return
		}
	}
	if req.Descripcion != nil {
		*req.Descripcion = strings.TrimSpace(*req.Descripcion)
	}
	if req.Comentario != nil {
		*req.Comentario = strings.TrimSpace(*req.Comentario)
	}
	if req.Estado != nil {
		*req.Estado = strings.TrimSpace(*req.Estado)
	}
	if req.Prioridad != nil {
		p := strings.ToLower(strings.TrimSpace(*req.Prioridad))
		switch p {
		case "baja", "normal", "alta", "urgente":
			req.Prioridad = &p
		default:
			log.Printf("[HANDLER:Tareas.UpdateTarea] Prioridad inválida: %q | id=%d user_id=%d", *req.Prioridad, tareaID, userID)
			http.Error(w, "Prioridad inválida. Debe ser: baja, normal, alta o urgente", http.StatusBadRequest)
			return
		}
	}

	if req.EstimacionMin != nil && (*req.EstimacionMin < 1 || *req.EstimacionMin > 10080) {
		http.Error(w, "estimacion_min debe estar entre 1 y 10080", http.StatusBadRequest)
		return
	}
	if req.TiempoRealMin != nil && (*req.TiempoRealMin < 1 || *req.TiempoRealMin > 10080) {
		http.Error(w, "tiempo_real_min debe estar entre 1 y 10080", http.StatusBadRequest)
		return
	}
	if req.EstimacionMin != nil && req.ClearEstimacion != nil && *req.ClearEstimacion {
		http.Error(w, "no se puede fijar y quitar estimacion_min a la vez", http.StatusBadRequest)
		return
	}
	if req.TiempoRealMin != nil && req.ClearTiempoReal != nil && *req.ClearTiempoReal {
		http.Error(w, "no se puede fijar y quitar tiempo_real_min a la vez", http.StatusBadRequest)
		return
	}

	if req.PersonaID != nil && *req.PersonaID <= 0 {
		clear := true
		req.ClearPersonaID = &clear
		req.PersonaID = nil
	}

	if !requireOwned(w, r, h.owner, userID,
		repository.Ref{Recurso: repository.Tarea, ID: idOf(req.TareaPadreID)},
		repository.Ref{Recurso: repository.Persona, ID: idOf(req.PersonaID)},
	) {
		return
	}

	// El borrado va por DELETE; por PUT no se puede borrar ni restaurar una tarea.
	req.Eliminado = nil

	tarea, err := h.repo.Update(r.Context(), tareaID, userID, &req)
	if err != nil {
		log.Printf("[HANDLER:Tareas.UpdateTarea] Error en repositorio: %v | id=%d user_id=%d", err, tareaID, userID)
		dbError(w, "error al actualizar la tarea", err)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	log.Printf("[HANDLER:Tareas.UpdateTarea] Éxito: tarea actualizada | id=%d user_id=%d", tarea.ID, userID)
	json.NewEncoder(w).Encode(tarea)
}

// DeleteTarea realiza el borrado lógico de una tarea
func (h *TareasHandler) DeleteTarea(w http.ResponseWriter, r *http.Request) {
	tareaIDStr := chi.URLParam(r, "id")
	userID, ok := middleware.GetUserIDFromContext(r.Context())
	if !ok {
		log.Printf("[HANDLER:Tareas.DeleteTarea] Acceso no autorizado")
		http.Error(w, "Usuario no autenticado", http.StatusUnauthorized)
		return
	}

	tareaID, err := atoi32(tareaIDStr)
	if err != nil || tareaID <= 0 {
		log.Printf("[HANDLER:Tareas.DeleteTarea] ID inválido: %s", tareaIDStr)
		http.Error(w, "ID inválido, debe ser un número entero", http.StatusBadRequest)
		return
	}

	err = h.repo.Delete(r.Context(), tareaID, userID)
	if err != nil {
		log.Printf("[HANDLER:Tareas.DeleteTarea] Error en repositorio: %v | id=%d user_id=%d", err, tareaID, userID)
		dbError(w, "Error al eliminar la tarea", err)
		return
	}

	log.Printf("[HANDLER:Tareas.DeleteTarea] Éxito: tarea eliminada | id=%d user_id=%d", tareaID, userID)
	w.WriteHeader(http.StatusNoContent)
}

// GetTareasByProyecto obtiene todas las tareas pertenecientes a un proyecto específico del usuario
func (h *TareasHandler) GetTareasByProyecto(w http.ResponseWriter, r *http.Request) {
	projectIDStr := chi.URLParam(r, "proyect_id")
	if projectIDStr == "" {
		projectIDStr = chi.URLParam(r, "proyecto_id")
	}

	userID, ok := middleware.GetUserIDFromContext(r.Context())
	if !ok {
		log.Printf("[HANDLER:Tareas.GetTareasByProyecto] Acceso no autorizado")
		http.Error(w, "Usuario no autenticado", http.StatusUnauthorized)
		return
	}

	projectID, err := atoi32(projectIDStr)
	if err != nil || projectID <= 0 {
		log.Printf("[HANDLER:Tareas.GetTareasByProyecto] ID de proyecto inválido: %s", projectIDStr)
		http.Error(w, "ID de proyecto inválido", http.StatusBadRequest)
		return
	}

	tareas, err := h.repo.GetByProyectoID(r.Context(), projectID, userID)
	if err != nil {
		log.Printf("[HANDLER:Tareas.GetTareasByProyecto] Error en repositorio: %v | proyecto_id=%d user_id=%d", err, projectID, userID)
		dbError(w, "Error al obtener tareas del proyecto", err)
		return
	}

	if tareas == nil {
		tareas = []models.TareaResponse{}
	}

	w.Header().Set("Content-Type", "application/json")
	log.Printf("[HANDLER:Tareas.GetTareasByProyecto] Éxito: %d tareas obtenidas | proyecto_id=%d user_id=%d", len(tareas), projectID, userID)
	json.NewEncoder(w).Encode(tareas)
}

// GetTareasByPersona atiende GET /api/personas/{persona_id}/tareas
func (h *TareasHandler) GetTareasByPersona(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserIDFromContext(r.Context())
	if !ok {
		http.Error(w, "Usuario no autenticado", http.StatusUnauthorized)
		return
	}

	personaID, err := atoi32(chi.URLParam(r, "persona_id"))
	if err != nil || personaID <= 0 {
		http.Error(w, "ID de persona inválido", http.StatusBadRequest)
		return
	}

	tareas, err := h.repo.GetByPersonaID(r.Context(), personaID, userID)
	if err != nil {
		log.Printf("[HANDLER:Tareas.GetTareasByPersona] Error en repositorio: %v | persona_id=%d user_id=%d", err, personaID, userID)
		dbError(w, "Error al obtener tareas del contacto", err)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(tareas)
}
