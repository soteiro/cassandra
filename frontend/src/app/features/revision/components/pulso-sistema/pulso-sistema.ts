import { Component, computed, input, output } from '@angular/core';
import { RouterLink } from '@angular/router';
import { PulsoRevision } from '../../data/revision.model';

/**
 * Vista compacta "Pulso del sistema" para /revision: flujo vs stock semanal,
 * capacidad vs carga a 14 días y WIP actual con edad.
 */
@Component({
  selector: 'app-pulso-sistema',
  imports: [RouterLink],
  template: `
    <section
      aria-label="Pulso del sistema"
      class="p-4 bg-surface border border-surface-border rounded-xl space-y-4"
    >
      <div class="flex items-center justify-between gap-2">
        <h2 class="text-xs font-semibold uppercase tracking-wider text-text-muted">
          Pulso del sistema
        </h2>
        @if (pulso(); as p) {
          <span class="text-[11px] font-mono tabular-nums text-text-muted">
            Últimas {{ p.flujo_semanal.length }} semanas
          </span>
        }
      </div>

      @if (cargando() && !pulso()) {
        <p class="text-xs text-text-muted animate-pulse">Calculando pulso del sistema…</p>
      } @else if (error()) {
        <div class="flex items-center justify-between gap-3 text-xs text-danger" role="alert">
          <span>No se pudo cargar el pulso del sistema.</span>
          <button
            type="button"
            (click)="reintentar.emit()"
            class="px-2.5 py-1 rounded-lg border border-surface-border text-text-main hover:border-primary cursor-pointer"
          >
            Reintentar
          </button>
        </div>
      } @else if (pulso(); as p) {
        <!-- 1. Flujo vs Stock -->
        <div class="space-y-2">
          <p class="text-xs text-text-main">{{ fraseFlujo() }}</p>
          @if (barras().length > 0) {
            <div class="space-y-1.5">
              <svg
                viewBox="0 0 360 96"
                class="w-full h-24 overflow-visible"
                role="img"
                aria-label="Flujo semanal de tareas creadas, terminadas y stock abierto"
              >
                @for (b of barras(); track b.desde) {
                  <rect
                    [attr.x]="b.xCreadas"
                    [attr.y]="b.yCreadas"
                    [attr.width]="b.ancho"
                    [attr.height]="b.hCreadas"
                    rx="1.5"
                    class="fill-primary/45"
                  >
                    <title>{{ b.desde }}: {{ b.creadas }} creadas</title>
                  </rect>
                  <rect
                    [attr.x]="b.xTerminadas"
                    [attr.y]="b.yTerminadas"
                    [attr.width]="b.ancho"
                    [attr.height]="b.hTerminadas"
                    rx="1.5"
                    class="fill-success"
                  >
                    <title>{{ b.desde }}: {{ b.terminadas }} terminadas</title>
                  </rect>
                }
                @if (lineaStock()) {
                  <polyline
                    [attr.points]="lineaStock()"
                    fill="none"
                    stroke-width="2"
                    stroke-linecap="round"
                    stroke-linejoin="round"
                    class="stroke-accent"
                  />
                }
              </svg>
              <div
                class="flex flex-wrap items-center justify-between gap-2 text-[11px] text-text-muted"
              >
                <div class="flex items-center gap-3">
                  <span class="inline-flex items-center gap-1">
                    <span class="inline-block size-2 rounded-xs bg-primary/45"></span>
                    Entraron
                  </span>
                  <span class="inline-flex items-center gap-1">
                    <span class="inline-block size-2 rounded-xs bg-success"></span>
                    Salieron
                  </span>
                  <span class="inline-flex items-center gap-1">
                    <span class="inline-block w-3 h-0.5 bg-accent"></span>
                    Stock abierto ({{ stockActual() }})
                  </span>
                </div>
                <span class="font-mono tabular-nums">
                  {{ p.flujo_semanal[0].desde }} →
                  {{ p.flujo_semanal[p.flujo_semanal.length - 1].hasta }}
                </span>
              </div>
            </div>
          }
        </div>

        <!-- 2. Capacidad vs Carga (14 días) y 3. WIP actual y edad -->
        <div class="grid grid-cols-1 sm:grid-cols-2 gap-3 pt-2 border-t border-surface-border">
          <!-- Capacidad 14d -->
          <div class="space-y-2">
            <div class="flex items-baseline justify-between gap-2">
              <h3 class="text-xs font-semibold text-text-main">Capacidad (14 días)</h3>
              <span
                class="text-xs font-mono font-semibold tabular-nums"
                [class.text-danger]="capacidadSobrecargada()"
                [class.text-text-main]="!capacidadSobrecargada()"
              >
                {{ horasTexto(p.capacidad_14d.minutos_estimados_pendientes) }} vs
                {{ horasTexto(p.capacidad_14d.minutos_libres) }} libres
              </span>
            </div>
            <div class="h-2 w-full overflow-hidden rounded-full bg-background">
              <div
                class="h-full rounded-full transition-all duration-300"
                [class.bg-danger]="capacidadSobrecargada()"
                [class.bg-success]="!capacidadSobrecargada()"
                [style.width.%]="capacidadPct()"
              ></div>
            </div>
            @if (p.capacidad_14d.tareas_sin_estimacion > 0) {
              <p
                class="rounded-lg border border-warning-border bg-warning-surface px-2.5 py-1.5 text-[11px] text-warning-text"
              >
                Hay {{ p.capacidad_14d.tareas_sin_estimacion }}
                {{
                  p.capacidad_14d.tareas_sin_estimacion === 1
                    ? 'tarea abierta sin estimación'
                    : 'tareas abiertas sin estimación'
                }}: la carga real puede ser mayor.
              </p>
            } @else {
              <p class="text-[11px] text-text-muted"
                >Todas las tareas relevantes tienen estimación.</p
              >
            }
          </div>

          <!-- WIP actual y edad -->
          <div class="space-y-2">
            <div class="flex items-center justify-between gap-2">
              <h3 class="text-xs font-semibold text-text-main">En curso (WIP)</h3>
              <span
                class="rounded-lg border px-2 py-0.5 text-[11px] font-mono font-semibold tabular-nums"
                [class]="
                  wipExcedido()
                    ? 'border-warning-border bg-warning-surface text-warning-text'
                    : 'border-surface-border bg-background text-text-main'
                "
              >
                {{ p.wip.en_curso }} / {{ p.wip.limite_en_curso }} en curso
              </span>
            </div>
            @if (p.wip.mas_antiguas.length === 0) {
              <p class="text-[11px] text-text-muted">Sin tareas en curso ahora mismo.</p>
            } @else {
              <ul class="space-y-1">
                @for (t of p.wip.mas_antiguas; track t.id) {
                  <li class="flex items-baseline justify-between gap-2 text-[11px]">
                    <a
                      [routerLink]="['/proyectos', t.proyecto_id]"
                      class="truncate text-text-main hover:text-primary-text hover:underline"
                    >
                      {{ t.nombre }}
                    </a>
                    <span
                      class="shrink-0 font-mono tabular-nums"
                      [class.text-warning-text]="t.dias_en_curso >= 7"
                      [class.text-text-muted]="t.dias_en_curso < 7"
                    >
                      {{ t.dias_en_curso }}d en curso
                    </span>
                  </li>
                }
              </ul>
            }
          </div>
        </div>
      }
    </section>
  `,
})
export class PulsoSistema {
  readonly pulso = input<PulsoRevision | undefined>(undefined);
  readonly cargando = input(false);
  readonly error = input(false);
  readonly reintentar = output<void>();

  protected readonly stockActual = computed(() => {
    const f = this.pulso()?.flujo_semanal ?? [];
    return f.length ? f[f.length - 1].stock_abierto : 0;
  });

  protected readonly fraseFlujo = computed(() => {
    const f = this.pulso()?.flujo_semanal ?? [];
    if (f.length === 0) return 'Aún no hay suficientes semanas para calcular el flujo.';
    const ult4 = f.slice(-4);
    const creadas = ult4.reduce((s, w) => s + w.creadas, 0);
    const terminadas = ult4.reduce((s, w) => s + w.terminadas, 0);
    const diff = creadas - terminadas;
    const n = ult4.length;
    if (creadas === 0 && terminadas === 0) {
      return `En las últimas ${n} semanas no hubo movimiento; el stock abierto sigue en ${this.stockActual()}.`;
    }
    if (diff > 0) {
      return `En las últimas ${n} semanas entraron ${creadas} y salieron ${terminadas}: el stock subió ${diff}.`;
    }
    if (diff < 0) {
      return `En las últimas ${n} semanas entraron ${creadas} y salieron ${terminadas}: el stock bajó ${Math.abs(diff)}.`;
    }
    return `En las últimas ${n} semanas entraron ${creadas} y salieron ${terminadas}: el stock se mantuvo estable.`;
  });

  protected readonly barras = computed(() => {
    const f = this.pulso()?.flujo_semanal ?? [];
    if (f.length === 0) return [];
    const maxFlujo = Math.max(1, ...f.map((w) => Math.max(w.creadas, w.terminadas)));
    const anchoGrupo = 360 / f.length;
    const anchoBarra = Math.max(4, Math.min(10, (anchoGrupo - 6) / 2));
    const alto = 82;
    return f.map((w, idx) => {
      const baseX = idx * anchoGrupo + (anchoGrupo - anchoBarra * 2 - 2) / 2;
      const hCreadas = w.creadas > 0 ? Math.max(3, (w.creadas / maxFlujo) * alto) : 0;
      const hTerminadas = w.terminadas > 0 ? Math.max(3, (w.terminadas / maxFlujo) * alto) : 0;
      return {
        desde: w.desde,
        creadas: w.creadas,
        terminadas: w.terminadas,
        ancho: anchoBarra,
        xCreadas: baseX,
        yCreadas: 90 - hCreadas,
        hCreadas,
        xTerminadas: baseX + anchoBarra + 2,
        yTerminadas: 90 - hTerminadas,
        hTerminadas,
      };
    });
  });

  protected readonly lineaStock = computed(() => {
    const f = this.pulso()?.flujo_semanal ?? [];
    if (f.length < 2) return '';
    const maxStock = Math.max(1, ...f.map((w) => w.stock_abierto));
    const anchoGrupo = 360 / f.length;
    return f
      .map((w, idx) => {
        const x = (idx + 0.5) * anchoGrupo;
        const y = 90 - (w.stock_abierto / maxStock) * 80;
        return `${x.toFixed(1)},${y.toFixed(1)}`;
      })
      .join(' ');
  });

  protected readonly capacidadSobrecargada = computed(() => {
    const cap = this.pulso()?.capacidad_14d;
    if (!cap) return false;
    return cap.minutos_estimados_pendientes > cap.minutos_libres;
  });

  protected readonly capacidadPct = computed(() => {
    const cap = this.pulso()?.capacidad_14d;
    if (!cap) return 0;
    if (cap.minutos_libres <= 0) return cap.minutos_estimados_pendientes > 0 ? 100 : 0;
    return Math.min(100, Math.round((cap.minutos_estimados_pendientes / cap.minutos_libres) * 100));
  });

  protected readonly wipExcedido = computed(() => {
    const wip = this.pulso()?.wip;
    if (!wip) return false;
    return wip.limite_en_curso > 0 && wip.en_curso > wip.limite_en_curso;
  });

  protected horasTexto(minutos: number): string {
    if (minutos <= 0) return '0 h';
    const h = minutos / 60;
    return h >= 10 ? `${Math.round(h)} h` : `${h.toFixed(1).replace(/\.0$/, '')} h`;
  }
}
