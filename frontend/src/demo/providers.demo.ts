import {
  ApplicationRef,
  EnvironmentInjector,
  createComponent,
  inject,
  provideAppInitializer,
  type ComponentRef,
  type EnvironmentProviders,
  type Provider,
} from '@angular/core';
import type { HttpInterceptorFn } from '@angular/common/http';
import { RouteReuseStrategy, Router } from '@angular/router';
import { cargarApi, demoInterceptor } from './demo.interceptor';
import { montarAvisoDemo } from './demo-banner';
import { DemoRefreshableRouteReuseStrategy, refrescarVistaDemo } from './demo-refresh.strategy';
import type { DemoMcpDrawer } from './ui/demo-mcp-drawer';

const EVENTO_MUTACION_DEMO = 'cassandra:demo-mutado';

/** Build `demo`: la API se responde en el navegador, se muestra el aviso y el Agente MCP. */
export const demoInterceptors: HttpInterceptorFn[] = [demoInterceptor];
export const demoProviders: (Provider | EnvironmentProviders)[] = [
  DemoRefreshableRouteReuseStrategy,
  { provide: RouteReuseStrategy, useExisting: DemoRefreshableRouteReuseStrategy },
  provideAppInitializer(() => {
    const router = inject(Router);
    const appRef = inject(ApplicationRef);
    const injector = inject(EnvironmentInjector);
    const reuseStrategy = inject(DemoRefreshableRouteReuseStrategy);

    // Sin await: la API simulada baja en paralelo con las rutas, sin bloquear el arranque.
    void cargarApi();

    let drawerRef: ComponentRef<DemoMcpDrawer> | null = null;
    let cargandoDrawer: Promise<ComponentRef<DemoMcpDrawer>> | null = null;

    const aviso = montarAvisoDemo({
      onAbrirAgente: () => {
        void abrirDrawer();
      },
    });

    async function abrirDrawer(): Promise<void> {
      if (!drawerRef) {
        cargandoDrawer ??= import('./ui/demo-mcp-drawer').then(({ DemoMcpDrawer: Drawer }) => {
          const host = document.createElement('div');
          document.body.append(host);
          const ref = createComponent(Drawer, {
            environmentInjector: injector,
            hostElement: host,
          });
          ref.instance.configurarCallbackEstado((abierto) =>
            aviso.actualizarAgenteAbierto(abierto),
          );
          appRef.attachView(ref.hostView);
          ref.changeDetectorRef.detectChanges();
          drawerRef = ref;
          return ref;
        });
        await cargandoDrawer;
      }
      drawerRef?.instance.abrir();
    }

    if (typeof window !== 'undefined') {
      window.addEventListener(EVENTO_MUTACION_DEMO, () => {
        void refrescarVistaDemo(router, reuseStrategy);
      });
    }
  }),
];
