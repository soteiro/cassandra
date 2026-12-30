import { inject, Injectable } from '@angular/core';
import { HttpClient, HttpParams } from '@angular/common/http';
import { Observable } from 'rxjs';
import { ServerConfigService } from '../../../core/server/server-config.service';
import {
  AnaliticasResumen,
  ComercialResumen,
  FiltroAnaliticas,
  FiltroRentabilidad,
  RentabilidadResumen,
} from './analiticas.model';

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

  obtenerRentabilidad(filtro: FiltroRentabilidad): Observable<RentabilidadResumen> {
    return this.http.get<RentabilidadResumen>(`${this.apiUrl}/analiticas/rentabilidad`, {
      params: this.buildPeriodoParams(filtro),
    });
  }

  obtenerComercial(filtro: FiltroRentabilidad): Observable<ComercialResumen> {
    return this.http.get<ComercialResumen>(`${this.apiUrl}/analiticas/comercial`, {
      params: this.buildPeriodoParams(filtro),
    });
  }

  private buildPeriodoParams(filtro: FiltroRentabilidad): HttpParams {
    let params = new HttpParams().set('periodo', filtro.periodo);
    if (filtro.periodo !== 'historico') {
      if (filtro.periodo === 'anio' && filtro.anio) {
        params = params.set('anio', String(filtro.anio));
      } else if (filtro.anio && filtro.mes) {
        params = params.set('anio', String(filtro.anio)).set('mes', String(filtro.mes));
      }
    }
    if (filtro.soloCobrados) {
      params = params.set('solo_cobrados', 'true');
    }
    return params;
  }
}
