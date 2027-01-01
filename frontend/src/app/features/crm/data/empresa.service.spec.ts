import { computed } from '@angular/core';
import { TestBed } from '@angular/core/testing';
import { HttpTestingController } from '@angular/common/http/testing';
import { EmpresaService } from './empresa.service';
import {
  expectHttpCall,
  HttpCase,
  settle,
  setupHttpTesting,
} from '../../../../testing/http-testing';

describe('EmpresaService', () => {
  let http: HttpTestingController;
  let service: EmpresaService;

  beforeEach(async () => {
    http = setupHttpTesting();
    service = TestBed.inject(EmpresaService);
  });

  afterEach(() => http.verify());

  it('empresasResource should be safely readable from inside a computed() without throwing NG0602', async () => {
    const empresas = computed(() => service.empresasResource.value() ?? []);
    expect(() => empresas()).not.toThrow();

    TestBed.tick();
    http.expectOne('/api/empresas').flush([{ id: 1, nombre: 'Acme SpA', total_contactos: 2 }]);
    await settle();
    expect(empresas()).toEqual([{ id: 1, nombre: 'Acme SpA', total_contactos: 2 }]);
  });

  it('reload should request the list again once empresasResource is active', async () => {
    void service.empresasResource;
    TestBed.tick();
    http.expectOne('/api/empresas').flush([{ id: 1, nombre: 'Acme SpA', total_contactos: 1 }]);
    await settle();

    service.reload();
    TestBed.tick();
    http.expectOne('/api/empresas').flush([]);
  });

  it('fetchEmpresas should call GET /api/empresas', () => {
    expectHttpCall(http, {
      name: 'fetchEmpresas',
      call: () => service.fetchEmpresas(),
      method: 'GET',
      url: '/api/empresas',
    });
  });

  it.each<HttpCase>([
    {
      name: 'createEmpresa',
      call: () => service.createEmpresa({ nombre: 'Acme SpA' }),
      method: 'POST',
      url: '/api/empresas',
      body: { nombre: 'Acme SpA' },
    },
    {
      name: 'updateEmpresa',
      call: () => service.updateEmpresa(4, { nombre: 'Acme Corp' }),
      method: 'PUT',
      url: '/api/empresas/4',
      body: { nombre: 'Acme Corp' },
    },
    {
      name: 'deleteEmpresa',
      call: () => service.deleteEmpresa(4),
      method: 'DELETE',
      url: '/api/empresas/4',
    },
  ])('$name should call $method $url', (c) => expectHttpCall(http, c));
});
