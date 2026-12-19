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
import { APIKey } from '../../data/api-key.model';
import { APIKeyService } from '../../data/api-key.service';
import { getErrorMessage } from '../../../../shared/utils/http-error.util';
import { keyStatus, permissionNames, projectNames } from '../../utils/api-key.util';

@Component({
  selector: 'app-api-key-item',
  imports: [DatePipe],
  templateUrl: './api-key-item.html',
  styleUrl: './api-key-item.css',
  changeDetection: ChangeDetectionStrategy.OnPush,
})
export class ApiKeyItem {
  private readonly service = inject(APIKeyService);
  private readonly destroyRef = inject(DestroyRef);

  readonly key = input.required<APIKey>();
  readonly projects = input.required<readonly { id: number; nombre: string }[]>();
  readonly editDisabled = input(false);
  readonly editRequested = output<{ key: APIKey; trigger: HTMLElement }>();
  readonly revoked = output<APIKey>();

  protected readonly status = computed(() => keyStatus(this.key()));
  protected readonly projectsLabel = computed(() => projectNames(this.key(), this.projects()));
  protected readonly permissionsLabel = computed(() => permissionNames(this.key()));

  protected readonly pendingRevoke = signal(false);
  protected readonly revoking = signal(false);
  protected readonly revokeError = signal('');
  private readonly restoreRevokeFocus = signal(false);
  private readonly revokeConfirm = viewChild<ElementRef<HTMLButtonElement>>('revokeConfirm');
  private revokeTrigger?: HTMLButtonElement;

  constructor() {
    afterRenderEffect(() => this.revokeConfirm()?.nativeElement.focus());
    afterRenderEffect(() => {
      if (this.restoreRevokeFocus() && !this.pendingRevoke()) {
        this.revokeTrigger?.focus();
        this.restoreRevokeFocus.set(false);
      }
    });
  }

  protected requestEdit(trigger: HTMLElement): void {
    this.editRequested.emit({ key: this.key(), trigger });
  }

  protected askRevoke(trigger: HTMLButtonElement): void {
    this.revokeTrigger = trigger;
    this.restoreRevokeFocus.set(false);
    this.revokeError.set('');
    this.pendingRevoke.set(true);
  }

  protected cancelRevoke(): void {
    if (this.revoking()) return;
    this.pendingRevoke.set(false);
    this.revokeError.set('');
    this.restoreRevokeFocus.set(true);
  }

  protected confirmRevoke(): void {
    if (!this.pendingRevoke() || this.revoking()) return;
    const current = this.key();
    this.revoking.set(true);
    this.revokeError.set('');
    this.service
      .revoke(current.id)
      .pipe(takeUntilDestroyed(this.destroyRef))
      .subscribe({
        next: () => {
          this.pendingRevoke.set(false);
          this.revoking.set(false);
          this.revoked.emit(current);
        },
        error: (err) => {
          this.revokeError.set(
            getErrorMessage(err, 'No se pudo revocar la clave. Intenta de nuevo.'),
          );
          this.revoking.set(false);
        },
      });
  }
}
