package finanzas

import (
	"net/http"
	"strings"
	"testing"

	"cassandra/internal/apitest"
	"cassandra/models"
)

const pathProyects = "/api/proyects"

func crearProyecto(t *testing.T, api *apitest.API, u *apitest.User, nombre string, padreID *int) models.ProjectResponse {
	t.Helper()
	body := map[string]any{
		"nombre":                nombre,
		"estado":                models.ProjectEstadoEnProceso,
		"por_que":               "motivo de prueba",
		"para_que":              "objetivo de prueba",
		"criterio_finalizacion": "criterio de prueba",
	}
	if padreID != nil {
		body["proyecto_padre_id"] = *padreID
	}
	var p models.ProjectResponse
	api.Do(u, http.MethodPost, pathProyects, body).Expect(t, http.StatusCreated).JSON(t, &p)
	return p
}

func TestPlantilla_ProyectoPadreCRUDYClear(t *testing.T) {
	api, a, _ := setup(t)
	padre1 := crearProyecto(t, api, a, "Cliente Alfa", nil)
	padre2 := crearProyecto(t, api, a, "Cliente Beta", nil)

	// Alta con proyecto padre.
	it := crearItem(t, api, a, "ingreso", 1_800_000, 2026, 6, map[string]any{
		"nombre":      "Retainer mensual",
		"proyecto_id": padre1.ID,
	})
	if it.ProyectoID == nil || *it.ProyectoID != padre1.ID || it.ProyectoNombre == nil || *it.ProyectoNombre != "Cliente Alfa" {
		t.Fatalf("ítem creado con proyecto = %+v", it)
	}

	// GET por ID y GET por período devuelven proyecto_id y proyecto_nombre.
	var got models.FinanzasPlantillaResponse
	api.Do(a, http.MethodGet, apitest.Path("%s/%d", pathPlant, it.ID), nil).Expect(t, http.StatusOK).JSON(t, &got)
	if got.ProyectoID == nil || *got.ProyectoID != padre1.ID || got.ProyectoNombre == nil || *got.ProyectoNombre != "Cliente Alfa" {
		t.Errorf("GET por ID = %+v", got)
	}
	items := plantilla(t, api, a, 2026, 6)
	if len(items) != 1 || items[0].ProyectoID == nil || *items[0].ProyectoID != padre1.ID || items[0].ProyectoNombre == nil || *items[0].ProyectoNombre != "Cliente Alfa" {
		t.Errorf("GET por período = %+v", items)
	}

	// PUT parcial sin proyecto_id conserva el proyecto actual.
	api.Do(a, http.MethodPut, apitest.Path("%s/%d", pathPlant, it.ID), map[string]any{"monto": 1_900_000}).Expect(t, http.StatusOK)
	got = models.FinanzasPlantillaResponse{}
	api.Do(a, http.MethodGet, apitest.Path("%s/%d", pathPlant, it.ID), nil).Expect(t, http.StatusOK).JSON(t, &got)
	if got.Monto != 1_900_000 || got.ProyectoID == nil || *got.ProyectoID != padre1.ID {
		t.Errorf("tras PUT parcial sin proyecto_id = %+v", got)
	}

	// Cambiar a otro proyecto padre.
	var updated models.FinanzasPlantillaResponse
	api.Do(a, http.MethodPut, apitest.Path("%s/%d", pathPlant, it.ID), map[string]any{"proyecto_id": padre2.ID}).
		Expect(t, http.StatusOK).JSON(t, &updated)
	if updated.ProyectoID == nil || *updated.ProyectoID != padre2.ID || updated.ProyectoNombre == nil || *updated.ProyectoNombre != "Cliente Beta" {
		t.Errorf("tras cambiar proyecto_id = %+v", updated)
	}

	// Desvincular con clear_proyecto_id: true.
	var cleared models.FinanzasPlantillaResponse
	api.Do(a, http.MethodPut, apitest.Path("%s/%d", pathPlant, it.ID), map[string]any{"clear_proyecto_id": true}).
		Expect(t, http.StatusOK).JSON(t, &cleared)
	if cleared.ProyectoID != nil || cleared.ProyectoNombre != nil {
		t.Errorf("tras clear_proyecto_id = %+v; se esperaba nil", cleared)
	}
	got = models.FinanzasPlantillaResponse{}
	api.Do(a, http.MethodGet, apitest.Path("%s/%d", pathPlant, it.ID), nil).Expect(t, http.StatusOK).JSON(t, &got)
	if got.ProyectoID != nil || got.ProyectoNombre != nil {
		t.Errorf("GET tras clear_proyecto_id = %+v; se esperaba nil", got)
	}
}

func TestPlantilla_ProyectoValidacionesYAislamiento(t *testing.T) {
	api, a, b := setup(t)
	padreA := crearProyecto(t, api, a, nombreSecret, nil)
	subA := crearProyecto(t, api, a, "Subproyecto Interno", &padreA.ID)
	borradoA := crearProyecto(t, api, a, "Proyecto Borrado", nil)
	api.Do(a, http.MethodDelete, apitest.Path("%s/%d", pathProyects, borradoA.ID), nil).Expect(t, http.StatusNoContent)

	// Subproyecto rechazado con 400 en POST.
	api.Do(a, http.MethodPost, pathPlant, map[string]any{
		"nombre": "Ingreso subproyecto", "tipo": "ingreso", "monto": 100_000, "anio": 2026, "mes": 6, "proyecto_id": subA.ID,
	}).Expect(t, http.StatusBadRequest)

	// ID inválido (0 y negativo) rechazado con 400 en POST.
	for _, badID := range []int{0, -5} {
		api.Do(a, http.MethodPost, pathPlant, map[string]any{
			"nombre": "Ingreso invalido", "tipo": "ingreso", "monto": 100_000, "anio": 2026, "mes": 6, "proyecto_id": badID,
		}).Expect(t, http.StatusBadRequest)
	}

	// Proyecto inexistente o borrado rechazado con 404 en POST.
	api.Do(a, http.MethodPost, pathPlant, map[string]any{
		"nombre": "Ingreso inexistente", "tipo": "ingreso", "monto": 100_000, "anio": 2026, "mes": 6, "proyecto_id": 999999,
	}).Expect(t, http.StatusNotFound)
	api.Do(a, http.MethodPost, pathPlant, map[string]any{
		"nombre": "Ingreso borrado", "tipo": "ingreso", "monto": 100_000, "anio": 2026, "mes": 6, "proyecto_id": borradoA.ID,
	}).Expect(t, http.StatusNotFound)

	// Proyecto ajeno (de A) rechazado con 404 al intentar usarlo desde B, sin filtrar nombre.
	resAjeno := api.Do(b, http.MethodPost, pathPlant, map[string]any{
		"nombre": "Hack", "tipo": "ingreso", "monto": 100_000, "anio": 2026, "mes": 6, "proyecto_id": padreA.ID,
	}).Expect(t, http.StatusNotFound)
	if strings.Contains(string(resAjeno.Body), nombreSecret) {
		t.Errorf("POST con proyecto ajeno filtra datos de A: %s", resAjeno.Body)
	}

	// Mismas validaciones en PUT.
	itA := crearItem(t, api, a, "ingreso", 500_000, 2026, 6, map[string]any{"proyecto_id": padreA.ID})
	api.Do(a, http.MethodPut, apitest.Path("%s/%d", pathPlant, itA.ID), map[string]any{"proyecto_id": subA.ID}).Expect(t, http.StatusBadRequest)
	api.Do(a, http.MethodPut, apitest.Path("%s/%d", pathPlant, itA.ID), map[string]any{"proyecto_id": 0}).Expect(t, http.StatusBadRequest)
	api.Do(a, http.MethodPut, apitest.Path("%s/%d", pathPlant, itA.ID), map[string]any{"proyecto_id": borradoA.ID}).Expect(t, http.StatusNotFound)

	itB := crearItem(t, api, b, "ingreso", 500_000, 2026, 6, nil)
	resPutAjeno := api.Do(b, http.MethodPut, apitest.Path("%s/%d", pathPlant, itB.ID), map[string]any{"proyecto_id": padreA.ID}).Expect(t, http.StatusNotFound)
	if strings.Contains(string(resPutAjeno.Body), nombreSecret) {
		t.Errorf("PUT con proyecto ajeno filtra datos de A: %s", resPutAjeno.Body)
	}
}

func TestClonar_PreservaProyectoID(t *testing.T) {
	api, a, _ := setup(t)
	padre := crearProyecto(t, api, a, "Consultoría", nil)
	crearItem(t, api, a, "ingreso", 2_000_000, 2026, 7, map[string]any{
		"nombre":      "Mensualidad",
		"estado":      "completado",
		"proyecto_id": padre.ID,
	})
	crearItem(t, api, a, "egreso", 300_000, 2026, 7, map[string]any{
		"nombre": "Supermercado",
	})

	out := clonar(t, api, a, 2026, 7, 2026, 8)
	if out.RegistrosClonados != 2 {
		t.Fatalf("registros clonados = %d; se esperaba 2", out.RegistrosClonados)
	}

	agosto := plantilla(t, api, a, 2026, 8)
	if len(agosto) != 2 {
		t.Fatalf("ítems agosto = %+v", agosto)
	}
	porNombre := map[string]models.FinanzasPlantillaResponse{}
	for _, it := range agosto {
		porNombre[it.Nombre] = it
	}
	ing := porNombre["Mensualidad"]
	if ing.Estado != "pendiente" || ing.ProyectoID == nil || *ing.ProyectoID != padre.ID || ing.ProyectoNombre == nil || *ing.ProyectoNombre != "Consultoría" {
		t.Errorf("ingreso clonado no conservó proyecto_id: %+v", ing)
	}
	egr := porNombre["Supermercado"]
	if egr.ProyectoID != nil || egr.ProyectoNombre != nil {
		t.Errorf("egreso clonado debería quedar sin proyecto: %+v", egr)
	}
}

// Borrar lógicamente un proyecto no rompe los movimientos históricos que ya apuntaban a él.
func TestPlantilla_ProyectoBorradoSigueReferenciado(t *testing.T) {
	api, a, _ := setup(t)
	padre := crearProyecto(t, api, a, "Proyecto Histórico", nil)
	it := crearItem(t, api, a, "ingreso", 900_000, 2026, 5, map[string]any{"proyecto_id": padre.ID})
	api.Do(a, http.MethodDelete, apitest.Path("%s/%d", pathProyects, padre.ID), nil).Expect(t, http.StatusNoContent)

	var got models.FinanzasPlantillaResponse
	api.Do(a, http.MethodGet, apitest.Path("%s/%d", pathPlant, it.ID), nil).Expect(t, http.StatusOK).JSON(t, &got)
	if got.ProyectoID == nil || *got.ProyectoID != padre.ID || got.ProyectoNombre == nil || *got.ProyectoNombre != "Proyecto Histórico" {
		t.Errorf("ítem tras borrar proyecto = %+v", got)
	}
}

// Vincular, editar o clonar movimientos de finanzas no debe contaminar la actividad del proyecto.
func TestPlantilla_NoContaminaActividadDelProyecto(t *testing.T) {
	api, a, _ := setup(t)
	padre := crearProyecto(t, api, a, "Proyecto Limpio", nil)

	it := crearItem(t, api, a, "ingreso", 1_500_000, 2026, 9, map[string]any{
		"nombre":      "Pago confidencial",
		"proyecto_id": padre.ID,
	})
	api.Do(a, http.MethodPut, apitest.Path("%s/%d", pathPlant, it.ID), map[string]any{"monto": 1_600_000}).Expect(t, http.StatusOK)
	clonar(t, api, a, 2026, 9, 2026, 10)

	var eventos []models.EventoActividad
	api.Do(a, http.MethodGet, apitest.Path("%s/%d/actividad", pathProyects, padre.ID), nil).
		Expect(t, http.StatusOK).JSON(t, &eventos)
	for _, ev := range eventos {
		if ev.Entidad == "plantilla_finanzas" {
			t.Errorf("la actividad del proyecto no debe incluir eventos de plantilla_finanzas: %+v", ev)
		}
	}
}
