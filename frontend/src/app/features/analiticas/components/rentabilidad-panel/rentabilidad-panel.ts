import { ChangeDetectionStrategy, Component, computed, input, output } from '@angular/core';
import { RouterLink } from '@angular/router';
import {
  LucideArrowRight,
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

@Component({
  selector: 'app-rentabilidad-panel',
  imports: [RouterLink, LucideArrowRight, LucideChevronLeft, LucideChevronRight, LucideInfo],
  templateUrl: './rentabilidad-panel.html',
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

  protected horasTexto(minutos: number): string {
    if (minutos <= 0) return '0 h';
    const h = minutos / 60;
    return h >= 10 ? `${Math.round(h)} h` : `${h.toFixed(1).replace(/\.0$/, '')} h`;
  }
}
