package models

import "time"

// AnaliticasResumen agrupa las métricas de tareas, proyectos, memoria del agente
// (project_logs), capacidad y finanzas para un rango de fechas.
type AnaliticasResumen struct {
	Desde        string                      `json:"desde"`
	Hasta        string                      `json:"hasta"`
	Dias         int                         `json:"dias"`
	Granularidad string                      `json:"granularidad"` // bloque4h | dia | semana
	Tareas       AnaliticasTareas            `json:"tareas"`
	LogsMemoria  AnaliticasLogsMemoria       `json:"logs_memoria"`
	Proyectos    []EsfuerzoProyectoAnalitica `json:"proyectos"`
	Finanzas     AnaliticasFinanzas          `json:"finanzas"`
}

type AnaliticasTareas struct {
	Creadas         int                   `json:"creadas"`
	Terminadas      int                   `json:"terminadas"`
	BalanceNeto     int                   `json:"balance_neto"`
	StockAbierto    int                   `json:"stock_abierto"`
	EstancadasTotal int                   `json:"estancadas_total"`
	Serie           []PuntoSerieTareas    `json:"serie"`
	WIP             AnaliticasWIP         `json:"wip"`
	Capacidad14d    AnaliticasCapacidad   `json:"capacidad_14d"`
	Calibracion     AnaliticasCalibracion `json:"calibracion"`
}

type PuntoSerieTareas struct {
	Etiqueta     string `json:"etiqueta"`
	Desde        string `json:"desde"`
	Hasta        string `json:"hasta"`
	Creadas      int    `json:"creadas"`
	Terminadas   int    `json:"terminadas"`
	StockAbierto int    `json:"stock_abierto"`
}

type AnaliticasWIP struct {
	EnCurso       int               `json:"en_curso"`
	LimiteEnCurso int               `json:"limite_en_curso"`
	MasAntiguas   []TareaWIPAntigua `json:"mas_antiguas"`
}

type TareaWIPAntigua struct {
	ID             int    `json:"id"`
	Nombre         string `json:"nombre"`
	ProyectoID     int    `json:"proyecto_id"`
	ProyectoNombre string `json:"proyecto_nombre"`
	Prioridad      string `json:"prioridad"`
	DiasEnCurso    int    `json:"dias_en_curso"`
}

type AnaliticasCapacidad struct {
	MinutosLibres              int `json:"minutos_libres"`
	MinutosEstimadosPendientes int `json:"minutos_estimados_pendientes"`
	TareasSinEstimacion        int `json:"tareas_sin_estimacion"`
}

// AnaliticasCalibracion cruza tiempo estimado frente a tiempo real en tareas terminadas del período.
type AnaliticasCalibracion struct {
	TareasComparables int                `json:"tareas_comparables"`
	MinutosEstimados  int                `json:"minutos_estimados"`
	MinutosReales     int                `json:"minutos_reales"`
	DesviacionMin     int                `json:"desviacion_min"`
	RatioPct          *float64           `json:"ratio_pct,omitempty"`
	Subestimadas      int                `json:"subestimadas"`
	Exactas           int                `json:"exactas"`
	Sobreestimadas    int                `json:"sobreestimadas"`
	Recientes         []TareaCalibracion `json:"recientes"`
}

type TareaCalibracion struct {
	ID             int    `json:"id"`
	Nombre         string `json:"nombre"`
	ProyectoID     int    `json:"proyecto_id"`
	ProyectoNombre string `json:"proyecto_nombre"`
	EstimacionMin  int    `json:"estimacion_min"`
	TiempoRealMin  int    `json:"tiempo_real_min"`
	DesviacionMin  int    `json:"desviacion_min"`
}

type AnaliticasLogsMemoria struct {
	TotalMovimientos       int                    `json:"total_movimientos"`
	MovimientosAgente      int                    `json:"movimientos_agente"`
	MovimientosManuales    int                    `json:"movimientos_manuales"`
	ProyectosConMovimiento int                    `json:"proyectos_con_movimiento"`
	Serie                  []PuntoSerieLogs       `json:"serie"`
	Recientes              []LogActividadReciente `json:"recientes"`
}

type PuntoSerieLogs struct {
	Etiqueta string `json:"etiqueta"`
	Desde    string `json:"desde"`
	Hasta    string `json:"hasta"`
	Agente   int    `json:"agente"`
	Manual   int    `json:"manual"`
}

type LogActividadReciente struct {
	ID                 int       `json:"id"`
	ProyectoID         int       `json:"proyecto_id"`
	ProyectoNombre     string    `json:"proyecto_nombre"`
	Titulo             string    `json:"titulo"`
	Gestionado         bool      `json:"gestionado"`
	FechaActualizacion time.Time `json:"fecha_actualizacion"`
}

type EsfuerzoProyectoAnalitica struct {
	ProyectoID              int        `json:"proyecto_id"`
	Nombre                  string     `json:"nombre"`
	Estado                  string     `json:"estado"`
	Prioridad               string     `json:"prioridad"`
	TareasAbiertas          int        `json:"tareas_abiertas"`
	TareasTerminadasPeriodo int        `json:"tareas_terminadas_periodo"`
	MinutosEstimadosPeriodo int        `json:"minutos_estimados_periodo"`
	MinutosRealesPeriodo    int        `json:"minutos_reales_periodo"`
	MinutosBloquesPeriodo   int        `json:"minutos_bloques_periodo"`
	LogsAgentePeriodo       int        `json:"logs_agente_periodo"`
	LogsManualesPeriodo     int        `json:"logs_manuales_periodo"`
	UltimaActividad         *time.Time `json:"ultima_actividad,omitempty"`
	Desalineado             bool       `json:"desalineado"`
}

type AnaliticasFinanzas struct {
	Anio          int                      `json:"anio"`
	Mes           int                      `json:"mes"`
	MesesEtiqueta string                   `json:"meses_etiqueta"`
	PeriodoTotal  FinanzasResumenAnalitica `json:"periodo_total"`
	Evolucion6m   []FinanzasMesAnalitica   `json:"evolucion_6m"`
	PorGrupo      []FinanzasDesgloseItem   `json:"por_grupo"`
	PorBanco      []FinanzasDesgloseItem   `json:"por_banco"`
}

type FinanzasResumenAnalitica struct {
	TotalIngresos      int      `json:"total_ingresos"`
	TotalEgresos       int      `json:"total_egresos"`
	Balance            int      `json:"balance"`
	TasaAhorroPct      *float64 `json:"tasa_ahorro_pct,omitempty"`
	EgresosCompletados int      `json:"egresos_completados"`
	EgresosPendientes  int      `json:"egresos_pendientes"`
	ItemsTotal         int      `json:"items_total"`
}

type FinanzasMesAnalitica struct {
	Anio               int    `json:"anio"`
	Mes                int    `json:"mes"`
	Etiqueta           string `json:"etiqueta"`
	Ingresos           int    `json:"ingresos"`
	Egresos            int    `json:"egresos"`
	Balance            int    `json:"balance"`
	EgresosCompletados int    `json:"egresos_completados"`
	EgresosPendientes  int    `json:"egresos_pendientes"`
}

type FinanzasDesgloseItem struct {
	ID         *int    `json:"id,omitempty"`
	Nombre     string  `json:"nombre"`
	Tipo       string  `json:"tipo,omitempty"`
	Monto      int     `json:"monto"`
	Porcentaje float64 `json:"porcentaje"`
	Items      int     `json:"items"`
}

// RentabilidadResumen cruza tiempo estimado (estimacion_min) con ingresos
// (finanzas_plantilla) consolidados por proyecto padre.
type RentabilidadResumen struct {
	Periodo                     string                     `json:"periodo"` // mes | 3m | 6m | anio | historico
	Anio                        int                        `json:"anio"`
	Mes                         int                        `json:"mes"`
	Etiqueta                    string                     `json:"etiqueta"`
	SoloCobrados                bool                       `json:"solo_cobrados"`
	RevenueTotal                int                        `json:"revenue_total"`
	RevenueAtribuido            int                        `json:"revenue_atribuido"`
	RevenueSinProyecto          int                        `json:"revenue_sin_proyecto"`
	MinutosTotales              int                        `json:"minutos_totales"`
	MinutosConRevenue           int                        `json:"minutos_con_revenue"`
	MinutosSinRevenue           int                        `json:"minutos_sin_revenue"`
	MinutosRealesTotales        int                        `json:"minutos_reales_totales"`
	MinutosRealesConRevenue     int                        `json:"minutos_reales_con_revenue"`
	PctTiempoConRevenue         *float64                   `json:"pct_tiempo_con_revenue,omitempty"`
	PctTiempoSinRevenue         *float64                   `json:"pct_tiempo_sin_revenue,omitempty"`
	TarifaHoraFacturable        *int                       `json:"tarifa_hora_facturable,omitempty"`
	TarifaHoraGlobal            *int                       `json:"tarifa_hora_global,omitempty"`
	TarifaHoraFacturableReal    *int                       `json:"tarifa_hora_facturable_real,omitempty"`
	TarifaHoraGlobalReal        *int                       `json:"tarifa_hora_global_real,omitempty"`
	RatioEstimadoRealFacturable *float64                   `json:"ratio_estimado_real_facturable,omitempty"`
	RatioEstimadoRealGlobal     *float64                   `json:"ratio_estimado_real_global,omitempty"`
	EgresosPeriodo              int                        `json:"egresos_periodo"`
	MinutosEquilibrio           *int                       `json:"minutos_equilibrio,omitempty"`
	MinutosSuperavitEquilibrio  *int                       `json:"minutos_superavit_equilibrio,omitempty"`
	PctEquilibrioCubierto       *float64                   `json:"pct_equilibrio_cubierto,omitempty"`
	CapacidadVendible           CapacidadVendibleAnalitica `json:"capacidad_vendible"`
	ConRevenue                  []RentabilidadProyecto     `json:"con_revenue"`
	SinRevenue                  []RentabilidadProyecto     `json:"sin_revenue"`
}

// CapacidadVendibleAnalitica proyecta la disponibilidad libre real del calendario en
// los próximos 30 días cruzada con el mix de tiempo sin revenue y la tarifa efectiva.
type CapacidadVendibleAnalitica struct {
	Dias                     int     `json:"dias"`
	TieneHorarioBase         bool    `json:"tiene_horario_base"`
	MinutosLibres30d         int     `json:"minutos_libres_30d"`
	PctReservaInternos       float64 `json:"pct_reserva_internos"`
	MinutosVendiblesNetos30d int     `json:"minutos_vendibles_netos_30d"`
	RevenuePotencialBruto    *int    `json:"revenue_potencial_bruto,omitempty"`
	RevenuePotencialNeto     *int    `json:"revenue_potencial_neto,omitempty"`
}

type RentabilidadProyecto struct {
	ProyectoID          int      `json:"proyecto_id"`
	Nombre              string   `json:"nombre"`
	Estado              string   `json:"estado"`
	Revenue             int      `json:"revenue"`
	IngresosCount       int      `json:"ingresos_count"`
	MinutosEstimados    int      `json:"minutos_estimados"`
	MinutosReales       int      `json:"minutos_reales"`
	TareasTerminadas    int      `json:"tareas_terminadas"`
	TareasConEstimacion int      `json:"tareas_con_estimacion"`
	TareasSinEstimacion int      `json:"tareas_sin_estimacion"`
	TareasConTiempoReal int      `json:"tareas_con_tiempo_real"`
	TarifaHora          *int     `json:"tarifa_hora,omitempty"`
	TarifaHoraReal      *int     `json:"tarifa_hora_real,omitempty"`
	RatioEstimadoReal   *float64 `json:"ratio_estimado_real,omitempty"`
	MovimientosAgente   int      `json:"movimientos_agente"`
	PctRevenue          *float64 `json:"pct_revenue,omitempty"`
	PctTiempo           *float64 `json:"pct_tiempo,omitempty"`
}

// ComercialResumen cruza CRM (contactos y oportunidades), proyectos, tareas y finanzas
// para analizar embudo, aprendizaje de cierres, rentabilidad por cliente y bloqueos externos (#506).
type ComercialResumen struct {
	Periodo              string                         `json:"periodo"` // mes | 3m | 6m | anio | historico
	Anio                 int                            `json:"anio"`
	Mes                  int                            `json:"mes"`
	Etiqueta             string                         `json:"etiqueta"`
	SoloCobrados         bool                           `json:"solo_cobrados"`
	Embudo               EmbudoComercialAnalitica       `json:"embudo"`
	PipelineCapacidad    PipelineCapacidadAnalitica     `json:"pipeline_capacidad"`
	RevenueClientesTotal int                            `json:"revenue_clientes_total"`
	ConcentracionTop1Pct *float64                       `json:"concentracion_top1_pct,omitempty"`
	Clientes             []RentabilidadClienteAnalitica `json:"clientes"`
	FriccionTerceros     FriccionTercerosAnalitica      `json:"friccion_terceros"`
}

type EmbudoComercialAnalitica struct {
	OportunidadesCreadas  int                        `json:"oportunidades_creadas"`
	ActivasTotal          int                        `json:"activas_total"`
	ActivasEnPropuesta    int                        `json:"activas_en_propuesta"`
	ActivasEnNegociacion  int                        `json:"activas_en_negociacion"`
	EnfriandoseCount      int                        `json:"enfriandose_count"`
	Ganadas               int                        `json:"ganadas"`
	Perdidas              int                        `json:"perdidas"`
	Descartadas           int                        `json:"descartadas"`
	MontoGanado           int                        `json:"monto_ganado"`
	MontoPerdido          int                        `json:"monto_perdido"`
	PipelineActivoMonto   int                        `json:"pipeline_activo_monto"`
	TasaCierrePct         *float64                   `json:"tasa_cierre_pct,omitempty"`
	CicloPromedioDias     *float64                   `json:"ciclo_promedio_dias,omitempty"`
	CicloPropuestaDias    *float64                   `json:"ciclo_propuesta_dias,omitempty"`
	CicloDecisionDias     *float64                   `json:"ciclo_decision_dias,omitempty"`
	PorOrigen             []OrigenComercialAnalitica `json:"por_origen"`
	MotivosPerdida        []MotivoCierreAnalitica    `json:"motivos_perdida"`
	MotivosGanancia       []MotivoCierreAnalitica    `json:"motivos_ganancia"`
	AprendizajesRecientes []AprendizajeCierreItem    `json:"aprendizajes_recientes"`
}

type OrigenComercialAnalitica struct {
	Origen        string   `json:"origen"`
	Creadas       int      `json:"creadas"`
	Ganadas       int      `json:"ganadas"`
	Perdidas      int      `json:"perdidas"`
	Descartadas   int      `json:"descartadas"`
	Activas       int      `json:"activas"`
	TasaCierrePct *float64 `json:"tasa_cierre_pct,omitempty"`
	MontoGanado   int      `json:"monto_ganado"`
	PipelineMonto int      `json:"pipeline_monto"`
}

type MotivoCierreAnalitica struct {
	Motivo        string  `json:"motivo"`
	Cantidad      int     `json:"cantidad"`
	Porcentaje    float64 `json:"porcentaje"`
	MontoAsociado int     `json:"monto_asociado"`
}

type AprendizajeCierreItem struct {
	OportunidadID     int    `json:"oportunidad_id"`
	Titulo            string `json:"titulo"`
	PersonaID         int    `json:"persona_id"`
	PersonaNombre     string `json:"persona_nombre"`
	Etapa             string `json:"etapa"`
	MotivoCierre      string `json:"motivo_cierre"`
	AprendizajeCierre string `json:"aprendizaje_cierre"`
	MontoEstimado     int    `json:"monto_estimado"`
	FechaCierre       string `json:"fecha_cierre"`
	DiasCiclo         int    `json:"dias_ciclo"`
}

type PipelineCapacidadAnalitica struct {
	PipelineActivoMonto    int                        `json:"pipeline_activo_monto"`
	OportunidadesActivas   int                        `json:"oportunidades_activas"`
	CapacidadVendible      CapacidadVendibleAnalitica `json:"capacidad_vendible"`
	TarifaHoraReferencia   *int                       `json:"tarifa_hora_referencia,omitempty"`
	CoberturaPipelinePct   *float64                   `json:"cobertura_pipeline_pct,omitempty"`
	HorasPipelineEstimadas *float64                   `json:"horas_pipeline_estimadas,omitempty"`
	Sobrecapacidad         bool                       `json:"sobrecapacidad"`
}

type RentabilidadClienteAnalitica struct {
	PersonaID               int      `json:"persona_id"`
	Nombre                  string   `json:"nombre"`
	Organizacion            string   `json:"organizacion,omitempty"`
	TipoRelacion            string   `json:"tipo_relacion,omitempty"`
	ProyectosCount          int      `json:"proyectos_count"`
	Revenue                 int      `json:"revenue"`
	IngresosCount           int      `json:"ingresos_count"`
	PctRevenue              *float64 `json:"pct_revenue,omitempty"`
	MinutosEstimados        int      `json:"minutos_estimados"`
	MinutosReales           int      `json:"minutos_reales"`
	TareasTerminadas        int      `json:"tareas_terminadas"`
	TarifaHora              *int     `json:"tarifa_hora,omitempty"`
	TarifaHoraReal          *int     `json:"tarifa_hora_real,omitempty"`
	RatioEstimadoReal       *float64 `json:"ratio_estimado_real,omitempty"`
	OportunidadesGanadas    int      `json:"oportunidades_ganadas"`
	OportunidadesPerdidas   int      `json:"oportunidades_perdidas"`
	PipelineMonto           int      `json:"pipeline_monto"`
	TareasBloqueadasActivas int      `json:"tareas_bloqueadas_activas"`
}

type FriccionTercerosAnalitica struct {
	TotalTareasBloqueadas int                   `json:"total_tareas_bloqueadas"`
	TotalDiasAcumulados   int                   `json:"total_dias_acumulados"`
	PersonasBloqueando    int                   `json:"personas_bloqueando"`
	PorPersona            []FriccionPersonaItem `json:"por_persona"`
}

type FriccionPersonaItem struct {
	PersonaID        int      `json:"persona_id"`
	Nombre           string   `json:"nombre"`
	Organizacion     string   `json:"organizacion,omitempty"`
	TareasBloqueadas int      `json:"tareas_bloqueadas"`
	DiasAcumulados   int      `json:"dias_acumulados"`
	MaxDiasBloqueo   int      `json:"max_dias_bloqueo"`
	Proyectos        []string `json:"proyectos"`
}
