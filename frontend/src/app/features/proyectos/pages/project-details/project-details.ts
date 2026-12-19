import { LoadingDirective } from '../../../../shared/directives/loading.directive';
import {
  ChangeDetectionStrategy,
  Component,
  computed,
  DestroyRef,
  effect,
  inject,
  signal,
} from '@angular/core';
import { ActivatedRoute, Router } from '@angular/router';
import { takeUntilDestroyed, toSignal } from '@angular/core/rxjs-interop';
import { ProjectService } from '../../data/project.service';
import { TAREAS_AUTOFETCH_MS, TaskService } from '../../../tareas/data/task.service';
import { NotaService } from '../../../notas/data/nota.service';
import { DocumentoService } from '../../data/documento.service';
import { ActividadService } from '../../../actividad/data/actividad.service';
import { PronosticoService } from '../../data/pronostico.service';
import { ToastService } from '../../../../shared/services/toast.service';
import { ProjectRequest, ProjectResponse } from '../../data/project.model';
import { ProjectHeader } from '../../components/project-header/project-header';
import { SubprojectsTab } from '../../components/subprojects-tab/subprojects-tab';
import { TasksTab } from '../../components/tasks-tab/tasks-tab';
import { NotesTab } from '../../components/notes-tab/notes-tab';
import { ProjectDocuments } from '../../components/project-documents/project-documents';
import { ActivityTab } from '../../components/activity-tab/activity-tab';
import {
  ProjectEditSubmit,
  ProjectModal,
  ProjectModalSubmit,
} from '../../components/project-modal/project-modal';
import { ConfirmModal } from '../../../../shared/ui/confirm-modal/confirm-modal';
import {
  LucideListTodo,
  LucideFileText,
  LucideLayers,
  LucideBookOpen,
  LucideHistory,
} from '@lucide/angular';
import { getErrorMessage } from '../../../../shared/utils/http-error.util';
import { registrarAutorefresco } from '../../../../shared/utils/auto-refresh.util';
import { contenidoRetrospectiva, RespuestasRetrospectiva } from '../../utils/retrospectiva.util';

export type ProjectTabId = 'subproyectos' | 'tareas' | 'notas' | 'documentos' | 'actividad';

interface ProjectTab {
  id: ProjectTabId;
  label: string;
}

interface ProjectTabConfig {
  isLoading: () => boolean;
  error: () => unknown;
  reload: () => void;
  count?: () => number | null;
}

@Component({
  selector: 'app-project-details',
  imports: [
    LoadingDirective,
    ProjectHeader,
    SubprojectsTab,
    TasksTab,
    NotesTab,
    ProjectDocuments,
    ActivityTab,
    ProjectModal,
    ConfirmModal,
    LucideListTodo,
    LucideFileText,
    LucideLayers,
    LucideBookOpen,
    LucideHistory,
  ],
  templateUrl: './project-details.html',
  styleUrl: './project-details.css',
  changeDetection: ChangeDetectionStrategy.OnPush,
})
export class ProjectDetails {
  private readonly route = inject(ActivatedRoute);
  private readonly router = inject(Router);
  private readonly destroyRef = inject(DestroyRef);
  private readonly projectService = inject(ProjectService);
  private readonly taskService = inject(TaskService);
  private readonly notaService = inject(NotaService);
  private readonly documentoService = inject(DocumentoService);
  private readonly actividadService = inject(ActividadService);
  private readonly pronosticoService = inject(PronosticoService);
  private readonly toast = inject(ToastService);

  private readonly paramMap = toSignal(this.route.paramMap);
  protected readonly id = () => this.paramMap()?.get('id') ?? null;
  protected readonly projectIdNumber = () => Number(this.id());

  // Resources
  protected readonly projectResource = this.projectService.getProjectById(this.id);
  protected readonly subproyectosResource = this.projectService.getSubproyectos(this.id);
  protected readonly tasksResource = this.taskService.getTasksByProyectoId(this.id);
  protected readonly notasResource = this.notaService.getNotasByProyectoId(this.id);
  protected readonly documentosResource = this.documentoService.getDocumentosByProyectoId(this.id);
  protected readonly pronosticoResource = this.pronosticoService.getPronosticoProyecto(this.id);
  protected readonly isReloadingTasks = computed(
    () => !!(this.tasksResource?.isLoading() || this.pronosticoResource?.isLoading()),
  );
  private readonly autofetchTareas = registrarAutorefresco(
    () => this.refrescarTareas(),
    TAREAS_AUTOFETCH_MS,
    {
      puedeRefrescar: () => !!this.id() && !!this.tasksResource && !this.tasksResource.isLoading(),
    },
  );
  private readonly _reiniciarAutofetchPorProyecto = effect(() => {
    this.id();
    this.autofetchTareas.reiniciar();
  });
  protected readonly actividadLimit = signal(30);
  protected readonly actividadResource = this.actividadService.getActividadProyecto(
    this.id,
    this.actividadLimit,
  );
  /** Si llegó el límite completo puede haber más (el backend acepta hasta 100). */
  protected readonly hayMasActividad = computed(
    () =>
      (this.actividadResource?.value()?.length ?? 0) >= this.actividadLimit() &&
      this.actividadLimit() < 100,
  );

  // Tabs
  readonly tabs: readonly ProjectTab[] = [
    { id: 'subproyectos', label: 'Subproyectos' },
    { id: 'tareas', label: 'Tareas' },
    { id: 'notas', label: 'Notas' },
    { id: 'documentos', label: 'Documentos' },
    { id: 'actividad', label: 'Actividad' },
  ];

  activeTab = signal<ProjectTabId>('tareas');

  private readonly tabConfig: Record<ProjectTabId, ProjectTabConfig> = {
    subproyectos: {
      isLoading: () => this.subproyectosResource?.isLoading() ?? false,
      error: () => this.subproyectosResource?.error(),
      reload: () => this.subproyectosResource?.reload(),
      count: () => this.resourceCount(this.subproyectosResource),
    },
    tareas: {
      isLoading: () => this.tasksResource?.isLoading() ?? false,
      error: () => this.tasksResource?.error(),
      reload: () => this.reloadTasks(),
      count: () => this.resourceCount(this.tasksResource),
    },
    notas: {
      isLoading: () =>
        (this.notasResource?.isLoading() ?? false) || (this.tasksResource?.isLoading() ?? false),
      error: () => this.notasResource?.error() || this.tasksResource?.error(),
      reload: () => {
        this.notasResource?.reload();
        this.tasksResource?.reload();
      },
      count: () => this.resourceCount(this.notasResource),
    },
    documentos: {
      // Cada subpestaña gestiona su carga y sus errores.
      isLoading: () => false,
      error: () => undefined,
      reload: () => this.documentosResource?.reload(),
      count: () => this.resourceCount(this.documentosResource),
    },
    actividad: {
      isLoading: () => this.actividadResource?.isLoading() ?? false,
      error: () => this.actividadResource?.error(),
      reload: () => this.actividadResource?.reload(),
    },
  };

  protected readonly isViewLoading = computed(() => {
    if (this.projectResource?.isLoading()) return true;
    if (this.projectResource?.error()) return false;
    return this.tabConfig[this.activeTab()].isLoading();
  });

  protected readonly activeTabError = computed(() => this.tabConfig[this.activeTab()].error());

  protected tabCount(tabId: ProjectTabId): number | null {
    return this.tabConfig[tabId].count?.() ?? null;
  }

  protected retryActiveTab(): void {
    this.tabConfig[this.activeTab()].reload();
  }

  selectedTab(tabId: ProjectTabId): void {
    this.activeTab.set(tabId);
    // Lo que se hizo en otras pestañas ya está en el registro: se recarga al entrar.
    if (tabId === 'actividad') this.actividadResource?.reload();
  }

  verMasActividad(): void {
    this.actividadLimit.update((l) => Math.min(l + 30, 100));
  }

  // --- PROJECT / SUBPROJECT MODAL STATE ---
  activeModal = signal<'edit' | 'subproject' | null>(null);
  isSubmittingModal = signal(false);

  openEditProjectModal(): void {
    this.activeModal.set('edit');
  }

  closeEditProjectModal(): void {
    this.activeModal.set(null);
  }

  saveEditProject(payload: ProjectEditSubmit): void {
    this.isSubmittingModal.set(true);
    const { retrospectiva, ...cambios } = payload;
    const proyecto = this.projectResource?.value();

    this.projectService
      .updateProject(this.projectIdNumber(), cambios)
      .pipe(takeUntilDestroyed(this.destroyRef))
      .subscribe({
        next: () => {
          this.toast.success('Proyecto actualizado');
          if (retrospectiva && proyecto) {
            this.guardarRetrospectiva(proyecto, cambios.estado ?? proyecto.estado, retrospectiva);
          }
          this.isSubmittingModal.set(false);
          this.closeEditProjectModal();
          this.projectResource?.reload();
          this.pronosticoResource?.reload();
          this.pronosticoService.planificacionResource.reload();
          // La lista global de proyectos es un recurso compartido: hay que refrescarla.
          this.projectService.reload();
        },
        error: () => {
          this.toast.error('Error al editar el proyecto');
          this.isSubmittingModal.set(false);
        },
      });
  }

  /** La retrospectiva se guarda como documento del proyecto, después del cambio de estado. */
  private guardarRetrospectiva(
    proyecto: ProjectResponse,
    estado: string,
    respuestas: RespuestasRetrospectiva,
  ): void {
    this.documentoService
      .createDocumento(proyecto.id, {
        titulo: `Retrospectiva: ${proyecto.nombre}`.slice(0, 200),
        contenido: contenidoRetrospectiva(proyecto, estado, respuestas, new Date()),
        tipo: 'retrospectiva',
      })
      .pipe(takeUntilDestroyed(this.destroyRef))
      .subscribe({
        next: () => this.documentosResource?.reload(),
        error: (err) =>
          this.toast.error(
            getErrorMessage(
              err,
              'El proyecto se actualizó, pero no se pudo guardar la retrospectiva',
            ),
          ),
      });
  }

  // --- DELETE PROJECT STATE ---
  projectToDelete = signal<ProjectResponse | null>(null);
  isDeletingProject = signal(false);

  openDeleteProjectModal(project: ProjectResponse): void {
    this.projectToDelete.set(project);
  }

  confirmDeleteProject(): void {
    const p = this.projectToDelete();
    if (!p) return;

    this.isDeletingProject.set(true);
    this.projectService
      .deleteProject(p.id)
      .pipe(takeUntilDestroyed(this.destroyRef))
      .subscribe({
        next: () => {
          this.toast.success('Proyecto eliminado');
          this.isDeletingProject.set(false);
          this.projectToDelete.set(null);
          this.projectService.reload();
          this.router.navigate(['/proyectos']);
        },
        error: (err) => {
          this.toast.error('Error al borrar el proyecto');
          this.isDeletingProject.set(false);
          console.error('Error al eliminar proyecto:', err);
        },
      });
  }

  cancelDeleteProject(): void {
    this.projectToDelete.set(null);
  }

  openCreateSubprojectModal(): void {
    this.activeModal.set('subproject');
  }

  closeCreateSubprojectModal(): void {
    this.activeModal.set(null);
  }

  saveCreateSubproject(payload: ProjectModalSubmit): void {
    this.isSubmittingModal.set(true);

    this.projectService
      .createProject(payload as ProjectRequest)
      .pipe(takeUntilDestroyed(this.destroyRef))
      .subscribe({
        next: () => {
          this.toast.success('Subproyecto creado con éxito');
          this.isSubmittingModal.set(false);
          this.closeCreateSubprojectModal();
          this.subproyectosResource?.reload();
          this.projectResource?.reload();
          this.projectService.reload();
        },
        error: (err) => {
          this.toast.error(getErrorMessage(err, 'Error al crear el subproyecto'));
          this.isSubmittingModal.set(false);
        },
      });
  }

  private resourceCount(
    resource: { error(): unknown; value(): readonly unknown[] | undefined } | undefined,
  ): number | null {
    if (!resource || resource.error()) return null;
    const value = resource.value();
    return value ? value.length : null;
  }

  private refrescarTareas(): void {
    this.tasksResource?.reload();
    this.pronosticoResource?.reload();
  }

  reloadTasks(): void {
    this.refrescarTareas();
    this.autofetchTareas.reiniciar();
  }

  reloadNotas(): void {
    this.notasResource?.reload();
  }

  reloadDocumentos(): void {
    this.documentosResource?.reload();
  }
}
