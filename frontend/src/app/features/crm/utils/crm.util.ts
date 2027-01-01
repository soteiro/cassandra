import { PersonaResponse, PersonaTipoRelacion } from '../data/persona.model';
import { InteraccionTipo } from '../data/interaccion.model';
import { MotivoCierre, OportunidadEtapa, OportunidadResponse } from '../data/oportunidad.model';

export interface TipoRelacionOption {
  value: PersonaTipoRelacion;
  label: string;
  plural: string;
  badgeClass: string;
}

export const TIPO_RELACION_OPTIONS: readonly TipoRelacionOption[] = [
  {
    value: 'prospecto',
    label: 'Prospecto',
    plural: 'Prospectos',
    badgeClass: 'bg-warning/15 text-warning-emphasis border-warning/30',
  },
  {
    value: 'cliente',
    label: 'Cliente',
    plural: 'Clientes',
    badgeClass: 'bg-positive/15 text-positive-text border-positive/30',
  },
  {
    value: 'aliado',
    label: 'Aliado',
    plural: 'Aliados',
    badgeClass: 'bg-info/15 text-info-emphasis border-info/30',
  },
  {
    value: 'ex_cliente',
    label: 'Ex-cliente',
    plural: 'Ex-clientes',
    badgeClass: 'bg-insight/15 text-insight-emphasis border-insight/30',
  },
  {
    value: 'ex_colega',
    label: 'Ex-colega',
    plural: 'Ex-colegas',
    badgeClass: 'bg-learning/15 text-learning-text border-learning/30',
  },
  {
    value: 'personal',
    label: 'Personal',
    plural: 'Personal',
    badgeClass: 'bg-personal/15 text-personal-text border-personal/30',
  },
  {
    value: 'inactivo',
    label: 'Inactivo',
    plural: 'Inactivos',
    badgeClass: 'bg-surface-border/60 text-text-muted border-surface-border',
  },
];

export const ORIGEN_SUGGESTIONS: readonly string[] = [
  'Referido',
  'LinkedIn',
  'Contacto previo',
  'Web',
  'Evento',
  'Outreach',
  'Otro',
];

export interface InteraccionTipoOption {
  value: InteraccionTipo;
  label: string;
  badgeClass: string;
}

export const INTERACCION_TIPO_OPTIONS: readonly InteraccionTipoOption[] = [
  {
    value: 'call',
    label: 'Llamada',
    badgeClass: 'bg-info/15 text-info-emphasis border-info/30',
  },
  {
    value: 'reunion',
    label: 'Reunión',
    badgeClass: 'bg-insight/15 text-insight-emphasis border-insight/30',
  },
  {
    value: 'whatsapp',
    label: 'WhatsApp',
    badgeClass: 'bg-positive/15 text-positive-text border-positive/30',
  },
  {
    value: 'email',
    label: 'Email',
    badgeClass: 'bg-primary/15 text-primary-text border-primary/30',
  },
  {
    value: 'propuesta',
    label: 'Propuesta',
    badgeClass: 'bg-warning/15 text-warning-emphasis border-warning/30',
  },
  {
    value: 'otro',
    label: 'Otro',
    badgeClass: 'bg-surface-border/60 text-text-muted border-surface-border',
  },
];

/** Días sin contacto a partir de los cuales un prospecto o cliente se considera enfriándose. */
export const DIAS_ENFRIANDOSE = 14;

export type SeguimientoUrgencia = 'vencido' | 'hoy' | 'proximo';
export type CrmSortOption = 'seguimiento' | 'sin_contacto' | 'recientes' | 'nombre';

export interface SeguimientoInfo {
  urgencia: SeguimientoUrgencia;
  diasDiferencia: number;
  etiqueta: string;
  badgeClass: string;
}

export function getTipoRelacionMeta(
  tipo?: PersonaTipoRelacion | string | null,
): TipoRelacionOption {
  return TIPO_RELACION_OPTIONS.find((opt) => opt.value === tipo) ?? TIPO_RELACION_OPTIONS[0];
}

export function getInteraccionTipoMeta(
  tipo?: InteraccionTipo | string | null,
): InteraccionTipoOption {
  return (
    INTERACCION_TIPO_OPTIONS.find((opt) => opt.value === tipo) ??
    INTERACCION_TIPO_OPTIONS[INTERACCION_TIPO_OPTIONS.length - 1]
  );
}

/** Iniciales limpias (1-2 letras) para avatares comerciales sin imágenes externas. */
export function getInitials(nombre?: string | null): string {
  const parts = (nombre ?? '').trim().split(/\s+/).filter(Boolean);
  if (parts.length === 0) return '?';
  if (parts.length === 1) return parts[0].slice(0, 2).toUpperCase();
  return `${parts[0][0]}${parts[parts.length - 1][0]}`.toUpperCase();
}

/** Calcula el estado relativo del próximo seguimiento usando la fecha local calendario. */
export function getSeguimientoInfo(
  fechaYMD?: string | null,
  hoy: Date = new Date(),
): SeguimientoInfo | null {
  if (!fechaYMD) return null;
  const match = /^(\d{4})-(\d{2})-(\d{2})$/.exec(fechaYMD.trim());
  if (!match) return null;

  const targetUtc = Date.UTC(Number(match[1]), Number(match[2]) - 1, Number(match[3]));
  const todayUtc = Date.UTC(hoy.getFullYear(), hoy.getMonth(), hoy.getDate());
  const diffDays = Math.round((targetUtc - todayUtc) / 86_400_000);

  if (diffDays < 0) {
    const atraso = Math.abs(diffDays);
    return {
      urgencia: 'vencido',
      diasDiferencia: diffDays,
      etiqueta: atraso === 1 ? 'Vencido 1d' : `Vencido ${atraso}d`,
      badgeClass: 'bg-danger/15 text-danger border-danger/35',
    };
  }
  if (diffDays === 0) {
    return {
      urgencia: 'hoy',
      diasDiferencia: 0,
      etiqueta: 'Hoy',
      badgeClass: 'bg-warning/15 text-warning-emphasis border-warning/35',
    };
  }
  return {
    urgencia: 'proximo',
    diasDiferencia: diffDays,
    etiqueta: diffDays === 1 ? 'Mañana' : `En ${diffDays}d`,
    badgeClass: 'bg-info/15 text-info-emphasis border-info/30',
  };
}

export function formatDiasSinContacto(dias?: number | null): string {
  if (dias === null || dias === undefined) return 'Sin contacto';
  if (dias <= 0) return 'Hoy';
  if (dias === 1) return 'Hace 1d';
  return `Hace ${dias}d`;
}

export function esContactoEnfriandose(persona: PersonaResponse): boolean {
  const tipo = persona.tipo_relacion ?? 'prospecto';
  if (tipo !== 'prospecto' && tipo !== 'cliente') return false;
  return (
    persona.dias_sin_contacto !== null &&
    persona.dias_sin_contacto !== undefined &&
    persona.dias_sin_contacto >= DIAS_ENFRIANDOSE
  );
}

/** Compara dos contactos según el criterio comercial elegido. */
export function comparePersonas(
  a: PersonaResponse,
  b: PersonaResponse,
  sort: CrmSortOption,
  hoy: Date = new Date(),
): number {
  const createdDesc = () => {
    const da = a.fecha_creacion ? new Date(a.fecha_creacion).getTime() : 0;
    const db = b.fecha_creacion ? new Date(b.fecha_creacion).getTime() : 0;
    return db - da;
  };

  switch (sort) {
    case 'nombre':
      return (a.nombre ?? '').localeCompare(b.nombre ?? '', 'es', { sensitivity: 'base' });
    case 'sin_contacto': {
      const da = a.dias_sin_contacto ?? -1;
      const db = b.dias_sin_contacto ?? -1;
      if (db !== da) return db - da;
      return createdDesc();
    }
    case 'seguimiento': {
      const sa = getSeguimientoInfo(a.proximo_seguimiento_fecha, hoy);
      const sb = getSeguimientoInfo(b.proximo_seguimiento_fecha, hoy);
      if (sa && sb && sa.diasDiferencia !== sb.diasDiferencia) {
        return sa.diasDiferencia - sb.diasDiferencia;
      }
      if (sa && !sb) return -1;
      if (!sa && sb) return 1;
      return createdDesc();
    }
    case 'recientes':
    default:
      return createdDesc();
  }
}

/** Convierte un ISO string (o Date) al valor local YYYY-MM-DDTHH:mm para <input type="datetime-local">. */
export function toDateTimeLocalValue(value?: string | Date | null): string {
  const date = value ? (value instanceof Date ? value : new Date(value)) : new Date();
  if (Number.isNaN(date.getTime())) return '';
  const pad = (n: number) => String(n).padStart(2, '0');
  return `${date.getFullYear()}-${pad(date.getMonth() + 1)}-${pad(date.getDate())}T${pad(date.getHours())}:${pad(date.getMinutes())}`;
}

/** Convierte un valor YYYY-MM-DDTHH:mm del input a RFC3339/ISO para la API. */
export function fromDateTimeLocalValue(localValue: string): string | undefined {
  const trimmed = localValue.trim();
  if (!trimmed) return undefined;
  const parsed = new Date(trimmed);
  if (Number.isNaN(parsed.getTime())) return undefined;
  return parsed.toISOString();
}

/** Devuelve una URL segura (http/https) para enlazar externamente, o null si el esquema no es seguro. */
export function safeExternalUrl(raw?: string | null): string | null {
  const trimmed = raw?.trim();
  if (!trimmed) return null;
  const candidate = /^https?:\/\//i.test(trimmed) ? trimmed : `https://${trimmed}`;
  try {
    const parsed = new URL(candidate);
    if (parsed.protocol === 'http:' || parsed.protocol === 'https:') {
      return parsed.toString();
    }
    return null;
  } catch {
    return null;
  }
}

export interface EtapaOportunidadOption {
  value: OportunidadEtapa;
  label: string;
  badgeClass: string;
  cerrada: boolean;
}

export const OPORTUNIDAD_ETAPA_OPTIONS: readonly EtapaOportunidadOption[] = [
  {
    value: 'exploracion',
    label: 'Exploración',
    badgeClass: 'bg-info/15 text-info-emphasis border-info/30',
    cerrada: false,
  },
  {
    value: 'propuesta_enviada',
    label: 'Propuesta enviada',
    badgeClass: 'bg-warning/15 text-warning-emphasis border-warning/30',
    cerrada: false,
  },
  {
    value: 'negociacion',
    label: 'Negociación',
    badgeClass: 'bg-insight/15 text-insight-emphasis border-insight/30',
    cerrada: false,
  },
  {
    value: 'ganada',
    label: 'Ganada',
    badgeClass: 'bg-positive/15 text-positive-text border-positive/30',
    cerrada: true,
  },
  {
    value: 'perdida',
    label: 'Perdida',
    badgeClass: 'bg-danger/15 text-danger border-danger/30',
    cerrada: true,
  },
  {
    value: 'descartada',
    label: 'Descartada',
    badgeClass: 'bg-surface-border/60 text-text-muted border-surface-border',
    cerrada: true,
  },
];

export interface MotivoCierreOption {
  value: Exclude<MotivoCierre, ''>;
  label: string;
  aplicaA: 'ganada' | 'perdida' | 'ambas';
}

export const MOTIVO_CIERRE_OPTIONS: readonly MotivoCierreOption[] = [
  { value: 'sin_seguimiento', label: 'Sin seguimiento / dejé pasar tiempo', aplicaA: 'perdida' },
  { value: 'tarde_en_cotizar', label: 'Tardé en cotizar', aplicaA: 'perdida' },
  { value: 'precio', label: 'Precio / presupuesto', aplicaA: 'ambas' },
  { value: 'alcance', label: 'Alcance poco claro', aplicaA: 'perdida' },
  { value: 'eligieron_otro', label: 'Eligieron otra opción', aplicaA: 'perdida' },
  { value: 'mal_fit', label: 'Mal fit / bandera roja', aplicaA: 'perdida' },
  { value: 'timing', label: 'Timing / momento', aplicaA: 'ambas' },
  { value: 'valor_propuesta', label: 'Valor de la propuesta', aplicaA: 'ganada' },
  { value: 'confianza_referido', label: 'Confianza / referido', aplicaA: 'ganada' },
  { value: 'otro', label: 'Otro', aplicaA: 'ambas' },
];

export const DIAS_OPORTUNIDAD_QUIETA = 10;

export function getEtapaOportunidadMeta(
  etapa?: OportunidadEtapa | string | null,
): EtapaOportunidadOption {
  return (
    OPORTUNIDAD_ETAPA_OPTIONS.find((opt) => opt.value === etapa) ?? OPORTUNIDAD_ETAPA_OPTIONS[0]
  );
}

export function isOportunidadActiva(etapa?: OportunidadEtapa | string | null): boolean {
  return !getEtapaOportunidadMeta(etapa).cerrada;
}

export function esOportunidadEnfriandose(op: OportunidadResponse): boolean {
  return isOportunidadActiva(op.etapa) && op.dias_en_etapa >= DIAS_OPORTUNIDAD_QUIETA;
}

export function getMotivoCierreLabel(motivo?: MotivoCierre | string | null): string {
  if (!motivo) return '';
  return MOTIVO_CIERRE_OPTIONS.find((m) => m.value === motivo)?.label ?? motivo;
}

export function getMotivosParaResultado(
  etapa: 'ganada' | 'perdida' | 'descartada',
): MotivoCierreOption[] {
  const target = etapa === 'ganada' ? 'ganada' : 'perdida';
  return MOTIVO_CIERRE_OPTIONS.filter((m) => m.aplicaA === target || m.aplicaA === 'ambas');
}

export function formatCLP(monto?: number | null): string {
  const value = monto ?? 0;
  return '$' + Math.round(value).toLocaleString('es-CL');
}
