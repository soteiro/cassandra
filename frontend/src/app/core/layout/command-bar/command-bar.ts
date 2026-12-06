import { Component, ElementRef, computed, effect, inject, signal, viewChild } from '@angular/core';
import { Router } from '@angular/router';
import { LucideFileText, LucideFolder, LucideListTodo, LucideSearch } from '@lucide/angular';
import { CommandBarService } from './command-bar.service';
import { ProjectSearchService } from '../../../features/proyectos/data/project-search.service';
import { NotaService } from '../../../features/notas/data/nota.service';
import { TaskService } from '../../../features/tareas/data/task.service';
import { Task } from '../../../features/tareas/data/task.model';
import { ToastService } from '../../../shared/services/toast.service';
import { BackButtonService } from '../../platform/back-button.service';

export interface QuickNoteCommand {
  projectQuery: string;
  tareaId: number | null;
  tareaQuery: string;
  texto: string;
}

/**
 * Detecta sintaxis de captura rápida de nota:
 * - "nota <proyecto>: <texto>"
 * - "nota <proyecto> #12: <texto>" / "nota <proyecto>, tarea #12: <texto>"
 * - "nota <proyecto> #texto" (filtra tareas del proyecto en la barra)
 * - "n: <proyecto>: <texto>"
 */
export function parseQuickNoteCommand(raw: string): QuickNoteCommand | null {
  const match = raw.match(/^\s*(?:nota\s+|n:\s*)(.*)$/i);
  if (!match) return null;

  const rest = match[1];
  const colonIdx = rest.indexOf(':');
  const targetPart = (colonIdx === -1 ? rest : rest.slice(0, colonIdx)).trim();
  const texto = colonIdx === -1 ? '' : rest.slice(colonIdx + 1).trim();

  let tareaId: number | null = null;
  let tareaQuery = '';
  let projectQuery = targetPart;

  const tareaMatch = targetPart.match(/(?:,?\s*(?:tarea\s*)?#([^\s:]*))\s*$/i);
  if (tareaMatch) {
    tareaQuery = tareaMatch[1].trim();
    if (/^\d+$/.test(tareaQuery)) {
      const parsed = Number(tareaQuery);
      if (Number.isInteger(parsed) && parsed > 0) {
        tareaId = parsed;
      }
    }
    projectQuery = targetPart.slice(0, tareaMatch.index).replace(/,\s*$/, '').trim();
  }
  projectQuery = projectQuery.replace(/^en\s+/i, '').trim();

  return { projectQuery, tareaId, tareaQuery, texto };
}

function flattenTasks(tasks: Task[]): Task[] {
  const out: Task[] = [];
  for (const t of tasks) {
    out.push(t);
    if (t.subtareas?.length) {
      out.push(...t.subtareas);
    }
  }
  return out;
}

function estadoRank(estado?: string): number {
  switch (estado) {
    case 'En Curso':
      return 0;
    case 'Abierto':
      return 1;
    case 'Bloqueado':
      return 2;
    case 'Pendiente':
      return 3;
    default:
      return 4;
  }
}

@Component({
  selector: 'app-command-bar',
  imports: [LucideFileText, LucideFolder, LucideListTodo, LucideSearch],
  templateUrl: './command-bar.html',
  host: {
    '(document:keydown)': 'onGlobalKeydown($event)',
  },
})
export class CommandBar {
  protected readonly commandBarService = inject(CommandBarService);
  private readonly projectSearch = inject(ProjectSearchService);
  private readonly notaService = inject(NotaService);
  private readonly taskService = inject(TaskService);
  private readonly toastService = inject(ToastService);
  private readonly router = inject(Router);
  private readonly backButtonService = inject(BackButtonService);

  protected readonly query = signal('');
  protected readonly selectedIndex = signal(0);
  protected readonly isSavingNote = signal(false);
  protected readonly loadingTasksProjectId = signal<number | null>(null);
  private readonly tasksByProject = signal<Record<number, Task[]>>({});
  protected readonly inputRef = viewChild<ElementRef<HTMLInputElement>>('inputRef');

  protected readonly quickNote = computed(() => parseQuickNoteCommand(this.query()));

  protected readonly matches = computed(() => {
    const cmd = this.quickNote();
    return this.projectSearch.search(cmd ? cmd.projectQuery : this.query());
  });

  protected readonly selectedMatch = computed(() => this.matches()[this.selectedIndex()] ?? null);

  protected readonly projectTasks = computed(() => {
    const cmd = this.quickNote();
    const match = this.selectedMatch();
    if (!cmd || !match) return [];

    const all = flattenTasks(this.tasksByProject()[match.project.id] ?? []);
    const q = cmd.tareaQuery.toLowerCase();

    return all
      .filter((t) => {
        const terminada = t.estado === 'Terminado' || t.estado === 'Completado';
        if (terminada && !q) return false;
        if (!q) return true;
        return String(t.id).includes(q) || t.nombre.toLowerCase().includes(q);
      })
      .sort((a, b) => estadoRank(a.estado) - estadoRank(b.estado) || b.id - a.id)
      .slice(0, 8);
  });

  private readonly _backBtnEffect = this.backButtonService.registerEffect(
    () => this.commandBarService.state.isOpen(),
    () => this.close(),
    90,
  );

  constructor() {
    effect(() => {
      this.query();
      this.selectedIndex.set(0);
    });

    effect(() => {
      if (this.commandBarService.state.isOpen()) {
        this.inputRef()?.nativeElement.focus();
      }
    });

    effect(() => {
      if (!this.commandBarService.state.isOpen() || !this.quickNote()) return;
      const match = this.selectedMatch();
      if (!match) return;
      this.ensureProjectTasksLoaded(match.project.id);
    });
  }

  onGlobalKeydown(event: KeyboardEvent) {
    const isToggleShortcut = (event.metaKey || event.ctrlKey) && event.key.toLowerCase() === 'p';
    if (isToggleShortcut) {
      event.preventDefault();
      if (this.commandBarService.state.isOpen()) {
        this.close();
      } else {
        this.commandBarService.state.open();
      }
      return;
    }

    if (this.commandBarService.state.isOpen() && event.key === 'Escape') {
      this.close();
    }
  }

  onInputKeydown(event: KeyboardEvent) {
    const total = this.matches().length;

    if (event.key === 'ArrowDown') {
      event.preventDefault();
      if (total > 0) this.selectedIndex.update((i) => (i + 1) % total);
    } else if (event.key === 'ArrowUp') {
      event.preventDefault();
      if (total > 0) this.selectedIndex.update((i) => (i - 1 + total) % total);
    } else if (event.key === 'Enter') {
      event.preventDefault();
      const match = this.selectedMatch();
      if (!match) return;
      if (this.quickNote()) {
        this.handleQuickNoteAction(match.project.id, match.project.nombre);
      } else {
        this.select(match.project.id);
      }
    }
  }

  onBackdropClick(event: MouseEvent) {
    if ((event.target as HTMLElement).classList.contains('backdrop-layer')) {
      this.close();
    }
  }

  select(projectId: number) {
    const cmd = this.quickNote();
    if (cmd) {
      const match = this.matches().find((m) => m.project.id === projectId);
      if (match) {
        this.handleQuickNoteAction(match.project.id, match.project.nombre);
      }
      return;
    }
    this.router.navigate(['/proyectos', projectId]);
    this.close();
  }

  toggleTaskForNote(task: Task) {
    const cmd = this.quickNote();
    const match = this.selectedMatch();
    if (!cmd || !match) return;

    const sameTask = cmd.tareaId === task.id;
    const tareaPart = sameTask ? '' : ` #${task.id}`;
    const textoPart = cmd.texto ? ` ${cmd.texto}` : ' ';
    this.query.set(`nota ${match.project.nombre}${tareaPart}:${textoPart}`);
    this.inputRef()?.nativeElement.focus();
  }

  private ensureProjectTasksLoaded(projectId: number) {
    if (this.tasksByProject()[projectId] || this.loadingTasksProjectId() === projectId) return;
    this.loadingTasksProjectId.set(projectId);
    this.taskService.fetchTasksByProyectoId(projectId).subscribe({
      next: (tasks) => {
        this.tasksByProject.update((prev) => ({ ...prev, [projectId]: tasks ?? [] }));
        if (this.loadingTasksProjectId() === projectId) {
          this.loadingTasksProjectId.set(null);
        }
      },
      error: () => {
        this.tasksByProject.update((prev) => ({ ...prev, [projectId]: [] }));
        if (this.loadingTasksProjectId() === projectId) {
          this.loadingTasksProjectId.set(null);
        }
      },
    });
  }

  private handleQuickNoteAction(projectId: number, projectNombre: string) {
    const cmd = this.quickNote();
    if (!cmd || this.isSavingNote()) return;

    // Si todavía no escribió texto tras ":", autocompleta el proyecto para seguir escribiendo.
    if (!cmd.texto) {
      const tareaSuffix = cmd.tareaId ? ` #${cmd.tareaId}` : '';
      this.query.set(`nota ${projectNombre}${tareaSuffix}: `);
      this.inputRef()?.nativeElement.focus();
      return;
    }

    this.isSavingNote.set(true);
    this.notaService
      .createNota(projectId, {
        nota: cmd.texto,
        ...(cmd.tareaId ? { tarea_id: cmd.tareaId } : {}),
      })
      .subscribe({
        next: () => {
          this.isSavingNote.set(false);
          const destino = cmd.tareaId ? `${projectNombre} (#${cmd.tareaId})` : projectNombre;
          this.toastService.success(`Nota guardada en ${destino}`);
          this.close();
        },
        error: () => {
          this.isSavingNote.set(false);
          this.toastService.error('No se pudo guardar la nota rápida');
        },
      });
  }

  private close() {
    this.commandBarService.state.close();
    this.query.set('');
    this.isSavingNote.set(false);
    this.loadingTasksProjectId.set(null);
    this.tasksByProject.set({});
  }
}
