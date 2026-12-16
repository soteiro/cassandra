/**
 * Escenarios guiados deterministas para el panel Agente MCP de la demo.
 * Funcionan 100% offline/sin API externa y sirven también como fallback cuando los
 * proveedores de IA no estén disponibles o alcancen su cuota.
 */
import { getDB, type ProyectoRow, type TareaRow } from '../mock/db';
import { diaRelativo, formatoHora, minutos, sumarDias } from '../mock/fechas';
import { describirConfirmacion } from './catalog';
import { ejecutarToolMcp } from './engine';
import type { DisponibilidadMcp, McpGuidedScenario, McpScenarioStep, MemoryContext } from './types';

function buscarProyectoPorNombre(nombreParcial: string): ProyectoRow {
  const db = getDB();
  const activos = db.proyectos.filter((p) => !p.eliminado);
  const exacto = activos.find((p) => p.nombre.toLowerCase().includes(nombreParcial.toLowerCase()));
  return exacto ?? activos[0];
}

function buscarTareaActiva(proyectoId: number, nombreParcial?: string): TareaRow | undefined {
  const db = getDB();
  const tareas = db.tareas.filter(
    (t) => !t.eliminado && t.proyect_id === proyectoId && t.estado !== 'Terminado',
  );
  if (nombreParcial) {
    const match = tareas.find((t) => t.nombre.toLowerCase().includes(nombreParcial.toLowerCase()));
    if (match) return match;
  }
  return tareas[0];
}

function leerContextoActual(proyectoId: number): MemoryContext | null {
  const res = ejecutarToolMcp('obtener_contexto', { proyecto_id: proyectoId });
  return res.ok ? (res.data as MemoryContext) : null;
}

export const ESCENARIOS_GUIADOS: readonly McpGuidedScenario[] = [
  {
    id: 'retomar-contexto',
    titulo: 'Retomar proyecto y notas',
    subtitulo: 'Lee memoria estructurada, fichas vigentes, notas del usuario y tareas en curso.',
    promptUsuario:
      '¿En qué quedé con el proyecto de Asistente PM con MCP? Revisa también mis notas antes de proponer nada.',
    introduccionAsistente:
      'Consulto el listado de proyectos, leo la memoria actual con `obtener_contexto`, reviso tus notas de usuario con `buscar_notas` y miro las tareas en curso.',
    cierreAsistente:
      'Contexto recuperado sin re-explicar nada: tienes la síntesis de 4 preguntas, fichas de decisiones previas y tus notas (que prevalecen si contradicen una ficha).',
    construirPasos: () => {
      const proyecto = buscarProyectoPorNombre('Asistente PM con MCP');
      return [
        {
          id: 'retomar-1',
          tool: 'listar_proyectos',
          mode: 'read',
          titulo: 'Listar proyectos activos',
          args: {},
        },
        {
          id: 'retomar-2',
          tool: 'obtener_contexto',
          mode: 'read',
          titulo: `Leer memoria y fichas de "${proyecto.nombre}"`,
          args: { proyecto_id: proyecto.id },
        },
        {
          id: 'retomar-3',
          tool: 'buscar_notas',
          mode: 'read',
          titulo: 'Buscar notas escritas por el usuario',
          args: { proyecto_id: proyecto.id, limit: 10 },
        },
        {
          id: 'retomar-4',
          tool: 'listar_tareas',
          mode: 'read',
          titulo: 'Consultar tareas En Curso del proyecto',
          args: { proyecto_id: proyecto.id, estado: 'En Curso', limit: 10 },
        },
      ];
    },
  },
  {
    id: 'planificar-semana',
    titulo: 'Planificar en huecos libres (PM)',
    subtitulo: 'Calcula disponibilidad real del calendario y propone un bloque con confirmación.',
    promptUsuario:
      'Actúa como PM: revisa mis tareas abiertas del proyecto MCP, mira mis huecos libres de esta semana y propón un bloque de trabajo.',
    introduccionAsistente:
      'Primero reviso las tareas abiertas y calculo tus huecos reales en los próximos 7 días con `ver_disponibilidad` (descontando actividades, terapias y bloques ya reservados). Luego te pido confirmación antes de escribir en el calendario.',
    cierreAsistente:
      'Si confirmas el bloque, quedará marcado con origen MCP en `/calendario` con `operacion_id` idempotente para evitar duplicados.',
    construirPasos: (ahora = new Date()) => {
      const proyecto = buscarProyectoPorNombre('Asistente PM con MCP');
      const tarea =
        buscarTareaActiva(proyecto.id, 'Documentar setup') ??
        buscarTareaActiva(proyecto.id) ??
        getDB().tareas.find((t) => !t.eliminado && t.estado !== 'Terminado')!;
      const desde = diaRelativo(0, ahora);
      const hasta = sumarDias(desde, 7);

      const dispRes = ejecutarToolMcp('ver_disponibilidad', { desde, hasta }, { ahora });
      const disp = dispRes.ok ? (dispRes.data as DisponibilidadMcp) : null;
      const hueco = disp?.huecos.find((h) => h.minutos >= 60) ?? disp?.huecos[0];

      const fecha = hueco ? hueco.fecha : diaRelativo(1, ahora);
      const iniMin = hueco ? minutos(hueco.hora_inicio) : 10 * 60;
      const duracion = Math.min(hueco ? hueco.minutos : 60, tarea.estimacion_min ?? 60, 90);
      const hora_inicio = formatoHora(iniMin);
      const hora_fin = formatoHora(iniMin + Math.max(30, duracion));

      const opId = `demo-plan-t${tarea.id}-${fecha}-${hora_inicio.replace(':', '')}`;
      const planArgs: Record<string, unknown> = {
        proyecto_id: tarea.proyect_id,
        tarea_id: tarea.id,
        operacion_id: opId,
        bloques: [{ fecha, hora_inicio, hora_fin }],
      };

      return [
        {
          id: 'plan-1',
          tool: 'listar_tareas',
          mode: 'read',
          titulo: 'Listar tareas abiertas del proyecto',
          args: { proyecto_id: tarea.proyect_id, estado: 'Abierto', limit: 10 },
        },
        {
          id: 'plan-2',
          tool: 'ver_disponibilidad',
          mode: 'read',
          titulo: `Calcular huecos libres (${desde} a ${hasta})`,
          args: { desde, hasta },
        },
        {
          id: 'plan-3',
          tool: 'planificar_tarea',
          mode: 'write',
          titulo: `Proponer bloque para "${tarea.nombre}"`,
          args: planArgs,
          resumenConfirmacion: describirConfirmacion('planificar_tarea', planArgs),
        },
      ];
    },
  },
  {
    id: 'desglosar-y-decidir',
    titulo: 'Crear subtarea y registrar decisión',
    subtitulo: 'Crea una subtarea idempotente y guarda una ficha en la memoria con revisión.',
    promptUsuario:
      'Crea una subtarea para validar el fallback de proveedores de IA en la demo y registra la decisión en la memoria del proyecto.',
    introduccionAsistente:
      'Leo primero `obtener_contexto` para obtener la revisión actual de memoria y preparo las dos escrituras (`crear_tarea` y `registrar_decision`) esperando tu confirmación explícita.',
    cierreAsistente:
      'Al confirmar, la nueva subtarea aparecerá en el proyecto y la ficha quedará registrada en la bitácora gestionada de memoria.',
    construirPasos: () => {
      const proyecto = buscarProyectoPorNombre('Asistente PM con MCP');
      const tareaPadre = buscarTareaActiva(proyecto.id, 'Detectar choques');
      const ctx = leerContextoActual(proyecto.id);
      const rev = ctx?.revision ?? 0;

      const crearArgs: Record<string, unknown> = {
        proyecto_id: proyecto.id,
        operacion_id: `demo-subtarea-fallback-r${rev}`,
        nombre: 'Validar avisos de fallback cuando un proveedor de IA se satura',
        descripcion:
          'Verificar que el agente degrade de Gemini Flash a Workers AI y finalmente a escenarios guiados sin perder el estado local.',
        prioridad: 'alta',
        ...(tareaPadre ? { tarea_padre_id: tareaPadre.id } : {}),
      };

      const decisionArgs: Record<string, unknown> = {
        proyecto_id: proyecto.id,
        operacion_id: `demo-decision-fallback-r${rev}`,
        revision_esperada: rev,
        ficha: {
          titulo: 'Confirmación obligatoria antes de escrituras MCP en demo pública',
          contenido:
            'Toda herramienta de escritura requiere confirmación explícita del visitante (Aplicar/Rechazar) antes de mutar DemoDB, replicando el control humano del flujo real.',
          tipo: 'decision',
          estado: 'elegida',
          fuentes: [
            { tipo: 'conversacion', referencia: 'Sesión interactiva en demo de Cassandra' },
            { tipo: 'archivo', referencia: 'frontend/src/demo/mcp/catalog.ts' },
          ],
        },
      };

      return [
        {
          id: 'decidir-1',
          tool: 'obtener_contexto',
          mode: 'read',
          titulo: `Leer revisión vigente de "${proyecto.nombre}"`,
          args: { proyecto_id: proyecto.id },
        },
        {
          id: 'decidir-2',
          tool: 'crear_tarea',
          mode: 'write',
          titulo: 'Crear subtarea con operacion_id estable',
          args: crearArgs,
          resumenConfirmacion: describirConfirmacion('crear_tarea', crearArgs),
        },
        {
          id: 'decidir-3',
          tool: 'registrar_decision',
          mode: 'write',
          titulo: `Registrar ficha de decisión (rev. ${rev})`,
          args: decisionArgs,
          resumenConfirmacion: describirConfirmacion('registrar_decision', decisionArgs),
        },
      ];
    },
  },
  {
    id: 'cerrar-con-evidencia',
    titulo: 'Cerrar tarea con tiempo real y avance',
    subtitulo: 'Marca una tarea Terminada con tiempo_real_min y actualiza la memoria del proyecto.',
    promptUsuario:
      'Marca como terminada la tarea de la demo pública con 45 minutos reales y actualiza la síntesis de memoria del proyecto.',
    introduccionAsistente:
      'Consulto el contexto y el detalle de la tarea (incluyendo sus notas) y preparo el cierre con `tiempo_real_min` y la nueva revisión de memoria para tu confirmación.',
    cierreAsistente:
      'Al confirmar, el cierre actualiza `/analiticas` (Estimado vs. real), libera bloques futuros de la tarea y crea el documento y log de memoria rev. actualizada.',
    construirPasos: () => {
      const proyecto = buscarProyectoPorNombre('Portafolio web personal');
      const tarea =
        buscarTareaActiva(proyecto.id, 'Demo pública') ??
        buscarTareaActiva(proyecto.id) ??
        getDB().tareas.find((t) => !t.eliminado && t.estado !== 'Terminado')!;
      const ctx = leerContextoActual(tarea.proyect_id);
      const rev = ctx?.revision ?? 0;
      const proyectoObjetivo = getDB().proyectos.find((p) => p.id === tarea.proyect_id) ?? proyecto;

      const cerrarArgs: Record<string, unknown> = {
        proyecto_id: tarea.proyect_id,
        tarea_id: tarea.id,
        estado: 'Terminado',
        tiempo_real_min: 45,
      };

      const avanceArgs: Record<string, unknown> = {
        proyecto_id: tarea.proyect_id,
        operacion_id: `demo-avance-cierre-t${tarea.id}-r${rev}`,
        revision_esperada: rev,
        memoria: {
          de_que_trata:
            ctx?.memoria?.de_que_trata ??
            `${proyectoObjetivo.nombre}: ${proyectoObjetivo.descripcion || 'Proyecto en demo de Cassandra.'}`,
          en_que_quede: `Completada "${tarea.nombre}" en 45 min reales (estimado: ${tarea.estimacion_min ?? 60} min). Lista para mostrar la integración MCP en vivo.`,
          por_que_asi:
            ctx?.memoria?.por_que_asi ??
            'Demo 100% aislada en el navegador con herramientas MCP reproducibles y confirmación en escrituras.',
          que_sigue: [
            'Completar capturas y texto final del caso de estudio de Cassandra.',
            'Publicar actualización en Cloudflare Pages.',
          ],
          fuentes: [
            { tipo: 'conversacion', referencia: `Cierre de tarea #${tarea.id} en demo MCP` },
          ],
        },
      };

      return [
        {
          id: 'cerrar-1',
          tool: 'obtener_contexto',
          mode: 'read',
          titulo: `Leer contexto de "${proyectoObjetivo.nombre}"`,
          args: { proyecto_id: tarea.proyect_id },
        },
        {
          id: 'cerrar-2',
          tool: 'obtener_tarea',
          mode: 'read',
          titulo: `Inspeccionar tarea #${tarea.id} y sus notas`,
          args: { proyecto_id: tarea.proyect_id, tarea_id: tarea.id },
        },
        {
          id: 'cerrar-3',
          tool: 'actualizar_tarea',
          mode: 'write',
          titulo: `Marcar "${tarea.nombre}" como Terminado (45 min)`,
          args: cerrarArgs,
          resumenConfirmacion: describirConfirmacion('actualizar_tarea', cerrarArgs),
        },
        {
          id: 'cerrar-4',
          tool: 'guardar_avance',
          mode: 'write',
          titulo: `Actualizar síntesis de memoria (rev. ${rev} → ${rev + 1})`,
          args: avanceArgs,
          resumenConfirmacion: describirConfirmacion('guardar_avance', avanceArgs),
        },
      ];
    },
  },
];

export function obtenerEscenarioGuiado(id: string): McpGuidedScenario | undefined {
  return ESCENARIOS_GUIADOS.find((e) => e.id === id);
}

/**
 * Ejecuta en seco todos los pasos de lectura de un escenario y devuelve tanto sus resultados
 * como los pasos de escritura pendientes de confirmación.
 */
export function prepararEscenarioGuiado(
  escenario: McpGuidedScenario,
  ahora = new Date(),
): {
  pasos: McpScenarioStep[];
  lecturas: { paso: McpScenarioStep; resultado: ReturnType<typeof ejecutarToolMcp> }[];
  escriturasPendientes: McpScenarioStep[];
} {
  const pasos = escenario.construirPasos(ahora);
  const lecturas: { paso: McpScenarioStep; resultado: ReturnType<typeof ejecutarToolMcp> }[] = [];
  const escriturasPendientes: McpScenarioStep[] = [];

  for (const paso of pasos) {
    if (paso.mode === 'read') {
      lecturas.push({ paso, resultado: ejecutarToolMcp(paso.tool, paso.args, { ahora }) });
    } else {
      escriturasPendientes.push(paso);
    }
  }
  return { pasos, lecturas, escriturasPendientes };
}
