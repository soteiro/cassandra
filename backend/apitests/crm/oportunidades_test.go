package crm

import (
	"context"
	"net/http"
	"strings"
	"testing"

	"cassandra/internal/apitest"
	"cassandra/internal/crmmigrate"
	"cassandra/models"
)

func TestOportunidadesCRUDTransicionesYCierrePostMortem(t *testing.T) {
	api, ana, beto := setup(t)
	ctx := context.Background()

	var cliente models.PersonaResponse
	api.Do(ana, http.MethodPost, "/api/personas", map[string]any{
		"nombre":        "Lucía Cliente",
		"organizacion":  "Acme SpA",
		"tipo_relacion": "prospecto",
	}).Expect(t, http.StatusCreated).JSON(t, &cliente)

	var proyecto models.ProjectResponse
	api.Do(ana, http.MethodPost, "/api/proyects", map[string]any{
		"nombre":                "Web Corporativa Acme",
		"por_que":               "Proyecto comercial",
		"para_que":              "Entregar sitio",
		"criterio_finalizacion": "Publicado",
	}).Expect(t, http.StatusCreated).JSON(t, &proyecto)

	// 1. Crear oportunidad en exploración con fecha de inicio explícita.
	var op models.OportunidadResponse
	api.Do(ana, http.MethodPost, apitest.Path("/api/personas/%d/oportunidades", cliente.ID), map[string]any{
		"titulo":                    "  Rediseño Web Acme  ",
		"monto_estimado":            1500000,
		"origen":                    " Referido ",
		"proximo_seguimiento_fecha": "2026-12-30",
		"proximo_seguimiento_nota":  " Mandar propuesta inicial ",
		"notas":                     " Quieren lanzar en febrero ",
		"fecha_inicio":              "2026-12-10",
	}).Expect(t, http.StatusCreated).JSON(t, &op)

	if op.ID == 0 || op.PersonaID != cliente.ID || op.PersonaNombre != "Lucía Cliente" ||
		op.PersonaOrganizacion != "Acme SpA" || op.Titulo != "Rediseño Web Acme" ||
		op.Etapa != "exploracion" || op.MontoEstimado != 1500000 || op.Origen != "Referido" ||
		op.ProximoSeguimientoFecha == nil || *op.ProximoSeguimientoFecha != "2026-12-30" ||
		op.ProximoSeguimientoNota != "Mandar propuesta inicial" || op.Notas != "Quieren lanzar en febrero" ||
		op.FechaInicio != "2026-12-10" || op.FechaPropuesta != nil || op.FechaCierre != nil {
		t.Fatalf("oportunidad creada inesperada: %+v", op)
	}

	// 2. Pasar a propuesta_enviada: fija fecha_propuesta automáticamente.
	var upd models.OportunidadResponse
	api.Do(ana, http.MethodPut, apitest.Path("/api/oportunidades/%d", op.ID), map[string]any{
		"etapa": "propuesta_enviada",
	}).Expect(t, http.StatusOK).JSON(t, &upd)
	if upd.Etapa != "propuesta_enviada" || upd.FechaPropuesta == nil || upd.FechaCierre != nil {
		t.Fatalf("transición a propuesta_enviada inesperada: %+v", upd)
	}

	// 3. Cerrar como perdida con motivo y aprendizaje post-mortem.
	api.Do(ana, http.MethodPut, apitest.Path("/api/oportunidades/%d", op.ID), map[string]any{
		"etapa":                           "perdida",
		"motivo_cierre":                   "tarde_en_cotizar",
		"aprendizaje_cierre":              "Tardé 7 días en mandar el presupuesto y eligieron antes",
		"clear_proximo_seguimiento_fecha": true,
		"proximo_seguimiento_nota":        "",
	}).Expect(t, http.StatusOK).JSON(t, &upd)
	if upd.Etapa != "perdida" || upd.FechaCierre == nil || upd.MotivoCierre != "tarde_en_cotizar" ||
		upd.AprendizajeCierre != "Tardé 7 días en mandar el presupuesto y eligieron antes" ||
		upd.ProximoSeguimientoFecha != nil {
		t.Fatalf("cierre perdida inesperado: %+v", upd)
	}

	// 4. Reabrir y luego cerrar como ganada vinculando proyecto.
	api.Do(ana, http.MethodPut, apitest.Path("/api/oportunidades/%d", op.ID), map[string]any{
		"etapa": "negociacion",
	}).Expect(t, http.StatusOK).JSON(t, &upd)
	if upd.Etapa != "negociacion" || upd.FechaCierre != nil {
		t.Fatalf("reapertura no limpió fecha_cierre: %+v", upd)
	}

	api.Do(ana, http.MethodPut, apitest.Path("/api/oportunidades/%d", op.ID), map[string]any{
		"etapa":              "ganada",
		"proyecto_id":        proyecto.ID,
		"motivo_cierre":      "confianza_referido",
		"aprendizaje_cierre": "La reunión técnica previa destrabó la confianza",
	}).Expect(t, http.StatusOK).JSON(t, &upd)
	if upd.Etapa != "ganada" || upd.ProyectoID == nil || *upd.ProyectoID != proyecto.ID ||
		upd.ProyectoNombre == nil || *upd.ProyectoNombre != "Web Corporativa Acme" ||
		upd.FechaCierre == nil {
		t.Fatalf("cierre ganada con proyecto inesperado: %+v", upd)
	}

	// 5. Filtros en GET /api/oportunidades y GET /api/personas/{id}/oportunidades.
	var list []models.OportunidadResponse
	api.Do(ana, http.MethodGet, "/api/oportunidades?etapa=ganada", nil).Expect(t, http.StatusOK).JSON(t, &list)
	if len(list) != 1 || list[0].ID != op.ID {
		t.Fatalf("filtro etapa=ganada inesperado: %+v", list)
	}
	api.Do(ana, http.MethodGet, apitest.Path("/api/personas/%d/oportunidades", cliente.ID), nil).Expect(t, http.StatusOK).JSON(t, &list)
	if len(list) != 1 || list[0].ID != op.ID {
		t.Fatalf("listado por persona inesperado: %+v", list)
	}

	// 6. Aislamiento entre usuarios (Beto no puede ver, editar, borrar ni vincular recursos de Ana).
	expectDenied(t, api.Do(beto, http.MethodGet, apitest.Path("/api/oportunidades/%d", op.ID), nil), "GET oportunidad ajena")
	expectDenied(t, api.Do(beto, http.MethodPut, apitest.Path("/api/oportunidades/%d", op.ID), map[string]any{"titulo": "hack"}), "PUT oportunidad ajena")
	expectDenied(t, api.Do(beto, http.MethodDelete, apitest.Path("/api/oportunidades/%d", op.ID), nil), "DELETE oportunidad ajena")
	expectDenied(t, api.Do(beto, http.MethodPost, "/api/oportunidades", map[string]any{
		"persona_id": cliente.ID, "titulo": "Intento ajeno",
	}), "POST oportunidad con persona ajena")
	betoPersona := createPersona(t, api, beto, "Contacto de Beto")
	expectDenied(t, api.Do(beto, http.MethodPost, "/api/oportunidades", map[string]any{
		"persona_id": betoPersona.ID, "proyecto_id": proyecto.ID, "titulo": "Intento proyecto ajeno",
	}), "POST oportunidad con proyecto ajeno")

	// 7. Verificar cifrado en PostgreSQL, eventos sanitizados y eventos.proyecto_id IS NULL.
	var encTitulo, encSegNota, encAprend, encNotas string
	if err := api.DB.QueryRow(ctx, `
		SELECT titulo, COALESCE(proximo_seguimiento_nota,''), COALESCE(aprendizaje_cierre,''), COALESCE(notas,'')
		FROM oportunidades WHERE id = $1`, op.ID).Scan(&encTitulo, &encSegNota, &encAprend, &encNotas); err != nil {
		t.Fatal(err)
	}
	for name, val := range map[string]string{"titulo": encTitulo, "aprendizaje_cierre": encAprend, "notas": encNotas} {
		if !strings.HasPrefix(val, "enc:v1:test-k1:") {
			t.Errorf("oportunidades.%s sin formato cifrado: %q", name, val)
		}
	}
	var evTexto string
	var evConProyecto int
	if err := api.DB.QueryRow(ctx, `
		SELECT COALESCE(string_agg(cambios::text, ' '), ''), COUNT(proyecto_id)
		FROM eventos WHERE entidad = 'oportunidad' AND entidad_id = $1`, op.ID).Scan(&evTexto, &evConProyecto); err != nil {
		t.Fatal(err)
	}
	if evConProyecto != 0 {
		t.Errorf("eventos de oportunidad contaminaron proyecto_id: %d filas", evConProyecto)
	}
	for _, secret := range []string{"Rediseño Web Acme", "Tardé 7 días", "reunión técnica previa", "Quieren lanzar en febrero", "enc:v1:"} {
		if strings.Contains(evTexto, secret) {
			t.Errorf("eventos de oportunidad expuso %q: %s", secret, evTexto)
		}
	}
	if _, err := crmmigrate.Run(ctx, api.DB, api.CRMCipher, crmmigrate.Options{Check: true}); err != nil {
		t.Fatalf("crmmigrate --check falló con oportunidades: %v", err)
	}

	// 8. Validaciones 400.
	api.Do(ana, http.MethodPost, "/api/oportunidades", map[string]any{"persona_id": cliente.ID, "titulo": ""}).Expect(t, http.StatusBadRequest)
	api.Do(ana, http.MethodPost, "/api/oportunidades", map[string]any{"persona_id": cliente.ID, "titulo": "X", "etapa": "inventada"}).Expect(t, http.StatusBadRequest)
	api.Do(ana, http.MethodPost, "/api/oportunidades", map[string]any{"persona_id": cliente.ID, "titulo": "X", "motivo_cierre": "nada"}).Expect(t, http.StatusBadRequest)
	api.Do(ana, http.MethodPost, "/api/oportunidades", map[string]any{"persona_id": cliente.ID, "titulo": "X", "monto_estimado": -100}).Expect(t, http.StatusBadRequest)

	// 9. Borrado lógico.
	api.Do(ana, http.MethodDelete, apitest.Path("/api/oportunidades/%d", op.ID), nil).Expect(t, http.StatusNoContent)
	api.Do(ana, http.MethodGet, apitest.Path("/api/oportunidades/%d", op.ID), nil).Expect(t, http.StatusNotFound)
}
