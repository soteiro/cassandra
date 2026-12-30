import { Routes } from '@angular/router';
import { authGuard } from './core/auth/auth.guard';
import { serverConfiguredGuard } from './core/server/server-configured.guard';
import { environment } from '../environments/environment';

/** La demo de portafolio no incluye CRM, bitácora ni finanzas: esas rutas caen al inicio. */
const fueraDeLaDemo = () => !environment.demo;

export const routes: Routes = [
  {
    path: '',
    redirectTo: 'home',
    pathMatch: 'full',
  },
  {
    path: 'servidor',
    loadComponent: () => import('./features/auth/pages/servidor/servidor').then((m) => m.Servidor),
  },
  {
    path: 'login',
    canActivate: [serverConfiguredGuard],
    loadComponent: () => import('./features/auth/pages/login/login').then((m) => m.Login),
  },
  {
    path: '',
    canActivate: [serverConfiguredGuard, authGuard],
    loadComponent: () => import('./core/layout/main-layout/main-layout').then((m) => m.MainLayout),
    children: [
      {
        path: 'home',
        loadChildren: () => import('./features/home/home.routes').then((m) => m.homeRoutes),
      },
      {
        path: 'proyectos',
        loadChildren: () =>
          import('./features/proyectos/proyectos.routes').then((m) => m.proyectosRoutes),
      },
      {
        path: 'crm',
        canMatch: [fueraDeLaDemo],
        loadChildren: () => import('./features/crm/crm.routes').then((m) => m.crmRoutes),
      },
      {
        path: 'bitacora',
        canMatch: [fueraDeLaDemo],
        loadChildren: () =>
          import('./features/bitacora/bitacora.routes').then((m) => m.bitacoraRoutes),
      },
      {
        path: 'persona/:id',
        redirectTo: 'crm/persona/:id',
      },
      {
        path: 'finanzas',
        canMatch: [fueraDeLaDemo],
        loadChildren: () =>
          import('./features/finanzas/finanzas.routes').then((m) => m.finanzasRoutes),
      },
      {
        path: 'calendario',
        loadChildren: () =>
          import('./features/calendario/calendario.routes').then((m) => m.calendarioRoutes),
      },
      {
        path: 'revision',
        loadChildren: () =>
          import('./features/revision/revision.routes').then((m) => m.revisionRoutes),
      },
      {
        path: 'analiticas',
        loadChildren: () =>
          import('./features/analiticas/analiticas.routes').then((m) => m.analiticasRoutes),
      },
      {
        path: 'configuracion',
        loadChildren: () =>
          import('./features/configuracion/configuracion.routes').then(
            (m) => m.configuracionRoutes,
          ),
      },
      {
        path: 'claves-api',
        redirectTo: 'configuracion/claves-api',
        pathMatch: 'full',
      },
      {
        path: 'docs',
        loadChildren: () => import('./features/docs/docs.routes').then((m) => m.docsRoutes),
      },
    ],
  },
  {
    path: '**',
    redirectTo: '/home',
  },
];
