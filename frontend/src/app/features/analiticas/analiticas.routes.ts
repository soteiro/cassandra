import { Routes } from '@angular/router';

export const analiticasRoutes: Routes = [
  {
    path: '',
    loadComponent: () => import('./pages/analiticas/analiticas').then((m) => m.Analiticas),
  },
];
