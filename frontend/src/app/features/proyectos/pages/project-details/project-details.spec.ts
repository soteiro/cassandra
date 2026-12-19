import { signal } from '@angular/core';
import { ComponentFixture, TestBed } from '@angular/core/testing';
import { ActivatedRoute, convertToParamMap, provideRouter, Router } from '@angular/router';
import { of } from 'rxjs';

import { ProjectDetails } from './project-details';
import { ProjectService } from '../../data/project.service';
import { ProjectRequest, ProjectResponse } from '../../data/project.model';
import { DocumentoService } from '../../data/documento.service';
import { DocumentoProyecto } from '../../data/documento.model';
import { TAREAS_AUTOFETCH_MS, TaskService } from '../../../tareas/data/task.service';
import { PronosticoService } from '../../data/pronostico.service';

describe('ProjectDetails', () => {
  let component: ProjectDetails;
  let fixture: ComponentFixture<ProjectDetails>;
  let service: ProjectService;

  beforeEach(async () => {
    await TestBed.configureTestingModule({
      imports: [ProjectDetails],
      providers: [provideRouter([])],
    }).compileComponents();

    fixture = TestBed.createComponent(ProjectDetails);
    component = fixture.componentInstance;
    service = TestBed.inject(ProjectService);
    vi.spyOn(service, 'reload').mockImplementation(() => {});
    vi.spyOn(TestBed.inject(Router), 'navigate').mockResolvedValue(true);
    await fixture.whenStable();
  });

  it('should create', () => {
    expect(component).toBeTruthy();
  });

  it('should default to the tareas tab and switch tabs', () => {
    expect(component.activeTab()).toBe('tareas');
    component.selectedTab('notas');
    expect(component.activeTab()).toBe('notas');
  });

  // La lista global de proyectos (projectsResource) es compartida: debe refrescarse
  // tras cualquier cambio hecho desde el detalle para que /proyectos no quede desactualizado.
  describe('refresco de la lista global de proyectos', () => {
    it('tras eliminar el proyecto', () => {
      vi.spyOn(service, 'deleteProject').mockReturnValue(of(undefined));
      component.openDeleteProjectModal({ id: 5, nombre: 'P' } as ProjectResponse);
      component.confirmDeleteProject();
      expect(service.reload).toHaveBeenCalled();
      expect(TestBed.inject(Router).navigate).toHaveBeenCalledWith(['/proyectos']);
    });

    it('tras editar el proyecto', () => {
      vi.spyOn(service, 'updateProject').mockReturnValue(of({} as ProjectResponse));
      component.saveEditProject({ nombre: 'Nuevo' });
      expect(service.reload).toHaveBeenCalled();
    });

    it('tras crear un subproyecto', () => {
      vi.spyOn(service, 'createProject').mockReturnValue(of({} as ProjectResponse));
      const req: ProjectRequest = {
        nombre: 'Hijo',
        descripcion: '',
        comentario: '',
        por_que: 'Motivo',
        para_que: 'Objetivo',
        criterio_finalizacion: 'Listo',
        prioridad: 'Media',
      };
      component.saveCreateSubproject(req);
      expect(service.reload).toHaveBeenCalled();
    });
  });

  describe('mapa de pestañas', () => {
    it('resuelve conteos (incluyendo 0 y error), carga, error y reintento por pestaña', () => {
      const notasReload = vi.fn();
      const tasksReload = vi.fn();
      const notasError = signal<unknown>(undefined);
      const notasLoading = signal(false);

      Object.assign(component, {
        projectResource: {
          isLoading: signal(false),
          error: signal(undefined),
          value: signal(undefined),
        },
        subproyectosResource: {
          value: signal([]),
          error: signal(undefined),
          isLoading: signal(false),
          reload: vi.fn(),
        },
        notasResource: {
          value: signal([{ id: 1 }]),
          error: notasError,
          isLoading: notasLoading,
          reload: notasReload,
        },
        tasksResource: {
          value: signal([{ id: 1 }, { id: 2 }]),
          error: signal(undefined),
          isLoading: signal(false),
          reload: tasksReload,
        },
        documentosResource: {
          value: signal(undefined),
          error: signal(new Error('fail')),
          isLoading: signal(false),
          reload: vi.fn(),
        },
      });

      expect(component['tabCount']('subproyectos')).toBe(0);
      expect(component['tabCount']('tareas')).toBe(2);
      expect(component['tabCount']('documentos')).toBeNull();
      expect(component['tabCount']('actividad')).toBeNull();

      component.selectedTab('notas');
      expect(component['isViewLoading']()).toBe(false);
      notasLoading.set(true);
      expect(component['isViewLoading']()).toBe(true);

      notasLoading.set(false);
      notasError.set(new Error('boom'));
      expect(component['activeTabError']()).toBeInstanceOf(Error);
      expect(component['tabCount']('notas')).toBeNull();

      component['retryActiveTab']();
      expect(notasReload).toHaveBeenCalledTimes(1);
      expect(tasksReload).toHaveBeenCalledTimes(1);
    });
  });

  describe('retrospectiva', () => {
    const proyecto = {
      id: 5,
      nombre: 'Mudanza',
      para_que: 'Vivir cerca',
      estado: 'En Proceso',
    } as ProjectResponse;

    beforeEach(() => {
      // Sin sesión en el test el recurso no existe: se reemplaza por un doble.
      Object.assign(component, { projectResource: { value: () => proyecto, reload: vi.fn() } });
      vi.spyOn(service, 'updateProject').mockReturnValue(of({} as ProjectResponse));
    });

    it('se guarda como documento y no se envía a la API de proyectos', () => {
      const docs = TestBed.inject(DocumentoService);
      const crear = vi.spyOn(docs, 'createDocumento').mockReturnValue(of({} as DocumentoProyecto));
      component.saveEditProject({
        estado: 'Completado',
        retrospectiva: { cumplido: 'Sí', aprendido: '' },
      });

      expect(service.updateProject).toHaveBeenCalledWith(component['projectIdNumber'](), {
        estado: 'Completado',
      });
      expect(crear).toHaveBeenCalledTimes(1);
      const [id, req] = crear.mock.calls[0];
      expect(id).toBe(5);
      expect(req.tipo).toBe('retrospectiva');
      expect(req.titulo).toBe('Retrospectiva: Mudanza');
      expect(req.contenido).toContain('## ¿Se cumplió el para qué?\n\nSí');
    });

    it('sin respuestas no crea documento', () => {
      const crear = vi.spyOn(TestBed.inject(DocumentoService), 'createDocumento');
      component.saveEditProject({ estado: 'Completado' });
      expect(crear).not.toHaveBeenCalled();
    });
  });

  describe('autofetch de tareas cada 5 min', () => {
    let tasksReload: ReturnType<typeof vi.fn>;
    let tasksLoading: ReturnType<typeof signal<boolean>>;
    let pronosticoReload: ReturnType<typeof vi.fn>;

    beforeEach(async () => {
      vi.useFakeTimers();
      tasksReload = vi.fn();
      tasksLoading = signal(false);
      pronosticoReload = vi.fn();

      TestBed.resetTestingModule();
      await TestBed.configureTestingModule({
        imports: [ProjectDetails],
        providers: [
          provideRouter([]),
          {
            provide: ActivatedRoute,
            useValue: { paramMap: of(convertToParamMap({ id: '7' })) },
          },
          {
            provide: TaskService,
            useValue: {
              getTasksByProyectoId: () => ({
                value: signal([]),
                hasValue: () => true,
                isLoading: tasksLoading,
                error: signal(undefined),
                reload: tasksReload,
              }),
            },
          },
          {
            provide: PronosticoService,
            useValue: {
              getPronosticoProyecto: () => ({
                value: signal(undefined),
                hasValue: () => false,
                isLoading: signal(false),
                error: signal(undefined),
                reload: pronosticoReload,
              }),
              planificacionResource: { reload: vi.fn() },
            },
          },
        ],
      }).compileComponents();
    });

    afterEach(() => {
      vi.useRealTimers();
    });

    it('recarga las tareas y el pronóstico cada 5 minutos y se detiene al destruir', () => {
      const detailsFixture = TestBed.createComponent(ProjectDetails);
      detailsFixture.detectChanges();

      vi.advanceTimersByTime(TAREAS_AUTOFETCH_MS);
      expect(tasksReload).toHaveBeenCalledTimes(1);
      expect(pronosticoReload).toHaveBeenCalledTimes(1);

      tasksLoading.set(true);
      vi.advanceTimersByTime(TAREAS_AUTOFETCH_MS);
      expect(tasksReload).toHaveBeenCalledTimes(1);

      tasksLoading.set(false);
      detailsFixture.destroy();
      vi.advanceTimersByTime(TAREAS_AUTOFETCH_MS);
      expect(tasksReload).toHaveBeenCalledTimes(1);
    });
  });
});
