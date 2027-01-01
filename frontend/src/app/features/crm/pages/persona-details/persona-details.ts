import { LoadingDirective } from '../../../../shared/directives/loading.directive';
import { Component, computed, effect, inject, signal } from '@angular/core';
import { CommonModule } from '@angular/common';
import { ActivatedRoute, Router, RouterLink } from '@angular/router';
import { toSignal } from '@angular/core/rxjs-interop';
import { FormsModule } from '@angular/forms';
import { switchMap } from 'rxjs';
import { PersonaService } from '../../data/persona.service';
import { EmpresaService } from '../../data/empresa.service';
import { InteraccionService } from '../../data/interaccion.service';
import { OportunidadService } from '../../data/oportunidad.service';
import { ProjectService } from '../../../proyectos/data/project.service';
import { TaskService } from '../../../tareas/data/task.service';
import { Task } from '../../../tareas/data/task.model';
import { ToastService } from '../../../../shared/services/toast.service';
import { PersonaUpdateRequest } from '../../data/persona.model';
import {
  InteraccionRequest,
  InteraccionResponse,
  InteraccionTipo,
} from '../../data/interaccion.model';
import {
  OportunidadEtapa,
  OportunidadRequest,
  OportunidadResponse,
  OportunidadUpdateRequest,
} from '../../data/oportunidad.model';
import { PersonaModal } from '../../components/persona-modal/persona-modal';
import { ConfirmModal } from '../../../../shared/ui/confirm-modal/confirm-modal';
import { InteraccionModal } from '../../components/interaccion-modal/interaccion-modal';
import { OportunidadModal } from '../../components/oportunidad-modal/oportunidad-modal';
import {
  CierreOportunidadPayload,
  OportunidadCierreModal,
} from '../../components/oportunidad-cierre-modal/oportunidad-cierre-modal';
import {
  formatCLP,
  formatDiasSinContacto,
  fromDateTimeLocalValue,
  getEtapaOportunidadMeta,
  getInitials,
  getInteraccionTipoMeta,
  getMotivoCierreLabel,
  getSeguimientoInfo,
  getTipoRelacionMeta,
  INTERACCION_TIPO_OPTIONS,
  isOportunidadActiva,
  safeExternalUrl,
  toDateTimeLocalValue,
} from '../../utils/crm.util';
import {
  LucideArrowLeft,
  LucidePencil,
  LucideTrash2,
  LucideCalendar,
  LucideTag,
  LucideInfo,
  LucideMessageSquare,
  LucidePlus,
  LucideArrowRight,
  LucideClock,
  LucideBuilding2,
  LucideMail,
  LucidePhone,
  LucideExternalLink,
  LucideCheck,
  LucideCopy,
  LucideBriefcase,
  LucideCheckCircle2,
  LucideFolder,
  LucideListTodo,
} from '@lucide/angular';
import { getErrorMessage } from '../../../../shared/utils/http-error.util';

@Component({
  selector: 'app-persona-details',
  imports: [
    LoadingDirective,
    CommonModule,
    RouterLink,
    FormsModule,
    PersonaModal,
    ConfirmModal,
    InteraccionModal,
    OportunidadModal,
    OportunidadCierreModal,
    LucideArrowLeft,
    LucidePencil,
    LucideTrash2,
    LucideCalendar,
    LucideTag,
    LucideInfo,
    LucideMessageSquare,
    LucidePlus,
    LucideArrowRight,
    LucideClock,
    LucideBuilding2,
    LucideMail,
    LucidePhone,
    LucideExternalLink,
    LucideCheck,
    LucideCopy,
    LucideBriefcase,
    LucideCheckCircle2,
    LucideFolder,
    LucideListTodo,
  ],
  templateUrl: './persona-details.html',
  styleUrl: './persona-details.css',
})
export class PersonaDetails {
  private readonly route = inject(ActivatedRoute);
  private readonly router = inject(Router);
  private readonly personaService = inject(PersonaService);
  private readonly empresaService = inject(EmpresaService);
  private readonly interaccionService = inject(InteraccionService);
  private readonly oportunidadService = inject(OportunidadService);
  private readonly projectService = inject(ProjectService);
  private readonly taskService = inject(TaskService);
  private readonly toast = inject(ToastService);

  private readonly paramMap = toSignal(this.route.paramMap);
  protected readonly id = () => this.paramMap()?.get('id') ?? null;
  protected readonly personaIdNumber = () => Number(this.id());

  // Resources
  protected readonly personaResource = this.personaService.getPersonaById(this.id);
  protected readonly interaccionesResource = this.interaccionService.getInteraccionesByPersonaId(
    this.id,
  );
  protected readonly oportunidadesResource = this.oportunidadService.getOportunidadesByPersonaId(
    this.id,
  );
  protected readonly personaProyectosResource = this.projectService.getProjectsByPersonaId(this.id);
  protected readonly personaTareasResource = this.taskService.getTasksByPersonaId(this.id);
  protected readonly projectsResource = this.projectService.projectsResource;

  protected readonly tareasPendientes = computed(() => {
    const items = this.personaTareasResource?.error()
      ? []
      : (this.personaTareasResource?.value() ?? []);
    return items.filter((t) => t.estado !== 'Terminado' && t.estado !== 'Completado');
  });

  protected readonly tareasBloqueadas = computed(() =>
    this.tareasPendientes().filter((t) => (t.estado || '').toLowerCase() === 'bloqueado'),
  );

  protected readonly tareasCompletadasCount = computed(() => {
    const items = this.personaTareasResource?.error()
      ? []
      : (this.personaTareasResource?.value() ?? []);
    return items.filter((t) => t.estado === 'Terminado' || t.estado === 'Completado').length;
  });

  // Compatibilidad con enlaces antiguos al perfil propio (`es_yo`): redirige a /bitacora.
  private readonly _redirectOwnProfileEffect = effect(() => {
    const p = this.personaResource?.error() ? undefined : this.personaResource?.value();
    if (p?.es_yo) {
      void this.router.navigate(['/bitacora'], { replaceUrl: true });
    }
  });

  protected readonly interaccionTipoOptions = INTERACCION_TIPO_OPTIONS;

  // Derived commercial metadata
  protected readonly initials = computed(() => getInitials(this.personaResource?.value()?.nombre));
  protected readonly tipoRelacionMeta = computed(() =>
    getTipoRelacionMeta(this.personaResource?.value()?.tipo_relacion),
  );
  protected readonly seguimientoInfo = computed(() =>
    getSeguimientoInfo(this.personaResource?.value()?.proximo_seguimiento_fecha),
  );
  protected readonly ultimoContactoLabel = computed(() =>
    formatDiasSinContacto(this.personaResource?.value()?.dias_sin_contacto),
  );
  protected readonly safeEnlace = computed(() =>
    safeExternalUrl(this.personaResource?.value()?.enlace),
  );

  // Quick follow-up inline editor
  showSeguimientoForm = signal(false);
  seguimientoFechaInput = signal('');
  seguimientoNotaInput = signal('');
  isSavingSeguimiento = signal(false);

  // Edit Persona Modal signals
  showEditModal = signal(false);
  isSubmittingEdit = signal(false);

  // Delete Persona Modal signals
  showDeleteModal = signal(false);
  isDeleting = signal(false);

  // Interactions filter & add signals
  interaccionFilter = signal<'todas' | InteraccionTipo>('todas');
  showAddInteraccion = signal(false);
  nuevaInteraccionTexto = signal('');
  nuevaInteraccionTipo = signal<InteraccionTipo>('otro');
  nuevaInteraccionFecha = signal('');
  isSubmittingInteraccion = signal(false);

  // Right-hand Side Drawer Detail Modal signals
  selectedInteraccion = signal<InteraccionResponse | null>(null);
  showDetailDrawer = signal(false);

  // Oportunidades de este contacto
  showOportunidadModal = signal(false);
  oportunidadModalMode = signal<'create' | 'edit'>('create');
  editingOportunidad = signal<OportunidadResponse | null>(null);
  isSavingOportunidad = signal(false);

  showCierreOportunidadModal = signal(false);
  closingOportunidad = signal<OportunidadResponse | null>(null);
  isClosingOportunidad = signal(false);

  getEtapaMeta(etapa: OportunidadEtapa) {
    return getEtapaOportunidadMeta(etapa);
  }

  isOpActiva(etapa: OportunidadEtapa) {
    return isOportunidadActiva(etapa);
  }

  getMotivoLabel(motivo?: string | null) {
    return getMotivoCierreLabel(motivo);
  }

  formatMonto(monto?: number | null) {
    return formatCLP(monto);
  }

  getDiasEsperando(task: Task): number {
    const ref = task.fecha_actualizacion || task.fecha_creacion;
    if (!ref) return 0;
    const parsed = new Date(ref);
    if (Number.isNaN(parsed.getTime())) return 0;
    return Math.max(0, Math.floor((Date.now() - parsed.getTime()) / (1000 * 60 * 60 * 24)));
  }

  openCreateOportunidad() {
    this.oportunidadModalMode.set('create');
    this.editingOportunidad.set(null);
    this.showOportunidadModal.set(true);
  }

  openEditOportunidad(op: OportunidadResponse) {
    this.oportunidadModalMode.set('edit');
    this.editingOportunidad.set(op);
    this.showOportunidadModal.set(true);
  }

  closeOportunidadModal() {
    this.showOportunidadModal.set(false);
    this.editingOportunidad.set(null);
  }

  saveOportunidad(payload: OportunidadRequest & OportunidadUpdateRequest) {
    this.isSavingOportunidad.set(true);
    const editing = this.editingOportunidad();
    const obs =
      this.oportunidadModalMode() === 'edit' && editing
        ? this.oportunidadService.updateOportunidad(editing.id, payload)
        : this.oportunidadService.createOportunidad({
            ...payload,
            persona_id: this.personaIdNumber(),
          });

    obs.subscribe({
      next: () => {
        this.isSavingOportunidad.set(false);
        this.closeOportunidadModal();
        this.oportunidadesResource?.reload();
        this.oportunidadService.reload();
        this.toast.success(
          this.oportunidadModalMode() === 'edit' ? 'Oportunidad actualizada' : 'Oportunidad creada',
        );
      },
      error: (err) => {
        this.isSavingOportunidad.set(false);
        this.toast.error(getErrorMessage(err, 'Error al guardar la oportunidad'));
      },
    });
  }

  openCierreOportunidad(op: OportunidadResponse) {
    this.closingOportunidad.set(op);
    this.showCierreOportunidadModal.set(true);
  }

  closeCierreOportunidad() {
    this.showCierreOportunidadModal.set(false);
    this.closingOportunidad.set(null);
  }

  confirmCierreOportunidad(payload: CierreOportunidadPayload) {
    const op = this.closingOportunidad();
    if (!op) return;

    this.isClosingOportunidad.set(true);
    const buildUpdate = (proyectoId?: number | null): OportunidadUpdateRequest => ({
      etapa: payload.etapa,
      motivo_cierre: payload.motivo_cierre,
      aprendizaje_cierre: payload.aprendizaje_cierre,
      clear_proximo_seguimiento_fecha: true,
      proximo_seguimiento_nota: '',
      ...(proyectoId ? { proyecto_id: proyectoId } : {}),
    });

    const req$ =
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
                this.personaProyectosResource?.reload();
                return this.oportunidadService.updateOportunidad(
                  op.id,
                  buildUpdate(createdProject.id),
                );
              }),
            )
        : this.oportunidadService.updateOportunidad(op.id, buildUpdate(payload.proyecto_id));

    req$.subscribe({
      next: () => {
        this.isClosingOportunidad.set(false);
        this.closeCierreOportunidad();
        this.oportunidadesResource?.reload();
        this.oportunidadService.reload();
        this.toast.success('Cierre y aprendizaje registrados');
      },
      error: (err) => {
        this.isClosingOportunidad.set(false);
        this.toast.error(getErrorMessage(err, 'Error al cerrar la oportunidad'));
      },
    });
  }

  getInteraccionMeta(tipo?: InteraccionTipo) {
    return getInteraccionTipoMeta(tipo);
  }

  getFilteredInteracciones(items: InteraccionResponse[]): InteraccionResponse[] {
    if (!items) return [];
    const filter = this.interaccionFilter();
    if (filter === 'todas') return items;
    return items.filter((item) => (item.tipo ?? 'otro') === filter);
  }

  copyValue(label: string, value?: string | null) {
    const clean = value?.trim();
    if (!clean || !navigator?.clipboard) return;
    navigator.clipboard.writeText(clean).then(() => {
      this.toast.success(`${label} copiado`);
    });
  }

  getEntornoBadgeClass(entorno?: string): string {
    if (!entorno) {
      return 'bg-surface-border/50 text-text-muted border-surface-border';
    }

    const val = entorno.toLowerCase().trim();
    if (
      val.includes('trabajo') ||
      val.includes('work') ||
      val.includes('laboral') ||
      val.includes('oficina')
    ) {
      return 'bg-info/15 text-info-text border-info/30';
    }
    if (
      val.includes('cliente') ||
      val.includes('empresa') ||
      val.includes('negocio') ||
      val.includes('b2b')
    ) {
      return 'bg-insight/15 text-insight-text border-insight/30';
    }
    if (val.includes('familia') || val.includes('pareja') || val.includes('hogar')) {
      return 'bg-personal/15 text-personal-text border-personal/30';
    }
    if (val.includes('amigo') || val.includes('amistad') || val.includes('social')) {
      return 'bg-positive/15 text-positive-text border-positive/30';
    }
    if (
      val.includes('inver') ||
      val.includes('finanza') ||
      val.includes('socio') ||
      val.includes('partner')
    ) {
      return 'bg-warning/15 text-warning-text border-warning/30';
    }
    if (
      val.includes('universidad') ||
      val.includes('estudio') ||
      val.includes('mentor') ||
      val.includes('profe')
    ) {
      return 'bg-learning/15 text-learning-text border-learning/30';
    }

    return 'bg-primary/15 text-primary-text border-primary/30';
  }

  // --- INLINE SEGUIMIENTO ---
  openSeguimientoForm() {
    const p = this.personaResource?.value();
    this.seguimientoFechaInput.set(p?.proximo_seguimiento_fecha || '');
    this.seguimientoNotaInput.set(p?.proximo_seguimiento_nota || '');
    this.showSeguimientoForm.set(true);
  }

  closeSeguimientoForm() {
    this.showSeguimientoForm.set(false);
  }

  saveSeguimiento() {
    const pId = this.personaIdNumber();
    if (!pId) return;

    const fecha = this.seguimientoFechaInput().trim();
    const nota = this.seguimientoNotaInput().trim();
    const payload: PersonaUpdateRequest = {
      proximo_seguimiento_nota: nota,
    };
    if (fecha) {
      payload.proximo_seguimiento_fecha = fecha;
    } else {
      payload.clear_proximo_seguimiento_fecha = true;
    }

    this.isSavingSeguimiento.set(true);
    this.personaService.updatePersona(pId, payload).subscribe({
      next: () => {
        this.toast.success('Seguimiento actualizado');
        this.isSavingSeguimiento.set(false);
        this.showSeguimientoForm.set(false);
        this.personaResource?.reload();
        this.personaService.reload();
      },
      error: (err) => {
        this.isSavingSeguimiento.set(false);
        this.toast.error(getErrorMessage(err, 'Error al actualizar el seguimiento'));
      },
    });
  }

  clearSeguimiento() {
    const pId = this.personaIdNumber();
    if (!pId) return;

    this.isSavingSeguimiento.set(true);
    this.personaService
      .updatePersona(pId, {
        clear_proximo_seguimiento_fecha: true,
        proximo_seguimiento_nota: '',
      })
      .subscribe({
        next: () => {
          this.toast.success('Seguimiento completado');
          this.isSavingSeguimiento.set(false);
          this.showSeguimientoForm.set(false);
          this.personaResource?.reload();
          this.personaService.reload();
        },
        error: (err) => {
          this.isSavingSeguimiento.set(false);
          this.toast.error(getErrorMessage(err, 'Error al limpiar el seguimiento'));
        },
      });
  }

  // --- EDIT PERSONA ---
  openEditModal() {
    this.showEditModal.set(true);
  }

  closeEditModal() {
    this.showEditModal.set(false);
  }

  onEmpresaUpdated() {
    this.personaResource?.reload();
    this.personaService.reload();
    this.empresaService.reload();
  }

  saveEditPersona(payload: PersonaUpdateRequest) {
    this.isSubmittingEdit.set(true);

    this.personaService.updatePersona(this.personaIdNumber(), payload).subscribe({
      next: () => {
        this.toast.success('Perfil actualizado correctamente');
        this.isSubmittingEdit.set(false);
        this.closeEditModal();
        this.personaResource?.reload();
        this.personaService.reload();
        this.empresaService.reload();
      },
      error: (err) => {
        this.isSubmittingEdit.set(false);
        const errorMsg = getErrorMessage(err, 'Error al actualizar el perfil');
        this.toast.error(errorMsg);
      },
    });
  }

  // --- DELETE PERSONA ---
  openDeleteModal() {
    this.showDeleteModal.set(true);
  }

  closeDeleteModal() {
    this.showDeleteModal.set(false);
  }

  confirmDeletePersona() {
    this.isDeleting.set(true);

    this.personaService.deletePersona(this.personaIdNumber()).subscribe({
      next: () => {
        this.toast.success('Persona eliminada del CRM');
        this.isDeleting.set(false);
        this.closeDeleteModal();
        this.personaService.reload();
        this.router.navigate(['/crm']);
      },
      error: (err) => {
        this.isDeleting.set(false);
        const errorMsg = getErrorMessage(err, 'Error al eliminar la persona');
        this.toast.error(errorMsg);
      },
    });
  }

  // --- ADD INTERACCIÓN ---
  toggleAddInteraccion() {
    const next = !this.showAddInteraccion();
    if (next) {
      this.nuevaInteraccionFecha.set(toDateTimeLocalValue());
    }
    this.showAddInteraccion.set(next);
  }

  createInteraccion() {
    const text = this.nuevaInteraccionTexto().trim();
    const pId = this.personaIdNumber();
    if (!text || !pId) return;

    const payload: InteraccionRequest = {
      interaccion: text,
      tipo: this.nuevaInteraccionTipo(),
    };
    const isoFecha = fromDateTimeLocalValue(this.nuevaInteraccionFecha());
    if (isoFecha) {
      payload.fecha_interaccion = isoFecha;
    }

    this.isSubmittingInteraccion.set(true);
    this.interaccionService.createInteraccion(pId, payload).subscribe({
      next: () => {
        this.toast.success('Interacción registrada');
        this.nuevaInteraccionTexto.set('');
        this.nuevaInteraccionTipo.set('otro');
        this.nuevaInteraccionFecha.set('');
        this.isSubmittingInteraccion.set(false);
        this.showAddInteraccion.set(false);
        this.interaccionesResource?.reload();
        this.personaResource?.reload();
        this.personaService.reload();
      },
      error: (err) => {
        this.isSubmittingInteraccion.set(false);
        const errorMsg = getErrorMessage(err, 'Error al registrar interacción');
        this.toast.error(errorMsg);
      },
    });
  }

  // --- RIGHT DRAWER MODAL ---
  openInteraccionDetail(item: InteraccionResponse) {
    this.selectedInteraccion.set(item);
    this.showDetailDrawer.set(true);
  }

  closeInteraccionDetail() {
    this.showDetailDrawer.set(false);
    this.selectedInteraccion.set(null);
  }

  onInteraccionChanged() {
    this.interaccionesResource?.reload();
    this.personaResource?.reload();
    this.personaService.reload();
  }
}
