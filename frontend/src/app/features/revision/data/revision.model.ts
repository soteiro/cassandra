export interface TareaEstancada {
  id: number;
  nombre: string;
  estado: string;
  prioridad: string;
  proyecto_id: number;
  proyecto_nombre: string;
  tarea_padre_id?: number;
  fecha_actualizacion: string;
  dias_sin_cambios: number;
  revisiones_sin_avance?: number;
}

export interface ResumenRevision {
  terminadas?: number;
  creadas?: number;
  estancadas?: number;
  decisiones?: Record<string, number>;
  tareas_siguen_ids?: number[];
  proyectos_revisados?: number;
  proyectos_pausados?: number;
}

export interface Revision {
  id: number;
  nota: string;
  resumen: ResumenRevision;
  fecha_creacion: string;
}

export interface FlujoSemana {
  desde: string;
  hasta: string;
  creadas: number;
  terminadas: number;
  stock_abierto: number;
}

export interface TareaWIPAntigua {
  id: number;
  nombre: string;
  proyecto_id: number;
  proyecto_nombre: string;
  prioridad: string;
  dias_en_curso: number;
}

export interface PulsoWIP {
  en_curso: number;
  limite_en_curso: number;
  mas_antiguas: TareaWIPAntigua[];
}

export interface PulsoCapacidad14d {
  minutos_libres: number;
  minutos_estimados_pendientes: number;
  tareas_sin_estimacion: number;
}

export interface EsfuerzoProyectoSem {
  proyecto_id: number;
  nombre: string;
  prioridad: string;
  terminadas_semana: number;
  minutos_bloques_semana: number;
}

export interface PulsoRevision {
  flujo_semanal: FlujoSemana[];
  wip: PulsoWIP;
  capacidad_14d: PulsoCapacidad14d;
  esfuerzo_proyectos: EsfuerzoProyectoSem[];
}
