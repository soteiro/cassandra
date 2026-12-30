export type RangoPreset = '1d' | '7d' | '14d' | '30d' | 'personalizado';

export type DominioAnaliticas = 'tareas' | 'finanzas' | 'comercial';

export type PeriodoRentabilidad = 'mes' | '3m' | '6m' | 'anio' | 'historico';

export interface FiltroRentabilidad {
  periodo: PeriodoRentabilidad;
  anio?: number;
  mes?: number;
  soloCobrados?: boolean;
}

export interface FiltroAnaliticas {
  rango: RangoPreset;
  desde?: string;
  hasta?: string;
  finanzasAnio?: number;
  finanzasMes?: number;
}

export interface AnaliticasResumen {
  desde: string;
  hasta: string;
  dias: number;
  granularidad: 'bloque4h' | 'dia' | 'semana';
  tareas: AnaliticasTareas;
  logs_memoria: AnaliticasLogsMemoria;
  proyectos: EsfuerzoProyectoAnalitica[];
  finanzas: AnaliticasFinanzas;
}

export interface AnaliticasTareas {
  creadas: number;
  terminadas: number;
  balance_neto: number;
  stock_abierto: number;
  estancadas_total: number;
  serie: PuntoSerieTareas[];
  wip: AnaliticasWIP;
  capacidad_14d: AnaliticasCapacidad;
  calibracion: AnaliticasCalibracion;
}

export interface PuntoSerieTareas {
  etiqueta: string;
  desde: string;
  hasta: string;
  creadas: number;
  terminadas: number;
  stock_abierto: number;
}

export interface AnaliticasWIP {
  en_curso: number;
  limite_en_curso: number;
  mas_antiguas: TareaWIPAntigua[];
}

export interface TareaWIPAntigua {
  id: number;
  nombre: string;
  proyecto_id: number;
  proyecto_nombre: string;
  prioridad: string;
  dias_en_curso: number;
}

export interface AnaliticasCapacidad {
  minutos_libres: number;
  minutos_estimados_pendientes: number;
  tareas_sin_estimacion: number;
}

export interface AnaliticasCalibracion {
  tareas_comparables: number;
  minutos_estimados: number;
  minutos_reales: number;
  desviacion_min: number;
  ratio_pct?: number;
  subestimadas: number;
  exactas: number;
  sobreestimadas: number;
  recientes: TareaCalibracion[];
}

export interface TareaCalibracion {
  id: number;
  nombre: string;
  proyecto_id: number;
  proyecto_nombre: string;
  estimacion_min: number;
  tiempo_real_min: number;
  desviacion_min: number;
}

export interface AnaliticasLogsMemoria {
  total_movimientos: number;
  movimientos_agente: number;
  movimientos_manuales: number;
  proyectos_con_movimiento: number;
  serie: PuntoSerieLogs[];
  recientes: LogActividadReciente[];
}

export interface PuntoSerieLogs {
  etiqueta: string;
  desde: string;
  hasta: string;
  agente: number;
  manual: number;
}

export interface LogActividadReciente {
  id: number;
  proyecto_id: number;
  proyecto_nombre: string;
  titulo: string;
  gestionado: boolean;
  fecha_actualizacion: string;
}

export interface EsfuerzoProyectoAnalitica {
  proyecto_id: number;
  nombre: string;
  estado: string;
  prioridad: string;
  tareas_abiertas: number;
  tareas_terminadas_periodo: number;
  minutos_estimados_periodo: number;
  minutos_reales_periodo: number;
  minutos_bloques_periodo: number;
  logs_agente_periodo: number;
  logs_manuales_periodo: number;
  ultima_actividad?: string;
  desalineado: boolean;
}

export interface AnaliticasFinanzas {
  anio: number;
  mes: number;
  meses_etiqueta: string;
  periodo_total: FinanzasResumenAnalitica;
  evolucion_6m: FinanzasMesAnalitica[];
  por_grupo: FinanzasDesgloseItem[];
  por_banco: FinanzasDesgloseItem[];
}

export interface FinanzasResumenAnalitica {
  total_ingresos: number;
  total_egresos: number;
  balance: number;
  tasa_ahorro_pct?: number;
  egresos_completados: number;
  egresos_pendientes: number;
  items_total: number;
}

export interface FinanzasMesAnalitica {
  anio: number;
  mes: number;
  etiqueta: string;
  ingresos: number;
  egresos: number;
  balance: number;
  egresos_completados: number;
  egresos_pendientes: number;
}

export interface FinanzasDesgloseItem {
  id?: number;
  nombre: string;
  tipo?: string;
  monto: number;
  porcentaje: number;
  items: number;
}

export interface RentabilidadResumen {
  periodo: PeriodoRentabilidad;
  anio: number;
  mes: number;
  etiqueta: string;
  solo_cobrados: boolean;
  revenue_total: number;
  revenue_atribuido: number;
  revenue_sin_proyecto: number;
  minutos_totales: number;
  minutos_con_revenue: number;
  minutos_sin_revenue: number;
  minutos_reales_totales: number;
  minutos_reales_con_revenue: number;
  pct_tiempo_con_revenue?: number;
  pct_tiempo_sin_revenue?: number;
  tarifa_hora_facturable?: number;
  tarifa_hora_global?: number;
  tarifa_hora_facturable_real?: number;
  tarifa_hora_global_real?: number;
  ratio_estimado_real_facturable?: number;
  ratio_estimado_real_global?: number;
  egresos_periodo: number;
  minutos_equilibrio?: number;
  minutos_superavit_equilibrio?: number;
  pct_equilibrio_cubierto?: number;
  capacidad_vendible: CapacidadVendibleAnalitica;
  con_revenue: RentabilidadProyecto[];
  sin_revenue: RentabilidadProyecto[];
}

export interface CapacidadVendibleAnalitica {
  dias: number;
  tiene_horario_base: boolean;
  minutos_libres_30d: number;
  pct_reserva_internos: number;
  minutos_vendibles_netos_30d: number;
  revenue_potencial_bruto?: number;
  revenue_potencial_neto?: number;
}

export interface RentabilidadProyecto {
  proyecto_id: number;
  nombre: string;
  estado: string;
  revenue: number;
  ingresos_count: number;
  minutos_estimados: number;
  minutos_reales: number;
  tareas_terminadas: number;
  tareas_con_estimacion: number;
  tareas_sin_estimacion: number;
  tareas_con_tiempo_real: number;
  tarifa_hora?: number;
  tarifa_hora_real?: number;
  ratio_estimado_real?: number;
  movimientos_agente: number;
  pct_revenue?: number;
  pct_tiempo?: number;
}

export interface ComercialResumen {
  periodo: PeriodoRentabilidad;
  anio: number;
  mes: number;
  etiqueta: string;
  solo_cobrados: boolean;
  embudo: EmbudoComercialAnalitica;
  pipeline_capacidad: PipelineCapacidadAnalitica;
  revenue_clientes_total: number;
  concentracion_top1_pct?: number;
  clientes: RentabilidadClienteAnalitica[];
  friccion_terceros: FriccionTercerosAnalitica;
}

export interface EmbudoComercialAnalitica {
  oportunidades_creadas: number;
  activas_total: number;
  activas_en_propuesta: number;
  activas_en_negociacion: number;
  enfriandose_count: number;
  ganadas: number;
  perdidas: number;
  descartadas: number;
  monto_ganado: number;
  monto_perdido: number;
  pipeline_activo_monto: number;
  tasa_cierre_pct?: number;
  ciclo_promedio_dias?: number;
  ciclo_propuesta_dias?: number;
  ciclo_decision_dias?: number;
  por_origen: OrigenComercialAnalitica[];
  motivos_perdida: MotivoCierreAnalitica[];
  motivos_ganancia: MotivoCierreAnalitica[];
  aprendizajes_recientes: AprendizajeCierreItem[];
}

export interface OrigenComercialAnalitica {
  origen: string;
  creadas: number;
  ganadas: number;
  perdidas: number;
  descartadas: number;
  activas: number;
  tasa_cierre_pct?: number;
  monto_ganado: number;
  pipeline_monto: number;
}

export interface MotivoCierreAnalitica {
  motivo: string;
  cantidad: number;
  porcentaje: number;
  monto_asociado: number;
}

export interface AprendizajeCierreItem {
  oportunidad_id: number;
  titulo: string;
  persona_id: number;
  persona_nombre: string;
  etapa: string;
  motivo_cierre: string;
  aprendizaje_cierre: string;
  monto_estimado: number;
  fecha_cierre: string;
  dias_ciclo: number;
}

export interface PipelineCapacidadAnalitica {
  pipeline_activo_monto: number;
  oportunidades_activas: number;
  capacidad_vendible: CapacidadVendibleAnalitica;
  tarifa_hora_referencia?: number;
  cobertura_pipeline_pct?: number;
  horas_pipeline_estimadas?: number;
  sobrecapacidad: boolean;
}

export interface RentabilidadClienteAnalitica {
  persona_id: number;
  nombre: string;
  organizacion?: string;
  tipo_relacion?: string;
  proyectos_count: number;
  revenue: number;
  ingresos_count: number;
  pct_revenue?: number;
  minutos_estimados: number;
  minutos_reales: number;
  tareas_terminadas: number;
  tarifa_hora?: number;
  tarifa_hora_real?: number;
  ratio_estimado_real?: number;
  oportunidades_ganadas: number;
  oportunidades_perdidas: number;
  pipeline_monto: number;
  tareas_bloqueadas_activas: number;
}

export interface FriccionTercerosAnalitica {
  total_tareas_bloqueadas: number;
  total_dias_acumulados: number;
  personas_bloqueando: number;
  por_persona: FriccionPersonaItem[];
}

export interface FriccionPersonaItem {
  persona_id: number;
  nombre: string;
  organizacion?: string;
  tareas_bloqueadas: number;
  dias_acumulados: number;
  max_dias_bloqueo: number;
  proyectos: string[];
}
