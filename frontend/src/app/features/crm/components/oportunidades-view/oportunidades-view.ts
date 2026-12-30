import { Component, computed, inject, input, signal } from '@angular/core';
import { CommonModule } from '@angular/common';
import { FormsModule } from '@angular/forms';
import { RouterLink } from '@angular/router';
import { switchMap } from 'rxjs';
import { OportunidadService } from '../../data/oportunidad.service';
import {
  OportunidadEtapa,
  OportunidadRequest,
  OportunidadResponse,
  OportunidadUpdateRequest,
} from '../../data/oportunidad.model';
import { PersonaResponse } from '../../data/persona.model';
import { ProjectService } from '../../../proyectos/data/project.service';
import { ToastService } from '../../../../shared/services/toast.service';
import { ConfirmModal } from '../../../../shared/ui/confirm-modal/confirm-modal';
import { OportunidadModal } from '../oportunidad-modal/oportunidad-modal';
import {
  CierreOportunidadPayload,
  OportunidadCierreModal,
} from '../oportunidad-cierre-modal/oportunidad-cierre-modal';
import {
  esOportunidadEnfriandose,
  formatCLP,
  getEtapaOportunidadMeta,
  getMotivoCierreLabel,
  getSeguimientoInfo,
  isOportunidadActiva,
  OPORTUNIDAD_ETAPA_OPTIONS,
} from '../../utils/crm.util';
import {
  LucideBriefcase,
  LucideCheckCircle2,
  LucideClock,
  LucideFolder,
  LucidePencil,
  LucidePlus,
  LucideSearch,
  LucideTrash2,
} from '@lucide/angular';
import { getErrorMessage } from '../../../../shared/utils/http-error.util';

export type OportunidadFilter = 'activas' | 'todas' | 'alertas' | OportunidadEtapa;

@Component({
  selector: 'app-oportunidades-view',
  imports: [
    CommonModule,
    FormsModule,
    RouterLink,
    OportunidadModal,
    OportunidadCierreModal,
    ConfirmModal,
    LucideBriefcase,
    LucideCheckCircle2,
    LucideClock,
    LucideFolder,
    LucidePencil,
    LucidePlus,
    LucideSearch,
    LucideTrash2,
  ],
  templateUrl: './oportunidades-view.html',
})
export class OportunidadesView {
  private readonly oportunidadService = inject(OportunidadService);
  private readonly projectService = inject(ProjectService);
  private readonly toast = inject(ToastService);

  personas = input<PersonaResponse[]>([]);

  protected readonly oportunidadesResource = this.oportunidadService.oportunidadesResource;
  protected readonly projectsResource = this.projectService.projectsResource;
  protected readonly etapaOptions = OPORTUNIDAD_ETAPA_OPTIONS;

  activeFilter = signal<OportunidadFilter>('activas');
  searchQuery = signal('');

  // Create/Edit modal
  showModal = signal(false);
  modalMode = signal<'create' | 'edit'>('create');
  editingOportunidad = signal<OportunidadResponse | null>(null);
  isSubmitting = signal(false);

  // Close / post-mortem modal
  showCierreModal = signal(false);
  closingOportunidad = signal<OportunidadResponse | null>(null);
  isClosing = signal(false);

  // Delete confirm modal
  showDeleteModal = signal(false);
  deletingOportunidad = signal<OportunidadResponse | null>(null);
  isDeleting = signal(false);

  protected readonly kpis = computed(() => {
    const items = this.oportunidadesResource.error()
      ? []
      : this.oportunidadesResource.value() || [];
    const activas = items.filter((o) => isOportunidadActiva(o.etapa));
    const propuestas = activas.filter((o) => o.etapa === 'propuesta_enviada');
    const ganadas = items.filter((o) => o.etapa === 'ganada');
    const perdidas = items.filter((o) => o.etapa === 'perdida' || o.etapa === 'descartada');
    const alertas = activas.filter((o) => {
      const seg = getSeguimientoInfo(o.proximo_seguimiento_fecha);
      return seg?.urgencia === 'vencido' || seg?.urgencia === 'hoy' || esOportunidadEnfriandose(o);
    });
    const cerradas = ganadas.length + perdidas.length;
    const tasaCierrePct = cerradas > 0 ? Math.round((ganadas.length / cerradas) * 100) : null;

    return {
      total: items.length,
      activasCount: activas.length,
      pipelineMonto: activas.reduce((acc, o) => acc + (o.monto_estimado || 0), 0),
      propuestasCount: propuestas.length,
      propuestasMonto: propuestas.reduce((acc, o) => acc + (o.monto_estimado || 0), 0),
      alertasCount: alertas.length,
      ganadasCount: ganadas.length,
      ganadasMonto: ganadas.reduce((acc, o) => acc + (o.monto_estimado || 0), 0),
      perdidasCount: perdidas.length,
      tasaCierrePct,
    };
  });

  reload() {
    this.oportunidadService.reload();
  }

  openCreateModal() {
    this.modalMode.set('create');
    this.editingOportunidad.set(null);
    this.showModal.set(true);
  }

  openEditModal(op: OportunidadResponse) {
    this.modalMode.set('edit');
    this.editingOportunidad.set(op);
    this.showModal.set(true);
  }

  closeModal() {
    this.showModal.set(false);
    this.editingOportunidad.set(null);
  }

  handleSave(payload: OportunidadRequest & OportunidadUpdateRequest) {
    this.isSubmitting.set(true);
    const editing = this.editingOportunidad();

    const obs =
      this.modalMode() === 'edit' && editing
        ? this.oportunidadService.updateOportunidad(editing.id, payload)
        : this.oportunidadService.createOportunidad(payload);

    obs.subscribe({
      next: () => {
        this.isSubmitting.set(false);
        this.closeModal();
        this.reload();
        this.toast.success(
          this.modalMode() === 'edit' ? 'Oportunidad actualizada' : 'Oportunidad creada',
        );
      },
      error: (err) => {
        this.isSubmitting.set(false);
        this.toast.error(getErrorMessage(err, 'Error al guardar la oportunidad'));
      },
    });
  }

  openCierreModal(op: OportunidadResponse) {
    this.closingOportunidad.set(op);
    this.showCierreModal.set(true);
  }

  closeCierreModal() {
    this.showCierreModal.set(false);
    this.closingOportunidad.set(null);
  }

  handleCierre(payload: CierreOportunidadPayload) {
    const op = this.closingOportunidad();
    if (!op) return;

    this.isClosing.set(true);

    const buildUpdate = (proyectoId?: number | null): OportunidadUpdateRequest => ({
      etapa: payload.etapa,
      motivo_cierre: payload.motivo_cierre,
      aprendizaje_cierre: payload.aprendizaje_cierre,
      clear_proximo_seguimiento_fecha: true,
      proximo_seguimiento_nota: '',
      ...(proyectoId ? { proyecto_id: proyectoId } : {}),
    });

    const request$ =
      payload.etapa === 'ganada' && payload.crear_proyecto && payload.nombre_proyecto
        ? this.projectService
            .createProject({
              nombre: payload.nombre_proyecto,
              descripcion:
                op.notas || `Proyecto originado desde oportunidad con ${op.persona_nombre}`,
              comentario: '',
              por_que: `Oportunidad ganada con ${op.persona_nombre}`,
              para_que: 'Entrega comercial freelance',
              criterio_finalizacion: 'Entregado y cobrado',
              prioridad: 'Media',
              estado: 'Pendiente',
              persona_id: op.persona_id,
            })
            .pipe(
              switchMap((createdProject) => {
                this.projectService.reload();
                return this.oportunidadService.updateOportunidad(
                  op.id,
                  buildUpdate(createdProject.id),
                );
              }),
            )
        : this.oportunidadService.updateOportunidad(op.id, buildUpdate(payload.proyecto_id));

    request$.subscribe({
      next: () => {
        this.isClosing.set(false);
        this.closeCierreModal();
        this.reload();
        this.toast.success('Cierre y aprendizaje registrados');
      },
      error: (err) => {
        this.isClosing.set(false);
        this.toast.error(getErrorMessage(err, 'Error al cerrar la oportunidad'));
      },
    });
  }

  openDeleteModal(op: OportunidadResponse) {
    this.deletingOportunidad.set(op);
    this.showDeleteModal.set(true);
  }

  closeDeleteModal() {
    this.showDeleteModal.set(false);
    this.deletingOportunidad.set(null);
  }

  confirmDelete() {
    const op = this.deletingOportunidad();
    if (!op) return;

    this.isDeleting.set(true);
    this.oportunidadService.deleteOportunidad(op.id).subscribe({
      next: () => {
        this.isDeleting.set(false);
        this.closeDeleteModal();
        this.reload();
        this.toast.success('Oportunidad eliminada');
      },
      error: (err) => {
        this.isDeleting.set(false);
        this.toast.error(getErrorMessage(err, 'Error al eliminar la oportunidad'));
      },
    });
  }

  getFiltered(items: OportunidadResponse[]): OportunidadResponse[] {
    if (!items) return [];

    const filter = this.activeFilter();
    let list = items;
    if (filter === 'activas') {
      list = list.filter((o) => isOportunidadActiva(o.etapa));
    } else if (filter === 'alertas') {
      list = list.filter((o) => {
        if (!isOportunidadActiva(o.etapa)) return false;
        const seg = getSeguimientoInfo(o.proximo_seguimiento_fecha);
        return (
          seg?.urgencia === 'vencido' || seg?.urgencia === 'hoy' || esOportunidadEnfriandose(o)
        );
      });
    } else if (filter !== 'todas') {
      list = list.filter((o) => o.etapa === filter);
    }

    const q = this.searchQuery().trim().toLowerCase();
    if (q) {
      list = list.filter(
        (o) =>
          o.titulo.toLowerCase().includes(q) ||
          o.persona_nombre.toLowerCase().includes(q) ||
          o.persona_organizacion?.toLowerCase().includes(q) ||
          o.origen?.toLowerCase().includes(q) ||
          o.aprendizaje_cierre?.toLowerCase().includes(q) ||
          getMotivoCierreLabel(o.motivo_cierre).toLowerCase().includes(q),
      );
    }

    return list;
  }

  getEtapaMeta(etapa: OportunidadEtapa) {
    return getEtapaOportunidadMeta(etapa);
  }

  isActiva(etapa: OportunidadEtapa) {
    return isOportunidadActiva(etapa);
  }

  isEnfriandose(op: OportunidadResponse) {
    return esOportunidadEnfriandose(op);
  }

  getSeguimiento(fecha?: string | null) {
    return getSeguimientoInfo(fecha);
  }

  getMotivoLabel(motivo?: string | null) {
    return getMotivoCierreLabel(motivo);
  }

  formatMonto(monto?: number | null) {
    return formatCLP(monto);
  }
}
