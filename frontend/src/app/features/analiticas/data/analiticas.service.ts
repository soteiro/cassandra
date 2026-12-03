import { inject, Injectable } from '@angular/core';
import { HttpClient, HttpParams } from '@angular/common/http';
import { Observable } from 'rxjs';
import { ServerConfigService } from '../../../core/server/server-config.service';
import { AnaliticasResumen, FiltroAnaliticas } from './analiticas.model';

@Injectable({
  providedIn: 'root',
})
export class AnaliticasService {
  private readonly serverConfig = inject(ServerConfigService);
  private readonly http = inject(HttpClient);

  private get apiUrl(): string {
    return this.serverConfig.apiUrl();
  }

  obtenerResumen(filtro: FiltroAnaliticas): Observable<AnaliticasResumen> {
    let params = new HttpParams();
    if (filtro.rango === 'personalizado' && filtro.desde && filtro.hasta) {
      params = params.set('desde', filtro.desde).set('hasta', filtro.hasta);
    } else {
      params = params.set('rango', filtro.rango === 'personalizado' ? '7d' : filtro.rango);
    }
    if (filtro.finanzasAnio && filtro.finanzasMes) {
      params = params
        .set('finanzas_anio', String(filtro.finanzasAnio))
        .set('finanzas_mes', String(filtro.finanzasMes));
    }
    return this.http.get<AnaliticasResumen>(`${this.apiUrl}/analiticas`, { params });
  }
}
