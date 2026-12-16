/**
 * Tipos compartidos del motor MCP de la demo (espejo del contrato Go de cassandra-memory).
 * Vive exclusivamente en frontend/src/demo/ y nunca entra en el build de producción.
 */
import type {
  FranjaHorario,
  HuecoLibre,
} from '../../app/features/calendario/data/calendario.model';

export type McpToolName =
  | 'listar_proyectos'
  | 'obtener_contexto'
  | 'buscar_memoria'
  | 'buscar_notas'
  | 'listar_tareas'
  | 'obtener_tarea'
  | 'ver_disponibilidad'
  | 'crear_tarea'
  | 'actualizar_tarea'
  | 'planificar_tarea'
  | 'quitar_bloque'
  | 'guardar_avance'
  | 'registrar_decision';

export type McpToolMode = 'read' | 'write';

export interface McpJsonSchema {
  type: 'object' | 'string' | 'integer' | 'number' | 'boolean' | 'array';
  description?: string;
  enum?: string[];
  items?: McpJsonSchema;
  properties?: Record<string, McpJsonSchema>;
  required?: string[];
  additionalProperties?: boolean;
}

export interface McpToolDefinition {
  name: McpToolName;
  mode: McpToolMode;
  description: string;
  parameters: McpJsonSchema;
}

export interface MemorySource {
  tipo: 'commit' | 'conversacion' | 'archivo' | 'nota';
  referencia: string;
}

export interface ProjectMemory {
  de_que_trata: string;
  en_que_quede: string;
  por_que_asi: string;
  que_sigue: string[];
  fuentes: MemorySource[];
}

export interface MemoryEntryInput {
  titulo: string;
  contenido: string;
  tipo: 'decision' | 'exploracion';
  estado: 'explorada' | 'elegida' | 'implementada' | 'descartada';
  fuentes: MemorySource[];
  sustituye_id?: number | null;
}

export interface MemoryEntry extends MemoryEntryInput {
  id: number;
  documento_id: number | null;
  log_id: number | null;
  fecha_creacion: string;
}

export interface MemoryProjectInfo {
  id: number;
  nombre: string;
  por_que: string;
  para_que: string;
  criterio_finalizacion: string;
  texto_truncado: boolean;
}

export interface MemoryContext {
  proyecto: MemoryProjectInfo;
  revision: number;
  memoria: ProjectMemory | null;
  documento_id: number | null;
  log_id: number | null;
  fecha_actualizacion: string | null;
  fichas: MemoryEntry[];
  fichas_vigentes_total: number;
  notas_total: number;
}

export interface MemorySearchResult {
  fichas: MemoryEntry[];
  hay_mas: boolean;
}

export interface MemoryWriteResult {
  revision: number;
  documento_id: number | null;
  log_id: number | null;
  ficha_ids: number[];
}

export interface IntegrationProject {
  id: number;
  nombre: string;
  estado: string;
  prioridad: string;
  fecha_limite: string | null;
  proyecto_padre_id: number | null;
  ultima_actividad: string | null;
}

export interface IntegrationProjectList {
  proyectos: IntegrationProject[];
  todos_proyectos: boolean;
}

export interface MemoryNote {
  id: number;
  proyecto_id: number;
  tarea_id: number | null;
  tarea_nombre: string | null;
  nota: string;
  texto_truncado: boolean;
  fecha_creacion: string;
}

export interface MemoryNoteList {
  notas: MemoryNote[];
  hay_mas: boolean;
}

export interface IntegrationTask {
  id: number;
  proyecto_id: number;
  nombre: string;
  descripcion: string;
  comentario: string;
  estado: string;
  prioridad: string;
  tarea_padre_id: number | null;
  fecha_creacion: string;
  fecha_actualizacion: string | null;
  fecha_terminado: string | null;
  texto_truncado: boolean;
  fecha_inicio: string | null;
  fecha_limite: string | null;
  estimacion_min: number | null;
  tiempo_real_min: number | null;
  minutos_planificados: number;
  notas?: MemoryNote[];
  notas_total?: number;
}

export interface IntegrationTaskList {
  tareas: IntegrationTask[];
  hay_mas: boolean;
}

export interface BloqueMcp {
  id: number;
  tarea_id: number;
  tarea: string;
  proyecto_id: number;
  proyecto_nombre: string;
  estado: string;
  fecha: string;
  hora_inicio: string;
  hora_fin: string;
  origen: 'app' | 'mcp';
}

export interface PlanificacionResult {
  bloques: BloqueMcp[];
  avisos: string[] | null;
}

export interface RemoveBlockResult {
  eliminado: boolean;
  bloque_id: number;
}

export interface CalendarioVisible {
  id: number;
  nombre: string;
  tipo: 'turnos' | 'actividades';
  disponibilidad: 'ocupa' | 'libera' | 'contexto';
}

export interface EventoCalendario {
  fecha: string;
  hora_inicio?: string;
  hora_fin?: string;
  termina_dia_siguiente?: boolean;
  titulo: string;
  calendario_id?: number | null;
  disponibilidad: string;
}

export interface DeadlineMcp {
  tipo: 'proyecto' | 'tarea';
  id: number;
  proyecto_id: number;
  nombre: string;
  fecha_limite: string;
  estado: string;
}

export interface DisponibilidadMcp {
  desde: string;
  hasta: string;
  ahora: string;
  horario_base: FranjaHorario[];
  calendarios: CalendarioVisible[];
  huecos: HuecoLibre[];
  minutos_libres: number;
  eventos: EventoCalendario[];
  bloques: BloqueMcp[];
  deadlines: DeadlineMcp[];
  avisos: string[];
}

export interface RutaAfectada {
  ruta: string;
  etiqueta: string;
}

export interface McpToolExecutionResult<T = unknown> {
  ok: boolean;
  tool: McpToolName;
  mode: McpToolMode;
  data?: T;
  error?: string;
  mutoDB: boolean;
  rutasAfectadas: RutaAfectada[];
}

export interface McpToolCallRequest {
  id: string;
  name: McpToolName;
  args: Record<string, unknown>;
}

export interface McpScenarioStep {
  id: string;
  tool: McpToolName;
  mode: McpToolMode;
  titulo: string;
  args: Record<string, unknown>;
  resumenConfirmacion?: string;
}

export interface McpGuidedScenario {
  id: string;
  titulo: string;
  subtitulo: string;
  promptUsuario: string;
  introduccionAsistente: string;
  cierreAsistente: string;
  /** Genera los pasos con datos reales vigentes del DemoDB (IDs, revisión y huecos). */
  construirPasos: (ahora?: Date) => McpScenarioStep[];
}

export interface McpMutationDetail {
  tool: McpToolName;
  rutasAfectadas: RutaAfectada[];
}
