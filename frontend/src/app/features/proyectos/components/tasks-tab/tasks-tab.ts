import { Component, computed, inject, input, output, signal } from '@angular/core';
import { CommonModule } from '@angular/common';
import { FormsModule } from '@angular/forms';
import { RouterLink } from '@angular/router';
import { TaskService } from '../../../tareas/data/task.service';
import { ToastService } from '../../../../shared/services/toast.service';
import { Task, TaskPrioridad } from '../../../tareas/data/task.model';
import { ConfirmModal } from '../../../../shared/ui/confirm-modal/confirm-modal';
import { TaskDetailModal } from '../../../tareas/components/task-detail-modal/task-detail-modal';
import { environment } from '../../../../../environments/environment';
import {
  LucideChevronDown,
  LucideChevronRight,
  LucidePlus,
  LucideTrash2,
  LucideCheck,
  LucideListTodo,
  LucideCheckCheck,
  LucideCornerDownRight,
  LucideMessageCircleMore,
  LucideSearch,
  LucideUser,
  LucideX,
} from '@lucide/angular';
import { TaskStatusSelect } from '../../../tareas/components/task-status-select/task-status-select';
import { TaskPrioritySelect } from '../../../tareas/components/task-priority-select/task-priority-select';
import { getTaskPriorityBorderClass } from '../../../tareas/utils/task-styles.util';

@Component({
  selector: 'app-tasks-tab',
  imports: [
    CommonModule,
    FormsModule,
    RouterLink,
    ConfirmModal,
    TaskDetailModal,
    TaskStatusSelect,
    TaskPrioritySelect,
    LucideChevronDown,
    LucideChevronRight,
    LucidePlus,
    LucideTrash2,
    LucideCheck,
    LucideListTodo,
    LucideCheckCheck,
    LucideCornerDownRight,
    LucideMessageCircleMore,
    LucideSearch,
    LucideUser,
    LucideX,
  ],
  templateUrl: './tasks-tab.html',
})
export class TasksTab {
  protected readonly isDemo = environment.demo;
  projectId = input.required<number>();
  tareas = input<Task[]>([]);
  isLoading = input<boolean>(false);

  reload = output<void>();

  private readonly taskService = inject(TaskService);
  private readonly toastService = inject(ToastService);

  // State
  selectedTask = signal<Task | null>(null);
  expandedTasks = signal<Set<number>>(new Set());
  quickTaskTitle = signal('');
  quickComment = signal('');
  quickPriority = signal<TaskPrioridad>('normal');
  isSubmittingQuickTask = signal(false);
  quickSubtaskInputs = signal<Record<number, string>>({});
  isSubmittingSubtask = signal<Record<number, boolean>>({});
  taskFilter = signal<'all' | 'pending' | 'completed' | 'en_curso' | 'bloqueado' | 'abierto'>(
    'pending',
  );
  searchQuery = signal('');

  private readonly parsedSearch = computed(() => this.parseSearchQuery(this.searchQuery()));
  hasActiveSearch = computed(() => this.parsedSearch().raw.length > 0);
  filteredTasks = computed(() => this.getFilteredTasks(this.tareas()));
  autoExpandedTaskIds = computed<Set<number>>(() => {
    const query = this.parsedSearch();
    const expanded = new Set<number>();
    if (!query.raw) return expanded;

    for (const task of this.tareas()) {
      const parentMatches = this.matchesTask(task, query);
      const hasMatchingSubtask = (task.subtareas || []).some((sub) => this.matchesTask(sub, query));
      if (!parentMatches && hasMatchingSubtask) {
        expanded.add(task.id);
      }
    }
    return expanded;
  });

  taskToDelete = signal<{ id: number; nombre: string; isSubtask: boolean } | null>(null);
  isDeletingTask = signal(false);

  toggleExpand(taskId: number) {
    const next = new Set(this.expandedTasks());
    if (next.has(taskId)) {
      next.delete(taskId);
    } else {
      next.add(taskId);
    }
    this.expandedTasks.set(next);
  }

  isExpanded(taskId: number): boolean {
    return this.expandedTasks().has(taskId) || this.autoExpandedTaskIds().has(taskId);
  }

  clearSearch() {
    this.searchQuery.set('');
  }

  expandTask(taskId: number) {
    if (!this.expandedTasks().has(taskId)) {
      const next = new Set(this.expandedTasks());
      next.add(taskId);
      this.expandedTasks.set(next);
    }
  }

  getSubtaskInput(taskId: number): string {
    return this.quickSubtaskInputs()[taskId] || '';
  }

  setSubtaskInput(taskId: number, value: string) {
    this.quickSubtaskInputs.update((prev) => ({ ...prev, [taskId]: value }));
  }

  // 1-Click Toggle completion on parent task (Optimistic update)
  toggleTaskComplete(task: Task) {
    const prev = task.estado;
    const nextEstado = task.estado === 'Terminado' ? 'Abierto' : 'Terminado';
    task.estado = nextEstado;

    this.taskService.updateTask(task.id, { estado: nextEstado }).subscribe({
      next: () => {
        if (prev === 'Abierto' || prev === 'En Curso' || prev === 'Bloqueado') {
          this.toastService.success('Tarea Completada');
        }
        this.reload.emit();
      },
      error: (err) => {
        this.toastService.error('Ha ocurrido un error');
        task.estado = prev;
        console.error('Error al cambiar estado de tarea:', err);
      },
    });
  }

  // 1-Click Toggle completion on subtask (Optimistic update)
  toggleSubtaskComplete(subtask: Task) {
    const prev = subtask.estado;
    const nextEstado = subtask.estado === 'Terminado' ? 'Abierto' : 'Terminado';
    subtask.estado = nextEstado;

    this.taskService.updateTask(subtask.id, { estado: nextEstado }).subscribe({
      next: () => {
        if (prev === 'Abierto' || prev === 'En Curso' || prev === 'Bloqueado') {
          this.toastService.success('Tarea Completada');
        }
        this.reload.emit();
      },
      error: (err) => {
        this.toastService.error('Ha ocurrido un error');
        subtask.estado = prev;
        console.error('Error al cambiar estado de subtarea:', err);
      },
    });
  }

  changeTaskStatus(task: Task, nextEstado: string) {
    const prev = task.estado;
    task.estado = nextEstado;

    this.taskService.updateTask(task.id, { estado: nextEstado }).subscribe({
      next: () => this.reload.emit(),
      error: (err) => {
        task.estado = prev;
        console.error('Error al actualizar estado de tarea:', err);
      },
    });
  }

  // Create top-level task inline (Zero friction)
  /** yaHecha: registra algo que ya hiciste (se crea terminada). */
  createQuickTask(yaHecha = false) {
    const title = this.quickTaskTitle().trim();
    const comment = this.quickComment().trim();
    const pId = this.projectId();
    if (!title || !pId) return;

    this.isSubmittingQuickTask.set(true);

    this.taskService
      .createTask({
        nombre: title,
        descripcion: '',
        comentario: comment,
        estado: yaHecha ? 'Terminado' : 'Abierto',
        prioridad: this.quickPriority(),
        proyect_id: pId,
      })
      .subscribe({
        next: () => {
          this.toastService.success(yaHecha ? 'Registrada como hecha' : 'Tarea Creada');
          this.quickTaskTitle.set('');
          this.quickComment.set('');
          this.quickPriority.set('normal');
          this.isSubmittingQuickTask.set(false);
          this.reload.emit();
        },
        error: (err) => {
          this.toastService.error('Ocurrió un error');
          console.error('Error al crear tarea rápida:', err);
          this.isSubmittingQuickTask.set(false);
        },
      });
  }

  // Create subtask inline (Zero friction)
  createInlineSubtask(parentTaskId: number) {
    const title = this.getSubtaskInput(parentTaskId).trim();
    const pId = this.projectId();
    if (!title || !pId) return;

    this.isSubmittingSubtask.update((prev) => ({ ...prev, [parentTaskId]: true }));

    this.taskService
      .createTask({
        nombre: title,
        descripcion: '',
        comentario: '',
        estado: 'Abierto',
        proyect_id: pId,
        tarea_padre_id: parentTaskId,
      })
      .subscribe({
        next: () => {
          this.setSubtaskInput(parentTaskId, '');
          this.isSubmittingSubtask.update((prev) => ({ ...prev, [parentTaskId]: false }));
          this.expandTask(parentTaskId);
          this.toastService.success('Subtarea Creada');
          this.reload.emit();
        },
        error: (err) => {
          this.toastService.error('Ocurrió un error');
          console.error('Error al crear subtarea inline:', err);
          this.isSubmittingSubtask.update((prev) => ({ ...prev, [parentTaskId]: false }));
        },
      });
  }

  // Modal Deletion Flow for Tasks
  requestDeleteTask(task: Task, isSubtask = false) {
    this.taskToDelete.set({ id: task.id, nombre: task.nombre, isSubtask });
  }

  confirmDeleteTask() {
    const target = this.taskToDelete();
    if (!target) return;

    this.isDeletingTask.set(true);
    this.taskService.deleteTask(target.id).subscribe({
      next: () => {
        this.isDeletingTask.set(false);
        this.taskToDelete.set(null);
        this.toastService.success('Tarea Eliminada');
        this.reload.emit();
      },
      error: (err) => {
        this.isDeletingTask.set(false);
        this.toastService.error('Ocurrió un error');
        console.error('Error al eliminar tarea:', err);
      },
    });
  }

  cancelDeleteTask() {
    this.taskToDelete.set(null);
  }

  // Helper metrics
  getSubtaskStats(task: Task) {
    const subs = task.subtareas || [];
    const total = subs.length;
    const completed = subs.filter((s) => s.estado === 'Terminado').length;
    const percent = total === 0 ? 0 : Math.round((completed / total) * 100);
    return { total, completed, percent };
  }

  getTaskCountByStatus(tareas: Task[], status: string): number {
    if (!tareas) return 0;
    return tareas.filter((t) => (t.estado || 'Abierto').toLowerCase() === status.toLowerCase())
      .length;
  }

  private getTaskStatusWeight(estado?: string): number {
    switch (estado?.trim()) {
      case 'En Curso':
        return 1;
      case 'Bloqueado':
        return 2;
      case 'Abierto':
        return 3;
      case 'Terminado':
      case 'Completado':
        return 4;
      default:
        return 5;
    }
  }

  private normalizeText(value: string): string {
    return value
      .normalize('NFD')
      .replace(/[\u0300-\u036f]/g, '')
      .toLowerCase()
      .trim();
  }

  private parseSearchQuery(rawInput: string): {
    raw: string;
    exactId: number | null;
    text: string;
  } {
    const raw = rawInput.trim();
    if (!raw) {
      return { raw: '', exactId: null, text: '' };
    }
    const exactIdMatch = /^#(\d+)$/.exec(raw);
    if (exactIdMatch) {
      return { raw, exactId: Number(exactIdMatch[1]), text: '' };
    }
    return { raw, exactId: null, text: this.normalizeText(raw) };
  }

  private matchesTask(
    task: Task,
    query: { raw: string; exactId: number | null; text: string },
  ): boolean {
    if (!query.raw) return true;
    if (query.exactId !== null) {
      return task.id === query.exactId;
    }
    if (String(task.id).includes(query.text)) {
      return true;
    }
    return this.normalizeText(task.nombre || '').includes(query.text);
  }

  getFilteredTasks(tareas: Task[]): Task[] {
    const filter = this.taskFilter();
    const query = this.parsedSearch();
    let filtered = tareas || [];

    if (filter === 'pending') {
      filtered = filtered.filter((t) => t.estado !== 'Terminado' && t.estado !== 'Completado');
    } else if (filter === 'completed') {
      filtered = filtered.filter((t) => t.estado === 'Terminado' || t.estado === 'Completado');
    } else if (filter === 'en_curso') {
      filtered = filtered.filter((t) => (t.estado || '').toLowerCase() === 'en curso');
    } else if (filter === 'bloqueado') {
      filtered = filtered.filter((t) => (t.estado || '').toLowerCase() === 'bloqueado');
    } else if (filter === 'abierto') {
      filtered = filtered.filter((t) => (t.estado || 'Abierto').toLowerCase() === 'abierto');
    }

    if (query.raw) {
      filtered = filtered.filter(
        (t) =>
          this.matchesTask(t, query) ||
          (t.subtareas || []).some((sub) => this.matchesTask(sub, query)),
      );
    }

    return [...filtered].sort((a, b) => {
      const weightA = this.getTaskStatusWeight(a.estado);
      const weightB = this.getTaskStatusWeight(b.estado);
      if (weightA !== weightB) {
        return weightA - weightB;
      }
      return a.id - b.id;
    });
  }

  getDisplayedSubtasks(task: Task): Task[] {
    const subs = task.subtareas;
    if (!subs || subs.length === 0) return [];
    const query = this.parsedSearch();
    if (!query.raw || this.matchesTask(task, query)) {
      return this.getSortedSubtasks(subs);
    }
    return this.getSortedSubtasks(subs.filter((sub) => this.matchesTask(sub, query)));
  }

  getSortedSubtasks(subtareas?: Task[]): Task[] {
    if (!subtareas || subtareas.length === 0) return [];
    return [...subtareas].sort((a, b) => {
      const weightA = this.getTaskStatusWeight(a.estado);
      const weightB = this.getTaskStatusWeight(b.estado);
      if (weightA !== weightB) {
        return weightA - weightB;
      }
      return a.id - b.id;
    });
  }

  getOverallStats(tareas: Task[]) {
    if (!tareas || tareas.length === 0) return { total: 0, completed: 0, percent: 0 };
    const total = tareas.length;
    const completed = tareas.filter(
      (t) => t.estado === 'Terminado' || t.estado === 'Completado',
    ).length;
    const percent = Math.round((completed / total) * 100);
    return { total, completed, percent };
  }

  changeTaskPriority(task: Task, nextPrioridad: string) {
    const prev = task.prioridad;
    task.prioridad = nextPrioridad;

    this.taskService.updateTask(task.id, { prioridad: nextPrioridad }).subscribe({
      next: () => {
        this.toastService.success('Prioridad actualizada');
        this.reload.emit();
      },
      error: (err) => {
        task.prioridad = prev;
        this.toastService.error('Error al actualizar prioridad');
        console.error('Error al actualizar prioridad:', err);
      },
    });
  }

  getPriorityBorderClass(prioridad?: string, isSubtask = false): string {
    return getTaskPriorityBorderClass(prioridad, isSubtask);
  }

  diasEsperando(task: Task): number {
    const ref = task.fecha_actualizacion || task.fecha_creacion;
    if (!ref) return 0;
    const parsed = new Date(ref);
    if (Number.isNaN(parsed.getTime())) return 0;
    return Math.max(0, Math.floor((Date.now() - parsed.getTime()) / (1000 * 60 * 60 * 24)));
  }

  openEditTask(task: Task) {
    this.selectedTask.set(task);
  }

  closeEditTask() {
    this.selectedTask.set(null);
  }

  onTaskUpdatedFromModal() {
    this.reload.emit();
  }
}
