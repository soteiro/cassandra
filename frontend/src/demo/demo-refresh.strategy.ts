/**
 * Estrategia de reutilización de rutas exclusiva del build `demo`.
 * Permite recargar la vista Angular activa cuando una herramienta MCP muta DemoDB,
 * manteniendo montado MainLayout (sin parpadeo del sidebar ni perder el estado del drawer).
 */
import { Injectable } from '@angular/core';
import {
  ActivatedRouteSnapshot,
  BaseRouteReuseStrategy,
  NavigationCancel,
  NavigationEnd,
  NavigationError,
  Router,
} from '@angular/router';

@Injectable()
export class DemoRefreshableRouteReuseStrategy extends BaseRouteReuseStrategy {
  private recargarProxima = false;

  solicitarRecarga(): void {
    this.recargarProxima = true;
  }

  limpiarRecarga(): void {
    this.recargarProxima = false;
  }

  override shouldReuseRoute(future: ActivatedRouteSnapshot, curr: ActivatedRouteSnapshot): boolean {
    if (this.recargarProxima && !future.routeConfig?.children && !curr.routeConfig?.children) {
      return false;
    }
    return super.shouldReuseRoute(future, curr);
  }
}

export async function refrescarVistaDemo(
  router: Router,
  strategy: DemoRefreshableRouteReuseStrategy,
): Promise<void> {
  const url = router.url;
  if (!url) return;
  strategy.solicitarRecarga();
  const sub = router.events.subscribe((ev) => {
    if (
      ev instanceof NavigationEnd ||
      ev instanceof NavigationCancel ||
      ev instanceof NavigationError
    ) {
      strategy.limpiarRecarga();
      sub.unsubscribe();
    }
  });
  try {
    await router.navigateByUrl(url, { onSameUrlNavigation: 'reload' });
  } catch {
    strategy.limpiarRecarga();
    sub.unsubscribe();
  }
}
