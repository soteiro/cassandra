import { EnvironmentInjector, inject, Injectable, runInInjectionContext } from '@angular/core';
import { HttpClient, httpResource, HttpResourceRef } from '@angular/common/http';
import { AuthService } from '../../../core/auth/auth.service';
import { PersonaRequest, PersonaResponse, PersonaUpdateRequest } from './persona.model';
import { Observable } from 'rxjs';
import { ServerConfigService } from '../../../core/server/server-config.service';
import { environment } from '../../../../environments/environment';

@Injectable({
  providedIn: 'root',
})
export class PersonaService {
  private readonly serverConfig = inject(ServerConfigService);
  private readonly injector = inject(EnvironmentInjector);
  // Getter: se lee en cada petición (en la app el servidor puede cambiar en caliente).
  private get apiUrl(): string {
    return this.serverConfig.apiUrl();
  }
  private readonly http = inject(HttpClient);
  private readonly authService = inject(AuthService);

  private _personaResource?: HttpResourceRef<PersonaResponse[] | undefined>;

  get personaResource(): HttpResourceRef<PersonaResponse[] | undefined> {
    if (!this._personaResource) {
      this._personaResource = runInInjectionContext(this.injector, () =>
        httpResource<PersonaResponse[]>(() => {
          if (environment.demo || !this.authService.isLoggedIn()) {
            return undefined;
          }
          return `${this.apiUrl}/personas`;
        }),
      );
    }
    return this._personaResource;
  }

  fetchPersonas(): Observable<PersonaResponse[]> {
    return this.http.get<PersonaResponse[]>(`${this.apiUrl}/personas`);
  }

  public getPersonaById(id: () => string | number | null) {
    if (environment.demo || !this.authService.isLoggedIn()) {
      return undefined;
    }

    return httpResource<PersonaResponse>(() => {
      const personaId = id();
      if (!personaId) return undefined;
      return `${this.apiUrl}/personas/${personaId}`;
    });
  }

  createPersona(req: PersonaRequest): Observable<PersonaResponse> {
    return this.http.post<PersonaResponse>(`${this.apiUrl}/personas`, req);
  }

  updatePersona(id: number, req: PersonaUpdateRequest): Observable<PersonaResponse> {
    return this.http.put<PersonaResponse>(`${this.apiUrl}/personas/${id}`, req);
  }

  deletePersona(id: number): Observable<void> {
    return this.http.delete<void>(`${this.apiUrl}/personas/${id}`);
  }

  reload() {
    this._personaResource?.reload();
  }
}
