import { ComponentFixture, TestBed } from '@angular/core/testing';
import { provideRouter } from '@angular/router';
import { HttpTestingController } from '@angular/common/http/testing';
import { setupHttpTesting, settle } from '../../../../../testing/http-testing';
import { CalendarioRango } from '../../data/calendario.model';
import { CAPAS_LOCALES } from '../../utils/capas.util';
import { sumarDias } from '../../utils/dias.util';
import { CalendarioDiaWidget } from './dia-widget';

function rangoDia(fecha: string, over: Partial<CalendarioRango> = {}): CalendarioRango {
  return {
    desde: fecha,
    hasta: fecha,
    ocultar_deadlines: false,
    calendarios: [
      {
        id: 1,
        nombre: 'Turnos',
        color: '#c297ff',
        tipo: 'turnos',
        oculto: false,
        disponibilidad: 'contexto',
        primer_largo: fecha,
      },
      {
        id: 2,
        nombre: 'Personal',
        color: '#58a6ff',
        tipo: 'actividades',
        oculto: false,
        disponibilidad: 'ocupa',
      },
      {
        id: 3,
        nombre: 'Oculto',
        color: '#7ee787',
        tipo: 'actividades',
        oculto: true,
        disponibilidad: 'contexto',
      },
    ],
    deadlines: [
      {
        tipo: 'tarea',
        id: 99,
        titulo: 'Deadline de hoy que no debe verse',
        proyecto_id: 2,
        proyecto_nombre: 'Cassandra',
        estado: 'Abierto',
        fecha_limite: fecha,
      },
      {
        tipo: 'proyecto',
        id: 100,
        titulo: 'Proyecto vencido oculto',
        proyecto_id: 100,
        proyecto_nombre: 'Legacy',
        estado: 'En Curso',
        fecha_limite: sumarDias(fecha, -3),
      },
    ],
    turnos: [{ calendario_id: 1, fecha, codigo: 'L', base: 'L', cambio: false }],
    ocurrencias: [
      {
        actividad_id: 10,
        calendario_id: 2,
        fecha,
        titulo: 'Terapia',
        hora_inicio: '16:00',
        hora_fin: '17:00',
        semanal: true,
        cancelada: false,
      },
      {
        actividad_id: 11,
        calendario_id: 2,
        fecha,
        titulo: 'Reunión',
        hora_inicio: '16:30',
        hora_fin: '17:30',
        semanal: false,
        cancelada: false,
      },
      {
        actividad_id: 12,
        calendario_id: 3,
        fecha,
        titulo: 'Evento de calendario oculto',
        hora_inicio: '12:00',
        hora_fin: '13:00',
        semanal: false,
        cancelada: false,
      },
    ],
    bloques: [
      {
        id: 5,
        tarea_id: 41,
        tarea: 'Implementar widget',
        proyecto_id: 2,
        proyecto_nombre: 'Cassandra',
        estado: 'Abierto',
        fecha,
        hora_inicio: '09:00',
        hora_fin: '10:30',
        origen: 'mcp',
      },
    ],
    tiempo_libre: [{ fecha, hora_inicio: '09:00', hora_fin: '13:00', minutos: 240 }],
    ...over,
  };
}

describe('CalendarioDiaWidget', () => {
  let fixture: ComponentFixture<CalendarioDiaWidget>;
  let component: CalendarioDiaWidget;
  let http: HttpTestingController;

  async function crearWidget(payload?: CalendarioRango): Promise<void> {
    fixture = TestBed.createComponent(CalendarioDiaWidget);
    component = fixture.componentInstance;
    fixture.detectChanges();
    TestBed.tick();
    if (payload) {
      responder(component.fecha(), component.hoy(), payload);
      await settle();
      fixture.detectChanges();
    }
  }

  function responder(fecha: string, hoy: string, payload: CalendarioRango): void {
    const req = http.expectOne(
      (r) =>
        r.url.endsWith('/calendario') &&
        r.params.get('desde') === fecha &&
        r.params.get('hasta') === fecha &&
        r.params.get('hoy') === hoy,
    );
    req.flush(payload);
  }

  beforeEach(async () => {
    localStorage.clear();
    TestBed.configureTestingModule({
      imports: [CalendarioDiaWidget],
      providers: [provideRouter([])],
    });
    http = setupHttpTesting();
  });

  afterEach(() => {
    fixture?.destroy();
    localStorage.clear();
    http.verify();
  });

  it('muestra turnos, tiempo libre, bloques planificados y actividades en orden, sin deadlines ni calendarios ocultos', async () => {
    await crearWidget();
    responder(component.hoy(), component.hoy(), rangoDia(component.hoy()));
    await settle();
    fixture.detectChanges();

    const root: HTMLElement = fixture.nativeElement;
    const texto = root.textContent ?? '';

    expect(texto).toContain('Turnos · Largo 08:00–20:00');
    expect(texto).toContain('Para trabajar: 09:00–13:00');
    expect(texto).toContain('Implementar widget');
    expect(texto).toContain('#41');
    expect(texto).toContain('Planificado · Cassandra · 09:00–10:30');
    expect(texto).toContain('Terapia');
    expect(texto).toContain('Reunión');
    expect(texto).toContain('Choca con Reunión');

    // Nunca muestra deadlines ni calendarios ocultos del servidor.
    expect(texto).not.toContain('Deadline de hoy que no debe verse');
    expect(texto).not.toContain('Proyecto vencido oculto');
    expect(texto).not.toContain('Evento de calendario oculto');

    // Orden cronológico: bloque de las 09:00 antes de las actividades de las 16:00 y 16:30.
    const items = Array.from(root.querySelectorAll('ol li'), (li) => li.textContent ?? '');
    expect(items.length).toBe(3);
    expect(items[0]).toContain('09:00');
    expect(items[1]).toContain('16:00');
    expect(items[2]).toContain('16:30');
  });

  it('respeta las capas locales de Planificado y Para trabajar guardadas en localStorage', async () => {
    localStorage.setItem(CAPAS_LOCALES.planificado, 'oculto');
    localStorage.setItem(CAPAS_LOCALES.libre, 'oculto');

    await crearWidget();
    responder(component.hoy(), component.hoy(), rangoDia(component.hoy()));
    await settle();
    fixture.detectChanges();

    const texto = (fixture.nativeElement as HTMLElement).textContent ?? '';
    expect(texto).not.toContain('Implementar widget');
    expect(texto).not.toContain('Para trabajar:');
    expect(texto).toContain('Terapia');
  });

  it('permite cambiar rápido entre Ayer, Hoy y Mañana y actualiza el enlace al calendario', async () => {
    await crearWidget();
    const hoy = component.hoy();
    const ayer = sumarDias(hoy, -1);
    const manana = sumarDias(hoy, 1);

    responder(hoy, hoy, rangoDia(hoy));
    await settle();
    fixture.detectChanges();

    const root: HTMLElement = fixture.nativeElement;
    const botones = Array.from(root.querySelectorAll<HTMLButtonElement>('[role="group"] button'));
    expect(botones.map((b) => b.textContent?.trim())).toEqual(['Ayer', 'Hoy', 'Mañana']);
    expect(botones[1].getAttribute('aria-pressed')).toBe('true');

    // Cambiar a Mañana.
    botones[2].click();
    fixture.detectChanges();
    TestBed.tick();
    expect(component.fecha()).toBe(manana);
    expect(botones[2].getAttribute('aria-pressed')).toBe('true');
    expect(botones[1].getAttribute('aria-pressed')).toBe('false');

    // Mientras carga el nuevo día no muestra items del día anterior.
    expect(component.rango()).toBeUndefined();

    responder(manana, hoy, rangoDia(manana, { ocurrencias: [], bloques: [], tiempo_libre: [] }));
    await settle();
    fixture.detectChanges();

    expect(root.textContent).toContain('Sin bloques ni actividades para mañana');
    const linkCalendario = root.querySelector<HTMLAnchorElement>('a[href*="/calendario"]');
    expect(linkCalendario?.getAttribute('href')).toBe(`/calendario?vista=dia&fecha=${manana}`);

    // Cambiar a Ayer.
    botones[0].click();
    fixture.detectChanges();
    TestBed.tick();
    responder(ayer, hoy, rangoDia(ayer, { ocurrencias: [], bloques: [], tiempo_libre: [] }));
    await settle();
    fixture.detectChanges();

    expect(component.fecha()).toBe(ayer);
    expect(root.textContent).toContain('Sin bloques ni actividades para ayer');
  });

  it('emite abrirTarea al hacer clic en un bloque planificado y enlaza actividades y turnos al calendario', async () => {
    await crearWidget();
    const hoy = component.hoy();
    responder(hoy, hoy, rangoDia(hoy));
    await settle();
    fixture.detectChanges();

    const emitidas: number[] = [];
    component.abrirTarea.subscribe((id) => emitidas.push(id));

    const root: HTMLElement = fixture.nativeElement;
    const botonBloque = Array.from(root.querySelectorAll<HTMLButtonElement>('ol li button')).find(
      (b) => b.textContent?.includes('Implementar widget'),
    );
    expect(botonBloque).toBeTruthy();
    botonBloque!.click();
    expect(emitidas).toEqual([41]);

    const enlaceActividad = Array.from(root.querySelectorAll<HTMLAnchorElement>('ol li a')).find(
      (a) => a.textContent?.includes('Terapia'),
    );
    expect(enlaceActividad?.getAttribute('href')).toBe(`/calendario?vista=dia&fecha=${hoy}`);

    const enlaceTurno = Array.from(root.querySelectorAll<HTMLAnchorElement>('a')).find((a) =>
      a.textContent?.includes('Turnos · Largo'),
    );
    expect(enlaceTurno?.getAttribute('href')).toBe(`/calendario?vista=dia&fecha=${hoy}`);
  });

  it('muestra skeleton mientras carga y alerta con reintento ante error', async () => {
    await crearWidget();
    const hoy = component.hoy();

    expect((fixture.nativeElement as HTMLElement).querySelector('.animate-pulse')).toBeTruthy();

    const req = http.expectOne((r) => r.url.endsWith('/calendario'));
    req.flush('Error', { status: 500, statusText: 'Server Error' });
    await settle();
    fixture.detectChanges();

    const root: HTMLElement = fixture.nativeElement;
    const alerta = root.querySelector('[role="alert"]');
    expect(alerta?.textContent).toContain('No se pudo cargar la agenda del día.');

    const reintentar = alerta?.querySelector<HTMLButtonElement>('button');
    reintentar?.click();
    fixture.detectChanges();
    TestBed.tick();

    responder(
      hoy,
      hoy,
      rangoDia(hoy, { turnos: [], ocurrencias: [], bloques: [], tiempo_libre: [] }),
    );
    await settle();
    fixture.detectChanges();

    expect(root.querySelector('[role="alert"]')).toBeNull();
    expect(root.textContent).toContain('Sin bloques ni actividades para hoy');
  });

  it('omite la madrugada que viene del día anterior y marca las actividades nocturnas y canceladas', async () => {
    await crearWidget();
    const hoy = component.hoy();
    const ayer = sumarDias(hoy, -1);

    responder(
      hoy,
      hoy,
      rangoDia(hoy, {
        bloques: [],
        turnos: [],
        tiempo_libre: [],
        ocurrencias: [
          {
            actividad_id: 20,
            calendario_id: 2,
            fecha: ayer,
            titulo: 'Turno nocturno ayer',
            hora_inicio: '22:00',
            hora_fin: '06:00',
            semanal: false,
            cancelada: false,
          },
          {
            actividad_id: 21,
            calendario_id: 2,
            fecha: hoy,
            titulo: 'Guardia nocturna',
            hora_inicio: '22:30',
            hora_fin: '07:00',
            semanal: false,
            cancelada: false,
          },
          {
            actividad_id: 22,
            calendario_id: 2,
            fecha: hoy,
            titulo: 'Clase suspendida',
            hora_inicio: '11:00',
            hora_fin: '12:00',
            semanal: true,
            cancelada: true,
          },
        ],
      }),
    );
    await settle();
    fixture.detectChanges();

    const texto = (fixture.nativeElement as HTMLElement).textContent ?? '';
    expect(texto).not.toContain('Turno nocturno ayer');
    expect(texto).toContain('Guardia nocturna');
    expect(texto).toContain('termina al día siguiente');
    expect(texto).toContain('Clase suspendida');
    expect(texto).toContain('no ocurre este día');
  });

  it('actualiza capas locales al dispararse el evento storage', async () => {
    await crearWidget();
    const hoy = component.hoy();
    responder(hoy, hoy, rangoDia(hoy));
    await settle();
    fixture.detectChanges();

    expect((fixture.nativeElement as HTMLElement).textContent).toContain('Implementar widget');

    localStorage.setItem(CAPAS_LOCALES.planificado, 'oculto');
    window.dispatchEvent(new Event('storage'));
    fixture.detectChanges();

    expect((fixture.nativeElement as HTMLElement).textContent).not.toContain('Implementar widget');
  });
});
