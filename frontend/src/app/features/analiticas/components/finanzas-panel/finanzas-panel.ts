import { Component, computed, input, output, signal } from '@angular/core';
import { RouterLink } from '@angular/router';
import { LucideArrowRight, LucideChevronLeft, LucideChevronRight } from '@lucide/angular';
import { AnaliticasFinanzas } from '../../data/analiticas.model';

type VistaDesglose = 'grupo' | 'banco';

@Component({
  selector: 'app-finanzas-panel',
  imports: [RouterLink, LucideArrowRight, LucideChevronLeft, LucideChevronRight],
  template: `
    <section class="space-y-4">
      <div class="flex flex-wrap items-center justify-between gap-3">
        <div>
          <h2 class="text-lg font-semibold text-text-main">Finanzas · Presupuesto mensual</h2>
          <p class="text-sm text-text-muted">
            Plantilla de sobres del mes (independiente del rango diario)
          </p>
        </div>

        <div class="flex flex-wrap items-center gap-3">
          <div
            class="inline-flex items-center gap-1 rounded-xl border border-surface-border bg-surface p-1"
            role="group"
            aria-label="Cambiar mes del presupuesto"
          >
            <button
              type="button"
              (click)="cambiarMes(-1)"
              class="grid size-8 cursor-pointer place-items-center rounded-lg text-text-muted transition-colors hover:bg-background hover:text-text-main focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-primary-text"
              aria-label="Mes anterior"
              title="Mes anterior"
            >
              <svg lucideChevronLeft class="size-4" aria-hidden="true" />
            </button>
            <span class="min-w-20 px-2 text-center font-mono text-xs font-semibold text-text-main">
              {{ datos().meses_etiqueta }}
            </span>
            <button
              type="button"
              (click)="cambiarMes(1)"
              class="grid size-8 cursor-pointer place-items-center rounded-lg text-text-muted transition-colors hover:bg-background hover:text-text-main focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-primary-text"
              aria-label="Mes siguiente"
              title="Mes siguiente"
            >
              <svg lucideChevronRight class="size-4" aria-hidden="true" />
            </button>
          </div>

          <a
            routerLink="/finanzas"
            class="inline-flex items-center gap-1.5 text-sm font-medium text-primary-text hover:underline"
          >
            <span>Ir a finanzas</span>
            <svg lucideArrowRight class="size-4" aria-hidden="true" />
          </a>
        </div>
      </div>

      <!-- Cinta de métricas financieras -->
      <div
        class="grid grid-cols-2 divide-y divide-surface-border rounded-2xl border border-surface-border bg-surface sm:grid-cols-4 sm:divide-x sm:divide-y-0"
      >
        <div class="p-4">
          <p class="text-xs text-text-muted">Ingresos</p>
          <p class="mt-1 font-mono text-lg font-semibold tabular-nums text-success">
            {{ formatoCLP(datos().periodo_total.total_ingresos) }}
          </p>
        </div>
        <div class="p-4">
          <p class="text-xs text-text-muted">Egresos</p>
          <p class="mt-1 font-mono text-lg font-semibold tabular-nums text-danger">
            {{ formatoCLP(datos().periodo_total.total_egresos) }}
          </p>
        </div>
        <div class="p-4">
          <p class="text-xs text-text-muted">Balance</p>
          <p
            class="mt-1 font-mono text-lg font-semibold tabular-nums"
            [class.text-success]="datos().periodo_total.balance >= 0"
            [class.text-danger]="datos().periodo_total.balance < 0"
          >
            {{ formatoCLP(datos().periodo_total.balance) }}
          </p>
        </div>
        <div class="p-4">
          <p class="text-xs text-text-muted">Pagado vs pendiente</p>
          <p class="mt-1 font-mono text-lg font-semibold tabular-nums text-text-main">
            {{ pctEjecutado() }}% pagado
          </p>
          <p class="text-xs text-text-muted tabular-nums">
            Por pagar: {{ formatoCLP(datos().periodo_total.egresos_pendientes) }}
          </p>
        </div>
      </div>

      <!-- Evolución 6 meses + Desglose -->
      <div class="grid grid-cols-1 gap-4 lg:grid-cols-[minmax(0,1.2fr)_minmax(0,0.8fr)]">
        <!-- Evolución 6 meses -->
        <div class="min-w-0 rounded-2xl border border-surface-border bg-surface p-5 space-y-3">
          <div class="flex flex-wrap items-center justify-between gap-2">
            <h3 class="text-sm font-semibold text-text-main">Evolución últimos 6 meses</h3>
            <div class="flex items-center gap-3 text-xs text-text-muted">
              <span class="inline-flex items-center gap-1.5">
                <span class="inline-block size-2.5 rounded-xs bg-success"></span>
                Ingresos
              </span>
              <span class="inline-flex items-center gap-1.5">
                <span class="inline-block size-2.5 rounded-xs bg-danger"></span>
                Egresos
              </span>
            </div>
          </div>

          <p class="h-5 truncate font-mono text-xs tabular-nums text-text-muted">
            @if (mesSeleccionado(); as ms) {
              <span class="text-text-main">
                {{ ms.etiqueta }} · Ingresos {{ formatoCLP(ms.ingresos) }} · Egresos
                {{ formatoCLP(ms.egresos) }} · Balance
                <span [class.text-success]="ms.balance >= 0" [class.text-danger]="ms.balance < 0">
                  {{ formatoCLP(ms.balance) }}
                </span>
              </span>
            } @else {
              Pasa el cursor o toca un mes para ver el detalle
            }
          </p>

          @if (!hayEvolucion()) {
            <div
              class="flex h-44 items-center justify-center rounded-xl border border-dashed border-surface-border bg-background/50 px-4 text-center text-sm text-text-muted"
            >
              Aún no hay movimientos registrados en los últimos 6 meses.
            </div>
          } @else {
            <svg
              [attr.viewBox]="'0 0 ' + width + ' ' + height"
              class="h-48 w-full select-none"
              role="img"
              aria-label="Evolución financiera de los últimos 6 meses: ingresos frente a egresos"
            >
              @for (tick of yTicks(); track tick.valor) {
                <line
                  [attr.x1]="padL"
                  [attr.x2]="width - padR"
                  [attr.y1]="tick.y"
                  [attr.y2]="tick.y"
                  stroke="var(--color-surface-border)"
                  stroke-dasharray="3 3"
                  stroke-width="1"
                />
                <text
                  [attr.x]="padL - 8"
                  [attr.y]="tick.y + 4"
                  text-anchor="end"
                  fill="var(--color-text-muted)"
                  class="font-mono text-[10px] tabular-nums"
                >
                  {{ formatoCorto(tick.valor) }}
                </text>
              }

              @for (m of barrasMes(); track m.etiqueta) {
                <g
                  class="cursor-pointer"
                  (mouseenter)="hoveredMes.set($index)"
                  (mouseleave)="hoveredMes.set(null)"
                  (click)="hoveredMes.set($index)"
                >
                  <rect
                    [attr.x]="m.xIng - 4"
                    [attr.y]="padT"
                    [attr.width]="m.w * 2 + 12"
                    [attr.height]="plotH"
                    fill="transparent"
                  />
                  @if (m.hIng > 0) {
                    <rect
                      [attr.x]="m.xIng"
                      [attr.y]="m.yIng"
                      [attr.width]="m.w"
                      [attr.height]="m.hIng"
                      rx="3"
                      fill="var(--color-success)"
                      [attr.opacity]="hoveredMes() === null || hoveredMes() === $index ? 0.9 : 0.45"
                    />
                  }
                  @if (m.hEgr > 0) {
                    <rect
                      [attr.x]="m.xEgr"
                      [attr.y]="m.yEgr"
                      [attr.width]="m.w"
                      [attr.height]="m.hEgr"
                      rx="3"
                      fill="var(--color-danger)"
                      [attr.opacity]="hoveredMes() === null || hoveredMes() === $index ? 0.9 : 0.45"
                    />
                  }
                  <text
                    [attr.x]="m.cx"
                    [attr.y]="height - 6"
                    text-anchor="middle"
                    fill="var(--color-text-muted)"
                    class="text-[11px]"
                  >
                    {{ m.etiqueta }}
                  </text>
                </g>
              }
            </svg>
          }
        </div>

        <!-- Desglose por categoría / medio de pago -->
        <div class="min-w-0 rounded-2xl border border-surface-border bg-surface p-5 space-y-4">
          <div class="flex items-center justify-between gap-2">
            <h3 class="text-sm font-semibold text-text-main">Egresos del periodo</h3>
            <div
              class="inline-flex rounded-lg border border-surface-border bg-background p-0.5 text-xs"
              role="group"
              aria-label="Agrupar egresos por"
            >
              <button
                type="button"
                (click)="vista.set('grupo')"
                class="cursor-pointer rounded-md px-2.5 py-1 font-medium transition-colors"
                [class.bg-primary]="vista() === 'grupo'"
                [class.text-on-primary]="vista() === 'grupo'"
                [class.text-text-muted]="vista() !== 'grupo'"
              >
                Categoría
              </button>
              <button
                type="button"
                (click)="vista.set('banco')"
                class="cursor-pointer rounded-md px-2.5 py-1 font-medium transition-colors"
                [class.bg-primary]="vista() === 'banco'"
                [class.text-on-primary]="vista() === 'banco'"
                [class.text-text-muted]="vista() !== 'banco'"
              >
                Medio
              </button>
            </div>
          </div>

          @if (itemsDesglose().length === 0) {
            <p class="py-8 text-center text-sm text-text-muted">
              No hay egresos registrados en {{ datos().meses_etiqueta }}.
            </p>
          } @else {
            <ul class="space-y-3">
              @for (item of itemsDesglose(); track item.nombre) {
                <li class="space-y-1">
                  <div class="flex items-baseline justify-between gap-2 text-sm">
                    <span class="truncate font-medium text-text-main">
                      {{ item.nombre }}
                      <span class="text-xs font-normal text-text-muted">({{ item.items }})</span>
                    </span>
                    <span class="shrink-0 font-mono text-xs tabular-nums text-text-main">
                      {{ formatoCLP(item.monto) }}
                      <span class="text-text-muted">· {{ item.porcentaje }}%</span>
                    </span>
                  </div>
                  <div class="h-1.5 w-full overflow-hidden rounded-full bg-background">
                    <div
                      class="h-full rounded-full bg-accent transition-all duration-300"
                      [style.width.%]="Math.min(100, item.porcentaje)"
                    ></div>
                  </div>
                </li>
              }
            </ul>
          }
        </div>
      </div>
    </section>
  `,
})
export class FinanzasPanel {
  readonly datos = input.required<AnaliticasFinanzas>();
  readonly mesCambio = output<{ anio: number; mes: number }>();
  protected readonly Math = Math;

  protected readonly vista = signal<VistaDesglose>('grupo');
  protected readonly hoveredMes = signal<number | null>(null);

  protected readonly width = 560;
  protected readonly height = 190;
  protected readonly padL = 48;
  protected readonly padR = 12;
  protected readonly padT = 12;
  protected readonly padB = 26;
  protected readonly plotH = this.height - this.padT - this.padB;

  private readonly clpFormatter = new Intl.NumberFormat('es-CL', {
    style: 'currency',
    currency: 'CLP',
    maximumFractionDigits: 0,
  });

  protected readonly pctEjecutado = computed(() => {
    const t = this.datos().periodo_total;
    if (t.total_egresos <= 0) return 0;
    return Math.round((t.egresos_completados / t.total_egresos) * 100);
  });

  protected readonly itemsDesglose = computed(() =>
    this.vista() === 'grupo' ? this.datos().por_grupo : this.datos().por_banco,
  );

  protected readonly hayEvolucion = computed(() =>
    this.datos().evolucion_6m.some((m) => m.ingresos > 0 || m.egresos > 0),
  );

  protected readonly maxMonto = computed(() => {
    const m = Math.max(0, ...this.datos().evolucion_6m.flatMap((x) => [x.ingresos, x.egresos]));
    return Math.max(m, 1);
  });

  protected readonly yTicks = computed(() => {
    const max = this.maxMonto();
    const mid = Math.round(max / 2);
    return [0, mid, max].map((valor) => ({
      valor,
      y: this.padT + this.plotH - (valor / max) * this.plotH,
    }));
  });

  protected readonly barrasMes = computed(() => {
    const meses = this.datos().evolucion_6m;
    if (!meses.length) return [];
    const max = this.maxMonto();
    const plotW = this.width - this.padL - this.padR;
    const step = plotW / meses.length;
    const gap = 4;
    const w = Math.min(20, Math.max(8, (step * 0.62 - gap) / 2));

    return meses.map((m, i) => {
      const cx = this.padL + i * step + step / 2;
      const baseY = this.padT + this.plotH;
      const hIng = (m.ingresos / max) * this.plotH;
      const hEgr = (m.egresos / max) * this.plotH;
      return {
        etiqueta: m.etiqueta,
        cx,
        w,
        xIng: cx - w - gap / 2,
        yIng: baseY - hIng,
        hIng,
        xEgr: cx + gap / 2,
        yEgr: baseY - hEgr,
        hEgr,
      };
    });
  });

  protected readonly mesSeleccionado = computed(() => {
    const idx = this.hoveredMes();
    if (idx === null) return null;
    return this.datos().evolucion_6m[idx] ?? null;
  });

  protected formatoCLP(valor: number): string {
    return this.clpFormatter.format(valor);
  }

  protected formatoCorto(valor: number): string {
    if (valor >= 1_000_000) return `${(valor / 1_000_000).toFixed(1)}M`;
    if (valor >= 1_000) return `${Math.round(valor / 1_000)}k`;
    return String(valor);
  }

  protected cambiarMes(delta: number): void {
    const { anio, mes } = this.datos();
    const d = new Date(anio, mes - 1 + delta, 1);
    this.mesCambio.emit({ anio: d.getFullYear(), mes: d.getMonth() + 1 });
  }
}
