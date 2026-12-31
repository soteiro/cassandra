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
import { CommonModule } from '@angular/common';
import { FormsModule } from '@angular/forms';
import {
  PersonaRequest,
  PersonaResponse,
  PersonaTipoRelacion,
  PersonaUpdateRequest,
} from '../../data/persona.model';
import { EmpresaResponse } from '../../data/empresa.model';
import { EmpresaService } from '../../data/empresa.service';
import {
  getInitials,
  getTipoRelacionMeta,
  ORIGEN_SUGGESTIONS,
  TIPO_RELACION_OPTIONS,
} from '../../utils/crm.util';
import { BackButtonService } from '../../../../core/platform/back-button.service';
import { getErrorMessage } from '../../../../shared/utils/http-error.util';
import {
  LucideUserPlus,
  LucidePencil,
  LucideX,
  LucideTag,
  LucideBuilding2,
  LucideCheck,
  LucidePlus,
} from '@lucide/angular';

function normalizeEmpresaNombre(value: string): string {
  return value
    .trim()
    .replace(/\s+/g, ' ')
    .normalize('NFD')
    .replace(/[\u0300-\u036f]/g, '')
    .toLowerCase();
}

@Component({
  selector: 'app-persona-modal',
  imports: [
    CommonModule,
    FormsModule,
    LucideUserPlus,
    LucidePencil,
    LucideX,
    LucideTag,
    LucideBuilding2,
    LucideCheck,
    LucidePlus,
  ],
  templateUrl: './persona-modal.html',
})
export class PersonaModal {
  private readonly backButtonService = inject(BackButtonService);
  private readonly empresaService = inject(EmpresaService);

  isOpen = input<boolean>(false);
  mode = input<'create' | 'edit'>('create');
  initialData = input<PersonaResponse | null>(null);
  isSubmitting = input<boolean>(false);

  save = output<PersonaRequest & PersonaUpdateRequest>();
  empresaUpdated = output<EmpresaResponse>();
  close = output<void>();

  private readonly _backBtnEffect = this.backButtonService.registerEffect(
    () => this.isOpen(),
    () => this.close.emit(),
    80,
  );

  // Internal form signals
  nombre = signal('');
  alias = signal('');
  entorno = signal('');
  informacion = signal('');
  organizacion = signal('');
  selectedEmpresaId = signal<number | null>(null);
  showEmpresaDropdown = signal(false);
  editingEmpresa = signal<EmpresaResponse | null>(null);
  editingEmpresaNombre = signal('');
  editingEmpresaError = signal('');
  isSavingEmpresa = signal(false);
  cargo = signal('');
  email = signal('');
  telefono = signal('');
  enlace = signal('');
  tipoRelacion = signal<PersonaTipoRelacion>('prospecto');
  origen = signal('');
  proximoSeguimientoFecha = signal('');
  proximoSeguimientoNota = signal('');

  errorMessage = signal('');

  protected readonly tipoRelacionOptions = TIPO_RELACION_OPTIONS;
  protected readonly origenSuggestions = ORIGEN_SUGGESTIONS;

  readonly empresasList = computed<EmpresaResponse[]>(() => {
    const res = this.empresaService.empresasResource;
    if (res.error()) return [];
    return res.value() ?? [];
  });

  readonly cleanOrganizacion = computed(() => this.organizacion().trim().replace(/\s+/g, ' '));

  readonly filteredEmpresas = computed<EmpresaResponse[]>(() => {
    const query = normalizeEmpresaNombre(this.organizacion());
    const all = this.empresasList();
    if (!query) return all;
    return all.filter((emp) => normalizeEmpresaNombre(emp.nombre).includes(query));
  });

  readonly matchedEmpresa = computed<EmpresaResponse | null>(() => {
    const selectedId = this.selectedEmpresaId();
    const all = this.empresasList();
    if (selectedId) {
      const byId = all.find((emp) => emp.id === selectedId);
      if (
        byId &&
        normalizeEmpresaNombre(byId.nombre) === normalizeEmpresaNombre(this.organizacion())
      ) {
        return byId;
      }
    }
    const query = normalizeEmpresaNombre(this.organizacion());
    if (!query) return null;
    return all.find((emp) => normalizeEmpresaNombre(emp.nombre) === query) ?? null;
  });

  readonly empresaMatchStatus = computed<'empty' | 'existing' | 'new'>(() => {
    if (!this.cleanOrganizacion()) return 'empty';
    return this.matchedEmpresa() ? 'existing' : 'new';
  });

  // Suggested environments
  entornoSuggestions = [
    'Trabajo',
    'Cliente',
    'Networking',
    'Mentor',
    'Proveedor',
    'Inversión',
    'Universidad',
  ];

  constructor() {
    effect(() => {
      if (this.isOpen()) {
        this.errorMessage.set('');
        this.showEmpresaDropdown.set(false);
        this.cancelEditEmpresa();
        untracked(() => {
          if (!this.empresaService.empresasResource.isLoading()) {
            this.empresaService.reload();
          }
        });
        const data = this.initialData();
        const m = this.mode();

        if (m === 'edit' && data) {
          this.nombre.set(data.nombre || '');
          this.alias.set(data.alias || '');
          this.entorno.set(data.entorno || '');
          this.informacion.set(data.informacion || '');
          this.organizacion.set(data.organizacion || '');
          this.selectedEmpresaId.set(data.empresa_id ?? null);
          this.cargo.set(data.cargo || '');
          this.email.set(data.email || '');
          this.telefono.set(data.telefono || '');
          this.enlace.set(data.enlace || '');
          this.tipoRelacion.set(data.tipo_relacion || 'prospecto');
          this.origen.set(data.origen || '');
          this.proximoSeguimientoFecha.set(data.proximo_seguimiento_fecha || '');
          this.proximoSeguimientoNota.set(data.proximo_seguimiento_nota || '');
        } else {
          // create mode
          this.nombre.set('');
          this.alias.set('');
          this.entorno.set('');
          this.informacion.set('');
          this.organizacion.set('');
          this.selectedEmpresaId.set(null);
          this.cargo.set('');
          this.email.set('');
          this.telefono.set('');
          this.enlace.set('');
          this.tipoRelacion.set('prospecto');
          this.origen.set('');
          this.proximoSeguimientoFecha.set('');
          this.proximoSeguimientoNota.set('');
        }
      }
    });
  }

  get previewInitials(): string {
    return getInitials(this.nombre());
  }

  get previewTipoMeta() {
    return getTipoRelacionMeta(this.tipoRelacion());
  }

  onOrganizacionFocus() {
    this.showEmpresaDropdown.set(true);
  }

  onOrganizacionBlur() {
    this.showEmpresaDropdown.set(false);
  }

  onOrganizacionInput(value: string) {
    this.organizacion.set(value);
    const norm = normalizeEmpresaNombre(value);
    const match = norm
      ? this.empresasList().find((emp) => normalizeEmpresaNombre(emp.nombre) === norm)
      : undefined;
    this.selectedEmpresaId.set(match ? match.id : null);
    this.showEmpresaDropdown.set(true);
  }

  selectEmpresa(emp: EmpresaResponse) {
    this.organizacion.set(emp.nombre);
    this.selectedEmpresaId.set(emp.id);
    this.showEmpresaDropdown.set(false);
  }

  clearOrganizacion() {
    this.organizacion.set('');
    this.selectedEmpresaId.set(null);
    this.showEmpresaDropdown.set(false);
    this.cancelEditEmpresa();
  }

  startEditEmpresa(emp: EmpresaResponse) {
    this.editingEmpresa.set(emp);
    this.editingEmpresaNombre.set(emp.nombre);
    this.editingEmpresaError.set('');
    this.showEmpresaDropdown.set(false);
  }

  cancelEditEmpresa() {
    this.editingEmpresa.set(null);
    this.editingEmpresaNombre.set('');
    this.editingEmpresaError.set('');
    this.isSavingEmpresa.set(false);
  }

  onEditEmpresaKeydown(event: KeyboardEvent) {
    if (event.key === 'Enter') {
      event.preventDefault();
      event.stopPropagation();
      this.saveEditEmpresa();
    } else if (event.key === 'Escape') {
      event.preventDefault();
      event.stopPropagation();
      this.cancelEditEmpresa();
    }
  }

  saveEditEmpresa() {
    const emp = this.editingEmpresa();
    if (!emp || this.isSavingEmpresa()) return;

    const clean = this.editingEmpresaNombre().trim().replace(/\s+/g, ' ');
    if (!clean) {
      this.editingEmpresaError.set('El nombre de la empresa es obligatorio');
      return;
    }

    this.isSavingEmpresa.set(true);
    this.editingEmpresaError.set('');
    this.empresaService.updateEmpresa(emp.id, { nombre: clean }).subscribe({
      next: (updated) => {
        this.isSavingEmpresa.set(false);
        this.organizacion.set(updated.nombre);
        this.selectedEmpresaId.set(updated.id);
        this.cancelEditEmpresa();
        this.empresaService.reload();
        this.empresaUpdated.emit(updated);
      },
      error: (err) => {
        this.isSavingEmpresa.set(false);
        this.editingEmpresaError.set(getErrorMessage(err, 'Error al actualizar la empresa'));
      },
    });
  }

  selectEntorno(value: string) {
    this.entorno.set(value);
  }

  selectOrigen(value: string) {
    this.origen.set(value);
  }

  clearSeguimientoFecha() {
    this.proximoSeguimientoFecha.set('');
  }

  onSubmit() {
    const nom = this.nombre().trim();
    if (!nom) {
      this.errorMessage.set('El nombre de la persona es obligatorio');
      return;
    }

    const segFecha = this.proximoSeguimientoFecha().trim();
    const hadSegFecha = Boolean(
      this.mode() === 'edit' && this.initialData()?.proximo_seguimiento_fecha,
    );
    const cleanOrg = this.cleanOrganizacion();
    const matched = this.matchedEmpresa();
    const hadEmpresa = Boolean(this.mode() === 'edit' && this.initialData()?.empresa_id);

    const payload: PersonaRequest & PersonaUpdateRequest = {
      nombre: nom,
      alias: this.alias().trim(),
      entorno: this.entorno().trim(),
      informacion: this.informacion().trim(),
      organizacion: matched ? matched.nombre : cleanOrg,
      cargo: this.cargo().trim(),
      email: this.email().trim(),
      telefono: this.telefono().trim(),
      enlace: this.enlace().trim(),
      tipo_relacion: this.tipoRelacion(),
      origen: this.origen().trim(),
      proximo_seguimiento_nota: this.proximoSeguimientoNota().trim(),
    };

    if (matched) {
      payload.empresa_id = matched.id;
    } else if (!cleanOrg && hadEmpresa) {
      payload.clear_empresa_id = true;
    }

    if (segFecha) {
      payload.proximo_seguimiento_fecha = segFecha;
    } else if (hadSegFecha) {
      payload.clear_proximo_seguimiento_fecha = true;
    }

    this.save.emit(payload);
  }

  onClose() {
    this.showEmpresaDropdown.set(false);
    this.cancelEditEmpresa();
    this.close.emit();
  }
}
