package analiticas

import (
	"context"
	"net/http"
	"testing"
	"time"

	"cassandra/internal/apitest"
	"cassandra/models"
)

func crearProyectoTest(t *testing.T, api *apitest.API, u *apitest.User, nombre string, padreID *int) int {
	t.Helper()
	body := map[string]any{
		"nombre":                nombre,
		"estado":                models.ProjectEstadoEnProceso,
		"por_que":               "p",
		"para_que":              "q",
		"criterio_finalizacion": "c",
		"prioridad":             "Media",
	}
	if padreID != nil {
		body["proyecto_padre_id"] = *padreID
	}
	return ok(t, api.Do(u, http.MethodPost, "/api/proyects", body)).ID(t)
}

func crearTareaTerminadaEn(t *testing.T, api *apitest.API, u *apitest.User, proyectoID int, padreID *int, nombre string, estMin *int, fechaTerminado time.Time) int {
	t.Helper()
	body := map[string]any{
		"nombre":     nombre,
		"proyect_id": proyectoID,
		"estado":     "Abierto",
	}
	if padreID != nil {
		body["tarea_padre_id"] = *padreID
	}
	if estMin != nil {
		body["estimacion_min"] = *estMin
	}
	id := ok(t, api.Do(u, http.MethodPost, "/api/tareas", body)).ID(t)
	if _, err := api.DB.Exec(context.Background(), `
		UPDATE tareas_proyectos
		SET estado = 'Terminado', fecha_terminado = $1
		WHERE id = $2 AND user_id = $3
	`, fechaTerminado, id, u.ID); err != nil {
		t.Fatalf("actualizando fecha_terminado tarea %d: %v", id, err)
	}
	return id
}

func intPtr(v int) *int { return &v }

func TestRentabilidadValidaciones(t *testing.T) {
	api, ana, _ := setup(t)

	// Sin autenticación -> 401
	if res := api.Do(nil, http.MethodGet, "/api/analiticas/rentabilidad", nil); res.Status != http.StatusUnauthorized {
		t.Fatalf("esperaba 401, obtuve %d", res.Status)
	}

	casos400 := []string{
		"/api/analiticas/rentabilidad?periodo=semana",
		"/api/analiticas/rentabilidad?periodo=mes&anio=2026",
		"/api/analiticas/rentabilidad?periodo=mes&mes=12",
		"/api/analiticas/rentabilidad?periodo=mes&anio=2026&mes=13",
		"/api/analiticas/rentabilidad?periodo=mes&anio=1999&mes=5",
		"/api/analiticas/rentabilidad?periodo=anio&anio=1990",
		"/api/analiticas/rentabilidad?solo_cobrados=si",
		"/api/analiticas/rentabilidad?ahora=fecha-mala",
	}
	for _, path := range casos400 {
		if res := api.Do(ana, http.MethodGet, path, nil); res.Status != http.StatusBadRequest {
			t.Errorf("%s: esperaba 400, obtuve %d (%s)", path, res.Status, res.Body)
		}
	}

	// periodo=anio acepta solo anio sin mes.
	var rAnio models.RentabilidadResumen
	ok(t, api.Do(ana, http.MethodGet, "/api/analiticas/rentabilidad?periodo=anio&anio=2026", nil)).JSON(t, &rAnio)
	if rAnio.Periodo != "anio" || rAnio.Anio != 2026 || rAnio.Etiqueta != "Año 2026" {
		t.Fatalf("respuesta anio inesperada: %+v", rAnio)
	}
}

func TestRentabilidadRollupAntiDobleConteoYAislamiento(t *testing.T) {
	api, ana, beto := setup(t)
	loc := time.Now().Location()
	dic15 := time.Date(2026, time.December, 15, 12, 0, 0, 0, loc)

	// 1. Proyecto padre con subproyecto y sub-subproyecto (con revenue)
	pCliente := crearProyectoTest(t, api, ana, "Cliente Principal", nil)
	sub1 := crearProyectoTest(t, api, ana, "Backend Cliente", &pCliente)
	sub2 := crearProyectoTest(t, api, ana, "Migraciones", &sub1)

	// Caso A: tarea padre (240) + 2 subtareas (45, 60) en sub1 -> suma solo 105 (sin doble conteo)
	tPadreA := crearTareaTerminadaEn(t, api, ana, sub1, nil, "Epic API", intPtr(240), dic15)
	crearTareaTerminadaEn(t, api, ana, sub1, &tPadreA, "Sub 1", intPtr(45), dic15)
	crearTareaTerminadaEn(t, api, ana, sub1, &tPadreA, "Sub 2", intPtr(60), dic15)

	// Caso B: tarea padre (75) + subtarea sin estimación en sub2 -> suma 75 (0 sin estimación)
	tPadreB := crearTareaTerminadaEn(t, api, ana, sub2, nil, "Deploy", intPtr(75), dic15)
	crearTareaTerminadaEn(t, api, ana, sub2, &tPadreB, "Checklist", nil, dic15)

	// Caso C: tarea suelta sin estimación en raíz -> 0 min, +1 sin estimación
	crearTareaTerminadaEn(t, api, ana, pCliente, nil, "Reunión ad-hoc", nil, dic15)
	// Total Cliente Principal: 105 + 75 = 180 min (3 h), 4 terminadas efectivas (3 con est, 1 sin est)

	// Ingresos Cliente Principal: 1 completado (900_000) + 1 pendiente (300_000) = 1_200_000
	ok(t, api.Do(ana, http.MethodPost, "/api/finanzas/plantilla", map[string]any{
		"tipo": "ingreso", "estado": "completado", "anio": 2026, "mes": 12,
		"nombre": "Mensualidad", "monto": 900_000, "proyecto_id": pCliente,
	}))
	ok(t, api.Do(ana, http.MethodPost, "/api/finanzas/plantilla", map[string]any{
		"tipo": "ingreso", "estado": "pendiente", "anio": 2026, "mes": 12,
		"nombre": "Bono", "monto": 300_000, "proyecto_id": pCliente,
	}))
	// Egreso vinculado no debe contarse como revenue.
	ok(t, api.Do(ana, http.MethodPost, "/api/finanzas/plantilla", map[string]any{
		"tipo": "egreso", "estado": "completado", "anio": 2026, "mes": 12,
		"nombre": "Servidor", "monto": 50_000, "proyecto_id": pCliente,
	}))

	// 2. Proyecto con revenue pendiente pero 0 horas estimadas (división por cero -> tarifa_hora nil)
	pPasivo := crearProyectoTest(t, api, ana, "Licencia Pasiva", nil)
	ok(t, api.Do(ana, http.MethodPost, "/api/finanzas/plantilla", map[string]any{
		"tipo": "ingreso", "estado": "pendiente", "anio": 2026, "mes": 12,
		"nombre": "Royalty", "monto": 300_000, "proyecto_id": pPasivo,
	}))

	// 3. Proyecto sin revenue (interno, con subproyecto): 120 min (2 h)
	pInterno := crearProyectoTest(t, api, ana, "Cassandra Interno", nil)
	subInterno := crearProyectoTest(t, api, ana, "Módulo Analíticas", &pInterno)
	crearTareaTerminadaEn(t, api, ana, subInterno, nil, "Construir vista", intPtr(120), dic15)

	// 4. Ingreso sin proyecto asignado (completado): 500_000
	ok(t, api.Do(ana, http.MethodPost, "/api/finanzas/plantilla", map[string]any{
		"tipo": "ingreso", "estado": "completado", "anio": 2026, "mes": 12,
		"nombre": "Venta suelta", "monto": 500_000,
	}))

	// 5. Datos de Beto (no deben mezclarse con Ana)
	pBeto := crearProyectoTest(t, api, beto, "Proyecto Beto", nil)
	crearTareaTerminadaEn(t, api, beto, pBeto, nil, "Tarea Beto", intPtr(300), dic15)
	ok(t, api.Do(beto, http.MethodPost, "/api/finanzas/plantilla", map[string]any{
		"tipo": "ingreso", "estado": "completado", "anio": 2026, "mes": 12,
		"nombre": "Ingreso Beto", "monto": 9_999_999, "proyecto_id": pBeto,
	}))

	// --- Consulta con solo_cobrados=false (default) ---
	var res models.RentabilidadResumen
	ok(t, api.Do(ana, http.MethodGet, "/api/analiticas/rentabilidad?periodo=mes&anio=2026&mes=12", nil)).JSON(t, &res)

	if res.Etiqueta != "Dic 2026" || res.SoloCobrados {
		t.Fatalf("cabecera inesperada: %+v", res)
	}
	// Revenue atribuido: 1_200_000 + 300_000 = 1_500_000; sin proyecto: 500_000; total: 2_000_000
	if res.RevenueAtribuido != 1_500_000 || res.RevenueSinProyecto != 500_000 || res.RevenueTotal != 2_000_000 {
		t.Fatalf("revenues inesperados: atrib=%d sinP=%d total=%d", res.RevenueAtribuido, res.RevenueSinProyecto, res.RevenueTotal)
	}
	// Minutos: con revenue = 180 (60%), sin revenue = 120 (40%), total = 300 (5 h)
	if res.MinutosConRevenue != 180 || res.MinutosSinRevenue != 120 || res.MinutosTotales != 300 {
		t.Fatalf("minutos inesperados: con=%d sin=%d total=%d", res.MinutosConRevenue, res.MinutosSinRevenue, res.MinutosTotales)
	}
	if res.PctTiempoConRevenue == nil || *res.PctTiempoConRevenue != 60 || res.PctTiempoSinRevenue == nil || *res.PctTiempoSinRevenue != 40 {
		t.Fatalf("mix de tiempo inesperado: con=%v sin=%v", res.PctTiempoConRevenue, res.PctTiempoSinRevenue)
	}
	// Tarifa facturable: 1_500_000 / 3h = 500_000; Tarifa global: 2_000_000 / 5h = 400_000
	if res.TarifaHoraFacturable == nil || *res.TarifaHoraFacturable != 500_000 {
		t.Fatalf("tarifa_hora_facturable = %v; esperaba 500000", res.TarifaHoraFacturable)
	}
	if res.TarifaHoraGlobal == nil || *res.TarifaHoraGlobal != 400_000 {
		t.Fatalf("tarifa_hora_global = %v; esperaba 400000", res.TarifaHoraGlobal)
	}

	// con_revenue debe tener solo 2 proyectos raíz (ningún subproyecto) ordenados por revenue DESC
	if len(res.ConRevenue) != 2 {
		t.Fatalf("con_revenue len=%d (%+v)", len(res.ConRevenue), res.ConRevenue)
	}
	c0 := res.ConRevenue[0]
	if c0.ProyectoID != pCliente || c0.Revenue != 1_200_000 || c0.IngresosCount != 2 ||
		c0.MinutosEstimados != 180 || c0.TareasTerminadas != 4 || c0.TareasConEstimacion != 3 || c0.TareasSinEstimacion != 1 ||
		c0.TarifaHora == nil || *c0.TarifaHora != 400_000 || c0.PctRevenue == nil || *c0.PctRevenue != 80 || c0.PctTiempo == nil || *c0.PctTiempo != 60 {
		t.Errorf("Cliente Principal inesperado: %+v", c0)
	}
	c1 := res.ConRevenue[1]
	if c1.ProyectoID != pPasivo || c1.Revenue != 300_000 || c1.MinutosEstimados != 0 || c1.TarifaHora != nil || c1.PctRevenue == nil || *c1.PctRevenue != 20 {
		t.Errorf("Licencia Pasiva inesperado: %+v", c1)
	}

	// sin_revenue debe tener 1 proyecto raíz (Cassandra Interno)
	if len(res.SinRevenue) != 1 {
		t.Fatalf("sin_revenue len=%d (%+v)", len(res.SinRevenue), res.SinRevenue)
	}
	s0 := res.SinRevenue[0]
	if s0.ProyectoID != pInterno || s0.Revenue != 0 || s0.MinutosEstimados != 120 || s0.TarifaHora != nil || s0.PctTiempo == nil || *s0.PctTiempo != 40 {
		t.Errorf("Cassandra Interno inesperado: %+v", s0)
	}

	// --- Consulta con solo_cobrados=true ---
	var cob models.RentabilidadResumen
	ok(t, api.Do(ana, http.MethodGet, "/api/analiticas/rentabilidad?periodo=mes&anio=2026&mes=12&solo_cobrados=true", nil)).JSON(t, &cob)
	if !cob.SoloCobrados || cob.RevenueAtribuido != 900_000 || cob.RevenueSinProyecto != 500_000 || cob.RevenueTotal != 1_400_000 {
		t.Fatalf("solo_cobrados revenues inesperados: %+v", cob)
	}
	// Licencia Pasiva tenía solo ingreso pendiente y 0 horas -> desaparece; Cliente Principal queda con 900_000 / 3h = 300_000
	if len(cob.ConRevenue) != 1 || cob.ConRevenue[0].ProyectoID != pCliente || cob.ConRevenue[0].TarifaHora == nil || *cob.ConRevenue[0].TarifaHora != 300_000 {
		t.Fatalf("solo_cobrados con_revenue inesperado: %+v", cob.ConRevenue)
	}

	// --- Aislamiento de Beto ---
	var resBeto models.RentabilidadResumen
	ok(t, api.Do(beto, http.MethodGet, "/api/analiticas/rentabilidad?periodo=mes&anio=2026&mes=12", nil)).JSON(t, &resBeto)
	if resBeto.RevenueTotal != 9_999_999 || len(resBeto.ConRevenue) != 1 || resBeto.ConRevenue[0].ProyectoID != pBeto || len(resBeto.SinRevenue) != 0 {
		t.Fatalf("aislamiento roto para Beto: %+v", resBeto)
	}
}

func TestRentabilidadPeriodos(t *testing.T) {
	api, ana, _ := setup(t)
	loc := time.Now().Location()
	p := crearProyectoTest(t, api, ana, "Consultoría", nil)

	// Sembrar 1 tarea de 60 min y 1 ingreso de 100_000 en 5 fechas distintas:
	// Dic 2025, Ene 2026, Ago 2026, Oct 2026, Dic 2026
	fechas := []struct {
		anio, mes int
	}{
		{2025, 12},
		{2026, 1},
		{2026, 8},
		{2026, 10},
		{2026, 12},
	}
	for _, f := range fechas {
		ts := time.Date(f.anio, time.Month(f.mes), 10, 12, 0, 0, 0, loc)
		crearTareaTerminadaEn(t, api, ana, p, nil, "Entrega", intPtr(60), ts)
		ok(t, api.Do(ana, http.MethodPost, "/api/finanzas/plantilla", map[string]any{
			"tipo": "ingreso", "estado": "completado", "anio": f.anio, "mes": f.mes,
			"nombre": "Pago", "monto": 100_000, "proyecto_id": p,
		}))
	}

	casos := []struct {
		periodo      string
		wantRevenue  int
		wantMinutos  int
		wantEtiqueta string
	}{
		{"mes", 100_000, 60, "Dic 2026"},                  // Dic 2026
		{"3m", 200_000, 120, "Oct – Dic 2026"},            // Oct..Dic 2026 (Oct, Dic)
		{"6m", 300_000, 180, "Jul – Dic 2026"},            // Jul..Dic 2026 (Ago, Oct, Dic)
		{"anio", 400_000, 240, "Año 2026"},                // Ene..Dic 2026 (Ene, Ago, Oct, Dic)
		{"historico", 500_000, 300, "Histórico completo"}, // Todos (incl. Dic 2025)
	}
	for _, c := range casos {
		var r models.RentabilidadResumen
		path := apitest.Path("/api/analiticas/rentabilidad?periodo=%s&anio=2026&mes=12", c.periodo)
		ok(t, api.Do(ana, http.MethodGet, path, nil)).JSON(t, &r)
		if r.RevenueAtribuido != c.wantRevenue || r.MinutosConRevenue != c.wantMinutos || r.Etiqueta != c.wantEtiqueta {
			t.Errorf("periodo=%s: got rev=%d min=%d etq=%q; want rev=%d min=%d etq=%q",
				c.periodo, r.RevenueAtribuido, r.MinutosConRevenue, r.Etiqueta,
				c.wantRevenue, c.wantMinutos, c.wantEtiqueta)
		}
	}
}

func TestRentabilidadCapacidadVendible(t *testing.T) {
	api, ana, beto := setup(t)
	loc := time.Now().Location()

	// 1. Sin horario_base configurado (Beto y Ana inicialmente) -> tiene_horario_base=false, techos nil.
	pBeto := crearProyectoTest(t, api, beto, "Proyecto Beto", nil)
	dic15 := time.Date(2026, time.December, 15, 12, 0, 0, 0, loc)
	crearTareaTerminadaEn(t, api, beto, pBeto, nil, "Entrega Beto", intPtr(120), dic15)
	ok(t, api.Do(beto, http.MethodPost, "/api/finanzas/plantilla", map[string]any{
		"tipo": "ingreso", "estado": "completado", "anio": 2026, "mes": 12,
		"nombre": "Factura Beto", "monto": 600_000, "proyecto_id": pBeto,
	}))

	var sinBase models.RentabilidadResumen
	ok(t, api.Do(beto, http.MethodGet, "/api/analiticas/rentabilidad?periodo=mes&anio=2026&mes=12&ahora=2026-12-01T00:00", nil)).JSON(t, &sinBase)
	if sinBase.CapacidadVendible.Dias != 30 || sinBase.CapacidadVendible.TieneHorarioBase {
		t.Fatalf("sin horario_base: esperaba dias=30 y tiene_horario_base=false, obtuve %+v", sinBase.CapacidadVendible)
	}
	if sinBase.CapacidadVendible.MinutosLibres30d != 0 || sinBase.CapacidadVendible.MinutosVendiblesNetos30d != 0 {
		t.Fatalf("sin horario_base: esperaba minutos=0, obtuve %+v", sinBase.CapacidadVendible)
	}
	if sinBase.CapacidadVendible.RevenuePotencialBruto != nil || sinBase.CapacidadVendible.RevenuePotencialNeto != nil {
		t.Fatalf("sin horario_base: esperaba revenue potencial nil, obtuve %+v", sinBase.CapacidadVendible)
	}

	// 2. Ana configura horario_base: lunes (dia_semana=0) 09:00-13:00 (240 min).
	// Ventana 30 días desde 2026-12-01 (mar) hasta 2026-12-30 (mié) incluye 4 lunes: Dic 7, 14, 21, 28 -> 960 min.
	ok(t, api.Do(ana, http.MethodPut, "/api/calendario/horario-base", models.HorarioBaseRequest{
		Franjas: []models.FranjaHorario{
			{DiaSemana: 0, HoraInicio: "09:00", HoraFin: "13:00"},
		},
	}))

	// Calendario "libera": actividad puntual el mar 2026-12-01 10:00-12:00 (+120 min -> 1080 min)
	var calLibera models.Calendario
	ok(t, api.Do(ana, http.MethodPost, "/api/calendarios", map[string]any{
		"nombre": "Colegio", "tipo": "actividades", "disponibilidad": "libera",
	})).JSON(t, &calLibera)
	ok(t, api.Do(ana, http.MethodPost, apitest.Path("/api/calendarios/%d/actividades", calLibera.ID), map[string]any{
		"titulo": "Colegio", "fecha": "2026-12-01", "hora_inicio": "10:00", "hora_fin": "12:00",
	}))

	// Calendario "ocupa": actividad puntual el lun 2026-12-07 10:00-11:00 (-60 min -> 1020 min)
	var calOcupa models.Calendario
	ok(t, api.Do(ana, http.MethodPost, "/api/calendarios", map[string]any{
		"nombre": "Personal", "tipo": "actividades", "disponibilidad": "ocupa",
	})).JSON(t, &calOcupa)
	ok(t, api.Do(ana, http.MethodPost, apitest.Path("/api/calendarios/%d/actividades", calOcupa.ID), map[string]any{
		"titulo": "Médico", "fecha": "2026-12-07", "hora_inicio": "10:00", "hora_fin": "11:00",
	}))

	// Bloque planificado el lun 2026-12-14 09:00-11:00 (-120 min -> 900 min = 15 h libres reales)
	pCliente := crearProyectoTest(t, api, ana, "Cliente Ana", nil)
	tAbierta := ok(t, api.Do(ana, http.MethodPost, "/api/tareas", map[string]any{
		"nombre": "Desarrollo planificado", "proyect_id": pCliente, "estado": "En Curso",
	})).ID(t)
	ok(t, api.Do(ana, http.MethodPost, apitest.Path("/api/integrations/projects/%d/tasks/%d/bloques", pCliente, tAbierta), models.PlanificarRequest{
		OperacionID: "cap-vendible-bloque-1",
		Bloques:     []models.BloqueInput{{Fecha: "2026-12-14", HoraInicio: "09:00", HoraFin: "11:00"}},
	}))

	// Caso A: Ana tiene horario_base y 900 min libres, pero aún sin tarifa efectiva en Nov 2026 -> revenue potencial nil
	var sinTarifa models.RentabilidadResumen
	ok(t, api.Do(ana, http.MethodGet, "/api/analiticas/rentabilidad?periodo=mes&anio=2026&mes=11&ahora=2026-12-01T00:00", nil)).JSON(t, &sinTarifa)
	if !sinTarifa.CapacidadVendible.TieneHorarioBase || sinTarifa.CapacidadVendible.MinutosLibres30d != 900 ||
		sinTarifa.CapacidadVendible.PctReservaInternos != 0 || sinTarifa.CapacidadVendible.MinutosVendiblesNetos30d != 900 {
		t.Fatalf("con horario_base sin tarifa: capacidad inesperada %+v", sinTarifa.CapacidadVendible)
	}
	if sinTarifa.CapacidadVendible.RevenuePotencialBruto != nil || sinTarifa.CapacidadVendible.RevenuePotencialNeto != nil {
		t.Fatalf("sin tarifa efectiva: esperaba techos nil, obtuve %+v", sinTarifa.CapacidadVendible)
	}

	// Caso B: Ana tiene mix 60% con revenue (180 min, 1_500_000 -> 500_000/h) y 40% sin revenue (120 min) en Dic 2026.
	// 900 min libres (15 h) * (1 - 0.40) = 540 min vendibles netos (9 h).
	// Bruto = 15 h * 500_000 = 7_500_000; Neto = 9 h * 500_000 = 4_500_000.
	pInterno := crearProyectoTest(t, api, ana, "Cassandra Interno", nil)
	crearTareaTerminadaEn(t, api, ana, pCliente, nil, "Entrega cliente", intPtr(180), dic15)
	crearTareaTerminadaEn(t, api, ana, pInterno, nil, "Mejora interna", intPtr(120), dic15)
	ok(t, api.Do(ana, http.MethodPost, "/api/finanzas/plantilla", map[string]any{
		"tipo": "ingreso", "estado": "completado", "anio": 2026, "mes": 12,
		"nombre": "Factura Dic", "monto": 1_500_000, "proyecto_id": pCliente,
	}))

	var conCap models.RentabilidadResumen
	ok(t, api.Do(ana, http.MethodGet, "/api/analiticas/rentabilidad?periodo=mes&anio=2026&mes=12&ahora=2026-12-01T00:00", nil)).JSON(t, &conCap)
	cv := conCap.CapacidadVendible
	if cv.Dias != 30 || !cv.TieneHorarioBase || cv.MinutosLibres30d != 900 ||
		cv.PctReservaInternos != 40 || cv.MinutosVendiblesNetos30d != 540 {
		t.Fatalf("capacidad vendible inesperada: %+v", cv)
	}
	if cv.RevenuePotencialBruto == nil || *cv.RevenuePotencialBruto != 7_500_000 {
		t.Fatalf("revenue_potencial_bruto=%v, want 7500000", cv.RevenuePotencialBruto)
	}
	if cv.RevenuePotencialNeto == nil || *cv.RevenuePotencialNeto != 4_500_000 {
		t.Fatalf("revenue_potencial_neto=%v, want 4500000", cv.RevenuePotencialNeto)
	}
}

func TestRentabilidadPuntoEquilibrio(t *testing.T) {
	api, ana, beto := setup(t)
	loc := time.Now().Location()

	pAna := crearProyectoTest(t, api, ana, "Cliente Ana", nil)

	// 1. Caso egresos_periodo == 0 (con tarifa efectiva válida): Nov 2026
	nov15 := time.Date(2026, time.November, 15, 12, 0, 0, 0, loc)
	crearTareaTerminadaEn(t, api, ana, pAna, nil, "Sprint Nov", intPtr(120), nov15)
	ok(t, api.Do(ana, http.MethodPost, "/api/finanzas/plantilla", map[string]any{
		"tipo": "ingreso", "estado": "completado", "anio": 2026, "mes": 11,
		"nombre": "Pago Nov", "monto": 600_000, "proyecto_id": pAna,
	}))

	var sinEgresos models.RentabilidadResumen
	ok(t, api.Do(ana, http.MethodGet, "/api/analiticas/rentabilidad?periodo=mes&anio=2026&mes=11", nil)).JSON(t, &sinEgresos)
	if sinEgresos.EgresosPeriodo != 0 {
		t.Fatalf("sin egresos: got egresos=%d, want 0", sinEgresos.EgresosPeriodo)
	}
	if sinEgresos.PctEquilibrioCubierto != nil {
		t.Fatalf("sin egresos: esperaba pct_equilibrio_cubierto nil, obtuve %v", *sinEgresos.PctEquilibrioCubierto)
	}
	if sinEgresos.MinutosEquilibrio == nil || *sinEgresos.MinutosEquilibrio != 0 {
		t.Fatalf("sin egresos: esperaba minutos_equilibrio=0, obtuve %v", sinEgresos.MinutosEquilibrio)
	}
	if sinEgresos.MinutosSuperavitEquilibrio == nil || *sinEgresos.MinutosSuperavitEquilibrio != 120 {
		t.Fatalf("sin egresos: esperaba minutos_superavit_equilibrio=120, obtuve %v", sinEgresos.MinutosSuperavitEquilibrio)
	}

	// 2. Caso superávit en Dic 2026 (egresos completado + pendiente; solo_cobrados cambia cobertura pero no egresos)
	dic15 := time.Date(2026, time.December, 15, 12, 0, 0, 0, loc)
	crearTareaTerminadaEn(t, api, ana, pAna, nil, "Sprint Dic", intPtr(180), dic15) // 3 h
	ok(t, api.Do(ana, http.MethodPost, "/api/finanzas/plantilla", map[string]any{
		"tipo": "ingreso", "estado": "completado", "anio": 2026, "mes": 12,
		"nombre": "Factura 1", "monto": 900_000, "proyecto_id": pAna,
	}))
	ok(t, api.Do(ana, http.MethodPost, "/api/finanzas/plantilla", map[string]any{
		"tipo": "ingreso", "estado": "pendiente", "anio": 2026, "mes": 12,
		"nombre": "Factura 2", "monto": 600_000, "proyecto_id": pAna,
	}))
	// Egresos Dic: 700_000 completado + 300_000 pendiente = 1_000_000
	ok(t, api.Do(ana, http.MethodPost, "/api/finanzas/plantilla", map[string]any{
		"tipo": "egreso", "estado": "completado", "anio": 2026, "mes": 12,
		"nombre": "Arriendo", "monto": 700_000,
	}))
	ok(t, api.Do(ana, http.MethodPost, "/api/finanzas/plantilla", map[string]any{
		"tipo": "egreso", "estado": "pendiente", "anio": 2026, "mes": 12,
		"nombre": "Cuentas", "monto": 300_000,
	}))
	// Egreso eliminado en Dic no debe sumarse
	egresoElimID := ok(t, api.Do(ana, http.MethodPost, "/api/finanzas/plantilla", map[string]any{
		"tipo": "egreso", "estado": "completado", "anio": 2026, "mes": 12,
		"nombre": "Error", "monto": 999_000,
	})).ID(t)
	ok(t, api.Do(ana, http.MethodDelete, apitest.Path("/api/finanzas/plantilla/%d", egresoElimID), nil))
	// Egreso de Beto en Dic no debe contaminar a Ana
	ok(t, api.Do(beto, http.MethodPost, "/api/finanzas/plantilla", map[string]any{
		"tipo": "egreso", "estado": "completado", "anio": 2026, "mes": 12,
		"nombre": "Gasto Beto", "monto": 5_000_000,
	}))

	// Todos los estados: tarifa = 1_500_000 / 3h = 500_000/h; egresos = 1_000_000 -> eq = 120 min, superavit = +60 min, pct = 150.0%
	var sup models.RentabilidadResumen
	ok(t, api.Do(ana, http.MethodGet, "/api/analiticas/rentabilidad?periodo=mes&anio=2026&mes=12", nil)).JSON(t, &sup)
	if sup.EgresosPeriodo != 1_000_000 {
		t.Fatalf("superávit: egresos_periodo=%d, want 1000000", sup.EgresosPeriodo)
	}
	if sup.MinutosEquilibrio == nil || *sup.MinutosEquilibrio != 120 {
		t.Fatalf("superávit: minutos_equilibrio=%v, want 120", sup.MinutosEquilibrio)
	}
	if sup.MinutosSuperavitEquilibrio == nil || *sup.MinutosSuperavitEquilibrio != 60 {
		t.Fatalf("superávit: minutos_superavit_equilibrio=%v, want 60", sup.MinutosSuperavitEquilibrio)
	}
	if sup.PctEquilibrioCubierto == nil || *sup.PctEquilibrioCubierto != 150.0 {
		t.Fatalf("superávit: pct_equilibrio_cubierto=%v, want 150.0", sup.PctEquilibrioCubierto)
	}

	// Con solo_cobrados=true: egresos sigue siendo 1_000_000 (todos los estados),
	// revenue = 900_000 -> tarifa = 300_000/h -> eq = 200 min, superavit = 180 - 200 = -20 min (déficit), pct = 90.0%
	var defCob models.RentabilidadResumen
	ok(t, api.Do(ana, http.MethodGet, "/api/analiticas/rentabilidad?periodo=mes&anio=2026&mes=12&solo_cobrados=true", nil)).JSON(t, &defCob)
	if defCob.EgresosPeriodo != 1_000_000 {
		t.Fatalf("solo_cobrados: egresos_periodo=%d, want 1000000", defCob.EgresosPeriodo)
	}
	if defCob.MinutosEquilibrio == nil || *defCob.MinutosEquilibrio != 200 {
		t.Fatalf("solo_cobrados: minutos_equilibrio=%v, want 200", defCob.MinutosEquilibrio)
	}
	if defCob.MinutosSuperavitEquilibrio == nil || *defCob.MinutosSuperavitEquilibrio != -20 {
		t.Fatalf("solo_cobrados: minutos_superavit_equilibrio=%v, want -20", defCob.MinutosSuperavitEquilibrio)
	}
	if defCob.PctEquilibrioCubierto == nil || *defCob.PctEquilibrioCubierto != 90.0 {
		t.Fatalf("solo_cobrados: pct_equilibrio_cubierto=%v, want 90.0", defCob.PctEquilibrioCubierto)
	}

	// 3. Caso déficit explícito en Oct 2026: 2 h, 600_000 ingreso (300_000/h), 1_500_000 egresos -> eq = 300 min, superavit = -180 min, pct = 40.0%
	oct10 := time.Date(2026, time.October, 10, 12, 0, 0, 0, loc)
	crearTareaTerminadaEn(t, api, ana, pAna, nil, "Sprint Oct", intPtr(120), oct10)
	ok(t, api.Do(ana, http.MethodPost, "/api/finanzas/plantilla", map[string]any{
		"tipo": "ingreso", "estado": "completado", "anio": 2026, "mes": 10,
		"nombre": "Pago Oct", "monto": 600_000, "proyecto_id": pAna,
	}))
	ok(t, api.Do(ana, http.MethodPost, "/api/finanzas/plantilla", map[string]any{
		"tipo": "egreso", "estado": "completado", "anio": 2026, "mes": 10,
		"nombre": "Gastos Oct", "monto": 1_500_000,
	}))

	var def models.RentabilidadResumen
	ok(t, api.Do(ana, http.MethodGet, "/api/analiticas/rentabilidad?periodo=mes&anio=2026&mes=10", nil)).JSON(t, &def)
	if def.EgresosPeriodo != 1_500_000 ||
		def.MinutosEquilibrio == nil || *def.MinutosEquilibrio != 300 ||
		def.MinutosSuperavitEquilibrio == nil || *def.MinutosSuperavitEquilibrio != -180 ||
		def.PctEquilibrioCubierto == nil || *def.PctEquilibrioCubierto != 40.0 {
		t.Fatalf("déficit inesperado: %+v", def)
	}

	// 4. Caso tarifa_hora_facturable == nil (sin horas estimadas en proyectos con revenue, sin división por cero): Sep 2026
	ok(t, api.Do(ana, http.MethodPost, "/api/finanzas/plantilla", map[string]any{
		"tipo": "egreso", "estado": "completado", "anio": 2026, "mes": 9,
		"nombre": "Gastos Sep", "monto": 800_000,
	}))
	ok(t, api.Do(ana, http.MethodPost, "/api/finanzas/plantilla", map[string]any{
		"tipo": "ingreso", "estado": "completado", "anio": 2026, "mes": 9,
		"nombre": "Ingreso suelto Sep", "monto": 200_000,
	}))

	var sinTarifa models.RentabilidadResumen
	ok(t, api.Do(ana, http.MethodGet, "/api/analiticas/rentabilidad?periodo=mes&anio=2026&mes=9", nil)).JSON(t, &sinTarifa)
	if sinTarifa.TarifaHoraFacturable != nil || sinTarifa.MinutosEquilibrio != nil || sinTarifa.MinutosSuperavitEquilibrio != nil {
		t.Fatalf("sin tarifa: esperaba tarifa/minutos_equilibrio/superavit nil, obtuve %+v", sinTarifa)
	}
	if sinTarifa.EgresosPeriodo != 800_000 || sinTarifa.PctEquilibrioCubierto == nil || *sinTarifa.PctEquilibrioCubierto != 25.0 {
		t.Fatalf("sin tarifa: egresos/pct inesperados: %+v", sinTarifa)
	}

	// 5. Ventanas multi-mes (3m = Oct..Dic 2026; historico = Sep..Dic 2026)
	// 3m (Oct..Dic): egresos = 1_500_000 + 0 + 1_000_000 = 2_500_000
	// revenue_atribuido = 600_000 + 600_000 + 1_500_000 = 2_700_000; minutos_con_revenue = 120 + 120 + 180 = 420 (7 h)
	// tarifa = round(2_700_000 / 7) = 385_714; minEq = round(2_500_000 * 60 / 385_714) = 389; superavit = 420 - 389 = 31; pct = round(2_700_000 / 2_500_000 * 1000) / 10 = 108.0
	var multi3m models.RentabilidadResumen
	ok(t, api.Do(ana, http.MethodGet, "/api/analiticas/rentabilidad?periodo=3m&anio=2026&mes=12", nil)).JSON(t, &multi3m)
	if multi3m.EgresosPeriodo != 2_500_000 ||
		multi3m.MinutosEquilibrio == nil || *multi3m.MinutosEquilibrio != 389 ||
		multi3m.MinutosSuperavitEquilibrio == nil || *multi3m.MinutosSuperavitEquilibrio != 31 ||
		multi3m.PctEquilibrioCubierto == nil || *multi3m.PctEquilibrioCubierto != 108.0 {
		t.Fatalf("ventana 3m inesperada: %+v", multi3m)
	}

	// historico (Sep..Dic): egresos = 800_000 + 2_500_000 = 3_300_000; revenue_total = 200_000 + 2_700_000 = 2_900_000
	// pct = round(2_900_000 / 3_300_000 * 1000) / 10 = 87.9
	var hist models.RentabilidadResumen
	ok(t, api.Do(ana, http.MethodGet, "/api/analiticas/rentabilidad?periodo=historico", nil)).JSON(t, &hist)
	if hist.EgresosPeriodo != 3_300_000 || hist.PctEquilibrioCubierto == nil || *hist.PctEquilibrioCubierto != 87.9 {
		t.Fatalf("ventana historico inesperada: %+v", hist)
	}

	// Aislamiento: Beto solo ve sus 5_000_000 de egresos en Dic y sin tarifa
	var resBeto models.RentabilidadResumen
	ok(t, api.Do(beto, http.MethodGet, "/api/analiticas/rentabilidad?periodo=mes&anio=2026&mes=12", nil)).JSON(t, &resBeto)
	if resBeto.EgresosPeriodo != 5_000_000 || resBeto.MinutosEquilibrio != nil || resBeto.PctEquilibrioCubierto == nil || *resBeto.PctEquilibrioCubierto != 0 {
		t.Fatalf("aislamiento equilibrio Beto inesperado: %+v", resBeto)
	}
}

func crearTareaTerminadaConReal(t *testing.T, api *apitest.API, u *apitest.User, proyectoID int, padreID *int, nombre string, estMin, realMin *int, fechaTerminado time.Time) int {
	t.Helper()
	id := crearTareaTerminadaEn(t, api, u, proyectoID, padreID, nombre, estMin, fechaTerminado)
	if realMin != nil {
		if _, err := api.DB.Exec(context.Background(), `
			UPDATE tareas_proyectos
			SET tiempo_real_min = $1
			WHERE id = $2 AND user_id = $3
		`, *realMin, id, u.ID); err != nil {
			t.Fatalf("actualizando tiempo_real_min tarea %d: %v", id, err)
		}
	}
	return id
}

func insertarLogAgenteEn(t *testing.T, api *apitest.API, u *apitest.User, proyectoID int, titulo string, gestionado bool, fecha time.Time) {
	t.Helper()
	var logID int
	if err := api.DB.QueryRow(context.Background(), `
		INSERT INTO project_logs (proyecto_id, user_id, titulo, contenido_raw, gestionado)
		VALUES ($1, $2, $3, 'avance', $4)
		RETURNING id
	`, proyectoID, u.ID, titulo, gestionado).Scan(&logID); err != nil {
		t.Fatalf("insertando project_log: %v", err)
	}
	if _, err := api.DB.Exec(context.Background(), `
		UPDATE eventos
		SET ocurrido_en = $1
		WHERE user_id = $2 AND entidad = 'log' AND entidad_id = $3
	`, fecha, u.ID, logID); err != nil {
		t.Fatalf("actualizando fecha de evento de log %d: %v", logID, err)
	}
}

func TestRentabilidadTarifaRealYAgenteMCP(t *testing.T) {
	api, ana, beto := setup(t)
	loc := time.Now().Location()
	dic15 := time.Date(2026, time.December, 15, 12, 0, 0, 0, loc)
	nov15 := time.Date(2026, time.November, 15, 12, 0, 0, 0, loc)

	// 1. Proyecto padre con subproyecto (con revenue + anti-doble conteo en tiempo_real_min + cobertura parcial + logs agente)
	pCliente := crearProyectoTest(t, api, ana, "Cliente MCP", nil)
	subCliente := crearProyectoTest(t, api, ana, "API Cliente", &pCliente)

	// Tarea padre (est 200, real 100) + 2 subtareas (est 60/real 30 y est 60/real 30) en subCliente:
	// anti-doble conteo -> est = 120, real = 60 (ratio 2.0x), 2 tareas con tiempo real.
	tPadre := crearTareaTerminadaConReal(t, api, ana, subCliente, nil, "Epic", intPtr(200), intPtr(100), dic15)
	crearTareaTerminadaConReal(t, api, ana, subCliente, &tPadre, "Sub 1", intPtr(60), intPtr(30), dic15)
	crearTareaTerminadaConReal(t, api, ana, subCliente, &tPadre, "Sub 2", intPtr(60), intPtr(30), dic15)

	// Cobertura parcial: tarea adicional con estimación 240 min pero SIN tiempo_real_min ->
	// NO debe sesgar ratio_estimado_real (sigue siendo 120 / 60 = 2.0, no 360 / 60 = 6.0).
	crearTareaTerminadaConReal(t, api, ana, pCliente, nil, "Sin tiempo real", intPtr(240), nil, dic15)

	// Ingreso en Dic 2026: 1_200_000 -> tarifa estimada = 1_200_000 / 6h = 200_000/h; tarifa real = 1_200_000 / 1h = 1_200_000/h
	ok(t, api.Do(ana, http.MethodPost, "/api/finanzas/plantilla", map[string]any{
		"tipo": "ingreso", "estado": "completado", "anio": 2026, "mes": 12,
		"nombre": "Factura Dic", "monto": 1_200_000, "proyecto_id": pCliente,
	}))

	// Movimientos de agente MCP en pCliente y subCliente dentro de Dic 2026 (2 gestionados) + 1 manual (no cuenta) + 1 gestionado fuera de ventana (Nov 2026, no cuenta en mes=12)
	insertarLogAgenteEn(t, api, ana, pCliente, "Avance raíz", true, dic15)
	insertarLogAgenteEn(t, api, ana, subCliente, "Avance subproyecto", true, dic15)
	insertarLogAgenteEn(t, api, ana, pCliente, "Nota manual", false, dic15)
	insertarLogAgenteEn(t, api, ana, subCliente, "Avance pasado", true, nov15)

	// 2. Proyecto con revenue pero minutos_reales == 0 (sin división por cero -> tarifa_hora_real y ratio nil)
	pSinReal := crearProyectoTest(t, api, ana, "Cliente Sin Real", nil)
	crearTareaTerminadaConReal(t, api, ana, pSinReal, nil, "Solo estimada", intPtr(120), nil, dic15)
	ok(t, api.Do(ana, http.MethodPost, "/api/finanzas/plantilla", map[string]any{
		"tipo": "ingreso", "estado": "completado", "anio": 2026, "mes": 12,
		"nombre": "Pago fijo", "monto": 600_000, "proyecto_id": pSinReal,
	}))

	// 3. Proyecto sin revenue (interno) con tiempo real (est 90, real 30 -> ratio 3.0x) y 1 movimiento de agente en subproyecto
	pInterno := crearProyectoTest(t, api, ana, "Cassandra Interno", nil)
	subInterno := crearProyectoTest(t, api, ana, "MCP", &pInterno)
	crearTareaTerminadaConReal(t, api, ana, subInterno, nil, "Feature interna", intPtr(90), intPtr(30), dic15)
	insertarLogAgenteEn(t, api, ana, subInterno, "Memoria interna", true, dic15)

	// 4. Datos de Beto (aislamiento)
	pBeto := crearProyectoTest(t, api, beto, "Proyecto Beto", nil)
	crearTareaTerminadaConReal(t, api, beto, pBeto, nil, "Tarea Beto", intPtr(60), intPtr(60), dic15)
	insertarLogAgenteEn(t, api, beto, pBeto, "Log Beto", true, dic15)

	var res models.RentabilidadResumen
	ok(t, api.Do(ana, http.MethodGet, "/api/analiticas/rentabilidad?periodo=mes&anio=2026&mes=12", nil)).JSON(t, &res)

	// Totales resumen:
	// revenue_total = revenue_atribuido = 1_800_000
	// minutos_reales_con_revenue = 60 (1 h), minutos_reales_totales = 60 + 30 = 90 (1.5 h)
	// tarifa_hora_facturable_real = 1_800_000 / 1h = 1_800_000
	// tarifa_hora_global_real = 1_800_000 / 1.5h = 1_200_000
	// comparables globales: comp_est = 120 + 90 = 210, comp_real = 60 + 30 = 90 -> 210/90 = 2.33
	if res.MinutosRealesConRevenue != 60 || res.MinutosRealesTotales != 90 {
		t.Fatalf("minutos reales resumen inesperados: con=%d totales=%d", res.MinutosRealesConRevenue, res.MinutosRealesTotales)
	}
	if res.TarifaHoraFacturableReal == nil || *res.TarifaHoraFacturableReal != 1_800_000 {
		t.Fatalf("tarifa_hora_facturable_real=%v, want 1800000", res.TarifaHoraFacturableReal)
	}
	if res.TarifaHoraGlobalReal == nil || *res.TarifaHoraGlobalReal != 1_200_000 {
		t.Fatalf("tarifa_hora_global_real=%v, want 1200000", res.TarifaHoraGlobalReal)
	}
	if res.RatioEstimadoRealFacturable == nil || *res.RatioEstimadoRealFacturable != 2.0 {
		t.Fatalf("ratio_estimado_real_facturable=%v, want 2.0", res.RatioEstimadoRealFacturable)
	}
	if res.RatioEstimadoRealGlobal == nil || *res.RatioEstimadoRealGlobal != 2.33 {
		t.Fatalf("ratio_estimado_real_global=%v, want 2.33", res.RatioEstimadoRealGlobal)
	}

	// Verificar proyectos con revenue (ordenados por revenue DESC: pCliente, pSinReal)
	if len(res.ConRevenue) != 2 {
		t.Fatalf("esperaba 2 proyectos con revenue, obtuve %d", len(res.ConRevenue))
	}
	c0 := res.ConRevenue[0]
	if c0.ProyectoID != pCliente || c0.MinutosEstimados != 360 || c0.MinutosReales != 60 ||
		c0.TareasConTiempoReal != 2 || c0.MovimientosAgente != 2 ||
		c0.TarifaHoraReal == nil || *c0.TarifaHoraReal != 1_200_000 ||
		c0.RatioEstimadoReal == nil || *c0.RatioEstimadoReal != 2.0 {
		t.Fatalf("Cliente MCP inesperado: %+v", c0)
	}

	c1 := res.ConRevenue[1]
	if c1.ProyectoID != pSinReal || c1.MinutosReales != 0 || c1.TareasConTiempoReal != 0 ||
		c1.TarifaHoraReal != nil || c1.RatioEstimadoReal != nil || c1.MovimientosAgente != 0 {
		t.Fatalf("Cliente Sin Real inesperado: %+v", c1)
	}

	// Verificar proyecto sin revenue (pInterno)
	if len(res.SinRevenue) != 1 {
		t.Fatalf("esperaba 1 proyecto sin revenue, obtuve %d", len(res.SinRevenue))
	}
	s0 := res.SinRevenue[0]
	if s0.ProyectoID != pInterno || s0.MinutosReales != 30 || s0.TareasConTiempoReal != 1 ||
		s0.TarifaHoraReal != nil || s0.RatioEstimadoReal == nil || *s0.RatioEstimadoReal != 3.0 || s0.MovimientosAgente != 1 {
		t.Fatalf("Cassandra Interno inesperado: %+v", s0)
	}

	// Caso minutos_reales == 0 global (Nov 2026 para Ana no tiene tareas terminadas, pero sí 1 log agente)
	var vacio models.RentabilidadResumen
	ok(t, api.Do(ana, http.MethodGet, "/api/analiticas/rentabilidad?periodo=mes&anio=2026&mes=11", nil)).JSON(t, &vacio)
	if vacio.MinutosRealesTotales != 0 || vacio.TarifaHoraFacturableReal != nil || vacio.TarifaHoraGlobalReal != nil ||
		vacio.RatioEstimadoRealFacturable != nil || vacio.RatioEstimadoRealGlobal != nil {
		t.Fatalf("mes sin tareas reales inesperado: %+v", vacio)
	}
}
