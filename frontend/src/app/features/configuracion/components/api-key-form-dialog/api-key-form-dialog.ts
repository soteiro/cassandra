import {
  afterRenderEffect,
  ChangeDetectionStrategy,
  Component,
  computed,
  DestroyRef,
  ElementRef,
  inject,
  input,
  output,
  signal,
  viewChild,
} from '@angular/core';
import { DatePipe } from '@angular/common';
import { takeUntilDestroyed } from '@angular/core/rxjs-interop';
import { FormBuilder, ReactiveFormsModule, Validators } from '@angular/forms';
import { RouterLink } from '@angular/router';
import { APIKey, CreateAPIKeyRequest } from '../../data/api-key.model';
import { APIKeyService } from '../../data/api-key.service';
import { ProjectService } from '../../../proyectos/data/project.service';
import { CalendarioService } from '../../../calendario/data/calendario.service';
import { getErrorMessage } from '../../../../shared/utils/http-error.util';
import { buildAPIKeyRequest, keyStatus, scopesToFormLevels } from '../../utils/api-key.util';
import { ApiKeySecretView, IssuedAPIKeySecret } from '../api-key-secret-view/api-key-secret-view';

@Component({
  selector: 'app-api-key-form-dialog',
  imports: [DatePipe, ReactiveFormsModule, RouterLink, ApiKeySecretView],
  templateUrl: './api-key-form-dialog.html',
  styleUrl: './api-key-form-dialog.css',
  changeDetection: ChangeDetectionStrategy.OnPush,
})
export class ApiKeyFormDialog {
  private readonly service = inject(APIKeyService);
  private readonly destroyRef = inject(DestroyRef);

  readonly listLoading = input(false);
  readonly fallbackFocusTarget = input<HTMLElement | null>(null);
  readonly created = output<APIKey>();
  readonly updated = output<APIKey>();

  protected readonly keyStatus = keyStatus;
  protected readonly projectsResource = inject(ProjectService).projectsResource;
  protected readonly projects = computed(() =>
    this.projectsResource.error() ? [] : (this.projectsResource.value() ?? []),
  );
  protected readonly saving = signal(false);
  protected readonly createError = signal('');
  protected readonly selectedProjects = signal<number[]>([]);
  /** Calendarios que la clave ve con su contenido; el resto solo cuenta como ocupado. */
  protected readonly selectedCalendars = signal<number[]>([]);
  /** Alcance total: la clave cubre todos los proyectos, también los que se creen después. */
  protected readonly allProjects = signal(false);
  /** Alcance total del calendario: ve el detalle de todos, también los futuros. */
  protected readonly allCalendars = signal(false);
  protected readonly submitted = signal(false);
  /** Clave cargada en el formulario para editar sus permisos (sin cambiar el secreto). */
  protected readonly editing = signal<APIKey | null>(null);
  protected readonly issued = signal<IssuedAPIKeySecret | null>(null);

  readonly busy = computed(() => this.saving() || !!this.issued());

  protected readonly form = inject(FormBuilder).nonNullable.group({
    nombre: ['', [Validators.required, Validators.maxLength(100), Validators.pattern(/\S/)]],
    acceso: ['read'],
    tareas: ['none'],
    calendario: ['none'],
    dias: ['90'],
  });
  protected readonly calendarioValue = signal('none');
  /** Los calendarios se piden solo al elegir acceso al calendario. */
  protected readonly calendariosResource = inject(CalendarioService).calendariosResource(
    () => this.calendarioValue() === 'read',
  );
  protected readonly calendarios = computed(() =>
    this.calendariosResource.error() ? [] : (this.calendariosResource.value() ?? []),
  );

  private readonly formDialog = viewChild.required<ElementRef<HTMLDialogElement>>('formDialog');
  /** Elemento que recibe el foco al cerrar el diálogo (quien lo abrió). */
  private readonly focusTarget = signal<HTMLElement | null>(null);
  private dialogTrigger?: HTMLElement;

  constructor() {
    afterRenderEffect(() => {
      const target = this.focusTarget();
      if (!target) return;
      target.focus();
      this.focusTarget.set(null);
    });
    this.destroyRef.onDestroy(() => this.issued.set(null));
    this.form.controls.calendario.valueChanges
      .pipe(takeUntilDestroyed(this.destroyRef))
      .subscribe((v) => this.calendarioValue.set(v));
  }

  openCreate(trigger: HTMLElement): void {
    this.openDialog(trigger);
  }

  openEdit(key: APIKey, trigger: HTMLElement): void {
    if (this.busy()) return;
    const levels = scopesToFormLevels(key.scopes);
    const vencida = keyStatus(key) === 'Vencida';
    this.form.reset({
      nombre: key.nombre,
      ...levels,
      // Una clave vencida se reactiva con un vencimiento nuevo.
      dias: vencida ? '90' : 'keep',
    });
    this.calendarioValue.set(levels.calendario);
    this.selectedProjects.set([...key.proyecto_ids]);
    this.selectedCalendars.set([...(key.calendario_ids ?? [])]);
    this.allProjects.set(!!key.todos_proyectos);
    this.allCalendars.set(!!key.todos_calendarios);
    this.submitted.set(false);
    this.createError.set('');
    this.editing.set(key);
    this.openDialog(trigger);
  }

  handleKeyRevoked(keyId: number): void {
    if (this.issued()?.id === keyId) this.issued.set(null);
    if (this.editing()?.id === keyId) this.cancelEdit();
  }

  private openDialog(trigger: HTMLElement): void {
    const dialog = this.formDialog().nativeElement;
    if (dialog.open) return;
    this.dialogTrigger = trigger;
    dialog.showModal();
  }

  protected closeDialog(): void {
    this.formDialog().nativeElement.close();
  }

  /** Esc no cierra mientras se guarda o mientras la clave nueva sigue sin confirmar. */
  protected onDialogCancel(event: Event): void {
    if (this.busy()) event.preventDefault();
  }

  protected onDialogClose(): void {
    // Un borrador de clave nueva se conserva; una edición a medias se descarta.
    if (this.editing()) this.cancelEdit();
    this.focusTarget.set(this.dialogTrigger ?? this.fallbackFocusTarget());
    this.dialogTrigger = undefined;
  }

  protected toggleCalendar(id: number): void {
    this.selectedCalendars.update((ids) =>
      ids.includes(id) ? ids.filter((value) => value !== id) : [...ids, id],
    );
  }

  protected toggleProject(id: number): void {
    this.selectedProjects.update((ids) =>
      ids.includes(id) ? ids.filter((value) => value !== id) : [...ids, id],
    );
  }

  protected dismissSecret(): void {
    this.issued.set(null);
    this.closeDialog();
  }

  private cancelEdit(): void {
    this.editing.set(null);
    this.resetForm();
  }

  private resetForm(): void {
    this.form.reset({ nombre: '', acceso: 'read', tareas: 'none', calendario: 'none', dias: '90' });
    this.calendarioValue.set('none');
    this.selectedProjects.set([]);
    this.selectedCalendars.set([]);
    this.allProjects.set(false);
    this.allCalendars.set(false);
    this.submitted.set(false);
    this.createError.set('');
  }

  protected submit(): void {
    if (this.busy() || this.listLoading()) return;
    this.submitted.set(true);
    this.form.markAllAsTouched();
    this.createError.set('');

    const allProjects = this.allProjects();
    if (
      this.form.invalid ||
      (!allProjects &&
        (this.selectedProjects().length === 0 ||
          this.selectedProjects().length > 50 ||
          this.projectsResource.isLoading() ||
          this.projectsResource.error()))
    ) {
      return;
    }

    const editing = this.editing();
    const request = buildAPIKeyRequest({
      ...this.form.getRawValue(),
      allProjects,
      selectedProjects: this.selectedProjects(),
      allCalendars: this.allCalendars(),
      selectedCalendars: this.selectedCalendars(),
      editingExpiry: editing?.expira_en,
    });
    if (!request) {
      this.createError.set('Selecciona al menos un permiso de memoria, tareas o calendario.');
      return;
    }

    if (editing) {
      this.saveEdit(editing, request);
      return;
    }

    this.saving.set(true);
    this.service
      .create(request)
      .pipe(takeUntilDestroyed(this.destroyRef))
      .subscribe({
        next: ({ token, ...key }) => {
          this.created.emit(key);
          this.issued.set({ id: key.id, nombre: key.nombre, token });
          this.saving.set(false);
          this.resetForm();
        },
        error: (err) => {
          this.createError.set(
            getErrorMessage(
              err,
              'No se pudo generar la clave. Conservamos los datos para reintentar.',
            ),
          );
          this.saving.set(false);
        },
      });
  }

  private saveEdit(key: APIKey, request: CreateAPIKeyRequest): void {
    this.saving.set(true);
    this.service
      .update(key.id, request)
      .pipe(takeUntilDestroyed(this.destroyRef))
      .subscribe({
        next: (updated) => {
          this.saving.set(false);
          this.editing.set(null);
          this.resetForm();
          this.closeDialog();
          this.updated.emit(updated);
        },
        error: (err) => {
          this.createError.set(
            getErrorMessage(
              err,
              'No se pudo guardar la clave. Conservamos los cambios para reintentar.',
            ),
          );
          this.saving.set(false);
        },
      });
  }
}
