// Package analiticas prueba por HTTP GET /api/analiticas: rangos, aislamiento entre
// usuarios, flujo/stock de tareas, WIP, project_logs (memoria del agente y manuales),
// esfuerzo por proyecto, capacidad 14d y finanzas.
package analiticas

import (
	"context"
	"net/http"
	"strings"
	"testing"
	"time"

	"cassandra/internal/admin"
	"cassandra/internal/apitest"
	"cassandra/models"
	"cassandra/repository"
	"cassandra/utils"
)

func newUser(t *testing.T, api *apitest.API, email string) *apitest.User {
	t.Helper()
	alias := strings.Split(email, "@")[0]
	u, err := admin.CreateUser(context.Background(), repository.NewUserRepository(api.DB, api.CRMCipher),
		admin.NewUser{Nombre: alias, Alias: alias, Email: email, Password: "clave-de-test-123"})
	if err != nil {
		t.Fatal(err)
	}
	token, err := utils.GenerateAccessToken(u.ID, apitest.JWTSecret)
	if err != nil {
		t.Fatal(err)
	}
	return &apitest.User{ID: u.ID, Email: u.Email, Token: token}
}

func setup(t *testing.T) (*apitest.API, *apitest.User, *apitest.User) {
	t.Helper()
	api := apitest.New(t, "analiticas")
	return api, newUser(t, api, "ana@analiticas.test"), newUser(t, api, "beto@analiticas.test")
}

func ok(t *testing.T, res *apitest.Response) *apitest.Response {
	t.Helper()
	if res.Status < 200 || res.Status >= 300 {
		t.Fatalf("código %d; cuerpo: %s", res.Status, res.Body)
	}
	return res
}

func TestAnaliticasRangosYValidacion(t *testing.T) {
	api, ana, _ := setup(t)

	// Sin autenticación -> 401
	if res := api.Do(nil, http.MethodGet, "/api/analiticas", nil); res.Status != http.StatusUnauthorized {
		t.Fatalf("esperaba 401, obtuve %d", res.Status)
	}

	// Rango inválido -> 400
	if res := api.Do(ana, http.MethodGet, "/api/analiticas?rango=99d", nil); res.Status != http.StatusBadRequest {
		t.Fatalf("esperaba 400 para rango inválido, obtuve %d", res.Status)
	}

	// Personalizado incompleto o invertido -> 400
	if res := api.Do(ana, http.MethodGet, "/api/analiticas?desde=2026-11-10", nil); res.Status != http.StatusBadRequest {
		t.Fatalf("esperaba 400 sin hasta, obtuve %d", res.Status)
	}
	if res := api.Do(ana, http.MethodGet, "/api/analiticas?desde=2026-11-20&hasta=2026-11-10", nil); res.Status != http.StatusBadRequest {
		t.Fatalf("esperaba 400 con hasta < desde, obtuve %d", res.Status)
	}
	if res := api.Do(ana, http.MethodGet, "/api/analiticas?desde=2025-01-01&hasta=2026-12-31", nil); res.Status != http.StatusBadRequest {
		t.Fatalf("esperaba 400 para rango > 366d, obtuve %d", res.Status)
	}

	// 1d -> granularidad bloque4h con 6 buckets
	var r1 models.AnaliticasResumen
	ok(t, api.Do(ana, http.MethodGet, "/api/analiticas?rango=1d&ahora=2026-11-20T15:00", nil)).JSON(t, &r1)
	if r1.Dias != 1 || r1.Granularidad != "bloque4h" || len(r1.Tareas.Serie) != 6 || len(r1.LogsMemoria.Serie) != 6 {
		t.Fatalf("1d inesperado: dias=%d gran=%s tareas=%d logs=%d", r1.Dias, r1.Granularidad, len(r1.Tareas.Serie), len(r1.LogsMemoria.Serie))
	}

	// 7d -> granularidad dia con 7 buckets
	var r7 models.AnaliticasResumen
	ok(t, api.Do(ana, http.MethodGet, "/api/analiticas?rango=7d&ahora=2026-11-20T15:00", nil)).JSON(t, &r7)
	if r7.Dias != 7 || r7.Granularidad != "dia" || len(r7.Tareas.Serie) != 7 {
		t.Fatalf("7d inesperado: dias=%d gran=%s serie=%d", r7.Dias, r7.Granularidad, len(r7.Tareas.Serie))
	}

	// Personalizado largo (>45d) -> granularidad semana
	var rLong models.AnaliticasResumen
	ok(t, api.Do(ana, http.MethodGet, "/api/analiticas?desde=2026-09-01&hasta=2026-11-20&ahora=2026-11-20T15:00", nil)).JSON(t, &rLong)
	if rLong.Granularidad != "semana" || len(rLong.Tareas.Serie) == 0 {
		t.Fatalf("rango largo inesperado: gran=%s serie=%d", rLong.Granularidad, len(rLong.Tareas.Serie))
	}
}

func TestAnaliticasDatosYAislamiento(t *testing.T) {
	api, ana, beto := setup(t)

	// Proyecto activo de Ana
	projAna := ok(t, api.Do(ana, http.MethodPost, "/api/proyects", map[string]any{
		"nombre": "Cassandra", "descripcion": "d", "por_que": "p", "para_que": "q",
		"criterio_finalizacion": "c", "prioridad": "Alta",
	})).ID(t)
	ok(t, api.Do(ana, http.MethodPut, apitest.Path("/api/proyects/%d", projAna), map[string]any{"estado": "En Proceso"}))

	// Proyecto de Beto (no debe mezclarse con Ana)
	projBeto := ok(t, api.Do(beto, http.MethodPost, "/api/proyects", map[string]any{
		"nombre": "Secreto Beto", "descripcion": "d", "por_que": "p", "para_que": "q",
		"criterio_finalizacion": "c", "prioridad": "Alta",
	})).ID(t)
	ok(t, api.Do(beto, http.MethodPost, "/api/tareas", map[string]any{
		"nombre": "Tarea de Beto", "proyect_id": projBeto, "estado": "En Curso",
	}))

	// Tareas de Ana: 1 terminada con estimación y tiempo real, 1 en curso con estimación, 1 en curso sin estimación
	t1 := ok(t, api.Do(ana, http.MethodPost, "/api/tareas", map[string]any{
		"nombre": "Cerrar API", "proyect_id": projAna, "estado": "Abierto", "estimacion_min": 60,
	})).ID(t)
	ok(t, api.Do(ana, http.MethodPut, apitest.Path("/api/tareas/%d", t1), map[string]any{
		"estado": "Terminado", "tiempo_real_min": 75,
	}))

	ok(t, api.Do(ana, http.MethodPost, "/api/tareas", map[string]any{
		"nombre": "WIP con estimacion", "proyect_id": projAna, "estado": "En Curso", "estimacion_min": 90,
	}))
	ok(t, api.Do(ana, http.MethodPost, "/api/tareas", map[string]any{
		"nombre": "WIP sin estimacion", "proyect_id": projAna, "estado": "En Curso",
	}))

	// Logs de Ana: 1 manual via API + 1 gestionado (memoria del agente) directo en project_logs
	ok(t, api.Do(ana, http.MethodPost, apitest.Path("/api/proyects/%d/logs", projAna), map[string]any{
		"titulo": "Nota manual", "contenido_raw": "avance manual",
	}))
	if _, err := api.DB.Exec(context.Background(), `
		INSERT INTO project_logs (proyecto_id, user_id, titulo, contenido_raw, gestionado)
		VALUES ($1, $2, 'Memoria agente', 'contexto actualizado', true)`, projAna, ana.ID); err != nil {
		t.Fatal(err)
	}

	// Finanzas de Ana en el mes actual
	now := time.Now()
	anio, mes := now.Year(), int(now.Month())
	bancoID := ok(t, api.Do(ana, http.MethodPost, "/api/finanzas/bancos", map[string]any{
		"nombre": "Banco Estado", "tipo": "debito",
	})).ID(t)
	grupoID := ok(t, api.Do(ana, http.MethodPost, "/api/finanzas/grupos", map[string]any{
		"nombre": "Hogar",
	})).ID(t)

	ok(t, api.Do(ana, http.MethodPost, "/api/finanzas/plantilla", map[string]any{
		"tipo": "ingreso", "estado": "completado", "anio": anio, "mes": mes, "nombre": "Sueldo", "monto": 1000000,
	}))
	ok(t, api.Do(ana, http.MethodPost, "/api/finanzas/plantilla", map[string]any{
		"tipo": "egreso", "estado": "completado", "anio": anio, "mes": mes, "nombre": "Arriendo", "monto": 400000,
		"banco_id": bancoID, "grupo_item_id": grupoID,
	}))
	ok(t, api.Do(ana, http.MethodPost, "/api/finanzas/plantilla", map[string]any{
		"tipo": "egreso", "estado": "pendiente", "anio": anio, "mes": mes, "nombre": "Luz", "monto": 50000,
		"banco_id": bancoID, "grupo_item_id": grupoID,
	}))

	// Consultar analíticas de Ana (7d)
	var res models.AnaliticasResumen
	ok(t, api.Do(ana, http.MethodGet, "/api/analiticas?rango=7d", nil)).JSON(t, &res)

	if res.Tareas.Creadas != 3 || res.Tareas.Terminadas != 1 || res.Tareas.StockAbierto != 2 {
		t.Fatalf("tareas inesperadas: creadas=%d terminadas=%d stock=%d", res.Tareas.Creadas, res.Tareas.Terminadas, res.Tareas.StockAbierto)
	}
	if res.Tareas.WIP.EnCurso != 2 || len(res.Tareas.WIP.MasAntiguas) != 2 {
		t.Fatalf("wip inesperado: en_curso=%d mas_antiguas=%d", res.Tareas.WIP.EnCurso, len(res.Tareas.WIP.MasAntiguas))
	}
	if res.Tareas.Capacidad14d.MinutosEstimadosPendientes != 90 || res.Tareas.Capacidad14d.TareasSinEstimacion != 1 {
		t.Fatalf("capacidad inesperada: %+v", res.Tareas.Capacidad14d)
	}
	cal := res.Tareas.Calibracion
	if cal.TareasComparables != 1 || cal.MinutosEstimados != 60 || cal.MinutosReales != 75 ||
		cal.DesviacionMin != 15 || cal.RatioPct == nil || *cal.RatioPct != 125 ||
		cal.Subestimadas != 1 || cal.Exactas != 0 || cal.Sobreestimadas != 0 ||
		len(cal.Recientes) != 1 || cal.Recientes[0].ID != t1 {
		t.Fatalf("calibracion inesperada: %+v", cal)
	}
	if res.LogsMemoria.TotalMovimientos != 2 || res.LogsMemoria.MovimientosAgente != 1 || res.LogsMemoria.MovimientosManuales != 1 {
		t.Fatalf("logs_memoria inesperado: %+v", res.LogsMemoria)
	}
	if len(res.Proyectos) != 1 || res.Proyectos[0].Nombre != "Cassandra" || res.Proyectos[0].LogsAgentePeriodo != 1 ||
		res.Proyectos[0].MinutosEstimadosPeriodo != 60 || res.Proyectos[0].MinutosRealesPeriodo != 75 {
		t.Fatalf("proyectos inesperado (posible fuga de Beto): %+v", res.Proyectos)
	}
	if res.Finanzas.PeriodoTotal.TotalIngresos != 1000000 || res.Finanzas.PeriodoTotal.TotalEgresos != 450000 ||
		res.Finanzas.PeriodoTotal.Balance != 550000 || res.Finanzas.PeriodoTotal.EgresosCompletados != 400000 ||
		res.Finanzas.PeriodoTotal.EgresosPendientes != 50000 {
		t.Fatalf("finanzas inesperado: %+v", res.Finanzas.PeriodoTotal)
	}
	if len(res.Finanzas.PorGrupo) != 1 || res.Finanzas.PorGrupo[0].Nombre != "Hogar" || res.Finanzas.PorGrupo[0].Monto != 450000 {
		t.Fatalf("finanzas por grupo inesperado: %+v", res.Finanzas.PorGrupo)
	}
	if len(res.Finanzas.PorBanco) != 1 || res.Finanzas.PorBanco[0].Nombre != "Banco Estado" {
		t.Fatalf("finanzas por banco inesperado: %+v", res.Finanzas.PorBanco)
	}
	if len(res.Finanzas.Evolucion6m) != 6 {
		t.Fatalf("esperaba 6 meses de evolución, obtuve %d", len(res.Finanzas.Evolucion6m))
	}

	// Beto no debe ver datos de Ana
	var resBeto models.AnaliticasResumen
	ok(t, api.Do(beto, http.MethodGet, "/api/analiticas?rango=7d", nil)).JSON(t, &resBeto)
	if resBeto.Tareas.Creadas != 1 || resBeto.LogsMemoria.TotalMovimientos != 0 || resBeto.Finanzas.PeriodoTotal.TotalIngresos != 0 {
		t.Fatalf("aislamiento roto para Beto: tareas=%d logs=%d finanzas=%d",
			resBeto.Tareas.Creadas, resBeto.LogsMemoria.TotalMovimientos, resBeto.Finanzas.PeriodoTotal.TotalIngresos)
	}

	// Cruce de mes en 7d (ej. 27 Nov - 3 Dic): Finanzas solo suma un mes (Dic), nunca Nov + Dic.
	mesAnt := time.Date(anio, time.Month(mes), 1, 0, 0, 0, 0, now.Location()).AddDate(0, -1, 0)
	ok(t, api.Do(ana, http.MethodPost, "/api/finanzas/plantilla", map[string]any{
		"tipo": "ingreso", "estado": "completado", "anio": mesAnt.Year(), "mes": int(mesAnt.Month()),
		"nombre": "Sueldo mes anterior", "monto": 1000000,
	}))
	dia3 := time.Date(anio, time.Month(mes), 3, 12, 0, 0, 0, now.Location()).Format("2006-01-02T15:04")
	var resCruce models.AnaliticasResumen
	ok(t, api.Do(ana, http.MethodGet, "/api/analiticas?rango=7d&ahora="+dia3, nil)).JSON(t, &resCruce)
	if resCruce.Finanzas.Anio != anio || resCruce.Finanzas.Mes != mes || resCruce.Finanzas.PeriodoTotal.TotalIngresos != 1000000 {
		t.Fatalf("cruce de mes duplicó ingresos: anio=%d mes=%d ingresos=%d",
			resCruce.Finanzas.Anio, resCruce.Finanzas.Mes, resCruce.Finanzas.PeriodoTotal.TotalIngresos)
	}
}

func TestAnaliticasEsfuerzoRealVsEstimadoAntiDobleConteo(t *testing.T) {
	api, ana, _ := setup(t)

	proj := ok(t, api.Do(ana, http.MethodPost, "/api/proyects", map[string]any{
		"nombre": "Proyecto Hoja", "descripcion": "d", "por_que": "p", "para_que": "q",
		"criterio_finalizacion": "c", "prioridad": "Alta", "estado": "En Proceso",
	})).ID(t)

	// Tarea padre (est 180, real 90) + 2 subtareas (est 60/real 20 y est 45/real 15) -> debe sumar solo subtareas (est 105, real 35)
	padre := ok(t, api.Do(ana, http.MethodPost, "/api/tareas", map[string]any{
		"nombre": "Epic", "proyect_id": proj, "estado": "Abierto", "estimacion_min": 180,
	})).ID(t)
	s1 := ok(t, api.Do(ana, http.MethodPost, "/api/tareas", map[string]any{
		"nombre": "Sub 1", "proyect_id": proj, "tarea_padre_id": padre, "estado": "Abierto", "estimacion_min": 60,
	})).ID(t)
	s2 := ok(t, api.Do(ana, http.MethodPost, "/api/tareas", map[string]any{
		"nombre": "Sub 2", "proyect_id": proj, "tarea_padre_id": padre, "estado": "Abierto", "estimacion_min": 45,
	})).ID(t)

	ok(t, api.Do(ana, http.MethodPut, apitest.Path("/api/tareas/%d", s1), map[string]any{"estado": "Terminado", "tiempo_real_min": 20}))
	ok(t, api.Do(ana, http.MethodPut, apitest.Path("/api/tareas/%d", s2), map[string]any{"estado": "Terminado", "tiempo_real_min": 15}))
	ok(t, api.Do(ana, http.MethodPut, apitest.Path("/api/tareas/%d", padre), map[string]any{"estado": "Terminado", "tiempo_real_min": 90}))

	var res models.AnaliticasResumen
	ok(t, api.Do(ana, http.MethodGet, "/api/analiticas?rango=7d", nil)).JSON(t, &res)
	if len(res.Proyectos) != 1 {
		t.Fatalf("esperaba 1 proyecto, obtuve %d", len(res.Proyectos))
	}
	p := res.Proyectos[0]
	if p.MinutosEstimadosPeriodo != 105 || p.MinutosRealesPeriodo != 35 {
		t.Fatalf("anti-doble conteo esfuerzo proyecto falló: got est=%d real=%d; want est=105 real=35",
			p.MinutosEstimadosPeriodo, p.MinutosRealesPeriodo)
	}
}
