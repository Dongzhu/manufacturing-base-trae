import { Component } from '@angular/core';
import { RouterLink } from '@angular/router';
import { MatCardModule } from '@angular/material/card';
import { MatButtonModule } from '@angular/material/button';
import { MatIconModule } from '@angular/material/icon';

@Component({
  selector: 'app-home',
  standalone: true,
  imports: [RouterLink, MatCardModule, MatButtonModule, MatIconModule],
  template: `
    <div class="page">
      <header class="page-header">
        <h1>Angular 流程与表单引擎</h1>
        <p>Phase 2 — 复杂审批配置 + JSON Schema 动态表单（与 Vue 质检模板字段模型对齐）</p>
      </header>
      <div class="grid-2">
        <mat-card class="glass-card">
          <mat-card-header>
            <mat-icon mat-card-avatar>account_tree</mat-icon>
            <mat-card-title>审批流程配置</mat-card-title>
            <mat-card-subtitle>节点、条件、审批人可视化编排</mat-card-subtitle>
          </mat-card-header>
          <mat-card-content>
            <p>配置采购/工单等单据的多级审批路径，导出 JSON 供后端 workflow 引擎消费。</p>
          </mat-card-content>
          <mat-card-actions>
            <a mat-flat-button color="primary" routerLink="/workflow">进入配置</a>
          </mat-card-actions>
        </mat-card>
        <mat-card class="glass-card">
          <mat-card-header>
            <mat-icon mat-card-avatar>dynamic_form</mat-icon>
            <mat-card-title>动态检验表单</mat-card-title>
            <mat-card-subtitle>Reactive Forms + Schema 驱动</mat-card-subtitle>
          </mat-card-header>
          <mat-card-content>
            <p>根据 IQC/IPQC 模板字段定义实时渲染表单，校验规则与 Vue DynamicSchemaForm 一致。</p>
          </mat-card-content>
          <mat-card-actions>
            <a mat-flat-button color="primary" routerLink="/schema-form">预览表单</a>
          </mat-card-actions>
        </mat-card>
      </div>
    </div>
  `,
})
export class HomeComponent {}
