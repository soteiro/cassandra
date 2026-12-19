import { APIKey } from '../data/api-key.model';
import {
  buildAPIKeyRequest,
  formLevelsToScopes,
  keyStatus,
  permissionNames,
  projectNames,
  scopesToFormLevels,
} from './api-key.util';

const baseKey: APIKey = {
  id: 1,
  nombre: 'Asistente',
  prefijo: 'cass_mem_prefijo',
  scopes: ['memory:read'],
  proyecto_ids: [12, 99],
  fecha_creacion: '2026-10-18T12:00:00Z',
  expira_en: null,
  revocada_en: null,
  ultimo_uso: null,
};

describe('api-key.util', () => {
  it('computes key status for active, expired, and revoked keys', () => {
    const now = Date.parse('2026-12-01T00:00:00Z');
    expect(keyStatus(baseKey, now)).toBe('Activa');
    expect(keyStatus({ ...baseKey, expira_en: '2026-12-02T00:00:00Z' }, now)).toBe('Activa');
    expect(keyStatus({ ...baseKey, expira_en: '2026-12-01T00:00:00Z' }, now)).toBe('Vencida');
    expect(
      keyStatus(
        { ...baseKey, expira_en: '2026-12-01T00:00:00Z', revocada_en: '2026-11-01T00:00:00Z' },
        now,
      ),
    ).toBe('Revocada');
  });

  it('formats project and permission names in logical order', () => {
    expect(projectNames(baseKey, [{ id: 12, nombre: 'Cassandra' }])).toBe(
      'Cassandra, Proyecto #99',
    );
    expect(projectNames({ ...baseKey, todos_proyectos: true }, [])).toBe(
      'Todos, incluidos los futuros',
    );
    expect(
      permissionNames({
        ...baseKey,
        scopes: ['calendar:read', 'tasks:manage', 'memory:read'],
        todos_calendarios: true,
      }),
    ).toBe('Leer memoria, Cerrar y planificar tareas, Ver todo el calendario');
  });

  it('maps scopes to and from form levels', () => {
    expect(scopesToFormLevels(['memory:read', 'memory:write', 'tasks:create'])).toEqual({
      acceso: 'write',
      tareas: 'create',
      calendario: 'none',
    });
    expect(formLevelsToScopes('read', 'manage', 'read')).toEqual([
      'memory:read',
      'tasks:read',
      'tasks:create',
      'tasks:manage',
      'calendar:read',
    ]);
  });

  it('builds requests for bounded, global, and edited keys', () => {
    expect(
      buildAPIKeyRequest({
        nombre: 'Test',
        acceso: 'none',
        tareas: 'none',
        calendario: 'none',
        dias: '90',
        allProjects: true,
        selectedProjects: [],
        allCalendars: false,
        selectedCalendars: [],
      }),
    ).toBeNull();

    const now = Date.parse('2026-12-01T00:00:00Z');
    expect(
      buildAPIKeyRequest({
        nombre: '  PM Global  ',
        acceso: 'write',
        tareas: 'manage',
        calendario: 'read',
        dias: '30',
        allProjects: true,
        selectedProjects: [12],
        allCalendars: true,
        selectedCalendars: [3],
        now,
      }),
    ).toEqual({
      nombre: 'PM Global',
      scopes: [
        'memory:read',
        'memory:write',
        'tasks:read',
        'tasks:create',
        'tasks:manage',
        'calendar:read',
      ],
      proyecto_ids: [],
      todos_proyectos: true,
      todos_calendarios: true,
      expira_en: '2026-12-31T00:00:00.000Z',
    });

    expect(
      buildAPIKeyRequest({
        nombre: 'Editada',
        acceso: 'read',
        tareas: 'none',
        calendario: 'none',
        dias: 'keep',
        allProjects: false,
        selectedProjects: [12],
        allCalendars: true,
        selectedCalendars: [3],
        editingExpiry: '2099-01-01T00:00:00Z',
      }),
    ).toEqual({
      nombre: 'Editada',
      scopes: ['memory:read'],
      proyecto_ids: [12],
      expira_en: '2099-01-01T00:00:00Z',
    });
  });
});
