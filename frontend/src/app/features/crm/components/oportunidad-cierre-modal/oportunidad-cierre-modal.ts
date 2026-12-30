import { Component, computed, effect, inject, input, output, signal } from '@angular/core';
import { CommonModule } from '@angular/common';
import { FormsModule } from '@angular/forms';
import { MotivoCierre, OportunidadResponse } from '../../data/oportunidad.model';
import { ProjectResponse } from '../../../proyectos/data/project.model';
import { getMotivosParaResultado } from '../../utils/crm.util';
import { BackButtonService } from '../../../../core/platform/back-button.service';
import { LucideCheckCircle2, LucideX, LucideXCircle, LucideBan } from '@lucide/angular';

export type ResultadoCierre = 'ganada' | 'perdida' | 'descartada';

export interface CierreOportunidadPayload {
  etapa: ResultadoCierre;
  motivo_cierre: MotivoCierre;
  aprendizaje_cierre: string;
  proyecto_id?: number | null;
  crear_proyecto?: boolean;
  nombre_proyecto?: string;
}

@Component({
  selector: 'app-oportunidad-cierre-modal',
  imports: [CommonModule, FormsModule, LucideCheckCircle2, LucideX, LucideXCircle, LucideBan],
  templateUrl: './oportunidad-cierre-modal.html',
})
export class OportunidadCierreModal {
  private readonly backButtonService = inject(BackButtonService);

  isOpen = input<boolean>(false);
  oportunidad = input<OportunidadResponse | null>(null);
  proyectos = input<ProjectResponse[]>([]);
  isSubmitting = input<boolean>(false);

  confirm = output<CierreOportunidadPayload>();
  close = output<void>();

  private readonly _backBtnEffect = this.backButtonService.registerEffect(
    () => this.isOpen(),
    () => this.close.emit(),
    85,
  );

  resultado = signal<ResultadoCierre>('ganada');
  motivo = signal<MotivoCierre>('');
  aprendizaje = signal('');
  proyectoMode = signal<'ninguno' | 'existente' | 'nuevo'>('ninguno');
  proyectoId = signal<number>(0);
  nuevoProyectoNombre = signal('');

  protected readonly motivos = computed(() => getMotivosParaResultado(this.resultado()));
  protected readonly availableProyectos = computed(() =>
    this.proyectos().filter((p) => !p.proyecto_padre_id),
  );

  constructor() {
    effect(() => {
      if (this.isOpen()) {
        const op = this.oportunidad();
        const initialResultado: ResultadoCierre =
          op?.etapa === 'perdida' || op?.etapa === 'descartada' ? op.etapa : 'ganada';
        this.resultado.set(initialResultado);
        this.motivo.set(op?.motivo_cierre || '');
        this.aprendizaje.set(op?.aprendizaje_cierre || '');
        if (op?.proyecto_id) {
          this.proyectoMode.set('existente');
          this.proyectoId.set(op.proyecto_id);
        } else {
          this.proyectoMode.set('ninguno');
          this.proyectoId.set(0);
        }
        this.nuevoProyectoNombre.set(op?.titulo || '');
      }
    });
  }

  setResultado(res: ResultadoCierre) {
    this.resultado.set(res);
    const valid = getMotivosParaResultado(res).some((m) => m.value === this.motivo());
    if (!valid) {
      this.motivo.set('');
    }
  }

  onSubmit() {
    const res = this.resultado();
    const payload: CierreOportunidadPayload = {
      etapa: res,
      motivo_cierre: this.motivo(),
      aprendizaje_cierre: this.aprendizaje().trim(),
    };

    if (res === 'ganada') {
      if (this.proyectoMode() === 'existente' && Number(this.proyectoId()) > 0) {
        payload.proyecto_id = Number(this.proyectoId());
      } else if (this.proyectoMode() === 'nuevo' && this.nuevoProyectoNombre().trim()) {
        payload.crear_proyecto = true;
        payload.nombre_proyecto = this.nuevoProyectoNombre().trim();
      }
    }

    this.confirm.emit(payload);
  }

  onClose() {
    this.close.emit();
  }
}
