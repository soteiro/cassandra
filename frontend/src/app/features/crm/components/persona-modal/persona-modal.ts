import { Component, effect, inject, input, output, signal } from '@angular/core';
import { CommonModule } from '@angular/common';
import { FormsModule } from '@angular/forms';
import {
  PersonaRequest,
  PersonaResponse,
  PersonaTipoRelacion,
  PersonaUpdateRequest,
} from '../../data/persona.model';
import {
  getInitials,
  getTipoRelacionMeta,
  ORIGEN_SUGGESTIONS,
  TIPO_RELACION_OPTIONS,
} from '../../utils/crm.util';
import { BackButtonService } from '../../../../core/platform/back-button.service';
import { LucideUserPlus, LucidePencil, LucideX, LucideTag } from '@lucide/angular';

@Component({
  selector: 'app-persona-modal',
  imports: [CommonModule, FormsModule, LucideUserPlus, LucidePencil, LucideX, LucideTag],
  templateUrl: './persona-modal.html',
})
export class PersonaModal {
  private readonly backButtonService = inject(BackButtonService);

  isOpen = input<boolean>(false);
  mode = input<'create' | 'edit'>('create');
  initialData = input<PersonaResponse | null>(null);
  isSubmitting = input<boolean>(false);

  save = output<PersonaRequest & PersonaUpdateRequest>();
  close = output<void>();

  private readonly _backBtnEffect = this.backButtonService.registerEffect(
    () => this.isOpen(),
    () => this.close.emit(),
    80,
  );

  // Internal form signals
  nombre = signal('');
  alias = signal('');
  entorno = signal('');
  informacion = signal('');
  organizacion = signal('');
  cargo = signal('');
  email = signal('');
  telefono = signal('');
  enlace = signal('');
  tipoRelacion = signal<PersonaTipoRelacion>('prospecto');
  origen = signal('');
  proximoSeguimientoFecha = signal('');
  proximoSeguimientoNota = signal('');

  errorMessage = signal('');

  protected readonly tipoRelacionOptions = TIPO_RELACION_OPTIONS;
  protected readonly origenSuggestions = ORIGEN_SUGGESTIONS;

  // Suggested environments
  entornoSuggestions = [
    'Trabajo',
    'Cliente',
    'Networking',
    'Mentor',
    'Proveedor',
    'Inversión',
    'Universidad',
  ];

  constructor() {
    effect(() => {
      if (this.isOpen()) {
        this.errorMessage.set('');
        const data = this.initialData();
        const m = this.mode();

        if (m === 'edit' && data) {
          this.nombre.set(data.nombre || '');
          this.alias.set(data.alias || '');
          this.entorno.set(data.entorno || '');
          this.informacion.set(data.informacion || '');
          this.organizacion.set(data.organizacion || '');
          this.cargo.set(data.cargo || '');
          this.email.set(data.email || '');
          this.telefono.set(data.telefono || '');
          this.enlace.set(data.enlace || '');
          this.tipoRelacion.set(data.tipo_relacion || 'prospecto');
          this.origen.set(data.origen || '');
          this.proximoSeguimientoFecha.set(data.proximo_seguimiento_fecha || '');
          this.proximoSeguimientoNota.set(data.proximo_seguimiento_nota || '');
        } else {
          // create mode
          this.nombre.set('');
          this.alias.set('');
          this.entorno.set('');
          this.informacion.set('');
          this.organizacion.set('');
          this.cargo.set('');
          this.email.set('');
          this.telefono.set('');
          this.enlace.set('');
          this.tipoRelacion.set('prospecto');
          this.origen.set('');
          this.proximoSeguimientoFecha.set('');
          this.proximoSeguimientoNota.set('');
        }
      }
    });
  }

  get previewInitials(): string {
    return getInitials(this.nombre());
  }

  get previewTipoMeta() {
    return getTipoRelacionMeta(this.tipoRelacion());
  }

  selectEntorno(value: string) {
    this.entorno.set(value);
  }

  selectOrigen(value: string) {
    this.origen.set(value);
  }

  clearSeguimientoFecha() {
    this.proximoSeguimientoFecha.set('');
  }

  onSubmit() {
    const nom = this.nombre().trim();
    if (!nom) {
      this.errorMessage.set('El nombre de la persona es obligatorio');
      return;
    }

    const segFecha = this.proximoSeguimientoFecha().trim();
    const hadSegFecha = Boolean(
      this.mode() === 'edit' && this.initialData()?.proximo_seguimiento_fecha,
    );

    const payload: PersonaRequest & PersonaUpdateRequest = {
      nombre: nom,
      alias: this.alias().trim(),
      entorno: this.entorno().trim(),
      informacion: this.informacion().trim(),
      organizacion: this.organizacion().trim(),
      cargo: this.cargo().trim(),
      email: this.email().trim(),
      telefono: this.telefono().trim(),
      enlace: this.enlace().trim(),
      tipo_relacion: this.tipoRelacion(),
      origen: this.origen().trim(),
      proximo_seguimiento_nota: this.proximoSeguimientoNota().trim(),
    };

    if (segFecha) {
      payload.proximo_seguimiento_fecha = segFecha;
    } else if (hadSegFecha) {
      payload.clear_proximo_seguimiento_fecha = true;
    }

    this.save.emit(payload);
  }

  onClose() {
    this.close.emit();
  }
}
