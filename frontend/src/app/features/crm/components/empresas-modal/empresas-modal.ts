import {
  Component,
  computed,
  effect,
  inject,
  input,
  output,
  signal,
  untracked,
} from '@angular/core';
import { FormsModule } from '@angular/forms';
import {
  LucideBuilding2,
  LucidePencil,
  LucidePlus,
  LucideSearch,
  LucideTrash2,
  LucideX,
} from '@lucide/angular';
import { BackButtonService } from '../../../../core/platform/back-button.service';
import { ToastService } from '../../../../shared/services/toast.service';
import { getErrorMessage } from '../../../../shared/utils/http-error.util';
import { EmpresaResponse } from '../../data/empresa.model';
import { EmpresaService } from '../../data/empresa.service';

function normalizeEmpresaNombre(value: string): string {
  return value
    .trim()
    .replace(/\s+/g, ' ')
    .normalize('NFD')
    .replace(/[\u0300-\u036f]/g, '')
    .toLowerCase();
}

@Component({
  selector: 'app-empresas-modal',
  imports: [
    FormsModule,
    LucideBuilding2,
    LucidePencil,
    LucidePlus,
    LucideSearch,
    LucideTrash2,
    LucideX,
  ],
  templateUrl: './empresas-modal.html',
})
export class EmpresasModal {
  private readonly backButtonService = inject(BackButtonService);
  private readonly empresaService = inject(EmpresaService);
  private readonly toast = inject(ToastService);

  isOpen = input<boolean>(false);
  close = output<void>();
  changed = output<void>();

  private readonly _backBtnEffect = this.backButtonService.registerEffect(
    () => this.isOpen(),
    () => this.onClose(),
    80,
  );

  protected readonly empresasResource = this.empresaService.empresasResource;

  searchQuery = signal('');

  newEmpresaNombre = signal('');
  createError = signal('');
  isCreating = signal(false);

  editingEmpresaId = signal<number | null>(null);
  editingEmpresaNombre = signal('');
  editError = signal('');
  isSavingEdit = signal(false);

  confirmingDeleteId = signal<number | null>(null);
  deleteError = signal('');
  isDeleting = signal(false);

  readonly empresasList = computed<EmpresaResponse[]>(() => {
    if (this.empresasResource.error()) return [];
    return this.empresasResource.value() ?? [];
  });

  readonly filteredEmpresas = computed<EmpresaResponse[]>(() => {
    const query = normalizeEmpresaNombre(this.searchQuery());
    const all = this.empresasList();
    if (!query) return all;
    return all.filter((emp) => normalizeEmpresaNombre(emp.nombre).includes(query));
  });

  constructor() {
    effect(() => {
      if (this.isOpen()) {
        this.resetState();
        untracked(() => {
          if (!this.empresaService.empresasResource.isLoading()) {
            this.empresaService.reload();
          }
        });
      }
    });
  }

  private resetState() {
    this.searchQuery.set('');
    this.newEmpresaNombre.set('');
    this.createError.set('');
    this.isCreating.set(false);
    this.cancelEdit();
    this.cancelDelete();
  }

  reload() {
    this.empresaService.reload();
  }

  createEmpresa() {
    if (this.isCreating()) return;
    const clean = this.newEmpresaNombre().trim().replace(/\s+/g, ' ');
    if (!clean) {
      this.createError.set('El nombre de la empresa es obligatorio');
      return;
    }

    this.isCreating.set(true);
    this.createError.set('');
    this.empresaService.createEmpresa({ nombre: clean }).subscribe({
      next: () => {
        this.isCreating.set(false);
        this.newEmpresaNombre.set('');
        this.empresaService.reload();
        this.toast.success('Empresa agregada');
        this.changed.emit();
      },
      error: (err) => {
        this.isCreating.set(false);
        this.createError.set(getErrorMessage(err, 'Error al crear la empresa'));
      },
    });
  }

  startEdit(emp: EmpresaResponse) {
    this.cancelDelete();
    this.editingEmpresaId.set(emp.id);
    this.editingEmpresaNombre.set(emp.nombre);
    this.editError.set('');
  }

  cancelEdit() {
    this.editingEmpresaId.set(null);
    this.editingEmpresaNombre.set('');
    this.editError.set('');
    this.isSavingEdit.set(false);
  }

  onEditKeydown(event: KeyboardEvent, empId: number) {
    if (event.key === 'Enter') {
      event.preventDefault();
      this.saveEdit(empId);
    } else if (event.key === 'Escape') {
      event.preventDefault();
      this.cancelEdit();
    }
  }

  saveEdit(empId: number) {
    if (this.isSavingEdit()) return;
    const clean = this.editingEmpresaNombre().trim().replace(/\s+/g, ' ');
    if (!clean) {
      this.editError.set('El nombre de la empresa es obligatorio');
      return;
    }

    this.isSavingEdit.set(true);
    this.editError.set('');
    this.empresaService.updateEmpresa(empId, { nombre: clean }).subscribe({
      next: () => {
        this.isSavingEdit.set(false);
        this.cancelEdit();
        this.empresaService.reload();
        this.toast.success('Empresa actualizada');
        this.changed.emit();
      },
      error: (err) => {
        this.isSavingEdit.set(false);
        this.editError.set(getErrorMessage(err, 'Error al actualizar la empresa'));
      },
    });
  }

  requestDelete(emp: EmpresaResponse) {
    this.cancelEdit();
    this.confirmingDeleteId.set(emp.id);
    this.deleteError.set('');
  }

  cancelDelete() {
    this.confirmingDeleteId.set(null);
    this.deleteError.set('');
    this.isDeleting.set(false);
  }

  confirmDelete(emp: EmpresaResponse) {
    if (this.isDeleting()) return;
    this.isDeleting.set(true);
    this.deleteError.set('');
    this.empresaService.deleteEmpresa(emp.id).subscribe({
      next: () => {
        this.isDeleting.set(false);
        this.cancelDelete();
        this.empresaService.reload();
        this.toast.success(`Empresa "${emp.nombre}" eliminada`);
        this.changed.emit();
      },
      error: (err) => {
        this.isDeleting.set(false);
        this.deleteError.set(getErrorMessage(err, 'Error al eliminar la empresa'));
      },
    });
  }

  onClose() {
    this.cancelEdit();
    this.cancelDelete();
    this.close.emit();
  }
}
