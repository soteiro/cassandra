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
