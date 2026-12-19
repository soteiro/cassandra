import {
  afterRenderEffect,
  ChangeDetectionStrategy,
  Component,
  DestroyRef,
  ElementRef,
  inject,
  input,
  output,
  signal,
  viewChild,
} from '@angular/core';

export interface IssuedAPIKeySecret {
  id: number;
  nombre: string;
  token: string;
}

@Component({
  selector: 'app-api-key-secret-view',
  changeDetection: ChangeDetectionStrategy.OnPush,
  styles: `
    .text-danger {
      color: color-mix(in oklch, var(--color-danger) 90%, var(--color-text-main));
    }
    input::selection {
      background: var(--color-primary);
      color: var(--color-on-primary);
    }
    :is(button, input):focus-visible {
      outline: 2px solid var(--color-primary);
      outline-offset: 2px;
    }
  `,
  template: `
    <h2 id="create-title" class="text-lg font-semibold text-text-main">Guarda tu nueva clave</h2>
    <p class="text-sm text-text-muted mt-2 break-words">
      La clave de <strong class="text-text-main">{{ issued().nombre }}</strong> solo se muestra
      ahora. Cópiala antes de salir de esta pantalla.
    </p>
    <div class="mt-5 space-y-3">
      <label class="block text-sm font-medium text-text-main" for="issued-key">Clave API</label>
      <input
        #secretInput
        id="issued-key"
        class="field font-mono text-sm"
        type="text"
        readonly
        [value]="issued().token"
        autocomplete="off"
        spellcheck="false"
        aria-describedby="secret-help"
      />
      <p id="secret-help" class="text-xs text-text-muted">
        Guárdala en el entorno del conector, fuera del repositorio.
      </p>
      <button
        class="button-primary w-full"
        type="button"
        (click)="copyKey()"
        [disabled]="copying()"
      >
        {{ copying() ? 'Copiando…' : 'Copiar clave' }}
      </button>
      <p
        role="status"
        class="text-sm"
        [class.text-danger]="copyFailed()"
        [class.text-success]="!copyFailed()"
      >
        {{ copyStatus() }}
      </p>
      <button
        class="button-secondary w-full"
        type="button"
        (click)="dismissed.emit()"
        [disabled]="copying()"
      >
        Ya la guardé
      </button>
    </div>
  `,
})
export class ApiKeySecretView {
  private readonly destroyRef = inject(DestroyRef);

  readonly issued = input.required<IssuedAPIKeySecret>();
  readonly dismissed = output<void>();

  protected readonly copyStatus = signal('');
  protected readonly copyFailed = signal(false);
  protected readonly copying = signal(false);

  private readonly secretInput = viewChild<ElementRef<HTMLInputElement>>('secretInput');

  constructor() {
    afterRenderEffect(() => {
      this.issued();
      const input = this.secretInput()?.nativeElement;
      if (input) {
        input.focus();
        input.select();
      }
    });
  }

  protected async copyKey(): Promise<void> {
    const key = this.issued();
    if (this.copying()) return;
    this.copying.set(true);
    try {
      await navigator.clipboard.writeText(key.token);
      if (this.destroyRef.destroyed || this.issued() !== key) return;
      this.copyFailed.set(false);
      this.copyStatus.set('Clave copiada. Guárdala en la configuración de tu conector.');
    } catch {
      if (this.destroyRef.destroyed || this.issued() !== key) return;
      this.copyFailed.set(true);
      this.copyStatus.set(
        'No se pudo copiar automáticamente. Selecciona la clave y cópiala manualmente.',
      );
      this.secretInput()?.nativeElement.focus();
      this.secretInput()?.nativeElement.select();
    } finally {
      if (!this.destroyRef.destroyed) this.copying.set(false);
    }
  }
}
