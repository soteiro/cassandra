import { LoadingDirective } from '../../../../shared/directives/loading.directive';
import { Component, signal, inject } from '@angular/core';
import { CommonModule } from '@angular/common';
import { FormsModule } from '@angular/forms';
import { ProjectService } from '../../data/project.service';
import { ToastService } from '../../../../shared/services/toast.service';
import { ProjectRequest, ProjectResponse } from '../../data/project.model';
import { ProjectCard } from '../../components/project-card/project-card';
import { ProjectModal, ProjectModalSubmit } from '../../components/project-modal/project-modal';
import {
  LucideRefreshCcw,
  LucideFolderPlus,
  LucideFolder,
  LucidePlus,
  LucideSearch,
} from '@lucide/angular';
import { getErrorMessage } from '../../../../shared/utils/http-error.util';

@Component({
  selector: 'app-proyectos',
  imports: [
    LoadingDirective,
    CommonModule,
    FormsModule,
    ProjectCard,
    ProjectModal,
    LucideRefreshCcw,
    LucideFolderPlus,
    LucideFolder,
    LucidePlus,
    LucideSearch,
  ],
  templateUrl: './proyectos.html',
  styleUrl: './proyectos.css',
})
export class Proyectos {
  protected readonly projectService = inject(ProjectService);
  protected readonly toastService = inject(ToastService);
  protected readonly projectsResource = this.projectService.projectsResource;

  showModal = signal(false);
  isRotating = signal(false);
  isSubmitting = signal(false);

  // Search and Filter signals
  searchQuery = signal('');
  statusFilter = signal<'all' | 'active' | 'completed' | 'critical'>('all');

  openModal() {
    this.showModal.set(true);
  }

  closeModal() {
    this.showModal.set(false);
  }

  reload() {
    this.isRotating.set(true);
    this.projectService.reload();
    setTimeout(() => this.isRotating.set(false), 600);
  }

  potentialParents(): ProjectResponse[] {
    if (this.projectsResource.error()) return [];
    const list = this.projectsResource.value() || [];
    return list.filter((p) => !p.proyecto_padre_id);
  }

  // En la vista general de proyectos, SOLO se muestran proyectos raíces/principales
  getFilteredProjects(proyectos: ProjectResponse[]): ProjectResponse[] {
    if (!proyectos) return [];

    // 1. Filtrar únicamente proyectos principales/padres (no subproyectos)
    let list = proyectos.filter((p) => !p.proyecto_padre_id);
    const query = this.searchQuery().trim().toLowerCase();
    const status = this.statusFilter();

    // 2. Filtro de búsqueda por texto
    if (query) {
      list = list.filter(
        (p) =>
          p.nombre?.toLowerCase().includes(query) ||
          p.descripcion?.toLowerCase().includes(query) ||
          p.para_que?.toLowerCase().includes(query) ||
          p.criterio_finalizacion?.toLowerCase().includes(query),
      );
    }

    // 3. Filtro por estado / prioridad
    if (status === 'active') {
      list = list.filter((p) => this.isActive(p));
    } else if (status === 'completed') {
      list = list.filter((p) => this.isCompleted(p));
    } else if (status === 'critical') {
      list = list.filter((p) => this.isCritical(p));
    }

    // 4. Ordenar por prioridad (Crítica -> Alta -> Media -> Baja) y por fecha_creacion DESC si coinciden
    return [...list].sort((a, b) => {
      const weightA = this.getPriorityWeight(a.prioridad);
      const weightB = this.getPriorityWeight(b.prioridad);
      if (weightA !== weightB) {
        return weightA - weightB;
      }
      const dateA = a.fecha_creacion ? new Date(a.fecha_creacion).getTime() : 0;
      const dateB = b.fecha_creacion ? new Date(b.fecha_creacion).getTime() : 0;
      return dateB - dateA;
    });
  }

  private isCompleted(p: ProjectResponse): boolean {
    return p.estado === 'Terminado' || p.estado === 'Completado';
  }

  private isActive(p: ProjectResponse): boolean {
    return !this.isCompleted(p) && p.estado !== 'Cancelado' && p.estado !== 'Legacy';
  }

  // Crítica (con o sin tilde) o Alta: pesos 1 y 2.
  private isCritical(p: ProjectResponse): boolean {
    return this.getPriorityWeight(p.prioridad) <= 2;
  }

  private getPriorityWeight(priority?: string): number {
    switch (priority?.toLowerCase()) {
      case 'critica':
      case 'crítica':
        return 1;
      case 'alta':
        return 2;
      case 'media':
        return 3;
      case 'baja':
        return 4;
      default:
        return 5;
    }
  }

  getStats(proyectos: ProjectResponse[]) {
    if (!proyectos || proyectos.length === 0) {
      return { total: 0, active: 0, completed: 0, critical: 0 };
    }
    // Estadísticas sobre los proyectos principales
    const rootProjects = proyectos.filter((p) => !p.proyecto_padre_id);
    const total = rootProjects.length;
    const completed = rootProjects.filter((p) => this.isCompleted(p)).length;
    const active = rootProjects.filter((p) => this.isActive(p)).length;
    const critical = rootProjects.filter((p) => this.isCritical(p)).length;
    return { total, active, completed, critical };
  }

  handleCreateProject(payload: ProjectModalSubmit) {
    this.isSubmitting.set(true);

    this.projectService.createProject(payload as ProjectRequest).subscribe({
      next: () => {
        this.isSubmitting.set(false);
        this.closeModal();
        this.reload();
        this.toastService.success('Proyecto creado correctamente');
      },
      error: (err) => {
        this.isSubmitting.set(false);
        const errorMsg = getErrorMessage(err, 'Error al crear el proyecto');
        this.toastService.error(errorMsg);
      },
    });
  }
}
