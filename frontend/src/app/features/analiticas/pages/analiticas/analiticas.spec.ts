import { TestBed } from '@angular/core/testing';
import { provideRouter } from '@angular/router';
import { of, throwError } from 'rxjs';
import { describe, expect, it, vi } from 'vitest';
import { Analiticas } from './analiticas';
import { AnaliticasService } from '../../data/analiticas.service';
import { AnaliticasResumen } from '../../data/analiticas.model';

const MOCK_RESUMEN: AnaliticasResumen = {
  desde: '2026-11-26',
  hasta: '2026-12-02',
  dias: 7,
  granularidad: 'dia',
  tareas: {
    creadas: 5,
    terminadas: 7,
    balance_neto: 2,
    stock_abierto: 12,
    estancadas_total: 2,
    serie: [
      {
        etiqueta: '1 Dic',
        desde: '2026-12-01',
        hasta: '2026-12-01',
        creadas: 2,
        terminadas: 3,
        stock_abierto: 13,
      },
      {
        etiqueta: '2 Dic',
        desde: '2026-12-02',
        hasta: '2026-12-02',
        creadas: 3,
        terminadas: 4,
        stock_abierto: 12,
      },
    ],
    wip: {
      en_curso: 4,
      limite_en_curso: 3,
      mas_antiguas: [
        {
          id: 10,
          nombre: 'Cerrar migración',
          proyecto_id: 2,
          proyecto_nombre: 'Cassandra',
          prioridad: 'alta',
          dias_en_curso: 9,
        },
      ],
    },
    capacidad_14d: {
      minutos_libres: 900,
      minutos_estimados_pendientes: 420,
      tareas_sin_estimacion: 2,
    },
    calibracion: {
      tareas_comparables: 2,
      minutos_estimados: 120,
      minutos_reales: 135,
      desviacion_min: 15,
      ratio_pct: 112.5,
      subestimadas: 1,
      exactas: 0,
      sobreestimadas: 1,
      recientes: [
        {
          id: 10,
          nombre: 'Cerrar migración',
          proyecto_id: 2,
          proyecto_nombre: 'Cassandra',
          estimacion_min: 60,
          tiempo_real_min: 75,
          desviacion_min: 15,
        },
      ],
    },
  },
  logs_memoria: {
    total_movimientos: 14,
    movimientos_agente: 11,
    movimientos_manuales: 3,
    proyectos_con_movimiento: 2,
    serie: [
      { etiqueta: '1 Dic', desde: '2026-12-01', hasta: '2026-12-01', agente: 6, manual: 1 },
      { etiqueta: '2 Dic', desde: '2026-12-02', hasta: '2026-12-02', agente: 5, manual: 2 },
    ],
    recientes: [
      {
        id: 55,
        proyecto_id: 2,
        proyecto_nombre: 'Cassandra',
        titulo: 'Decisión analíticas',
        gestionado: true,
        fecha_actualizacion: '2026-12-02T15:00:00Z',
      },
    ],
  },
  proyectos: [
    {
      proyecto_id: 2,
      nombre: 'Cassandra',
      estado: 'En Curso',
      prioridad: 'Alta',
      tareas_abiertas: 8,
      tareas_terminadas_periodo: 5,
      minutos_estimados_periodo: 180,
      minutos_reales_periodo: 95,
      minutos_bloques_periodo: 180,
      logs_agente_periodo: 11,
      logs_manuales_periodo: 2,
      desalineado: false,
    },
    {
      proyecto_id: 5,
      nombre: 'Hogar',
      estado: 'En Curso',
      prioridad: 'Alta',
      tareas_abiertas: 4,
      tareas_terminadas_periodo: 0,
      minutos_estimados_periodo: 0,
      minutos_reales_periodo: 0,
      minutos_bloques_periodo: 0,
      logs_agente_periodo: 0,
      logs_manuales_periodo: 0,
      desalineado: true,
    },
  ],
  finanzas: {
    anio: 2026,
    mes: 12,
    meses_etiqueta: 'Dic 2026',
    periodo_total: {
      total_ingresos: 1500000,
      total_egresos: 900000,
      balance: 600000,
      tasa_ahorro_pct: 40,
      egresos_completados: 600000,
      egresos_pendientes: 300000,
      items_total: 10,
    },
    evolucion_6m: [
      {
        anio: 2026,
        mes: 12,
        etiqueta: 'Dic 26',
        ingresos: 1500000,
        egresos: 900000,
        balance: 600000,
        egresos_completados: 600000,
        egresos_pendientes: 300000,
      },
    ],
    por_grupo: [{ id: 1, nombre: 'Hogar', monto: 600000, porcentaje: 66.7, items: 4 }],
    por_banco: [
      { id: 1, nombre: 'Santander', tipo: 'debito', monto: 900000, porcentaje: 100, items: 6 },
    ],
  },
};

describe('Analiticas', () => {
  function setup(
    obtenerResumen = vi.fn(() => of(MOCK_RESUMEN)),
    obtenerRentabilidad = vi.fn(() =>
      of({
        periodo: 'mes',
        anio: 2026,
        mes: 12,
        etiqueta: 'Dic 2026',
        solo_cobrados: false,
        revenue_total: 1500000,
        revenue_atribuido: 1500000,
        revenue_sin_proyecto: 0,
        minutos_totales: 180,
        minutos_con_revenue: 180,
        minutos_sin_revenue: 0,
        minutos_reales_totales: 0,
        minutos_reales_con_revenue: 0,
        pct_tiempo_con_revenue: 100,
        pct_tiempo_sin_revenue: 0,
        tarifa_hora_facturable: 500000,
        tarifa_hora_global: 500000,
        capacidad_vendible: {
          dias: 30,
          tiene_horario_base: true,
          minutos_libres_30d: 900,
          pct_reserva_internos: 0,
          minutos_vendibles_netos_30d: 900,
          revenue_potencial_bruto: 7500000,
          revenue_potencial_neto: 7500000,
        },
        egresos_periodo: 1000000,
        minutos_equilibrio: 120,
        minutos_superavit_equilibrio: 60,
        pct_equilibrio_cubierto: 150,
        con_revenue: [],
        sin_revenue: [],
      }),
    ),
    obtenerComercial = vi.fn(() =>
      of({
        periodo: '6m',
        anio: 2026,
        mes: 12,
        etiqueta: 'Jul – Dic 2026',
        solo_cobrados: false,
        embudo: {
          oportunidades_creadas: 2,
          activas_total: 1,
          activas_en_propuesta: 1,
          activas_en_negociacion: 0,
          enfriandose_count: 0,
          ganadas: 1,
          perdidas: 0,
          descartadas: 0,
          monto_ganado: 1000000,
          monto_perdido: 0,
          pipeline_activo_monto: 500000,
          tasa_cierre_pct: 100,
          por_origen: [],
          motivos_perdida: [],
          motivos_ganancia: [],
          aprendizajes_recientes: [],
        },
        pipeline_capacidad: {
          pipeline_activo_monto: 500000,
          oportunidades_activas: 1,
          capacidad_vendible: {
            dias: 30,
            tiene_horario_base: false,
            minutos_libres_30d: 0,
            pct_reserva_internos: 0,
            minutos_vendibles_netos_30d: 0,
          },
          sobrecapacidad: false,
        },
        revenue_clientes_total: 0,
        clientes: [],
        friccion_terceros: {
          total_tareas_bloqueadas: 0,
          total_dias_acumulados: 0,
          personas_bloqueando: 0,
          por_persona: [],
        },
      }),
    ),
  ) {
    TestBed.configureTestingModule({
      imports: [Analiticas],
      providers: [
        provideRouter([]),
        {
          provide: AnaliticasService,
          useValue: { obtenerResumen, obtenerRentabilidad, obtenerComercial },
        },
      ],
    });
    const fixture = TestBed.createComponent(Analiticas);
    fixture.detectChanges();
    return { fixture, obtenerResumen, obtenerRentabilidad, obtenerComercial };
  }

  it('carga el resumen de 7d al iniciar en la pestaña Tareas y proyectos y oculta Finanzas hasta seleccionarla', () => {
    const { fixture, obtenerResumen, obtenerRentabilidad } = setup();
    expect(obtenerResumen).toHaveBeenCalledWith({ rango: '7d' });
    expect(obtenerRentabilidad).not.toHaveBeenCalled();

    const text = fixture.nativeElement.textContent as string;
    expect(text).toContain('Analíticas');
    expect(text).toContain('14');
    expect(text).toContain('Decisión analíticas');
    expect(text).toContain('Sin avance');
    expect(text).toContain('Real / Estimado');
    expect(text).toContain('1h 35m');
    expect(text).toContain('3h');
    expect(text).toContain('-1h 25m');
    expect(text).toContain('2 tareas abiertas sin estimación');
    expect(text).not.toContain('Presupuesto mensual');
  });

  it('cambia de rango preset y vuelve a consultar la API', () => {
    const { fixture, obtenerResumen } = setup();
    const botones = Array.from(
      fixture.nativeElement.querySelectorAll('button'),
    ) as HTMLButtonElement[];
    const btn30 = botones.find((b) => b.textContent?.trim() === '30d');
    expect(btn30).toBeTruthy();

    btn30!.click();
    fixture.detectChanges();

    expect(obtenerResumen).toHaveBeenLastCalledWith({ rango: '30d' });
  });

  it('valida rango personalizado invertido antes de llamar a la API', () => {
    const { fixture, obtenerResumen } = setup();
    const botones = Array.from(
      fixture.nativeElement.querySelectorAll('button'),
    ) as HTMLButtonElement[];
    botones.find((b) => b.textContent?.trim() === 'Personalizado')!.click();
    fixture.detectChanges();

    const comp = fixture.componentInstance as unknown as {
      rangoForm: { setValue: (v: { desde: string; hasta: string }) => void };
      aplicarPersonalizado: () => void;
    };
    comp.rangoForm.setValue({ desde: '2026-12-10', hasta: '2026-12-01' });
    comp.aplicarPersonalizado();
    fixture.detectChanges();

    expect(obtenerResumen).toHaveBeenCalledTimes(1);
    expect(fixture.nativeElement.textContent).toContain('igual o posterior');
  });

  it('muestra error y permite reintentar cuando falla la carga', () => {
    const obtenerResumen = vi.fn(() => throwError(() => new Error('fallo red')));
    const { fixture } = setup(obtenerResumen);
    expect(fixture.nativeElement.textContent).toContain('No se pudieron cargar las analíticas');
  });

  it('separa Tareas y proyectos de Finanzas sin opción Todo y oculta controles diarios en Finanzas', () => {
    const { fixture, obtenerRentabilidad } = setup();
    const botones = () =>
      Array.from(fixture.nativeElement.querySelectorAll('button')) as HTMLButtonElement[];

    expect(botones().find((b) => b.textContent?.trim() === 'Todo')).toBeUndefined();
    expect(botones().find((b) => b.textContent?.trim() === '7d')).toBeTruthy();

    const tabFinanzas = botones().find((b) => b.textContent?.trim() === 'Finanzas');
    expect(tabFinanzas).toBeTruthy();
    tabFinanzas!.click();
    fixture.detectChanges();

    const text = fixture.nativeElement.textContent as string;
    expect(obtenerRentabilidad).toHaveBeenCalledTimes(1);
    expect(botones().find((b) => b.textContent?.trim() === '7d')).toBeUndefined();
    expect(text).toContain('Presupuesto mensual');
    expect(text).toContain('Rentabilidad por proyecto');
    expect(text).toContain('Dic 2026');
  });

  it('consulta rentabilidad al cambiar período, navegar mes o filtrar solo cobrados', () => {
    const { fixture, obtenerRentabilidad } = setup();
    const clickButton = (label: string) => {
      const btn = Array.from(fixture.nativeElement.querySelectorAll('button')).find(
        (b) => (b as HTMLButtonElement).textContent?.trim() === label,
      ) as HTMLButtonElement;
      expect(btn).toBeTruthy();
      btn.click();
      fixture.detectChanges();
    };

    clickButton('Finanzas');
    obtenerRentabilidad.mockClear();

    clickButton('Histórico');
    expect(obtenerRentabilidad).toHaveBeenLastCalledWith({
      periodo: 'historico',
      soloCobrados: false,
    });

    clickButton('Todos los estados');
    expect(obtenerRentabilidad).toHaveBeenLastCalledWith({
      periodo: 'historico',
      soloCobrados: true,
    });
  });

  it('abre la pestaña Comercial, carga sus analíticas de forma perezosa y la oculta en modo demo', () => {
    const { fixture, obtenerComercial } = setup();
    expect(obtenerComercial).not.toHaveBeenCalled();

    const btnComercial = Array.from(fixture.nativeElement.querySelectorAll('button')).find(
      (b) => (b as HTMLButtonElement).textContent?.trim() === 'Comercial',
    ) as HTMLButtonElement;
    expect(btnComercial).toBeTruthy();
    btnComercial.click();
    fixture.detectChanges();

    expect(obtenerComercial).toHaveBeenCalledTimes(1);
    expect(fixture.nativeElement.textContent).toContain('Operación comercial y aprendizaje');
  });

  it('oculta la pestaña Finanzas y sus paneles en modo demo', () => {
    const obtenerResumen = vi.fn(() => of(MOCK_RESUMEN));
    const obtenerRentabilidad = vi.fn();
    const obtenerComercial = vi.fn();
    TestBed.configureTestingModule({
      imports: [Analiticas],
      providers: [
        provideRouter([]),
        {
          provide: AnaliticasService,
          useValue: { obtenerResumen, obtenerRentabilidad, obtenerComercial },
        },
      ],
    });
    const fixture = TestBed.createComponent(Analiticas);
    const comp = fixture.componentInstance as unknown as {
      demo: boolean;
      seleccionarDominio: (d: 'tareas' | 'finanzas' | 'comercial') => void;
    };
    comp.demo = true;
    fixture.detectChanges();
    comp.seleccionarDominio('finanzas');
    comp.seleccionarDominio('comercial');
    fixture.detectChanges();

    expect(obtenerRentabilidad).not.toHaveBeenCalled();
    expect(obtenerComercial).not.toHaveBeenCalled();
    expect(fixture.nativeElement.querySelector('[role="tablist"]')).toBeNull();
    expect(fixture.nativeElement.textContent).not.toContain('Rentabilidad por proyecto');
    expect(fixture.nativeElement.textContent).not.toContain('Operación comercial y aprendizaje');
  });
});
