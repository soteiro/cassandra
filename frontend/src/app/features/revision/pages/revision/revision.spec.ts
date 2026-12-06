import { ComponentFixture, TestBed } from '@angular/core/testing';
import { signal } from '@angular/core';
import { provideRouter, Router } from '@angular/router';
import { provideHttpClient } from '@angular/common/http';
import { provideHttpClientTesting } from '@angular/common/http/testing';
import { of } from 'rxjs';

import { Revision } from './revision';
import { RevisionService } from '../../data/revision.service';
import { TaskService } from '../../../tareas/data/task.service';
import { ProjectService } from '../../../proyectos/data/project.service';
import { ActividadService } from '../../../actividad/data/actividad.service';
import { PulsoRevision, TareaEstancada } from '../../data/revision.model';
import { ProjectResponse } from '../../../proyectos/data/project.model';

function estancada(id: number, revisionesSinAvance = 0): TareaEstancada {
  return {
    id,
    nombre: `Tarea ${id}`,
    estado: 'Abierto',
    prioridad: 'normal',
    proyecto_id: 1,
    proyecto_nombre: 'Casa',
    fecha_actualizacion: '2026-09-01T00:00:00Z',
    dias_sin_cambios: 30,
    revisiones_sin_avance: revisionesSinAvance,
  };
}

const MOCK_PULSO: PulsoRevision = {
  flujo_semanal: [
    { desde: '2026-11-23', hasta: '2026-11-29', creadas: 4, terminadas: 2, stock_abierto: 10 },
    { desde: '2026-11-30', hasta: '2026-12-06', creadas: 3, terminadas: 5, stock_abierto: 8 },
  ],
  wip: {
    en_curso: 2,
    limite_en_curso: 5,
    mas_antiguas: [
      {
        id: 10,
        nombre: 'Migrar módulo',
        proyecto_id: 1,
        proyecto_nombre: 'Activo',
        prioridad: 'alta',
        dias_en_curso: 9,
      },
    ],
  },
  capacidad_14d: {
    minutos_libres: 960,
    minutos_estimados_pendientes: 480,
    tareas_sin_estimacion: 1,
  },
  esfuerzo_proyectos: [
    {
      proyecto_id: 1,
      nombre: 'Activo',
      prioridad: 'Media',
      terminadas_semana: 2,
      minutos_bloques_semana: 90,
    },
    {
      proyecto_id: 3,
      nombre: 'Crítico',
      prioridad: 'Alta',
      terminadas_semana: 0,
      minutos_bloques_semana: 0,
    },
  ],
};

describe('Revision', () => {
  let fixture: ComponentFixture<Revision>;
  let component: Revision;
  let tasks: { updateTask: ReturnType<typeof vi.fn>; deleteTask: ReturnType<typeof vi.fn> };
  let proyectos: {
    projectsResource: { value: ReturnType<typeof signal> };
    updateProject: ReturnType<typeof vi.fn>;
    reload: ReturnType<typeof vi.fn>;
  };
  let revision: { crearRevision: ReturnType<typeof vi.fn> } & Record<string, unknown>;

  beforeEach(async () => {
    tasks = {
      updateTask: vi.fn().mockReturnValue(of({})),
      deleteTask: vi.fn().mockReturnValue(of(undefined)),
    };
    proyectos = {
      projectsResource: {
        value: signal<ProjectResponse[]>([
          {
            id: 1,
            nombre: 'Activo',
            estado: 'En Proceso',
            prioridad: 'Media',
            para_que: 'Algo',
          } as ProjectResponse,
          { id: 2, nombre: 'Pausado', estado: 'Pausado', prioridad: 'Baja' } as ProjectResponse,
          {
            id: 3,
            nombre: 'Crítico',
            estado: 'En Proceso',
            prioridad: 'Alta',
            ultima_actividad: '2026-01-01T00:00:00Z',
          } as ProjectResponse,
        ]),
      },
      updateProject: vi.fn().mockReturnValue(of({})),
      reload: vi.fn(),
    };
    revision = {
      preferenciasResource: {
        value: signal({ dia_revision: 0, limite_en_curso: 5 }),
        reload: vi.fn(),
      },
      revisionesResource: { value: signal([]), reload: vi.fn() },
      getEstancadas: () => ({
        value: signal([estancada(1, 2), estancada(2), estancada(3)]),
        isLoading: signal(false),
        error: signal(undefined),
      }),
      getPulso: () => ({
        value: signal(MOCK_PULSO),
        isLoading: signal(false),
        error: signal(undefined),
        reload: vi.fn(),
      }),
      crearRevision: vi.fn().mockReturnValue(of({})),
      actualizarPreferencias: vi.fn().mockReturnValue(of({})),
    };
    await TestBed.configureTestingModule({
      imports: [Revision],
      providers: [
        provideRouter([]),
        provideHttpClient(),
        provideHttpClientTesting(),
        { provide: RevisionService, useValue: revision },
        { provide: TaskService, useValue: tasks },
        { provide: ProjectService, useValue: proyectos },
        {
          provide: ActividadService,
          useValue: {
            getResumen: () => ({
              value: signal({
                flujo: { creadas: 5, terminadas: 3 },
                tareas_terminadas: [],
                proyectos_completados: [],
                otros: { interacciones: 0, personas_contactadas: 0, reflexiones: 0, notas: 0 },
              }),
              isLoading: signal(false),
              error: signal(undefined),
              reload: vi.fn(),
            }),
          },
        },
      ],
    }).compileComponents();
    fixture = TestBed.createComponent(Revision);
    component = fixture.componentInstance;
    vi.spyOn(TestBed.inject(Router), 'navigate').mockResolvedValue(true);
    fixture.detectChanges();
  });

  it('cada decisión cambia la tarea como corresponde y la saca de la lista', () => {
    const [t1, t2, t3] = component.pendientes();
    component.decidirTarea(t1, 'pausa');
    component.decidirTarea(t2, 'descartada');
    component.decidirTarea(t3, 'sigue');
    expect(tasks.updateTask).toHaveBeenCalledWith(1, { estado: 'Pendiente' });
    expect(tasks.deleteTask).toHaveBeenCalledWith(2);
    expect(tasks.updateTask).toHaveBeenCalledTimes(1);
    expect(component.pendientes()).toEqual([]);
  });

  it('pasar todas a pausa', () => {
    component.pausarTodas();
    expect(tasks.updateTask).toHaveBeenCalledTimes(3);
    expect(component.pendientes()).toEqual([]);
  });

  it('solo revisa proyectos en marcha y puede pausarlos', () => {
    expect(component.proyectosActivos().map((p) => p.id)).toEqual([1, 3]);
    component.decidirProyecto(component.proyectosActivos()[0], 'pausado');
    expect(proyectos.updateProject).toHaveBeenCalledWith(1, { estado: 'Pausado' });
  });

  it('guarda la nota con el resumen de la revisión e incluye tareas_siguen_ids', () => {
    const [t1, t2] = component.pendientes();
    component.decidirTarea(t1, 'hecha');
    component.decidirTarea(t2, 'sigue');
    component.nota.set('  Buena semana ');
    component.guardar();
    expect(revision.crearRevision).toHaveBeenCalledWith('Buena semana', {
      terminadas: 3,
      creadas: 5,
      estancadas: 3,
      decisiones: { hecha: 1, sigue: 1 },
      tareas_siguen_ids: [2],
      proyectos_revisados: 0,
      proyectos_pausados: 0,
    });
    expect(TestBed.inject(Router).navigate).toHaveBeenCalledWith(['/home']);
  });

  it('muestra pulso del sistema, reincidencia en estancadas y alineación de proyectos', () => {
    const el: HTMLElement = fixture.nativeElement;
    expect(el.textContent).toContain('Pulso del sistema');
    expect(el.textContent).toContain('2 / 5 en curso');

    component.paso.set(1);
    fixture.detectChanges();
    expect(el.textContent).toContain('Reincidente: 2 revisiones como «Sigue»');

    component.paso.set(2);
    fixture.detectChanges();
    expect(el.textContent).toContain('2 proyectos activos en paralelo');
    expect(el.textContent).toContain('2 cerradas · 90 min');
    expect(el.textContent).toContain('Prioridad alta sin avance esta semana');
    expect(component.esProyectoDesalineado(component.proyectosActivos()[0])).toBe(false);
    expect(component.esProyectoDesalineado(component.proyectosActivos()[1])).toBe(true);
  });

  it('navega entre pasos sin salirse de los límites', () => {
    component.anterior();
    expect(component.paso()).toBe(0);
    for (let i = 0; i < 10; i++) component.siguiente();
    expect(component.paso()).toBe(3);
  });
});
