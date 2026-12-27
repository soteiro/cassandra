import { ChangeDetectionStrategy, Component, input, output } from '@angular/core';
import { RouterLink } from '@angular/router';
import {
  LucideArrowRight,
  LucideChevronLeft,
  LucideChevronRight,
  LucideInfo,
} from '@lucide/angular';
import { formatCLP } from '../../../finanzas/utils/moneda.util';
import { PeriodoRentabilidad, RentabilidadResumen } from '../../data/analiticas.model';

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

  protected horasTexto(minutos: number): string {
    if (minutos <= 0) return '0 h';
    const h = minutos / 60;
    return h >= 10 ? `${Math.round(h)} h` : `${h.toFixed(1).replace(/\.0$/, '')} h`;
  }
}
