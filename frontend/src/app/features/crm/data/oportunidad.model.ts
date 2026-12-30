export type OportunidadEtapa =
  'exploracion' | 'propuesta_enviada' | 'negociacion' | 'ganada' | 'perdida' | 'descartada';

export type MotivoCierre =
  | ''
  | 'sin_seguimiento'
  | 'tarde_en_cotizar'
  | 'precio'
  | 'alcance'
  | 'eligieron_otro'
  | 'mal_fit'
  | 'timing'
  | 'valor_propuesta'
  | 'confianza_referido'
  | 'otro';

export interface OportunidadRequest {
  persona_id: number;
  proyecto_id?: number | null;
  titulo: string;
  etapa?: OportunidadEtapa;
  monto_estimado?: number;
  origen?: string;
  proximo_seguimiento_fecha?: string | null;
  proximo_seguimiento_nota?: string;
  motivo_cierre?: MotivoCierre;
  aprendizaje_cierre?: string;
  notas?: string;
  fecha_inicio?: string;
  fecha_propuesta?: string | null;
  fecha_cierre?: string | null;
}

export interface OportunidadResponse {
  id: number;
  user_id: number;
  persona_id: number;
  persona_nombre: string;
  persona_organizacion?: string;
  proyecto_id?: number | null;
  proyecto_nombre?: string | null;
  titulo: string;
  etapa: OportunidadEtapa;
  monto_estimado: number;
  origen?: string;
  proximo_seguimiento_fecha?: string | null;
  proximo_seguimiento_nota?: string;
  motivo_cierre?: MotivoCierre;
  aprendizaje_cierre?: string;
  notas?: string;
  fecha_inicio: string;
  fecha_propuesta?: string | null;
  fecha_cierre?: string | null;
  fecha_etapa: string;
  dias_en_etapa: number;
  dias_ciclo: number;
  fecha_creacion: string;
  fecha_actualizacion?: string | null;
  eliminado: boolean;
}

export interface OportunidadUpdateRequest {
  persona_id?: number;
  proyecto_id?: number | null;
  clear_proyecto_id?: boolean;
  titulo?: string;
  etapa?: OportunidadEtapa;
  monto_estimado?: number;
  origen?: string;
  proximo_seguimiento_fecha?: string | null;
  clear_proximo_seguimiento_fecha?: boolean;
  proximo_seguimiento_nota?: string;
  motivo_cierre?: MotivoCierre;
  aprendizaje_cierre?: string;
  notas?: string;
  fecha_inicio?: string;
  fecha_propuesta?: string | null;
  clear_fecha_propuesta?: boolean;
  fecha_cierre?: string | null;
  clear_fecha_cierre?: boolean;
}
