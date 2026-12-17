import { getDB, restablecer } from '../mock/db';
import {
  DemoAgentHttpError,
  DemoMcpSession,
  type DemoAgentApiRequest,
  type DemoAgentApiResponse,
} from './agent-client';

describe('DemoMcpSession (controlador del Agente MCP)', () => {
  beforeEach(() => {
    localStorage.clear();
    restablecer();
  });

  it('ejecuta lecturas del escenario guiado y espera confirmación antes de mutar DemoDB', async () => {
    const base = new Date(2026, 11, 16, 7, 30);
    const sesion = new DemoMcpSession(undefined, () => base);
    const bloquesAntes = getDB().bloques.length;

    sesion.ejecutarEscenario('planificar-semana');

    expect(sesion.mensajes()).toHaveLength(2);
    expect(sesion.pendientesConfirmacion()).toBe(1);
    expect(getDB().bloques.length).toBe(bloquesAntes);

    const msgAsistente = sesion.mensajes()[1];
    const pendiente = msgAsistente.trazas.find((t) => t.estado === 'pendiente')!;
    expect(pendiente.tool).toBe('planificar_tarea');

    await sesion.resolverEscritura(msgAsistente.id, pendiente.id, true);

    expect(sesion.pendientesConfirmacion()).toBe(0);
    expect(getDB().bloques.length).toBe(bloquesAntes + 1);
    const actualizada = sesion.mensajes()[1].trazas.find((t) => t.id === pendiente.id)!;
    expect(actualizada.estado).toBe('ok');
    expect(actualizada.rutasAfectadas.some((r) => r.ruta === '/calendario')).toBe(true);
  });

  it('al rechazar una escritura en escenario guiado no muta DemoDB', async () => {
    const sesion = new DemoMcpSession();
    const tareasAntes = getDB().tareas.length;
    const logsAntes = getDB().logs.length;

    sesion.ejecutarEscenario('desglosar-y-decidir');
    const msg = sesion.mensajes()[1];
    const pendientes = msg.trazas.filter((t) => t.estado === 'pendiente');
    expect(pendientes).toHaveLength(2);

    for (const p of pendientes) {
      await sesion.resolverEscritura(msg.id, p.id, false);
    }

    expect(sesion.pendientesConfirmacion()).toBe(0);
    expect(getDB().tareas.length).toBe(tareasAntes);
    expect(getDB().logs.length).toBe(logsAntes);
    expect(sesion.mensajes().at(-1)?.texto).toContain('No se aplicaron cambios');
  });

  it('en modo libre ejecuta lecturas automáticamente, pausa en escrituras y reanuda tras confirmar', async () => {
    const pid = getDB().proyectos.find((p) => p.nombre.includes('Asistente PM'))!.id;
    const llamadas: DemoAgentApiRequest[] = [];
    const respuestas: DemoAgentApiResponse[] = [
      {
        provider: 'gemini',
        tool_calls: [{ id: 'tc-1', name: 'obtener_contexto', args: { proyecto_id: pid } }],
      },
      {
        provider: 'gemini',
        message: 'Propongo crear esta tarea de verificación:',
        tool_calls: [
          {
            id: 'tc-2',
            name: 'crear_tarea',
            args: {
              proyecto_id: pid,
              operacion_id: 'op-libre-crear-01',
              nombre: 'Validar agente libre',
            },
          },
        ],
      },
      {
        provider: 'cloudflare',
        fallback_used: true,
        message: 'Tarea creada correctamente tras tu confirmación.',
      },
    ];

    const sesion = new DemoMcpSession(async (req) => {
      llamadas.push(req);
      return respuestas.shift()!;
    });

    const tareasAntes = getDB().tareas.length;
    await sesion.enviarMensajeLibre('Revisa el proyecto y crea una tarea');

    // Lectura ejecutada automáticamente, escritura pausada esperando confirmación.
    expect(llamadas).toHaveLength(2);
    expect(sesion.proveedorActivo()).toBe('gemini');
    expect(sesion.pendientesConfirmacion()).toBe(1);
    expect(getDB().tareas.length).toBe(tareasAntes);

    const msgAsistente = sesion.mensajes().at(-1)!;
    const escritura = msgAsistente.trazas.find((t) => t.estado === 'pendiente')!;
    await sesion.resolverEscritura(msgAsistente.id, escritura.id, true);

    expect(llamadas).toHaveLength(3);
    expect(getDB().tareas.length).toBe(tareasAntes + 1);
    expect(sesion.proveedorActivo()).toBe('cloudflare');
    expect(sesion.modoFallback()).toBe(true);
    expect(sesion.avisoEstado()).toContain('Cloudflare Workers AI');
    expect(sesion.mensajes().at(-1)?.texto).toContain('Tarea creada correctamente');
  });

  it('degrada con aviso y escenario sugerido cuando los proveedores fallan o devuelven 429', async () => {
    const sesion = new DemoMcpSession(async () => {
      throw new DemoAgentHttpError(429, 'Rate limit exceeded');
    });

    await sesion.enviarMensajeLibre('Planifica mis tareas en el calendario esta semana');

    expect(sesion.proveedorActivo()).toBe('guided');
    expect(sesion.modoFallback()).toBe(true);
    expect(sesion.avisoEstado()).toContain('límite temporal');
    const msgSistema = sesion.mensajes().at(-1)!;
    expect(msgSistema.rol).toBe('sistema');
    expect(msgSistema.escenarioSugeridoId).toBe('planificar-semana');
  });

  it('pre-valida escrituras en modo libre: reenvía errores al LLM y muestra nombre del proyecto al confirmar', async () => {
    const taller = getDB().proyectos.find((p) => p.nombre.includes('fotografía'))!;
    const llamadas: DemoAgentApiRequest[] = [];
    const respuestas: DemoAgentApiResponse[] = [
      // Intento 1: proyecto inexistente -> debe reenviarse al LLM sin mostrar confirmación rota.
      {
        provider: 'gemini',
        tool_calls: [
          {
            id: 'tc-bad',
            name: 'crear_tarea',
            args: {
              proyecto_id: 999999,
              operacion_id: 'op-foto-01',
              nombre: 'Leer sobre fotografía',
            },
          },
        ],
      },
      // Intento 2: proyecto real como string + prioridad "media" + tarea_padre_id "0" -> normalizado y listo para confirmar.
      {
        provider: 'gemini',
        tool_calls: [
          {
            id: 'tc-ok',
            name: 'crear_tarea',
            args: {
              proyecto_id: String(taller.id),
              operacion_id: 'op-foto-01',
              nombre: 'Leer sobre fotografía',
              prioridad: 'media',
              tarea_padre_id: '0',
            },
          },
        ],
      },
    ];

    const sesion = new DemoMcpSession(async (req) => {
      llamadas.push(req);
      return respuestas.shift()!;
    });

    await sesion.enviarMensajeLibre('crea una tarea en taller de fotografía');

    expect(llamadas).toHaveLength(2);
    expect(llamadas[0].projects?.some((p) => p.id === taller.id)).toBe(true);
    expect(sesion.pendientesConfirmacion()).toBe(1);
    const pendiente = sesion.mensajes().at(-1)!.trazas[0];
    expect(pendiente.args['proyecto_id']).toBe(taller.id);
    expect(pendiente.args['prioridad']).toBe('normal');
    expect(pendiente.args['tarea_padre_id']).toBeUndefined();
    expect(pendiente.resumenConfirmacion).toContain(taller.nombre);
  });
});
