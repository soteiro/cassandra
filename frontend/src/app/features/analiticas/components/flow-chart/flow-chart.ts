import { Component, computed, input, signal } from '@angular/core';
import { PuntoSerieTareas } from '../../data/analiticas.model';

interface BarraFlujo {
  etiqueta: string;
  creadas: number;
  terminadas: number;
  stock: number;
  xCreadas: number;
  xTerminadas: number;
  w: number;
  hCreadas: number;
  yCreadas: number;
  hTerminadas: number;
  yTerminadas: number;
  cx: number;
  yStock: number;
  mostrarEtiqueta: boolean;
}

@Component({
  selector: 'app-flow-chart',
  template: `
    <div class="space-y-2">
      <div class="flex flex-wrap items-center gap-4 text-xs text-text-muted">
        <span class="inline-flex items-center gap-1.5">
          <span class="inline-block size-2.5 rounded-xs bg-warning"></span>
          Entraron
        </span>
        <span class="inline-flex items-center gap-1.5">
          <span class="inline-block size-2.5 rounded-xs bg-success"></span>
          Terminadas
        </span>
        <span class="inline-flex items-center gap-1.5">
          <span class="inline-block h-0.5 w-3.5 rounded-full bg-primary-text"></span>
          Stock abierto
        </span>
      </div>

      <p class="h-5 truncate font-mono text-xs tabular-nums text-text-muted">
        @if (seleccionado(); as sel) {
          <span class="text-text-main">
            {{ sel.etiqueta }} · +{{ sel.creadas }} / -{{ sel.terminadas }} · stock
            {{ sel.stock_abierto }}
          </span>
        } @else {
          Pasa el cursor o toca un periodo para ver el detalle
        }
      </p>

      @if (serie().length === 0) {
        <div
          class="flex h-44 items-center justify-center rounded-xl border border-dashed border-surface-border bg-background/50 px-4 text-center text-sm text-text-muted"
        >
          Sin datos de tareas para este rango.
        </div>
      } @else {
        <div class="w-full overflow-x-auto">
          <svg
            [attr.viewBox]="'0 0 ' + width + ' ' + height"
            class="h-48 w-full min-w-[320px] select-none"
            role="img"
            [attr.aria-label]="ariaLabel()"
          >
            <!-- Líneas guía -->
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

            <!-- Barras agrupadas Creadas / Terminadas -->
            @for (b of barras(); track $index) {
              <g
                class="cursor-pointer"
                (mouseenter)="hoveredIndex.set($index)"
                (mouseleave)="hoveredIndex.set(null)"
                (click)="hoveredIndex.set($index)"
              >
                <rect
                  [attr.x]="b.xCreadas - 2"
                  [attr.y]="padT"
                  [attr.width]="b.w * 2 + 6"
                  [attr.height]="plotH"
                  fill="transparent"
                />
                @if (b.hCreadas > 0) {
                  <rect
                    [attr.x]="b.xCreadas"
                    [attr.y]="b.yCreadas"
                    [attr.width]="b.w"
                    [attr.height]="b.hCreadas"
                    rx="2"
                    fill="var(--color-warning)"
                    [attr.opacity]="
                      hoveredIndex() === null || hoveredIndex() === $index ? 0.85 : 0.4
                    "
                  />
                }
                @if (b.hTerminadas > 0) {
                  <rect
                    [attr.x]="b.xTerminadas"
                    [attr.y]="b.yTerminadas"
                    [attr.width]="b.w"
                    [attr.height]="b.hTerminadas"
                    rx="2"
                    fill="var(--color-success)"
                    [attr.opacity]="
                      hoveredIndex() === null || hoveredIndex() === $index ? 0.92 : 0.4
                    "
                  />
                }
                @if (b.mostrarEtiqueta) {
                  <text
                    [attr.x]="b.cx"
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

            <!-- Línea de stock abierto -->
            @if (stockPolyline()) {
              <polyline
                [attr.points]="stockPolyline()"
                fill="none"
                stroke="var(--color-primary-text)"
                stroke-width="2"
                stroke-linecap="round"
                stroke-linejoin="round"
              />
              @for (b of barras(); track $index) {
                @if (hoveredIndex() === $index || barras().length <= 14) {
                  <circle
                    [attr.cx]="b.cx"
                    [attr.cy]="b.yStock"
                    [attr.r]="hoveredIndex() === $index ? 4 : 2.5"
                    fill="var(--color-primary-text)"
                  />
                }
              }
            }
          </svg>
        </div>
      }
    </div>
  `,
})
export class FlowChart {
  readonly serie = input.required<PuntoSerieTareas[]>();

  protected readonly width = 640;
  protected readonly height = 190;
  protected readonly padL = 32;
  protected readonly padR = 12;
  protected readonly padT = 14;
  protected readonly padB = 26;
  protected readonly plotH = this.height - this.padT - this.padB;

  protected readonly hoveredIndex = signal<number | null>(null);

  protected readonly maxFlujo = computed(() => {
    const m = Math.max(0, ...this.serie().flatMap((p) => [p.creadas, p.terminadas]));
    return Math.max(m, 1);
  });

  protected readonly stockRange = computed(() => {
    const vals = this.serie().map((p) => p.stock_abierto);
    if (!vals.length) return { min: 0, max: 1 };
    const min = Math.min(...vals);
    const max = Math.max(...vals);
    if (min === max) return { min: Math.max(0, min - 1), max: max + 1 };
    return { min, max };
  });

  protected readonly yTicks = computed(() => {
    const max = this.maxFlujo();
    const mid = Math.ceil(max / 2);
    const vals = max === 1 ? [0, 1] : [0, mid, max];
    return vals.map((valor) => ({
      valor,
      y: this.padT + this.plotH - (valor / max) * this.plotH,
    }));
  });

  protected readonly barras = computed<BarraFlujo[]>(() => {
    const data = this.serie();
    if (!data.length) return [];
    const maxF = this.maxFlujo();
    const { min: sMin, max: sMax } = this.stockRange();
    const plotW = this.width - this.padL - this.padR;
    const step = plotW / data.length;
    const gap = 2;
    const barW = Math.min(13, Math.max(3, (step * 0.68 - gap) / 2));
    const labelEvery = data.length > 16 ? Math.ceil(data.length / 8) : data.length > 10 ? 2 : 1;

    return data.map((p, i) => {
      const cx = this.padL + i * step + step / 2;
      const baseY = this.padT + this.plotH;
      const hCreadas = (p.creadas / maxF) * this.plotH;
      const hTerminadas = (p.terminadas / maxF) * this.plotH;
      const yStock =
        this.padT +
        this.plotH * 0.85 -
        ((p.stock_abierto - sMin) / Math.max(1, sMax - sMin)) * (this.plotH * 0.7);
      const mostrarEtiqueta = i % labelEvery === 0 || i === data.length - 1;

      return {
        etiqueta: p.etiqueta,
        creadas: p.creadas,
        terminadas: p.terminadas,
        stock: p.stock_abierto,
        xCreadas: cx - barW - gap / 2,
        xTerminadas: cx + gap / 2,
        w: barW,
        hCreadas,
        yCreadas: baseY - hCreadas,
        hTerminadas,
        yTerminadas: baseY - hTerminadas,
        cx,
        yStock,
        mostrarEtiqueta,
      };
    });
  });

  protected readonly stockPolyline = computed(() => {
    const bs = this.barras();
    if (bs.length < 2) return '';
    return bs.map((b) => `${b.cx.toFixed(1)},${b.yStock.toFixed(1)}`).join(' ');
  });

  protected readonly seleccionado = computed(() => {
    const idx = this.hoveredIndex();
    if (idx === null) return null;
    return this.serie()[idx] ?? null;
  });

  protected readonly ariaLabel = computed(() => {
    const c = this.serie().reduce((a, b) => a + b.creadas, 0);
    const t = this.serie().reduce((a, b) => a + b.terminadas, 0);
    return `Flujo de tareas: ${c} creadas y ${t} terminadas en el periodo.`;
  });
}
