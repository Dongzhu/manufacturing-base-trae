import { Component, OnInit } from '@angular/core';
import { FormBuilder, FormGroup, ReactiveFormsModule, Validators } from '@angular/forms';
import { MatCardModule } from '@angular/material/card';
import { MatFormFieldModule } from '@angular/material/form-field';
import { MatInputModule } from '@angular/material/input';
import { MatSelectModule } from '@angular/material/select';
import { MatCheckboxModule } from '@angular/material/checkbox';
import { MatButtonModule } from '@angular/material/button';
import { DEMO_IQC_SCHEMA, SchemaDefinition, SchemaField } from '../../models';

@Component({
  selector: 'app-schema-form-demo',
  standalone: true,
  imports: [
    ReactiveFormsModule,
    MatCardModule,
    MatFormFieldModule,
    MatInputModule,
    MatSelectModule,
    MatCheckboxModule,
    MatButtonModule,
  ],
  template: `
    <div class="page">
      <header class="page-header">
        <h1>动态检验表单</h1>
        <p>根据 JSON Schema 字段定义生成 Reactive Form，校验规则与 Vue 质检模块一致</p>
      </header>

      <div class="grid-2">
        <form class="glass-card" [formGroup]="form" (ngSubmit)="submit()">
          <h3>IQC 来料检验（演示）</h3>
          @for (field of schema.fields; track field.key) {
            @switch (field.type) {
              @case ('number') {
                <mat-form-field appearance="outline" class="full">
                  <mat-label>{{ field.label ?? field.key }}</mat-label>
                  <input matInput type="number" [formControlName]="field.key" />
                  @if (field.min != null && field.max != null) {
                    <mat-hint>范围 {{ field.min }} ~ {{ field.max }}</mat-hint>
                  }
                </mat-form-field>
              }
              @case ('select') {
                <mat-form-field appearance="outline" class="full">
                  <mat-label>{{ field.label ?? field.key }}</mat-label>
                  <mat-select [formControlName]="field.key">
                    @for (opt of field.options ?? []; track opt) {
                      <mat-option [value]="opt">{{ opt }}</mat-option>
                    }
                  </mat-select>
                </mat-form-field>
              }
              @case ('boolean') {
                <mat-checkbox [formControlName]="field.key">{{ field.label ?? field.key }}</mat-checkbox>
              }
              @default {
                <mat-form-field appearance="outline" class="full">
                  <mat-label>{{ field.label ?? field.key }}</mat-label>
                  <input matInput [formControlName]="field.key" />
                </mat-form-field>
              }
            }
          }
          <button mat-flat-button color="primary" type="submit" [disabled]="form.invalid">提交测量值</button>
          @if (result) {
            <pre class="result">{{ result }}</pre>
          }
        </form>

        <section class="glass-card">
          <h3>Schema 定义</h3>
          <pre class="json-preview">{{ schemaJson }}</pre>
        </section>
      </div>
    </div>
  `,
  styles: `
    h3 { margin: 0 0 16px; }
    .full { width: 100%; display: block; margin-bottom: 8px; }
    .json-preview, .result {
      background: #0f172a;
      color: #e2e8f0;
      padding: 12px;
      border-radius: 8px;
      font-size: 12px;
      overflow: auto;
    }
    .result { margin-top: 16px; background: #14532d; }
  `,
})
export class SchemaFormDemoComponent implements OnInit {
  schema: SchemaDefinition = DEMO_IQC_SCHEMA;
  form!: FormGroup;
  result = '';

  constructor(private fb: FormBuilder) {}

  ngOnInit(): void {
    this.rebuildForm(this.schema);
  }

  get schemaJson(): string {
    return JSON.stringify(this.schema, null, 2);
  }

  private rebuildForm(schema: SchemaDefinition): void {
    const group: Record<string, unknown> = {};
    for (const field of schema.fields) {
      const validators = [];
      if (field.required) validators.push(Validators.required);
      if (field.type === 'number' && field.min != null) validators.push(Validators.min(field.min));
      if (field.type === 'number' && field.max != null) validators.push(Validators.max(field.max));
      const initial = field.type === 'boolean' ? false : field.type === 'select' ? (field.options?.[0] ?? '') : '';
      group[field.key] = [initial, validators];
    }
    this.form = this.fb.group(group);
  }

  submit(): void {
    if (this.form.invalid) return;
    this.result = JSON.stringify(this.form.getRawValue(), null, 2);
  }
}
