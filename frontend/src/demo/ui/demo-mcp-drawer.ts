import {
  Component,
  ElementRef,
  afterRenderEffect,
  computed,
  inject,
  signal,
  viewChild,
} from '@angular/core';
import { Router } from '@angular/router';
import {
  DemoMcpSession,
  ESCENARIOS_GUIADOS,
  obtenerEscenarioGuiado,
  type TrazaToolUi,
} from '../mcp';
import type { RutaAfectada } from '../mcp/types';

@Component({
  selector: 'app-demo-mcp-drawer',
  templateUrl: './demo-mcp-drawer.html',
  styleUrl: './demo-mcp-drawer.css',
})
export class DemoMcpDrawer {
  private readonly router = inject(Router);
  private readonly dialogRef = viewChild<ElementRef<HTMLDialogElement>>('dialogEl');
  private readonly timelineRef = viewChild<ElementRef<HTMLDivElement>>('timelineEl');
  private readonly inputRef = viewChild<ElementRef<HTMLTextAreaElement>>('promptInput');

  protected readonly escenarios = ESCENARIOS_GUIADOS;
  protected readonly sesion = new DemoMcpSession();
  protected readonly borrador = signal('');
  protected readonly abierto = signal(false);

  private pressedOutside = false;
  private onEstadoCambio?: (abierto: boolean) => void;

  protected readonly etiquetaProveedor = computed(() => {
    switch (this.sesion.proveedorActivo()) {
      case 'gemini':
        return 'Gemini Flash';
      case 'cloudflare':
        return 'Cloudflare AI (fallback)';
      default:
        return this.sesion.modoFallback() ? 'Escenarios guiados (fallback)' : 'MCP local + IA';
    }
  });

  protected readonly puedeEnviar = computed(
    () =>
      !this.sesion.cargando() &&
      this.sesion.pendientesConfirmacion() === 0 &&
      this.borrador().trim().length > 0,
  );

  constructor() {
    afterRenderEffect(() => {
      // Mantiene visible el último mensaje o tarjeta de confirmación al avanzar la sesión.
      this.sesion.mensajes();
      const el = this.timelineRef()?.nativeElement;
      if (el) el.scrollTop = el.scrollHeight;
    });
  }

  configurarCallbackEstado(fn: (abierto: boolean) => void): void {
    this.onEstadoCambio = fn;
  }

  abrir(): void {
    const dialog = this.dialogRef()?.nativeElement;
    if (!dialog) return;
    if (!dialog.open) {
      if (typeof dialog.showModal === 'function') {
        dialog.showModal();
      } else {
        dialog.setAttribute('open', '');
      }
    }
    this.abierto.set(true);
    this.onEstadoCambio?.(true);
  }

  cerrar(): void {
    const dialog = this.dialogRef()?.nativeElement;
    if (dialog?.open) {
      if (typeof dialog.close === 'function') {
        dialog.close();
      } else {
        dialog.removeAttribute('open');
      }
    }
    this.abierto.set(false);
    this.onEstadoCambio?.(false);
  }

  protected alCerrarDialogo(): void {
    const dialog = this.dialogRef()?.nativeElement;
    if (dialog) dialog.returnValue = '';
    this.abierto.set(false);
    this.onEstadoCambio?.(false);
  }

  protected alPointerDownDialogo(event: PointerEvent): void {
    const dialog = this.dialogRef()?.nativeElement;
    if (!dialog || 'closedBy' in HTMLDialogElement.prototype) return;
    this.pressedOutside = this.estaFuera(event, dialog);
  }

  protected alPointerUpDialogo(event: PointerEvent): void {
    const dialog = this.dialogRef()?.nativeElement;
    if (!dialog || 'closedBy' in HTMLDialogElement.prototype) return;
    if (this.pressedOutside && this.estaFuera(event, dialog)) {
      this.cerrar();
    }
    this.pressedOutside = false;
  }

  private estaFuera(event: PointerEvent, dialog: HTMLDialogElement): boolean {
    const r = dialog.getBoundingClientRect();
    return (
      event.clientX < r.left ||
      event.clientX > r.right ||
      event.clientY < r.top ||
      event.clientY > r.bottom
    );
  }

  protected ejecutarEscenario(id: string): void {
    this.sesion.ejecutarEscenario(id);
  }

  protected nombreEscenario(id: string): string {
    return obtenerEscenarioGuiado(id)?.titulo ?? 'Probar escenario guiado';
  }

  protected async enviarFormulario(event: Event): Promise<void> {
    event.preventDefault();
    const texto = this.borrador().trim();
    if (!texto || !this.puedeEnviar()) return;
    this.borrador.set('');
    await this.sesion.enviarMensajeLibre(texto);
  }

  protected alTeclaInput(event: KeyboardEvent): void {
    if (event.key === 'Enter' && !event.shiftKey) {
      event.preventDefault();
      void this.enviarFormulario(event);
    }
  }

  protected alEscribir(event: Event): void {
    const target = event.target as HTMLTextAreaElement;
    this.borrador.set(target.value);
  }

  protected async resolverEscritura(
    mensajeId: string,
    trazaId: string,
    aprobar: boolean,
  ): Promise<void> {
    await this.sesion.resolverEscritura(mensajeId, trazaId, aprobar);
  }

  protected reiniciar(): void {
    this.sesion.reiniciar();
    this.borrador.set('');
    this.inputRef()?.nativeElement.focus();
  }

  protected async abrirRuta(destino: RutaAfectada): Promise<void> {
    this.cerrar();
    if (this.router.url !== destino.ruta) {
      await this.router.navigateByUrl(destino.ruta);
    }
  }

  protected formatearJson(valor: unknown): string {
    try {
      return JSON.stringify(valor, null, 2);
    } catch {
      return String(valor);
    }
  }

  protected etiquetaEstadoTraza(traza: TrazaToolUi): string {
    switch (traza.estado) {
      case 'ok':
        return 'OK';
      case 'pendiente':
        return 'Esperando confirmación';
      case 'rechazado':
        return 'Rechazado';
      case 'error':
        return 'Error';
    }
  }
}
