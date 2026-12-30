import { ChangeDetectionStrategy, Component, computed, input, output } from '@angular/core';
import { RouterLink } from '@angular/router';
import {
  LucideAlertTriangle,
  LucideBriefcase,
  LucideChevronLeft,
  LucideChevronRight,
  LucideClock,
  LucideTrendingUp,
  LucideUsers,
} from '@lucide/angular';
import { formatCLP } from '../../../finanzas/utils/moneda.util';
import { getEtapaOportunidadMeta, getMotivoCierreLabel } from '../../../crm/utils/crm.util';
import { OportunidadEtapa } from '../../../crm/data/oportunidad.model';
import { ComercialResumen, PeriodoRentabilidad } from '../../data/analiticas.model';

@Component({
  selector: 'app-comercial-panel',
  imports: [
    RouterLink,
    LucideAlertTriangle,
    LucideBriefcase,
    LucideChevronLeft,
    LucideChevronRight,
    LucideClock,
    LucideTrendingUp,
    LucideUsers,
  ],
  templateUrl: './comercial-panel.html',
  changeDetection: ChangeDetectionStrategy.OnPush,
})
export class ComercialPanel {
  readonly datos = input<ComercialResumen | null>(null);
  readonly cargando = input<boolean>(false);
  readonly error = input<string | null>(null);
  readonly periodo = input<PeriodoRentabilidad>('6m');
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

  protected readonly cerradasTotal = computed(() => {
    const e = this.datos()?.embudo;
    if (!e) return 0;
    return e.ganadas + e.perdidas + e.descartadas;
  });

  protected readonly coberturaBarraPct = computed(() => {
    const pct = this.datos()?.pipeline_capacidad.cobertura_pipeline_pct;
    if (pct === undefined || pct === null) return 0;
    return Math.min(100, Math.max(0, pct));
  });

  protected readonly concentracionRiesgosa = computed(() => {
    const pct = this.datos()?.concentracion_top1_pct;
    return (
      pct !== undefined && pct !== null && pct >= 50 && (this.datos()?.clientes.length ?? 0) > 1
    );
  });

  protected motivoLabel(motivo: string): string {
    if (!motivo || motivo === 'sin_motivo') return 'Sin motivo registrado';
    return getMotivoCierreLabel(motivo);
  }

  protected etapaMeta(etapa: string) {
    return getEtapaOportunidadMeta(etapa as OportunidadEtapa);
  }

  protected horasTexto(minutos: number): string {
    if (minutos <= 0) return '0 h';
    if (minutos < 6) return `${minutos} min`;
    const h = minutos / 60;
    return h >= 10 ? `${Math.round(h)} h` : `${h.toFixed(1).replace(/\.0$/, '')} h`;
  }

  protected diasTexto(dias?: number): string {
    if (dias === undefined || dias === null) return '—';
    return `${dias.toFixed(1).replace(/\.0$/, '')}d`;
  }

  protected ratioTexto(ratio: number): string {
    return `${ratio.toFixed(2).replace(/\.?0+$/, '')}×`;
  }
}
