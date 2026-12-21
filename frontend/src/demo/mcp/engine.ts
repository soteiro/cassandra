/**
 * Motor MCP de la demo: ejecuta las 13 herramientas de cassandra-memory sobre DemoDB
 * (localStorage) aplicando las mismas reglas de validación, idempotencia y cálculo de
 * calendario que el backend Go.
 */
import {
  getDB,
  guardar,
  nuevoId,
  type BloqueRow,
  type DemoDB,
  type MemoryEntryRow,
  type ProyectoMemoriaRow,
  type ProyectoRow,
  type TareaRow,
} from '../mock/db';
import { huecos, minutosDesde, ocurrencias, turnos } from '../mock/calendario';
import {
  ahoraISO,
  diaRelativo,
  diasEntre,
  medianocheUTC,
  minutos,
  sumarDias,
  ymd,
} from '../mock/fechas';
import { esToolMcp, modoToolMcp } from './catalog';
import type {
  BloqueMcp,
  DeadlineMcp,
  DisponibilidadMcp,
  EventoCalendario,
  IntegrationProject,
  IntegrationProjectList,
  IntegrationTask,
  IntegrationTaskList,
  McpMutationDetail,
  McpToolExecutionResult,
  McpToolName,
  MemoryContext,
  MemoryEntry,
  MemoryEntryInput,
  MemoryNote,
  MemoryNoteList,
  MemorySearchResult,
  MemorySource,
  MemoryWriteResult,
  PlanificacionResult,
  ProjectMemory,
  RemoveBlockResult,
  RutaAfectada,
} from './types';

export const EVENTO_MUTACION_DEMO = 'cassandra:demo-mutado';

const OP_ID_RE = /^[a-zA-Z0-9_.:-]{8,100}$/;
const FECHA_RE = /^\d{4}-\d{2}-\d{2}$/;
const HORA_RE = /^([01]\d|2[0-3]):[0-5]\d$/;
const ESTADOS_TAREA = new Set(['Abierto', 'Pendiente', 'En Curso', 'Terminado', 'Bloqueado']);
const PRIORIDADES_TAREA = new Set(['baja', 'normal', 'alta', 'urgente']);
const TIPOS_FUENTE = new Set(['commit', 'conversacion', 'archivo', 'nota']);
const ESTADOS_FICHA = new Set(['explorada', 'elegida', 'implementada', 'descartada']);
const TIPOS_FICHA = new Set(['decision', 'exploracion']);
const PRIORIDAD_PROYECTO: Record<string, number> = {
  Critica: 0,
  Alta: 1,
  Media: 2,
  Baja: 3,
};
const ESTADO_ACTIVO_PROYECTO = new Set([
  'En Proceso',
  'En Espera',
  'Pendiente',
  'Abierto',
  'Mantenimiento',
]);
const TEXT_LIMIT = 4000;
const USER_ID = 1;

export interface EjecutarToolOpciones {
  /** Hora de referencia para ver_disponibilidad / fechas relativas (útil en tests). */
  ahora?: Date;
}

type Listener = (detail: McpMutationDetail) => void;
const listeners = new Set<Listener>();

export function suscribirMutacionesDemo(fn: Listener): () => void {
  listeners.add(fn);
  return () => listeners.delete(fn);
}

function notificarMutacion(detail: McpMutationDetail): void {
  for (const fn of listeners) {
    try {
      fn(detail);
    } catch {
      // Un listener defectuoso no debe abortar la ejecución de la tool.
    }
  }
  if (typeof window !== 'undefined' && typeof CustomEvent !== 'undefined') {
    window.dispatchEvent(new CustomEvent<McpMutationDetail>(EVENTO_MUTACION_DEMO, { detail }));
  }
}

function enteroPositivo(val: unknown, nombre: string): number {
  if (typeof val !== 'number' || !Number.isInteger(val) || val <= 0 || val > 2_147_483_647) {
    throw new Error(`${nombre} debe ser un entero positivo`);
  }
  return val;
}

function enteroNoNegativo(val: unknown, nombre: string): number {
  if (typeof val !== 'number' || !Number.isInteger(val) || val < 0 || val > 2_147_483_647) {
    throw new Error(`${nombre} debe ser un entero mayor o igual a 0`);
  }
  return val;
}

function contarPalabras(texto: string): number {
  const limpio = texto.trim();
  return limpio ? limpio.split(/\s+/).length : 0;
}

function truncarTexto(texto: string): { valor: string; truncado: boolean } {
  if (texto.length <= TEXT_LIMIT) return { valor: texto, truncado: false };
  return { valor: texto.slice(0, TEXT_LIMIT), truncado: true };
}

function fechaValida(s: string): boolean {
  if (!FECHA_RE.test(s)) return false;
  const d = new Date(`${s}T00:00:00Z`);
  return !Number.isNaN(d.getTime()) && d.toISOString().slice(0, 10) === s;
}

function horaPlanMinutos(s: string, permitir24 = false): number | null {
  if (permitir24 && s === '24:00') return 24 * 60;
  if (!HORA_RE.test(s)) return null;
  return minutos(s);
}

function fechaLocalISO(d: Date): string {
  const dos = (n: number) => String(n).padStart(2, '0');
  return `${ymd(d)}T${dos(d.getHours())}:${dos(d.getMinutes())}`;
}

function buscarProyectoActivo(db: DemoDB, proyectoId: number): ProyectoRow {
  const p = db.proyectos.find((x) => !x.eliminado && x.id === proyectoId);
  if (!p) throw new Error(`Proyecto #${proyectoId} inexistente o sin acceso`);
  return p;
}

function obtenerOCrearMemoria(db: DemoDB, proyectoId: number): ProyectoMemoriaRow {
  let mem = db.memorias[proyectoId];
  if (!mem) {
    mem = {
      revision: 0,
      memoria: null,
      documento_id: null,
      log_id: null,
      fecha_actualizacion: null,
      fichas: [],
    };
    db.memorias[proyectoId] = mem;
  }
  return mem;
}

function esFichaVigente(f: MemoryEntryRow): boolean {
  return f.estado !== 'descartada' && !f.sustituida_por_id;
}

function limpiarFicha(f: MemoryEntryRow): MemoryEntry {
  const { sustituida_por_id: _s, ...rest } = f;
  return structuredClone(rest);
}

function minutosPlanificadosTarea(db: DemoDB, tareaId: number): number {
  return db.bloques
    .filter((b) => !b.liberado && b.tarea_id === tareaId)
    .reduce((acc, b) => acc + Math.max(0, minutos(b.hora_fin) - minutos(b.hora_inicio)), 0);
}

function fechaSoloDia(iso: string | null | undefined): string | null {
  return iso ? iso.slice(0, 10) : null;
}

function mapNota(db: DemoDB, n: DemoDB['notas'][number]): MemoryNote {
  const tarea = n.tarea_id ? db.tareas.find((t) => !t.eliminado && t.id === n.tarea_id) : undefined;
  const { valor, truncado } = truncarTexto(n.nota);
  return {
    id: n.id,
    proyecto_id: n.proyecto_id,
    tarea_id: n.tarea_id ?? null,
    tarea_nombre: tarea ? tarea.nombre : null,
    nota: valor,
    texto_truncado: truncado,
    fecha_creacion: n.fecha_creacion,
  };
}

function mapTarea(db: DemoDB, t: TareaRow, incluirNotas = false): IntegrationTask {
  const desc = truncarTexto(t.descripcion ?? '');
  const com = truncarTexto(t.comentario ?? '');
  const res: IntegrationTask = {
    id: t.id,
    proyecto_id: t.proyect_id,
    nombre: t.nombre,
    descripcion: desc.valor,
    comentario: com.valor,
    estado: t.estado,
    prioridad: t.prioridad,
    tarea_padre_id: t.tarea_padre_id ?? null,
    fecha_creacion: t.fecha_creacion,
    fecha_actualizacion: t.fecha_actualizacion ?? null,
    fecha_terminado: t.fecha_terminado ?? null,
    texto_truncado: desc.truncado || com.truncado,
    fecha_inicio: fechaSoloDia(t.fecha_inicio),
    fecha_limite: fechaSoloDia(t.fecha_limite),
    estimacion_min: t.estimacion_min ?? null,
    tiempo_real_min: t.tiempo_real_min ?? null,
    minutos_planificados: minutosPlanificadosTarea(db, t.id),
  };
  if (incluirNotas) {
    const notas = db.notas
      .filter((n) => !n.eliminado && n.proyecto_id === t.proyect_id && n.tarea_id === t.id)
      .sort((a, b) => b.fecha_creacion.localeCompare(a.fecha_creacion) || b.id - a.id);
    res.notas = notas.slice(0, 5).map((n) => mapNota(db, n));
    res.notas_total = notas.length;
  }
  return res;
}

function mapBloque(db: DemoDB, b: BloqueRow): BloqueMcp {
  const tarea = db.tareas.find((t) => t.id === b.tarea_id);
  const proyecto = tarea ? db.proyectos.find((p) => p.id === tarea.proyect_id) : undefined;
  return {
    id: b.id,
    tarea_id: b.tarea_id,
    tarea: tarea?.nombre ?? `Tarea #${b.tarea_id}`,
    proyecto_id: tarea?.proyect_id ?? 0,
    proyecto_nombre: proyecto?.nombre ?? '',
    estado: tarea?.estado ?? 'Abierto',
    fecha: b.fecha,
    hora_inicio: b.hora_inicio,
    hora_fin: b.hora_fin,
    origen: b.origen,
  };
}

function ordenarClaves(val: unknown): unknown {
  if (Array.isArray(val)) return val.map(ordenarClaves);
  if (val && typeof val === 'object') {
    const out: Record<string, unknown> = {};
    for (const k of Object.keys(val as Record<string, unknown>).sort()) {
      const v = (val as Record<string, unknown>)[k];
      if (v !== undefined) out[k] = ordenarClaves(v);
    }
    return out;
  }
  return val;
}

function huellaOperacion(payload: unknown): string {
  return JSON.stringify(ordenarClaves(payload));
}

function revisarIdempotencia<T>(
  db: DemoDB,
  clave: string,
  huella: string,
): { replay: true; resultado: T } | { replay: false } {
  const prev = db.mcpOperaciones[clave];
  if (!prev) return { replay: false };
  if (prev.huella !== huella) {
    throw new Error(
      'conflicto: operacion_id ya fue usado con otros datos; para reintentar usar solo sus argumentos originales',
    );
  }
  return { replay: true, resultado: structuredClone(prev.resultado) as T };
}

function registrarIdempotencia(
  db: DemoDB,
  clave: string,
  huella: string,
  resultado: unknown,
): void {
  db.mcpOperaciones[clave] = { huella, resultado: structuredClone(resultado) };
}

function validarFuentes(val: unknown): MemorySource[] {
  if (!Array.isArray(val) || val.length < 1 || val.length > 10) {
    throw new Error('se requieren entre una y diez fuentes');
  }
  return val.map((item) => {
    if (!item || typeof item !== 'object') throw new Error('fuente inválida');
    const rec = item as Record<string, unknown>;
    const tipo = String(rec['tipo'] ?? '');
    const referencia = String(rec['referencia'] ?? '').trim();
    if (!TIPOS_FUENTE.has(tipo)) throw new Error(`tipo de fuente desconocido: ${tipo}`);
    if (!referencia || referencia.length > 1024 || referencia.includes('\0')) {
      throw new Error('referencia de fuente vacía o demasiado larga');
    }
    return { tipo: tipo as MemorySource['tipo'], referencia };
  });
}

function validarMemoria(val: unknown): ProjectMemory {
  if (!val || typeof val !== 'object') throw new Error('memoria inválida');
  const rec = val as Record<string, unknown>;
  const de_que_trata = String(rec['de_que_trata'] ?? '').trim();
  const en_que_quede = String(rec['en_que_quede'] ?? '').trim();
  const por_que_asi = String(rec['por_que_asi'] ?? '').trim();
  const queSigueRaw = rec['que_sigue'];
  if (!Array.isArray(queSigueRaw) || queSigueRaw.length < 1 || queSigueRaw.length > 3) {
    throw new Error('que_sigue debe contener de una a tres acciones');
  }
  const que_sigue = queSigueRaw.map((x) => String(x ?? '').trim());
  const partes = [de_que_trata, en_que_quede, por_que_asi, ...que_sigue];
  for (const p of partes) {
    if (!p || p.includes('\0')) {
      throw new Error('los cuatro apartados de memoria son obligatorios');
    }
  }
  const todo = partes.join(' ');
  if (contarPalabras(todo) > 400 || todo.length > 24_000) {
    throw new Error('la memoria supera el límite de 400 palabras');
  }
  const fuentes = validarFuentes(rec['fuentes']);
  return { de_que_trata, en_que_quede, por_que_asi, que_sigue, fuentes };
}

function validarFicha(val: unknown): MemoryEntryInput {
  if (!val || typeof val !== 'object') throw new Error('ficha inválida');
  const rec = val as Record<string, unknown>;
  const titulo = String(rec['titulo'] ?? '').trim();
  const contenido = String(rec['contenido'] ?? '').trim();
  const tipo = String(rec['tipo'] ?? '');
  const estado = String(rec['estado'] ?? '');
  if (!titulo || titulo.length > 160 || !contenido || (titulo + contenido).includes('\0')) {
    throw new Error('cada ficha necesita título (hasta 160 caracteres) y contenido');
  }
  if (contarPalabras(`${titulo} ${contenido}`) > 150 || contenido.length > 6000) {
    throw new Error('la ficha supera el límite de 150 palabras');
  }
  if (!TIPOS_FICHA.has(tipo)) throw new Error('tipo de ficha desconocido');
  if (!ESTADOS_FICHA.has(estado)) throw new Error('estado de ficha desconocido');
  let sustituye_id: number | null | undefined;
  if (rec['sustituye_id'] !== undefined && rec['sustituye_id'] !== null) {
    sustituye_id = enteroPositivo(rec['sustituye_id'], 'sustituye_id');
  }
  const fuentes = validarFuentes(rec['fuentes']);
  return {
    titulo,
    contenido,
    tipo: tipo as MemoryEntryInput['tipo'],
    estado: estado as MemoryEntryInput['estado'],
    fuentes,
    ...(sustituye_id !== undefined ? { sustituye_id } : {}),
  };
}

function markdownFuentes(fuentes: MemorySource[]): string {
  return `\n\n## Fuentes\n${fuentes.map((f) => `- ${f.tipo}: ${f.referencia}`).join('\n')}`;
}

function markdownMemoria(m: ProjectMemory): string {
  const pasos = m.que_sigue.map((s) => `- ${s}`).join('\n');
  return (
    `## De qué trata\n${m.de_que_trata}\n\n` +
    `## En qué quedé\n${m.en_que_quede}\n\n` +
    `## Por qué así\n${m.por_que_asi}\n\n` +
    `## Qué sigue\n${pasos}` +
    markdownFuentes(m.fuentes)
  );
}

function markdownFicha(f: MemoryEntryInput): string {
  return `Estado: **${f.estado}**\n\n${f.contenido}${markdownFuentes(f.fuentes)}`;
}

// ------------------------------------------------------------------ herramientas de lectura

function toolListarProyectos(db: DemoDB): IntegrationProjectList {
  const ultimaPorProyecto = new Map<number, string>();
  for (const ev of db.eventos) {
    if (!ev.proyecto_id) continue;
    const prev = ultimaPorProyecto.get(ev.proyecto_id);
    if (!prev || ev.ocurrido_en > prev) ultimaPorProyecto.set(ev.proyecto_id, ev.ocurrido_en);
  }
  const activos = db.proyectos
    .filter((p) => !p.eliminado)
    .map<IntegrationProject>((p) => ({
      id: p.id,
      nombre: p.nombre,
      estado: p.estado,
      prioridad: p.prioridad,
      fecha_limite: fechaSoloDia(p.fecha_limite),
      proyecto_padre_id: p.proyecto_padre_id ?? null,
      ultima_actividad: ultimaPorProyecto.get(p.id) ?? p.fecha_actualizacion ?? p.fecha_creacion,
    }))
    .sort((a, b) => {
      const aAct = ESTADO_ACTIVO_PROYECTO.has(a.estado) ? 0 : 1;
      const bAct = ESTADO_ACTIVO_PROYECTO.has(b.estado) ? 0 : 1;
      if (aAct !== bAct) return aAct - bAct;
      const aPri = PRIORIDAD_PROYECTO[a.prioridad] ?? 9;
      const bPri = PRIORIDAD_PROYECTO[b.prioridad] ?? 9;
      if (aPri !== bPri) return aPri - bPri;
      return (b.ultima_actividad ?? '').localeCompare(a.ultima_actividad ?? '');
    });
  return { proyectos: activos, todos_proyectos: true };
}

function toolObtenerContexto(db: DemoDB, args: Record<string, unknown>): MemoryContext {
  const proyectoId = enteroPositivo(args['proyecto_id'], 'proyecto_id');
  const p = buscarProyectoActivo(db, proyectoId);
  const mem = obtenerOCrearMemoria(db, proyectoId);
  const vigentes = [...mem.fichas]
    .filter(esFichaVigente)
    .sort((a, b) => b.fecha_creacion.localeCompare(a.fecha_creacion) || b.id - a.id);
  const notasTotal = db.notas.filter((n) => !n.eliminado && n.proyecto_id === proyectoId).length;

  const porQue = truncarTexto(p.por_que ?? '');
  const paraQue = truncarTexto(p.para_que ?? '');
  const crit = truncarTexto(p.criterio_finalizacion ?? '');

  return {
    proyecto: {
      id: p.id,
      nombre: p.nombre,
      por_que: porQue.valor,
      para_que: paraQue.valor,
      criterio_finalizacion: crit.valor,
      texto_truncado: porQue.truncado || paraQue.truncado || crit.truncado,
    },
    revision: mem.revision,
    memoria: mem.memoria ? structuredClone(mem.memoria) : null,
    documento_id: mem.documento_id,
    log_id: mem.log_id,
    fecha_actualizacion: mem.fecha_actualizacion,
    fichas: vigentes.slice(0, 5).map(limpiarFicha),
    fichas_vigentes_total: vigentes.length,
    notas_total: notasTotal,
  };
}

function toolBuscarMemoria(db: DemoDB, args: Record<string, unknown>): MemorySearchResult {
  const proyectoId = enteroPositivo(args['proyecto_id'], 'proyecto_id');
  buscarProyectoActivo(db, proyectoId);
  const consulta = String(args['consulta'] ?? '').trim();
  if (consulta.length > 300 || consulta.includes('\0')) {
    throw new Error('consulta admite hasta 300 caracteres');
  }
  const historico = Boolean(args['historico']);
  const limit = args['limit'] === undefined ? 10 : enteroPositivo(args['limit'], 'limit');
  const offset = args['offset'] === undefined ? 0 : enteroNoNegativo(args['offset'], 'offset');
  if (limit > 20 || offset > 10_000) {
    throw new Error('limit debe estar entre 1 y 20 y offset entre 0 y 10000');
  }

  const mem = obtenerOCrearMemoria(db, proyectoId);
  const q = consulta.toLowerCase();
  const filtradas = mem.fichas
    .filter((f) => historico || esFichaVigente(f))
    .filter(
      (f) => !q || f.titulo.toLowerCase().includes(q) || f.contenido.toLowerCase().includes(q),
    )
    .sort((a, b) => b.fecha_creacion.localeCompare(a.fecha_creacion) || b.id - a.id);

  const pagina = filtradas.slice(offset, offset + limit).map(limpiarFicha);
  return { fichas: pagina, hay_mas: offset + limit < filtradas.length };
}

function toolBuscarNotas(db: DemoDB, args: Record<string, unknown>): MemoryNoteList {
  const proyectoId = enteroPositivo(args['proyecto_id'], 'proyecto_id');
  buscarProyectoActivo(db, proyectoId);
  const consulta = String(args['consulta'] ?? '').trim();
  if (consulta.length > 300 || consulta.includes('\0')) {
    throw new Error('consulta admite hasta 300 caracteres');
  }
  const limit = args['limit'] === undefined ? 10 : enteroPositivo(args['limit'], 'limit');
  const offset = args['offset'] === undefined ? 0 : enteroNoNegativo(args['offset'], 'offset');
  if (limit > 20 || offset > 10_000) {
    throw new Error('limit debe estar entre 1 y 20 y offset entre 0 y 10000');
  }
  const tareaFiltro =
    args['tarea_id'] !== undefined && args['tarea_id'] !== null
      ? enteroNoNegativo(args['tarea_id'], 'tarea_id')
      : null;

  const q = consulta.toLowerCase();
  const filtradas = db.notas
    .filter((n) => !n.eliminado && n.proyecto_id === proyectoId)
    .filter((n) => {
      if (tareaFiltro === null) return true;
      return tareaFiltro === 0 ? !n.tarea_id : n.tarea_id === tareaFiltro;
    })
    .filter((n) => !q || n.nota.toLowerCase().includes(q))
    .sort((a, b) => b.fecha_creacion.localeCompare(a.fecha_creacion) || b.id - a.id);

  const pagina = filtradas.slice(offset, offset + limit).map((n) => mapNota(db, n));
  return { notas: pagina, hay_mas: offset + limit < filtradas.length };
}

function toolListarTareas(db: DemoDB, args: Record<string, unknown>): IntegrationTaskList {
  const proyectoId = enteroPositivo(args['proyecto_id'], 'proyecto_id');
  buscarProyectoActivo(db, proyectoId);
  const consulta = String(args['consulta'] ?? '').trim();
  if (consulta.length > 300 || consulta.includes('\0')) {
    throw new Error('consulta admite hasta 300 caracteres');
  }
  const estado = String(args['estado'] ?? '').trim();
  if (estado && !ESTADOS_TAREA.has(estado)) {
    throw new Error('estado debe ser Abierto, Pendiente, En Curso, Terminado o Bloqueado');
  }
  const prioridad = String(args['prioridad'] ?? '')
    .trim()
    .toLowerCase();
  if (prioridad && !PRIORIDADES_TAREA.has(prioridad)) {
    throw new Error('prioridad debe ser baja, normal, alta o urgente');
  }
  const padreFiltro =
    args['tarea_padre_id'] !== undefined && args['tarea_padre_id'] !== null
      ? enteroNoNegativo(args['tarea_padre_id'], 'tarea_padre_id')
      : null;
  const limit = args['limit'] === undefined ? 10 : enteroPositivo(args['limit'], 'limit');
  const offset = args['offset'] === undefined ? 0 : enteroNoNegativo(args['offset'], 'offset');
  if (limit > 20 || offset > 10_000) {
    throw new Error('limit debe estar entre 1 y 20 y offset entre 0 y 10000');
  }

  const q = consulta.toLowerCase();
  const filtradas = db.tareas
    .filter((t) => !t.eliminado && t.proyect_id === proyectoId)
    .filter((t) => !estado || t.estado === estado)
    .filter((t) => !prioridad || t.prioridad.toLowerCase() === prioridad)
    .filter((t) => {
      if (padreFiltro === null) return true;
      return padreFiltro === 0 ? !t.tarea_padre_id : t.tarea_padre_id === padreFiltro;
    })
    .filter(
      (t) =>
        !q ||
        t.nombre.toLowerCase().includes(q) ||
        (t.descripcion ?? '').toLowerCase().includes(q) ||
        (t.comentario ?? '').toLowerCase().includes(q),
    )
    .sort((a, b) => b.id - a.id);

  const pagina = filtradas.slice(offset, offset + limit).map((t) => mapTarea(db, t));
  return { tareas: pagina, hay_mas: offset + limit < filtradas.length };
}

function toolObtenerTarea(db: DemoDB, args: Record<string, unknown>): IntegrationTask {
  const proyectoId = enteroPositivo(args['proyecto_id'], 'proyecto_id');
  const tareaId = enteroPositivo(args['tarea_id'], 'tarea_id');
  buscarProyectoActivo(db, proyectoId);
  const t = db.tareas.find((x) => !x.eliminado && x.id === tareaId && x.proyect_id === proyectoId);
  if (!t) throw new Error(`Tarea #${tareaId} inexistente en proyecto #${proyectoId}`);
  return mapTarea(db, t, true);
}

function toolVerDisponibilidad(
  db: DemoDB,
  args: Record<string, unknown>,
  ahoraDate: Date,
): DisponibilidadMcp {
  const desde = args['desde'] ? String(args['desde']).trim() : diaRelativo(0, ahoraDate);
  const hasta = args['hasta'] ? String(args['hasta']).trim() : sumarDias(desde, 13);
  if (!fechaValida(desde)) throw new Error('desde debe tener formato YYYY-MM-DD');
  if (!fechaValida(hasta)) throw new Error('hasta debe tener formato YYYY-MM-DD');
  const dias = diasEntre(desde, hasta);
  if (dias < 0 || dias > 30) {
    throw new Error('el rango debe ser de 1 a 31 días y hasta no puede ser anterior a desde');
  }

  const ahora = fechaLocalISO(ahoraDate);
  const inicio = Math.max(0, minutosDesde(desde, ahora));
  const bloquesActivos = db.bloques.filter(
    (b) => !b.liberado && b.fecha >= desde && b.fecha <= hasta,
  );
  const listaHuecos = huecos(db, desde, hasta, bloquesActivos, inicio);
  const minutosLibres = listaHuecos.reduce((acc, h) => acc + h.minutos, 0);

  const calPorId = new Map(db.calendarios.map((c) => [c.id, c]));
  const eventos: EventoCalendario[] = [];
  for (const oc of ocurrencias(db, desde, hasta)) {
    if (oc.cancelada) continue;
    const cal = calPorId.get(oc.calendario_id);
    eventos.push({
      fecha: oc.fecha,
      hora_inicio: oc.hora_inicio,
      hora_fin: oc.hora_fin,
      termina_dia_siguiente: minutos(oc.hora_fin) <= minutos(oc.hora_inicio),
      titulo: oc.titulo,
      calendario_id: oc.calendario_id,
      disponibilidad: cal?.disponibilidad ?? 'contexto',
    });
  }
  for (const cal of db.calendarios) {
    if (cal.tipo !== 'turnos') continue;
    for (const t of turnos(cal, desde, hasta)) {
      eventos.push({
        fecha: t.fecha,
        titulo: `${cal.nombre}: turno ${t.codigo}`,
        calendario_id: cal.id,
        disponibilidad: cal.disponibilidad,
      });
    }
  }
  eventos.sort(
    (a, b) =>
      a.fecha.localeCompare(b.fecha) || (a.hora_inicio ?? '').localeCompare(b.hora_inicio ?? ''),
  );

  const deadlines: DeadlineMcp[] = [];
  for (const p of db.proyectos) {
    const fl = fechaSoloDia(p.fecha_limite);
    if (
      !p.eliminado &&
      fl &&
      fl >= desde &&
      fl <= hasta &&
      !['Completado', 'Cancelado', 'Legacy'].includes(p.estado)
    ) {
      deadlines.push({
        tipo: 'proyecto',
        id: p.id,
        proyecto_id: p.id,
        nombre: p.nombre,
        fecha_limite: fl,
        estado: p.estado,
      });
    }
  }
  for (const t of db.tareas) {
    const fl = fechaSoloDia(t.fecha_limite);
    if (!t.eliminado && fl && fl >= desde && fl <= hasta && t.estado !== 'Terminado') {
      deadlines.push({
        tipo: 'tarea',
        id: t.id,
        proyecto_id: t.proyect_id,
        nombre: t.nombre,
        fecha_limite: fl,
        estado: t.estado,
      });
    }
  }
  deadlines.sort((a, b) => a.fecha_limite.localeCompare(b.fecha_limite));

  const avisos: string[] = [];
  if (db.horarioBase.length === 0) {
    avisos.push(
      'No hay horario base configurado; los huecos dependen solo de calendarios que liberan tiempo.',
    );
  }
  if (listaHuecos.length === 0) {
    avisos.push('No hay huecos libres en el rango consultado.');
  }

  return {
    desde,
    hasta,
    ahora,
    horario_base: structuredClone(db.horarioBase),
    calendarios: db.calendarios.map((c) => ({
      id: c.id,
      nombre: c.nombre,
      tipo: c.tipo,
      disponibilidad: c.disponibilidad,
    })),
    huecos: listaHuecos,
    minutos_libres: minutosLibres,
    eventos,
    bloques: bloquesActivos
      .sort((a, b) => a.fecha.localeCompare(b.fecha) || a.hora_inicio.localeCompare(b.hora_inicio))
      .map((b) => mapBloque(db, b)),
    deadlines,
    avisos,
  };
}

// ------------------------------------------------------------------ herramientas de escritura

function toolCrearTarea(
  db: DemoDB,
  args: Record<string, unknown>,
): { data: IntegrationTask; mutoDB: boolean; rutasAfectadas: RutaAfectada[] } {
  const proyectoId = enteroPositivo(args['proyecto_id'], 'proyecto_id');
  const p = buscarProyectoActivo(db, proyectoId);
  const operacionId = String(args['operacion_id'] ?? '');
  if (!OP_ID_RE.test(operacionId)) {
    throw new Error(
      'operacion_id debe tener 8–100 caracteres alfanuméricos, guion, punto o dos puntos',
    );
  }
  const nombre = String(args['nombre'] ?? '').trim();
  const descripcion = String(args['descripcion'] ?? '').trim();
  const comentario = String(args['comentario'] ?? '').trim();
  const prioridad =
    String(args['prioridad'] ?? '')
      .trim()
      .toLowerCase() || 'normal';
  if (!nombre || nombre.length > 500) throw new Error('nombre debe tener entre 1 y 500 caracteres');
  if (descripcion.length > TEXT_LIMIT || comentario.length > TEXT_LIMIT) {
    throw new Error('descripción y comentario admiten hasta 4000 caracteres');
  }
  if (!PRIORIDADES_TAREA.has(prioridad)) {
    throw new Error('prioridad debe ser baja, normal, alta o urgente');
  }
  let tareaPadreId: number | null = null;
  if (args['tarea_padre_id'] !== undefined && args['tarea_padre_id'] !== null) {
    tareaPadreId = enteroPositivo(args['tarea_padre_id'], 'tarea_padre_id');
    const padre = db.tareas.find(
      (t) => !t.eliminado && t.id === tareaPadreId && t.proyect_id === proyectoId,
    );
    if (!padre)
      throw new Error(`tarea_padre_id #${tareaPadreId} no pertenece al proyecto #${proyectoId}`);
  }

  const clave = `crear_tarea:${proyectoId}:${operacionId}`;
  const huella = huellaOperacion({
    proyecto_id: proyectoId,
    nombre,
    descripcion,
    comentario,
    prioridad,
    tarea_padre_id: tareaPadreId,
  });
  const previo = revisarIdempotencia<IntegrationTask>(db, clave, huella);
  const rutasAfectadas: RutaAfectada[] = [
    { ruta: `/proyectos/${p.id}`, etiqueta: `Ver ${p.nombre}` },
  ];
  if (previo.replay) {
    return { data: previo.resultado, mutoDB: false, rutasAfectadas };
  }

  const ahora = ahoraISO();
  const row: TareaRow = {
    id: nuevoId(),
    nombre,
    descripcion,
    comentario,
    estado: 'Abierto',
    prioridad,
    eliminado: false,
    user_id: USER_ID,
    proyect_id: proyectoId,
    fecha_creacion: ahora,
    fecha_actualizacion: ahora,
    fecha_terminado: null,
    tarea_padre_id: tareaPadreId,
    fecha_inicio: null,
    fecha_limite: null,
    estimacion_min: null,
    tiempo_real_min: null,
  };
  db.tareas.push(row);
  db.eventos.push({
    id: nuevoId(),
    entidad: 'tarea',
    entidad_id: row.id,
    proyecto_id: proyectoId,
    accion: 'creado',
    cambios: {},
    origen: 'mcp',
    ocurrido_en: ahora,
  });

  const data = mapTarea(db, row);
  registrarIdempotencia(db, clave, huella, data);
  guardar();
  return { data, mutoDB: true, rutasAfectadas };
}

function toolActualizarTarea(
  db: DemoDB,
  args: Record<string, unknown>,
  ahoraDate: Date,
): { data: IntegrationTask; mutoDB: boolean; rutasAfectadas: RutaAfectada[] } {
  const proyectoId = enteroPositivo(args['proyecto_id'], 'proyecto_id');
  const tareaId = enteroPositivo(args['tarea_id'], 'tarea_id');
  const p = buscarProyectoActivo(db, proyectoId);
  const t = db.tareas.find((x) => !x.eliminado && x.id === tareaId && x.proyect_id === proyectoId);
  if (!t) throw new Error(`Tarea #${tareaId} inexistente en proyecto #${proyectoId}`);

  const estado =
    args['estado'] !== undefined && args['estado'] !== null ? String(args['estado']).trim() : null;
  const prioridad =
    args['prioridad'] !== undefined && args['prioridad'] !== null
      ? String(args['prioridad']).trim().toLowerCase()
      : null;
  const fechaInicio =
    args['fecha_inicio'] !== undefined && args['fecha_inicio'] !== null
      ? String(args['fecha_inicio']).trim()
      : null;
  const fechaLimite =
    args['fecha_limite'] !== undefined && args['fecha_limite'] !== null
      ? String(args['fecha_limite']).trim()
      : null;
  const estimacionMin =
    args['estimacion_min'] !== undefined && args['estimacion_min'] !== null
      ? enteroPositivo(args['estimacion_min'], 'estimacion_min')
      : null;
  const tiempoRealMin =
    args['tiempo_real_min'] !== undefined && args['tiempo_real_min'] !== null
      ? enteroPositivo(args['tiempo_real_min'], 'tiempo_real_min')
      : null;
  const quitarFechaInicio = Boolean(args['quitar_fecha_inicio']);
  const quitarFechaLimite = Boolean(args['quitar_fecha_limite']);
  const quitarEstimacion = Boolean(args['quitar_estimacion']);
  const quitarTiempoReal = Boolean(args['quitar_tiempo_real']);

  if (
    estado === null &&
    prioridad === null &&
    fechaInicio === null &&
    fechaLimite === null &&
    estimacionMin === null &&
    tiempoRealMin === null &&
    !quitarFechaInicio &&
    !quitarFechaLimite &&
    !quitarEstimacion &&
    !quitarTiempoReal
  ) {
    throw new Error('no hay cambios');
  }
  if (estado !== null && !ESTADOS_TAREA.has(estado)) {
    throw new Error('estado debe ser Abierto, Pendiente, En Curso, Terminado o Bloqueado');
  }
  if (prioridad !== null && !PRIORIDADES_TAREA.has(prioridad)) {
    throw new Error('prioridad debe ser baja, normal, alta o urgente');
  }
  if (fechaInicio !== null && !fechaValida(fechaInicio)) {
    throw new Error('fecha_inicio debe tener formato YYYY-MM-DD');
  }
  if (fechaLimite !== null && !fechaValida(fechaLimite)) {
    throw new Error('fecha_limite debe tener formato YYYY-MM-DD');
  }
  if (
    (fechaInicio !== null && quitarFechaInicio) ||
    (fechaLimite !== null && quitarFechaLimite) ||
    (estimacionMin !== null && quitarEstimacion) ||
    (tiempoRealMin !== null && quitarTiempoReal)
  ) {
    throw new Error('no se puede fijar y quitar el mismo campo');
  }
  if (estimacionMin !== null && estimacionMin > 10_080) {
    throw new Error('estimacion_min debe estar entre 1 y 10080');
  }
  if (tiempoRealMin !== null && tiempoRealMin > 10_080) {
    throw new Error('tiempo_real_min debe estar entre 1 y 10080');
  }

  const nuevaInicio = quitarFechaInicio ? null : (fechaInicio ?? fechaSoloDia(t.fecha_inicio));
  const nuevaLimite = quitarFechaLimite ? null : (fechaLimite ?? fechaSoloDia(t.fecha_limite));
  if (nuevaInicio && nuevaLimite && nuevaInicio > nuevaLimite) {
    throw new Error('fecha_inicio no puede ser posterior a fecha_limite');
  }

  const cambios: Record<string, { antes: unknown; despues: unknown }> = {};
  const ahora = ahoraISO();

  if (estado !== null && estado !== t.estado) {
    cambios['estado'] = { antes: t.estado, despues: estado };
    t.estado = estado;
    if (estado === 'Terminado') {
      t.fecha_terminado = ahora;
      const hoy = diaRelativo(0, ahoraDate);
      for (const sub of db.tareas.filter(
        (s) => !s.eliminado && s.tarea_padre_id === t.id && s.estado !== 'Terminado',
      )) {
        sub.estado = 'Terminado';
        sub.fecha_terminado = ahora;
        sub.fecha_actualizacion = ahora;
      }
      for (const bl of db.bloques.filter(
        (b) => !b.liberado && b.tarea_id === t.id && b.fecha >= hoy,
      )) {
        bl.liberado = true;
      }
    } else {
      t.fecha_terminado = null;
    }
  }
  if (prioridad !== null && prioridad !== t.prioridad) {
    cambios['prioridad'] = { antes: t.prioridad, despues: prioridad };
    t.prioridad = prioridad;
  }
  if (quitarFechaInicio) t.fecha_inicio = null;
  else if (fechaInicio !== null) t.fecha_inicio = medianocheUTC(fechaInicio);

  if (quitarFechaLimite) t.fecha_limite = null;
  else if (fechaLimite !== null) t.fecha_limite = medianocheUTC(fechaLimite);

  if (quitarEstimacion) t.estimacion_min = null;
  else if (estimacionMin !== null) {
    cambios['estimacion_min'] = { antes: t.estimacion_min ?? null, despues: estimacionMin };
    t.estimacion_min = estimacionMin;
  }

  if (quitarTiempoReal) t.tiempo_real_min = null;
  else if (tiempoRealMin !== null) {
    cambios['tiempo_real_min'] = { antes: t.tiempo_real_min ?? null, despues: tiempoRealMin };
    t.tiempo_real_min = tiempoRealMin;
  }

  t.fecha_actualizacion = ahora;
  db.eventos.push({
    id: nuevoId(),
    entidad: 'tarea',
    entidad_id: t.id,
    proyecto_id: proyectoId,
    accion: 'modificado',
    cambios,
    origen: 'mcp',
    ocurrido_en: ahora,
  });
  guardar();

  const rutasAfectadas: RutaAfectada[] = [
    { ruta: `/proyectos/${p.id}`, etiqueta: `Ver ${p.nombre}` },
  ];
  if (tiempoRealMin !== null || estado === 'Terminado') {
    rutasAfectadas.push({ ruta: '/analiticas', etiqueta: 'Ver analíticas' });
  }
  return { data: mapTarea(db, t), mutoDB: true, rutasAfectadas };
}

function toolPlanificarTarea(
  db: DemoDB,
  args: Record<string, unknown>,
  ahoraDate: Date,
): { data: PlanificacionResult; mutoDB: boolean; rutasAfectadas: RutaAfectada[] } {
  const proyectoId = enteroPositivo(args['proyecto_id'], 'proyecto_id');
  const tareaId = enteroPositivo(args['tarea_id'], 'tarea_id');
  const p = buscarProyectoActivo(db, proyectoId);
  const t = db.tareas.find((x) => !x.eliminado && x.id === tareaId && x.proyect_id === proyectoId);
  if (!t) throw new Error(`Tarea #${tareaId} inexistente en proyecto #${proyectoId}`);

  const operacionId = String(args['operacion_id'] ?? '');
  if (!OP_ID_RE.test(operacionId)) {
    throw new Error(
      'operacion_id debe tener 8–100 caracteres alfanuméricos, guion, punto o dos puntos',
    );
  }
  const bloquesRaw = args['bloques'];
  if (!Array.isArray(bloquesRaw) || bloquesRaw.length < 1 || bloquesRaw.length > 20) {
    throw new Error('se admiten de 1 a 20 bloques');
  }

  const parsed: {
    fecha: string;
    hora_inicio: string;
    hora_fin: string;
    ini: number;
    fin: number;
  }[] = [];
  for (const item of bloquesRaw) {
    if (!item || typeof item !== 'object') throw new Error('bloque inválido');
    const rec = item as Record<string, unknown>;
    const fecha = String(rec['fecha'] ?? '').trim();
    const hora_inicio = String(rec['hora_inicio'] ?? '').trim();
    const hora_fin = String(rec['hora_fin'] ?? '').trim();
    const ini = horaPlanMinutos(hora_inicio, false);
    const fin = horaPlanMinutos(hora_fin, true);
    if (!fechaValida(fecha) || ini === null || fin === null) {
      throw new Error('cada bloque necesita fecha YYYY-MM-DD y horas HH:MM');
    }
    if (fin <= ini) throw new Error('la hora de fin debe ser posterior a la de inicio');
    for (const prev of parsed) {
      if (prev.fecha === fecha && ini < prev.fin && prev.ini < fin) {
        throw new Error('los bloques pedidos se solapan entre sí');
      }
    }
    parsed.push({ fecha, hora_inicio, hora_fin, ini, fin });
  }

  const clave = `planificar_tarea:${proyectoId}:${tareaId}:${operacionId}`;
  const huella = huellaOperacion({
    proyecto_id: proyectoId,
    tarea_id: tareaId,
    bloques: parsed.map(({ fecha, hora_inicio, hora_fin }) => ({ fecha, hora_inicio, hora_fin })),
  });
  const previo = revisarIdempotencia<PlanificacionResult>(db, clave, huella);
  const rutasAfectadas: RutaAfectada[] = [
    { ruta: '/calendario', etiqueta: 'Ver calendario' },
    { ruta: `/proyectos/${p.id}`, etiqueta: `Ver ${p.nombre}` },
  ];
  if (previo.replay) {
    return { data: previo.resultado, mutoDB: false, rutasAfectadas };
  }

  // Verificar solapes con bloques activos existentes
  for (const nuevo of parsed) {
    for (const existente of db.bloques) {
      if (existente.liberado || existente.fecha !== nuevo.fecha) continue;
      const eIni = minutos(existente.hora_inicio);
      const eFin = minutos(existente.hora_fin);
      if (nuevo.ini < eFin && eIni < nuevo.fin) {
        throw new Error(
          `conflicto: el bloque ${nuevo.fecha} ${nuevo.hora_inicio}–${nuevo.hora_fin} se solapa con otro bloque de trabajo existente`,
        );
      }
    }
  }

  // Evaluar si algún bloque cae fuera de un hueco libre (se guarda igual con aviso)
  const fechas = parsed.map((b) => b.fecha).sort();
  const desde = fechas[0];
  const hasta = fechas[fechas.length - 1];
  const bloquesRango = db.bloques.filter(
    (b) => !b.liberado && b.fecha >= desde && b.fecha <= hasta,
  );
  const inicio = Math.max(0, minutosDesde(desde, fechaLocalISO(ahoraDate)));
  const libres = huecos(db, desde, hasta, bloquesRango, inicio);
  const avisos: string[] = [];
  for (const nuevo of parsed) {
    const cabe = libres.some(
      (h) =>
        h.fecha === nuevo.fecha &&
        minutos(h.hora_inicio) <= nuevo.ini &&
        minutos(h.hora_fin) >= nuevo.fin,
    );
    if (!cabe) {
      avisos.push(
        `El bloque ${nuevo.fecha} ${nuevo.hora_inicio}–${nuevo.hora_fin} no cae completo dentro de un hueco libre.`,
      );
    }
  }

  const creados: BloqueRow[] = parsed.map((b) => ({
    id: nuevoId(),
    tarea_id: t.id,
    fecha: b.fecha,
    hora_inicio: b.hora_inicio,
    hora_fin: b.hora_fin,
    origen: 'mcp',
    liberado: false,
  }));
  db.bloques.push(...creados);

  const data: PlanificacionResult = {
    bloques: creados.map((b) => mapBloque(db, b)),
    avisos: avisos.length > 0 ? avisos : null,
  };
  registrarIdempotencia(db, clave, huella, data);
  guardar();
  return { data, mutoDB: true, rutasAfectadas };
}

function toolQuitarBloque(
  db: DemoDB,
  args: Record<string, unknown>,
): { data: RemoveBlockResult; mutoDB: boolean; rutasAfectadas: RutaAfectada[] } {
  const proyectoId = enteroPositivo(args['proyecto_id'], 'proyecto_id');
  const bloqueId = enteroPositivo(args['bloque_id'], 'bloque_id');
  const p = buscarProyectoActivo(db, proyectoId);
  const idx = db.bloques.findIndex((b) => !b.liberado && b.id === bloqueId);
  if (idx < 0) throw new Error(`Bloque #${bloqueId} inexistente`);
  const bloque = db.bloques[idx];
  const tarea = db.tareas.find((t) => t.id === bloque.tarea_id);
  if (!tarea || tarea.proyect_id !== proyectoId) {
    throw new Error(`El bloque #${bloqueId} no pertenece al proyecto #${proyectoId}`);
  }
  db.bloques.splice(idx, 1);
  guardar();
  return {
    data: { eliminado: true, bloque_id: bloqueId },
    mutoDB: true,
    rutasAfectadas: [
      { ruta: '/calendario', etiqueta: 'Ver calendario' },
      { ruta: `/proyectos/${p.id}`, etiqueta: `Ver ${p.nombre}` },
    ],
  };
}

function escribirMemoriaProyecto(
  db: DemoDB,
  proyectoId: number,
  operacionId: string,
  revisionEsperada: number,
  memoria: ProjectMemory | null,
  fichas: MemoryEntryInput[],
  toolName: 'guardar_avance' | 'registrar_decision',
): { data: MemoryWriteResult; mutoDB: boolean; rutasAfectadas: RutaAfectada[] } {
  const p = buscarProyectoActivo(db, proyectoId);
  if (!OP_ID_RE.test(operacionId)) {
    throw new Error(
      'operacion_id debe tener 8–100 caracteres alfanuméricos, guion, punto o dos puntos',
    );
  }
  if (!memoria && fichas.length === 0) {
    throw new Error('se requiere memoria o al menos una ficha');
  }
  if (fichas.length > 5) {
    throw new Error('máximo cinco fichas por avance');
  }

  const clave = `memoria:${proyectoId}:${operacionId}`;
  const huella = huellaOperacion({
    tool: toolName,
    proyecto_id: proyectoId,
    revision_esperada: revisionEsperada,
    memoria,
    fichas,
  });
  const previo = revisarIdempotencia<MemoryWriteResult>(db, clave, huella);
  const rutasAfectadas: RutaAfectada[] = [
    { ruta: `/proyectos/${p.id}`, etiqueta: `Ver memoria de ${p.nombre}` },
  ];
  if (previo.replay) {
    return { data: previo.resultado, mutoDB: false, rutasAfectadas };
  }

  const mem = obtenerOCrearMemoria(db, proyectoId);
  if (mem.revision !== revisionEsperada) {
    throw new Error(
      `conflicto: revisión esperada ${revisionEsperada}, actual ${mem.revision}; releer obtener_contexto`,
    );
  }

  const sustituidas = new Set<number>();
  for (const f of fichas) {
    if (f.sustituye_id) {
      if (sustituidas.has(f.sustituye_id)) {
        throw new Error('sustituye_id repetido en el mismo avance');
      }
      const objetivo = mem.fichas.find((x) => x.id === f.sustituye_id);
      if (!objetivo) {
        throw new Error(
          `ficha sustituye_id #${f.sustituye_id} no existe en el proyecto #${proyectoId}`,
        );
      }
      sustituidas.add(f.sustituye_id);
    }
  }

  const ahora = ahoraISO();
  let documentoId = mem.documento_id;
  let logId = mem.log_id;

  if (memoria) {
    // Actualizar o crear el documento gestionado "Memoria actual" visible en la pestaña Documentos.
    const existente = documentoId
      ? db.documentos.find((d) => !d.eliminado && d.id === documentoId)
      : undefined;
    if (existente) {
      existente.contenido = markdownMemoria(memoria);
      existente.fecha_actualizacion = ahora;
    } else {
      const docId = nuevoId();
      db.documentos.push({
        id: docId,
        proyecto_id: proyectoId,
        user_id: USER_ID,
        titulo: 'Memoria actual',
        tipo: 'general',
        contenido: markdownMemoria(memoria),
        tags: 'mcp,memoria',
        gestionado: true,
        fecha_creacion: ahora,
        fecha_actualizacion: ahora,
        eliminado: false,
      });
      documentoId = docId;
    }

    const nuevoLogId = nuevoId();
    db.logs.push({
      id: nuevoLogId,
      proyecto_id: proyectoId,
      user_id: USER_ID,
      titulo: `Memoria rev. ${mem.revision + 1}`,
      contenido_raw: memoria.en_que_quede,
      fecha_creacion: ahora,
      fecha_actualizacion: ahora,
      eliminado: false,
      gestionado: true,
    });
    db.eventos.push({
      id: nuevoId(),
      entidad: 'log',
      entidad_id: nuevoLogId,
      proyecto_id: proyectoId,
      accion: 'creado',
      cambios: {},
      origen: 'mcp',
      ocurrido_en: ahora,
    });
    logId = nuevoLogId;
    mem.memoria = structuredClone(memoria);
    mem.documento_id = documentoId;
    mem.log_id = logId;
  }

  const fichaIds: number[] = [];
  for (const f of fichas) {
    const entryLogId = nuevoId();
    db.logs.push({
      id: entryLogId,
      proyecto_id: proyectoId,
      user_id: USER_ID,
      titulo: `[${f.tipo}/${f.estado}] ${f.titulo}`,
      contenido_raw: markdownFicha(f),
      fecha_creacion: ahora,
      fecha_actualizacion: ahora,
      eliminado: false,
      gestionado: true,
    });
    db.eventos.push({
      id: nuevoId(),
      entidad: 'log',
      entidad_id: entryLogId,
      proyecto_id: proyectoId,
      accion: 'creado',
      cambios: {},
      origen: 'mcp',
      ocurrido_en: ahora,
    });
    const fid = nuevoId();
    const nuevaFicha: MemoryEntryRow = {
      id: fid,
      ...structuredClone(f),
      documento_id: null,
      log_id: entryLogId,
      fecha_creacion: ahora,
    };
    if (f.sustituye_id) {
      const vieja = mem.fichas.find((x) => x.id === f.sustituye_id);
      if (vieja) vieja.sustituida_por_id = fid;
    }
    mem.fichas.push(nuevaFicha);
    fichaIds.push(fid);
    logId = entryLogId;
    mem.log_id = entryLogId;
  }

  mem.revision += 1;
  mem.fecha_actualizacion = ahora;

  const data: MemoryWriteResult = {
    revision: mem.revision,
    documento_id: mem.documento_id,
    log_id: logId,
    ficha_ids: fichaIds,
  };
  registrarIdempotencia(db, clave, huella, data);
  guardar();
  return { data, mutoDB: true, rutasAfectadas };
}

function toolGuardarAvance(
  db: DemoDB,
  args: Record<string, unknown>,
): { data: MemoryWriteResult; mutoDB: boolean; rutasAfectadas: RutaAfectada[] } {
  const proyectoId = enteroPositivo(args['proyecto_id'], 'proyecto_id');
  const operacionId = String(args['operacion_id'] ?? '');
  const revisionEsperada = enteroNoNegativo(args['revision_esperada'], 'revision_esperada');
  const memoria =
    args['memoria'] !== undefined && args['memoria'] !== null
      ? validarMemoria(args['memoria'])
      : null;
  const fichasRaw = args['fichas'];
  const fichas = Array.isArray(fichasRaw) ? fichasRaw.map(validarFicha) : [];
  return escribirMemoriaProyecto(
    db,
    proyectoId,
    operacionId,
    revisionEsperada,
    memoria,
    fichas,
    'guardar_avance',
  );
}

function toolRegistrarDecision(
  db: DemoDB,
  args: Record<string, unknown>,
): { data: MemoryWriteResult; mutoDB: boolean; rutasAfectadas: RutaAfectada[] } {
  const proyectoId = enteroPositivo(args['proyecto_id'], 'proyecto_id');
  const operacionId = String(args['operacion_id'] ?? '');
  const revisionEsperada = enteroNoNegativo(args['revision_esperada'], 'revision_esperada');
  const ficha = validarFicha(args['ficha']);
  return escribirMemoriaProyecto(
    db,
    proyectoId,
    operacionId,
    revisionEsperada,
    null,
    [ficha],
    'registrar_decision',
  );
}

// ------------------------------------------------------------------ normalización y pre-validación

const CAMPOS_ENTEROS = [
  'proyecto_id',
  'tarea_id',
  'tarea_padre_id',
  'bloque_id',
  'estimacion_min',
  'tiempo_real_min',
  'revision_esperada',
  'limit',
  'offset',
] as const;

const ALIAS_PRIORIDAD: Record<string, string> = {
  media: 'normal',
  medio: 'normal',
  medium: 'normal',
  critica: 'urgente',
  crítica: 'urgente',
  critical: 'urgente',
  high: 'alta',
  low: 'baja',
};

function convertirEnteroSiTexto(val: unknown): unknown {
  if (typeof val === 'string' && /^-?\d+$/.test(val.trim())) {
    const n = Number(val.trim());
    if (Number.isSafeInteger(n)) return n;
  }
  return val;
}

/**
 * Normaliza peculiaridades frecuentes del tool-calling de LLMs (números como texto,
 * `tarea_padre_id: 0` al crear tarea principal o `prioridad: "media"`).
 */
export function normalizarArgsToolMcp(
  name: McpToolName,
  rawArgs: Record<string, unknown> = {},
): Record<string, unknown> {
  const args: Record<string, unknown> = structuredClone(rawArgs);

  for (const campo of CAMPOS_ENTEROS) {
    if (campo in args) {
      args[campo] = convertirEnteroSiTexto(args[campo]);
    }
  }

  if (typeof args['prioridad'] === 'string') {
    const p = args['prioridad'].trim().toLowerCase();
    args['prioridad'] = ALIAS_PRIORIDAD[p] ?? p;
  }

  if (name === 'crear_tarea') {
    const padre = args['tarea_padre_id'];
    if (padre === 0 || padre === '' || padre === null) {
      delete args['tarea_padre_id'];
    }
  }

  if (args['ficha'] && typeof args['ficha'] === 'object') {
    const ficha = args['ficha'] as Record<string, unknown>;
    if ('sustituye_id' in ficha) {
      ficha['sustituye_id'] = convertirEnteroSiTexto(ficha['sustituye_id']);
      if (ficha['sustituye_id'] === 0 || ficha['sustituye_id'] === '') {
        delete ficha['sustituye_id'];
      }
    }
  }

  if (Array.isArray(args['fichas'])) {
    for (const item of args['fichas']) {
      if (item && typeof item === 'object') {
        const ficha = item as Record<string, unknown>;
        if ('sustituye_id' in ficha) {
          ficha['sustituye_id'] = convertirEnteroSiTexto(ficha['sustituye_id']);
          if (ficha['sustituye_id'] === 0 || ficha['sustituye_id'] === '') {
            delete ficha['sustituye_id'];
          }
        }
      }
    }
  }

  return args;
}

export function resolverContextoConfirmacion(args: Record<string, unknown>): {
  proyectoNombre?: string;
  tareaNombre?: string;
} {
  const db = getDB();
  const pid = typeof args['proyecto_id'] === 'number' ? args['proyecto_id'] : null;
  const tid = typeof args['tarea_id'] === 'number' ? args['tarea_id'] : null;
  const proyecto = pid ? db.proyectos.find((p) => !p.eliminado && p.id === pid) : undefined;
  const tarea = tid ? db.tareas.find((t) => !t.eliminado && t.id === tid) : undefined;
  return {
    ...(proyecto ? { proyectoNombre: proyecto.nombre } : {}),
    ...(tarea ? { tareaNombre: tarea.nombre } : {}),
  };
}

/**
 * Valida una herramienta de escritura en seco (sin mutar DemoDB ni persistir) para que el
 * agente pueda corregir errores de argumentos antes de pedir confirmación al usuario.
 */
export function validarEscrituraMcp(
  name: McpToolName,
  rawArgs: Record<string, unknown> = {},
): { ok: true; args: Record<string, unknown> } | { ok: false; error: string } {
  const args = normalizarArgsToolMcp(name, rawArgs);
  const db = getDB();

  try {
    switch (name) {
      case 'crear_tarea': {
        const proyectoId = enteroPositivo(args['proyecto_id'], 'proyecto_id');
        buscarProyectoActivo(db, proyectoId);
        const opId = String(args['operacion_id'] ?? '');
        if (!OP_ID_RE.test(opId)) {
          throw new Error(
            'operacion_id debe tener 8–100 caracteres alfanuméricos, guion, punto o dos puntos',
          );
        }
        const nombre = String(args['nombre'] ?? '').trim();
        const descripcion = String(args['descripcion'] ?? '').trim();
        const comentario = String(args['comentario'] ?? '').trim();
        const prioridad =
          String(args['prioridad'] ?? '')
            .trim()
            .toLowerCase() || 'normal';
        if (!nombre || nombre.length > 500) {
          throw new Error('nombre debe tener entre 1 y 500 caracteres');
        }
        if (descripcion.length > TEXT_LIMIT || comentario.length > TEXT_LIMIT) {
          throw new Error('descripción y comentario admiten hasta 4000 caracteres');
        }
        if (!PRIORIDADES_TAREA.has(prioridad)) {
          throw new Error('prioridad debe ser baja, normal, alta o urgente');
        }
        let tareaPadreId: number | null = null;
        if (args['tarea_padre_id'] !== undefined && args['tarea_padre_id'] !== null) {
          tareaPadreId = enteroPositivo(args['tarea_padre_id'], 'tarea_padre_id');
          const padre = db.tareas.find(
            (t) => !t.eliminado && t.id === tareaPadreId && t.proyect_id === proyectoId,
          );
          if (!padre) {
            throw new Error(
              `tarea_padre_id #${tareaPadreId} no pertenece al proyecto #${proyectoId}`,
            );
          }
        }
        const clave = `crear_tarea:${proyectoId}:${opId}`;
        const huella = huellaOperacion({
          proyecto_id: proyectoId,
          nombre,
          descripcion,
          comentario,
          prioridad,
          tarea_padre_id: tareaPadreId,
        });
        revisarIdempotencia(db, clave, huella);
        break;
      }
      case 'actualizar_tarea': {
        const proyectoId = enteroPositivo(args['proyecto_id'], 'proyecto_id');
        const tareaId = enteroPositivo(args['tarea_id'], 'tarea_id');
        buscarProyectoActivo(db, proyectoId);
        const t = db.tareas.find(
          (x) => !x.eliminado && x.id === tareaId && x.proyect_id === proyectoId,
        );
        if (!t) throw new Error(`Tarea #${tareaId} inexistente en proyecto #${proyectoId}`);
        const estado =
          args['estado'] !== undefined && args['estado'] !== null
            ? String(args['estado']).trim()
            : null;
        const prioridad =
          args['prioridad'] !== undefined && args['prioridad'] !== null
            ? String(args['prioridad']).trim().toLowerCase()
            : null;
        const fechaInicio =
          args['fecha_inicio'] !== undefined && args['fecha_inicio'] !== null
            ? String(args['fecha_inicio']).trim()
            : null;
        const fechaLimite =
          args['fecha_limite'] !== undefined && args['fecha_limite'] !== null
            ? String(args['fecha_limite']).trim()
            : null;
        const estimacionMin =
          args['estimacion_min'] !== undefined && args['estimacion_min'] !== null
            ? enteroPositivo(args['estimacion_min'], 'estimacion_min')
            : null;
        const tiempoRealMin =
          args['tiempo_real_min'] !== undefined && args['tiempo_real_min'] !== null
            ? enteroPositivo(args['tiempo_real_min'], 'tiempo_real_min')
            : null;
        if (
          estado === null &&
          prioridad === null &&
          fechaInicio === null &&
          fechaLimite === null &&
          estimacionMin === null &&
          tiempoRealMin === null &&
          !args['quitar_fecha_inicio'] &&
          !args['quitar_fecha_limite'] &&
          !args['quitar_estimacion'] &&
          !args['quitar_tiempo_real']
        ) {
          throw new Error('no hay cambios');
        }
        if (estado !== null && !ESTADOS_TAREA.has(estado)) {
          throw new Error('estado debe ser Abierto, Pendiente, En Curso, Terminado o Bloqueado');
        }
        if (prioridad !== null && !PRIORIDADES_TAREA.has(prioridad)) {
          throw new Error('prioridad debe ser baja, normal, alta o urgente');
        }
        if (fechaInicio !== null && !fechaValida(fechaInicio)) {
          throw new Error('fecha_inicio debe tener formato YYYY-MM-DD');
        }
        if (fechaLimite !== null && !fechaValida(fechaLimite)) {
          throw new Error('fecha_limite debe tener formato YYYY-MM-DD');
        }
        if (estimacionMin !== null && estimacionMin > 10_080) {
          throw new Error('estimacion_min debe estar entre 1 y 10080');
        }
        if (tiempoRealMin !== null && tiempoRealMin > 10_080) {
          throw new Error('tiempo_real_min debe estar entre 1 y 10080');
        }
        break;
      }
      case 'planificar_tarea': {
        const proyectoId = enteroPositivo(args['proyecto_id'], 'proyecto_id');
        const tareaId = enteroPositivo(args['tarea_id'], 'tarea_id');
        buscarProyectoActivo(db, proyectoId);
        const t = db.tareas.find(
          (x) => !x.eliminado && x.id === tareaId && x.proyect_id === proyectoId,
        );
        if (!t) throw new Error(`Tarea #${tareaId} inexistente en proyecto #${proyectoId}`);
        const opId = String(args['operacion_id'] ?? '');
        if (!OP_ID_RE.test(opId)) {
          throw new Error(
            'operacion_id debe tener 8–100 caracteres alfanuméricos, guion, punto o dos puntos',
          );
        }
        const bloquesRaw = args['bloques'];
        if (!Array.isArray(bloquesRaw) || bloquesRaw.length < 1 || bloquesRaw.length > 20) {
          throw new Error('se admiten de 1 a 20 bloques');
        }
        const parsed: {
          fecha: string;
          ini: number;
          fin: number;
          hora_inicio: string;
          hora_fin: string;
        }[] = [];
        for (const item of bloquesRaw) {
          if (!item || typeof item !== 'object') throw new Error('bloque inválido');
          const rec = item as Record<string, unknown>;
          const fecha = String(rec['fecha'] ?? '').trim();
          const hora_inicio = String(rec['hora_inicio'] ?? '').trim();
          const hora_fin = String(rec['hora_fin'] ?? '').trim();
          const ini = horaPlanMinutos(hora_inicio, false);
          const fin = horaPlanMinutos(hora_fin, true);
          if (!fechaValida(fecha) || ini === null || fin === null || fin <= ini) {
            throw new Error('cada bloque necesita fecha YYYY-MM-DD y horas HH:MM válidas');
          }
          for (const prev of parsed) {
            if (prev.fecha === fecha && ini < prev.fin && prev.ini < fin) {
              throw new Error('los bloques pedidos se solapan entre sí');
            }
          }
          parsed.push({ fecha, ini, fin, hora_inicio, hora_fin });
        }
        const clave = `planificar_tarea:${proyectoId}:${tareaId}:${opId}`;
        const huella = huellaOperacion({
          proyecto_id: proyectoId,
          tarea_id: tareaId,
          bloques: parsed.map(({ fecha, hora_inicio, hora_fin }) => ({
            fecha,
            hora_inicio,
            hora_fin,
          })),
        });
        const previo = revisarIdempotencia(db, clave, huella);
        if (!previo.replay) {
          for (const nuevo of parsed) {
            for (const existente of db.bloques) {
              if (existente.liberado || existente.fecha !== nuevo.fecha) continue;
              const eIni = minutos(existente.hora_inicio);
              const eFin = minutos(existente.hora_fin);
              if (nuevo.ini < eFin && eIni < nuevo.fin) {
                throw new Error(
                  `conflicto: el bloque ${nuevo.fecha} ${nuevo.hora_inicio}–${nuevo.hora_fin} se solapa con otro bloque existente`,
                );
              }
            }
          }
        }
        break;
      }
      case 'quitar_bloque': {
        const proyectoId = enteroPositivo(args['proyecto_id'], 'proyecto_id');
        const bloqueId = enteroPositivo(args['bloque_id'], 'bloque_id');
        buscarProyectoActivo(db, proyectoId);
        const bloque = db.bloques.find((b) => !b.liberado && b.id === bloqueId);
        if (!bloque) throw new Error(`Bloque #${bloqueId} inexistente`);
        const tarea = db.tareas.find((t) => t.id === bloque.tarea_id);
        if (!tarea || tarea.proyect_id !== proyectoId) {
          throw new Error(`El bloque #${bloqueId} no pertenece al proyecto #${proyectoId}`);
        }
        break;
      }
      case 'guardar_avance':
      case 'registrar_decision': {
        const proyectoId = enteroPositivo(args['proyecto_id'], 'proyecto_id');
        buscarProyectoActivo(db, proyectoId);
        const opId = String(args['operacion_id'] ?? '');
        if (!OP_ID_RE.test(opId)) {
          throw new Error(
            'operacion_id debe tener 8–100 caracteres alfanuméricos, guion, punto o dos puntos',
          );
        }
        const rev = enteroNoNegativo(args['revision_esperada'], 'revision_esperada');
        const memoria =
          name === 'guardar_avance' && args['memoria'] !== undefined && args['memoria'] !== null
            ? validarMemoria(args['memoria'])
            : null;
        const fichas =
          name === 'registrar_decision'
            ? [validarFicha(args['ficha'])]
            : Array.isArray(args['fichas'])
              ? args['fichas'].map(validarFicha)
              : [];
        if (!memoria && fichas.length === 0) {
          throw new Error('se requiere memoria o al menos una ficha');
        }
        if (fichas.length > 5) throw new Error('máximo cinco fichas por avance');
        const mem = obtenerOCrearMemoria(db, proyectoId);
        if (mem.revision !== rev) {
          throw new Error(
            `conflicto: revisión esperada ${rev}, actual ${mem.revision}; releer obtener_contexto`,
          );
        }
        break;
      }
      default:
        break;
    }
    return { ok: true, args };
  } catch (err) {
    return { ok: false, error: err instanceof Error ? err.message : 'Argumentos inválidos' };
  }
}

// ------------------------------------------------------------------ punto de entrada único

export function ejecutarToolMcp(
  name: string,
  rawArgs: Record<string, unknown> = {},
  opciones: EjecutarToolOpciones = {},
): McpToolExecutionResult {
  if (!esToolMcp(name)) {
    return {
      ok: false,
      tool: name as McpToolName,
      mode: 'read',
      error: `Herramienta MCP desconocida: ${name}`,
      mutoDB: false,
      rutasAfectadas: [],
    };
  }

  const mode = modoToolMcp(name);
  const args = normalizarArgsToolMcp(name, rawArgs);
  const db = getDB();
  const ahora = opciones.ahora ?? new Date();

  try {
    switch (name) {
      case 'listar_proyectos':
        return {
          ok: true,
          tool: name,
          mode,
          data: toolListarProyectos(db),
          mutoDB: false,
          rutasAfectadas: [],
        };
      case 'obtener_contexto':
        return {
          ok: true,
          tool: name,
          mode,
          data: toolObtenerContexto(db, args),
          mutoDB: false,
          rutasAfectadas: [],
        };
      case 'buscar_memoria':
        return {
          ok: true,
          tool: name,
          mode,
          data: toolBuscarMemoria(db, args),
          mutoDB: false,
          rutasAfectadas: [],
        };
      case 'buscar_notas':
        return {
          ok: true,
          tool: name,
          mode,
          data: toolBuscarNotas(db, args),
          mutoDB: false,
          rutasAfectadas: [],
        };
      case 'listar_tareas':
        return {
          ok: true,
          tool: name,
          mode,
          data: toolListarTareas(db, args),
          mutoDB: false,
          rutasAfectadas: [],
        };
      case 'obtener_tarea':
        return {
          ok: true,
          tool: name,
          mode,
          data: toolObtenerTarea(db, args),
          mutoDB: false,
          rutasAfectadas: [],
        };
      case 'ver_disponibilidad':
        return {
          ok: true,
          tool: name,
          mode,
          data: toolVerDisponibilidad(db, args, ahora),
          mutoDB: false,
          rutasAfectadas: [],
        };
      case 'crear_tarea': {
        const res = toolCrearTarea(db, args);
        if (res.mutoDB) notificarMutacion({ tool: name, rutasAfectadas: res.rutasAfectadas });
        return { ok: true, tool: name, mode, ...res };
      }
      case 'actualizar_tarea': {
        const res = toolActualizarTarea(db, args, ahora);
        if (res.mutoDB) notificarMutacion({ tool: name, rutasAfectadas: res.rutasAfectadas });
        return { ok: true, tool: name, mode, ...res };
      }
      case 'planificar_tarea': {
        const res = toolPlanificarTarea(db, args, ahora);
        if (res.mutoDB) notificarMutacion({ tool: name, rutasAfectadas: res.rutasAfectadas });
        return { ok: true, tool: name, mode, ...res };
      }
      case 'quitar_bloque': {
        const res = toolQuitarBloque(db, args);
        if (res.mutoDB) notificarMutacion({ tool: name, rutasAfectadas: res.rutasAfectadas });
        return { ok: true, tool: name, mode, ...res };
      }
      case 'guardar_avance': {
        const res = toolGuardarAvance(db, args);
        if (res.mutoDB) notificarMutacion({ tool: name, rutasAfectadas: res.rutasAfectadas });
        return { ok: true, tool: name, mode, ...res };
      }
      case 'registrar_decision': {
        const res = toolRegistrarDecision(db, args);
        if (res.mutoDB) notificarMutacion({ tool: name, rutasAfectadas: res.rutasAfectadas });
        return { ok: true, tool: name, mode, ...res };
      }
    }
  } catch (err) {
    return {
      ok: false,
      tool: name,
      mode,
      error: err instanceof Error ? err.message : 'Error inesperado al ejecutar la herramienta MCP',
      mutoDB: false,
      rutasAfectadas: [],
    };
  }
}
