import { Component, input } from '@angular/core';
import { CommonModule } from '@angular/common';
import { RouterLink } from '@angular/router';
import { ProjectResponse } from '../../data/project.model';
import { haceCuanto } from '../../../../shared/utils/fecha.util';
import {
  LucideFolder,
  LucideTarget,
  LucideCalendar,
  LucideClock,
  LucideArrowRight,
  LucideLayers,
  LucideCornerDownRight,
  LucideUser,
} from '@lucide/angular';
import { environment } from '../../../../../environments/environment';

@Component({
  selector: 'app-project-card',
  imports: [
    CommonModule,
    RouterLink,
    LucideTarget,
    LucideCalendar,
    LucideClock,
    LucideArrowRight,
    LucideLayers,
    LucideCornerDownRight,
    LucideUser,
  ],
  templateUrl: './project-card.html',
})
export class ProjectCard {
  protected readonly isDemo = environment.demo;
  project = input.required<ProjectResponse>();
  isSubproject = input<boolean>(false);

  haceCuanto(fecha?: string): string {
    return haceCuanto(fecha);
  }

  getPriorityClass(priority?: string): string {
    switch (priority) {
      case 'Critica':
        return 'bg-danger/20 text-danger border border-danger/40';
      case 'Alta':
        return 'bg-warning-surface/40 text-warning-emphasis border border-warning-border/60';
      case 'Media':
        return 'bg-info-surface/40 text-info-emphasis border border-info-border/60';
      default:
        return 'bg-surface-border/50 text-text-muted border border-surface-border';
    }
  }

  getStatusClass(estado?: string): string {
    switch (estado) {
      case 'Completado':
      case 'Terminado':
        return 'bg-success/20 text-success border border-success/40';
      case 'En Proceso':
      case 'En Curso':
      case 'Activo':
        return 'bg-accent/20 text-accent border border-accent/40';
      case 'Pausado':
      case 'Bloqueado':
        return 'bg-warning-surface/40 text-warning-emphasis border border-warning-border/60';
      case 'Mantenimiento':
        return 'bg-learning/15 text-learning-text border border-learning/40';
      case 'Legacy':
        return 'bg-neutral/20 text-neutral-text border border-neutral/40';
      case 'Cancelado':
        return 'bg-danger/20 text-danger border border-danger/40';
      case 'Idea':
        return 'bg-insight-surface/40 text-insight-emphasis border border-insight-border/60';
      case 'Pendiente':
      case 'No Listado':
      default:
        return 'bg-surface-border/50 text-text-muted border border-surface-border';
    }
  }
}
