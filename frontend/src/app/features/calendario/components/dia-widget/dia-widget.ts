import {
  ChangeDetectionStrategy,
  Component,
  computed,
  DestroyRef,
  inject,
  output,
  signal,
} from '@angular/core';
import { RouterLink } from '@angular/router';
import { LucideArrowRight, LucideCalendar } from '@lucide/angular';
import { TURNOS } from '../../data/calendario.model';
import { CalendarioService } from '../../data/calendario.service';
import { CapaLocal, leerCapasLocales } from '../../utils/capas.util';
import { diaLargo, hoyLocal, sumarDias } from '../../utils/dias.util';
import { fondo } from '../../utils/estilo.util';
import {
  ActividadDia,
  construirDias,
  DiaInfo,
  diaVacio,
  TurnoVista,
  Visibilidad,
} from '../../utils/modelo.util';

export type OffsetDia = -1 | 0 | 1;

interface OpcionDia {
  offset: OffsetDia;
  etiqueta: string;
}

const OPCIONES_DIA: readonly OpcionDia[] = [
  { offset: -1, etiqueta: 'Ayer' },
  { offset: 0, etiqueta: 'Hoy' },
  { offset: 1, etiqueta: 'Mañana' },
];

/**
 * Widget compacto de agenda diaria para el Home: muestra turnos, tiempo libre, bloques
 * planificados y actividades de Ayer / Hoy / Mañana, respetando las capas activas pero sin deadlines.
 */
@Component({
  selector: 'app-calendario-dia-widget',
  imports: [RouterLink, LucideCalendar, LucideArrowRight],
  templateUrl: './dia-widget.html',
  changeDetection: ChangeDetectionStrategy.OnPush,
  host: {
    class: 'block h-full',
  },
})
export class CalendarioDiaWidget {
  private readonly calendarioService = inject(CalendarioService);
  private readonly destroyRef = inject(DestroyRef);

  /** Emite el ID de la tarea cuando se toca un bloque planificado. */
  readonly abrirTarea = output<number>();

  readonly opcionesDia = OPCIONES_DIA;
  readonly offset = signal<OffsetDia>(0);
  readonly hoy = signal(hoyLocal(new Date()));
  private readonly capasLocales = signal<Record<CapaLocal, boolean>>(leerCapasLocales());

  readonly fecha = computed(() => sumarDias(this.hoy(), this.offset()));
  readonly fechaEtiqueta = computed(() => diaLargo(this.fecha()));
  readonly queryCalendario = computed(() => ({ vista: 'dia', fecha: this.fecha() }));

  private readonly rangoResource = this.calendarioService.rango(() => ({
    desde: this.fecha(),
    hasta: this.fecha(),
    hoy: this.hoy(),
  }));

  readonly isLoading = computed(() => this.rangoResource.isLoading());
  readonly error = computed(() => this.rangoResource.error());

  /** Solo devuelve datos si corresponden a la fecha actualmente seleccionada. */
  readonly rango = computed(() => {
    const r = this.rangoResource.hasValue() ? this.rangoResource.value() : undefined;
    const f = this.fecha();
    return r && r.desde <= f && r.hasta >= f ? r : undefined;
  });

  readonly visibilidad = computed<Visibilidad>(() => {
    const r = this.rango();
    const locales = this.capasLocales();
    return {
      deadlines: false,
      planificado: locales.planificado,
      libre: locales.libre,
      calendarios: new Set((r?.calendarios ?? []).filter((c) => !c.oculto).map((c) => c.id)),
    };
  });

  readonly dia = computed<DiaInfo>(() => {
    const r = this.rango();
    const f = this.fecha();
    if (!r) return diaVacio(f);
    return construirDias(r, this.visibilidad(), this.hoy()).get(f) ?? diaVacio(f);
  });

  readonly turnos = computed(() => this.dia().turnos);
  /** La madrugada de algo que empezó el día anterior ya aparece en ese día. */
  readonly actividades = computed(() => this.dia().actividades.filter((a) => a.parte !== 'viene'));
  readonly libre = computed(() =>
    this.dia()
      .libre.map((l) => l.horas)
      .join(' · '),
  );
  readonly textoVacio = computed(() => {
    const o = this.offset();
    if (o === -1) return 'Sin bloques ni actividades para ayer';
    if (o === 1) return 'Sin bloques ni actividades para mañana';
    return 'Sin bloques ni actividades para hoy';
  });

  constructor() {
    const revisarDia = () => {
      const actual = hoyLocal(new Date());
      if (actual !== this.hoy()) {
        this.hoy.set(actual);
      }
    };
    const timer = setInterval(revisarDia, 60_000);
    const alVolver = () => {
      if (document.visibilityState === 'visible') {
        revisarDia();
        this.capasLocales.set(leerCapasLocales());
      }
    };
    const alCambiarStorage = () => this.capasLocales.set(leerCapasLocales());
    document.addEventListener('visibilitychange', alVolver);
    window.addEventListener('storage', alCambiarStorage);
    this.destroyRef.onDestroy(() => {
      clearInterval(timer);
      document.removeEventListener('visibilitychange', alVolver);
      window.removeEventListener('storage', alCambiarStorage);
    });
  }

  elegirDia(offset: OffsetDia): void {
    this.offset.set(offset);
  }

  recargar(): void {
    const actual = hoyLocal(new Date());
    if (actual !== this.hoy()) {
      this.hoy.set(actual);
    }
    this.capasLocales.set(leerCapasLocales());
    this.rangoResource.reload();
  }

  trabaja(t: TurnoVista): boolean {
    return TURNOS[t.turno.codigo].trabaja;
  }

  tinte(color: string): string {
    return fondo(color, 22);
  }

  textoTurno(t: TurnoVista): string {
    const info = TURNOS[t.turno.codigo];
    return `${info.nombre}${info.trabaja ? ' ' + info.horas : ''}${t.turno.cambio ? ' · cambio' : ''}`;
  }

  subtituloActividad(a: ActividadDia): string {
    if (a.trabajo) {
      const partes = ['Planificado'];
      if (a.trabajo.proyecto_nombre) partes.push(a.trabajo.proyecto_nombre);
      partes.push(a.horas);
      return partes.join(' · ');
    }
    const partes = [a.calendario, a.horas];
    if (a.parte === 'sigue') partes.push('termina al día siguiente');
    if (a.cancelada) partes.push('no ocurre este día');
    else if (a.semanal) partes.push('cada semana');
    return partes.join(' · ');
  }
}
