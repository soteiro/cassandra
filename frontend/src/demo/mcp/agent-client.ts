/**
 * Controlador de sesión del Agente MCP para la demo.
 * Soporta tanto escenarios guiados deterministas (100% locales) como conversación libre
 * contra la Cloudflare Pages Function /demo-agent (Gemini Flash -> Workers AI -> fallback).
 */
import { computed, signal } from '@angular/core';
import { getDB } from '../mock/db';
import { diaRelativo } from '../mock/fechas';
import {
  describirConfirmacion,
  esToolMcp,
  MCP_TOOL_DEFINITIONS,
  modoToolMcp,
  requiereConfirmacion,
} from './catalog';
import { ejecutarToolMcp, resolverContextoConfirmacion, validarEscrituraMcp } from './engine';
import { ESCENARIOS_GUIADOS, obtenerEscenarioGuiado, prepararEscenarioGuiado } from './scenarios';
import type {
  McpGuidedScenario,
  McpToolExecutionResult,
  McpToolMode,
  McpToolName,
  RutaAfectada,
} from './types';

export type DemoAgentProvider = 'gemini' | 'cloudflare' | 'guided';

export interface DemoAgentWireToolCall {
  id: string;
  name: string;
  args: Record<string, unknown>;
  /** Firma opaca de Gemini 3; se devuelve sin tocar en el siguiente turno. */
  thought_signature?: string;
}

export interface DemoAgentWireMessage {
  role: 'user' | 'assistant' | 'tool';
  content: string;
  tool_calls?: DemoAgentWireToolCall[];
  tool_call_id?: string;
  tool_name?: string;
}

export interface DemoAgentApiRequest {
  messages: DemoAgentWireMessage[];
  today: string;
  timezone: string;
  projects?: { id: number; nombre: string; estado: string }[];
  tools: {
    name: string;
    description: string;
    parameters: unknown;
  }[];
}

export interface DemoAgentApiResponse {
  provider: 'gemini' | 'cloudflare';
  fallback_used?: boolean;
  message?: string;
  tool_calls?: DemoAgentWireToolCall[];
  notice?: string;
}

export type EstadoTrazaTool = 'ok' | 'error' | 'pendiente' | 'rechazado';

export interface TrazaToolUi {
  id: string;
  tool: McpToolName;
  mode: McpToolMode;
  titulo: string;
  args: Record<string, unknown>;
  estado: EstadoTrazaTool;
  resumenConfirmacion?: string;
  resultado?: unknown;
  error?: string;
  rutasAfectadas: RutaAfectada[];
  /** Identifica si esta escritura pertenece a una conversación libre que debe reanudarse tras confirmar. */
  continuacionLibre?: boolean;
}

export interface MensajeAgenteUi {
  id: string;
  rol: 'usuario' | 'asistente' | 'sistema';
  texto: string;
  trazas: TrazaToolUi[];
  escenarioSugeridoId?: string;
}

export type FetchAgentFn = (req: DemoAgentApiRequest) => Promise<DemoAgentApiResponse>;

const MAX_RONDAS_LIBRES = 6;
const ENDPOINT_AGENTE = '/demo-agent';

export class DemoAgentHttpError extends Error {
  constructor(
    public readonly status: number,
    message: string,
  ) {
    super(message);
    this.name = 'DemoAgentHttpError';
  }
}

export async function fetchDemoAgent(req: DemoAgentApiRequest): Promise<DemoAgentApiResponse> {
  const res = await fetch(ENDPOINT_AGENTE, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(req),
  });
  if (!res.ok) {
    let detalle = `HTTP ${res.status}`;
    try {
      const body = (await res.json()) as { error?: string };
      if (body?.error) detalle = body.error;
    } catch {
      // Sin cuerpo JSON legible.
    }
    throw new DemoAgentHttpError(res.status, detalle);
  }
  return (await res.json()) as DemoAgentApiResponse;
}

function sugerirEscenarioParaTexto(texto: string): McpGuidedScenario {
  const q = texto.toLowerCase();
  if (/planif|calendar|hueco|semana|bloque|horario/.test(q)) {
    return obtenerEscenarioGuiado('planificar-semana') ?? ESCENARIOS_GUIADOS[1];
  }
  if (/subtarea|crear|decisi|ficha|desglos/.test(q)) {
    return obtenerEscenarioGuiado('desglosar-y-decidir') ?? ESCENARIOS_GUIADOS[2];
  }
  if (/cerrar|termin|tiempo|avance|analit/.test(q)) {
    return obtenerEscenarioGuiado('cerrar-con-evidencia') ?? ESCENARIOS_GUIADOS[3];
  }
  return obtenerEscenarioGuiado('retomar-contexto') ?? ESCENARIOS_GUIADOS[0];
}

export class DemoMcpSession {
  private seq = 0;
  private historialLibre: DemoAgentWireMessage[] = [];
  private escenarioCierrePendiente: Map<string, string> = new Map();

  readonly mensajes = signal<MensajeAgenteUi[]>([]);
  readonly cargando = signal(false);
  readonly proveedorActivo = signal<DemoAgentProvider>('guided');
  readonly modoFallback = signal(false);
  readonly avisoEstado = signal<string | null>(null);

  readonly pendientesConfirmacion = computed(() =>
    this.mensajes().reduce(
      (acc, m) => acc + m.trazas.filter((t) => t.estado === 'pendiente').length,
      0,
    ),
  );

  constructor(
    private readonly llamarAgente: FetchAgentFn = fetchDemoAgent,
    private readonly ahoraFn: () => Date = () => new Date(),
  ) {}

  private nextId(prefijo: string): string {
    this.seq += 1;
    return `${prefijo}-${this.seq}`;
  }

  reiniciar(): void {
    this.historialLibre = [];
    this.escenarioCierrePendiente.clear();
    this.mensajes.set([]);
    this.cargando.set(false);
    this.avisoEstado.set(null);
    this.modoFallback.set(false);
    this.proveedorActivo.set('guided');
  }

  ejecutarEscenario(escenarioId: string): void {
    const escenario = obtenerEscenarioGuiado(escenarioId);
    if (!escenario || this.cargando()) return;

    const ahora = this.ahoraFn();
    const { lecturas, escriturasPendientes } = prepararEscenarioGuiado(escenario, ahora);

    const trazas: TrazaToolUi[] = [
      ...lecturas.map<TrazaToolUi>(({ paso, resultado }) => ({
        id: this.nextId('traza'),
        tool: paso.tool,
        mode: paso.mode,
        titulo: paso.titulo,
        args: paso.args,
        estado: resultado.ok ? 'ok' : 'error',
        resultado: resultado.data,
        error: resultado.error,
        rutasAfectadas: resultado.rutasAfectadas,
      })),
      ...escriturasPendientes.map<TrazaToolUi>((paso) => ({
        id: this.nextId('traza'),
        tool: paso.tool,
        mode: paso.mode,
        titulo: paso.titulo,
        args: paso.args,
        estado: 'pendiente',
        resumenConfirmacion:
          paso.resumenConfirmacion ?? describirConfirmacion(paso.tool, paso.args),
        rutasAfectadas: [],
      })),
    ];

    const msgAsistenteId = this.nextId('msg');
    if (escriturasPendientes.length > 0) {
      this.escenarioCierrePendiente.set(msgAsistenteId, escenario.cierreAsistente);
    }

    const textoAsistente =
      escriturasPendientes.length > 0
        ? `${escenario.introduccionAsistente}\n\nRevisa y confirma cada operación de escritura antes de aplicarla en tu navegador.`
        : `${escenario.introduccionAsistente}\n\n${escenario.cierreAsistente}`;

    this.mensajes.update((lista) => [
      ...lista,
      { id: this.nextId('msg'), rol: 'usuario', texto: escenario.promptUsuario, trazas: [] },
      { id: msgAsistenteId, rol: 'asistente', texto: textoAsistente, trazas },
    ]);
  }

  async enviarMensajeLibre(textoRaw: string): Promise<void> {
    const texto = textoRaw.trim();
    if (!texto || this.cargando() || this.pendientesConfirmacion() > 0) return;

    this.mensajes.update((lista) => [
      ...lista,
      { id: this.nextId('msg'), rol: 'usuario', texto, trazas: [] },
    ]);
    this.historialLibre.push({ role: 'user', content: texto });
    await this.continuarLoopLibre(texto);
  }

  async resolverEscritura(mensajeId: string, trazaId: string, aprobar: boolean): Promise<void> {
    const msg = this.mensajes().find((m) => m.id === mensajeId);
    const traza = msg?.trazas.find((t) => t.id === trazaId);
    if (!msg || !traza || traza.estado !== 'pendiente') return;

    let resultado: McpToolExecutionResult | null = null;
    if (aprobar) {
      resultado = ejecutarToolMcp(traza.tool, traza.args, { ahora: this.ahoraFn() });
    }

    this.mensajes.update((lista) =>
      lista.map((m) => {
        if (m.id !== mensajeId) return m;
        return {
          ...m,
          trazas: m.trazas.map((t) => {
            if (t.id !== trazaId) return t;
            if (!aprobar) {
              return { ...t, estado: 'rechazado', error: 'Operación cancelada por el usuario.' };
            }
            return {
              ...t,
              estado: resultado?.ok ? 'ok' : 'error',
              resultado: resultado?.data,
              error: resultado?.error,
              rutasAfectadas: resultado?.rutasAfectadas ?? [],
            };
          }),
        };
      }),
    );

    if (traza.continuacionLibre) {
      const payload = aprobar
        ? resultado?.ok
          ? resultado.data
          : { error: resultado?.error ?? 'Error al ejecutar herramienta' }
        : { rechazado_por_usuario: true, motivo: 'El usuario rechazó aplicar esta escritura.' };

      this.historialLibre.push({
        role: 'tool',
        tool_call_id: traza.id,
        tool_name: traza.tool,
        content: JSON.stringify(payload),
      });

      // Solo reanudamos el LLM cuando todas las escrituras pendientes de este mensaje se resolvieron.
      const quedan =
        this.mensajes()
          .find((m) => m.id === mensajeId)
          ?.trazas.some((t) => t.estado === 'pendiente') ?? false;
      if (!quedan) {
        await this.continuarLoopLibre();
      }
      return;
    }

    // Escenario guiado: si se resolvieron todas las escrituras del mensaje, añadir el cierre.
    const cierre = this.escenarioCierrePendiente.get(mensajeId);
    const quedan =
      this.mensajes()
        .find((m) => m.id === mensajeId)
        ?.trazas.some((t) => t.estado === 'pendiente') ?? false;
    if (cierre && !quedan) {
      this.escenarioCierrePendiente.delete(mensajeId);
      const aplicadas =
        this.mensajes()
          .find((m) => m.id === mensajeId)
          ?.trazas.filter((t) => t.mode === 'write' && t.estado === 'ok').length ?? 0;
      const notaFinal =
        aplicadas > 0
          ? cierre
          : 'No se aplicaron cambios en tu navegador; tus datos de ejemplo siguen intactos.';
      this.mensajes.update((lista) => [
        ...lista,
        { id: this.nextId('msg'), rol: 'asistente', texto: notaFinal, trazas: [] },
      ]);
    }
  }

  private async continuarLoopLibre(ultimoTextoUsuario = ''): Promise<void> {
    this.cargando.set(true);
    try {
      const trazasAcumuladas: TrazaToolUi[] = [];
      let mensajeFinal = '';

      for (let ronda = 0; ronda < MAX_RONDAS_LIBRES; ronda++) {
        const proyectosActivos = getDB()
          .proyectos.filter((p) => !p.eliminado)
          .slice(0, 40)
          .map((p) => ({ id: p.id, nombre: p.nombre, estado: p.estado }));

        const res = await this.llamarAgente({
          messages: this.historialLibre.slice(-18),
          today: diaRelativo(0, this.ahoraFn()),
          timezone: Intl.DateTimeFormat().resolvedOptions().timeZone || 'UTC',
          projects: proyectosActivos,
          tools: MCP_TOOL_DEFINITIONS.map((t) => ({
            name: t.name,
            description: t.description,
            parameters: t.parameters,
          })),
        });

        this.proveedorActivo.set(res.provider);
        this.modoFallback.set(Boolean(res.fallback_used));
        this.avisoEstado.set(
          res.notice ??
            (res.fallback_used
              ? 'Gemini Flash no estuvo disponible; respondiendo con fallback de Cloudflare Workers AI.'
              : null),
        );

        const calls = res.tool_calls ?? [];
        const text = (res.message ?? '').trim();

        if (calls.length === 0) {
          mensajeFinal = text || 'Listo.';
          this.historialLibre.push({ role: 'assistant', content: mensajeFinal });
          break;
        }

        this.historialLibre.push({ role: 'assistant', content: text, tool_calls: calls });

        const escrituras: TrazaToolUi[] = [];
        for (const call of calls) {
          if (!esToolMcp(call.name)) {
            this.historialLibre.push({
              role: 'tool',
              tool_call_id: call.id,
              tool_name: call.name,
              content: JSON.stringify({ error: `Herramienta desconocida: ${call.name}` }),
            });
            continue;
          }

          if (requiereConfirmacion(call.name)) {
            const validacion = validarEscrituraMcp(call.name, call.args ?? {});
            if (!validacion.ok) {
              // Argumentos inválidos: devolvemos el error al LLM para que se autocorrija
              // antes de molestar al visitante con un botón "Aplicar" que fallaría.
              this.historialLibre.push({
                role: 'tool',
                tool_call_id: call.id,
                tool_name: call.name,
                content: JSON.stringify({ error: validacion.error }),
              });
              continue;
            }
            const contexto = resolverContextoConfirmacion(validacion.args);
            escrituras.push({
              id: call.id || this.nextId('traza'),
              tool: call.name,
              mode: 'write',
              titulo: `Confirmar ${call.name}`,
              args: validacion.args,
              estado: 'pendiente',
              resumenConfirmacion: describirConfirmacion(call.name, validacion.args, contexto),
              rutasAfectadas: [],
              continuacionLibre: true,
            });
          } else {
            const exec = ejecutarToolMcp(call.name, call.args ?? {}, { ahora: this.ahoraFn() });
            trazasAcumuladas.push({
              id: call.id || this.nextId('traza'),
              tool: call.name,
              mode: modoToolMcp(call.name),
              titulo: call.name,
              args: call.args ?? {},
              estado: exec.ok ? 'ok' : 'error',
              resultado: exec.data,
              error: exec.error,
              rutasAfectadas: exec.rutasAfectadas,
            });
            this.historialLibre.push({
              role: 'tool',
              tool_call_id: call.id,
              tool_name: call.name,
              content: JSON.stringify(exec.ok ? exec.data : { error: exec.error }),
            });
          }
        }

        if (escrituras.length > 0) {
          const textoPendiente =
            text ||
            'Preparé estas operaciones de escritura sobre tus datos de ejemplo. Confirma cuáles deseas aplicar:';
          this.mensajes.update((lista) => [
            ...lista,
            {
              id: this.nextId('msg'),
              rol: 'asistente',
              texto: textoPendiente,
              trazas: [...trazasAcumuladas, ...escrituras],
            },
          ]);
          return;
        }
      }

      this.mensajes.update((lista) => [
        ...lista,
        {
          id: this.nextId('msg'),
          rol: 'asistente',
          texto:
            mensajeFinal ||
            'Alcanzado el límite de pasos por turno. Puedes continuar con otro mensaje.',
          trazas: trazasAcumuladas,
        },
      ]);
    } catch (err) {
      this.proveedorActivo.set('guided');
      this.modoFallback.set(true);
      const sugerido = sugerirEscenarioParaTexto(ultimoTextoUsuario);
      const motivo =
        err instanceof DemoAgentHttpError && err.status === 429
          ? 'Se alcanzó el límite temporal de consultas de IA.'
          : 'Los proveedores de IA (Gemini / Cloudflare) no están disponibles en este entorno o momento.';
      this.avisoEstado.set(
        `${motivo} Puedes probar el MCP al instante con los escenarios guiados.`,
      );
      this.mensajes.update((lista) => [
        ...lista,
        {
          id: this.nextId('msg'),
          rol: 'sistema',
          texto: `${motivo} Las interacciones libres están sujetas a disponibilidad de los proveedores, pero las 13 herramientas MCP siguen operando localmente en tu navegador.`,
          trazas: [],
          escenarioSugeridoId: sugerido.id,
        },
      ]);
    } finally {
      this.cargando.set(false);
    }
  }
}
