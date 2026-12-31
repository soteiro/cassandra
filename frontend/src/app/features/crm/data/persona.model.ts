export type PersonaTipoRelacion =
  'prospecto' | 'cliente' | 'aliado' | 'ex_cliente' | 'ex_colega' | 'personal' | 'inactivo';

export interface Persona {
  id: number;
  user_id: number;
  nombre: string;
  alias?: string;
  entorno?: string;
  informacion?: string;
  organizacion?: string;
  empresa_id?: number | null;
  cargo?: string;
  email?: string;
  telefono?: string;
  enlace?: string;
  tipo_relacion?: PersonaTipoRelacion;
  origen?: string;
  proximo_seguimiento_fecha?: string | null;
  proximo_seguimiento_nota?: string;
  fecha_creacion: string;
  eliminado: boolean;
  es_yo?: boolean;
}

export interface PersonaRequest {
  nombre: string;
  alias?: string;
  entorno?: string;
  informacion?: string;
  organizacion?: string;
  empresa_id?: number | null;
  cargo?: string;
  email?: string;
  telefono?: string;
  enlace?: string;
  tipo_relacion?: PersonaTipoRelacion;
  origen?: string;
  proximo_seguimiento_fecha?: string | null;
  proximo_seguimiento_nota?: string;
  user_id?: number;
  es_yo?: boolean;
}

export interface PersonaResponse {
  id: number;
  user_id: number;
  nombre: string;
  alias?: string;
  entorno?: string;
  informacion?: string;
  organizacion?: string;
  empresa_id?: number | null;
  cargo?: string;
  email?: string;
  telefono?: string;
  enlace?: string;
  tipo_relacion?: PersonaTipoRelacion;
  origen?: string;
  proximo_seguimiento_fecha?: string | null;
  proximo_seguimiento_nota?: string;
  ultima_interaccion?: string | null;
  dias_sin_contacto?: number | null;
  total_interacciones?: number;
  fecha_creacion: string;
  eliminado: boolean;
  es_yo?: boolean;
}

export interface PersonaUpdateRequest {
  nombre?: string;
  alias?: string;
  entorno?: string;
  informacion?: string;
  organizacion?: string;
  empresa_id?: number | null;
  clear_empresa_id?: boolean;
  cargo?: string;
  email?: string;
  telefono?: string;
  enlace?: string;
  tipo_relacion?: PersonaTipoRelacion;
  origen?: string;
  proximo_seguimiento_fecha?: string | null;
  clear_proximo_seguimiento_fecha?: boolean;
  proximo_seguimiento_nota?: string;
  eliminado?: boolean;
  es_yo?: boolean;
}
