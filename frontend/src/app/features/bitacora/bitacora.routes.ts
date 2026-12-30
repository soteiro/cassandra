import { Routes } from '@angular/router';

export const bitacoraRoutes: Routes = [
  {
    path: '',
    loadComponent: () => import('./pages/bitacora/bitacora').then((m) => m.Bitacora),
  },
];
