import { ComponentFixture, TestBed } from '@angular/core/testing';
import { provideRouter } from '@angular/router';

import { PersonaCard } from './persona-card';
import { PersonaResponse } from '../../data/persona.model';

const base: PersonaResponse = {
  id: 42,
  user_id: 1,
  nombre: 'Ana Pérez',
  alias: 'anita',
  fecha_creacion: '2026-01-01T00:00:00Z',
  eliminado: false,
};

describe('PersonaCard', () => {
  let component: PersonaCard;
  let fixture: ComponentFixture<PersonaCard>;

  beforeEach(async () => {
    await TestBed.configureTestingModule({
      imports: [PersonaCard],
      providers: [provideRouter([])],
    }).compileComponents();

    fixture = TestBed.createComponent(PersonaCard);
    component = fixture.componentInstance;
    fixture.componentRef.setInput('persona', base);
    await fixture.whenStable();
  });

  it('should create', () => {
    expect(component).toBeTruthy();
  });

  it('renders initials, nombre, alias and a link to the persona detail', () => {
    const el: HTMLElement = fixture.nativeElement;
    expect(el.textContent).toContain('AP');
    expect(el.querySelector('h3')!.textContent).toContain('Ana Pérez');
    expect(el.textContent).toContain('@anita');
    expect(el.querySelector('a')!.getAttribute('href')).toBe('/crm/persona/42');
  });

  it('renders organizacion, cargo, tipo_relacion, email and days since last contact', async () => {
    fixture.componentRef.setInput('persona', {
      ...base,
      organizacion: 'Acme SpA',
      cargo: 'CTO',
      email: 'ana@acme.cl',
      tipo_relacion: 'cliente',
      dias_sin_contacto: 5,
    });
    await fixture.whenStable();
    const text = (fixture.nativeElement as HTMLElement).textContent ?? '';
    expect(text).toContain('Cliente');
    expect(text).toContain('Acme SpA · CTO');
    expect(text).toContain('ana@acme.cl');
    expect(text).toContain('Hace 5d');
  });
});
