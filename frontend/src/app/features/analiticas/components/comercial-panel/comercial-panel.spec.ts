import { TestBed } from '@angular/core/testing';
import { provideRouter } from '@angular/router';
import { describe, expect, it, vi } from 'vitest';
import { ComercialPanel } from './comercial-panel';
import { ComercialResumen } from '../../data/analiticas.model';

const MOCK_COMERCIAL: ComercialResumen = {
  periodo: '6m',
  anio: 2026,
  mes: 12,
  etiqueta: 'Jul – Dic 2026',
  solo_cobrados: false,
  embudo: {
    oportunidades_creadas: 5,
    activas_total: 2,
    activas_en_propuesta: 1,
    activas_en_negociacion: 1,
    enfriandose_count: 1,
    ganadas: 2,
    perdidas: 1,
    descartadas: 0,
    monto_ganado: 2400000,
    monto_perdido: 600000,
    pipeline_activo_monto: 1800000,
    tasa_cierre_pct: 66.7,
    ciclo_promedio_dias: 12.5,
    ciclo_propuesta_dias: 3,
    ciclo_decision_dias: 9.5,
    por_origen: [
      {
        origen: 'Referido',
        creadas: 3,
        ganadas: 2,
        perdidas: 0,
        descartadas: 0,
        activas: 1,
        tasa_cierre_pct: 100,
        monto_ganado: 2400000,
        pipeline_monto: 900000,
      },
    ],
    motivos_perdida: [
      { motivo: 'tarde_en_cotizar', cantidad: 1, porcentaje: 100, monto_asociado: 600000 },
    ],
    motivos_ganancia: [
      { motivo: 'confianza_referido', cantidad: 2, porcentaje: 100, monto_asociado: 2400000 },
    ],
    aprendizajes_recientes: [
      {
        oportunidad_id: 9,
        titulo: 'Rediseño SaaS',
        persona_id: 3,
        persona_nombre: 'Lucía Gómez',
        etapa: 'perdida',
        motivo_cierre: 'tarde_en_cotizar',
        aprendizaje_cierre: 'Enviar propuesta dentro de 48 horas.',
        monto_estimado: 600000,
        fecha_cierre: '2026-12-10',
        dias_ciclo: 14,
      },
    ],
  },
  pipeline_capacidad: {
    pipeline_activo_monto: 1800000,
    oportunidades_activas: 2,
    capacidad_vendible: {
      dias: 30,
      tiene_horario_base: true,
      minutos_libres_30d: 1200,
      pct_reserva_internos: 20,
      minutos_vendibles_netos_30d: 960,
      revenue_potencial_bruto: 2000000,
      revenue_potencial_neto: 1600000,
    },
    tarifa_hora_referencia: 100000,
    cobertura_pipeline_pct: 112.5,
    horas_pipeline_estimadas: 18,
    sobrecapacidad: true,
  },
  revenue_clientes_total: 2400000,
  concentracion_top1_pct: 75,
  clientes: [
    {
      persona_id: 3,
      nombre: 'Lucía Gómez',
      organizacion: 'Acme Labs',
      proyectos_count: 2,
      revenue: 1800000,
      ingresos_count: 2,
      pct_revenue: 75,
      minutos_estimados: 600,
      minutos_reales: 540,
      tareas_terminadas: 6,
      tarifa_hora: 180000,
      tarifa_hora_real: 200000,
      ratio_estimado_real: 1.11,
      oportunidades_ganadas: 2,
      oportunidades_perdidas: 1,
      pipeline_monto: 900000,
      tareas_bloqueadas_activas: 0,
    },
    {
      persona_id: 4,
      nombre: 'Carlos Ruiz',
      organizacion: 'Beta Corp',
      proyectos_count: 1,
      revenue: 600000,
      ingresos_count: 1,
      pct_revenue: 25,
      minutos_estimados: 300,
      minutos_reales: 300,
      tareas_terminadas: 3,
      tarifa_hora: 120000,
      tarifa_hora_real: 120000,
      ratio_estimado_real: 1,
      oportunidades_ganadas: 0,
      oportunidades_perdidas: 0,
      pipeline_monto: 0,
      tareas_bloqueadas_activas: 1,
    },
  ],
  friccion_terceros: {
    total_tareas_bloqueadas: 1,
    total_dias_acumulados: 6,
    personas_bloqueando: 1,
    por_persona: [
      {
        persona_id: 4,
        nombre: 'Carlos Ruiz',
        organizacion: 'Beta Corp',
        tareas_bloqueadas: 1,
        dias_acumulados: 6,
        max_dias_bloqueo: 6,
        proyectos: ['Portal Beta'],
      },
    ],
  },
};

describe('ComercialPanel', () => {
  it('renderiza embudo, aprendizajes, sobrecapacidad, rentabilidad por cliente y fricción', () => {
    TestBed.configureTestingModule({
      imports: [ComercialPanel],
      providers: [provideRouter([])],
    });
    const fixture = TestBed.createComponent(ComercialPanel);
    fixture.componentRef.setInput('datos', MOCK_COMERCIAL);
    fixture.detectChanges();

    const text = fixture.nativeElement.textContent as string;
    expect(text).toContain('66.7%');
    expect(text).toContain('12.5d');
    expect(text).toContain('Pipeline supera tu capacidad neta');
    expect(text).toContain('Referido');
    expect(text).toContain('Tardé en cotizar');
    expect(text).toContain('Enviar propuesta dentro de 48 horas.');
    expect(text).toContain('Alta concentración: top 1 representa 75%');
    expect(text).toContain('Lucía Gómez');
    expect(text).toContain('Carlos Ruiz');
    expect(text).toContain('6d acum.');
  });

  it('emite cambios de período, navegación y solo cobrados', () => {
    TestBed.configureTestingModule({
      imports: [ComercialPanel],
      providers: [provideRouter([])],
    });
    const fixture = TestBed.createComponent(ComercialPanel);
    fixture.componentRef.setInput('datos', MOCK_COMERCIAL);
    const periodoSpy = vi.fn();
    const soloSpy = vi.fn();
    fixture.componentInstance.periodoChange.subscribe(periodoSpy);
    fixture.componentInstance.soloCobradosChange.subscribe(soloSpy);
    fixture.detectChanges();

    const botones = Array.from(
      fixture.nativeElement.querySelectorAll('button'),
    ) as HTMLButtonElement[];
    botones.find((b) => b.textContent?.trim() === 'Histórico')!.click();
    botones.find((b) => b.textContent?.trim() === 'Todos los estados')!.click();

    expect(periodoSpy).toHaveBeenCalledWith('historico');
    expect(soloSpy).toHaveBeenCalledWith(true);
  });
});
