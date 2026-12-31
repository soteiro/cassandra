import {
  comparePersonas,
  esContactoEnfriandose,
  formatDiasSinContacto,
  fromDateTimeLocalValue,
  getInitials,
  getInteraccionTipoMeta,
  getSeguimientoInfo,
  getTipoRelacionMeta,
  safeExternalUrl,
  TIPO_RELACION_OPTIONS,
  toDateTimeLocalValue,
} from './crm.util';
import { PersonaResponse } from '../data/persona.model';

function persona(over: Partial<PersonaResponse>): PersonaResponse {
  return {
    id: 1,
    user_id: 1,
    nombre: 'Ana',
    fecha_creacion: '2026-01-01T00:00:00Z',
    eliminado: false,
    ...over,
  };
}

describe('crm.util', () => {
  it('maps tipo_relacion and interaccion tipo with safe defaults', () => {
    expect(getTipoRelacionMeta('cliente').label).toBe('Cliente');
    expect(getTipoRelacionMeta('ex_colega').value).toBe('ex_colega');
    expect(getTipoRelacionMeta('ex_colega').label).toBe('Ex-colega');
    expect(getTipoRelacionMeta('ex_colega').plural).toBe('Ex-colegas');
    expect(getTipoRelacionMeta('personal').value).toBe('personal');
    expect(getTipoRelacionMeta('personal').label).toBe('Personal');
    expect(getTipoRelacionMeta('personal').plural).toBe('Personal');
    expect(TIPO_RELACION_OPTIONS.map((o) => o.value)).toEqual([
      'prospecto',
      'cliente',
      'aliado',
      'ex_cliente',
      'ex_colega',
      'personal',
      'inactivo',
    ]);
    expect(getTipoRelacionMeta(undefined).value).toBe('prospecto');
    expect(getInteraccionTipoMeta('propuesta').label).toBe('Propuesta');
    expect(getInteraccionTipoMeta(undefined).value).toBe('otro');
  });

  it('extracts commercial initials safely', () => {
    expect(getInitials('Lucía Morales')).toBe('LM');
    expect(getInitials('Ada')).toBe('AD');
    expect(getInitials('   ')).toBe('?');
  });

  it('computes relative follow-up urgency against today', () => {
    const hoy = new Date(2026, 11, 29, 14, 0, 0); // 2026-12-29
    expect(getSeguimientoInfo(null, hoy)).toBeNull();
    expect(getSeguimientoInfo('invalida', hoy)).toBeNull();

    const vencido = getSeguimientoInfo('2026-12-26', hoy);
    expect(vencido?.urgencia).toBe('vencido');
    expect(vencido?.etiqueta).toBe('Vencido 3d');

    const hoyInfo = getSeguimientoInfo('2026-12-29', hoy);
    expect(hoyInfo?.urgencia).toBe('hoy');
    expect(hoyInfo?.etiqueta).toBe('Hoy');

    const manana = getSeguimientoInfo('2026-12-30', hoy);
    expect(manana?.urgencia).toBe('proximo');
    expect(manana?.etiqueta).toBe('Mañana');

    const futuro = getSeguimientoInfo('2027-01-03', hoy);
    expect(futuro?.urgencia).toBe('proximo');
    expect(futuro?.etiqueta).toBe('En 5d');
  });

  it('formats days without contact clearly', () => {
    expect(formatDiasSinContacto(null)).toBe('Sin contacto');
    expect(formatDiasSinContacto(0)).toBe('Hoy');
    expect(formatDiasSinContacto(1)).toBe('Hace 1d');
    expect(formatDiasSinContacto(9)).toBe('Hace 9d');
  });

  it('flags only active prospects/clients with >= 14 days without contact as cooling off', () => {
    expect(
      esContactoEnfriandose(persona({ tipo_relacion: 'prospecto', dias_sin_contacto: 14 })),
    ).toBe(true);
    expect(
      esContactoEnfriandose(persona({ tipo_relacion: 'cliente', dias_sin_contacto: 20 })),
    ).toBe(true);
    expect(
      esContactoEnfriandose(persona({ tipo_relacion: 'prospecto', dias_sin_contacto: 5 })),
    ).toBe(false);
    expect(
      esContactoEnfriandose(persona({ tipo_relacion: 'inactivo', dias_sin_contacto: 30 })),
    ).toBe(false);
    expect(esContactoEnfriandose(persona({ tipo_relacion: 'aliado', dias_sin_contacto: 30 }))).toBe(
      false,
    );
    expect(
      esContactoEnfriandose(persona({ tipo_relacion: 'ex_colega', dias_sin_contacto: 30 })),
    ).toBe(false);
    expect(
      esContactoEnfriandose(persona({ tipo_relacion: 'personal', dias_sin_contacto: 30 })),
    ).toBe(false);
  });

  it('compares personas by seguimiento, sin_contacto, recientes and nombre', () => {
    const hoy = new Date(2026, 11, 29, 12, 0, 0);
    const a = persona({
      id: 1,
      nombre: 'Zoe',
      proximo_seguimiento_fecha: '2026-12-27',
      dias_sin_contacto: 2,
    });
    const b = persona({
      id: 2,
      nombre: 'Ana',
      proximo_seguimiento_fecha: '2026-12-31',
      dias_sin_contacto: 20,
    });
    const c = persona({ id: 3, nombre: 'Bruno', dias_sin_contacto: null });

    expect(
      [b, c, a].sort((x, y) => comparePersonas(x, y, 'seguimiento', hoy)).map((p) => p.id),
    ).toEqual([1, 2, 3]);
    expect(
      [c, a, b].sort((x, y) => comparePersonas(x, y, 'sin_contacto', hoy)).map((p) => p.id),
    ).toEqual([2, 1, 3]);
    expect([a, c, b].sort((x, y) => comparePersonas(x, y, 'nombre', hoy)).map((p) => p.id)).toEqual(
      [2, 3, 1],
    );
  });

  it('converts datetime-local values roundtrip', () => {
    const local = toDateTimeLocalValue(new Date(2026, 11, 29, 9, 5));
    expect(local).toBe('2026-12-29T09:05');
    expect(fromDateTimeLocalValue('')).toBeUndefined();
    const iso = fromDateTimeLocalValue(local);
    expect(iso).toBeDefined();
    expect(toDateTimeLocalValue(iso)).toBe(local);
  });

  it('validates external URLs safely', () => {
    expect(safeExternalUrl('https://linkedin.com/in/ana')).toBe('https://linkedin.com/in/ana');
    expect(safeExternalUrl('linkedin.com/in/ana')).toBe('https://linkedin.com/in/ana');
    expect(safeExternalUrl('javascript:alert(1)')).toBeNull();
    expect(safeExternalUrl('')).toBeNull();
  });
});
