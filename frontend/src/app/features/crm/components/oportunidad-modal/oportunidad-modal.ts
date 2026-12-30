import { Component, computed, effect, inject, input, output, signal } from '@angular/core';
import { CommonModule } from '@angular/common';
import { FormsModule } from '@angular/forms';
import {
  MotivoCierre,
  OportunidadEtapa,
  OportunidadRequest,
  OportunidadResponse,
  OportunidadUpdateRequest,
} from '../../data/oportunidad.model';
import { PersonaResponse } from '../../data/persona.model';
import { ProjectResponse } from '../../../proyectos/data/project.model';
import {
  getMotivosParaResultado,
  isOportunidadActiva,
  OPORTUNIDAD_ETAPA_OPTIONS,
  ORIGEN_SUGGESTIONS,
} from '../../utils/crm.util';
import { BackButtonService } from '../../../../core/platform/back-button.service';
import { LucideBriefcase, LucidePencil, LucideX } from '@lucide/angular';

@Component({
  selector: 'app-oportunidad-modal',
  imports: [CommonModule, FormsModule, LucideBriefcase, LucidePencil, LucideX],
  templateUrl: './oportunidad-modal.html',
})
export class OportunidadModal {
  private readonly backButtonService = inject(BackButtonService);

  isOpen = input<boolean>(false);
  mode = input<'create' | 'edit'>('create');
  initialData = input<OportunidadResponse | null>(null);
  personas = input<PersonaResponse[]>([]);
  proyectos = input<ProjectResponse[]>([]);
  lockedPersonaId = input<number | null>(null);
  isSubmitting = input<boolean>(false);

  save = output<OportunidadRequest & OportunidadUpdateRequest>();
  close = output<void>();

  private readonly _backBtnEffect = this.backButtonService.registerEffect(
    () => this.isOpen(),
    () => this.close.emit(),
    80,
  );

  protected readonly etapaOptions = OPORTUNIDAD_ETAPA_OPTIONS;
  protected readonly origenSuggestions = ORIGEN_SUGGESTIONS;

  personaId = signal<number>(0);
  proyectoId = signal<number | null>(null);
  titulo = signal('');
  etapa = signal<OportunidadEtapa>('exploracion');
  montoEstimado = signal<number>(0);
  origen = signal('');
  proximoSeguimientoFecha = signal('');
  proximoSeguimientoNota = signal('');
  motivoCierre = signal<MotivoCierre>('');
  aprendizajeCierre = signal('');
  notas = signal('');
  fechaInicio = signal('');
  fechaPropuesta = signal('');

  errorMessage = signal('');

  protected readonly availablePersonas = computed(() =>
    this.personas().filter((p) => !p.eliminado && !p.es_yo),
  );

  protected readonly availableProyectos = computed(() =>
    this.proyectos().filter((p) => !p.proyecto_padre_id),
  );

  protected readonly isCerrada = computed(() => !isOportunidadActiva(this.etapa()));
  protected readonly motivosDisponibles = computed(() => {
    const e = this.etapa();
    if (e === 'ganada' || e === 'perdida' || e === 'descartada') {
      return getMotivosParaResultado(e);
    }
    return [];
  });

  constructor() {
    effect(() => {
      if (this.isOpen()) {
        this.errorMessage.set('');
        const data = this.initialData();
        const m = this.mode();
        const locked = this.lockedPersonaId();

        if (m === 'edit' && data) {
          this.personaId.set(data.persona_id);
          this.proyectoId.set(data.proyecto_id ?? null);
          this.titulo.set(data.titulo || '');
          this.etapa.set(data.etapa || 'exploracion');
          this.montoEstimado.set(data.monto_estimado ?? 0);
          this.origen.set(data.origen || '');
          this.proximoSeguimientoFecha.set(data.proximo_seguimiento_fecha || '');
          this.proximoSeguimientoNota.set(data.proximo_seguimiento_nota || '');
          this.motivoCierre.set(data.motivo_cierre || '');
          this.aprendizajeCierre.set(data.aprendizaje_cierre || '');
          this.notas.set(data.notas || '');
          this.fechaInicio.set(data.fecha_inicio || '');
          this.fechaPropuesta.set(data.fecha_propuesta || '');
        } else {
          const defaultPersona = locked ?? this.availablePersonas()[0]?.id ?? 0;
          const personaObj = this.availablePersonas().find((p) => p.id === defaultPersona);
          this.personaId.set(defaultPersona);
          this.proyectoId.set(null);
          this.titulo.set('');
          this.etapa.set('exploracion');
          this.montoEstimado.set(0);
          this.origen.set(personaObj?.origen || '');
          this.proximoSeguimientoFecha.set('');
          this.proximoSeguimientoNota.set('');
          this.motivoCierre.set('');
          this.aprendizajeCierre.set('');
          this.notas.set('');
          this.fechaInicio.set('');
          this.fechaPropuesta.set('');
        }
      }
    });
  }

  onPersonaChange(idVal: number | string) {
    const num = Number(idVal);
    this.personaId.set(num);
    if (this.mode() === 'create' && !this.origen().trim()) {
      const p = this.availablePersonas().find((x) => x.id === num);
      if (p?.origen) {
        this.origen.set(p.origen);
      }
    }
  }

  onProyectoChange(val: string | number | null) {
    const num = Number(val);
    this.proyectoId.set(num > 0 ? num : null);
  }

  onSubmit() {
    const tit = this.titulo().trim();
    if (!tit) {
      this.errorMessage.set('El título de la oportunidad es obligatorio');
      return;
    }
    const pId = Number(this.personaId());
    if (!pId || pId <= 0) {
      this.errorMessage.set('Debes seleccionar un contacto');
      return;
    }
    const monto = Number(this.montoEstimado());
    if (Number.isNaN(monto) || monto < 0) {
      this.errorMessage.set('El monto estimado debe ser mayor o igual a 0');
      return;
    }

    const prev = this.mode() === 'edit' ? this.initialData() : null;
    const segFecha = this.proximoSeguimientoFecha().trim();
    const fProp = this.fechaPropuesta().trim();
    const fIni = this.fechaInicio().trim();
    const projId = this.proyectoId();

    const payload: OportunidadRequest & OportunidadUpdateRequest = {
      persona_id: pId,
      titulo: tit,
      etapa: this.etapa(),
      monto_estimado: Math.round(monto),
      origen: this.origen().trim(),
      proximo_seguimiento_nota: this.proximoSeguimientoNota().trim(),
      notas: this.notas().trim(),
      motivo_cierre: this.isCerrada() ? this.motivoCierre() : '',
      aprendizaje_cierre: this.aprendizajeCierre().trim(),
    };

    if (projId && projId > 0) {
      payload.proyecto_id = projId;
    } else if (prev?.proyecto_id) {
      payload.clear_proyecto_id = true;
    }

    if (segFecha) {
      payload.proximo_seguimiento_fecha = segFecha;
    } else if (prev?.proximo_seguimiento_fecha) {
      payload.clear_proximo_seguimiento_fecha = true;
    }

    if (fIni) {
      payload.fecha_inicio = fIni;
    }
    if (fProp) {
      payload.fecha_propuesta = fProp;
    } else if (prev?.fecha_propuesta) {
      payload.clear_fecha_propuesta = true;
    }

    this.save.emit(payload);
  }

  onClose() {
    this.close.emit();
  }
}
