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
  pct_tiempo_con_revenue: 60,
  pct_tiempo_sin_revenue: 40,
  tarifa_hora_facturable: 500_000,
  tarifa_hora_global: 400_000,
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
      tareas_terminadas: 4,
      tareas_con_estimacion: 3,
      tareas_sin_estimacion: 1,
      tarifa_hora: 400_000,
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
      tareas_terminadas: 0,
      tareas_con_estimacion: 0,
      tareas_sin_estimacion: 0,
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
      tareas_terminadas: 2,
      tareas_con_estimacion: 2,
      tareas_sin_estimacion: 0,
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
        pct_tiempo_con_revenue: undefined,
        pct_tiempo_sin_revenue: undefined,
        tarifa_hora_facturable: undefined,
        tarifa_hora_global: undefined,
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
    expect(text).not.toContain('ingresos sin proyecto asignado');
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
