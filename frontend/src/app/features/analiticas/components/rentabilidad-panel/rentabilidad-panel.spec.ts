import { ComponentFixture, TestBed } from '@angular/core/testing';
import { provideRouter } from '@angular/router';
import { describe, expect, it, vi } from 'vitest';
import { RentabilidadPanel } from './rentabilidad-panel';
import { PeriodoRentabilidad, RentabilidadResumen } from '../../data/analiticas.model';

const MOCK_RENTABILIDAD: RentabilidadResumen = {
  periodo: 'mes',
  anio: 2026,
  mes: 12,
  etiqueta: 'Dic 2026',
  solo_cobrados: false,
  revenue_total: 2_000_000,
  revenue_atribuido: 1_500_000,
  revenue_sin_proyecto: 500_000,
  minutos_totales: 300,
  minutos_con_revenue: 180,
  minutos_sin_revenue: 120,
  minutos_reales_totales: 105,
  minutos_reales_con_revenue: 75,
  pct_tiempo_con_revenue: 60,
  pct_tiempo_sin_revenue: 40,
  tarifa_hora_facturable: 500_000,
  tarifa_hora_global: 400_000,
  tarifa_hora_facturable_real: 1_200_000,
  tarifa_hora_global_real: 1_142_857,
  ratio_estimado_real_facturable: 5,
  ratio_estimado_real_global: 3.8,
  egresos_periodo: 1_000_000,
  minutos_equilibrio: 120,
  minutos_superavit_equilibrio: 60,
  pct_equilibrio_cubierto: 200,
  capacidad_vendible: {
    dias: 30,
    tiene_horario_base: true,
    minutos_libres_30d: 900,
    pct_reserva_internos: 40,
    minutos_vendibles_netos_30d: 540,
    revenue_potencial_bruto: 7_500_000,
    revenue_potencial_neto: 4_500_000,
  },
  con_revenue: [
    {
      proyecto_id: 1,
      nombre: 'Cliente Principal',
      estado: 'En Proceso',
      revenue: 1_200_000,
      ingresos_count: 2,
      minutos_estimados: 180,
      minutos_reales: 75,
      tareas_terminadas: 4,
      tareas_con_estimacion: 3,
      tareas_sin_estimacion: 1,
      tareas_con_tiempo_real: 2,
      tarifa_hora: 400_000,
      tarifa_hora_real: 960_000,
      ratio_estimado_real: 2.4,
      movimientos_agente: 5,
      pct_revenue: 80,
      pct_tiempo: 60,
    },
    {
      proyecto_id: 2,
      nombre: 'Licencia Pasiva',
      estado: 'Mantenimiento',
      revenue: 300_000,
      ingresos_count: 1,
      minutos_estimados: 0,
      minutos_reales: 0,
      tareas_terminadas: 0,
      tareas_con_estimacion: 0,
      tareas_sin_estimacion: 0,
      tareas_con_tiempo_real: 0,
      movimientos_agente: 0,
      pct_revenue: 20,
      pct_tiempo: 0,
    },
  ],
  sin_revenue: [
    {
      proyecto_id: 3,
      nombre: 'Cassandra',
      estado: 'En Proceso',
      revenue: 0,
      ingresos_count: 0,
      minutos_estimados: 120,
      minutos_reales: 30,
      tareas_terminadas: 2,
      tareas_con_estimacion: 2,
      tareas_sin_estimacion: 0,
      tareas_con_tiempo_real: 1,
      ratio_estimado_real: 3,
      movimientos_agente: 4,
      pct_tiempo: 40,
    },
  ],
};

describe('RentabilidadPanel', () => {
  let fixture: ComponentFixture<RentabilidadPanel>;
  let component: RentabilidadPanel;
  let el: HTMLElement;

  const setup = async (
    inputs: {
      datos?: RentabilidadResumen | null;
      cargando?: boolean;
      error?: string | null;
      periodo?: PeriodoRentabilidad;
      soloCobrados?: boolean;
    } = {},
  ) => {
    TestBed.configureTestingModule({
      imports: [RentabilidadPanel],
      providers: [provideRouter([])],
    });
    fixture = TestBed.createComponent(RentabilidadPanel);
    component = fixture.componentInstance;
    el = fixture.nativeElement;

    fixture.componentRef.setInput(
      'datos',
      inputs.datos !== undefined ? inputs.datos : MOCK_RENTABILIDAD,
    );
    fixture.componentRef.setInput('cargando', inputs.cargando ?? false);
    fixture.componentRef.setInput('error', inputs.error ?? null);
    fixture.componentRef.setInput('periodo', inputs.periodo ?? 'mes');
    fixture.componentRef.setInput('soloCobrados', inputs.soloCobrados ?? false);
    await fixture.whenStable();
  };

  it('renderiza KPIs, mix de tiempo, aviso de ingresos sin proyecto y tablas con/sin revenue', async () => {
    await setup();
    const text = el.textContent ?? '';

    expect(text).toContain('Rentabilidad por proyecto');
    expect(text).toContain('Cliente Principal');
    expect(text).toContain('1 sin estimar');
    expect(text).toContain('Licencia Pasiva');
    expect(text).toContain('Sin horas estimadas');
    expect(text).toContain('Cassandra');
    expect(text).toContain('Con revenue: 60%');
    expect(text).toContain('Sin revenue: 40%');
    expect(text).toContain('ingresos sin proyecto asignado');
  });

  it('emite periodoChange, navegar y soloCobradosChange al interactuar con los controles', async () => {
    await setup();
    const periodos: PeriodoRentabilidad[] = [];
    const navs: number[] = [];
    const cobrados: boolean[] = [];

    component.periodoChange.subscribe((p) => periodos.push(p));
    component.navegar.subscribe((d) => navs.push(d));
    component.soloCobradosChange.subscribe((c) => cobrados.push(c));

    const clickBtn = (label: string) => {
      const btn = Array.from(el.querySelectorAll('button')).find(
        (b) => b.textContent?.trim() === label,
      ) as HTMLButtonElement;
      expect(btn).toBeTruthy();
      btn.click();
    };

    clickBtn('3m');
    clickBtn('Histórico');
    (el.querySelector('[aria-label="Período anterior"]') as HTMLButtonElement).click();
    (el.querySelector('[aria-label="Período siguiente"]') as HTMLButtonElement).click();
    clickBtn('Todos los estados');

    expect(periodos).toEqual(['3m', 'historico']);
    expect(navs).toEqual([-1, 1]);
    expect(cobrados).toEqual([true]);
  });

  it('oculta la navegación de período ancla cuando periodo es historico', async () => {
    await setup({ periodo: 'historico' });
    expect(el.querySelector('[aria-label="Período anterior"]')).toBeNull();
    expect(el.querySelector('[aria-label="Período siguiente"]')).toBeNull();
  });

  it('muestra estados vacíos cuando no hay proyectos con ni sin revenue', async () => {
    await setup({
      datos: {
        ...MOCK_RENTABILIDAD,
        revenue_total: 0,
        revenue_atribuido: 0,
        revenue_sin_proyecto: 0,
        minutos_totales: 0,
        minutos_con_revenue: 0,
        minutos_sin_revenue: 0,
        minutos_reales_totales: 0,
        minutos_reales_con_revenue: 0,
        pct_tiempo_con_revenue: undefined,
        pct_tiempo_sin_revenue: undefined,
        tarifa_hora_facturable: undefined,
        tarifa_hora_global: undefined,
        tarifa_hora_facturable_real: undefined,
        tarifa_hora_global_real: undefined,
        ratio_estimado_real_facturable: undefined,
        ratio_estimado_real_global: undefined,
        egresos_periodo: 0,
        minutos_equilibrio: undefined,
        minutos_superavit_equilibrio: undefined,
        pct_equilibrio_cubierto: undefined,
        capacidad_vendible: {
          dias: 30,
          tiene_horario_base: false,
          minutos_libres_30d: 0,
          pct_reserva_internos: 0,
          minutos_vendibles_netos_30d: 0,
        },
        con_revenue: [],
        sin_revenue: [],
      },
    });
    const text = el.textContent ?? '';
    expect(text).toContain('Sin ingresos vinculados a proyectos padre');
    expect(text).toContain('Sin tareas terminadas en proyectos sin revenue');
    expect(text).toContain('No hay egresos presupuestados en Dic 2026');
    expect(text).not.toContain('ingresos sin proyecto asignado');
    expect(text).not.toContain('Real:');
  });

  it('muestra tarifa real, apalancamiento, cobertura parcial y badges MCP cuando existen datos', async () => {
    await setup();
    const text = el.textContent ?? '';

    expect(text).toContain('1.200.000/h');
    expect(text).toContain('5× más rápido que lo estimado');
    expect(text).toContain('3.8× más rápido que lo estimado');
    expect(text).toContain('960.000/h');
    expect(text).toContain('2.4× más rápido');
    expect(text).toContain('2/4 tareas con tiempo real');
    expect(text).toContain('parcial');
    expect(text).toContain('5 logs MCP');
    expect(text).toContain('4 logs MCP');
    expect(text).toContain('Real: 0.5 h');
    expect(text).toContain('3× más rápido');
  });

  it('omite tarifa real y badge MCP en proyectos y KPIs sin tiempo real ni actividad del agente', async () => {
    await setup({
      datos: {
        ...MOCK_RENTABILIDAD,
        minutos_reales_totales: 0,
        minutos_reales_con_revenue: 0,
        tarifa_hora_facturable_real: undefined,
        tarifa_hora_global_real: undefined,
        ratio_estimado_real_facturable: undefined,
        ratio_estimado_real_global: undefined,
        con_revenue: [
          {
            ...MOCK_RENTABILIDAD.con_revenue[0],
            minutos_reales: 0,
            tareas_con_tiempo_real: 0,
            tarifa_hora_real: undefined,
            ratio_estimado_real: undefined,
            movimientos_agente: 0,
          },
        ],
        sin_revenue: [
          {
            ...MOCK_RENTABILIDAD.sin_revenue[0],
            minutos_reales: 0,
            tareas_con_tiempo_real: 0,
            ratio_estimado_real: undefined,
            movimientos_agente: 0,
          },
        ],
      },
    });
    const text = el.textContent ?? '';

    expect(text).not.toContain('Real:');
    expect(text).not.toContain('con tiempo real');
    expect(text).not.toContain('logs MCP');
    expect(text).not.toContain('log MCP');
  });

  it('muestra la tarjeta de capacidad vendible con horario base, reserva internos y techo bruto vs. neto', async () => {
    await setup();
    const card = el.querySelector(
      '[aria-label="Capacidad vendible próximos 30 días"]',
    ) as HTMLElement;
    expect(card).not.toBeNull();

    const text = card.textContent ?? '';
    expect(text).toContain('Capacidad vendible (próximos 30 días)');
    expect(text).toContain('15 h');
    expect(text).toContain('9 h');
    expect(text).toContain('40% reservado');
    expect(text).toContain('4.500.000');
    expect(text).toContain('Bruto:');
    expect(text).toContain('7.500.000');
  });

  it('muestra estado guiado hacia /calendario cuando no hay horario base configurado', async () => {
    await setup({
      datos: {
        ...MOCK_RENTABILIDAD,
        capacidad_vendible: {
          dias: 30,
          tiene_horario_base: false,
          minutos_libres_30d: 0,
          pct_reserva_internos: 0,
          minutos_vendibles_netos_30d: 0,
        },
      },
    });
    const card = el.querySelector(
      '[aria-label="Capacidad vendible próximos 30 días"]',
    ) as HTMLElement;
    const text = card.textContent ?? '';

    expect(text).toContain('Configura tu horario base');
    expect(text).not.toContain('Techo de ingresos neto');
    const link = card.querySelector('a[href="/calendario"]');
    expect(link).not.toBeNull();
  });

  it('muestra horas libres y aviso limpio cuando hay horario base pero no tarifa efectiva', async () => {
    await setup({
      datos: {
        ...MOCK_RENTABILIDAD,
        tarifa_hora_facturable: undefined,
        capacidad_vendible: {
          dias: 30,
          tiene_horario_base: true,
          minutos_libres_30d: 900,
          pct_reserva_internos: 0,
          minutos_vendibles_netos_30d: 900,
        },
      },
    });
    const card = el.querySelector(
      '[aria-label="Capacidad vendible próximos 30 días"]',
    ) as HTMLElement;
    const text = card.textContent ?? '';

    expect(text).toContain('15 h');
    expect(text).toContain('Sin tarifa efectiva en Dic 2026');
    expect(text).toContain('Registra tareas estimadas en proyectos con ingresos');
  });

  it('muestra la tarjeta de punto de equilibrio en estado de superávit', async () => {
    await setup();
    const card = el.querySelector('[aria-label="Punto de equilibrio en horas"]') as HTMLElement;
    expect(card).not.toBeNull();

    const text = card.textContent ?? '';
    expect(text).toContain('Punto de equilibrio');
    expect(text).toContain('+1 h por sobre equilibrio');
    expect(text).toContain('2 h');
    expect(text).toContain('3 h');
    expect(text).toContain('200%');

    const progress = card.querySelector('progress') as HTMLProgressElement;
    expect(progress).not.toBeNull();
    expect(progress.getAttribute('value')).toBe('100');
    expect(progress.getAttribute('max')).toBe('100');
    expect(progress.classList.contains('equilibrio-progress--deficit')).toBe(false);
    expect(progress.getAttribute('aria-label')).toContain('200%');
  });

  it('muestra la tarjeta de punto de equilibrio en estado de déficit', async () => {
    await setup({
      datos: {
        ...MOCK_RENTABILIDAD,
        revenue_total: 600_000,
        revenue_atribuido: 600_000,
        revenue_sin_proyecto: 0,
        minutos_con_revenue: 120,
        tarifa_hora_facturable: 300_000,
        egresos_periodo: 1_500_000,
        minutos_equilibrio: 300,
        minutos_superavit_equilibrio: -180,
        pct_equilibrio_cubierto: 40,
      },
    });
    const card = el.querySelector('[aria-label="Punto de equilibrio en horas"]') as HTMLElement;
    const text = card.textContent ?? '';

    expect(text).toContain('Faltan 3 h para cubrir egresos');
    expect(text).toContain('5 h');
    expect(text).toContain('2 h');
    expect(text).toContain('40%');

    const progress = card.querySelector('progress') as HTMLProgressElement;
    expect(progress.getAttribute('value')).toBe('40');
    expect(progress.classList.contains('equilibrio-progress--deficit')).toBe(true);
  });

  it('aclara sin contradicción cuando los ingresos sin proyecto completan la cobertura de egresos', async () => {
    await setup({
      datos: {
        ...MOCK_RENTABILIDAD,
        revenue_atribuido: 600_000,
        revenue_sin_proyecto: 270_000,
        revenue_total: 870_000,
        minutos_con_revenue: 2580,
        tarifa_hora_facturable: 13_926,
        egresos_periodo: 744_180,
        minutos_equilibrio: 3206,
        minutos_superavit_equilibrio: -626,
        pct_equilibrio_cubierto: 116.9,
      },
    });
    const card = el.querySelector('[aria-label="Punto de equilibrio en horas"]') as HTMLElement;
    const text = card.textContent ?? '';

    expect(text).toContain('Egresos cubiertos (incl. sin proyecto)');
    expect(text).not.toContain('Faltan 10 h para cubrir egresos');
    expect(text).toContain('Cobertura total');
    expect(text).toContain('116.9%');
    expect(text).toContain('Solo proyectos: 80.6%');
    expect(text).toContain('Solo con proyectos asignados faltan');

    const progress = card.querySelector('progress') as HTMLProgressElement;
    expect(progress.getAttribute('value')).toBe('100');
    expect(progress.classList.contains('equilibrio-progress--deficit')).toBe(false);
  });

  it('muestra estado informativo limpio cuando no hay tarifa efectiva pero sí egresos', async () => {
    await setup({
      datos: {
        ...MOCK_RENTABILIDAD,
        revenue_total: 200_000,
        revenue_atribuido: 0,
        revenue_sin_proyecto: 200_000,
        minutos_con_revenue: 0,
        tarifa_hora_facturable: undefined,
        egresos_periodo: 800_000,
        minutos_equilibrio: undefined,
        minutos_superavit_equilibrio: undefined,
        pct_equilibrio_cubierto: 25,
      },
    });
    const card = el.querySelector('[aria-label="Punto de equilibrio en horas"]') as HTMLElement;
    const text = card.textContent ?? '';

    expect(text).toContain('Sin tarifa efectiva facturable');
    expect(text).toContain('25% cubierto');
    expect(card.querySelector('progress')).toBeNull();
  });

  it('muestra estado informativo limpio cuando no hay egresos en el período', async () => {
    await setup({
      datos: {
        ...MOCK_RENTABILIDAD,
        egresos_periodo: 0,
        minutos_equilibrio: 0,
        minutos_superavit_equilibrio: 180,
        pct_equilibrio_cubierto: undefined,
      },
    });
    const card = el.querySelector('[aria-label="Punto de equilibrio en horas"]') as HTMLElement;
    const text = card.textContent ?? '';

    expect(text).toContain('No hay egresos presupuestados en Dic 2026');
    expect(card.querySelector('progress')).toBeNull();
  });

  it('muestra skeleton en carga inicial y alerta con reintento en error', async () => {
    await setup({ datos: null, cargando: true });
    expect(el.querySelector('[aria-busy="true"]')).not.toBeNull();

    const retrySpy = vi.fn();
    component.reintentar.subscribe(retrySpy);
    fixture.componentRef.setInput('cargando', false);
    fixture.componentRef.setInput('error', 'Error de red');
    await fixture.whenStable();

    expect(el.querySelector('[role="alert"]')?.textContent).toContain('Error de red');
    const retryBtn = Array.from(el.querySelectorAll('button')).find(
      (b) => b.textContent?.trim() === 'Reintentar',
    ) as HTMLButtonElement;
    retryBtn.click();
    expect(retrySpy).toHaveBeenCalledTimes(1);
  });
});
