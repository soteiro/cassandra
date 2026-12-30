package repository

import (
	"context"
	"fmt"
	"log"
	"math"
	"sort"
	"strings"
	"time"

	"cassandra/internal/calendario"
	"cassandra/internal/crmcrypto"
	"cassandra/models"

	"github.com/jackc/pgx/v5/pgxpool"
)

// AnaliticasRepository agrega métricas de tareas, proyectos, memoria del agente
// (project_logs), capacidad a 14 días, finanzas y operación comercial.
type AnaliticasRepository struct {
	db     *pgxpool.Pool
	cal    *CalendarioRepository
	cipher *crmcrypto.Cipher
}

func NewAnaliticasRepository(db *pgxpool.Pool, cal *CalendarioRepository) *AnaliticasRepository {
	return &AnaliticasRepository{db: db, cal: cal}
}

// WithCRMCipher habilita el descifrado de campos del CRM en analíticas comerciales autenticadas.
func (r *AnaliticasRepository) WithCRMCipher(cipher *crmcrypto.Cipher) *AnaliticasRepository {
	r.cipher = cipher
	return r
}

type bucketRango struct {
	etiqueta string
	desdeStr string
	hastaStr string
	inicio   time.Time
	fin      time.Time // exclusivo
}

var mesesCortos = [...]string{"", "Ene", "Feb", "Mar", "Abr", "May", "Jun", "Jul", "Ago", "Sep", "Oct", "Nov", "Dic"}

func construirBuckets(desde, hasta time.Time) (string, []bucketRango) {
	loc := desde.Location()
	d0 := time.Date(desde.Year(), desde.Month(), desde.Day(), 0, 0, 0, 0, loc)
	d1 := time.Date(hasta.Year(), hasta.Month(), hasta.Day(), 0, 0, 0, 0, loc)
	dias := int(d1.Sub(d0).Hours()/24) + 1

	if dias == 1 {
		out := make([]bucketRango, 0, 6)
		fStr := d0.Format(calendario.Layout)
		for h := 0; h < 24; h += 4 {
			ini := d0.Add(time.Duration(h) * time.Hour)
			fin := ini.Add(4 * time.Hour)
			out = append(out, bucketRango{
				etiqueta: fmt.Sprintf("%02dh", h),
				desdeStr: fStr,
				hastaStr: fStr,
				inicio:   ini,
				fin:      fin,
			})
		}
		return "bloque4h", out
	}

	if dias <= 45 {
		out := make([]bucketRango, 0, dias)
		for cur := d0; !cur.After(d1); cur = cur.AddDate(0, 0, 1) {
			fStr := cur.Format(calendario.Layout)
			out = append(out, bucketRango{
				etiqueta: fmt.Sprintf("%d %s", cur.Day(), mesesCortos[cur.Month()]),
				desdeStr: fStr,
				hastaStr: fStr,
				inicio:   cur,
				fin:      cur.AddDate(0, 0, 1),
			})
		}
		return "dia", out
	}

	// Agrupación semanal (lunes a domingo, acotada al rango)
	out := make([]bucketRango, 0, (dias/7)+2)
	cur := d0
	for !cur.After(d1) {
		wd := int(cur.Weekday())
		if wd == 0 {
			wd = 7
		}
		finSem := cur.AddDate(0, 0, 7-wd)
		if finSem.After(d1) {
			finSem = d1
		}
		out = append(out, bucketRango{
			etiqueta: fmt.Sprintf("%d %s", cur.Day(), mesesCortos[cur.Month()]),
			desdeStr: cur.Format(calendario.Layout),
			hastaStr: finSem.Format(calendario.Layout),
			inicio:   cur,
			fin:      finSem.AddDate(0, 0, 1),
		})
		cur = finSem.AddDate(0, 0, 1)
	}
	return "semana", out
}

func (r *AnaliticasRepository) Resumen(ctx context.Context, userID int, desde, hasta, ahora time.Time, finAnio, finMes int) (*models.AnaliticasResumen, error) {
	loc := ahora.Location()
	d0 := time.Date(desde.Year(), desde.Month(), desde.Day(), 0, 0, 0, 0, loc)
	d1 := time.Date(hasta.Year(), hasta.Month(), hasta.Day(), 0, 0, 0, 0, loc)
	dias := int(d1.Sub(d0).Hours()/24) + 1
	inicioTS := d0
	finTS := d1.AddDate(0, 0, 1)

	granularidad, buckets := construirBuckets(d0, d1)

	tareas, err := r.analiticasTareas(ctx, userID, inicioTS, finTS, ahora, buckets)
	if err != nil {
		return nil, err
	}

	logsMemoria, err := r.analiticasLogs(ctx, userID, inicioTS, finTS, buckets)
	if err != nil {
		return nil, err
	}

	proyectos, err := r.esfuerzoProyectos(ctx, userID, d0, d1, inicioTS, finTS, ahora)
	if err != nil {
		return nil, err
	}

	if finAnio == 0 || finMes == 0 {
		finAnio = d1.Year()
		finMes = int(d1.Month())
	}
	finanzas, err := r.analiticasFinanzas(ctx, userID, finAnio, finMes, loc)
	if err != nil {
		return nil, err
	}

	return &models.AnaliticasResumen{
		Desde:        d0.Format(calendario.Layout),
		Hasta:        d1.Format(calendario.Layout),
		Dias:         dias,
		Granularidad: granularidad,
		Tareas:       *tareas,
		LogsMemoria:  *logsMemoria,
		Proyectos:    proyectos,
		Finanzas:     *finanzas,
	}, nil
}

func (r *AnaliticasRepository) analiticasTareas(ctx context.Context, userID int, inicioTS, finTS, ahora time.Time, buckets []bucketRango) (*models.AnaliticasTareas, error) {
	out := &models.AnaliticasTareas{
		Serie: make([]models.PuntoSerieTareas, len(buckets)),
		WIP: models.AnaliticasWIP{
			MasAntiguas: []models.TareaWIPAntigua{},
		},
		Calibracion: models.AnaliticasCalibracion{
			Recientes: []models.TareaCalibracion{},
		},
	}

	// 1. Traer fechas relevantes de todas las tareas no eliminadas en proyectos no eliminados
	// para calcular creadas, terminadas, stock_abierto por bucket y stock actual en memoria con 1 query.
	rows, err := r.db.Query(ctx, `
		SELECT t.fecha_creacion, t.fecha_terminado, COALESCE(t.estado, '')
		FROM tareas_proyectos t
		JOIN proyectos p ON p.id = t.proyecto_id AND p.user_id = t.user_id
		WHERE t.user_id = $1 AND t.eliminado = false AND p.eliminado = false`, userID)
	if err != nil {
		log.Printf("[REPO:Analiticas.tareas] Error en SQL: %v | user_id=%d", err, userID)
		return nil, err
	}
	defer rows.Close()

	type tareaFecha struct {
		creada    time.Time
		terminada *time.Time
		estado    string
	}
	todas := []tareaFecha{}
	for rows.Next() {
		var tf tareaFecha
		if err := rows.Scan(&tf.creada, &tf.terminada, &tf.estado); err != nil {
			return nil, err
		}
		todas = append(todas, tf)
		if tf.estado != "Terminado" && tf.estado != "Completado" {
			out.StockAbierto++
		}
		if tf.estado == "En Curso" {
			out.WIP.EnCurso++
		}
		if !tf.creada.Before(inicioTS) && tf.creada.Before(finTS) {
			out.Creadas++
		}
		if tf.terminada != nil && !tf.terminada.Before(inicioTS) && tf.terminada.Before(finTS) {
			out.Terminadas++
		}
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	out.BalanceNeto = out.Terminadas - out.Creadas

	for i, b := range buckets {
		pt := models.PuntoSerieTareas{
			Etiqueta: b.etiqueta,
			Desde:    b.desdeStr,
			Hasta:    b.hastaStr,
		}
		for _, tf := range todas {
			if !tf.creada.Before(b.inicio) && tf.creada.Before(b.fin) {
				pt.Creadas++
			}
			if tf.terminada != nil && !tf.terminada.Before(b.inicio) && tf.terminada.Before(b.fin) {
				pt.Terminadas++
			}
			// Stock abierto al cierre del bucket: creada antes de b.fin y aún no terminada en b.fin
			if tf.creada.Before(b.fin) {
				terminadaAntes := tf.terminada != nil && tf.terminada.Before(b.fin)
				if !terminadaAntes && (tf.terminada != nil || (tf.estado != "Terminado" && tf.estado != "Completado")) {
					pt.StockAbierto++
				}
			}
		}
		out.Serie[i] = pt
	}

	// 2. Límite WIP del usuario
	if err := r.db.QueryRow(ctx, `SELECT limite_en_curso FROM users WHERE id = $1 AND eliminado = false`, userID).
		Scan(&out.WIP.LimiteEnCurso); err != nil {
		return nil, err
	}

	// 3. Top 5 tareas En Curso más antiguas (desde evento de paso a 'En Curso', fallback fecha_actualizacion/fecha_creacion)
	wipRows, err := r.db.Query(ctx, `
		SELECT t.id, t.nombre, t.proyecto_id, p.nombre, t.prioridad,
		       GREATEST(0, floor(extract(epoch FROM $2::timestamptz - COALESCE(ev.desde_en_curso, t.fecha_actualizacion, t.fecha_creacion)) / 86400)::int) AS dias
		FROM tareas_proyectos t
		JOIN proyectos p ON p.id = t.proyecto_id AND p.user_id = t.user_id
		LEFT JOIN LATERAL (
			SELECT MAX(e.ocurrido_en) AS desde_en_curso
			FROM eventos e
			WHERE e.user_id = t.user_id AND e.entidad = 'tarea' AND e.entidad_id = t.id
			  AND e.cambios -> 'estado' ->> 'despues' = 'En Curso'
		) ev ON true
		WHERE t.user_id = $1 AND t.eliminado = false AND p.eliminado = false
		  AND t.estado = 'En Curso'
		ORDER BY dias DESC, t.fecha_creacion ASC, t.id ASC
		LIMIT 5`, userID, ahora)
	if err != nil {
		log.Printf("[REPO:Analiticas.wip] Error en SQL: %v | user_id=%d", err, userID)
		return nil, err
	}
	defer wipRows.Close()
	for wipRows.Next() {
		var tw models.TareaWIPAntigua
		if err := wipRows.Scan(&tw.ID, &tw.Nombre, &tw.ProyectoID, &tw.ProyectoNombre, &tw.Prioridad, &tw.DiasEnCurso); err != nil {
			return nil, err
		}
		out.WIP.MasAntiguas = append(out.WIP.MasAntiguas, tw)
	}
	if err := wipRows.Err(); err != nil {
		return nil, err
	}

	// 4. Tareas estancadas (>= 14 días sin cambios en proyectos activos)
	if err := r.db.QueryRow(ctx, `
		SELECT COUNT(*)
		FROM tareas_proyectos t
		JOIN proyectos p ON p.id = t.proyecto_id AND p.user_id = t.user_id
		WHERE t.user_id = $1 AND t.eliminado = false AND p.eliminado = false
		  AND COALESCE(t.estado, '') NOT IN ('Terminado', 'Completado')
		  AND p.estado NOT IN ('Idea', 'Pausado', 'Mantenimiento', 'Legacy', 'Completado', 'Cancelado')
		  AND t.fecha_actualizacion < $2::timestamptz - INTERVAL '14 days'`, userID, ahora).
		Scan(&out.EstancadasTotal); err != nil {
		return nil, err
	}

	// 5. Capacidad próximos 14 días (reusando CalendarioRepository.Disponibilidad)
	hoy := time.Date(ahora.Year(), ahora.Month(), ahora.Day(), 0, 0, 0, 0, ahora.Location())
	hasta14 := hoy.AddDate(0, 0, 13)
	disp, err := r.cal.Disponibilidad(ctx, userID, hoy, hasta14, ahora, nil, nil)
	if err != nil {
		return nil, err
	}
	out.Capacidad14d.MinutosLibres = disp.MinutosLibres

	// Minutos estimados pendientes y tareas sin estimación en proyectos activos (En Curso o fecha_limite <= hoy+14d)
	limite14 := hoy.AddDate(0, 0, 14)
	if err := r.db.QueryRow(ctx, `
		WITH relevantes AS (
			SELECT t.id, t.estimacion_min
			FROM tareas_proyectos t
			JOIN proyectos p ON p.id = t.proyecto_id AND p.user_id = t.user_id
			WHERE t.user_id = $1 AND t.eliminado = false AND p.eliminado = false
			  AND COALESCE(t.estado, '') NOT IN ('Terminado', 'Completado')
			  AND p.estado NOT IN ('Idea', 'Pausado', 'Mantenimiento', 'Legacy', 'Completado', 'Cancelado')
			  AND (t.estado = 'En Curso' OR (t.fecha_limite IS NOT NULL AND t.fecha_limite::date <= $3::date))
		),
		planificados AS (
			SELECT b.tarea_id,
			       COALESCE(SUM(extract(epoch FROM (b.hora_fin - b.hora_inicio)) / 60)::int, 0) AS mins
			FROM calendario_bloques b
			WHERE b.user_id = $1 AND NOT b.liberado AND b.fecha >= $2::date
			GROUP BY b.tarea_id
		)
		SELECT COALESCE(SUM(GREATEST(0, COALESCE(r.estimacion_min, 0) - COALESCE(pl.mins, 0))), 0)::int,
		       COUNT(*) FILTER (WHERE r.estimacion_min IS NULL)::int
		FROM relevantes r
		LEFT JOIN planificados pl ON pl.tarea_id = r.id`, userID, hoy, limite14).
		Scan(&out.Capacidad14d.MinutosEstimadosPendientes, &out.Capacidad14d.TareasSinEstimacion); err != nil {
		return nil, err
	}

	// 6. Calibración de estimaciones: tareas terminadas en el período con estimación y tiempo real
	calRows, err := r.db.Query(ctx, `
		SELECT t.id, t.nombre, t.proyecto_id, COALESCE(p.nombre, ''), t.estimacion_min, t.tiempo_real_min
		FROM tareas_proyectos t
		JOIN proyectos p ON p.id = t.proyecto_id AND p.user_id = t.user_id
		WHERE t.user_id = $1 AND t.eliminado = false AND p.eliminado = false
		  AND t.estimacion_min IS NOT NULL
		  AND t.tiempo_real_min IS NOT NULL
		  AND t.fecha_terminado IS NOT NULL
		  AND t.fecha_terminado >= $2 AND t.fecha_terminado < $3
		ORDER BY t.fecha_terminado DESC, t.id DESC`, userID, inicioTS, finTS)
	if err != nil {
		return nil, err
	}
	defer calRows.Close()

	for calRows.Next() {
		var tc models.TareaCalibracion
		if err := calRows.Scan(&tc.ID, &tc.Nombre, &tc.ProyectoID, &tc.ProyectoNombre, &tc.EstimacionMin, &tc.TiempoRealMin); err != nil {
			return nil, err
		}
		tc.DesviacionMin = tc.TiempoRealMin - tc.EstimacionMin
		out.Calibracion.TareasComparables++
		out.Calibracion.MinutosEstimados += tc.EstimacionMin
		out.Calibracion.MinutosReales += tc.TiempoRealMin
		switch {
		case tc.DesviacionMin > 0:
			out.Calibracion.Subestimadas++
		case tc.DesviacionMin < 0:
			out.Calibracion.Sobreestimadas++
		default:
			out.Calibracion.Exactas++
		}
		if len(out.Calibracion.Recientes) < 6 {
			out.Calibracion.Recientes = append(out.Calibracion.Recientes, tc)
		}
	}
	if err := calRows.Err(); err != nil {
		return nil, err
	}
	out.Calibracion.DesviacionMin = out.Calibracion.MinutosReales - out.Calibracion.MinutosEstimados
	if out.Calibracion.MinutosEstimados > 0 {
		ratio := math.Round(float64(out.Calibracion.MinutosReales)/float64(out.Calibracion.MinutosEstimados)*1000) / 10
		out.Calibracion.RatioPct = &ratio
	}

	return out, nil
}

func (r *AnaliticasRepository) analiticasLogs(ctx context.Context, userID int, inicioTS, finTS time.Time, buckets []bucketRango) (*models.AnaliticasLogsMemoria, error) {
	out := &models.AnaliticasLogsMemoria{
		Serie:     make([]models.PuntoSerieLogs, len(buckets)),
		Recientes: []models.LogActividadReciente{},
	}
	for i, b := range buckets {
		out.Serie[i] = models.PuntoSerieLogs{
			Etiqueta: b.etiqueta,
			Desde:    b.desdeStr,
			Hasta:    b.hastaStr,
		}
	}

	// Eventos reales sobre project_logs (captura cada creación y cada actualización de memoria del agente)
	rows, err := r.db.Query(ctx, `
		SELECT e.ocurrido_en,
		       COALESCE(l.gestionado, e.origen = 'memory') AS es_agente,
		       COALESCE(e.proyecto_id, l.proyecto_id, 0) AS proyecto_id
		FROM eventos e
		LEFT JOIN project_logs l ON l.id = e.entidad_id AND l.user_id = e.user_id
		WHERE e.user_id = $1
		  AND e.entidad = 'log'
		  AND e.accion IN ('creado', 'modificado')
		  AND e.ocurrido_en >= $2 AND e.ocurrido_en < $3
		ORDER BY e.ocurrido_en ASC`, userID, inicioTS, finTS)
	if err != nil {
		log.Printf("[REPO:Analiticas.logs] Error en SQL: %v | user_id=%d", err, userID)
		return nil, err
	}
	defer rows.Close()

	proyectosSet := map[int]struct{}{}
	for rows.Next() {
		var ts time.Time
		var esAgente bool
		var pid int
		if err := rows.Scan(&ts, &esAgente, &pid); err != nil {
			return nil, err
		}
		out.TotalMovimientos++
		if esAgente {
			out.MovimientosAgente++
		} else {
			out.MovimientosManuales++
		}
		if pid > 0 {
			proyectosSet[pid] = struct{}{}
		}
		for i, b := range buckets {
			if !ts.Before(b.inicio) && ts.Before(b.fin) {
				if esAgente {
					out.Serie[i].Agente++
				} else {
					out.Serie[i].Manual++
				}
				break
			}
		}
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	out.ProyectosConMovimiento = len(proyectosSet)

	// Últimos 8 logs tocados en el periodo
	recRows, err := r.db.Query(ctx, `
		SELECT l.id, l.proyecto_id, p.nombre, COALESCE(NULLIF(trim(l.titulo), ''), 'Sin título'),
		       l.gestionado, COALESCE(l.fecha_actualizacion, l.fecha_creacion) AS ts
		FROM project_logs l
		JOIN proyectos p ON p.id = l.proyecto_id AND p.user_id = l.user_id
		WHERE l.user_id = $1 AND l.eliminado = false AND p.eliminado = false
		  AND COALESCE(l.fecha_actualizacion, l.fecha_creacion) >= $2
		  AND COALESCE(l.fecha_actualizacion, l.fecha_creacion) < $3
		ORDER BY ts DESC, l.id DESC
		LIMIT 8`, userID, inicioTS, finTS)
	if err != nil {
		log.Printf("[REPO:Analiticas.logsRecientes] Error en SQL: %v | user_id=%d", err, userID)
		return nil, err
	}
	defer recRows.Close()
	for recRows.Next() {
		var item models.LogActividadReciente
		if err := recRows.Scan(&item.ID, &item.ProyectoID, &item.ProyectoNombre, &item.Titulo, &item.Gestionado, &item.FechaActualizacion); err != nil {
			return nil, err
		}
		out.Recientes = append(out.Recientes, item)
	}
	if err := recRows.Err(); err != nil {
		return nil, err
	}

	return out, nil
}

func (r *AnaliticasRepository) esfuerzoProyectos(ctx context.Context, userID int, d0, d1, inicioTS, finTS, ahora time.Time) ([]models.EsfuerzoProyectoAnalitica, error) {
	rows, err := r.db.Query(ctx, `
		WITH tareas_base AS (
			SELECT t.id,
			       t.proyecto_id,
			       t.estado,
			       t.fecha_terminado,
			       t.fecha_actualizacion,
			       t.estimacion_min,
			       t.tiempo_real_min,
			       EXISTS (
			           SELECT 1
			           FROM tareas_proyectos sub
			           WHERE sub.user_id = t.user_id
			             AND sub.tarea_padre_id = t.id
			             AND sub.eliminado = false
			             AND sub.estimacion_min IS NOT NULL
			       ) AS tiene_sub_con_est,
			       EXISTS (
			           SELECT 1
			           FROM tareas_proyectos sub
			           WHERE sub.user_id = t.user_id
			             AND sub.tarea_padre_id = t.id
			             AND sub.eliminado = false
			             AND sub.tiempo_real_min IS NOT NULL
			       ) AS tiene_sub_con_real
			FROM tareas_proyectos t
			WHERE t.user_id = $1 AND t.eliminado = false
		),
		tareas_agg AS (
			SELECT proyecto_id,
			       COUNT(*) FILTER (WHERE COALESCE(estado, '') NOT IN ('Terminado', 'Completado'))::int AS abiertas,
			       COUNT(*) FILTER (WHERE fecha_terminado >= $2 AND fecha_terminado < $3)::int AS terminadas_periodo,
			       COALESCE(SUM(estimacion_min) FILTER (WHERE fecha_terminado >= $2 AND fecha_terminado < $3 AND NOT tiene_sub_con_est), 0)::int AS minutos_estimados_periodo,
			       COALESCE(SUM(tiempo_real_min) FILTER (WHERE fecha_terminado >= $2 AND fecha_terminado < $3 AND NOT tiene_sub_con_real), 0)::int AS minutos_reales_periodo,
			       MAX(fecha_actualizacion) AS ultima_tarea
			FROM tareas_base
			GROUP BY proyecto_id
		),
		bloques_agg AS (
			SELECT t.proyecto_id,
			       COALESCE(SUM(extract(epoch FROM (b.hora_fin - b.hora_inicio)) / 60)::int, 0) AS mins_periodo
			FROM calendario_bloques b
			JOIN tareas_proyectos t ON t.id = b.tarea_id AND t.user_id = b.user_id AND t.eliminado = false
			WHERE b.user_id = $1 AND b.fecha BETWEEN $4::date AND $5::date
			GROUP BY t.proyecto_id
		),
		logs_agg AS (
			SELECT COALESCE(e.proyecto_id, l.proyecto_id) AS proyecto_id,
			       COUNT(*) FILTER (WHERE COALESCE(l.gestionado, e.origen = 'memory'))::int AS logs_agente,
			       COUNT(*) FILTER (WHERE NOT COALESCE(l.gestionado, e.origen = 'memory'))::int AS logs_manuales,
			       MAX(e.ocurrido_en) AS ultimo_log
			FROM eventos e
			LEFT JOIN project_logs l ON l.id = e.entidad_id AND l.user_id = e.user_id
			WHERE e.user_id = $1 AND e.entidad = 'log' AND e.accion IN ('creado', 'modificado')
			  AND e.ocurrido_en >= $2 AND e.ocurrido_en < $3
			GROUP BY COALESCE(e.proyecto_id, l.proyecto_id)
		)
		SELECT p.id, p.nombre, p.estado, p.prioridad,
		       COALESCE(ta.abiertas, 0),
		       COALESCE(ta.terminadas_periodo, 0),
		       COALESCE(ta.minutos_estimados_periodo, 0),
		       COALESCE(ta.minutos_reales_periodo, 0),
		       COALESCE(ba.mins_periodo, 0),
		       COALESCE(la.logs_agente, 0),
		       COALESCE(la.logs_manuales, 0),
		       GREATEST(p.fecha_actualizacion, ta.ultima_tarea, la.ultimo_log) AS ultima_actividad
		FROM proyectos p
		LEFT JOIN tareas_agg ta ON ta.proyecto_id = p.id
		LEFT JOIN bloques_agg ba ON ba.proyecto_id = p.id
		LEFT JOIN logs_agg la ON la.proyecto_id = p.id
		WHERE p.user_id = $1 AND p.eliminado = false
		  AND (
		      p.estado NOT IN ('Idea', 'Pausado', 'Mantenimiento', 'Legacy', 'Completado', 'Cancelado')
		      OR COALESCE(ta.terminadas_periodo, 0) > 0
		      OR COALESCE(ba.mins_periodo, 0) > 0
		      OR COALESCE(la.logs_agente, 0) > 0
		      OR COALESCE(la.logs_manuales, 0) > 0
		  )`, userID, inicioTS, finTS, d0, d1)
	if err != nil {
		log.Printf("[REPO:Analiticas.proyectos] Error en SQL: %v | user_id=%d", err, userID)
		return nil, err
	}
	defer rows.Close()

	hace7d := ahora.AddDate(0, 0, -7)
	out := []models.EsfuerzoProyectoAnalitica{}
	for rows.Next() {
		var item models.EsfuerzoProyectoAnalitica
		if err := rows.Scan(
			&item.ProyectoID, &item.Nombre, &item.Estado, &item.Prioridad,
			&item.TareasAbiertas, &item.TareasTerminadasPeriodo,
			&item.MinutosEstimadosPeriodo, &item.MinutosRealesPeriodo,
			&item.MinutosBloquesPeriodo,
			&item.LogsAgentePeriodo, &item.LogsManualesPeriodo, &item.UltimaActividad,
		); err != nil {
			return nil, err
		}
		esActivo := !models.IsProjectEstadoQuieto(item.Estado)
		esAlta := strings.EqualFold(item.Prioridad, "Alta")
		sinMovimiento := item.TareasTerminadasPeriodo == 0 && item.MinutosBloquesPeriodo == 0 && item.LogsAgentePeriodo == 0 && item.LogsManualesPeriodo == 0
		inactivo7d := item.UltimaActividad == nil || item.UltimaActividad.Before(hace7d)
		item.Desalineado = esActivo && esAlta && sinMovimiento && inactivo7d
		out = append(out, item)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	// Ordenar: primero por actividad total en el periodo (logs + tareas + bloques), luego desalineados, luego nombre.
	sort.Slice(out, func(i, j int) bool {
		scoreI := out[i].LogsAgentePeriodo*3 + out[i].LogsManualesPeriodo*2 + out[i].TareasTerminadasPeriodo*4 + out[i].MinutosBloquesPeriodo/15
		scoreJ := out[j].LogsAgentePeriodo*3 + out[j].LogsManualesPeriodo*2 + out[j].TareasTerminadasPeriodo*4 + out[j].MinutosBloquesPeriodo/15
		if scoreI != scoreJ {
			return scoreI > scoreJ
		}
		if out[i].Desalineado != out[j].Desalineado {
			return out[i].Desalineado
		}
		return strings.ToLower(out[i].Nombre) < strings.ToLower(out[j].Nombre)
	})

	return out, nil
}

func (r *AnaliticasRepository) analiticasFinanzas(ctx context.Context, userID, anio, mes int, loc *time.Location) (*models.AnaliticasFinanzas, error) {
	out := &models.AnaliticasFinanzas{
		Anio:          anio,
		Mes:           mes,
		MesesEtiqueta: fmt.Sprintf("%s %d", mesesCortos[mes], anio),
		Evolucion6m:   make([]models.FinanzasMesAnalitica, 0, 6),
		PorGrupo:      []models.FinanzasDesgloseItem{},
		PorBanco:      []models.FinanzasDesgloseItem{},
	}

	// 1. Resumen del presupuesto mensual seleccionado (un único mes: nunca suma dos meses por cruce de calendario)
	var totalIng, totalEgr, egrComp, egrPend, itemsTotal int
	if err := r.db.QueryRow(ctx, `
		SELECT COALESCE(SUM(CASE WHEN tipo = 'ingreso' THEN monto ELSE 0 END), 0)::int,
		       COALESCE(SUM(CASE WHEN tipo = 'egreso' THEN monto ELSE 0 END), 0)::int,
		       COALESCE(SUM(CASE WHEN tipo = 'egreso' AND estado = 'completado' THEN monto ELSE 0 END), 0)::int,
		       COALESCE(SUM(CASE WHEN tipo = 'egreso' AND estado <> 'completado' THEN monto ELSE 0 END), 0)::int,
		       COUNT(*)::int
		FROM finanzas_plantilla
		WHERE user_id = $1 AND eliminado = false
		  AND anio = $2 AND mes = $3`, userID, anio, mes).
		Scan(&totalIng, &totalEgr, &egrComp, &egrPend, &itemsTotal); err != nil {
		log.Printf("[REPO:Analiticas.finanzasResumen] Error en SQL: %v | user_id=%d", err, userID)
		return nil, err
	}
	balance := totalIng - totalEgr
	var tasaAhorro *float64
	if totalIng > 0 {
		pct := math.Round((float64(balance)/float64(totalIng))*1000) / 10
		tasaAhorro = &pct
	}
	out.PeriodoTotal = models.FinanzasResumenAnalitica{
		TotalIngresos:      totalIng,
		TotalEgresos:       totalEgr,
		Balance:            balance,
		TasaAhorroPct:      tasaAhorro,
		EgresosCompletados: egrComp,
		EgresosPendientes:  egrPend,
		ItemsTotal:         itemsTotal,
	}

	// 2. Evolución 6 meses terminando en el mes seleccionado
	mesBase := time.Date(anio, time.Month(mes), 1, 0, 0, 0, 0, loc)
	mesInicio6 := mesBase.AddDate(0, -5, 0)
	ym6Ini := mesInicio6.Year()*100 + int(mesInicio6.Month())
	ym6Fin := mesBase.Year()*100 + int(mesBase.Month())

	evRows, err := r.db.Query(ctx, `
		SELECT anio, mes,
		       COALESCE(SUM(CASE WHEN tipo = 'ingreso' THEN monto ELSE 0 END), 0)::int,
		       COALESCE(SUM(CASE WHEN tipo = 'egreso' THEN monto ELSE 0 END), 0)::int,
		       COALESCE(SUM(CASE WHEN tipo = 'egreso' AND estado = 'completado' THEN monto ELSE 0 END), 0)::int,
		       COALESCE(SUM(CASE WHEN tipo = 'egreso' AND estado <> 'completado' THEN monto ELSE 0 END), 0)::int
		FROM finanzas_plantilla
		WHERE user_id = $1 AND eliminado = false
		  AND (anio * 100 + mes) BETWEEN $2 AND $3
		GROUP BY anio, mes`, userID, ym6Ini, ym6Fin)
	if err != nil {
		log.Printf("[REPO:Analiticas.finanzas6m] Error en SQL: %v | user_id=%d", err, userID)
		return nil, err
	}
	defer evRows.Close()

	porYM := map[int]models.FinanzasMesAnalitica{}
	for evRows.Next() {
		var m models.FinanzasMesAnalitica
		if err := evRows.Scan(&m.Anio, &m.Mes, &m.Ingresos, &m.Egresos, &m.EgresosCompletados, &m.EgresosPendientes); err != nil {
			return nil, err
		}
		m.Balance = m.Ingresos - m.Egresos
		porYM[m.Anio*100+m.Mes] = m
	}
	if err := evRows.Err(); err != nil {
		return nil, err
	}
	for i := 0; i < 6; i++ {
		cur := mesInicio6.AddDate(0, i, 0)
		ym := cur.Year()*100 + int(cur.Month())
		m, ok := porYM[ym]
		if !ok {
			m = models.FinanzasMesAnalitica{Anio: cur.Year(), Mes: int(cur.Month())}
		}
		m.Etiqueta = fmt.Sprintf("%s %02d", mesesCortos[cur.Month()], cur.Year()%100)
		out.Evolucion6m = append(out.Evolucion6m, m)
	}

	// 3. Desglose de egresos por grupo/categoría (del mes seleccionado)
	grpRows, err := r.db.Query(ctx, `
		SELECT fp.grupo_item_id, COALESCE(g.nombre, 'Sin categoría'),
		       COALESCE(SUM(fp.monto), 0)::int AS monto, COUNT(*)::int AS items
		FROM finanzas_plantilla fp
		LEFT JOIN grupo_item_finanzas g ON g.id = fp.grupo_item_id AND g.user_id = fp.user_id
		WHERE fp.user_id = $1 AND fp.eliminado = false AND fp.tipo = 'egreso'
		  AND fp.anio = $2 AND fp.mes = $3
		GROUP BY fp.grupo_item_id, g.nombre
		ORDER BY monto DESC, COALESCE(g.nombre, 'Sin categoría') ASC`, userID, anio, mes)
	if err != nil {
		log.Printf("[REPO:Analiticas.finanzasGrupo] Error en SQL: %v | user_id=%d", err, userID)
		return nil, err
	}
	defer grpRows.Close()
	for grpRows.Next() {
		var it models.FinanzasDesgloseItem
		if err := grpRows.Scan(&it.ID, &it.Nombre, &it.Monto, &it.Items); err != nil {
			return nil, err
		}
		if totalEgr > 0 {
			it.Porcentaje = math.Round((float64(it.Monto)/float64(totalEgr))*1000) / 10
		}
		out.PorGrupo = append(out.PorGrupo, it)
	}
	if err := grpRows.Err(); err != nil {
		return nil, err
	}

	// 4. Desglose de egresos por banco / medio de pago (del mes seleccionado)
	bcoRows, err := r.db.Query(ctx, `
		SELECT fp.banco_id, COALESCE(b.nombre, 'Sin medio de pago'), COALESCE(b.tipo, ''),
		       COALESCE(SUM(fp.monto), 0)::int AS monto, COUNT(*)::int AS items
		FROM finanzas_plantilla fp
		LEFT JOIN banco b ON b.id = fp.banco_id AND b.user_id = fp.user_id
		WHERE fp.user_id = $1 AND fp.eliminado = false AND fp.tipo = 'egreso'
		  AND fp.anio = $2 AND fp.mes = $3
		GROUP BY fp.banco_id, b.nombre, b.tipo
		ORDER BY monto DESC, COALESCE(b.nombre, 'Sin medio de pago') ASC`, userID, anio, mes)
	if err != nil {
		log.Printf("[REPO:Analiticas.finanzasBanco] Error en SQL: %v | user_id=%d", err, userID)
		return nil, err
	}
	defer bcoRows.Close()
	for bcoRows.Next() {
		var it models.FinanzasDesgloseItem
		if err := bcoRows.Scan(&it.ID, &it.Nombre, &it.Tipo, &it.Monto, &it.Items); err != nil {
			return nil, err
		}
		if totalEgr > 0 {
			it.Porcentaje = math.Round((float64(it.Monto)/float64(totalEgr))*1000) / 10
		}
		out.PorBanco = append(out.PorBanco, it)
	}
	if err := bcoRows.Err(); err != nil {
		return nil, err
	}

	return out, nil
}

func ventanaRentabilidad(periodo string, anio, mes int, loc *time.Location) (historico bool, inicioTS, finTS time.Time, ymIni, ymFin int, etiqueta string) {
	mesBase := time.Date(anio, time.Month(mes), 1, 0, 0, 0, 0, loc)
	switch periodo {
	case "historico":
		return true, time.Time{}, time.Time{}, 0, 0, "Histórico completo"
	case "anio":
		ini := time.Date(anio, time.January, 1, 0, 0, 0, 0, loc)
		fin := time.Date(anio+1, time.January, 1, 0, 0, 0, 0, loc)
		return false, ini, fin, anio*100 + 1, anio*100 + 12, fmt.Sprintf("Año %d", anio)
	case "3m":
		ini := mesBase.AddDate(0, -2, 0)
		fin := mesBase.AddDate(0, 1, 0)
		return false, ini, fin, ini.Year()*100 + int(ini.Month()), anio*100 + mes, etiquetaRangoMeses(ini, mesBase)
	case "6m":
		ini := mesBase.AddDate(0, -5, 0)
		fin := mesBase.AddDate(0, 1, 0)
		return false, ini, fin, ini.Year()*100 + int(ini.Month()), anio*100 + mes, etiquetaRangoMeses(ini, mesBase)
	default: // "mes"
		fin := mesBase.AddDate(0, 1, 0)
		return false, mesBase, fin, anio*100 + mes, anio*100 + mes, fmt.Sprintf("%s %d", mesesCortos[mes], anio)
	}
}

func etiquetaRangoMeses(ini, fin time.Time) string {
	if ini.Year() == fin.Year() {
		return fmt.Sprintf("%s – %s %d", mesesCortos[ini.Month()], mesesCortos[fin.Month()], fin.Year())
	}
	return fmt.Sprintf("%s %d – %s %d", mesesCortos[ini.Month()], ini.Year(), mesesCortos[fin.Month()], fin.Year())
}

func tarifaPorHora(revenue, minutos int) *int {
	if minutos <= 0 {
		return nil
	}
	v := int(math.Round(float64(revenue) / (float64(minutos) / 60.0)))
	return &v
}

func ratioEstimadoReal(estMin, realMin int) *float64 {
	if estMin <= 0 || realMin <= 0 {
		return nil
	}
	v := math.Round(float64(estMin)/float64(realMin)*100) / 100
	return &v
}

// Rentabilidad cruza tiempo estimado (estimacion_min) de tareas terminadas con ingresos
// (finanzas_plantilla) consolidados por proyecto padre.
func (r *AnaliticasRepository) Rentabilidad(ctx context.Context, userID int, periodo string, anio, mes int, soloCobrados bool, ahora time.Time) (*models.RentabilidadResumen, error) {
	loc := ahora.Location()
	historico, inicioTS, finTS, ymIni, ymFin, etiqueta := ventanaRentabilidad(periodo, anio, mes, loc)

	out := &models.RentabilidadResumen{
		Periodo:      periodo,
		Anio:         anio,
		Mes:          mes,
		Etiqueta:     etiqueta,
		SoloCobrados: soloCobrados,
		ConRevenue:   []models.RentabilidadProyecto{},
		SinRevenue:   []models.RentabilidadProyecto{},
	}

	// 1. Ingresos sin proyecto asignado (para cuadrar con /finanzas) y egresos presupuestados del período
	// (todos los estados, reflejando el costo de vida presupuestado en la ventana).
	if err := r.db.QueryRow(ctx, `
		SELECT COALESCE(SUM(CASE WHEN tipo = 'ingreso' AND proyecto_id IS NULL AND (NOT $5::boolean OR estado = 'completado') THEN monto ELSE 0 END), 0)::int,
		       COALESCE(SUM(CASE WHEN tipo = 'egreso' THEN monto ELSE 0 END), 0)::int
		FROM finanzas_plantilla
		WHERE user_id = $1
		  AND eliminado = false
		  AND ($2::boolean OR (anio * 100 + mes) BETWEEN $3 AND $4)
	`, userID, historico, ymIni, ymFin, soloCobrados).Scan(&out.RevenueSinProyecto, &out.EgresosPeriodo); err != nil {
		log.Printf("[REPO:Analiticas.Rentabilidad.plantillaResumen] Error en SQL: %v | user_id=%d", err, userID)
		return nil, err
	}

	// 2. Consolidado por proyecto padre: rollup multinivel de subproyectos, anti-doble conteo
	// de estimacion_min en tareas padre + subtareas, e ingresos vinculados.
	rows, err := r.db.Query(ctx, `
		WITH RECURSIVE proyecto_raiz AS (
			SELECT p.id,
			       p.id AS raiz_id,
			       p.nombre AS raiz_nombre,
			       p.estado AS raiz_estado,
			       NOT p.eliminado AS cadena_activa,
			       ARRAY[p.id] AS path
			FROM proyectos p
			WHERE p.user_id = $1 AND p.proyecto_padre_id IS NULL
			UNION ALL
			SELECT h.id,
			       pr.raiz_id,
			       pr.raiz_nombre,
			       pr.raiz_estado,
			       pr.cadena_activa AND NOT h.eliminado AS cadena_activa,
			       pr.path || h.id
			FROM proyectos h
			JOIN proyecto_raiz pr ON h.proyecto_padre_id = pr.id
			WHERE h.user_id = $1 AND NOT (h.id = ANY(pr.path))
		),
		tareas_periodo AS (
			SELECT t.id,
			       pr.raiz_id,
			       t.estimacion_min,
			       t.tiempo_real_min,
			       EXISTS (
			           SELECT 1
			           FROM tareas_proyectos sub
			           WHERE sub.user_id = t.user_id
			             AND sub.tarea_padre_id = t.id
			             AND sub.eliminado = false
			             AND sub.estimacion_min IS NOT NULL
			       ) AS tiene_sub_con_est,
			       EXISTS (
			           SELECT 1
			           FROM tareas_proyectos pad
			           WHERE pad.user_id = t.user_id
			             AND pad.id = t.tarea_padre_id
			             AND pad.eliminado = false
			             AND pad.estimacion_min IS NOT NULL
			       ) AS padre_tiene_est,
			       EXISTS (
			           SELECT 1
			           FROM tareas_proyectos sub
			           WHERE sub.user_id = t.user_id
			             AND sub.tarea_padre_id = t.id
			             AND sub.eliminado = false
			             AND sub.tiempo_real_min IS NOT NULL
			       ) AS tiene_sub_con_real
			FROM tareas_proyectos t
			JOIN proyecto_raiz pr ON pr.id = t.proyecto_id AND pr.cadena_activa = true
			WHERE t.user_id = $1
			  AND t.eliminado = false
			  AND t.fecha_terminado IS NOT NULL
			  AND ($2::boolean OR (t.fecha_terminado >= $3 AND t.fecha_terminado < $4))
		),
		tareas_agg AS (
			SELECT raiz_id,
			       COALESCE(SUM(CASE WHEN NOT tiene_sub_con_est THEN COALESCE(estimacion_min, 0) ELSE 0 END), 0)::int AS minutos_estimados,
			       COALESCE(SUM(CASE WHEN NOT tiene_sub_con_real THEN COALESCE(tiempo_real_min, 0) ELSE 0 END), 0)::int AS minutos_reales,
			       COUNT(*) FILTER (WHERE NOT tiene_sub_con_est AND NOT (estimacion_min IS NULL AND padre_tiene_est))::int AS tareas_terminadas,
			       COUNT(*) FILTER (WHERE NOT tiene_sub_con_est AND estimacion_min IS NOT NULL)::int AS tareas_con_estimacion,
			       COUNT(*) FILTER (WHERE NOT tiene_sub_con_est AND estimacion_min IS NULL AND NOT padre_tiene_est)::int AS tareas_sin_estimacion,
			       COUNT(*) FILTER (WHERE NOT tiene_sub_con_real AND tiempo_real_min IS NOT NULL)::int AS tareas_con_tiempo_real,
			       COALESCE(SUM(CASE WHEN NOT tiene_sub_con_est AND NOT tiene_sub_con_real AND estimacion_min IS NOT NULL AND tiempo_real_min IS NOT NULL AND tiempo_real_min > 0 THEN estimacion_min ELSE 0 END), 0)::int AS comp_est_min,
			       COALESCE(SUM(CASE WHEN NOT tiene_sub_con_est AND NOT tiene_sub_con_real AND estimacion_min IS NOT NULL AND tiempo_real_min IS NOT NULL AND tiempo_real_min > 0 THEN tiempo_real_min ELSE 0 END), 0)::int AS comp_real_min
			FROM tareas_periodo
			GROUP BY raiz_id
		),
		ingresos_agg AS (
			SELECT pr.raiz_id,
			       COALESCE(SUM(fp.monto), 0)::int AS revenue,
			       COUNT(*)::int AS ingresos_count
			FROM finanzas_plantilla fp
			JOIN proyecto_raiz pr ON pr.id = fp.proyecto_id
			WHERE fp.user_id = $1
			  AND fp.eliminado = false
			  AND fp.tipo = 'ingreso'
			  AND fp.proyecto_id IS NOT NULL
			  AND ($2::boolean OR (fp.anio * 100 + fp.mes) BETWEEN $5 AND $6)
			  AND (NOT $7::boolean OR fp.estado = 'completado')
			GROUP BY pr.raiz_id
		),
		logs_agente_agg AS (
			SELECT pr.raiz_id,
			       COUNT(*)::int AS movimientos_agente
			FROM eventos e
			LEFT JOIN project_logs l ON l.id = e.entidad_id AND l.user_id = e.user_id
			JOIN proyecto_raiz pr ON pr.id = COALESCE(e.proyecto_id, l.proyecto_id)
			WHERE e.user_id = $1
			  AND e.entidad = 'log'
			  AND e.accion IN ('creado', 'modificado')
			  AND COALESCE(l.gestionado, e.origen = 'memory') = true
			  AND ($2::boolean OR (e.ocurrido_en >= $3 AND e.ocurrido_en < $4))
			GROUP BY pr.raiz_id
		)
		SELECT p.id,
		       p.nombre,
		       p.estado,
		       COALESCE(ia.revenue, 0)::int AS revenue,
		       COALESCE(ia.ingresos_count, 0)::int AS ingresos_count,
		       COALESCE(ta.minutos_estimados, 0)::int AS minutos_estimados,
		       COALESCE(ta.minutos_reales, 0)::int AS minutos_reales,
		       COALESCE(ta.tareas_terminadas, 0)::int AS tareas_terminadas,
		       COALESCE(ta.tareas_con_estimacion, 0)::int AS tareas_con_estimacion,
		       COALESCE(ta.tareas_sin_estimacion, 0)::int AS tareas_sin_estimacion,
		       COALESCE(ta.tareas_con_tiempo_real, 0)::int AS tareas_con_tiempo_real,
		       COALESCE(ta.comp_est_min, 0)::int AS comp_est_min,
		       COALESCE(ta.comp_real_min, 0)::int AS comp_real_min,
		       COALESCE(la.movimientos_agente, 0)::int AS movimientos_agente
		FROM proyectos p
		LEFT JOIN tareas_agg ta ON ta.raiz_id = p.id
		LEFT JOIN ingresos_agg ia ON ia.raiz_id = p.id
		LEFT JOIN logs_agente_agg la ON la.raiz_id = p.id
		WHERE p.user_id = $1
		  AND p.proyecto_padre_id IS NULL
		  AND (
		      COALESCE(ia.revenue, 0) > 0
		      OR (p.eliminado = false AND (COALESCE(ta.minutos_estimados, 0) > 0 OR COALESCE(ta.minutos_reales, 0) > 0 OR COALESCE(ta.tareas_terminadas, 0) > 0))
		  )
	`, userID, historico, inicioTS, finTS, ymIni, ymFin, soloCobrados)
	if err != nil {
		log.Printf("[REPO:Analiticas.Rentabilidad] Error en SQL: %v | user_id=%d", err, userID)
		return nil, err
	}
	defer rows.Close()

	var minutosRealesSinRevenue, totalCompEst, totalCompReal, compEstConRev, compRealConRev int
	for rows.Next() {
		var item models.RentabilidadProyecto
		var compEst, compReal int
		if err := rows.Scan(
			&item.ProyectoID, &item.Nombre, &item.Estado,
			&item.Revenue, &item.IngresosCount,
			&item.MinutosEstimados, &item.MinutosReales,
			&item.TareasTerminadas, &item.TareasConEstimacion, &item.TareasSinEstimacion, &item.TareasConTiempoReal,
			&compEst, &compReal, &item.MovimientosAgente,
		); err != nil {
			return nil, err
		}
		item.RatioEstimadoReal = ratioEstimadoReal(compEst, compReal)
		totalCompEst += compEst
		totalCompReal += compReal
		if item.Revenue > 0 {
			item.TarifaHora = tarifaPorHora(item.Revenue, item.MinutosEstimados)
			item.TarifaHoraReal = tarifaPorHora(item.Revenue, item.MinutosReales)
			out.RevenueAtribuido += item.Revenue
			out.MinutosConRevenue += item.MinutosEstimados
			out.MinutosRealesConRevenue += item.MinutosReales
			compEstConRev += compEst
			compRealConRev += compReal
			out.ConRevenue = append(out.ConRevenue, item)
		} else {
			out.MinutosSinRevenue += item.MinutosEstimados
			minutosRealesSinRevenue += item.MinutosReales
			out.SinRevenue = append(out.SinRevenue, item)
		}
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	out.RevenueTotal = out.RevenueAtribuido + out.RevenueSinProyecto
	out.MinutosTotales = out.MinutosConRevenue + out.MinutosSinRevenue
	out.MinutosRealesTotales = out.MinutosRealesConRevenue + minutosRealesSinRevenue

	if out.MinutosTotales > 0 {
		pctCon := math.Round(float64(out.MinutosConRevenue)/float64(out.MinutosTotales)*1000) / 10
		pctSin := math.Round((100.0-pctCon)*10) / 10
		out.PctTiempoConRevenue = &pctCon
		out.PctTiempoSinRevenue = &pctSin
	}

	out.TarifaHoraFacturable = tarifaPorHora(out.RevenueAtribuido, out.MinutosConRevenue)
	out.TarifaHoraGlobal = tarifaPorHora(out.RevenueTotal, out.MinutosTotales)
	out.TarifaHoraFacturableReal = tarifaPorHora(out.RevenueAtribuido, out.MinutosRealesConRevenue)
	out.TarifaHoraGlobalReal = tarifaPorHora(out.RevenueTotal, out.MinutosRealesTotales)
	out.RatioEstimadoRealFacturable = ratioEstimadoReal(compEstConRev, compRealConRev)
	out.RatioEstimadoRealGlobal = ratioEstimadoReal(totalCompEst, totalCompReal)

	// 3. Capacidad vendible próximos 30 días reutilizando CalendarioRepository.Disponibilidad.
	// CalendarioRepository opera con fecha/hora de pared en UTC (sin zona horaria).
	const diasCapacidad = 30
	ahoraCal := time.Date(ahora.Year(), ahora.Month(), ahora.Day(), ahora.Hour(), ahora.Minute(), 0, 0, time.UTC)
	hoyCal := calendario.Dia(ahoraCal)
	hasta30 := hoyCal.AddDate(0, 0, diasCapacidad-1)
	disp, err := r.cal.Disponibilidad(ctx, userID, hoyCal, hasta30, ahoraCal, nil, nil)
	if err != nil {
		log.Printf("[REPO:Analiticas.Rentabilidad.capacidad] Error en Disponibilidad: %v | user_id=%d", err, userID)
		return nil, err
	}
	tieneHorarioBase := len(disp.HorarioBase) > 0
	pctReserva := 0.0
	if out.PctTiempoSinRevenue != nil {
		pctReserva = *out.PctTiempoSinRevenue
	}
	minutosVendibles := int(math.Round(float64(disp.MinutosLibres) * (1.0 - pctReserva/100.0)))
	if minutosVendibles < 0 {
		minutosVendibles = 0
	}
	capVend := models.CapacidadVendibleAnalitica{
		Dias:                     diasCapacidad,
		TieneHorarioBase:         tieneHorarioBase,
		MinutosLibres30d:         disp.MinutosLibres,
		PctReservaInternos:       pctReserva,
		MinutosVendiblesNetos30d: minutosVendibles,
	}
	if tieneHorarioBase && out.TarifaHoraFacturable != nil && *out.TarifaHoraFacturable > 0 {
		bruto := int(math.Round((float64(disp.MinutosLibres) / 60.0) * float64(*out.TarifaHoraFacturable)))
		neto := int(math.Round((float64(minutosVendibles) / 60.0) * float64(*out.TarifaHoraFacturable)))
		capVend.RevenuePotencialBruto = &bruto
		capVend.RevenuePotencialNeto = &neto
	}
	out.CapacidadVendible = capVend
	if out.TarifaHoraFacturable != nil && *out.TarifaHoraFacturable > 0 {
		minEq := int(math.Round(float64(out.EgresosPeriodo) * 60.0 / float64(*out.TarifaHoraFacturable)))
		superavit := out.MinutosConRevenue - minEq
		out.MinutosEquilibrio = &minEq
		out.MinutosSuperavitEquilibrio = &superavit
	}
	if out.EgresosPeriodo > 0 {
		pctCob := math.Round(float64(out.RevenueTotal)/float64(out.EgresosPeriodo)*1000) / 10
		out.PctEquilibrioCubierto = &pctCob
	}

	for i := range out.ConRevenue {
		if out.RevenueAtribuido > 0 {
			pctR := math.Round(float64(out.ConRevenue[i].Revenue)/float64(out.RevenueAtribuido)*1000) / 10
			out.ConRevenue[i].PctRevenue = &pctR
		}
		if out.MinutosTotales > 0 {
			pctT := math.Round(float64(out.ConRevenue[i].MinutosEstimados)/float64(out.MinutosTotales)*1000) / 10
			out.ConRevenue[i].PctTiempo = &pctT
		}
	}
	for i := range out.SinRevenue {
		if out.MinutosTotales > 0 {
			pctT := math.Round(float64(out.SinRevenue[i].MinutosEstimados)/float64(out.MinutosTotales)*1000) / 10
			out.SinRevenue[i].PctTiempo = &pctT
		}
	}

	sort.Slice(out.ConRevenue, func(i, j int) bool {
		if out.ConRevenue[i].Revenue != out.ConRevenue[j].Revenue {
			return out.ConRevenue[i].Revenue > out.ConRevenue[j].Revenue
		}
		if out.ConRevenue[i].MinutosEstimados != out.ConRevenue[j].MinutosEstimados {
			return out.ConRevenue[i].MinutosEstimados > out.ConRevenue[j].MinutosEstimados
		}
		return strings.ToLower(out.ConRevenue[i].Nombre) < strings.ToLower(out.ConRevenue[j].Nombre)
	})
	sort.Slice(out.SinRevenue, func(i, j int) bool {
		if out.SinRevenue[i].MinutosEstimados != out.SinRevenue[j].MinutosEstimados {
			return out.SinRevenue[i].MinutosEstimados > out.SinRevenue[j].MinutosEstimados
		}
		if out.SinRevenue[i].TareasTerminadas != out.SinRevenue[j].TareasTerminadas {
			return out.SinRevenue[i].TareasTerminadas > out.SinRevenue[j].TareasTerminadas
		}
		return strings.ToLower(out.SinRevenue[i].Nombre) < strings.ToLower(out.SinRevenue[j].Nombre)
	})

	return out, nil
}
