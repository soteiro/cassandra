import { APIKey, APIKeyScope, CreateAPIKeyRequest } from '../data/api-key.model';

export type APIKeyStatus = 'Activa' | 'Revocada' | 'Vencida';
export type APIKeyMemoryAccess = 'none' | 'read' | 'write';
export type APIKeyTaskAccess = 'none' | 'read' | 'create' | 'manage';
export type APIKeyCalendarAccess = 'none' | 'read';

export interface APIKeyFormLevels {
  acceso: APIKeyMemoryAccess;
  tareas: APIKeyTaskAccess;
  calendario: APIKeyCalendarAccess;
}

export interface BuildAPIKeyRequestParams {
  nombre: string;
  acceso: string;
  tareas: string;
  calendario: string;
  dias: string;
  allProjects: boolean;
  selectedProjects: readonly number[];
  allCalendars: boolean;
  selectedCalendars: readonly number[];
  editingExpiry?: string | null;
  now?: number;
}

export function keyStatus(key: APIKey, now = Date.now()): APIKeyStatus {
  if (key.revocada_en) return 'Revocada';
  return key.expira_en && new Date(key.expira_en).getTime() <= now ? 'Vencida' : 'Activa';
}

export function projectNames(
  key: APIKey,
  projects: readonly { id: number; nombre: string }[],
): string {
  if (key.todos_proyectos) return 'Todos, incluidos los futuros';
  return key.proyecto_ids
    .map((id) => projects.find((project) => project.id === id)?.nombre ?? `Proyecto #${id}`)
    .join(', ');
}

export function permissionNames(key: APIKey): string {
  const names: Record<APIKeyScope, string> = {
    'memory:read': 'Leer memoria',
    'memory:write': 'Guardar memoria',
    'tasks:read': 'Leer tareas',
    'tasks:create': 'Crear tareas',
    'tasks:manage': 'Cerrar y planificar tareas',
    'calendar:read': key.todos_calendarios ? 'Ver todo el calendario' : 'Ver calendario',
  };
  // Orden lógico (memoria, tareas, calendario), no el alfabético del servidor.
  return (Object.keys(names) as APIKeyScope[])
    .filter((scope) => key.scopes.includes(scope))
    .map((scope) => names[scope])
    .join(', ');
}

function normalizeSearchText(value: string): string {
  return value
    .trim()
    .toLowerCase()
    .normalize('NFD')
    .replace(/[\u0300-\u036f]/g, '');
}

export function filterAPIKeys(
  keys: readonly APIKey[],
  query: string,
  projects: readonly { id: number; nombre: string }[],
): APIKey[] {
  const normalized = normalizeSearchText(query);
  if (!normalized) return [...keys];

  return keys.filter((key) => {
    const haystack = [
      key.nombre,
      key.prefijo,
      projectNames(key, projects),
      key.todos_proyectos ? 'global' : '',
      permissionNames(key),
      ...key.scopes,
    ];
    return haystack.some((field) => normalizeSearchText(field).includes(normalized));
  });
}

export function scopesToFormLevels(scopes: readonly APIKeyScope[]): APIKeyFormLevels {
  const has = (scope: APIKeyScope) => scopes.includes(scope);
  return {
    acceso: has('memory:write') ? 'write' : has('memory:read') ? 'read' : 'none',
    tareas: has('tasks:manage')
      ? 'manage'
      : has('tasks:create')
        ? 'create'
        : has('tasks:read')
          ? 'read'
          : 'none',
    calendario: has('calendar:read') ? 'read' : 'none',
  };
}

export function formLevelsToScopes(
  acceso: string,
  tareas: string,
  calendario: string,
): APIKeyScope[] {
  const scopes: APIKeyScope[] = [];
  if (acceso === 'read' || acceso === 'write') scopes.push('memory:read');
  if (acceso === 'write') scopes.push('memory:write');
  if (tareas !== 'none') scopes.push('tasks:read');
  if (tareas === 'create' || tareas === 'manage') scopes.push('tasks:create');
  if (tareas === 'manage') scopes.push('tasks:manage');
  if (calendario === 'read') scopes.push('calendar:read');
  return scopes;
}

export function buildAPIKeyRequest(params: BuildAPIKeyRequestParams): CreateAPIKeyRequest | null {
  const scopes = formLevelsToScopes(params.acceso, params.tareas, params.calendario);
  if (scopes.length === 0) return null;

  const request: CreateAPIKeyRequest = {
    nombre: params.nombre.trim(),
    scopes,
    proyecto_ids: params.allProjects ? [] : [...params.selectedProjects],
  };
  if (params.allProjects) request.todos_proyectos = true;
  if (params.calendario === 'read') {
    if (params.allCalendars) request.todos_calendarios = true;
    else request.calendario_ids = [...params.selectedCalendars];
  }

  const now = params.now ?? Date.now();
  if (params.dias === 'keep') {
    if (params.editingExpiry) request.expira_en = params.editingExpiry;
  } else if (params.dias !== 'never') {
    request.expira_en = new Date(now + Number(params.dias) * 86_400_000).toISOString();
  }
  return request;
}
