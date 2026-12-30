import { Component, computed, effect, inject, input, output, signal } from '@angular/core';
import { CommonModule } from '@angular/common';
import { FormsModule } from '@angular/forms';
import {
  InteraccionResponse,
  InteraccionTipo,
  InteraccionUpdateRequest,
} from '../../data/interaccion.model';
import { InteraccionService } from '../../data/interaccion.service';
import {
  fromDateTimeLocalValue,
  getInteraccionTipoMeta,
  INTERACCION_TIPO_OPTIONS,
  toDateTimeLocalValue,
} from '../../utils/crm.util';
import { ToastService } from '../../../../shared/services/toast.service';
import { ConfirmModal } from '../../../../shared/ui/confirm-modal/confirm-modal';
import { BackButtonService } from '../../../../core/platform/back-button.service';
import {
  LucideMessageSquare,
  LucideX,
  LucideCalendar,
  LucideClock,
  LucidePencil,
  LucideTrash2,
  LucideCopy,
  LucideCheck,
} from '@lucide/angular';
import { getErrorMessage } from '../../../../shared/utils/http-error.util';

@Component({
  selector: 'app-interaccion-modal',
  imports: [
    CommonModule,
    FormsModule,
    ConfirmModal,
    LucideMessageSquare,
    LucideX,
    LucideCalendar,
    LucideClock,
    LucidePencil,
    LucideTrash2,
    LucideCopy,
    LucideCheck,
  ],
  templateUrl: './interaccion-modal.html',
})
export class InteraccionModal {
  private readonly interaccionService = inject(InteraccionService);
  private readonly toast = inject(ToastService);
  private readonly backButtonService = inject(BackButtonService);

  isOpen = input<boolean>(false);
  interaccion = input<InteraccionResponse | null>(null);

  close = output<void>();
  updated = output<void>();
  deleted = output<void>();

  private readonly _backBtnEffect = this.backButtonService.registerEffect(
    () => this.isOpen(),
    () => {
      if (this.isEditing()) {
        this.cancelEdit();
      } else {
        this.onClose();
      }
    },
    80,
  );

  // Cached item for smooth exit slide animation
  displayedItem = signal<InteraccionResponse | null>(null);
  protected readonly tipoOptions = INTERACCION_TIPO_OPTIONS;
  protected readonly tipoMeta = computed(() => getInteraccionTipoMeta(this.displayedItem()?.tipo));

  // Edit mode signals
  isEditing = signal(false);
  editingText = signal('');
  editingTipo = signal<InteraccionTipo>('otro');
  editingFecha = signal('');
  isSubmitting = signal(false);

  // Delete signals
  showDeleteConfirm = signal(false);
  isDeleting = signal(false);

  // Copy state
  isCopied = signal(false);

  constructor() {
    effect(() => {
      const item = this.interaccion();
      if (item) {
        this.displayedItem.set(item);
        this.editingText.set(item.interaccion);
        this.editingTipo.set(item.tipo ?? 'otro');
        this.editingFecha.set(toDateTimeLocalValue(item.fecha_interaccion ?? item.fecha_creacion));
      }
      if (!this.isOpen()) {
        this.isEditing.set(false);
      }
    });
  }

  onBackdropClick(event: MouseEvent) {
    if ((event.target as HTMLElement).classList.contains('backdrop-layer')) {
      this.onClose();
    }
  }

  startEdit() {
    const item = this.displayedItem();
    if (item) {
      this.editingText.set(item.interaccion);
      this.editingTipo.set(item.tipo ?? 'otro');
      this.editingFecha.set(toDateTimeLocalValue(item.fecha_interaccion ?? item.fecha_creacion));
    }
    this.isEditing.set(true);
  }

  cancelEdit() {
    this.isEditing.set(false);
    const item = this.displayedItem();
    if (item) {
      this.editingText.set(item.interaccion);
      this.editingTipo.set(item.tipo ?? 'otro');
      this.editingFecha.set(toDateTimeLocalValue(item.fecha_interaccion ?? item.fecha_creacion));
    }
  }

  saveEdit() {
    const text = this.editingText().trim();
    if (!text) {
      this.toast.error('El texto de la interacción no puede estar vacío');
      return;
    }

    const current = this.displayedItem();
    if (!current) return;

    const payload: InteraccionUpdateRequest = {
      interaccion: text,
      tipo: this.editingTipo(),
    };
    const isoFecha = fromDateTimeLocalValue(this.editingFecha());
    if (isoFecha) {
      payload.fecha_interaccion = isoFecha;
    }

    this.isSubmitting.set(true);
    this.interaccionService.updateInteraccion(current.id, payload).subscribe({
      next: (updatedItem) => {
        this.displayedItem.set(updatedItem);
        this.toast.success('Interacción actualizada');
        this.isSubmitting.set(false);
        this.isEditing.set(false);
        this.updated.emit();
      },
      error: (err) => {
        this.isSubmitting.set(false);
        const errorMsg = getErrorMessage(err, 'Error al actualizar interacción');
        this.toast.error(errorMsg);
      },
    });
  }

  openDeleteModal() {
    this.showDeleteConfirm.set(true);
  }

  closeDeleteModal() {
    this.showDeleteConfirm.set(false);
  }

  confirmDelete() {
    const current = this.displayedItem();
    if (!current) return;

    this.isDeleting.set(true);
    this.interaccionService.deleteInteraccion(current.id).subscribe({
      next: () => {
        this.toast.success('Interacción eliminada');
        this.isDeleting.set(false);
        this.showDeleteConfirm.set(false);
        this.displayedItem.set(null);
        this.deleted.emit();
        this.onClose();
      },
      error: (err) => {
        this.isDeleting.set(false);
        const errorMsg = getErrorMessage(err, 'Error al eliminar interacción');
        this.toast.error(errorMsg);
      },
    });
  }

  copyText() {
    const current = this.displayedItem();
    if (!current || !navigator?.clipboard) return;

    navigator.clipboard.writeText(current.interaccion).then(() => {
      this.isCopied.set(true);
      this.toast.success('Texto copiado al portapapeles');
      setTimeout(() => this.isCopied.set(false), 2000);
    });
  }

  onClose() {
    this.isEditing.set(false);
    this.close.emit();
  }
}
