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

export interface QuickTaskCommand {
  projectQuery: string;
  tareaPadreId: number | null;
  tareaQuery: string;
  nombre: string;
}

interface ParsedQuickTarget {
  projectQuery: string;
  tareaId: number | null;
  tareaQuery: string;
  content: string;
}

type QuickCommand = {
  kind: 'note' | 'task';
} & ParsedQuickTarget;

function parseQuickTarget(raw: string, prefixPattern: RegExp): ParsedQuickTarget | null {
  const match = raw.match(prefixPattern);
  if (!match) return null;

  const rest = match[1];
  const colonIdx = rest.indexOf(':');
  const targetPart = (colonIdx === -1 ? rest : rest.slice(0, colonIdx)).trim();
  const content = colonIdx === -1 ? '' : rest.slice(colonIdx + 1).trim();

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

  return { projectQuery, tareaId, tareaQuery, content };
}

/**
 * Detecta sintaxis de captura rápida de nota:
 * - "nota <proyecto>: <texto>"
 * - "nota <proyecto> #12: <texto>" / "nota <proyecto>, tarea #12: <texto>"
 * - "nota <proyecto> #texto" (filtra tareas del proyecto en la barra)
 * - "n: <proyecto>: <texto>"
 */
export function parseQuickNoteCommand(raw: string): QuickNoteCommand | null {
  const parsed = parseQuickTarget(raw, /^\s*(?:nota\s+|n:\s*)(.*)$/i);
  if (!parsed) return null;
  return {
    projectQuery: parsed.projectQuery,
    tareaId: parsed.tareaId,
    tareaQuery: parsed.tareaQuery,
    texto: parsed.content,
  };
}

/**
 * Detecta sintaxis de creación rápida de tarea:
 * - "tarea <proyecto>: <nombre>"
 * - "tarea en <proyecto>: <nombre>"
 * - "tarea <proyecto> #12: <nombre>" / "tarea <proyecto>, tarea #12: <nombre>" (subtarea)
 * - "tarea <proyecto> #texto" (filtra tareas padre del proyecto en la barra)
 * - "t: <proyecto>: <nombre>"
 */
export function parseQuickTaskCommand(raw: string): QuickTaskCommand | null {
  const parsed = parseQuickTarget(raw, /^\s*(?:tarea\s+|t:\s*)(.*)$/i);
  if (!parsed) return null;
  return {
    projectQuery: parsed.projectQuery,
    tareaPadreId: parsed.tareaId,
    tareaQuery: parsed.tareaQuery,
    nombre: parsed.content,
  };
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

function normalizeSearch(value: string): string {
  return value
    .normalize('NFD')
    .replace(/[\u0300-\u036f]/g, '')
    .toLowerCase();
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
  protected readonly isSaving = signal(false);
  protected readonly loadingTasksProjectId = signal<number | null>(null);
  private readonly tasksByProject = signal<Record<number, Task[]>>({});
  protected readonly inputRef = viewChild<ElementRef<HTMLInputElement>>('inputRef');

  protected readonly quickNote = computed(() => parseQuickNoteCommand(this.query()));
  protected readonly quickTask = computed(() => parseQuickTaskCommand(this.query()));

  protected readonly quickCommand = computed<QuickCommand | null>(() => {
    const task = this.quickTask();
    if (task) {
      return {
        kind: 'task',
        projectQuery: task.projectQuery,
        tareaId: task.tareaPadreId,
        tareaQuery: task.tareaQuery,
        content: task.nombre,
      };
    }
    const note = this.quickNote();
    if (note) {
      return {
        kind: 'note',
        projectQuery: note.projectQuery,
        tareaId: note.tareaId,
        tareaQuery: note.tareaQuery,
        content: note.texto,
      };
    }
    return null;
  });

  protected readonly matches = computed(() => {
    const cmd = this.quickCommand();
    return this.projectSearch.search(cmd ? cmd.projectQuery : this.query());
  });

  protected readonly selectedMatch = computed(() => this.matches()[this.selectedIndex()] ?? null);

  protected readonly projectTasks = computed(() => {
    const cmd = this.quickCommand();
    const match = this.selectedMatch();
    if (!cmd || !match) return [];

    const rawTasks = this.tasksByProject()[match.project.id] ?? [];
    const candidates =
      cmd.kind === 'task' ? rawTasks.filter((t) => !t.tarea_padre_id) : flattenTasks(rawTasks);
    const q = normalizeSearch(cmd.tareaQuery);

    return candidates
      .filter((t) => {
        const terminada = t.estado === 'Terminado' || t.estado === 'Completado';
        if (terminada && !q) return false;
        if (!q) return true;
        return String(t.id).includes(q) || normalizeSearch(t.nombre).includes(q);
      })
      .sort((a, b) => estadoRank(a.estado) - estadoRank(b.estado) || b.id - a.id)
      .slice(0, 8);
  });

  protected readonly quickModeLabel = computed(() => {
    const cmd = this.quickCommand();
    if (!cmd) return '';
    if (cmd.kind === 'note') return 'Nota rápida';
    return cmd.tareaId ? 'Subtarea rápida' : 'Tarea rápida';
  });

  protected readonly quickStatusHint = computed(() => {
    const cmd = this.quickCommand();
    if (!cmd) return '';
    if (this.isSaving()) return cmd.kind === 'note' ? 'Guardando…' : 'Creando…';

    const firstTask = this.projectTasks()[0];
    if (cmd.tareaQuery && !cmd.tareaId && firstTask) {
      return `Tab/Enter para elegir #${firstTask.id}`;
    }
    if (cmd.content) {
      if (cmd.kind === 'note') return 'Enter para guardar';
      return cmd.tareaId ? 'Enter para crear subtarea' : 'Enter para crear';
    }
    return cmd.kind === 'note'
      ? 'Elige proyecto y escribe «: tu nota»'
      : 'Elige proyecto y escribe «: nombre»';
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
      if (!this.commandBarService.state.isOpen() || !this.quickCommand()) return;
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
    } else if (event.key === 'Tab') {
      const cmd = this.quickCommand();
      if (!cmd) return;
      event.preventDefault();
      const match = this.selectedMatch();
      if (!match) return;
      this.autocompleteQuickCommand(cmd, match.project.nombre);
    } else if (event.key === 'Enter') {
      event.preventDefault();
      const match = this.selectedMatch();
      if (!match) return;
      if (this.quickCommand()) {
        this.handleQuickAction(match.project.id, match.project.nombre);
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
    if (this.quickCommand()) {
      const match = this.matches().find((m) => m.project.id === projectId);
      if (match) {
        this.handleQuickAction(match.project.id, match.project.nombre);
      }
      return;
    }
    this.router.navigate(['/proyectos', projectId]);
    this.close();
  }

  toggleTask(task: Task) {
    const cmd = this.quickCommand();
    const match = this.selectedMatch();
    if (!cmd || !match) return;

    const prefix = cmd.kind === 'note' ? 'nota' : 'tarea';
    const sameTask = cmd.tareaId === task.id;
    const tareaPart = sameTask ? '' : ` #${task.id}`;
    const contentPart = cmd.content ? ` ${cmd.content}` : ' ';
    this.query.set(`${prefix} ${match.project.nombre}${tareaPart}:${contentPart}`);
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

  private autocompleteQuickCommand(cmd: QuickCommand, projectNombre: string) {
    const prefix = cmd.kind === 'note' ? 'nota' : 'tarea';
    const resolvedTaskId =
      cmd.tareaId ??
      (cmd.tareaQuery && this.projectTasks().length > 0 ? this.projectTasks()[0].id : null);
    const tareaSuffix = resolvedTaskId ? ` #${resolvedTaskId}` : '';
    const contentPart = cmd.content ? ` ${cmd.content}` : ' ';
    this.query.set(`${prefix} ${projectNombre}${tareaSuffix}:${contentPart}`);
    this.inputRef()?.nativeElement.focus();
  }

  private handleQuickAction(projectId: number, projectNombre: string) {
    const cmd = this.quickCommand();
    if (!cmd || this.isSaving()) return;

    // Si falta contenido o hay un filtro #<texto> sin resolver con coincidencia, autocompleta primero.
    const hasUnresolvedTaskMatch = Boolean(
      cmd.tareaQuery && !cmd.tareaId && this.projectTasks().length > 0,
    );
    if (!cmd.content || hasUnresolvedTaskMatch) {
      this.autocompleteQuickCommand(cmd, projectNombre);
      return;
    }

    if (cmd.kind === 'note') {
      this.isSaving.set(true);
      this.notaService
        .createNota(projectId, {
          nota: cmd.content,
          ...(cmd.tareaId ? { tarea_id: cmd.tareaId } : {}),
        })
        .subscribe({
          next: () => {
            this.isSaving.set(false);
            const destino = cmd.tareaId ? `${projectNombre} (#${cmd.tareaId})` : projectNombre;
            this.toastService.success(`Nota guardada en ${destino}`);
            this.close();
          },
          error: () => {
            this.isSaving.set(false);
            this.toastService.error('No se pudo guardar la nota rápida');
          },
        });
      return;
    }

    this.isSaving.set(true);
    this.taskService
      .createTask({
        nombre: cmd.content,
        descripcion: '',
        comentario: '',
        estado: 'Abierto',
        prioridad: 'normal',
        proyect_id: projectId,
        ...(cmd.tareaId ? { tarea_padre_id: cmd.tareaId } : {}),
      })
      .subscribe({
        next: () => {
          this.isSaving.set(false);
          const msg = cmd.tareaId
            ? `Subtarea creada en ${projectNombre} (#${cmd.tareaId})`
            : `Tarea creada en ${projectNombre}`;
          this.toastService.success(msg);
          this.close();
        },
        error: () => {
          this.isSaving.set(false);
          this.toastService.error('No se pudo crear la tarea rápida');
        },
      });
  }

  private close() {
    this.commandBarService.state.close();
    this.query.set('');
    this.isSaving.set(false);
    this.loadingTasksProjectId.set(null);
    this.tasksByProject.set({});
  }
}
