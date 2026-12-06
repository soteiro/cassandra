import { Component, computed, inject, OnInit, signal } from '@angular/core';
import { RouterLink } from '@angular/router';
import { FormControl, FormGroup, ReactiveFormsModule, Validators } from '@angular/forms';
import {
  LucideAlertTriangle,
  LucideArrowRight,
  LucideBot,
  LucideCalendarRange,
} from '@lucide/angular';
import { environment } from '../../../../../environments/environment';
import { RefreshButton } from '../../../../shared/ui/refresh-button/refresh-button';
import { AnaliticasService } from '../../data/analiticas.service';
import {
  AnaliticasResumen,
  DominioAnaliticas,
  FiltroAnaliticas,
  RangoPreset,
} from '../../data/analiticas.model';
import { LogsChart } from '../../components/logs-chart/logs-chart';
import { FlowChart } from '../../components/flow-chart/flow-chart';
import { FinanzasPanel } from '../../components/finanzas-panel/finanzas-panel';

function fechaISO(d: Date): string {
  const y = d.getFullYear();
  const m = String(d.getMonth() + 1).padStart(2, '0');
  const day = String(d.getDate()).padStart(2, '0');
  return `${y}-${m}-${day}`;
}

@Component({
  selector: 'app-analiticas',
  imports: [
    RouterLink,
    ReactiveFormsModule,
    RefreshButton,
    LogsChart,
    FlowChart,
    FinanzasPanel,
    LucideBot,
    LucideAlertTriangle,
    LucideArrowRight,
    LucideCalendarRange,
  ],
  templateUrl: './analiticas.html',
})
export class Analiticas implements OnInit {
  private readonly service = inject(AnaliticasService);

  protected readonly demo = environment.demo;
  protected readonly presets: { id: RangoPreset; label: string }[] = [
    { id: '1d', label: '1d' },
    { id: '7d', label: '7d' },
    { id: '14d', label: '14d' },
    { id: '30d', label: '30d' },
    { id: 'personalizado', label: 'Personalizado' },
  ];

  protected readonly rangoActivo = signal<RangoPreset>('7d');
  protected readonly dominioActivo = signal<DominioAnaliticas>('todo');
  protected readonly finanzasMesSel = signal<{ anio: number; mes: number } | null>(null);
  protected readonly cargando = signal(false);
  protected readonly error = signal<string | null>(null);
  protected readonly errorRango = signal<string | null>(null);
  protected readonly datos = signal<AnaliticasResumen | null>(null);

  private readonly hoy = new Date();
  private readonly hace7 = new Date(
    this.hoy.getFullYear(),
    this.hoy.getMonth(),
    this.hoy.getDate() - 6,
  );

  protected readonly rangoForm = new FormGroup({
    desde: new FormControl(fechaISO(this.hace7), {
      nonNullable: true,
      validators: [Validators.required],
    }),
    hasta: new FormControl(fechaISO(this.hoy), {
      nonNullable: true,
      validators: [Validators.required],
    }),
  });

  protected readonly mostrarTareas = computed(
    () => this.dominioActivo() === 'todo' || this.dominioActivo() === 'tareas',
  );

  protected readonly mostrarFinanzas = computed(
    () => !this.demo && (this.dominioActivo() === 'todo' || this.dominioActivo() === 'finanzas'),
  );

  protected readonly fraseFlujo = computed(() => {
    const d = this.datos();
    if (!d) return '';
    const { creadas, terminadas, stock_abierto } = d.tareas;
    const diff = creadas - terminadas;
    if (creadas === 0 && terminadas === 0) {
      return `Sin cambios de flujo en este periodo; el stock abierto sigue en ${stock_abierto}.`;
    }
    if (diff > 0) {
      return `Entraron ${creadas} y salieron ${terminadas}: el stock subió en ${diff} (ahora ${stock_abierto} abiertas).`;
    }
    if (diff < 0) {
      return `Entraron ${creadas} y salieron ${terminadas}: el stock bajó en ${Math.abs(diff)} (ahora ${stock_abierto} abiertas).`;
    }
    return `Entraron ${creadas} y salieron ${terminadas}: el stock se mantuvo estable en ${stock_abierto} abiertas.`;
  });

  protected readonly wipExcedido = computed(() => {
    const d = this.datos();
    if (!d) return false;
    return d.tareas.wip.limite_en_curso > 0 && d.tareas.wip.en_curso > d.tareas.wip.limite_en_curso;
  });

  protected readonly capacidadPct = computed(() => {
    const d = this.datos();
    if (!d) return 0;
    const { minutos_libres, minutos_estimados_pendientes } = d.tareas.capacidad_14d;
    if (minutos_libres <= 0) return minutos_estimados_pendientes > 0 ? 100 : 0;
    return Math.min(100, Math.round((minutos_estimados_pendientes / minutos_libres) * 100));
  });

  protected readonly capacidadSobrecargada = computed(() => {
    const d = this.datos();
    if (!d) return false;
    const { minutos_libres, minutos_estimados_pendientes } = d.tareas.capacidad_14d;
    return minutos_estimados_pendientes > minutos_libres;
  });

  protected readonly proyectosDesalineados = computed(
    () => this.datos()?.proyectos.filter((p) => p.desalineado).length ?? 0,
  );

  ngOnInit(): void {
    this.cargar();
  }

  protected seleccionarRango(rango: RangoPreset): void {
    this.rangoActivo.set(rango);
    this.errorRango.set(null);
    if (rango !== 'personalizado') {
      this.cargar();
    }
  }

  protected aplicarPersonalizado(): void {
    const { desde, hasta } = this.rangoForm.getRawValue();
    if (!desde || !hasta) {
      this.errorRango.set('Selecciona ambas fechas.');
      return;
    }
    if (hasta < desde) {
      this.errorRango.set('La fecha final debe ser igual o posterior a la inicial.');
      return;
    }
    const diffDias =
      Math.round(
        (new Date(`${hasta}T00:00:00`).getTime() - new Date(`${desde}T00:00:00`).getTime()) /
          86_400_000,
      ) + 1;
    if (diffDias > 366) {
      this.errorRango.set('El rango máximo permitido es de 366 días.');
      return;
    }
    this.errorRango.set(null);
    this.cargar();
  }

  protected cambiarMesFinanzas(destino: { anio: number; mes: number }): void {
    this.finanzasMesSel.set(destino);
    this.cargar();
  }

  protected cargar(): void {
    const filtro: FiltroAnaliticas = {
      rango: this.rangoActivo(),
    };
    if (filtro.rango === 'personalizado') {
      const { desde, hasta } = this.rangoForm.getRawValue();
      filtro.desde = desde;
      filtro.hasta = hasta;
    }
    const fm = this.finanzasMesSel();
    if (fm) {
      filtro.finanzasAnio = fm.anio;
      filtro.finanzasMes = fm.mes;
    }

    this.cargando.set(true);
    this.error.set(null);
    this.service.obtenerResumen(filtro).subscribe({
      next: (res) => {
        this.datos.set(res);
        this.cargando.set(false);
      },
      error: () => {
        this.error.set('No se pudieron cargar las analíticas. Intenta nuevamente.');
        this.cargando.set(false);
      },
    });
  }

  protected horasTexto(minutos: number): string {
    if (minutos <= 0) return '0 h';
    const h = minutos / 60;
    return h >= 10 ? `${Math.round(h)} h` : `${h.toFixed(1).replace(/\.0$/, '')} h`;
  }

  protected duracionCorta(minutos: number): string {
    const abs = Math.abs(minutos);
    const h = Math.floor(abs / 60);
    const m = abs % 60;
    if (h === 0) return `${m}m`;
    return m === 0 ? `${h}h` : `${h}h ${m}m`;
  }

  protected desviacionTexto(minutos: number): string {
    if (minutos === 0) return 'Exacto';
    return `${minutos > 0 ? '+' : '-'}${this.duracionCorta(minutos)}`;
  }

  protected fechaCorta(iso: string): string {
    if (!iso) return '';
    const d = new Date(iso);
    if (Number.isNaN(d.getTime())) return iso;
    return d.toLocaleDateString('es-CL', { day: 'numeric', month: 'short' });
  }
}
