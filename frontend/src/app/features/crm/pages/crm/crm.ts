import { LoadingDirective } from '../../../../shared/directives/loading.directive';
import { Component, signal, inject, viewChild } from '@angular/core';
import { CommonModule } from '@angular/common';
import { FormsModule } from '@angular/forms';
import { RouterLink } from '@angular/router';
import { PersonaService } from '../../data/persona.service';
import { EmpresaService } from '../../data/empresa.service';
import { OportunidadService } from '../../data/oportunidad.service';
import { ToastService } from '../../../../shared/services/toast.service';
import { PersonaRequest, PersonaResponse, PersonaTipoRelacion } from '../../data/persona.model';
import { PersonaCard } from '../../components/persona-card/persona-card';
import { PersonaModal } from '../../components/persona-modal/persona-modal';
import { EmpresasModal } from '../../components/empresas-modal/empresas-modal';
import { OportunidadesView } from '../../components/oportunidades-view/oportunidades-view';
import { BackButtonService } from '../../../../core/platform/back-button.service';
import {
  comparePersonas,
  CrmSortOption,
  esContactoEnfriandose,
  formatDiasSinContacto,
  getInitials,
  getSeguimientoInfo,
  getTipoRelacionMeta,
  isOportunidadActiva,
  safeExternalUrl,
  SeguimientoInfo,
  TIPO_RELACION_OPTIONS,
} from '../../utils/crm.util';
import {
  LucideUsers,
  LucideUserPlus,
  LucidePlus,
  LucideSearch,
  LucideClock,
  LucideArrowRight,
  LucideMail,
  LucidePhone,
  LucideExternalLink,
  LucideCopy,
  LucideEye,
  LucideX,
  LucideCheck,
  LucideBuilding2,
  LucideBriefcase,
} from '@lucide/angular';
import { getErrorMessage } from '../../../../shared/utils/http-error.util';
import { RefreshButton } from '../../../../shared/ui/refresh-button/refresh-button';

export type PulsoFilter = 'todos' | 'seguimiento' | 'enfriandose';
export type CrmViewTab = 'contactos' | 'oportunidades';

export interface PulsoSeguimientoItem {
  persona: PersonaResponse;
  seguimiento: SeguimientoInfo | null;
  etiqueta: string;
}

export interface PulsoSeguimiento {
  vencidos: PulsoSeguimientoItem[];
  hoy: PulsoSeguimientoItem[];
  enfriandose: PulsoSeguimientoItem[];
  totalAlertas: number;
}

@Component({
  selector: 'app-crm',
  imports: [
    LoadingDirective,
    CommonModule,
    FormsModule,
    RouterLink,
    PersonaCard,
    PersonaModal,
    EmpresasModal,
    OportunidadesView,
    LucideUsers,
    LucideUserPlus,
    LucidePlus,
    RefreshButton,
    LucideSearch,
    LucideClock,
    LucideArrowRight,
    LucideMail,
    LucidePhone,
    LucideExternalLink,
    LucideCopy,
    LucideEye,
    LucideX,
    LucideCheck,
    LucideBuilding2,
    LucideBriefcase,
  ],
  templateUrl: './crm.html',
  styleUrl: './crm.css',
})
export class Crm {
  protected readonly personaService = inject(PersonaService);
  private readonly empresaService = inject(EmpresaService);
  protected readonly oportunidadService = inject(OportunidadService);
  protected readonly toastService = inject(ToastService);
  private readonly backButtonService = inject(BackButtonService);
  protected readonly personasResource = this.personaService.personaResource;
  protected readonly oportunidadesResource = this.oportunidadService.oportunidadesResource;

  protected readonly oportunidadesView = viewChild(OportunidadesView);
  protected readonly tipoOptions = TIPO_RELACION_OPTIONS;

  // Active tab: 'contactos' | 'oportunidades'
  activeTab = signal<CrmViewTab>('contactos');

  // Search, filter & sort signals
  searchQuery = signal('');
  activeTipo = signal<'todos' | PersonaTipoRelacion>('todos');
  activePulso = signal<PulsoFilter>('todos');
  sortBy = signal<CrmSortOption>('seguimiento');

  // Create Modal signals
  showModal = signal(false);
  isSubmitting = signal(false);

  // Empresas catalog modal signal
  showEmpresasModal = signal(false);

  // Quick-view drawer signals
  quickViewPersona = signal<PersonaResponse | null>(null);
  isCompletingQuickFollowUp = signal(false);

  private readonly _quickViewBackEffect = this.backButtonService.registerEffect(
    () => this.quickViewPersona() !== null,
    () => this.closeQuickView(),
    75,
  );

  reload() {
    this.personaService.reload();
    this.empresaService.reload();
    this.oportunidadService.reload();
  }

  setTab(tab: CrmViewTab) {
    this.activeTab.set(tab);
  }

  openNewOportunidad() {
    this.activeTab.set('oportunidades');
    this.oportunidadesView()?.openCreateModal();
  }

  getActiveOportunidadesCount(): number {
    const items = this.oportunidadesResource.error()
      ? []
      : this.oportunidadesResource.value() || [];
    return items.filter((o) => isOportunidadActiva(o.etapa)).length;
  }

  setTipoFilter(tipo: 'todos' | PersonaTipoRelacion) {
    this.activeTipo.set(tipo);
    this.activePulso.set('todos');
  }

  togglePulsoFilter(pulso: PulsoFilter) {
    if (this.activePulso() === pulso) {
      this.activePulso.set('todos');
    } else {
      this.activePulso.set(pulso);
      this.activeTipo.set('todos');
    }
  }

  resetFilters() {
    this.activeTipo.set('todos');
    this.activePulso.set('todos');
    this.searchQuery.set('');
  }

  setSort(sort: CrmSortOption) {
    this.sortBy.set(sort);
  }

  openCreateModal() {
    this.showModal.set(true);
  }

  closeModal() {
    this.showModal.set(false);
  }

  openEmpresasModal() {
    this.showEmpresasModal.set(true);
  }

  closeEmpresasModal() {
    this.showEmpresasModal.set(false);
  }

  onEmpresasChanged() {
    this.personaService.reload();
    this.empresaService.reload();
  }

  openQuickView(persona: PersonaResponse) {
    this.quickViewPersona.set(persona);
  }

  closeQuickView() {
    this.quickViewPersona.set(null);
  }

  completeQuickFollowUp(persona: PersonaResponse) {
    this.isCompletingQuickFollowUp.set(true);
    this.personaService
      .updatePersona(persona.id, {
        clear_proximo_seguimiento_fecha: true,
        proximo_seguimiento_nota: '',
      })
      .subscribe({
        next: (updated) => {
          this.isCompletingQuickFollowUp.set(false);
          this.quickViewPersona.set(updated);
          this.toastService.success('Seguimiento completado');
          this.reload();
        },
        error: (err) => {
          this.isCompletingQuickFollowUp.set(false);
          this.toastService.error(getErrorMessage(err, 'Error al completar el seguimiento'));
        },
      });
  }

  copyValue(label: string, value?: string | null) {
    const clean = value?.trim();
    if (!clean || !navigator?.clipboard) return;
    navigator.clipboard.writeText(clean).then(() => {
      this.toastService.success(`${label} copiado`);
    });
  }

  handleCreatePersona(payload: PersonaRequest) {
    this.isSubmitting.set(true);

    this.personaService.createPersona(payload).subscribe({
      next: () => {
        this.isSubmitting.set(false);
        this.closeModal();
        this.reload();
        this.toastService.success('Persona registrada correctamente');
      },
      error: (err) => {
        this.isSubmitting.set(false);
        const errorMsg = getErrorMessage(err, 'Error al registrar la persona');
        this.toastService.error(errorMsg);
      },
    });
  }

  // Helpers para la tabla comercial y drawer rápido
  getInitials(nombre?: string) {
    return getInitials(nombre);
  }

  getTipoMeta(tipo?: PersonaTipoRelacion) {
    return getTipoRelacionMeta(tipo);
  }

  getSeguimiento(fecha?: string | null) {
    return getSeguimientoInfo(fecha);
  }

  getUltimoContacto(dias?: number | null) {
    return formatDiasSinContacto(dias);
  }

  isEnfriandose(persona: PersonaResponse) {
    return esContactoEnfriandose(persona);
  }

  getSafeUrl(enlace?: string | null) {
    return safeExternalUrl(enlace);
  }

  getPulsoSeguimiento(personas: PersonaResponse[], hoy: Date = new Date()): PulsoSeguimiento {
    if (!personas) {
      return { vencidos: [], hoy: [], enfriandose: [], totalAlertas: 0 };
    }

    const activos = personas.filter((p) => !p.eliminado && !p.es_yo);
    const vencidos: PulsoSeguimientoItem[] = [];
    const hoyList: PulsoSeguimientoItem[] = [];
    const enfriandose: PulsoSeguimientoItem[] = [];

    for (const p of activos) {
      const seg = getSeguimientoInfo(p.proximo_seguimiento_fecha, hoy);
      if (seg?.urgencia === 'vencido') {
        vencidos.push({ persona: p, seguimiento: seg, etiqueta: seg.etiqueta });
      } else if (seg?.urgencia === 'hoy') {
        hoyList.push({ persona: p, seguimiento: seg, etiqueta: seg.etiqueta });
      } else if (esContactoEnfriandose(p)) {
        enfriandose.push({
          persona: p,
          seguimiento: seg,
          etiqueta: formatDiasSinContacto(p.dias_sin_contacto),
        });
      }
    }

    vencidos.sort(
      (a, b) => (a.seguimiento?.diasDiferencia ?? 0) - (b.seguimiento?.diasDiferencia ?? 0),
    );
    enfriandose.sort(
      (a, b) => (b.persona.dias_sin_contacto ?? 0) - (a.persona.dias_sin_contacto ?? 0),
    );

    return {
      vencidos,
      hoy: hoyList,
      enfriandose,
      totalAlertas: vencidos.length + hoyList.length + enfriandose.length,
    };
  }

  getFilteredContacts(personas: PersonaResponse[], hoy: Date = new Date()): PersonaResponse[] {
    if (!personas) return [];

    let list = personas.filter((p) => !p.eliminado && !p.es_yo);

    const pulso = this.activePulso();
    if (pulso === 'seguimiento') {
      list = list.filter((p) => {
        const u = getSeguimientoInfo(p.proximo_seguimiento_fecha, hoy)?.urgencia;
        return u === 'vencido' || u === 'hoy';
      });
    } else if (pulso === 'enfriandose') {
      list = list.filter((p) => esContactoEnfriandose(p));
    }

    const tipo = this.activeTipo();
    if (tipo !== 'todos') {
      list = list.filter((p) => (p.tipo_relacion ?? 'prospecto') === tipo);
    }

    const query = this.searchQuery().trim().toLowerCase();
    if (query) {
      list = list.filter(
        (p) =>
          p.nombre?.toLowerCase().includes(query) ||
          p.alias?.toLowerCase().includes(query) ||
          p.organizacion?.toLowerCase().includes(query) ||
          p.cargo?.toLowerCase().includes(query) ||
          p.email?.toLowerCase().includes(query) ||
          p.telefono?.toLowerCase().includes(query) ||
          p.origen?.toLowerCase().includes(query) ||
          p.proximo_seguimiento_nota?.toLowerCase().includes(query),
      );
    }

    const sort = this.sortBy();
    return [...list].sort((a, b) => comparePersonas(a, b, sort, hoy));
  }

  getStats(personas: PersonaResponse[]) {
    if (!personas || personas.length === 0) {
      return { contactos: 0 };
    }
    const contactos = personas.filter((p) => !p.eliminado && !p.es_yo);
    return { contactos: contactos.length };
  }

  getTipoCount(personas: PersonaResponse[], tipo: PersonaTipoRelacion): number {
    if (!personas) return 0;
    return personas.filter(
      (p) => !p.eliminado && !p.es_yo && (p.tipo_relacion ?? 'prospecto') === tipo,
    ).length;
  }
}
