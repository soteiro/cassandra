import { Component, input, output } from '@angular/core';
import { LucideRefreshCcw } from '@lucide/angular';

@Component({
  selector: 'app-refresh-button',
  imports: [LucideRefreshCcw],
  template: `
    <button
      type="button"
      [attr.aria-label]="label()"
      [title]="label()"
      [attr.aria-disabled]="busy() ? 'true' : null"
      (click)="!busy() && refresh.emit()"
      class="grid size-11 shrink-0 cursor-pointer place-items-center rounded-lg border border-surface-border bg-surface text-text-muted shadow-xs transition-colors hover:bg-surface-border hover:text-primary-text focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-primary-text aria-disabled:cursor-wait aria-disabled:bg-surface-border md:size-7"
    >
      <svg
        lucideRefreshCcw
        aria-hidden="true"
        class="size-3.5"
        [class]="busy() ? 'motion-safe:animate-spin' : ''"
      />
    </button>
  `,
  host: { class: 'inline-flex shrink-0' },
})
export class RefreshButton {
  readonly label = input.required<string>();
  readonly busy = input(false);
  readonly refresh = output<void>();
}
