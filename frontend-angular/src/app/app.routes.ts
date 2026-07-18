import { Routes } from '@angular/router';

export const routes: Routes = [
  { path: '', loadComponent: () => import('./pages/home/home.component').then((m) => m.HomeComponent) },
  {
    path: 'workflow',
    loadComponent: () => import('./pages/workflow-config/workflow-config.component').then((m) => m.WorkflowConfigComponent),
  },
  {
    path: 'schema-form',
    loadComponent: () => import('./pages/schema-form-demo/schema-form-demo.component').then((m) => m.SchemaFormDemoComponent),
  },
  { path: '**', redirectTo: '' },
];
