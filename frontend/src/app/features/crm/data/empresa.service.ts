import { inject, Injectable } from '@angular/core';
import { HttpClient, httpResource } from '@angular/common/http';
import { Observable } from 'rxjs';
import { AuthService } from '../../../core/auth/auth.service';
import { ServerConfigService } from '../../../core/server/server-config.service';
import { environment } from '../../../../environments/environment';
import { EmpresaRequest, EmpresaResponse, EmpresaUpdateRequest } from './empresa.model';

@Injectable({
  providedIn: 'root',
})
export class EmpresaService {
  private readonly serverConfig = inject(ServerConfigService);
  private get apiUrl(): string {
    return this.serverConfig.apiUrl();
  }
  private readonly http = inject(HttpClient);
  private readonly authService = inject(AuthService);

  readonly empresasResource = httpResource<EmpresaResponse[]>(() => {
    if (environment.demo || !this.authService.isLoggedIn()) {
      return undefined;
    }
    return `${this.apiUrl}/empresas`;
  });

  fetchEmpresas(): Observable<EmpresaResponse[]> {
    return this.http.get<EmpresaResponse[]>(`${this.apiUrl}/empresas`);
  }

  createEmpresa(req: EmpresaRequest): Observable<EmpresaResponse> {
    return this.http.post<EmpresaResponse>(`${this.apiUrl}/empresas`, req);
  }

  updateEmpresa(id: number, req: EmpresaUpdateRequest): Observable<EmpresaResponse> {
    return this.http.put<EmpresaResponse>(`${this.apiUrl}/empresas/${id}`, req);
  }

  deleteEmpresa(id: number): Observable<void> {
    return this.http.delete<void>(`${this.apiUrl}/empresas/${id}`);
  }

  reload() {
    this.empresasResource.reload();
  }
}
