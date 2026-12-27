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
	Periodo              string                     `json:"periodo"` // mes | 3m | 6m | anio | historico
	Anio                 int                        `json:"anio"`
	Mes                  int                        `json:"mes"`
	Etiqueta             string                     `json:"etiqueta"`
	SoloCobrados         bool                       `json:"solo_cobrados"`
	RevenueTotal         int                        `json:"revenue_total"`
	RevenueAtribuido     int                        `json:"revenue_atribuido"`
	RevenueSinProyecto   int                        `json:"revenue_sin_proyecto"`
	MinutosTotales       int                        `json:"minutos_totales"`
	MinutosConRevenue    int                        `json:"minutos_con_revenue"`
	MinutosSinRevenue    int                        `json:"minutos_sin_revenue"`
	PctTiempoConRevenue  *float64                   `json:"pct_tiempo_con_revenue,omitempty"`
	PctTiempoSinRevenue  *float64                   `json:"pct_tiempo_sin_revenue,omitempty"`
	TarifaHoraFacturable *int                       `json:"tarifa_hora_facturable,omitempty"`
	TarifaHoraGlobal     *int                       `json:"tarifa_hora_global,omitempty"`
	CapacidadVendible    CapacidadVendibleAnalitica `json:"capacidad_vendible"`
	ConRevenue           []RentabilidadProyecto     `json:"con_revenue"`
	SinRevenue           []RentabilidadProyecto     `json:"sin_revenue"`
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
	Periodo                    string                 `json:"periodo"` // mes | 3m | 6m | anio | historico
	Anio                       int                    `json:"anio"`
	Mes                        int                    `json:"mes"`
	Etiqueta                   string                 `json:"etiqueta"`
	SoloCobrados               bool                   `json:"solo_cobrados"`
	RevenueTotal               int                    `json:"revenue_total"`
	RevenueAtribuido           int                    `json:"revenue_atribuido"`
	RevenueSinProyecto         int                    `json:"revenue_sin_proyecto"`
	MinutosTotales             int                    `json:"minutos_totales"`
	MinutosConRevenue          int                    `json:"minutos_con_revenue"`
	MinutosSinRevenue          int                    `json:"minutos_sin_revenue"`
	PctTiempoConRevenue        *float64               `json:"pct_tiempo_con_revenue,omitempty"`
	PctTiempoSinRevenue        *float64               `json:"pct_tiempo_sin_revenue,omitempty"`
	TarifaHoraFacturable       *int                   `json:"tarifa_hora_facturable,omitempty"`
	TarifaHoraGlobal           *int                   `json:"tarifa_hora_global,omitempty"`
	EgresosPeriodo             int                    `json:"egresos_periodo"`
	MinutosEquilibrio          *int                   `json:"minutos_equilibrio,omitempty"`
	MinutosSuperavitEquilibrio *int                   `json:"minutos_superavit_equilibrio,omitempty"`
	PctEquilibrioCubierto      *float64               `json:"pct_equilibrio_cubierto,omitempty"`
	ConRevenue                 []RentabilidadProyecto `json:"con_revenue"`
	SinRevenue                 []RentabilidadProyecto `json:"sin_revenue"`
}

type RentabilidadProyecto struct {
	ProyectoID          int      `json:"proyecto_id"`
	Nombre              string   `json:"nombre"`
	Estado              string   `json:"estado"`
	Revenue             int      `json:"revenue"`
	IngresosCount       int      `json:"ingresos_count"`
	MinutosEstimados    int      `json:"minutos_estimados"`
	TareasTerminadas    int      `json:"tareas_terminadas"`
	TareasConEstimacion int      `json:"tareas_con_estimacion"`
	TareasSinEstimacion int      `json:"tareas_sin_estimacion"`
	TarifaHora          *int     `json:"tarifa_hora,omitempty"`
	PctRevenue          *float64 `json:"pct_revenue,omitempty"`
	PctTiempo           *float64 `json:"pct_tiempo,omitempty"`
}
