import { ComponentFixture, TestBed } from '@angular/core/testing';
import { signal } from '@angular/core';
import { provideRouter } from '@angular/router';
import { provideHttpClient } from '@angular/common/http';
import { provideHttpClientTesting } from '@angular/common/http/testing';
import { of, throwError } from 'rxjs';

import { Crm } from './crm';
import { PersonaService } from '../../data/persona.service';
import { OportunidadService } from '../../data/oportunidad.service';
import { ProjectService } from '../../../proyectos/data/project.service';
import { ToastService } from '../../../../shared/services/toast.service';
import { PersonaResponse } from '../../data/persona.model';
import { OportunidadResponse } from '../../data/oportunidad.model';
import { ProjectResponse } from '../../../proyectos/data/project.model';

function persona(over: Partial<PersonaResponse>): PersonaResponse {
  return {
    id: 1,
    user_id: 1,
    nombre: 'Ana',
    fecha_creacion: '2026-01-01T00:00:00Z',
    eliminado: false,
    es_yo: false,
    ...over,
  };
}

describe('Crm', () => {
  let component: Crm;
  let fixture: ComponentFixture<Crm>;
  let personaService: {
    personaResource: {
      value: ReturnType<typeof signal<PersonaResponse[] | undefined>>;
      isLoading: ReturnType<typeof signal<boolean>>;
      error: ReturnType<typeof signal<unknown>>;
      reload: ReturnType<typeof vi.fn>;
    };
    reload: ReturnType<typeof vi.fn>;
    createPersona: ReturnType<typeof vi.fn>;
    updatePersona: ReturnType<typeof vi.fn>;
  };
  let toast: { success: ReturnType<typeof vi.fn>; error: ReturnType<typeof vi.fn> };

  const personas: PersonaResponse[] = [
    persona({ id: 1, nombre: 'Yo Mismo', es_yo: true }),
    persona({
      id: 2,
      nombre: 'Ana Pérez',
      alias: 'anita',
      organizacion: 'Acme SpA',
      tipo_relacion: 'cliente',
      dias_sin_contacto: 18,
      fecha_creacion: '2026-01-01T00:00:00Z',
    }),
    persona({
      id: 3,
      nombre: 'Bruno',
      alias: 'bru',
      cargo: 'CTO',
      tipo_relacion: 'prospecto',
      proximo_seguimiento_fecha: '2026-12-20',
      proximo_seguimiento_nota: 'Mandar cotización',
      fecha_creacion: '2026-03-01T00:00:00Z',
    }),
    persona({ id: 4, nombre: 'Borrado', eliminado: true }),
    persona({
      id: 5,
      nombre: 'Carla',
      tipo_relacion: 'aliado',
      origen: 'LinkedIn',
      fecha_creacion: '2026-02-01T00:00:00Z',
    }),
  ];

  beforeEach(async () => {
    personaService = {
      personaResource: {
        value: signal<PersonaResponse[] | undefined>(personas),
        isLoading: signal(false),
        error: signal<unknown>(undefined),
        reload: vi.fn(),
      },
      reload: vi.fn(),
      createPersona: vi.fn().mockReturnValue(of(persona({ id: 9 }))),
      updatePersona: vi.fn().mockReturnValue(of(persona({ id: 3 }))),
    };
    toast = { success: vi.fn(), error: vi.fn() };

    await TestBed.configureTestingModule({
      imports: [Crm],
      providers: [
        provideRouter([]),
        provideHttpClient(),
        provideHttpClientTesting(),
        { provide: PersonaService, useValue: personaService },
        {
          provide: OportunidadService,
          useValue: {
            oportunidadesResource: {
              value: signal<OportunidadResponse[] | undefined>([]),
              isLoading: signal(false),
              error: signal<unknown>(undefined),
              reload: vi.fn(),
            },
            reload: vi.fn(),
            createOportunidad: vi.fn(),
            updateOportunidad: vi.fn(),
            deleteOportunidad: vi.fn(),
          },
        },
        {
          provide: ProjectService,
          useValue: {
            projectsResource: {
              value: signal<ProjectResponse[] | undefined>([]),
              isLoading: signal(false),
              error: signal<unknown>(undefined),
              reload: vi.fn(),
            },
            createProject: vi.fn(),
            reload: vi.fn(),
          },
        },
        { provide: ToastService, useValue: toast },
      ],
    }).compileComponents();

    fixture = TestBed.createComponent(Crm);
    component = fixture.componentInstance;
    await fixture.whenStable();
  });

  it('should create', () => {
    expect(component).toBeTruthy();
  });

  it('does not render the personal es_yo bitacora card in CRM', () => {
    const text = (fixture.nativeElement as HTMLElement).textContent ?? '';
    expect(text).not.toContain('Abrir Bitácora');
    expect(text).not.toContain('Yo Mismo');
  });

  it('getFilteredContacts excludes self/deleted and sorts by seguimiento or recientes', () => {
    expect(component.getFilteredContacts(personas).map((p) => p.id)).toEqual([3, 5, 2]);
    component.setSort('recientes');
    expect(component.getFilteredContacts(personas).map((p) => p.id)).toEqual([3, 5, 2]);
    component.setSort('nombre');
    expect(component.getFilteredContacts(personas).map((p) => p.id)).toEqual([2, 3, 5]);
    expect(component.getFilteredContacts(undefined as unknown as PersonaResponse[])).toEqual([]);
  });

  it('toggles pulso filters and opens/completes quick view follow-up', () => {
    const hoy = new Date(2026, 11, 29, 12, 0, 0);
    component.togglePulsoFilter('seguimiento');
    expect(component.getFilteredContacts(personas, hoy).map((p) => p.id)).toEqual([3]);
    component.togglePulsoFilter('enfriandose');
    expect(component.getFilteredContacts(personas, hoy).map((p) => p.id)).toEqual([2]);
    component.resetFilters();
    expect(component.getFilteredContacts(personas, hoy).length).toBe(3);

    component.openQuickView(personas[2]);
    expect(component.quickViewPersona()?.id).toBe(3);
    component.completeQuickFollowUp(personas[2]);
    expect(personaService.updatePersona).toHaveBeenCalledWith(3, {
      clear_proximo_seguimiento_fecha: true,
      proximo_seguimiento_nota: '',
    });
    component.closeQuickView();
    expect(component.quickViewPersona()).toBeNull();
  });

  it('getFilteredContacts filters by nombre, alias, organizacion, cargo or origen', () => {
    component.searchQuery.set('  ANA ');
    expect(component.getFilteredContacts(personas).map((p) => p.id)).toEqual([2]);
    component.searchQuery.set('acme');
    expect(component.getFilteredContacts(personas).map((p) => p.id)).toEqual([2]);
    component.searchQuery.set('cto');
    expect(component.getFilteredContacts(personas).map((p) => p.id)).toEqual([3]);
    component.searchQuery.set('linkedin');
    expect(component.getFilteredContacts(personas).map((p) => p.id)).toEqual([5]);
    component.searchQuery.set('zzz');
    expect(component.getFilteredContacts(personas)).toEqual([]);
  });

  it('filters contacts by tipo_relacion and computes counts', () => {
    expect(component.getTipoCount(personas, 'cliente')).toBe(1);
    expect(component.getTipoCount(personas, 'prospecto')).toBe(1);
    expect(component.getTipoCount(personas, 'aliado')).toBe(1);

    component.setTipoFilter('cliente');
    expect(component.getFilteredContacts(personas).map((p) => p.id)).toEqual([2]);
    component.setTipoFilter('todos');
    expect(component.getFilteredContacts(personas).map((p) => p.id)).toEqual([3, 5, 2]);
  });

  it('supports ex_colega and personal filters and counts', () => {
    const conNuevos: PersonaResponse[] = [
      ...personas,
      persona({ id: 7, nombre: 'Mateo', tipo_relacion: 'ex_colega', dias_sin_contacto: 30 }),
      persona({ id: 8, nombre: 'Sofía', tipo_relacion: 'personal', dias_sin_contacto: 30 }),
    ];
    personaService.personaResource.value.set(conNuevos);
    fixture.detectChanges();

    expect(component.getTipoCount(conNuevos, 'ex_colega')).toBe(1);
    expect(component.getTipoCount(conNuevos, 'personal')).toBe(1);

    const filterGroup = (fixture.nativeElement as HTMLElement).querySelector(
      '[aria-label="Filtrar por tipo"]',
    )!;
    expect(filterGroup.textContent).toContain('Ex-colegas (1)');
    expect(filterGroup.textContent).toContain('Personal (1)');

    component.setTipoFilter('ex_colega');
    expect(component.getFilteredContacts(conNuevos).map((p) => p.id)).toEqual([7]);

    component.setTipoFilter('personal');
    expect(component.getFilteredContacts(conNuevos).map((p) => p.id)).toEqual([8]);
  });

  it('getPulsoSeguimiento detects vencidos, hoy and enfriandose', () => {
    const hoy = new Date(2026, 11, 29, 12, 0, 0);
    const conHoy = [
      ...personas,
      persona({
        id: 6,
        nombre: 'Diego',
        tipo_relacion: 'prospecto',
        proximo_seguimiento_fecha: '2026-12-29',
      }),
    ];
    const pulso = component.getPulsoSeguimiento(conHoy, hoy);
    expect(pulso.vencidos.map((i) => i.persona.id)).toEqual([3]);
    expect(pulso.hoy.map((i) => i.persona.id)).toEqual([6]);
    expect(pulso.enfriandose.map((i) => i.persona.id)).toEqual([2]);
    expect(pulso.totalAlertas).toBe(3);
  });

  it('getStats counts active contacts excluding es_yo', () => {
    expect(component.getStats(personas)).toEqual({ contactos: 3 });
    expect(component.getStats([])).toEqual({ contactos: 0 });
  });

  it('reloads the directory and blocks the button while the list is loading', () => {
    const button = (fixture.nativeElement as HTMLElement).querySelector<HTMLButtonElement>(
      'button[aria-label="Recargar personas"]',
    )!;
    button.click();
    expect(personaService.reload).toHaveBeenCalled();

    personaService.personaResource.isLoading.set(true);
    fixture.detectChanges();
    expect(button.getAttribute('aria-disabled')).toBe('true');
    button.click();
    expect(personaService.reload).toHaveBeenCalledTimes(1);
  });

  it('open/close create modal', () => {
    component.openCreateModal();
    expect(component.showModal()).toBe(true);
    component.closeModal();
    expect(component.showModal()).toBe(false);
  });

  it('handleCreatePersona success closes modal, reloads and toasts', () => {
    component.openCreateModal();
    component.handleCreatePersona({ nombre: 'Nueva' });
    expect(personaService.createPersona).toHaveBeenCalledWith({ nombre: 'Nueva' });
    expect(component.isSubmitting()).toBe(false);
    expect(component.showModal()).toBe(false);
    expect(personaService.reload).toHaveBeenCalled();
    expect(toast.success).toHaveBeenCalledWith('Persona registrada correctamente');
  });

  it('handleCreatePersona error shows backend message and keeps modal open', () => {
    personaService.createPersona.mockReturnValue(
      throwError(() => ({ error: { message: 'Duplicado' } })),
    );
    component.openCreateModal();
    component.handleCreatePersona({ nombre: 'X' });
    expect(component.isSubmitting()).toBe(false);
    expect(component.showModal()).toBe(true);
    expect(toast.error).toHaveBeenCalledWith('Duplicado');
  });

  it('handleCreatePersona error falls back to default message', () => {
    personaService.createPersona.mockReturnValue(throwError(() => ({})));
    component.handleCreatePersona({ nombre: 'X' });
    expect(toast.error).toHaveBeenCalledWith('Error al registrar la persona');
  });

  it('handleCreatePersona error never shows "[object Object]" for JSON bodies without message', () => {
    personaService.createPersona.mockReturnValue(throwError(() => ({ error: { code: 409 } })));
    component.handleCreatePersona({ nombre: 'X' });
    expect(toast.error).toHaveBeenCalledWith('Error al registrar la persona');
  });

  it('renders a card per filtered contact', async () => {
    fixture.detectChanges();
    await fixture.whenStable();
    expect(fixture.nativeElement.querySelectorAll('app-persona-card').length).toBe(3);
  });

  it('opens EmpresasModal from icon-only header button and reloads personas on change', () => {
    const btn = (fixture.nativeElement as HTMLElement).querySelector<HTMLButtonElement>(
      '[data-open-empresas-modal]',
    );
    expect(btn).toBeTruthy();
    expect(btn!.textContent?.trim()).toBe('');
    expect(btn!.getAttribute('aria-label')).toBe('Gestionar empresas');
    btn!.click();
    expect(component.showEmpresasModal()).toBe(true);

    component.onEmpresasChanged();
    expect(personaService.reload).toHaveBeenCalled();

    component.closeEmpresasModal();
    expect(component.showEmpresasModal()).toBe(false);
  });
});
