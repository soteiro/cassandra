import { ComponentFixture, TestBed } from '@angular/core/testing';
import { provideRouter } from '@angular/router';

import { CierreOportunidadPayload, OportunidadCierreModal } from './oportunidad-cierre-modal';
import { OportunidadResponse } from '../../data/oportunidad.model';

const op: OportunidadResponse = {
  id: 8,
  user_id: 1,
  persona_id: 10,
  persona_nombre: 'Lucía',
  titulo: 'Portal Clientes',
  etapa: 'negociacion',
  monto_estimado: 2000000,
  fecha_inicio: '2026-12-01',
  fecha_etapa: '2026-12-10T00:00:00Z',
  dias_en_etapa: 4,
  dias_ciclo: 14,
  fecha_creacion: '2026-12-01T00:00:00Z',
  eliminado: false,
};

describe('OportunidadCierreModal', () => {
  let component: OportunidadCierreModal;
  let fixture: ComponentFixture<OportunidadCierreModal>;
  let confirmed: CierreOportunidadPayload[];

  beforeEach(async () => {
    await TestBed.configureTestingModule({
      imports: [OportunidadCierreModal],
      providers: [provideRouter([])],
    }).compileComponents();

    fixture = TestBed.createComponent(OportunidadCierreModal);
    component = fixture.componentInstance;
    confirmed = [];
    component.confirm.subscribe((v) => confirmed.push(v));
    fixture.componentRef.setInput('oportunidad', op);
    fixture.componentRef.setInput('isOpen', true);
    await fixture.whenStable();
  });

  it('emits perdida post-mortem payload and resets incompatible motivo', () => {
    component.motivo.set('confianza_referido');
    component.setResultado('perdida');
    expect(component.motivo()).toBe('');

    component.motivo.set('tarde_en_cotizar');
    component.aprendizaje.set('  Responder en menos de 48h  ');
    component.onSubmit();

    expect(confirmed).toEqual([
      {
        etapa: 'perdida',
        motivo_cierre: 'tarde_en_cotizar',
        aprendizaje_cierre: 'Responder en menos de 48h',
      },
    ]);
  });

  it('supports creating a new project when closing as ganada', () => {
    component.setResultado('ganada');
    component.motivo.set('valor_propuesta');
    component.proyectoMode.set('nuevo');
    component.nuevoProyectoNombre.set('  Portal Clientes v1  ');
    component.onSubmit();

    expect(confirmed[0]).toMatchObject({
      etapa: 'ganada',
      motivo_cierre: 'valor_propuesta',
      crear_proyecto: true,
      nombre_proyecto: 'Portal Clientes v1',
    });
  });
});
