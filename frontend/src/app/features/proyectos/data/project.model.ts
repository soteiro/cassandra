export type ProjectEstado =
  | 'Idea'
  | 'No Listado'
  | 'Pendiente'
  | 'En Proceso'
  | 'Pausado'
  | 'Mantenimiento'
  | 'Legacy'
  | 'Completado'
  | 'Cancelado';

export type ProjectPrioridad = 'Baja' | 'Media' | 'Alta' | 'Critica';

export interface Project {
  id: number;
  nombre: string;
  descripcion: string;
  comentario: string;
  estado: ProjectEstado | string;
  por_que: string;
  para_que: string;
  criterio_finalizacion: string;
  premortem?: string;
  prioridad: ProjectPrioridad | string;
  fecha_limite?: string;
  fecha_inicio?: string;
  user_id: number;
  fecha_creacion: string;
  fecha_terminado?: string | null;
  proyecto_padre_id?: number | null;
  subproyectos_count?: number;
  nombre_padre?: string;
  fecha_actualizacion?: string;
  /** Último evento del proyecto o de lo que cuelga de él. */
  ultima_actividad?: string;
}

export interface ProjectRequest {
  nombre: string;
  descripcion: string;
  comentario: string;
  estado?: ProjectEstado | string;
  por_que: string;
  para_que: string;
  criterio_finalizacion: string;
  premortem?: string;
  prioridad: string;
  fecha_limite?: string;
  fecha_inicio?: string;
  user_id?: number;
  proyecto_padre_id?: number | null;
}

export interface ProjectResponse {
  id: number;
  nombre: string;
  descripcion: string;
  comentario: string;
  fecha_creacion: string;
  fecha_terminado?: string | null;
  estado: string;
  por_que: string;
  para_que: string;
  criterio_finalizacion: string;
  premortem?: string;
  prioridad: string;
  fecha_limite?: string;
  fecha_inicio?: string;
  proyecto_padre_id?: number | null;
  subproyectos_count?: number;
  nombre_padre?: string;
  fecha_actualizacion?: string;
  /** Último evento del proyecto o de lo que cuelga de él. */
  ultima_actividad?: string;
}

export interface ProjectUpdateRequest {
  nombre?: string;
  descripcion?: string;
  comentario?: string;
  estado?: string;
  por_que?: string;
  para_que?: string;
  criterio_finalizacion?: string;
  premortem?: string;
  prioridad?: string;
  fecha_limite?: string;
  fecha_inicio?: string;
  proyecto_padre_id?: number | null;
  /** true quita la fecha al actualizar. */
  clear_fecha_inicio?: boolean;
  clear_fecha_limite?: boolean;
}
