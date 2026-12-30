import { ComponentFixture, TestBed } from '@angular/core/testing';
import { provideRouter } from '@angular/router';

import { OportunidadModal } from './oportunidad-modal';
import { OportunidadResponse } from '../../data/oportunidad.model';
import { PersonaResponse } from '../../data/persona.model';

const personas: PersonaResponse[] = [
  {
    id: 10,
    user_id: 1,
    nombre: 'Lucía',
    organizacion: 'Acme',
    origen: 'Referido',
    fecha_creacion: '2026-01-01T00:00:00Z',
    eliminado: false,
    es_yo: false,
  },
];

const existing: OportunidadResponse = {
  id: 3,
  user_id: 1,
  persona_id: 10,
  persona_nombre: 'Lucía',
  titulo: 'Web Acme',
  etapa: 'propuesta_enviada',
  monto_estimado: 1200000,
  origen: 'Referido',
  proximo_seguimiento_fecha: '2026-12-30',
  fecha_inicio: '2026-12-10',
  fecha_etapa: '2026-12-15T00:00:00Z',
  dias_en_etapa: 5,
  dias_ciclo: 10,
  fecha_creacion: '2026-12-10T00:00:00Z',
  eliminado: false,
};

describe('OportunidadModal', () => {
  let component: OportunidadModal;
  let fixture: ComponentFixture<OportunidadModal>;
  let saved: unknown[];
  let closed: number;

  beforeEach(async () => {
    await TestBed.configureTestingModule({
      imports: [OportunidadModal],
      providers: [provideRouter([])],
    }).compileComponents();

    fixture = TestBed.createComponent(OportunidadModal);
    component = fixture.componentInstance;
    saved = [];
    closed = 0;
    component.save.subscribe((v) => saved.push(v));
    component.close.subscribe(() => closed++);
    fixture.componentRef.setInput('personas', personas);
    await fixture.whenStable();
  });

  it('validates required titulo and persona_id', async () => {
    fixture.componentRef.setInput('isOpen', true);
    await fixture.whenStable();

    component.titulo.set('   ');
    component.onSubmit();
    expect(component.errorMessage()).toContain('título');
    expect(saved).toEqual([]);
  });

  it('emits clean payload on create', async () => {
    fixture.componentRef.setInput('isOpen', true);
    await fixture.whenStable();

    component.titulo.set('  App Móvil  ');
    component.montoEstimado.set(950000);
    component.onSubmit();
    expect(saved[0]).toMatchObject({
      persona_id: 10,
      titulo: 'App Móvil',
      etapa: 'exploracion',
      monto_estimado: 950000,
      origen: 'Referido',
    });
  });

  it('prefills edit mode and sends clear_proximo_seguimiento_fecha when cleared', async () => {
    fixture.componentRef.setInput('mode', 'edit');
    fixture.componentRef.setInput('initialData', existing);
    fixture.componentRef.setInput('isOpen', true);
    await fixture.whenStable();

    expect(component.titulo()).toBe('Web Acme');
    component.proximoSeguimientoFecha.set('');
    component.onSubmit();
    expect(saved[0]).toMatchObject({ clear_proximo_seguimiento_fecha: true });

    component.onClose();
    expect(closed).toBe(1);
  });
});
