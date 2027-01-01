import { ComponentFixture, TestBed } from '@angular/core/testing';
import { signal } from '@angular/core';
import { ActivatedRoute, convertToParamMap, provideRouter, Router } from '@angular/router';
import { provideHttpClient } from '@angular/common/http';
import { provideHttpClientTesting } from '@angular/common/http/testing';
import { BehaviorSubject, of, throwError } from 'rxjs';

import { PersonaDetails } from './persona-details';
import { PersonaService } from '../../data/persona.service';
import { InteraccionService } from '../../data/interaccion.service';
import { OportunidadService } from '../../data/oportunidad.service';
import { ProjectService } from '../../../proyectos/data/project.service';
import { TaskService } from '../../../tareas/data/task.service';
import { ToastService } from '../../../../shared/services/toast.service';
import { PersonaResponse } from '../../data/persona.model';
import { InteraccionResponse } from '../../data/interaccion.model';
import { OportunidadResponse } from '../../data/oportunidad.model';
import { ProjectResponse } from '../../../proyectos/data/project.model';
import { Task } from '../../../tareas/data/task.model';

function fakeResource<T>(value: T) {
  return {
    value: signal<T>(value),
    isLoading: signal(false),
    error: signal<unknown>(undefined),
    reload: vi.fn(),
  };
}

const persona: PersonaResponse = {
  id: 5,
  user_id: 1,
  nombre: 'Ana',
  alias: 'anita',
  entorno: 'Trabajo',
  fecha_creacion: '2026-01-01T00:00:00Z',
  eliminado: false,
  es_yo: false,
};

const interaccion: InteraccionResponse = {
  id: 20,
  user_id: 1,
  persona_id: 5,
  interaccion: 'Hola',
  fecha_creacion: '2026-01-02T00:00:00Z',
  eliminado: false,
};

type Internals = {
  id: () => string | null;
  personaIdNumber: () => number;
};

describe('PersonaDetails', () => {
  let component: PersonaDetails;
  let fixture: ComponentFixture<PersonaDetails>;
  let params: BehaviorSubject<ReturnType<typeof convertToParamMap>>;
  let personaRes: ReturnType<typeof fakeResource<PersonaResponse | undefined>>;
  let interRes: ReturnType<typeof fakeResource<InteraccionResponse[] | undefined>>;
  let personaProyectosRes: ReturnType<typeof fakeResource<ProjectResponse[] | undefined>>;
  let personaTareasRes: ReturnType<typeof fakeResource<Task[] | undefined>>;
  let personaService: {
    getPersonaById: ReturnType<typeof vi.fn>;
    updatePersona: ReturnType<typeof vi.fn>;
    deletePersona: ReturnType<typeof vi.fn>;
    reload: ReturnType<typeof vi.fn>;
  };
  let interaccionService: {
    getInteraccionesByPersonaId: ReturnType<typeof vi.fn>;
    createInteraccion: ReturnType<typeof vi.fn>;
    updateInteraccion: ReturnType<typeof vi.fn>;
    deleteInteraccion: ReturnType<typeof vi.fn>;
  };
  let toast: { success: ReturnType<typeof vi.fn>; error: ReturnType<typeof vi.fn> };
  let router: Router;

  beforeEach(async () => {
    params = new BehaviorSubject(convertToParamMap({ id: '5' }));
    personaRes = fakeResource<PersonaResponse | undefined>(persona);
    interRes = fakeResource<InteraccionResponse[] | undefined>([interaccion]);
    personaProyectosRes = fakeResource<ProjectResponse[] | undefined>([]);
    personaTareasRes = fakeResource<Task[] | undefined>([]);
    personaService = {
      getPersonaById: vi.fn().mockReturnValue(personaRes),
      updatePersona: vi.fn().mockReturnValue(of(persona)),
      deletePersona: vi.fn().mockReturnValue(of(undefined)),
      reload: vi.fn(),
    };
    interaccionService = {
      getInteraccionesByPersonaId: vi.fn().mockReturnValue(interRes),
      createInteraccion: vi.fn().mockReturnValue(of(interaccion)),
      updateInteraccion: vi.fn(),
      deleteInteraccion: vi.fn(),
    };
    toast = { success: vi.fn(), error: vi.fn() };

    await TestBed.configureTestingModule({
      imports: [PersonaDetails],
      providers: [
        provideRouter([]),
        provideHttpClient(),
        provideHttpClientTesting(),
        { provide: ActivatedRoute, useValue: { paramMap: params.asObservable() } },
        { provide: PersonaService, useValue: personaService },
        { provide: InteraccionService, useValue: interaccionService },
        {
          provide: OportunidadService,
          useValue: {
            getOportunidadesByPersonaId: vi
              .fn()
              .mockReturnValue(fakeResource<OportunidadResponse[] | undefined>([])),
            createOportunidad: vi.fn().mockReturnValue(of({})),
            updateOportunidad: vi.fn().mockReturnValue(of({})),
            deleteOportunidad: vi.fn().mockReturnValue(of(undefined)),
            reload: vi.fn(),
          },
        },
        {
          provide: ProjectService,
          useValue: {
            projectsResource: fakeResource<ProjectResponse[] | undefined>([]),
            getProjectsByPersonaId: vi.fn().mockReturnValue(personaProyectosRes),
            createProject: vi.fn(),
            reload: vi.fn(),
          },
        },
        {
          provide: TaskService,
          useValue: {
            getTasksByPersonaId: vi.fn().mockReturnValue(personaTareasRes),
          },
        },
        { provide: ToastService, useValue: toast },
      ],
    }).compileComponents();

    fixture = TestBed.createComponent(PersonaDetails);
    component = fixture.componentInstance;
    router = TestBed.inject(Router);
    vi.spyOn(router, 'navigate').mockResolvedValue(true);
    await fixture.whenStable();
  });

  it('should create and read the id from the route', () => {
    const c = component as unknown as Internals;
    expect(component).toBeTruthy();
    expect(c.id()).toBe('5');
    expect(c.personaIdNumber()).toBe(5);
  });

  it('passes an id getter bound to the route to the resources', () => {
    const idFn = personaService.getPersonaById.mock.calls[0][0] as () => string | null;
    const interIdFn = interaccionService.getInteraccionesByPersonaId.mock.calls[0][0] as () =>
      string | null;
    params.next(convertToParamMap({ id: '8' }));
    expect(idFn()).toBe('8');
    expect(interIdFn()).toBe('8');
  });

  it('filters interactions by channel tipo', () => {
    const items: InteraccionResponse[] = [
      { ...interaccion, id: 1, tipo: 'call' },
      { ...interaccion, id: 2, tipo: 'whatsapp' },
    ];
    expect(component.getFilteredInteracciones(items).map((i) => i.id)).toEqual([1, 2]);
    component.interaccionFilter.set('whatsapp');
    expect(component.getFilteredInteracciones(items).map((i) => i.id)).toEqual([2]);
  });

  it('getEntornoBadgeClass maps entornos to colours', () => {
    expect(component.getEntornoBadgeClass(undefined)).toContain('text-text-muted');
    expect(component.getEntornoBadgeClass(' Trabajo ')).toContain('info');
    expect(component.getEntornoBadgeClass('Cliente')).toContain('insight');
    expect(component.getEntornoBadgeClass('Familia')).toContain('personal');
    expect(component.getEntornoBadgeClass('Amigos')).toContain('positive');
    expect(component.getEntornoBadgeClass('Inversión')).toContain('warning');
    expect(component.getEntornoBadgeClass('Mentor')).toContain('learning');
    expect(component.getEntornoBadgeClass('Otro')).toContain('primary');
  });

  it('saveEditPersona success updates, closes modal and reloads', () => {
    component.openEditModal();
    component.saveEditPersona({ nombre: 'Ana B' });
    expect(personaService.updatePersona).toHaveBeenCalledWith(5, { nombre: 'Ana B' });
    expect(component.showEditModal()).toBe(false);
    expect(component.isSubmittingEdit()).toBe(false);
    expect(personaRes.reload).toHaveBeenCalled();
    expect(personaService.reload).toHaveBeenCalled();
    expect(toast.success).toHaveBeenCalledWith('Perfil actualizado correctamente');
  });

  it('saveEditPersona error keeps the modal open', () => {
    personaService.updatePersona.mockReturnValue(throwError(() => ({ error: { message: 'mal' } })));
    component.openEditModal();
    component.saveEditPersona({ nombre: 'X' });
    expect(component.showEditModal()).toBe(true);
    expect(component.isSubmittingEdit()).toBe(false);
    expect(toast.error).toHaveBeenCalledWith('mal');
  });

  it('confirmDeletePersona success refreshes the global list and navigates to /crm', () => {
    component.openDeleteModal();
    component.confirmDeletePersona();
    expect(personaService.deletePersona).toHaveBeenCalledWith(5);
    expect(component.showDeleteModal()).toBe(false);
    expect(component.isDeleting()).toBe(false);
    expect(personaService.reload).toHaveBeenCalled();
    expect(router.navigate).toHaveBeenCalledWith(['/crm']);
  });

  it('confirmDeletePersona error does not navigate', () => {
    personaService.deletePersona.mockReturnValue(throwError(() => ({})));
    component.openDeleteModal();
    component.confirmDeletePersona();
    expect(component.showDeleteModal()).toBe(true);
    expect(personaService.reload).not.toHaveBeenCalled();
    expect(router.navigate).not.toHaveBeenCalled();
    expect(toast.error).toHaveBeenCalledWith('Error al eliminar la persona');
  });

  it('closeEditModal / closeDeleteModal hide modals', () => {
    component.openEditModal();
    component.closeEditModal();
    component.openDeleteModal();
    component.closeDeleteModal();
    expect(component.showEditModal()).toBe(false);
    expect(component.showDeleteModal()).toBe(false);
  });

  it('createInteraccion ignores empty text', () => {
    component.nuevaInteraccionTexto.set('   ');
    component.createInteraccion();
    expect(interaccionService.createInteraccion).not.toHaveBeenCalled();
  });

  it('createInteraccion ignores missing persona id', () => {
    params.next(convertToParamMap({}));
    component.nuevaInteraccionTexto.set('hola');
    component.createInteraccion();
    expect(interaccionService.createInteraccion).not.toHaveBeenCalled();
  });

  it('createInteraccion success clears the form and reloads', () => {
    component.showAddInteraccion.set(true);
    component.nuevaInteraccionTexto.set('  charla  ');
    component.nuevaInteraccionTipo.set('reunion');
    component.createInteraccion();
    expect(interaccionService.createInteraccion).toHaveBeenCalledWith(5, {
      interaccion: 'charla',
      tipo: 'reunion',
    });
    expect(component.nuevaInteraccionTexto()).toBe('');
    expect(component.nuevaInteraccionTipo()).toBe('otro');
    expect(component.showAddInteraccion()).toBe(false);
    expect(component.isSubmittingInteraccion()).toBe(false);
    expect(interRes.reload).toHaveBeenCalled();
    expect(personaRes.reload).toHaveBeenCalled();
    expect(personaService.reload).toHaveBeenCalled();
  });

  it('saveSeguimiento and clearSeguimiento update follow-up inline', () => {
    component.openSeguimientoForm();
    component.seguimientoFechaInput.set('2027-01-10');
    component.seguimientoNotaInput.set('  Mandar presupuesto  ');
    component.saveSeguimiento();
    expect(personaService.updatePersona).toHaveBeenCalledWith(5, {
      proximo_seguimiento_fecha: '2027-01-10',
      proximo_seguimiento_nota: 'Mandar presupuesto',
    });

    component.clearSeguimiento();
    expect(personaService.updatePersona).toHaveBeenCalledWith(5, {
      clear_proximo_seguimiento_fecha: true,
      proximo_seguimiento_nota: '',
    });
  });

  it('createInteraccion error keeps the text', () => {
    interaccionService.createInteraccion.mockReturnValue(throwError(() => ({ error: 'x' })));
    component.nuevaInteraccionTexto.set('charla');
    component.createInteraccion();
    expect(component.nuevaInteraccionTexto()).toBe('charla');
    expect(component.isSubmittingInteraccion()).toBe(false);
    expect(toast.error).toHaveBeenCalledWith('x');
  });

  it('opens and closes the interaction detail drawer', () => {
    component.openInteraccionDetail(interaccion);
    expect(component.selectedInteraccion()).toBe(interaccion);
    expect(component.showDetailDrawer()).toBe(true);
    component.closeInteraccionDetail();
    expect(component.selectedInteraccion()).toBeNull();
    expect(component.showDetailDrawer()).toBe(false);
  });

  it('onInteraccionChanged reloads interactions', () => {
    component.onInteraccionChanged();
    expect(interRes.reload).toHaveBeenCalled();
  });

  it('onEmpresaUpdated reloads persona details and list', () => {
    component.onEmpresaUpdated();
    expect(personaRes.reload).toHaveBeenCalled();
    expect(personaService.reload).toHaveBeenCalled();
  });

  it('renders the persona name', () => {
    expect(fixture.nativeElement.textContent).toContain('Ana');
  });

  it('renders linked projects and blocked tasks banner', async () => {
    personaProyectosRes.value.set([
      {
        id: 11,
        nombre: 'Web Acme',
        descripcion: '',
        comentario: '',
        fecha_creacion: '2026-01-01T00:00:00Z',
        estado: 'En Proceso',
        por_que: 'x',
        para_que: 'y',
        criterio_finalizacion: 'z',
        prioridad: 'Alta',
      },
    ]);
    personaTareasRes.value.set([
      {
        id: 40,
        nombre: 'Pedir credenciales DNS',
        descripcion: '',
        comentario: '',
        estado: 'Bloqueado',
        prioridad: 'alta',
        eliminado: false,
        user_id: 1,
        proyect_id: 11,
        proyecto_nombre: 'Web Acme',
        fecha_creacion: '2026-01-01T00:00:00Z',
      },
    ]);
    fixture.detectChanges();
    await fixture.whenStable();

    expect(fixture.nativeElement.textContent).toContain('Web Acme');
    expect(fixture.nativeElement.textContent).toContain('Pedir credenciales DNS');
    expect(fixture.nativeElement.textContent).toContain('1 tarea bloqueada esperando respuesta');
  });

  it('redirects to /bitacora when the loaded persona is the own profile (es_yo)', async () => {
    personaRes.value.set({ ...persona, id: 1, nombre: 'Yo', es_yo: true });
    fixture.detectChanges();
    await fixture.whenStable();

    expect(router.navigate).toHaveBeenCalledWith(['/bitacora'], { replaceUrl: true });
    expect(fixture.nativeElement.textContent).not.toContain('Editar Perfil');
  });
});
