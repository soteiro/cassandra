import {
  afterRenderEffect,
  ChangeDetectionStrategy,
  Component,
  computed,
  DestroyRef,
  ElementRef,
  inject,
  signal,
  viewChild,
} from '@angular/core';
import { takeUntilDestroyed } from '@angular/core/rxjs-interop';
import { APIKey } from '../../data/api-key.model';
import { APIKeyService } from '../../data/api-key.service';
import { ProjectService } from '../../../proyectos/data/project.service';
import { getErrorMessage } from '../../../../shared/utils/http-error.util';
import { filterAPIKeys } from '../../utils/api-key.util';
import { ApiKeyFormDialog } from '../api-key-form-dialog/api-key-form-dialog';
import { ApiKeyItem } from '../api-key-item/api-key-item';

@Component({
  selector: 'app-api-keys',
  imports: [ApiKeyFormDialog, ApiKeyItem],
  templateUrl: './api-keys.html',
  styleUrl: './api-keys.css',
  changeDetection: ChangeDetectionStrategy.OnPush,
})
export class ApiKeys {
  private readonly service = inject(APIKeyService);
  private readonly destroyRef = inject(DestroyRef);
  protected readonly projectsResource = inject(ProjectService).projectsResource;
  protected readonly projects = computed(() =>
    this.projectsResource.error() ? [] : (this.projectsResource.value() ?? []),
  );

  protected readonly keys = signal<APIKey[]>([]);
  protected readonly searchQuery = signal('');
  protected readonly normalizedSearch = computed(() => this.searchQuery().trim());
  protected readonly filteredKeys = computed(() =>
    filterAPIKeys(this.keys(), this.searchQuery(), this.projects()),
  );
  protected readonly loading = signal(false);
  protected readonly loadError = signal('');
  protected readonly notice = signal('');
  /** Tras guardar una edición, el aviso puede quedar fuera de la pantalla en el celular. */
  private readonly showNotice = signal(false);
  private readonly focusOpenButton = signal(false);

  protected readonly formDialog = viewChild(ApiKeyFormDialog);
  protected readonly openButton = viewChild.required<ElementRef<HTMLButtonElement>>('openButton');
  private readonly noticeEl = viewChild<ElementRef<HTMLElement>>('noticeEl');

  constructor() {
    this.loadKeys();
    afterRenderEffect(() => {
      if (!this.showNotice()) return;
      this.noticeEl()?.nativeElement.scrollIntoView?.({ block: 'center' });
      this.showNotice.set(false);
    });
    afterRenderEffect(() => {
      if (!this.focusOpenButton()) return;
      this.openButton().nativeElement.focus();
      this.focusOpenButton.set(false);
    });
  }

  protected loadKeys(): void {
    if (this.loading()) return;
    this.loading.set(true);
    this.loadError.set('');
    this.service
      .list()
      .pipe(takeUntilDestroyed(this.destroyRef))
      .subscribe({
        next: (keys) => {
          this.keys.set(keys ?? []);
          this.loading.set(false);
        },
        error: (err) => {
          this.loadError.set(
            getErrorMessage(err, 'No se pudieron cargar las claves. Intenta de nuevo.'),
          );
          this.loading.set(false);
        },
      });
  }

  protected onSearchInput(event: Event): void {
    this.searchQuery.set((event.target as HTMLInputElement).value);
  }

  protected clearSearch(input?: HTMLInputElement): void {
    this.searchQuery.set('');
    input?.focus();
  }

  protected openCreate(trigger: HTMLElement): void {
    this.notice.set('');
    this.formDialog()?.openCreate(trigger);
  }

  protected onEditRequested(event: { key: APIKey; trigger: HTMLElement }): void {
    this.notice.set('');
    this.formDialog()?.openEdit(event.key, event.trigger);
  }

  protected onKeyCreated(key: APIKey): void {
    this.keys.update((keys) => [key, ...keys]);
    this.notice.set('');
  }

  protected onKeyUpdated(updated: APIKey): void {
    this.keys.update((keys) => keys.map((item) => (item.id === updated.id ? updated : item)));
    this.notice.set(
      `Clave «${updated.nombre}» actualizada. El asistente usa los permisos nuevos desde su próxima petición, con la misma clave.`,
    );
    this.showNotice.set(true);
  }

  protected onKeyRevoked(key: APIKey): void {
    this.keys.update((keys) =>
      keys.map((item) =>
        item.id === key.id ? { ...item, revocada_en: new Date().toISOString() } : item,
      ),
    );
    this.formDialog()?.handleKeyRevoked(key.id);
    this.notice.set(`Clave «${key.nombre}» revocada.`);
    this.focusOpenButton.set(true);
  }
}
