import { ComponentFixture, TestBed } from '@angular/core/testing';
import { signal } from '@angular/core';
import { provideRouter } from '@angular/router';

import { PersonaModal } from './persona-modal';
import { PersonaResponse } from '../../data/persona.model';
import { EmpresaResponse } from '../../data/empresa.model';
import { EmpresaService } from '../../data/empresa.service';

const data: PersonaResponse = {
  id: 7,
  user_id: 1,
  nombre: 'Ana',
  alias: 'anita',
  entorno: 'Trabajo',
  informacion: 'Info',
  fecha_creacion: '2026-01-01T00:00:00Z',
  eliminado: false,
};

const knownEmpresas: EmpresaResponse[] = [
  {
    id: 10,
    user_id: 1,
    nombre: 'Café del Sur',
    total_contactos: 3,
    fecha_creacion: '2026-01-01T00:00:00Z',
    fecha_actualizacion: '2026-01-01T00:00:00Z',
    eliminado: false,
  },
  {
    id: 11,
    user_id: 1,
    nombre: 'Norte Tech',
    total_contactos: 1,
    fecha_creacion: '2026-01-01T00:00:00Z',
    fecha_actualizacion: '2026-01-01T00:00:00Z',
    eliminado: false,
  },
];

describe('PersonaModal', () => {
  let component: PersonaModal;
  let fixture: ComponentFixture<PersonaModal>;
  let saved: unknown[];
  let closed: number;
  let empresaServiceMock: {
    empresasResource: {
      value: ReturnType<typeof signal<EmpresaResponse[] | undefined>>;
      isLoading: ReturnType<typeof signal<boolean>>;
      error: ReturnType<typeof signal<unknown>>;
      reload: ReturnType<typeof vi.fn>;
    };
    reload: ReturnType<typeof vi.fn>;
  };

  beforeEach(async () => {
    empresaServiceMock = {
      empresasResource: {
        value: signal<EmpresaResponse[] | undefined>(knownEmpresas),
        isLoading: signal(false),
        error: signal<unknown>(undefined),
        reload: vi.fn(),
      },
      reload: vi.fn(),
    };

    await TestBed.configureTestingModule({
      imports: [PersonaModal],
      providers: [provideRouter([]), { provide: EmpresaService, useValue: empresaServiceMock }],
    }).compileComponents();

    fixture = TestBed.createComponent(PersonaModal);
    component = fixture.componentInstance;
    saved = [];
    closed = 0;
    component.save.subscribe((v) => saved.push(v));
    component.close.subscribe(() => closed++);
    await fixture.whenStable();
  });

  it('should create', () => {
    expect(component).toBeTruthy();
  });

  it('prefills the form in edit mode when opened', async () => {
    fixture.componentRef.setInput('mode', 'edit');
    fixture.componentRef.setInput('initialData', data);
    fixture.componentRef.setInput('isOpen', true);
    await fixture.whenStable();

    expect(component.nombre()).toBe('Ana');
    expect(component.alias()).toBe('anita');
    expect(component.entorno()).toBe('Trabajo');
    expect(component.informacion()).toBe('Info');
    expect(component.previewInitials).toBe('AN');
  });

  it('resets the form in create mode when opened', async () => {
    component.nombre.set('basura');
    component.errorMessage.set('viejo error');
    fixture.componentRef.setInput('initialData', data);
    fixture.componentRef.setInput('isOpen', true);
    await fixture.whenStable();

    expect(component.nombre()).toBe('');
    expect(component.alias()).toBe('');
    expect(component.errorMessage()).toBe('');
  });

  it('previewInitials reflects the typed contact name', () => {
    expect(component.previewInitials).toBe('?');
    component.nombre.set(' Ana María ');
    expect(component.previewInitials).toBe('AM');
  });

  it('selectEntorno sets the entorno', () => {
    component.selectEntorno('Familia');
    expect(component.entorno()).toBe('Familia');
  });

  it('onSubmit validates that nombre is required', () => {
    component.nombre.set('   ');
    component.onSubmit();
    expect(component.errorMessage()).toBe('El nombre de la persona es obligatorio');
    expect(saved).toEqual([]);
  });

  it('onSubmit emits a trimmed commercial payload', () => {
    component.nombre.set(' Ana ');
    component.alias.set(' a ');
    component.entorno.set(' Trabajo ');
    component.informacion.set(' x ');
    component.organizacion.set(' Acme ');
    component.cargo.set(' CTO ');
    component.email.set(' ana@acme.cl ');
    component.telefono.set(' +569 ');
    component.enlace.set(' https://acme.cl ');
    component.tipoRelacion.set('cliente');
    component.origen.set(' Referido ');
    component.proximoSeguimientoFecha.set('2027-01-10');
    component.proximoSeguimientoNota.set(' Llamar ');
    component.onSubmit();
    expect(saved).toEqual([
      {
        nombre: 'Ana',
        alias: 'a',
        entorno: 'Trabajo',
        informacion: 'x',
        organizacion: 'Acme',
        cargo: 'CTO',
        email: 'ana@acme.cl',
        telefono: '+569',
        enlace: 'https://acme.cl',
        tipo_relacion: 'cliente',
        origen: 'Referido',
        proximo_seguimiento_fecha: '2027-01-10',
        proximo_seguimiento_nota: 'Llamar',
      },
    ]);
  });

  it('onSubmit sends clear_proximo_seguimiento_fecha when clearing an existing date in edit mode', async () => {
    fixture.componentRef.setInput('mode', 'edit');
    fixture.componentRef.setInput('initialData', {
      ...data,
      proximo_seguimiento_fecha: '2026-12-30',
    });
    fixture.componentRef.setInput('isOpen', true);
    await fixture.whenStable();

    component.clearSeguimientoFecha();
    component.onSubmit();
    expect(saved[0]).toMatchObject({ clear_proximo_seguimiento_fecha: true });
  });

  it('renders and submits ex_colega and personal tipo_relacion options', async () => {
    fixture.componentRef.setInput('isOpen', true);
    await fixture.whenStable();

    const select = (fixture.nativeElement as HTMLElement).querySelector<HTMLSelectElement>(
      '#persona-tipo-relacion',
    )!;
    const options = Array.from(select.options).map((o) => ({
      value: o.value,
      label: o.textContent?.trim(),
    }));
    expect(options).toContainEqual({ value: 'ex_colega', label: 'Ex-colega' });
    expect(options).toContainEqual({ value: 'personal', label: 'Personal' });

    component.nombre.set('Mateo');
    component.tipoRelacion.set('ex_colega');
    component.onSubmit();
    expect(saved[0]).toMatchObject({ nombre: 'Mateo', tipo_relacion: 'ex_colega' });

    component.nombre.set('Sofía');
    component.tipoRelacion.set('personal');
    component.onSubmit();
    expect(saved[1]).toMatchObject({ nombre: 'Sofía', tipo_relacion: 'personal' });
  });

  it('onClose emits close', () => {
    component.onClose();
    expect(closed).toBe(1);
  });

  it('reloads known empresas when opened', async () => {
    fixture.componentRef.setInput('isOpen', true);
    await fixture.whenStable();
    expect(empresaServiceMock.reload).toHaveBeenCalled();
  });

  it('filters known empresas ignoring case, accents and extra spaces', async () => {
    fixture.componentRef.setInput('isOpen', true);
    await fixture.whenStable();

    component.organizacion.set('  cafe  del ');
    expect(component.filteredEmpresas().map((e) => e.id)).toEqual([10]);

    component.organizacion.set('NO EXISTE');
    expect(component.filteredEmpresas()).toEqual([]);
  });

  it('selects an existing empresa and emits empresa_id and canonical nombre', async () => {
    fixture.componentRef.setInput('isOpen', true);
    await fixture.whenStable();

    component.nombre.set('Sofía');
    component.onOrganizacionInput('cafe');
    fixture.detectChanges();

    const option = (fixture.nativeElement as HTMLElement).querySelector<HTMLButtonElement>(
      '[data-empresa-option="10"]',
    );
    expect(option).toBeTruthy();
    option!.dispatchEvent(new MouseEvent('mousedown', { bubbles: true }));
    fixture.detectChanges();

    expect(component.organizacion()).toBe('Café del Sur');
    expect(component.empresaMatchStatus()).toBe('existing');

    component.onSubmit();
    expect(saved[0]).toMatchObject({
      nombre: 'Sofía',
      empresa_id: 10,
      organizacion: 'Café del Sur',
    });
  });

  it('matches existing empresa when typed with different casing/accents and indicates status', async () => {
    fixture.componentRef.setInput('isOpen', true);
    await fixture.whenStable();

    component.nombre.set('Mateo');
    component.onOrganizacionInput('  CAFE   DEL   SUR ');
    fixture.detectChanges();

    expect(component.empresaMatchStatus()).toBe('existing');
    expect((fixture.nativeElement as HTMLElement).textContent).toContain('Café del Sur');

    component.onSubmit();
    expect(saved[0]).toMatchObject({
      nombre: 'Mateo',
      empresa_id: 10,
      organizacion: 'Café del Sur',
    });
  });

  it('indicates creating a new empresa when no match exists and omits empresa_id', async () => {
    fixture.componentRef.setInput('isOpen', true);
    await fixture.whenStable();

    component.nombre.set('Elena');
    component.onOrganizacionInput('  Nueva   Firma  ');
    fixture.detectChanges();

    expect(component.empresaMatchStatus()).toBe('new');
    expect((fixture.nativeElement as HTMLElement).textContent).toContain('nueva empresa');

    component.onSubmit();
    expect(saved[0]).toMatchObject({
      nombre: 'Elena',
      organizacion: 'Nueva Firma',
    });
    expect(saved[0]).not.toHaveProperty('empresa_id');
  });

  it('sends clear_empresa_id when clearing an existing empresa in edit mode', async () => {
    fixture.componentRef.setInput('mode', 'edit');
    fixture.componentRef.setInput('initialData', {
      ...data,
      empresa_id: 10,
      organizacion: 'Café del Sur',
    });
    fixture.componentRef.setInput('isOpen', true);
    await fixture.whenStable();

    component.clearOrganizacion();
    component.onSubmit();
    expect(saved[0]).toMatchObject({
      organizacion: '',
      clear_empresa_id: true,
    });
  });
});
