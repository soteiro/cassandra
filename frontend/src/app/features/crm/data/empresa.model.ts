export interface Empresa {
  id: number;
  user_id: number;
  nombre: string;
  fecha_creacion: string;
  fecha_actualizacion: string;
  eliminado: boolean;
}

export interface EmpresaRequest {
  nombre: string;
}

export interface EmpresaUpdateRequest {
  nombre: string;
}

export interface EmpresaResponse {
  id: number;
  user_id: number;
  nombre: string;
  total_contactos: number;
  fecha_creacion: string;
  fecha_actualizacion: string;
  eliminado: boolean;
}
