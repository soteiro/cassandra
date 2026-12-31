package crm

import (
	"context"
	"net/http"
	"strings"
	"testing"

	"cassandra/internal/apitest"
	"cassandra/models"
)

func createEmpresa(t *testing.T, api *apitest.API, u *apitest.User, nombre string) models.EmpresaResponse {
	t.Helper()
	var e models.EmpresaResponse
	api.Do(u, http.MethodPost, "/api/empresas", map[string]any{
		"nombre": nombre,
	}).Expect(t, http.StatusCreated).JSON(t, &e)
	return e
}

func listEmpresas(t *testing.T, api *apitest.API, u *apitest.User) []models.EmpresaResponse {
	t.Helper()
	var list []models.EmpresaResponse
	api.Do(u, http.MethodGet, "/api/empresas", nil).Expect(t, http.StatusOK).JSON(t, &list)
	return list
}

func TestEmpresasCRUDYOrden(t *testing.T) {
	api, ana, _ := setup(t)

	if list := listEmpresas(t, api, ana); len(list) != 0 {
		t.Fatalf("listado inicial = %+v, se esperaba vacío", list)
	}

	// Crear con espacios extra: recorta y colapsa.
	zeta := createEmpresa(t, api, ana, "  Zeta   Labs  ")
	if zeta.ID == 0 || zeta.UserID != ana.ID || zeta.Nombre != "Zeta Labs" || zeta.TotalContactos != 0 || zeta.Eliminado {
		t.Fatalf("empresa creada inesperada: %+v", zeta)
	}
	alpha := createEmpresa(t, api, ana, "alpha spa")

	// Listado en orden alfabético case-insensitive.
	list := listEmpresas(t, api, ana)
	if len(list) != 2 || list[0].ID != alpha.ID || list[1].ID != zeta.ID {
		t.Fatalf("orden inesperado: %+v", list)
	}

	// Validaciones básicas.
	api.Do(ana, http.MethodPost, "/api/empresas", map[string]any{"nombre": "   "}).Expect(t, http.StatusBadRequest)
	api.Do(ana, http.MethodPost, "/api/empresas", map[string]any{"nombre": strings.Repeat("x", 151)}).Expect(t, http.StatusBadRequest)
	api.Do(ana, http.MethodPut, apitest.Path("/api/empresas/%d", alpha.ID), map[string]any{"nombre": "   "}).Expect(t, http.StatusBadRequest)
	api.Do(ana, http.MethodPut, "/api/empresas/abc", map[string]any{"nombre": "Ok"}).Expect(t, http.StatusBadRequest)
	api.Do(ana, http.MethodPut, "/api/empresas/999999", map[string]any{"nombre": "Ok"}).Expect(t, http.StatusNotFound)
	api.Do(ana, http.MethodDelete, "/api/empresas/999999", nil).Expect(t, http.StatusNotFound)

	// Renombrar empresa.
	var upd models.EmpresaResponse
	api.Do(ana, http.MethodPut, apitest.Path("/api/empresas/%d", alpha.ID), map[string]any{
		"nombre": "  Alpha  Corp  ",
	}).Expect(t, http.StatusOK).JSON(t, &upd)
	if upd.Nombre != "Alpha Corp" {
		t.Fatalf("nombre renombrado = %q, se esperaba %q", upd.Nombre, "Alpha Corp")
	}

	// Vincular una persona y luego eliminar la empresa: persona.empresa_id queda NULL.
	var p models.PersonaResponse
	api.Do(ana, http.MethodPost, "/api/personas", map[string]any{
		"nombre":     "Lucía",
		"empresa_id": alpha.ID,
	}).Expect(t, http.StatusCreated).JSON(t, &p)
	if p.EmpresaID == nil || *p.EmpresaID != alpha.ID || p.Organizacion != "Alpha Corp" {
		t.Fatalf("persona vinculada inesperada: %+v", p)
	}

	api.Do(ana, http.MethodDelete, apitest.Path("/api/empresas/%d", alpha.ID), nil).Expect(t, http.StatusNoContent)
	api.Do(ana, http.MethodDelete, apitest.Path("/api/empresas/%d", alpha.ID), nil).Expect(t, http.StatusNotFound)

	list = listEmpresas(t, api, ana)
	if len(list) != 1 || list[0].ID != zeta.ID {
		t.Fatalf("listado tras borrar = %+v", list)
	}

	gotPersona := getPersona(t, api, ana, p.ID)
	if gotPersona.EmpresaID != nil {
		t.Fatalf("persona.empresa_id tras borrar empresa = %v, se esperaba nil", *gotPersona.EmpresaID)
	}
}

func TestEmpresasOwnershipAislamiento(t *testing.T) {
	api, ana, beto := setup(t)

	empAna := createEmpresa(t, api, ana, "Estudio Norte")

	// Beto puede crear una empresa con el mismo nombre (scope por usuario).
	empBeto := createEmpresa(t, api, beto, "Estudio Norte")
	if empBeto.ID == empAna.ID {
		t.Fatalf("esperaba IDs distintos entre usuarios")
	}

	// Beto no ve la empresa de Ana en su listado ni puede editarla o borrarla.
	listBeto := listEmpresas(t, api, beto)
	if len(listBeto) != 1 || listBeto[0].ID != empBeto.ID {
		t.Fatalf("listado de Beto = %+v", listBeto)
	}
	expectDenied(t, api.Do(beto, http.MethodPut, apitest.Path("/api/empresas/%d", empAna.ID), map[string]any{"nombre": "Hack"}), "PUT empresa ajena")
	expectDenied(t, api.Do(beto, http.MethodDelete, apitest.Path("/api/empresas/%d", empAna.ID), nil), "DELETE empresa ajena")

	// Beto no puede vincular una persona a la empresa de Ana.
	expectDenied(t, api.Do(beto, http.MethodPost, "/api/personas", map[string]any{
		"nombre":     "Intruso",
		"empresa_id": empAna.ID,
	}), "POST persona con empresa_id ajena")

	pBeto := createPersona(t, api, beto, "Contacto Beto")
	expectDenied(t, api.Do(beto, http.MethodPut, apitest.Path("/api/personas/%d", pBeto.ID), map[string]any{
		"empresa_id": empAna.ID,
	}), "PUT persona con empresa_id ajena")
}

func TestEmpresasDeduplicacionMayusculasAcentosEspacios(t *testing.T) {
	api, ana, _ := setup(t)

	base := createEmpresa(t, api, ana, "Café del Sur")

	// Duplicado en POST por mayúsculas, acentos y espacios.
	for _, dup := range []string{"cafe del sur", "  CAFE   DEL   SUR ", "café  del  súr"} {
		api.Do(ana, http.MethodPost, "/api/empresas", map[string]any{
			"nombre": dup,
		}).Expect(t, http.StatusConflict)
	}

	// Crear otra empresa y verificar que renombrar a duplicado da 409.
	otra := createEmpresa(t, api, ana, "Norte Tech")
	api.Do(ana, http.MethodPut, apitest.Path("/api/empresas/%d", otra.ID), map[string]any{
		"nombre": "  cafe del sur  ",
	}).Expect(t, http.StatusConflict)

	// Renombrar la misma empresa cambiando solo mayúsculas/acentos SÍ se permite (no choca consigo misma).
	var renamed models.EmpresaResponse
	api.Do(ana, http.MethodPut, apitest.Path("/api/empresas/%d", base.ID), map[string]any{
		"nombre": "Café del SUR",
	}).Expect(t, http.StatusOK).JSON(t, &renamed)
	if renamed.Nombre != "Café del SUR" {
		t.Fatalf("nombre = %q, se esperaba %q", renamed.Nombre, "Café del SUR")
	}

	// Si se elimina una empresa, luego se puede crear nuevamente con el mismo nombre.
	api.Do(ana, http.MethodDelete, apitest.Path("/api/empresas/%d", otra.ID), nil).Expect(t, http.StatusNoContent)
	recreada := createEmpresa(t, api, ana, "norte tech")
	if recreada.ID == otra.ID {
		t.Fatalf("se esperaba nuevo ID tras borrar y recrear")
	}
}

func TestPersonasVinculoFindOrCreateYRenombre(t *testing.T) {
	api, ana, _ := setup(t)

	// 1. Crear persona escribiendo texto libre crea la empresa automáticamente.
	var p1 models.PersonaResponse
	api.Do(ana, http.MethodPost, "/api/personas", map[string]any{
		"nombre":       "Carla",
		"organizacion": "  Café   Andino  ",
	}).Expect(t, http.StatusCreated).JSON(t, &p1)
	if p1.EmpresaID == nil || *p1.EmpresaID <= 0 || p1.Organizacion != "Café Andino" {
		t.Fatalf("p1 inesperada: %+v", p1)
	}

	// 2. Crear segunda persona con distinto casing/acentos/espacios reutiliza la misma empresa y su nombre canónico.
	var p2 models.PersonaResponse
	api.Do(ana, http.MethodPost, "/api/personas", map[string]any{
		"nombre":       "Diego",
		"organizacion": "cafe andino",
	}).Expect(t, http.StatusCreated).JSON(t, &p2)
	if p2.EmpresaID == nil || *p2.EmpresaID != *p1.EmpresaID || p2.Organizacion != "Café Andino" {
		t.Fatalf("p2 debía reutilizar empresa de p1: p1=%+v p2=%+v", p1, p2)
	}

	// total_contactos = 2.
	emps := listEmpresas(t, api, ana)
	if len(emps) != 1 || emps[0].TotalContactos != 2 {
		t.Fatalf("empresas = %+v, se esperaba 1 con total_contactos=2", emps)
	}

	// 3. Borrar p2 baja total_contactos a 1.
	api.Do(ana, http.MethodDelete, apitest.Path("/api/personas/%d", p2.ID), nil).Expect(t, http.StatusNoContent)
	emps = listEmpresas(t, api, ana)
	if len(emps) != 1 || emps[0].TotalContactos != 1 {
		t.Fatalf("tras borrar p2, empresas = %+v", emps)
	}

	// 4. Renombrar la empresa se refleja en GET /api/personas/{id} y GET /api/personas.
	api.Do(ana, http.MethodPut, apitest.Path("/api/empresas/%d", *p1.EmpresaID), map[string]any{
		"nombre": "Café Andino SpA",
	}).Expect(t, http.StatusOK)

	got := getPersona(t, api, ana, p1.ID)
	if got.Organizacion != "Café Andino SpA" {
		t.Fatalf("GET persona tras renombre: organizacion=%q, se esperaba %q", got.Organizacion, "Café Andino SpA")
	}
	found := false
	for _, p := range listPersonas(t, api, ana) {
		if p.ID == p1.ID {
			found = true
			if p.Organizacion != "Café Andino SpA" {
				t.Fatalf("GET personas tras renombre: organizacion=%q, se esperaba %q", p.Organizacion, "Café Andino SpA")
			}
		}
	}
	if !found {
		t.Fatalf("p1 no apareció en listado")
	}

	// 5. PUT organizacion="" limpia empresa_id y organizacion.
	var cleared models.PersonaResponse
	api.Do(ana, http.MethodPut, apitest.Path("/api/personas/%d", p1.ID), map[string]any{
		"organizacion": "",
	}).Expect(t, http.StatusOK).JSON(t, &cleared)
	if cleared.EmpresaID != nil || cleared.Organizacion != "" {
		t.Fatalf("tras limpiar organizacion: %+v", cleared)
	}

	// 6. Vincular por empresa_id y luego limpiar con clear_empresa_id.
	var relinked models.PersonaResponse
	api.Do(ana, http.MethodPut, apitest.Path("/api/personas/%d", p1.ID), map[string]any{
		"empresa_id": *p1.EmpresaID,
	}).Expect(t, http.StatusOK).JSON(t, &relinked)
	if relinked.EmpresaID == nil || *relinked.EmpresaID != *p1.EmpresaID || relinked.Organizacion != "Café Andino SpA" {
		t.Fatalf("relinked inesperado: %+v", relinked)
	}

	var clearedByFlag models.PersonaResponse
	api.Do(ana, http.MethodPut, apitest.Path("/api/personas/%d", p1.ID), map[string]any{
		"clear_empresa_id": true,
	}).Expect(t, http.StatusOK).JSON(t, &clearedByFlag)
	if clearedByFlag.EmpresaID != nil || clearedByFlag.Organizacion != "" {
		t.Fatalf("tras clear_empresa_id: %+v", clearedByFlag)
	}
}

func TestEmpresasCifradoEnSQLYEventos(t *testing.T) {
	api, ana, _ := setup(t)
	ctx := context.Background()

	emp := createEmpresa(t, api, ana, "SecretaCorp SpA")
	api.Do(ana, http.MethodPut, apitest.Path("/api/empresas/%d", emp.ID), map[string]any{
		"nombre": "UltraSecreta SA",
	}).Expect(t, http.StatusOK)

	var rawNombre string
	if err := api.DB.QueryRow(ctx, `SELECT nombre FROM empresas WHERE id = $1`, emp.ID).Scan(&rawNombre); err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(rawNombre, "enc:v1:test-k1:") {
		t.Fatalf("empresas.nombre sin formato cifrado: %q", rawNombre)
	}
	if strings.Contains(rawNombre, "Secreta") || strings.Contains(rawNombre, "UltraSecreta") {
		t.Fatalf("empresas.nombre expone texto en claro: %q", rawNombre)
	}

	// Eventos tampoco deben filtrar el nombre en claro.
	var evTexto string
	if err := api.DB.QueryRow(ctx, `SELECT COALESCE(string_agg(cambios::text, ' '), '') FROM eventos WHERE entidad = 'empresas'`).Scan(&evTexto); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(evTexto, "SecretaCorp") || strings.Contains(evTexto, "UltraSecreta") {
		t.Fatalf("eventos de empresas contienen texto en claro: %s", evTexto)
	}
}
