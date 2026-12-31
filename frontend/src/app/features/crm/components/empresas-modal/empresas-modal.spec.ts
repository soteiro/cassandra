import { ComponentFixture, TestBed } from '@angular/core/testing';
import { signal } from '@angular/core';
import { of, throwError } from 'rxjs';

import { EmpresasModal } from './empresas-modal';
import { EmpresaResponse } from '../../data/empresa.model';
import { EmpresaService } from '../../data/empresa.service';
import { ToastService } from '../../../../shared/services/toast.service';

const sampleEmpresas: EmpresaResponse[] = [
  {
    id: 1,
    user_id: 1,
    nombre: 'AulaViva',
    total_contactos: 2,
    fecha_creacion: '2026-01-01T00:00:00Z',
    fecha_actualizacion: '2026-01-01T00:00:00Z',
    eliminado: false,
  },
  {
    id: 2,
    user_id: 1,
    nombre: 'Café del Sur',
    total_contactos: 1,
    fecha_creacion: '2026-01-01T00:00:00Z',
    fecha_actualizacion: '2026-01-01T00:00:00Z',
    eliminado: false,
  },
];

describe('EmpresasModal', () => {
  let component: EmpresasModal;
  let fixture: ComponentFixture<EmpresasModal>;
  let empresaServiceMock: {
    empresasResource: {
      value: ReturnType<typeof signal<EmpresaResponse[] | undefined>>;
      isLoading: ReturnType<typeof signal<boolean>>;
      error: ReturnType<typeof signal<unknown>>;
      reload: ReturnType<typeof vi.fn>;
    };
    reload: ReturnType<typeof vi.fn>;
    createEmpresa: ReturnType<typeof vi.fn>;
    updateEmpresa: ReturnType<typeof vi.fn>;
    deleteEmpresa: ReturnType<typeof vi.fn>;
  };
  let toast: { success: ReturnType<typeof vi.fn>; error: ReturnType<typeof vi.fn> };
  let changedCount: number;
  let closedCount: number;

  beforeEach(async () => {
    empresaServiceMock = {
      empresasResource: {
        value: signal<EmpresaResponse[] | undefined>(sampleEmpresas),
        isLoading: signal(false),
        error: signal<unknown>(undefined),
        reload: vi.fn(),
      },
      reload: vi.fn(),
      createEmpresa: vi.fn().mockImplementation((req: { nombre: string }) =>
        of({
          id: 9,
          user_id: 1,
          nombre: req.nombre,
          total_contactos: 0,
          fecha_creacion: '2026-01-01T00:00:00Z',
          fecha_actualizacion: '2026-01-01T00:00:00Z',
          eliminado: false,
        }),
      ),
      updateEmpresa: vi.fn().mockImplementation((id: number, req: { nombre: string }) =>
        of({
          id,
          user_id: 1,
          nombre: req.nombre,
          total_contactos: 2,
          fecha_creacion: '2026-01-01T00:00:00Z',
          fecha_actualizacion: '2026-01-02T00:00:00Z',
          eliminado: false,
        }),
      ),
      deleteEmpresa: vi.fn().mockReturnValue(of(undefined)),
    };
    toast = { success: vi.fn(), error: vi.fn() };

    await TestBed.configureTestingModule({
      imports: [EmpresasModal],
      providers: [
        { provide: EmpresaService, useValue: empresaServiceMock },
        { provide: ToastService, useValue: toast },
      ],
    }).compileComponents();

    fixture = TestBed.createComponent(EmpresasModal);
    component = fixture.componentInstance;
    changedCount = 0;
    closedCount = 0;
    component.changed.subscribe(() => changedCount++);
    component.close.subscribe(() => closedCount++);

    fixture.componentRef.setInput('isOpen', true);
    await fixture.whenStable();
  });

  it('reloads and lists empresas with contact counts', () => {
    expect(empresaServiceMock.reload).toHaveBeenCalled();
    const text = (fixture.nativeElement as HTMLElement).textContent ?? '';
    expect(text).toContain('AulaViva');
    expect(text).toContain('2 contactos');
    expect(text).toContain('Café del Sur');
    expect(text).toContain('1 contacto');
  });

  it('filters empresas ignoring case and accents', () => {
    component.searchQuery.set('cafe del');
    fixture.detectChanges();
    expect(component.filteredEmpresas().map((e) => e.id)).toEqual([2]);
  });

  it('creates a new empresa quickly and notifies parent', () => {
    component.newEmpresaNombre.set('  Norte   Labs  ');
    component.createEmpresa();
    expect(empresaServiceMock.createEmpresa).toHaveBeenCalledWith({ nombre: 'Norte Labs' });
    expect(component.newEmpresaNombre()).toBe('');
    expect(empresaServiceMock.reload).toHaveBeenCalledTimes(2);
    expect(toast.success).toHaveBeenCalledWith('Empresa agregada');
    expect(changedCount).toBe(1);
  });

  it('shows inline error when creating duplicate empresa fails', () => {
    empresaServiceMock.createEmpresa.mockReturnValue(
      throwError(() => ({ status: 409, error: { error: 'Ya existe una empresa con ese nombre' } })),
    );
    component.newEmpresaNombre.set('AulaViva');
    component.createEmpresa();
    fixture.detectChanges();
    expect((fixture.nativeElement as HTMLElement).textContent).toContain(
      'Ya existe una empresa con ese nombre',
    );
    expect(changedCount).toBe(0);
  });

  it('edits an empresa inline with Enter and cancels with Escape', () => {
    const root = fixture.nativeElement as HTMLElement;
    root.querySelector<HTMLButtonElement>('[data-empresa-edit="1"]')!.click();
    fixture.detectChanges();

    const input = root.querySelector<HTMLInputElement>('[data-empresa-edit-input="1"]')!;
    input.value = 'AulaViva SpA';
    input.dispatchEvent(new Event('input'));
    input.dispatchEvent(new KeyboardEvent('keydown', { key: 'Enter', bubbles: true }));
    fixture.detectChanges();

    expect(empresaServiceMock.updateEmpresa).toHaveBeenCalledWith(1, { nombre: 'AulaViva SpA' });
    expect(changedCount).toBe(1);
    expect(toast.success).toHaveBeenCalledWith('Empresa actualizada');

    root.querySelector<HTMLButtonElement>('[data-empresa-edit="2"]')!.click();
    fixture.detectChanges();
    const input2 = root.querySelector<HTMLInputElement>('[data-empresa-edit-input="2"]')!;
    input2.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape', bubbles: true }));
    fixture.detectChanges();
    expect(root.querySelector('[data-empresa-edit-input="2"]')).toBeNull();
  });

  it('confirms deletion explicitly clarifying contacts are preserved', () => {
    const root = fixture.nativeElement as HTMLElement;
    root.querySelector<HTMLButtonElement>('[data-empresa-delete="1"]')!.click();
    fixture.detectChanges();

    expect(root.textContent).toContain('no borra');
    expect(empresaServiceMock.deleteEmpresa).not.toHaveBeenCalled();

    root.querySelector<HTMLButtonElement>('[data-confirm-empresa-delete]')!.click();
    fixture.detectChanges();

    expect(empresaServiceMock.deleteEmpresa).toHaveBeenCalledWith(1);
    expect(changedCount).toBe(1);
    expect(toast.success).toHaveBeenCalledWith('Empresa "AulaViva" eliminada');
  });

  it('emits close when closing', () => {
    component.onClose();
    expect(closedCount).toBe(1);
  });
});
