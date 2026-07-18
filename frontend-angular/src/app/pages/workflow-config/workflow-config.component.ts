import { Component } from '@angular/core';
import { FormsModule } from '@angular/forms';
import { MatCardModule } from '@angular/material/card';
import { MatFormFieldModule } from '@angular/material/form-field';
import { MatInputModule } from '@angular/material/input';
import { MatSelectModule } from '@angular/material/select';
import { MatButtonModule } from '@angular/material/button';
import { MatIconModule } from '@angular/material/icon';
import { MatChipsModule } from '@angular/material/chips';
import { DEFAULT_WORKFLOW, WorkflowNode } from '../../models';

@Component({
  selector: 'app-workflow-config',
  standalone: true,
  imports: [
    FormsModule,
    MatCardModule,
    MatFormFieldModule,
    MatInputModule,
    MatSelectModule,
    MatButtonModule,
    MatIconModule,
    MatChipsModule,
  ],
  template: `
    <div class="page">
      <header class="page-header">
        <h1>审批流程配置</h1>
        <p>拖拽式节点编排的轻量版 — 编辑节点属性并导出 workflow JSON</p>
      </header>

      <div class="grid-2">
        <section class="glass-card">
          <h3>流程节点</h3>
          @for (node of nodes; track node.id; let i = $index) {
            <div class="node-row">
              <mat-chip-set>
                <mat-chip>{{ i + 1 }}. {{ node.type }}</mat-chip>
              </mat-chip-set>
              <mat-form-field appearance="outline" class="full">
                <mat-label>节点名称</mat-label>
                <input matInput [(ngModel)]="node.name" />
              </mat-form-field>
              <mat-form-field appearance="outline" class="full">
                <mat-label>节点类型</mat-label>
                <mat-select [(ngModel)]="node.type">
                  <mat-option value="start">开始</mat-option>
                  <mat-option value="approval">审批</mat-option>
                  <mat-option value="notify">通知</mat-option>
                  <mat-option value="end">结束</mat-option>
                </mat-select>
              </mat-form-field>
              @if (node.type === 'approval' || node.type === 'notify') {
                <mat-form-field appearance="outline" class="full">
                  <mat-label>审批人/通知对象</mat-label>
                  <input matInput [(ngModel)]="node.approvers" placeholder="role:supervisor 或 user:admin" />
                </mat-form-field>
              }
              @if (node.type === 'approval') {
                <mat-form-field appearance="outline" class="full">
                  <mat-label>进入条件</mat-label>
                  <input matInput [(ngModel)]="node.condition" placeholder="amount >= 50000" />
                </mat-form-field>
              }
              <button mat-icon-button color="warn" (click)="removeNode(i)" [disabled]="nodes.length <= 2">
                <mat-icon>delete</mat-icon>
              </button>
            </div>
          }
          <button mat-stroked-button type="button" (click)="addNode()">
            <mat-icon>add</mat-icon> 添加节点
          </button>
        </section>

        <section class="glass-card">
          <h3>导出预览</h3>
          <pre class="json-preview">{{ exportJson }}</pre>
          <button mat-flat-button color="primary" type="button" (click)="copyJson()">复制 JSON</button>
          @if (copied) {
            <span class="hint">已复制到剪贴板</span>
          }
        </section>
      </div>
    </div>
  `,
  styles: `
    h3 { margin: 0 0 12px; font-size: 1rem; }
    .node-row {
      display: grid;
      grid-template-columns: 1fr auto;
      gap: 8px;
      padding: 12px 0;
      border-bottom: 1px solid #e5e6eb;
    }
    .full { grid-column: 1 / -1; width: 100%; }
    .json-preview {
      background: #0f172a;
      color: #e2e8f0;
      padding: 12px;
      border-radius: 8px;
      font-size: 12px;
      max-height: 360px;
      overflow: auto;
      white-space: pre-wrap;
    }
    .hint { margin-left: 12px; color: #00b42a; font-size: 0.85rem; }
  `,
})
export class WorkflowConfigComponent {
  nodes: WorkflowNode[] = structuredClone(DEFAULT_WORKFLOW);
  copied = false;

  get exportJson(): string {
    return JSON.stringify({ name: 'purchase_approval', version: 1, nodes: this.nodes }, null, 2);
  }

  addNode(): void {
    this.nodes.splice(this.nodes.length - 1, 0, {
      id: `n${Date.now()}`,
      name: '新审批节点',
      type: 'approval',
      approvers: 'role:supervisor',
      condition: '',
    });
  }

  removeNode(index: number): void {
    if (this.nodes.length <= 2) return;
    this.nodes.splice(index, 1);
  }

  async copyJson(): Promise<void> {
    await navigator.clipboard.writeText(this.exportJson);
    this.copied = true;
    setTimeout(() => (this.copied = false), 2000);
  }
}
