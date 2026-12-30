import { Component, computed, input } from '@angular/core';
import { CommonModule } from '@angular/common';
import { RouterLink } from '@angular/router';
import { PersonaResponse } from '../../data/persona.model';
import {
  esContactoEnfriandose,
  formatDiasSinContacto,
  getInitials,
  getSeguimientoInfo,
  getTipoRelacionMeta,
} from '../../utils/crm.util';
import {
  LucideArrowRight,
  LucideBuilding2,
  LucideClock,
  LucideMail,
  LucidePhone,
} from '@lucide/angular';

@Component({
  selector: 'app-persona-card',
  imports: [
    CommonModule,
    RouterLink,
    LucideArrowRight,
    LucideBuilding2,
    LucideClock,
    LucideMail,
    LucidePhone,
  ],
  templateUrl: './persona-card.html',
})
export class PersonaCard {
  persona = input.required<PersonaResponse>();

  protected readonly initials = computed(() => getInitials(this.persona().nombre));
  protected readonly tipoMeta = computed(() => getTipoRelacionMeta(this.persona().tipo_relacion));
  protected readonly seguimiento = computed(() =>
    getSeguimientoInfo(this.persona().proximo_seguimiento_fecha),
  );
  protected readonly enfriandose = computed(() => esContactoEnfriandose(this.persona()));
  protected readonly ultimoContactoLabel = computed(() =>
    formatDiasSinContacto(this.persona().dias_sin_contacto),
  );
}
