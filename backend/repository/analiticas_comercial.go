package repository

import (
	"context"
	"fmt"
	"log"
	"math"
	"sort"
	"strings"
	"time"

	"cassandra/internal/crmcrypto"
	"cassandra/models"
)

type oppClienteAgg struct {
	ganadas       int
	perdidas      int
	pipelineMonto int
}

func (r *AnaliticasRepository) decryptCRMField(table, column string, userID int, val *string) (string, error) {
	if val == nil || *val == "" {
		return "", nil
	}
	if r.cipher == nil {
		return "", crmcrypto.ErrCipherNotConfigured
	}
	return r.cipher.Decrypt(crmcrypto.FieldContext(table, column, userID), *val)
}

func isOportunidadActivaEtapa(etapa string) bool {
	return etapa == "exploracion" || etapa == "propuesta_enviada" || etapa == "negociacion"
}

func isOportunidadCerradaEtapa(etapa string) bool {
	return etapa == "ganada" || etapa == "perdida" || etapa == "descartada"
}

func round1(v float64) float64 {
	return math.Round(v*10) / 10
}

// Comercial cruza oportunidades/contactos del CRM con proyectos, tareas y finanzas
// para responder qué canales funcionan, por qué se ganan/pierden propuestas, cuánto
// tarda el ciclo comercial, qué clientes son más rentables y dónde hay bloqueos externos.
func (r *AnaliticasRepository) Comercial(ctx context.Context, userID int, periodo string, anio, mes int, soloCobrados bool, ahora time.Time) (*models.ComercialResumen, error) {
	loc := ahora.Location()
	historico, inicioTS, finTS, ymIni, ymFin, etiqueta := ventanaRentabilidad(periodo, anio, mes, loc)
	inicioDia := time.Date(inicioTS.Year(), inicioTS.Month(), inicioTS.Day(), 0, 0, 0, 0, time.UTC)
	finDia := time.Date(finTS.Year(), finTS.Month(), finTS.Day(), 0, 0, 0, 0, time.UTC)

	out := &models.ComercialResumen{
		Periodo:      periodo,
		Anio:         anio,
		Mes:          mes,
		Etiqueta:     etiqueta,
		SoloCobrados: soloCobrados,
		Embudo: models.EmbudoComercialAnalitica{
			PorOrigen:             []models.OrigenComercialAnalitica{},
			MotivosPerdida:        []models.MotivoCierreAnalitica{},
			MotivosGanancia:       []models.MotivoCierreAnalitica{},
			AprendizajesRecientes: []models.AprendizajeCierreItem{},
		},
		Clientes: []models.RentabilidadClienteAnalitica{},
		FriccionTerceros: models.FriccionTercerosAnalitica{
			PorPersona: []models.FriccionPersonaItem{},
		},
	}

	// Reutilizar Rentabilidad para obtener capacidad vendible 30d y tarifa de referencia sin duplicar lógica.
	rent, err := r.Rentabilidad(ctx, userID, periodo, anio, mes, soloCobrados, ahora)
	if err != nil {
		return nil, err
	}

	// 1. Embudo, ciclos, canales, motivos y aprendizajes de oportunidades.
	oppPorCliente := map[int]*oppClienteAgg{}

	if err := r.cargarEmbudoComercial(ctx, userID, historico, inicioDia, finDia, ahora, &out.Embudo, oppPorCliente); err != nil {
		return nil, err
	}

	// 2. Pipeline vs. Capacidad vendible (30 días).
	pipeCap := models.PipelineCapacidadAnalitica{
		PipelineActivoMonto:  out.Embudo.PipelineActivoMonto,
		OportunidadesActivas: out.Embudo.ActivasTotal,
		CapacidadVendible:    rent.CapacidadVendible,
		TarifaHoraReferencia: rent.TarifaHoraFacturable,
	}
	if rent.CapacidadVendible.RevenuePotencialNeto != nil && *rent.CapacidadVendible.RevenuePotencialNeto > 0 {
		pct := round1(float64(pipeCap.PipelineActivoMonto) / float64(*rent.CapacidadVendible.RevenuePotencialNeto) * 100)
		pipeCap.CoberturaPipelinePct = &pct
		pipeCap.Sobrecapacidad = pipeCap.PipelineActivoMonto > *rent.CapacidadVendible.RevenuePotencialNeto
	}
	if rent.TarifaHoraFacturable != nil && *rent.TarifaHoraFacturable > 0 && pipeCap.PipelineActivoMonto > 0 {
		hrs := round1(float64(pipeCap.PipelineActivoMonto) / float64(*rent.TarifaHoraFacturable))
		pipeCap.HorasPipelineEstimadas = &hrs
	}
	out.PipelineCapacidad = pipeCap

	// 3. Fricción por terceros (tareas actualmente bloqueadas vinculadas a una persona externa).
	bloqueosPorPersona := map[int]int{}
	if err := r.cargarFriccionTerceros(ctx, userID, ahora, &out.FriccionTerceros, bloqueosPorPersona); err != nil {
		return nil, err
	}

	// 4. Rentabilidad y desvíos por cliente (persona_id en proyectos + anti-doble conteo hojas efectivas).
	if err := r.cargarRentabilidadClientes(ctx, userID, historico, inicioTS, finTS, ymIni, ymFin, soloCobrados, oppPorCliente, bloqueosPorPersona, out); err != nil {
		return nil, err
	}

	return out, nil
}

func (r *AnaliticasRepository) cargarEmbudoComercial(
	ctx context.Context,
	userID int,
	historico bool,
	inicioDia, finDia time.Time,
	ahora time.Time,
	embudo *models.EmbudoComercialAnalitica,
	oppPorCliente map[int]*oppClienteAgg,
) error {
	rows, err := r.db.Query(ctx, `
		SELECT o.id,
		       o.persona_id,
		       pe.nombre,
		       o.titulo,
		       o.etapa,
		       o.monto_estimado,
		       COALESCE(NULLIF(TRIM(o.origen), ''), 'Sin origen'),
		       COALESCE(o.motivo_cierre, ''),
		       o.aprendizaje_cierre,
		       o.fecha_inicio,
		       o.fecha_propuesta,
		       o.fecha_cierre,
		       o.fecha_etapa
		FROM oportunidades o
		JOIN persona pe ON pe.id = o.persona_id AND pe.user_id = o.user_id AND pe.eliminado = false
		WHERE o.user_id = $1
		  AND o.eliminado = false
		ORDER BY COALESCE(o.fecha_cierre, o.fecha_etapa::date) DESC, o.id DESC
	`, userID)
	if err != nil {
		log.Printf("[REPO:Analiticas.Comercial.embudo] Error en SQL: %v | user_id=%d", err, userID)
		return err
	}
	defer rows.Close()

	enVentana := func(d time.Time) bool {
		if historico {
			return true
		}
		day := time.Date(d.Year(), d.Month(), d.Day(), 0, 0, 0, 0, time.UTC)
		return !day.Before(inicioDia) && day.Before(finDia)
	}

	porOrigen := map[string]*models.OrigenComercialAnalitica{}
	getOrigen := func(nombre string) *models.OrigenComercialAnalitica {
		it, ok := porOrigen[nombre]
		if !ok {
			it = &models.OrigenComercialAnalitica{Origen: nombre}
			porOrigen[nombre] = it
		}
		return it
	}

	type motivoAgg struct {
		cantidad int
		monto    int
	}
	perdidaMotivos := map[string]*motivoAgg{}
	gananciaMotivos := map[string]*motivoAgg{}
	addMotivo := func(m map[string]*motivoAgg, clave string, monto int) {
		k := strings.TrimSpace(clave)
		if k == "" {
			k = "sin_motivo"
		}
		it, ok := m[k]
		if !ok {
			it = &motivoAgg{}
			m[k] = it
		}
		it.cantidad++
		it.monto += monto
	}

	var sumCicloTotal, cntCicloTotal int
	var sumCicloProp, cntCicloProp int
	var sumCicloDec, cntCicloDec int

	for rows.Next() {
		var (
			id, personaID, monto        int
			encPersonaNombre, encTitulo string
			etapa, origen, motivoCierre string
			encAprendizaje              *string
			fechaInicio, fechaEtapa     time.Time
			fechaPropuesta, fechaCierre *time.Time
		)
		if err := rows.Scan(
			&id, &personaID, &encPersonaNombre, &encTitulo, &etapa, &monto,
			&origen, &motivoCierre, &encAprendizaje,
			&fechaInicio, &fechaPropuesta, &fechaCierre, &fechaEtapa,
		); err != nil {
			return err
		}

		origAgg := getOrigen(origen)
		cliAgg := oppPorCliente[personaID]
		if cliAgg == nil {
			cliAgg = &oppClienteAgg{}
			oppPorCliente[personaID] = cliAgg
		}

		if enVentana(fechaInicio) {
			embudo.OportunidadesCreadas++
			origAgg.Creadas++
		}

		if isOportunidadActivaEtapa(etapa) {
			embudo.ActivasTotal++
			embudo.PipelineActivoMonto += monto
			origAgg.Activas++
			origAgg.PipelineMonto += monto
			cliAgg.pipelineMonto += monto
			if etapa == "propuesta_enviada" {
				embudo.ActivasEnPropuesta++
			} else if etapa == "negociacion" {
				embudo.ActivasEnNegociacion++
			}
			diasEnEtapa := int(ahora.Sub(fechaEtapa).Hours() / 24)
			if diasEnEtapa >= 14 {
				embudo.EnfriandoseCount++
			}
			continue
		}

		if !isOportunidadCerradaEtapa(etapa) {
			continue
		}

		cierreRef := fechaEtapa
		if fechaCierre != nil {
			cierreRef = *fechaCierre
		}
		if !enVentana(cierreRef) {
			continue
		}

		diasCiclo := int(time.Date(cierreRef.Year(), cierreRef.Month(), cierreRef.Day(), 0, 0, 0, 0, time.UTC).
			Sub(time.Date(fechaInicio.Year(), fechaInicio.Month(), fechaInicio.Day(), 0, 0, 0, 0, time.UTC)).Hours() / 24)
		if diasCiclo < 0 {
			diasCiclo = 0
		}
		sumCicloTotal += diasCiclo
		cntCicloTotal++

		if fechaPropuesta != nil {
			dProp := int(time.Date(fechaPropuesta.Year(), fechaPropuesta.Month(), fechaPropuesta.Day(), 0, 0, 0, 0, time.UTC).
				Sub(time.Date(fechaInicio.Year(), fechaInicio.Month(), fechaInicio.Day(), 0, 0, 0, 0, time.UTC)).Hours() / 24)
			if dProp >= 0 {
				sumCicloProp += dProp
				cntCicloProp++
			}
			dDec := int(time.Date(cierreRef.Year(), cierreRef.Month(), cierreRef.Day(), 0, 0, 0, 0, time.UTC).
				Sub(time.Date(fechaPropuesta.Year(), fechaPropuesta.Month(), fechaPropuesta.Day(), 0, 0, 0, 0, time.UTC)).Hours() / 24)
			if dDec >= 0 {
				sumCicloDec += dDec
				cntCicloDec++
			}
		}

		switch etapa {
		case "ganada":
			embudo.Ganadas++
			embudo.MontoGanado += monto
			origAgg.Ganadas++
			origAgg.MontoGanado += monto
			cliAgg.ganadas++
			addMotivo(gananciaMotivos, motivoCierre, monto)
		case "perdida":
			embudo.Perdidas++
			embudo.MontoPerdido += monto
			origAgg.Perdidas++
			cliAgg.perdidas++
			addMotivo(perdidaMotivos, motivoCierre, monto)
		case "descartada":
			embudo.Descartadas++
			embudo.MontoPerdido += monto
			origAgg.Descartadas++
			cliAgg.perdidas++
			addMotivo(perdidaMotivos, motivoCierre, monto)
		}

		// Conservar hasta 8 aprendizajes recientes (post-mortem) para revisión en 6–12 meses.
		if len(embudo.AprendizajesRecientes) < 8 && (motivoCierre != "" || (encAprendizaje != nil && *encAprendizaje != "")) {
			aprendizaje, err := r.decryptCRMField("oportunidades", "aprendizaje_cierre", userID, encAprendizaje)
			if err != nil {
				return fmt.Errorf("descifrando aprendizaje_cierre: %w", err)
			}
			aprendizaje = strings.TrimSpace(aprendizaje)
			if motivoCierre != "" || aprendizaje != "" {
				titulo, err := r.decryptCRMField("oportunidades", "titulo", userID, &encTitulo)
				if err != nil {
					return fmt.Errorf("descifrando titulo oportunidad: %w", err)
				}
				personaNombre, err := r.decryptCRMField("persona", "nombre", userID, &encPersonaNombre)
				if err != nil {
					return fmt.Errorf("descifrando persona_nombre oportunidad: %w", err)
				}
				embudo.AprendizajesRecientes = append(embudo.AprendizajesRecientes, models.AprendizajeCierreItem{
					OportunidadID:     id,
					Titulo:            titulo,
					PersonaID:         personaID,
					PersonaNombre:     personaNombre,
					Etapa:             etapa,
					MotivoCierre:      motivoCierre,
					AprendizajeCierre: aprendizaje,
					MontoEstimado:     monto,
					FechaCierre:       cierreRef.Format("2006-01-02"),
					DiasCiclo:         diasCiclo,
				})
			}
		}
	}
	if err := rows.Err(); err != nil {
		return err
	}

	cerradas := embudo.Ganadas + embudo.Perdidas + embudo.Descartadas
	if cerradas > 0 {
		tasa := round1(float64(embudo.Ganadas) / float64(cerradas) * 100)
		embudo.TasaCierrePct = &tasa
	}
	if cntCicloTotal > 0 {
		v := round1(float64(sumCicloTotal) / float64(cntCicloTotal))
		embudo.CicloPromedioDias = &v
	}
	if cntCicloProp > 0 {
		v := round1(float64(sumCicloProp) / float64(cntCicloProp))
		embudo.CicloPropuestaDias = &v
	}
	if cntCicloDec > 0 {
		v := round1(float64(sumCicloDec) / float64(cntCicloDec))
		embudo.CicloDecisionDias = &v
	}

	for _, it := range porOrigen {
		if it.Creadas == 0 && it.Activas == 0 && it.Ganadas == 0 && it.Perdidas == 0 && it.Descartadas == 0 {
			continue
		}
		totC := it.Ganadas + it.Perdidas + it.Descartadas
		if totC > 0 {
			t := round1(float64(it.Ganadas) / float64(totC) * 100)
			it.TasaCierrePct = &t
		}
		embudo.PorOrigen = append(embudo.PorOrigen, *it)
	}
	sort.Slice(embudo.PorOrigen, func(i, j int) bool {
		if embudo.PorOrigen[i].MontoGanado != embudo.PorOrigen[j].MontoGanado {
			return embudo.PorOrigen[i].MontoGanado > embudo.PorOrigen[j].MontoGanado
		}
		if embudo.PorOrigen[i].Ganadas != embudo.PorOrigen[j].Ganadas {
			return embudo.PorOrigen[i].Ganadas > embudo.PorOrigen[j].Ganadas
		}
		if embudo.PorOrigen[i].PipelineMonto != embudo.PorOrigen[j].PipelineMonto {
			return embudo.PorOrigen[i].PipelineMonto > embudo.PorOrigen[j].PipelineMonto
		}
		return strings.ToLower(embudo.PorOrigen[i].Origen) < strings.ToLower(embudo.PorOrigen[j].Origen)
	})

	buildMotivos := func(m map[string]*motivoAgg, total int) []models.MotivoCierreAnalitica {
		res := make([]models.MotivoCierreAnalitica, 0, len(m))
		for k, v := range m {
			pct := 0.0
			if total > 0 {
				pct = round1(float64(v.cantidad) / float64(total) * 100)
			}
			res = append(res, models.MotivoCierreAnalitica{
				Motivo:        k,
				Cantidad:      v.cantidad,
				Porcentaje:    pct,
				MontoAsociado: v.monto,
			})
		}
		sort.Slice(res, func(i, j int) bool {
			if res[i].Cantidad != res[j].Cantidad {
				return res[i].Cantidad > res[j].Cantidad
			}
			if res[i].MontoAsociado != res[j].MontoAsociado {
				return res[i].MontoAsociado > res[j].MontoAsociado
			}
			return res[i].Motivo < res[j].Motivo
		})
		return res
	}
	embudo.MotivosPerdida = buildMotivos(perdidaMotivos, embudo.Perdidas+embudo.Descartadas)
	embudo.MotivosGanancia = buildMotivos(gananciaMotivos, embudo.Ganadas)

	return nil
}

func (r *AnaliticasRepository) cargarFriccionTerceros(
	ctx context.Context,
	userID int,
	ahora time.Time,
	friccion *models.FriccionTercerosAnalitica,
	bloqueosPorPersona map[int]int,
) error {
	rows, err := r.db.Query(ctx, `
		SELECT t.persona_id,
		       pe.nombre,
		       pe.organizacion,
		       p.nombre AS proyecto_nombre,
		       GREATEST(0, FLOOR(EXTRACT(EPOCH FROM ($2::timestamptz - COALESCE(t.fecha_actualizacion, t.fecha_creacion))) / 86400))::int AS dias
		FROM tareas_proyectos t
		JOIN proyectos p ON p.id = t.proyecto_id AND p.user_id = t.user_id AND p.eliminado = false
		JOIN persona pe ON pe.id = t.persona_id AND pe.user_id = t.user_id AND pe.eliminado = false
		WHERE t.user_id = $1
		  AND t.eliminado = false
		  AND t.persona_id IS NOT NULL
		  AND LOWER(COALESCE(t.estado, '')) = 'bloqueado'
	`, userID, ahora)
	if err != nil {
		log.Printf("[REPO:Analiticas.Comercial.friccion] Error en SQL: %v | user_id=%d", err, userID)
		return err
	}
	defer rows.Close()

	type friccionAcc struct {
		item      models.FriccionPersonaItem
		proyectos map[string]struct{}
	}
	byPersona := map[int]*friccionAcc{}

	for rows.Next() {
		var (
			personaID      int
			encNombre      string
			encOrg         *string
			proyectoNombre string
			dias           int
		)
		if err := rows.Scan(&personaID, &encNombre, &encOrg, &proyectoNombre, &dias); err != nil {
			return err
		}

		acc, ok := byPersona[personaID]
		if !ok {
			nombre, err := r.decryptCRMField("persona", "nombre", userID, &encNombre)
			if err != nil {
				return fmt.Errorf("descifrando nombre friccion: %w", err)
			}
			org, err := r.decryptCRMField("persona", "organizacion", userID, encOrg)
			if err != nil {
				return fmt.Errorf("descifrando organizacion friccion: %w", err)
			}
			acc = &friccionAcc{
				item: models.FriccionPersonaItem{
					PersonaID:    personaID,
					Nombre:       nombre,
					Organizacion: org,
					Proyectos:    []string{},
				},
				proyectos: map[string]struct{}{},
			}
			byPersona[personaID] = acc
		}
		acc.item.TareasBloqueadas++
		acc.item.DiasAcumulados += dias
		if dias > acc.item.MaxDiasBloqueo {
			acc.item.MaxDiasBloqueo = dias
		}
		if proyectoNombre != "" {
			acc.proyectos[proyectoNombre] = struct{}{}
		}
		bloqueosPorPersona[personaID]++
		friccion.TotalTareasBloqueadas++
		friccion.TotalDiasAcumulados += dias
	}
	if err := rows.Err(); err != nil {
		return err
	}

	friccion.PersonasBloqueando = len(byPersona)
	for _, acc := range byPersona {
		for pn := range acc.proyectos {
			acc.item.Proyectos = append(acc.item.Proyectos, pn)
		}
		sort.Strings(acc.item.Proyectos)
		friccion.PorPersona = append(friccion.PorPersona, acc.item)
	}
	sort.Slice(friccion.PorPersona, func(i, j int) bool {
		if friccion.PorPersona[i].DiasAcumulados != friccion.PorPersona[j].DiasAcumulados {
			return friccion.PorPersona[i].DiasAcumulados > friccion.PorPersona[j].DiasAcumulados
		}
		if friccion.PorPersona[i].TareasBloqueadas != friccion.PorPersona[j].TareasBloqueadas {
			return friccion.PorPersona[i].TareasBloqueadas > friccion.PorPersona[j].TareasBloqueadas
		}
		return strings.ToLower(friccion.PorPersona[i].Nombre) < strings.ToLower(friccion.PorPersona[j].Nombre)
	})

	return nil
}

func (r *AnaliticasRepository) cargarRentabilidadClientes(
	ctx context.Context,
	userID int,
	historico bool,
	inicioTS, finTS time.Time,
	ymIni, ymFin int,
	soloCobrados bool,
	oppPorCliente map[int]*oppClienteAgg,
	bloqueosPorPersona map[int]int,
	out *models.ComercialResumen,
) error {
	rows, err := r.db.Query(ctx, `
		WITH RECURSIVE proyecto_cliente AS (
			SELECT p.id,
			       p.persona_id AS cliente_id,
			       NOT p.eliminado AS cadena_activa,
			       ARRAY[p.id] AS path
			FROM proyectos p
			WHERE p.user_id = $1 AND p.proyecto_padre_id IS NULL
			UNION ALL
			SELECT h.id,
			       COALESCE(h.persona_id, pc.cliente_id) AS cliente_id,
			       pc.cadena_activa AND NOT h.eliminado AS cadena_activa,
			       pc.path || h.id
			FROM proyectos h
			JOIN proyecto_cliente pc ON h.proyecto_padre_id = pc.id
			WHERE h.user_id = $1 AND NOT (h.id = ANY(pc.path))
		),
		proyectos_agg AS (
			SELECT cliente_id, COUNT(*)::int AS proyectos_count
			FROM proyecto_cliente
			WHERE cliente_id IS NOT NULL AND cadena_activa = true
			GROUP BY cliente_id
		),
		tareas_periodo AS (
			SELECT t.id,
			       pc.cliente_id,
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
			JOIN proyecto_cliente pc ON pc.id = t.proyecto_id AND pc.cadena_activa = true AND pc.cliente_id IS NOT NULL
			WHERE t.user_id = $1
			  AND t.eliminado = false
			  AND t.fecha_terminado IS NOT NULL
			  AND ($2::boolean OR (t.fecha_terminado >= $3 AND t.fecha_terminado < $4))
		),
		tareas_agg AS (
			SELECT cliente_id,
			       COALESCE(SUM(CASE WHEN NOT tiene_sub_con_est THEN COALESCE(estimacion_min, 0) ELSE 0 END), 0)::int AS minutos_estimados,
			       COALESCE(SUM(CASE WHEN NOT tiene_sub_con_real THEN COALESCE(tiempo_real_min, 0) ELSE 0 END), 0)::int AS minutos_reales,
			       COUNT(*) FILTER (WHERE NOT tiene_sub_con_est AND NOT (estimacion_min IS NULL AND padre_tiene_est))::int AS tareas_terminadas,
			       COALESCE(SUM(CASE WHEN NOT tiene_sub_con_est AND NOT tiene_sub_con_real AND estimacion_min IS NOT NULL AND tiempo_real_min IS NOT NULL AND tiempo_real_min > 0 THEN estimacion_min ELSE 0 END), 0)::int AS comp_est_min,
			       COALESCE(SUM(CASE WHEN NOT tiene_sub_con_est AND NOT tiene_sub_con_real AND estimacion_min IS NOT NULL AND tiempo_real_min IS NOT NULL AND tiempo_real_min > 0 THEN tiempo_real_min ELSE 0 END), 0)::int AS comp_real_min
			FROM tareas_periodo
			GROUP BY cliente_id
		),
		ingresos_agg AS (
			SELECT pc.cliente_id,
			       COALESCE(SUM(fp.monto), 0)::int AS revenue,
			       COUNT(*)::int AS ingresos_count
			FROM finanzas_plantilla fp
			JOIN proyecto_cliente pc ON pc.id = fp.proyecto_id AND pc.cliente_id IS NOT NULL
			WHERE fp.user_id = $1
			  AND fp.eliminado = false
			  AND fp.tipo = 'ingreso'
			  AND fp.proyecto_id IS NOT NULL
			  AND ($2::boolean OR (fp.anio * 100 + fp.mes) BETWEEN $5 AND $6)
			  AND (NOT $7::boolean OR fp.estado = 'completado')
			GROUP BY pc.cliente_id
		)
		SELECT pe.id,
		       pe.nombre,
		       pe.organizacion,
		       COALESCE(pe.tipo_relacion, ''),
		       COALESCE(pa.proyectos_count, 0)::int,
		       COALESCE(ia.revenue, 0)::int,
		       COALESCE(ia.ingresos_count, 0)::int,
		       COALESCE(ta.minutos_estimados, 0)::int,
		       COALESCE(ta.minutos_reales, 0)::int,
		       COALESCE(ta.tareas_terminadas, 0)::int,
		       COALESCE(ta.comp_est_min, 0)::int,
		       COALESCE(ta.comp_real_min, 0)::int
		FROM persona pe
		LEFT JOIN proyectos_agg pa ON pa.cliente_id = pe.id
		LEFT JOIN ingresos_agg ia ON ia.cliente_id = pe.id
		LEFT JOIN tareas_agg ta ON ta.cliente_id = pe.id
		WHERE pe.user_id = $1
		  AND pe.eliminado = false
		  AND pe.es_yo = false
	`, userID, historico, inicioTS, finTS, ymIni, ymFin, soloCobrados)
	if err != nil {
		log.Printf("[REPO:Analiticas.Comercial.clientes] Error en SQL: %v | user_id=%d", err, userID)
		return err
	}
	defer rows.Close()

	for rows.Next() {
		var (
			it                models.RentabilidadClienteAnalitica
			encNombre         string
			encOrg            *string
			compEst, compReal int
		)
		if err := rows.Scan(
			&it.PersonaID, &encNombre, &encOrg, &it.TipoRelacion,
			&it.ProyectosCount, &it.Revenue, &it.IngresosCount,
			&it.MinutosEstimados, &it.MinutosReales, &it.TareasTerminadas,
			&compEst, &compReal,
		); err != nil {
			return err
		}

		if oa := oppPorCliente[it.PersonaID]; oa != nil {
			it.OportunidadesGanadas = oa.ganadas
			it.OportunidadesPerdidas = oa.perdidas
			it.PipelineMonto = oa.pipelineMonto
		}
		it.TareasBloqueadasActivas = bloqueosPorPersona[it.PersonaID]

		// Solo incluir contactos que tengan alguna actividad comercial/operativa relevante.
		if it.ProyectosCount == 0 && it.Revenue == 0 && it.MinutosEstimados == 0 && it.MinutosReales == 0 &&
			it.OportunidadesGanadas == 0 && it.OportunidadesPerdidas == 0 && it.PipelineMonto == 0 && it.TareasBloqueadasActivas == 0 {
			continue
		}

		var err error
		if it.Nombre, err = r.decryptCRMField("persona", "nombre", userID, &encNombre); err != nil {
			return fmt.Errorf("descifrando nombre cliente: %w", err)
		}
		if it.Organizacion, err = r.decryptCRMField("persona", "organizacion", userID, encOrg); err != nil {
			return fmt.Errorf("descifrando organizacion cliente: %w", err)
		}
		if it.Revenue > 0 {
			it.TarifaHora = tarifaPorHora(it.Revenue, it.MinutosEstimados)
			it.TarifaHoraReal = tarifaPorHora(it.Revenue, it.MinutosReales)
			out.RevenueClientesTotal += it.Revenue
		}
		it.RatioEstimadoReal = ratioEstimadoReal(compEst, compReal)
		out.Clientes = append(out.Clientes, it)
	}
	if err := rows.Err(); err != nil {
		return err
	}

	sort.Slice(out.Clientes, func(i, j int) bool {
		if out.Clientes[i].Revenue != out.Clientes[j].Revenue {
			return out.Clientes[i].Revenue > out.Clientes[j].Revenue
		}
		if out.Clientes[i].PipelineMonto != out.Clientes[j].PipelineMonto {
			return out.Clientes[i].PipelineMonto > out.Clientes[j].PipelineMonto
		}
		if out.Clientes[i].MinutosEstimados != out.Clientes[j].MinutosEstimados {
			return out.Clientes[i].MinutosEstimados > out.Clientes[j].MinutosEstimados
		}
		return strings.ToLower(out.Clientes[i].Nombre) < strings.ToLower(out.Clientes[j].Nombre)
	})

	if out.RevenueClientesTotal > 0 {
		for i := range out.Clientes {
			if out.Clientes[i].Revenue > 0 {
				pct := round1(float64(out.Clientes[i].Revenue) / float64(out.RevenueClientesTotal) * 100)
				out.Clientes[i].PctRevenue = &pct
			}
		}
		if len(out.Clientes) > 0 && out.Clientes[0].PctRevenue != nil {
			top1 := *out.Clientes[0].PctRevenue
			out.ConcentracionTop1Pct = &top1
		}
	}

	return nil
}
