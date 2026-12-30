import { inject, Injectable } from '@angular/core';
import { HttpClient, httpResource } from '@angular/common/http';
import { Observable } from 'rxjs';
import { AuthService } from '../../../core/auth/auth.service';
import { ServerConfigService } from '../../../core/server/server-config.service';
import {
  OportunidadRequest,
  OportunidadResponse,
  OportunidadUpdateRequest,
} from './oportunidad.model';

@Injectable({
  providedIn: 'root',
})
export class OportunidadService {
  private readonly serverConfig = inject(ServerConfigService);
  private get apiUrl(): string {
    return this.serverConfig.apiUrl();
  }
  private readonly http = inject(HttpClient);
  private readonly authService = inject(AuthService);

  readonly oportunidadesResource = httpResource<OportunidadResponse[]>(() => {
    if (!this.authService.isLoggedIn()) {
      return undefined;
    }
    return `${this.apiUrl}/oportunidades`;
  });

  public getOportunidadesByPersonaId(personaId: () => string | number | null) {
    if (!this.authService.isLoggedIn()) {
      return undefined;
    }

    return httpResource<OportunidadResponse[]>(() => {
      const id = personaId();
      if (!id) return undefined;
      return `${this.apiUrl}/personas/${id}/oportunidades`;
    });
  }

  createOportunidad(req: OportunidadRequest): Observable<OportunidadResponse> {
    return this.http.post<OportunidadResponse>(`${this.apiUrl}/oportunidades`, req);
  }

  updateOportunidad(id: number, req: OportunidadUpdateRequest): Observable<OportunidadResponse> {
    return this.http.put<OportunidadResponse>(`${this.apiUrl}/oportunidades/${id}`, req);
  }

  deleteOportunidad(id: number): Observable<void> {
    return this.http.delete<void>(`${this.apiUrl}/oportunidades/${id}`);
  }

  reload() {
    this.oportunidadesResource.reload();
  }
}
