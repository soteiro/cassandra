import { Component, computed, input, signal } from '@angular/core';
import { PuntoSerieLogs } from '../../data/analiticas.model';

interface BarraLog {
  etiqueta: string;
  agente: number;
  manual: number;
  total: number;
  x: number;
  w: number;
  hAgente: number;
  yAgente: number;
  hManual: number;
  yManual: number;
  mostrarEtiqueta: boolean;
}

@Component({
  selector: 'app-logs-chart',
  template: `
    <div class="space-y-2">
      <div class="flex flex-wrap items-center gap-4 text-xs text-text-muted">
        <span class="inline-flex items-center gap-1.5">
          <span class="inline-block size-2.5 rounded-xs bg-accent"></span>
          Memoria del agente
        </span>
        <span class="inline-flex items-center gap-1.5">
          <span class="inline-block size-2.5 rounded-xs bg-insight"></span>
          Bitácora manual
        </span>
      </div>

      <p class="h-5 truncate font-mono text-xs tabular-nums text-text-muted">
        @if (seleccionado(); as sel) {
          <span class="text-text-main">
            {{ sel.etiqueta }} · {{ sel.agente }} agente · {{ sel.manual }} manual
          </span>
        } @else {
          Pasa el cursor o toca una barra para ver el detalle
        }
      </p>

      @if (!hayDatos()) {
        <div
          class="flex h-44 items-center justify-center rounded-xl border border-dashed border-surface-border bg-background/50 px-4 text-center text-sm text-text-muted"
        >
          Sin movimientos en project_logs durante este periodo.
        </div>
      } @else {
        <div class="w-full overflow-x-auto">
          <svg
            [attr.viewBox]="'0 0 ' + width + ' ' + height"
            class="h-48 w-full min-w-[320px] select-none"
            role="img"
            [attr.aria-label]="ariaLabel()"
          >
            <!-- Líneas guía horizontales -->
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
                {{ tick.valor }}
              </text>
            }

            <!-- Barras apiladas -->
            @for (b of barras(); track $index) {
              <g
                class="cursor-pointer"
                (mouseenter)="hoveredIndex.set($index)"
                (mouseleave)="hoveredIndex.set(null)"
                (click)="hoveredIndex.set($index)"
              >
                <!-- Área táctil/hover -->
                <rect
                  [attr.x]="b.x - 2"
                  [attr.y]="padT"
                  [attr.width]="b.w + 4"
                  [attr.height]="plotH"
                  fill="transparent"
                />

                @if (b.hAgente > 0) {
                  <rect
                    [attr.x]="b.x"
                    [attr.y]="b.yAgente"
                    [attr.width]="b.w"
                    [attr.height]="b.hAgente"
                    rx="3"
                    fill="var(--color-accent)"
                    [attr.opacity]="
                      hoveredIndex() === null || hoveredIndex() === $index ? 0.92 : 0.45
                    "
                  />
                }
                @if (b.hManual > 0) {
                  <rect
                    [attr.x]="b.x"
                    [attr.y]="b.yManual"
                    [attr.width]="b.w"
                    [attr.height]="b.hManual"
                    rx="3"
                    fill="var(--color-insight)"
                    [attr.opacity]="
                      hoveredIndex() === null || hoveredIndex() === $index ? 0.9 : 0.45
                    "
                  />
                }

                @if (b.mostrarEtiqueta) {
                  <text
                    [attr.x]="b.x + b.w / 2"
                    [attr.y]="height - 6"
                    text-anchor="middle"
                    fill="var(--color-text-muted)"
                    class="text-[10px]"
                  >
                    {{ b.etiqueta }}
                  </text>
                }
              </g>
            }
          </svg>
        </div>
      }
    </div>
  `,
})
export class LogsChart {
  readonly serie = input.required<PuntoSerieLogs[]>();

  protected readonly width = 640;
  protected readonly height = 190;
  protected readonly padL = 32;
  protected readonly padR = 12;
  protected readonly padT = 12;
  protected readonly padB = 26;
  protected readonly plotH = this.height - this.padT - this.padB;

  protected readonly hoveredIndex = signal<number | null>(null);

  protected readonly hayDatos = computed(() =>
    this.serie().some((p) => p.agente > 0 || p.manual > 0),
  );

  protected readonly maxVal = computed(() => {
    const m = Math.max(0, ...this.serie().map((p) => p.agente + p.manual));
    return Math.max(m, 1);
  });

  protected readonly yTicks = computed(() => {
    const max = this.maxVal();
    const mid = Math.ceil(max / 2);
    const vals = max === 1 ? [0, 1] : [0, mid, max];
    return vals.map((valor) => ({
      valor,
      y: this.padT + this.plotH - (valor / max) * this.plotH,
    }));
  });

  protected readonly barras = computed<BarraLog[]>(() => {
    const data = this.serie();
    if (!data.length) return [];
    const max = this.maxVal();
    const plotW = this.width - this.padL - this.padR;
    const step = plotW / data.length;
    const barW = Math.min(28, Math.max(5, step * 0.62));
    const labelEvery = data.length > 16 ? Math.ceil(data.length / 8) : data.length > 10 ? 2 : 1;

    return data.map((p, i) => {
      const total = p.agente + p.manual;
      const hAgente = (p.agente / max) * this.plotH;
      const hManual = (p.manual / max) * this.plotH;
      const baseY = this.padT + this.plotH;
      const yAgente = baseY - hAgente;
      const yManual = yAgente - hManual;
      const x = this.padL + i * step + (step - barW) / 2;
      const mostrarEtiqueta = i % labelEvery === 0 || i === data.length - 1;
      return {
        etiqueta: p.etiqueta,
        agente: p.agente,
        manual: p.manual,
        total,
        x,
        w: barW,
        hAgente,
        yAgente,
        hManual,
        yManual,
        mostrarEtiqueta,
      };
    });
  });

  protected readonly seleccionado = computed(() => {
    const idx = this.hoveredIndex();
    if (idx === null) return null;
    return this.serie()[idx] ?? null;
  });

  protected readonly ariaLabel = computed(() => {
    const totalA = this.serie().reduce((a, b) => a + b.agente, 0);
    const totalM = this.serie().reduce((a, b) => a + b.manual, 0);
    return `Actividad de project_logs: ${totalA} movimientos de memoria del agente y ${totalM} manuales.`;
  });
}
