package crm

import (
	"net/http"
	"strings"
	"testing"

	"cassandra/internal/apitest"
	"cassandra/models"
)

func TestVinculosCRMConProyectosYTareas(t *testing.T) {
	api, ana, beto := setup(t)

	cliente := createPersona(t, api, ana, "Lucía Cliente")
	tercero := createPersona(t, api, ana, "Carlos Accesos")

	// 1. Crear proyecto vinculado a un cliente del CRM.
	var proj models.ProjectResponse
	api.Do(ana, http.MethodPost, "/api/proyects", map[string]any{
		"nombre":                "Portal Cliente Lucía",
		"por_que":               "Proyecto freelance",
		"para_que":              "Entregar portal",
		"criterio_finalizacion": "En producción",
		"persona_id":            cliente.ID,
	}).Expect(t, http.StatusCreated).JSON(t, &proj)

	if proj.PersonaID == nil || *proj.PersonaID != cliente.ID ||
		proj.PersonaNombre == nil || *proj.PersonaNombre != "Lucía Cliente" {
		t.Fatalf("proyecto creado sin vínculo CRM descifrado: %+v", proj)
	}

	// GET /api/proyects/{id} y GET /api/personas/{id}/proyectos exponen el vínculo.
	var projByID models.ProjectResponse
	api.Do(ana, http.MethodGet, apitest.Path("/api/proyects/%d", proj.ID), nil).Expect(t, http.StatusOK).JSON(t, &projByID)
	if projByID.PersonaID == nil || *projByID.PersonaID != cliente.ID ||
		projByID.PersonaNombre == nil || *projByID.PersonaNombre != "Lucía Cliente" {
		t.Fatalf("GET proyecto sin persona_nombre: %+v", projByID)
	}

	var projsPersona []models.ProjectResponse
	api.Do(ana, http.MethodGet, apitest.Path("/api/personas/%d/proyectos", cliente.ID), nil).Expect(t, http.StatusOK).JSON(t, &projsPersona)
	if len(projsPersona) != 1 || projsPersona[0].ID != proj.ID {
		t.Fatalf("GET proyectos por persona inesperado: %+v", projsPersona)
	}

	// 2. Crear tarea bloqueada esperando a un contacto externo.
	var tarea models.TareaResponse
	api.Do(ana, http.MethodPost, "/api/tareas", map[string]any{
		"nombre":     "Recibir accesos SSH del servidor",
		"estado":     "Bloqueado",
		"proyect_id": proj.ID,
		"persona_id": tercero.ID,
	}).Expect(t, http.StatusCreated).JSON(t, &tarea)

	if tarea.PersonaID == nil || *tarea.PersonaID != tercero.ID ||
		tarea.PersonaNombre == nil || *tarea.PersonaNombre != "Carlos Accesos" {
		t.Fatalf("tarea creada sin persona_nombre descifrado: %+v", tarea)
	}

	// Consultar tareas por persona y por proyecto.
	var tareasPersona []models.TareaResponse
	api.Do(ana, http.MethodGet, apitest.Path("/api/personas/%d/tareas", tercero.ID), nil).Expect(t, http.StatusOK).JSON(t, &tareasPersona)
	if len(tareasPersona) != 1 || tareasPersona[0].ID != tarea.ID ||
		tareasPersona[0].ProyectoNombre == nil || *tareasPersona[0].ProyectoNombre != "Portal Cliente Lucía" {
		t.Fatalf("GET tareas por persona inesperado: %+v", tareasPersona)
	}

	var tareasProj []models.TareaResponse
	api.Do(ana, http.MethodGet, apitest.Path("/api/proyects/%d/tareas", proj.ID), nil).Expect(t, http.StatusOK).JSON(t, &tareasProj)
	if len(tareasProj) != 1 || tareasProj[0].PersonaNombre == nil || *tareasProj[0].PersonaNombre != "Carlos Accesos" {
		t.Fatalf("GET tareas por proyecto sin persona_nombre: %+v", tareasProj)
	}

	// 3. Limpiar persona_id con clear_persona_id en PUT.
	var updTarea models.TareaUpdateResponse
	api.Do(ana, http.MethodPut, apitest.Path("/api/tareas/%d", tarea.ID), map[string]any{
		"clear_persona_id": true,
	}).Expect(t, http.StatusOK).JSON(t, &updTarea)
	if updTarea.PersonaID != nil || updTarea.PersonaNombre != nil {
		t.Fatalf("clear_persona_id en tarea no limpió vínculo: %+v", updTarea)
	}

	var updProj models.ProjectUpdateResponse
	api.Do(ana, http.MethodPut, apitest.Path("/api/proyects/%d", proj.ID), map[string]any{
		"clear_persona_id": true,
	}).Expect(t, http.StatusOK).JSON(t, &updProj)
	if updProj.PersonaID != nil || updProj.PersonaNombre != nil {
		t.Fatalf("clear_persona_id en proyecto no limpió vínculo: %+v", updProj)
	}

	// 4. Aislamiento: Beto no puede vincular un contacto de Ana a su proyecto o tarea.
	var betoProj models.ProjectResponse
	api.Do(beto, http.MethodPost, "/api/proyects", map[string]any{
		"nombre":                "Proyecto Beto",
		"por_que":               "Test",
		"para_que":              "Test",
		"criterio_finalizacion": "Hecho",
	}).Expect(t, http.StatusCreated).JSON(t, &betoProj)

	expectDenied(t, api.Do(beto, http.MethodPost, "/api/proyects", map[string]any{
		"nombre":                "Proyecto Con Cliente Ajeno",
		"por_que":               "Test",
		"para_que":              "Test",
		"criterio_finalizacion": "Hecho",
		"persona_id":            cliente.ID,
	}), "POST proyecto con persona ajena")

	expectDenied(t, api.Do(beto, http.MethodPost, "/api/tareas", map[string]any{
		"nombre":     "Tarea con contacto ajeno",
		"proyect_id": betoProj.ID,
		"persona_id": tercero.ID,
	}), "POST tarea con persona ajena")

	// 5. Verificar que las rutas de integración MCP (api_keys) no exponen datos del CRM.
	var keyResp struct {
		Token string `json:"token"`
	}
	api.Do(ana, http.MethodPost, "/api/api-keys", map[string]any{
		"nombre":          "key-test",
		"todos_proyectos": true,
		"scopes":          []string{"tasks:read"},
	}).Expect(t, http.StatusCreated).JSON(t, &keyResp)

	// Volver a vincular cliente y tercero antes de consultar con la API key.
	api.Do(ana, http.MethodPut, apitest.Path("/api/proyects/%d", proj.ID), map[string]any{"persona_id": cliente.ID}).Expect(t, http.StatusOK)
	api.Do(ana, http.MethodPut, apitest.Path("/api/tareas/%d", tarea.ID), map[string]any{"persona_id": tercero.ID}).Expect(t, http.StatusOK)

	reqProj, _ := http.NewRequest(http.MethodGet, api.Server.URL+"/api/integrations/projects", nil)
	reqProj.Header.Set("Authorization", "Bearer "+keyResp.Token)
	resProj, err := http.DefaultClient.Do(reqProj)
	if err != nil {
		t.Fatal(err)
	}
	defer resProj.Body.Close()
	if resProj.StatusCode != http.StatusOK {
		t.Fatalf("GET /api/integrations/projects devolvió %d", resProj.StatusCode)
	}
	buf := make([]byte, 8192)
	n, _ := resProj.Body.Read(buf)
	bodyProj := string(buf[:n])
	if strings.Contains(bodyProj, "Lucía Cliente") || strings.Contains(bodyProj, "persona_id") {
		t.Errorf("endpoint MCP projects filtró datos del CRM: %s", bodyProj)
	}

	reqTasks, _ := http.NewRequest(http.MethodGet, api.Server.URL+apitest.Path("/api/integrations/projects/%d/tasks", proj.ID), nil)
	reqTasks.Header.Set("Authorization", "Bearer "+keyResp.Token)
	resTasks, err := http.DefaultClient.Do(reqTasks)
	if err != nil {
		t.Fatal(err)
	}
	defer resTasks.Body.Close()
	if resTasks.StatusCode != http.StatusOK {
		t.Fatalf("GET /api/integrations/projects/tasks devolvió %d", resTasks.StatusCode)
	}
	n2, _ := resTasks.Body.Read(buf)
	bodyTasks := string(buf[:n2])
	if strings.Contains(bodyTasks, "Carlos Accesos") || strings.Contains(bodyTasks, "persona_id") {
		t.Errorf("endpoint MCP tasks filtró datos del CRM: %s", bodyTasks)
	}
}
