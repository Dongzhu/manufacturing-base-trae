import { Component } from '@angular/core';
import { RouterLink, RouterLinkActive, RouterOutlet } from '@angular/router';
import { MatToolbarModule } from '@angular/material/toolbar';
import { MatButtonModule } from '@angular/material/button';
import { MatIconModule } from '@angular/material/icon';

@Component({
  selector: 'app-root',
  standalone: true,
  imports: [RouterOutlet, RouterLink, RouterLinkActive, MatToolbarModule, MatButtonModule, MatIconModule],
  template: `
    <mat-toolbar color="primary" class="topbar">
      <span class="brand">智造 · 流程配置中心</span>
      <span class="spacer"></span>
      <a mat-button routerLink="/" routerLinkActive="active" [routerLinkActiveOptions]="{ exact: true }">首页</a>
      <a mat-button routerLink="/workflow" routerLinkActive="active">审批流程</a>
      <a mat-button routerLink="/schema-form" routerLinkActive="active">动态表单</a>
      <a mat-button href="http://localhost:3000" target="_blank" rel="noreferrer">Vue 管理端</a>
    </mat-toolbar>
    <router-outlet />
  `,
  styles: `
    .topbar { position: sticky; top: 0; z-index: 10; }
    .brand { font-weight: 600; letter-spacing: 0.02em; }
    .spacer { flex: 1; }
    a.active { background: rgba(255,255,255,0.12); }
  `,
})
export class AppComponent {}
