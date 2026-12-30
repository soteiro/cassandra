import { ComponentFixture, TestBed } from '@angular/core/testing';
import { signal } from '@angular/core';
import { provideRouter } from '@angular/router';
import { of } from 'rxjs';

import { OportunidadesView } from './oportunidades-view';
import { OportunidadService } from '../../data/oportunidad.service';
import { ProjectService } from '../../../proyectos/data/project.service';
import { ToastService } from '../../../../shared/services/toast.service';
import { OportunidadResponse } from '../../data/oportunidad.model';
import { ProjectResponse } from '../../../proyectos/data/project.model';

function op(over: Partial<OportunidadResponse>): OportunidadResponse {
  return {
    id: 1,
    user_id: 1,
    persona_id: 10,
    persona_nombre: 'Lucía',
    titulo: 'Web Acme',
    etapa: 'exploracion',
    monto_estimado: 1000000,
    fecha_inicio: '2026-12-01',
    fecha_etapa: '2026-12-10T00:00:00Z',
    dias_en_etapa: 2,
    dias_ciclo: 10,
    fecha_creacion: '2026-12-01T00:00:00Z',
    eliminado: false,
    ...over,
  };
}

describe('OportunidadesView', () => {
  let component: OportunidadesView;
  let fixture: ComponentFixture<OportunidadesView>;
  let oportunidadService: {
    oportunidadesResource: {
      value: ReturnType<typeof signal<OportunidadResponse[] | undefined>>;
      isLoading: ReturnType<typeof signal<boolean>>;
      error: ReturnType<typeof signal<unknown>>;
      reload: ReturnType<typeof vi.fn>;
    };
    createOportunidad: ReturnType<typeof vi.fn>;
    updateOportunidad: ReturnType<typeof vi.fn>;
    deleteOportunidad: ReturnType<typeof vi.fn>;
    reload: ReturnType<typeof vi.fn>;
  };
  let projectService: {
    projectsResource: {
      value: ReturnType<typeof signal<ProjectResponse[] | undefined>>;
      isLoading: ReturnType<typeof signal<boolean>>;
      error: ReturnType<typeof signal<unknown>>;
      reload: ReturnType<typeof vi.fn>;
    };
    createProject: ReturnType<typeof vi.fn>;
    reload: ReturnType<typeof vi.fn>;
  };
  let toast: { success: ReturnType<typeof vi.fn>; error: ReturnType<typeof vi.fn> };

  const items: OportunidadResponse[] = [
    op({ id: 1, etapa: 'exploracion', monto_estimado: 500000, dias_en_etapa: 12 }),
    op({ id: 2, etapa: 'propuesta_enviada', monto_estimado: 1200000 }),
    op({ id: 3, etapa: 'ganada', monto_estimado: 2000000, motivo_cierre: 'confianza_referido' }),
    op({
      id: 4,
      etapa: 'perdida',
      monto_estimado: 800000,
      motivo_cierre: 'tarde_en_cotizar',
      aprendizaje_cierre: 'Mandar en 48h',
    }),
  ];

  beforeEach(async () => {
    oportunidadService = {
      oportunidadesResource: {
        value: signal<OportunidadResponse[] | undefined>(items),
        isLoading: signal(false),
        error: signal<unknown>(undefined),
        reload: vi.fn(),
      },
      createOportunidad: vi.fn().mockReturnValue(of(items[0])),
      updateOportunidad: vi.fn().mockReturnValue(of(items[2])),
      deleteOportunidad: vi.fn().mockReturnValue(of(undefined)),
      reload: vi.fn(),
    };
    projectService = {
      projectsResource: {
        value: signal<ProjectResponse[] | undefined>([]),
        isLoading: signal(false),
        error: signal<unknown>(undefined),
        reload: vi.fn(),
      },
      createProject: vi.fn().mockReturnValue(of({ id: 99, nombre: 'Nuevo' })),
      reload: vi.fn(),
    };
    toast = { success: vi.fn(), error: vi.fn() };

    await TestBed.configureTestingModule({
      imports: [OportunidadesView],
      providers: [
        provideRouter([]),
        { provide: OportunidadService, useValue: oportunidadService },
        { provide: ProjectService, useValue: projectService },
        { provide: ToastService, useValue: toast },
      ],
    }).compileComponents();

    fixture = TestBed.createComponent(OportunidadesView);
    component = fixture.componentInstance;
    await fixture.whenStable();
  });

  it('computes commercial KPIs and filters by stage/alertas', () => {
    expect(component.getFiltered(items).map((o) => o.id)).toEqual([1, 2]);
    component.activeFilter.set('alertas');
    expect(component.getFiltered(items).map((o) => o.id)).toEqual([1]);
    component.activeFilter.set('perdida');
    expect(component.getFiltered(items).map((o) => o.id)).toEqual([4]);
    component.activeFilter.set('todas');
    component.searchQuery.set('48h');
    expect(component.getFiltered(items).map((o) => o.id)).toEqual([4]);
  });

  it('creates a project and links it when closing an opportunity as ganada with crear_proyecto', () => {
    component.openCierreModal(items[1]);
    component.handleCierre({
      etapa: 'ganada',
      motivo_cierre: 'valor_propuesta',
      aprendizaje_cierre: 'Buena demo',
      crear_proyecto: true,
      nombre_proyecto: 'Proyecto Acme',
    });

    expect(projectService.createProject).toHaveBeenCalled();
    expect(oportunidadService.updateOportunidad).toHaveBeenCalledWith(
      2,
      expect.objectContaining({
        etapa: 'ganada',
        proyecto_id: 99,
        motivo_cierre: 'valor_propuesta',
        aprendizaje_cierre: 'Buena demo',
      }),
    );
    expect(toast.success).toHaveBeenCalled();
  });

  it('deletes an opportunity after confirmation', () => {
    component.openDeleteModal(items[0]);
    component.confirmDelete();
    expect(oportunidadService.deleteOportunidad).toHaveBeenCalledWith(1);
    expect(oportunidadService.reload).toHaveBeenCalled();
  });
});
