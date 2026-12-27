import { ChangeDetectionStrategy, Component, computed, input, output } from '@angular/core';
import { RouterLink } from '@angular/router';
import {
  LucideArrowRight,
  LucideBot,
  LucideChevronLeft,
  LucideChevronRight,
  LucideInfo,
} from '@lucide/angular';
import { formatCLP } from '../../../finanzas/utils/moneda.util';
import { PeriodoRentabilidad, RentabilidadResumen } from '../../data/analiticas.model';

type CapacidadVendibleVista =
  | { estado: 'sin_horario_base'; dias: number }
  | {
      estado: 'con_tarifa' | 'sin_tarifa';
      dias: number;
      minutosLibres: number;
      minutosVendibles: number;
      pctReservaInternos: number;
      tarifaFacturable: number | null;
      revenueBruto: number | null;
      revenueNeto: number | null;
    };

type EquilibrioVista =
  | { estado: 'sin_egresos' }
  | {
      estado: 'sin_tarifa';
      egresosPeriodo: number;
      pctCubierto: number | null;
    }
  | {
      estado: 'superavit' | 'equilibrio' | 'cubierto_con_sin_proyecto' | 'deficit';
      egresosPeriodo: number;
      tarifaFacturable: number;
      minutosEquilibrio: number;
      minutosFacturables: number;
      minutosSuperavit: number;
      pctCubierto: number;
      pctSoloProyectos: number | null;
      barraPct: number;
      cubierto: boolean;
      resumenBadge: string;
      notaSinProyecto: string | null;
      barraAriaLabel: string;
    };

@Component({
  selector: 'app-rentabilidad-panel',
  imports: [
    RouterLink,
    LucideArrowRight,
    LucideBot,
    LucideChevronLeft,
    LucideChevronRight,
    LucideInfo,
  ],
  templateUrl: './rentabilidad-panel.html',
  styleUrl: './rentabilidad-panel.css',
  changeDetection: ChangeDetectionStrategy.OnPush,
})
export class RentabilidadPanel {
  readonly datos = input<RentabilidadResumen | null>(null);
  readonly cargando = input<boolean>(false);
  readonly error = input<string | null>(null);
  readonly periodo = input<PeriodoRentabilidad>('mes');
  readonly soloCobrados = input<boolean>(false);

  readonly periodoChange = output<PeriodoRentabilidad>();
  readonly navegar = output<number>();
  readonly soloCobradosChange = output<boolean>();
  readonly reintentar = output<void>();

  protected readonly periodos: readonly { id: PeriodoRentabilidad; label: string }[] = [
    { id: 'mes', label: 'Mes' },
    { id: '3m', label: '3m' },
    { id: '6m', label: '6m' },
    { id: 'anio', label: 'Año' },
    { id: 'historico', label: 'Histórico' },
  ];

  protected readonly formatCLP = formatCLP;

  protected readonly capacidadVendible = computed<CapacidadVendibleVista | null>(() => {
    const d = this.datos();
    if (!d?.capacidad_vendible) return null;

    const cv = d.capacidad_vendible;
    if (!cv.tiene_horario_base) {
      return { estado: 'sin_horario_base', dias: cv.dias };
    }

    const tieneTarifa =
      d.tarifa_hora_facturable !== undefined &&
      d.tarifa_hora_facturable !== null &&
      d.tarifa_hora_facturable > 0 &&
      cv.revenue_potencial_bruto !== undefined &&
      cv.revenue_potencial_bruto !== null &&
      cv.revenue_potencial_neto !== undefined &&
      cv.revenue_potencial_neto !== null;

    return {
      estado: tieneTarifa ? 'con_tarifa' : 'sin_tarifa',
      dias: cv.dias,
      minutosLibres: cv.minutos_libres_30d,
      minutosVendibles: cv.minutos_vendibles_netos_30d,
      pctReservaInternos: cv.pct_reserva_internos,
      tarifaFacturable: tieneTarifa ? (d.tarifa_hora_facturable ?? null) : null,
      revenueBruto: tieneTarifa ? (cv.revenue_potencial_bruto ?? null) : null,
      revenueNeto: tieneTarifa ? (cv.revenue_potencial_neto ?? null) : null,
    };
  });

  protected readonly equilibrio = computed<EquilibrioVista | null>(() => {
    const d = this.datos();
    if (!d) return null;

    if (d.egresos_periodo <= 0) {
      return { estado: 'sin_egresos' };
    }

    const tarifa = d.tarifa_hora_facturable;
    const minEq = d.minutos_equilibrio;
    const minSup = d.minutos_superavit_equilibrio;
    if (
      tarifa === undefined ||
      tarifa === null ||
      tarifa <= 0 ||
      minEq === undefined ||
      minEq === null ||
      minSup === undefined ||
      minSup === null
    ) {
      return {
        estado: 'sin_tarifa',
        egresosPeriodo: d.egresos_periodo,
        pctCubierto: d.pct_equilibrio_cubierto ?? null,
      };
    }

    const pctCubierto = d.pct_equilibrio_cubierto ?? 0;
    const pctSoloProyectos =
      d.revenue_sin_proyecto > 0
        ? Math.round((d.revenue_atribuido / d.egresos_periodo) * 1000) / 10
        : null;
    const barraPct = Math.min(100, Math.max(0, pctCubierto));

    let estado: 'superavit' | 'equilibrio' | 'cubierto_con_sin_proyecto' | 'deficit';
    let resumenBadge: string;
    let cubierto: boolean;
    let notaSinProyecto: string | null = null;

    if (minSup > 0) {
      estado = 'superavit';
      cubierto = true;
      resumenBadge = `+${this.horasTexto(minSup)} por sobre equilibrio`;
    } else if (minSup === 0) {
      estado = 'equilibrio';
      cubierto = true;
      resumenBadge = 'En punto de equilibrio';
    } else if (pctCubierto >= 100 && d.revenue_sin_proyecto > 0) {
      estado = 'cubierto_con_sin_proyecto';
      cubierto = true;
      resumenBadge = 'Egresos cubiertos (incl. sin proyecto)';
      notaSinProyecto = `Solo con proyectos asignados faltan ${this.horasTexto(-minSup)}, pero +${formatCLP(d.revenue_sin_proyecto)} sin proyecto completan el ${pctCubierto}%.`;
    } else {
      estado = 'deficit';
      cubierto = false;
      resumenBadge = `Faltan ${this.horasTexto(-minSup)} para cubrir egresos`;
      if (d.revenue_sin_proyecto > 0 && pctSoloProyectos !== null) {
        notaSinProyecto = `Solo proyectos: ${pctSoloProyectos}% · Con +${formatCLP(d.revenue_sin_proyecto)} sin proyecto: ${pctCubierto}%.`;
      }
    }

    const barraAriaLabel = `Cobertura de punto de equilibrio: ${pctCubierto}% de los egresos cubiertos (${this.horasTexto(d.minutos_con_revenue)} facturables de ${this.horasTexto(minEq)} necesarias)`;

    return {
      estado,
      egresosPeriodo: d.egresos_periodo,
      tarifaFacturable: tarifa,
      minutosEquilibrio: minEq,
      minutosFacturables: d.minutos_con_revenue,
      minutosSuperavit: minSup,
      pctCubierto,
      pctSoloProyectos,
      barraPct,
      cubierto,
      resumenBadge,
      notaSinProyecto,
      barraAriaLabel,
    };
  });

  protected horasTexto(minutos: number): string {
    if (minutos <= 0) return '0 h';
    if (minutos < 6) return `${minutos} min`;
    const h = minutos / 60;
    return h >= 10 ? `${Math.round(h)} h` : `${h.toFixed(1).replace(/\.0$/, '')} h`;
  }

  protected ratioTexto(ratio: number): string {
    return `${ratio.toFixed(1).replace(/\.0$/, '')}×`;
  }

  protected ratioDetalleTexto(ratio: number, compacto = false): string {
    if (ratio > 1.05) {
      return compacto
        ? `${this.ratioTexto(ratio)} más rápido`
        : `${this.ratioTexto(ratio)} más rápido que lo estimado`;
    }
    if (ratio < 0.95) {
      return compacto
        ? `${this.ratioTexto(ratio)} del ritmo`
        : `${this.ratioTexto(ratio)} del ritmo estimado`;
    }
    return compacto ? '~1× estimado' : '~1× según lo estimado';
  }

  protected logsMcpTexto(count: number): string {
    return `${count} ${count === 1 ? 'log' : 'logs'} MCP`;
  }
}
