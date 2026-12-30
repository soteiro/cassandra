package analiticas

import (
	"context"
	"net/http"
	"testing"
	"time"

	"cassandra/models"
)

func TestComercialValidacionesYAislamiento(t *testing.T) {
	api, ana, beto := setup(t)

	if res := api.Do(nil, http.MethodGet, "/api/analiticas/comercial", nil); res.Status != http.StatusUnauthorized {
		t.Fatalf("esperaba 401 sin sesión, obtuve %d", res.Status)
	}
	if res := api.Do(ana, http.MethodGet, "/api/analiticas/comercial?periodo=invalido", nil); res.Status != http.StatusBadRequest {
		t.Fatalf("esperaba 400 periodo inválido, obtuve %d", res.Status)
	}

	// Ana crea contacto, oportunidad, proyecto, ingreso y bloqueo; Beto no debe ver nada.
	cliID := ok(t, api.Do(ana, http.MethodPost, "/api/personas", map[string]any{
		"nombre":        "Elena Cliente",
		"organizacion":  "Studio Norte",
		"tipo_relacion": "cliente",
	})).ID(t)

	ok(t, api.Do(ana, http.MethodPost, "/api/oportunidades", map[string]any{
		"persona_id":     cliID,
		"titulo":         "Rediseño Ecommerce",
		"etapa":          "propuesta_enviada",
		"monto_estimado": 1200000,
		"origen":         "Referido",
		"fecha_inicio":   "2026-12-01",
	}))

	var betoRes models.ComercialResumen
	ok(t, api.Do(beto, http.MethodGet, "/api/analiticas/comercial?periodo=historico&ahora=2026-12-20T12:00", nil)).JSON(t, &betoRes)
	if betoRes.Embudo.ActivasTotal != 0 || len(betoRes.Clientes) != 0 || betoRes.FriccionTerceros.TotalTareasBloqueadas != 0 {
		t.Fatalf("Beto recibió datos de Ana: %+v", betoRes)
	}
}

func TestComercialEmbudoAprendizajeRentabilidadYFriccion(t *testing.T) {
	api, ana, _ := setup(t)
	ctx := context.Background()

	// 1. Crear dos clientes CRM
	cliA := ok(t, api.Do(ana, http.MethodPost, "/api/personas", map[string]any{
		"nombre":        "Lucía Gómez",
		"organizacion":  "Acme Labs",
		"tipo_relacion": "cliente",
	})).ID(t)
	cliB := ok(t, api.Do(ana, http.MethodPost, "/api/personas", map[string]any{
		"nombre":        "Carlos Ruiz",
		"organizacion":  "Beta Corp",
		"tipo_relacion": "prospecto",
	})).ID(t)

	// 2. Oportunidades: 1 ganada (Referido), 1 perdida (LinkedIn), 1 activa en propuesta (Referido)
	opGanadaID := ok(t, api.Do(ana, http.MethodPost, "/api/oportunidades", map[string]any{
		"persona_id":         cliA,
		"titulo":             "Portal Clientes",
		"etapa":              "ganada",
		"monto_estimado":     1500000,
		"origen":             "Referido",
		"motivo_cierre":      "confianza_referido",
		"aprendizaje_cierre": "Cotizar en 24h con alcance cerrado aceleró la aprobación.",
		"fecha_inicio":       "2026-12-01",
		"fecha_propuesta":    "2026-12-03",
		"fecha_cierre":       "2026-12-11",
	})).ID(t)
	if opGanadaID <= 0 {
		t.Fatal("opGanadaID inválido")
	}

	ok(t, api.Do(ana, http.MethodPost, "/api/oportunidades", map[string]any{
		"persona_id":         cliB,
		"titulo":             "Landing SaaS",
		"etapa":              "perdida",
		"monto_estimado":     800000,
		"origen":             "LinkedIn",
		"motivo_cierre":      "tarde_en_cotizar",
		"aprendizaje_cierre": "Tardé 5 días en mandar propuesta y eligieron a otro.",
		"fecha_inicio":       "2026-12-02",
		"fecha_propuesta":    "2026-12-07",
		"fecha_cierre":       "2026-12-12",
	}))

	ok(t, api.Do(ana, http.MethodPost, "/api/oportunidades", map[string]any{
		"persona_id":     cliA,
		"titulo":         "Fase 2 Analytics",
		"etapa":          "propuesta_enviada",
		"monto_estimado": 900000,
		"origen":         "Referido",
		"fecha_inicio":   "2026-12-10",
	}))

	// 3. Proyecto vinculado a cliA con tarea padre + subtarea (regla anti-doble conteo) e ingreso
	projAID := ok(t, api.Do(ana, http.MethodPost, "/api/proyects", map[string]any{
		"nombre":                "Portal Acme",
		"estado":                models.ProjectEstadoEnProceso,
		"por_que":               "Entrega cliente",
		"para_que":              "Cobrar",
		"criterio_finalizacion": "En producción",
		"prioridad":             "Alta",
		"persona_id":            cliA,
	})).ID(t)

	// Padre con 180m estimados y 200m reales, y 1 subtarea con 120m estimados y 150m reales
	// -> Por anti-doble conteo de hojas efectivas, solo cuenta la subtarea (120m est, 150m real)!
	tFecha := time.Date(2026, 12, 15, 14, 0, 0, 0, time.UTC)
	padreID := crearTareaTerminadaEn(t, api, ana, projAID, nil, "Módulo Auth", intPtr(180), tFecha)
	subID := crearTareaTerminadaEn(t, api, ana, projAID, &padreID, "Login OAuth", intPtr(120), tFecha)
	if _, err := api.DB.Exec(ctx, `UPDATE tareas_proyectos SET tiempo_real_min = 200 WHERE id = $1`, padreID); err != nil {
		t.Fatal(err)
	}
	if _, err := api.DB.Exec(ctx, `UPDATE tareas_proyectos SET tiempo_real_min = 150 WHERE id = $1`, subID); err != nil {
		t.Fatal(err)
	}

	// Ingreso en finanzas_plantilla para projAID: $600.000 CLP
	if _, err := api.DB.Exec(ctx, `
		INSERT INTO finanzas_plantilla (user_id, anio, mes, tipo, nombre, monto, estado, proyecto_id, eliminado)
		VALUES ($1, 2026, 12, 'ingreso', 'Anticipo Portal Acme', 600000, 'completado', $2, false)
	`, ana.ID, projAID); err != nil {
		t.Fatalf("insert ingreso: %v", err)
	}

	// 4. Tarea bloqueada por cliB (probamos con ahora +5 días desde creación para verificar cálculo de días)
	ok(t, api.Do(ana, http.MethodPost, "/api/tareas", map[string]any{
		"nombre":     "Esperar accesos DNS",
		"proyect_id": projAID,
		"estado":     "Bloqueado",
		"persona_id": cliB,
	}))

	// 5. Consultar GET /api/analiticas/comercial
	ahoraFriccion := time.Now().AddDate(0, 0, 5).Format("2006-01-02T15:04")
	var res models.ComercialResumen
	ok(t, api.Do(ana, http.MethodGet, "/api/analiticas/comercial?periodo=mes&anio=2026&mes=12&ahora="+ahoraFriccion, nil)).JSON(t, &res)

	// Embudo
	if res.Embudo.OportunidadesCreadas != 3 {
		t.Errorf("OportunidadesCreadas = %d, esperaba 3", res.Embudo.OportunidadesCreadas)
	}
	if res.Embudo.ActivasTotal != 1 || res.Embudo.ActivasEnPropuesta != 1 || res.Embudo.PipelineActivoMonto != 900000 {
		t.Errorf("Activas inesperadas: %+v", res.Embudo)
	}
	if res.Embudo.Ganadas != 1 || res.Embudo.Perdidas != 1 || res.Embudo.MontoGanado != 1500000 {
		t.Errorf("Cierres inesperados: %+v", res.Embudo)
	}
	if res.Embudo.TasaCierrePct == nil || *res.Embudo.TasaCierrePct != 50.0 {
		t.Errorf("TasaCierrePct = %v, esperaba 50.0", res.Embudo.TasaCierrePct)
	}
	// Ciclos: ganada 10d (propuesta 2d, decisión 8d), perdida 10d (propuesta 5d, decisión 5d) -> promedio 10d, prop 3.5d, dec 6.5d
	if res.Embudo.CicloPromedioDias == nil || *res.Embudo.CicloPromedioDias != 10.0 {
		t.Errorf("CicloPromedioDias = %v, esperaba 10.0", res.Embudo.CicloPromedioDias)
	}
	if res.Embudo.CicloPropuestaDias == nil || *res.Embudo.CicloPropuestaDias != 3.5 {
		t.Errorf("CicloPropuestaDias = %v, esperaba 3.5", res.Embudo.CicloPropuestaDias)
	}
	if len(res.Embudo.PorOrigen) != 2 {
		t.Errorf("PorOrigen len = %d, esperaba 2 (%+v)", len(res.Embudo.PorOrigen), res.Embudo.PorOrigen)
	}
	if len(res.Embudo.MotivosPerdida) != 1 || res.Embudo.MotivosPerdida[0].Motivo != "tarde_en_cotizar" {
		t.Errorf("MotivosPerdida inesperado: %+v", res.Embudo.MotivosPerdida)
	}
	if len(res.Embudo.MotivosGanancia) != 1 || res.Embudo.MotivosGanancia[0].Motivo != "confianza_referido" {
		t.Errorf("MotivosGanancia inesperado: %+v", res.Embudo.MotivosGanancia)
	}
	if len(res.Embudo.AprendizajesRecientes) != 2 {
		t.Errorf("AprendizajesRecientes len = %d, esperaba 2", len(res.Embudo.AprendizajesRecientes))
	}

	// Rentabilidad por cliente (cliA primero con 600.000 y 120m est / 150m real por anti-doble conteo)
	if res.RevenueClientesTotal != 600000 {
		t.Errorf("RevenueClientesTotal = %d, esperaba 600000", res.RevenueClientesTotal)
	}
	if len(res.Clientes) < 2 {
		t.Fatalf("Clientes len = %d, esperaba >= 2", len(res.Clientes))
	}
	c0 := res.Clientes[0]
	if c0.Nombre != "Lucía Gómez" || c0.Organizacion != "Acme Labs" {
		t.Errorf("Cliente 0 no descifrado correctamente: %+v", c0)
	}
	if c0.Revenue != 600000 || c0.MinutosEstimados != 120 || c0.MinutosReales != 150 {
		t.Errorf("Cliente 0 métricas anti-doble conteo incorrectas: %+v", c0)
	}
	// 600.000 / 2h = 300.000 CLP/h estimado; 600.000 / 2.5h = 240.000 CLP/h real
	if c0.TarifaHora == nil || *c0.TarifaHora != 300000 {
		t.Errorf("TarifaHora = %v, esperaba 300000", c0.TarifaHora)
	}
	if c0.TarifaHoraReal == nil || *c0.TarifaHoraReal != 240000 {
		t.Errorf("TarifaHoraReal = %v, esperaba 240000", c0.TarifaHoraReal)
	}
	if c0.PctRevenue == nil || *c0.PctRevenue != 100.0 {
		t.Errorf("PctRevenue = %v, esperaba 100.0", c0.PctRevenue)
	}

	// Fricción por terceros
	if res.FriccionTerceros.TotalTareasBloqueadas != 1 || res.FriccionTerceros.PersonasBloqueando != 1 {
		t.Errorf("FriccionTerceros inesperada: %+v", res.FriccionTerceros)
	}
	if len(res.FriccionTerceros.PorPersona) != 1 || res.FriccionTerceros.PorPersona[0].Nombre != "Carlos Ruiz" || res.FriccionTerceros.PorPersona[0].DiasAcumulados < 4 {
		t.Errorf("FriccionTerceros.PorPersona inesperada: %+v", res.FriccionTerceros.PorPersona)
	}
}
