import { getDB, restablecer } from '../mock/db';
import { diaRelativo } from '../mock/fechas';
import { describirConfirmacion, MCP_TOOL_DEFINITIONS, requiereConfirmacion } from './catalog';
import { ejecutarToolMcp, suscribirMutacionesDemo } from './engine';
import type {
  DisponibilidadMcp,
  IntegrationProjectList,
  IntegrationTask,
  IntegrationTaskList,
  McpMutationDetail,
  MemoryContext,
  MemoryNoteList,
  MemorySearchResult,
  MemoryWriteResult,
  PlanificacionResult,
  RemoveBlockResult,
} from './types';

function proyectoMcpId(): number {
  return getDB().proyectos.find((p) => p.nombre.includes('Asistente PM'))!.id;
}

describe('Motor MCP de la demo', () => {
  beforeEach(() => {
    localStorage.clear();
    restablecer();
  });

  it('expone las 13 herramientas de cassandra-memory con clasificación lectura/escritura', () => {
    expect(MCP_TOOL_DEFINITIONS).toHaveLength(13);
    const lecturas = MCP_TOOL_DEFINITIONS.filter((t) => !requiereConfirmacion(t.name));
    const escrituras = MCP_TOOL_DEFINITIONS.filter((t) => requiereConfirmacion(t.name));
    expect(lecturas.map((t) => t.name)).toEqual([
      'listar_proyectos',
      'obtener_contexto',
      'buscar_memoria',
      'buscar_notas',
      'listar_tareas',
      'obtener_tarea',
      'ver_disponibilidad',
    ]);
    expect(escrituras.map((t) => t.name)).toEqual([
      'crear_tarea',
      'actualizar_tarea',
      'planificar_tarea',
      'quitar_bloque',
      'guardar_avance',
      'registrar_decision',
    ]);
    expect(describirConfirmacion('quitar_bloque', { proyecto_id: 1, bloque_id: 7 })).toContain(
      '#7',
    );
  });

  it('rechaza herramientas desconocidas sin lanzar excepción', () => {
    const res = ejecutarToolMcp('herramienta_inventada', {});
    expect(res.ok).toBe(false);
    expect(res.error).toContain('desconocida');
  });

  it('listar_proyectos devuelve proyectos activos primero con todos_proyectos=true', () => {
    const res = ejecutarToolMcp('listar_proyectos');
    expect(res.ok).toBe(true);
    const data = res.data as IntegrationProjectList;
    expect(data.todos_proyectos).toBe(true);
    expect(data.proyectos.length).toBeGreaterThan(5);
    expect(data.proyectos[0].estado).toBe('En Proceso');
  });

  it('obtener_contexto y buscar_memoria leen la memoria sembrada y fichas vigentes', () => {
    const pid = proyectoMcpId();
    const ctxRes = ejecutarToolMcp('obtener_contexto', { proyecto_id: pid });
    expect(ctxRes.ok).toBe(true);
    const ctx = ctxRes.data as MemoryContext;
    expect(ctx.revision).toBeGreaterThan(0);
    expect(ctx.memoria?.de_que_trata).toContain('MCP');
    expect(ctx.fichas.length).toBeGreaterThan(0);
    expect(ctx.notas_total).toBeGreaterThan(0);

    const searchRes = ejecutarToolMcp('buscar_memoria', {
      proyecto_id: pid,
      consulta: 'minutos absolutos',
    });
    expect(searchRes.ok).toBe(true);
    const found = searchRes.data as MemorySearchResult;
    expect(found.fichas.length).toBe(1);
    expect(found.fichas[0].titulo).toContain('minutos absolutos');
  });

  it('buscar_notas filtra por consulta, tarea_id específico y tarea_id=0 (sin tarea)', () => {
    const pid = proyectoMcpId();
    const todas = ejecutarToolMcp('buscar_notas', { proyecto_id: pid }).data as MemoryNoteList;
    const sinTarea = ejecutarToolMcp('buscar_notas', { proyecto_id: pid, tarea_id: 0 })
      .data as MemoryNoteList;
    const porTexto = ejecutarToolMcp('buscar_notas', { proyecto_id: pid, consulta: 'Noche' })
      .data as MemoryNoteList;

    expect(todas.notas.length).toBeGreaterThan(sinTarea.notas.length);
    expect(sinTarea.notas.every((n) => n.tarea_id === null)).toBe(true);
    expect(porTexto.notas.length).toBe(1);
    expect(porTexto.notas[0].tarea_nombre).toContain('choques');
  });

  it('listar_tareas y obtener_tarea devuelven filtros, paginación y notas vinculadas', () => {
    const pid = proyectoMcpId();
    const principales = ejecutarToolMcp('listar_tareas', {
      proyecto_id: pid,
      tarea_padre_id: 0,
      limit: 5,
    }).data as IntegrationTaskList;
    expect(principales.tareas.length).toBe(5);
    expect(principales.tareas.every((t) => t.tarea_padre_id === null)).toBe(true);
    expect(principales.hay_mas).toBe(true);

    const choques = getDB().tareas.find((t) => t.nombre.includes('Detectar choques'))!;
    const detalle = ejecutarToolMcp('obtener_tarea', { proyecto_id: pid, tarea_id: choques.id })
      .data as IntegrationTask;
    expect(detalle.id).toBe(choques.id);
    expect(detalle.notas_total).toBeGreaterThan(0);
    expect(detalle.notas?.length).toBe(detalle.notas_total);
  });

  it('ver_disponibilidad calcula huecos, eventos, bloques y deadlines del rango', () => {
    const base = new Date(2026, 11, 16, 8, 0);
    const desde = diaRelativo(0, base);
    const hasta = diaRelativo(7, base);
    const res = ejecutarToolMcp('ver_disponibilidad', { desde, hasta }, { ahora: base });
    expect(res.ok).toBe(true);
    const disp = res.data as DisponibilidadMcp;
    expect(disp.huecos.length).toBeGreaterThan(0);
    expect(disp.minutos_libres).toBeGreaterThan(0);
    expect(disp.calendarios.length).toBeGreaterThan(0);

    const invalido = ejecutarToolMcp('ver_disponibilidad', {
      desde,
      hasta: diaRelativo(40, base),
    });
    expect(invalido.ok).toBe(false);
  });

  it('crear_tarea es idempotente por operacion_id y detecta conflicto si cambia el payload', () => {
    const pid = proyectoMcpId();
    const padre = getDB().tareas.find((t) => t.proyect_id === pid && !t.tarea_padre_id)!;
    const mutaciones: McpMutationDetail[] = [];
    const desuscribir = suscribirMutacionesDemo((d) => mutaciones.push(d));

    const req = {
      proyecto_id: pid,
      operacion_id: 'op-crear-tarea-demo-01',
      nombre: 'Subtarea de prueba MCP',
      prioridad: 'alta',
      tarea_padre_id: padre.id,
    };
    const r1 = ejecutarToolMcp('crear_tarea', req);
    const r2 = ejecutarToolMcp('crear_tarea', req);
    const rConflicto = ejecutarToolMcp('crear_tarea', { ...req, nombre: 'Otro nombre distinto' });
    desuscribir();

    expect(r1.ok).toBe(true);
    expect(r1.mutoDB).toBe(true);
    expect(r2.ok).toBe(true);
    expect(r2.mutoDB).toBe(false);
    expect((r2.data as IntegrationTask).id).toBe((r1.data as IntegrationTask).id);
    expect(mutaciones).toHaveLength(1);
    expect(rConflicto.ok).toBe(false);
    expect(rConflicto.error).toContain('conflicto');
  });

  it('normaliza peculiaridades de LLM (proyecto_id como texto, prioridad media y tarea_padre_id=0)', () => {
    const pid = proyectoMcpId();
    const res = ejecutarToolMcp('crear_tarea', {
      proyecto_id: String(pid),
      operacion_id: 'op-normalizar-llm-01',
      nombre: 'Leer sobre fotografía',
      prioridad: 'media',
      tarea_padre_id: '0',
    });
    expect(res.ok).toBe(true);
    const t = res.data as IntegrationTask;
    expect(t.proyecto_id).toBe(pid);
    expect(t.prioridad).toBe('normal');
    expect(t.tarea_padre_id).toBeNull();
  });

  it('actualizar_tarea cierra subtareas pendientes, libera bloques futuros y registra tiempo_real_min', () => {
    const pid = proyectoMcpId();
    const choques = getDB().tareas.find((t) => t.nombre.includes('Detectar choques'))!;
    const res = ejecutarToolMcp('actualizar_tarea', {
      proyecto_id: pid,
      tarea_id: choques.id,
      estado: 'Terminado',
      tiempo_real_min: 165,
    });
    expect(res.ok).toBe(true);
    const t = res.data as IntegrationTask;
    expect(t.estado).toBe('Terminado');
    expect(t.tiempo_real_min).toBe(165);
    expect(t.fecha_terminado).toBeTruthy();

    const subs = getDB().tareas.filter((s) => s.tarea_padre_id === choques.id);
    expect(subs.length).toBeGreaterThan(0);
    expect(subs.every((s) => s.estado === 'Terminado')).toBe(true);

    const hoy = diaRelativo(0);
    const bloquesFuturosActivos = getDB().bloques.filter(
      (b) => b.tarea_id === choques.id && b.fecha >= hoy && !b.liberado,
    );
    expect(bloquesFuturosActivos).toHaveLength(0);
  });

  it('planificar_tarea reserva en hueco libre, rechaza solapes, avisa fuera de hueco y permite quitar_bloque', () => {
    const base = new Date(2026, 11, 16, 7, 0);
    const pid = proyectoMcpId();
    const tarea = getDB().tareas.find((t) => t.proyect_id === pid && t.estado === 'Abierto')!;
    const disp = ejecutarToolMcp(
      'ver_disponibilidad',
      { desde: diaRelativo(0, base), hasta: diaRelativo(7, base) },
      { ahora: base },
    ).data as DisponibilidadMcp;
    const hueco = disp.huecos.find((h) => h.minutos >= 60)!;

    // 1) Bloque válido dentro de un hueco libre
    const ini = hueco.hora_inicio;
    const finH = String(Number(ini.slice(0, 2)) + 1).padStart(2, '0');
    const fin = `${finH}:${ini.slice(3, 5)}`;
    const planReq = {
      proyecto_id: pid,
      tarea_id: tarea.id,
      operacion_id: 'op-plan-hueco-valido-01',
      bloques: [{ fecha: hueco.fecha, hora_inicio: ini, hora_fin: fin }],
    };
    const r1 = ejecutarToolMcp('planificar_tarea', planReq, { ahora: base });
    expect(r1.ok).toBe(true);
    const d1 = r1.data as PlanificacionResult;
    expect(d1.bloques).toHaveLength(1);
    expect(d1.bloques[0].origen).toBe('mcp');
    expect(d1.avisos).toBeNull();

    // 2) Replay idempotente no duplica ni falla por solape
    const rReplay = ejecutarToolMcp('planificar_tarea', planReq, { ahora: base });
    expect(rReplay.ok).toBe(true);
    expect(rReplay.mutoDB).toBe(false);

    // 3) Otro operacion_id solapando el mismo bloque se rechaza
    const rSolape = ejecutarToolMcp(
      'planificar_tarea',
      { ...planReq, operacion_id: 'op-plan-solape-distinto' },
      { ahora: base },
    );
    expect(rSolape.ok).toBe(false);
    expect(rSolape.error).toContain('solapa');

    // 4) Bloque fuera de horario libre (22:00-23:00) se guarda con aviso
    const rFuera = ejecutarToolMcp(
      'planificar_tarea',
      {
        proyecto_id: pid,
        tarea_id: tarea.id,
        operacion_id: 'op-plan-fuera-hueco-01',
        bloques: [{ fecha: diaRelativo(5, base), hora_inicio: '22:00', hora_fin: '23:00' }],
      },
      { ahora: base },
    );
    expect(rFuera.ok).toBe(true);
    expect((rFuera.data as PlanificacionResult).avisos?.length).toBe(1);

    // 5) quitar_bloque elimina el bloque creado
    const bloqueId = d1.bloques[0].id;
    const rDel = ejecutarToolMcp('quitar_bloque', { proyecto_id: pid, bloque_id: bloqueId });
    expect(rDel.ok).toBe(true);
    expect((rDel.data as RemoveBlockResult).eliminado).toBe(true);
  });

  it('registrar_decision y guardar_avance validan revisión, sustituyen fichas y crean logs/docs gestionados', () => {
    const pid = proyectoMcpId();
    const ctx0 = ejecutarToolMcp('obtener_contexto', { proyecto_id: pid }).data as MemoryContext;
    const fichaViejaId = ctx0.fichas[0].id;

    // Revisión incorrecta debe fallar
    const malRev = ejecutarToolMcp('registrar_decision', {
      proyecto_id: pid,
      operacion_id: 'op-decision-rev-mala-01',
      revision_esperada: ctx0.revision + 99,
      ficha: {
        titulo: 'No debe guardarse',
        contenido: 'Contenido breve.',
        tipo: 'decision',
        estado: 'elegida',
        fuentes: [{ tipo: 'conversacion', referencia: 'test' }],
      },
    });
    expect(malRev.ok).toBe(false);
    expect(malRev.error).toContain('revisión');

    // Registrar decisión sustituyendo la ficha anterior
    const rDec = ejecutarToolMcp('registrar_decision', {
      proyecto_id: pid,
      operacion_id: 'op-decision-sustituye-01',
      revision_esperada: ctx0.revision,
      ficha: {
        titulo: 'Decisión actualizada de choques',
        contenido: 'Se mantiene el cálculo en minutos absolutos y se agrega validación en demo.',
        tipo: 'decision',
        estado: 'elegida',
        sustituye_id: fichaViejaId,
        fuentes: [{ tipo: 'archivo', referencia: 'frontend/src/demo/mcp/engine.ts' }],
      },
    });
    expect(rDec.ok).toBe(true);
    const dDec = rDec.data as MemoryWriteResult;
    expect(dDec.revision).toBe(ctx0.revision + 1);
    expect(dDec.ficha_ids).toHaveLength(1);

    // La ficha vieja ya no aparece en vigentes, pero sí con historico=true
    const vigentes = ejecutarToolMcp('buscar_memoria', { proyecto_id: pid })
      .data as MemorySearchResult;
    const historico = ejecutarToolMcp('buscar_memoria', {
      proyecto_id: pid,
      historico: true,
    }).data as MemorySearchResult;
    expect(vigentes.fichas.some((f) => f.id === fichaViejaId)).toBe(false);
    expect(historico.fichas.some((f) => f.id === fichaViejaId)).toBe(true);

    // guardar_avance crea/actualiza documento gestionado "Memoria actual" y sube revisión
    const rAvance = ejecutarToolMcp('guardar_avance', {
      proyecto_id: pid,
      operacion_id: 'op-guardar-avance-01',
      revision_esperada: dDec.revision,
      memoria: {
        de_que_trata: 'Servidor MCP de Cassandra y motor simulado para demo.',
        en_que_quede: 'Implementado motor MCP en navegador con pruebas unitarias.',
        por_que_asi: 'Aislado en build demo para no tocar producción ni APK.',
        que_sigue: ['Implementar panel UI Agente MCP en build demo.'],
        fuentes: [{ tipo: 'archivo', referencia: 'frontend/src/demo/mcp/engine.ts' }],
      },
    });
    expect(rAvance.ok).toBe(true);
    const dAvance = rAvance.data as MemoryWriteResult;
    expect(dAvance.revision).toBe(dDec.revision + 1);
    expect(dAvance.documento_id).toBeTruthy();

    const docGestionado = getDB().documentos.find((d) => d.id === dAvance.documento_id);
    expect(docGestionado?.gestionado).toBe(true);
    expect(docGestionado?.contenido).toContain('Implementado motor MCP');
  });
});
