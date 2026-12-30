import { TestBed } from '@angular/core/testing';
import { HttpTestingController } from '@angular/common/http/testing';
import { OportunidadService } from './oportunidad.service';
import { AuthService } from '../../../core/auth/auth.service';
import {
  expectHttpCall,
  HttpCase,
  settle,
  setupHttpTesting,
} from '../../../../testing/http-testing';

describe('OportunidadService', () => {
  let http: HttpTestingController;
  let service: OportunidadService;

  beforeEach(async () => {
    http = setupHttpTesting();
    service = TestBed.inject(OportunidadService);
    TestBed.tick();
    http.expectOne('/api/oportunidades').flush([]);
    await settle();
  });

  afterEach(() => http.verify());

  it('reload requests oportunidades again', () => {
    service.reload();
    TestBed.tick();
    http.expectOne('/api/oportunidades').flush([]);
  });

  it('getOportunidadesByPersonaId requests nested endpoint and skips null', () => {
    TestBed.runInInjectionContext(() => service.getOportunidadesByPersonaId(() => 7));
    TestBed.runInInjectionContext(() => service.getOportunidadesByPersonaId(() => null));
    TestBed.tick();
    http.expectOne('/api/personas/7/oportunidades').flush([]);
  });

  it('returns undefined resource when logged out', () => {
    TestBed.inject(AuthService).isLoggedIn.set(false);
    TestBed.runInInjectionContext(() => {
      expect(service.getOportunidadesByPersonaId(() => 1)).toBeUndefined();
    });
  });

  it.each<HttpCase>([
    {
      name: 'createOportunidad',
      call: () => service.createOportunidad({ persona_id: 2, titulo: 'Web' }),
      method: 'POST',
      url: '/api/oportunidades',
      body: { persona_id: 2, titulo: 'Web' },
    },
    {
      name: 'updateOportunidad',
      call: () => service.updateOportunidad(5, { etapa: 'ganada' }),
      method: 'PUT',
      url: '/api/oportunidades/5',
      body: { etapa: 'ganada' },
    },
    {
      name: 'deleteOportunidad',
      call: () => service.deleteOportunidad(5),
      method: 'DELETE',
      url: '/api/oportunidades/5',
    },
  ])('$name should call $method $url', (c) => expectHttpCall(http, c));
});
