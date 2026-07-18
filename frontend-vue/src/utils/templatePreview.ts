import type { LayoutConfig, SchemaField } from '@/api/quality'
import { escapeHtml, renderLayoutToDocument } from './layoutRenderer'

export interface TemplatePreviewOptions {
  title: string
  fields: SchemaField[]
  htmlTemplate?: string
  cssOverride?: string
  jsOverride?: string
  layoutConfig?: LayoutConfig | null
  themeColor?: string
  values?: Record<string, unknown>
}

function sampleValueForField(field: SchemaField): unknown {
  if (field.type === 'number') {
    if (typeof field.min === 'number' && typeof field.max === 'number') {
      return Number(((field.min + field.max) / 2).toFixed(2))
    }
    return typeof field.min === 'number' ? field.min : 0
  }
  if (field.type === 'select') return field.options?.[0] ?? '合格'
  if (field.type === 'boolean') return true
  if (field.type === 'date') return new Date().toISOString().slice(0, 10)
  if (field.type === 'textarea') return field.placeholder || `${field.label || field.key}样例说明`
  if (field.type === 'section') return undefined
  return field.placeholder || `${field.label || field.key}样例值`
}

export function buildFieldSampleValues(fields: SchemaField[], values: Record<string, unknown> = {}): Record<string, unknown> {
  const result: Record<string, unknown> = {}
  for (const field of fields) {
    if (!field.key || field.type === 'section') continue
    result[field.key] = values[field.key] ?? sampleValueForField(field)
  }
  return result
}

export function createFallbackLayoutFromFields(fields: SchemaField[], title: string, themeColor = '#165DFF'): LayoutConfig {
  return {
    components: [
      {
        id: 'preview-header',
        type: 'header',
        props: { title: title || '质量检验报告', subtitle: '字段定义实时预览', accent: themeColor },
      },
      {
        id: 'preview-meta',
        type: 'meta-info',
        props: { fields: ['inspection_no', 'inspection_type', 'inspection_date', 'result'], columns: 4 },
      },
      {
        id: 'preview-section',
        type: 'section',
        props: { title: '检验字段预览'},
      },
      {
        id: 'preview-measurements',
        type: 'measurement-grid',
        props: { columns: 2, showUnit: true, showStatus: true },
      },
      {
        id: 'preview-footer',
        type: 'footer',
        props: { company: '智造全链路管控系统', showTime: true },
      },
    ],
    style: fields.map((field) => field.type === 'section' ? `/* ${field.label || field.key} */` : '').filter(Boolean).join('\n'),
  }
}

function getPathValue(source: Record<string, unknown>, path: string): unknown {
  return path.split('.').reduce<unknown>((current, key) => {
    if (current && typeof current === 'object') return (current as Record<string, unknown>)[key]
    return undefined
  }, source)
}

function interpolateTemplate(template: string, context: Record<string, unknown>): string {
  return template.replace(/\{\{\s*([\w.]+)\s*\}\}/g, (_match, key: string) => escapeHtml(getPathValue(context, key)))
}

function sanitizeCss(css = ''): string {
  return css
    .replace(/@import/gi, '')
    .replace(/javascript:/gi, '')
    .replace(/expression\s*\(/gi, '')
}

function scriptPreview(js = ''): string {
  if (!js.trim()) return ''
  return `<aside style="margin:16px 0;padding:12px 14px;border:1px dashed #f59e0b;border-radius:10px;background:#fffbeb;color:#92400e;font-size:12px">
    <strong>脚本覆盖预览</strong>
    <div style="margin-top:6px">浏览器预览不会执行脚本；保存/高级渲染时会随请求发送。</div>
    <pre style="white-space:pre-wrap;margin:8px 0 0;color:#78350f">${escapeHtml(js.slice(0, 800))}</pre>
  </aside>`
}

export function buildTemplatePreviewHtml(options: TemplatePreviewOptions): string {
  const fields = options.fields ?? []
  const measurements = buildFieldSampleValues(fields, options.values)
  const context: Record<string, unknown> = {
    templateName: options.title || '质量检验报告',
    inspection_no: 'QC-20260621-001',
    inspection_type: '来料检验',
    inspection_date: new Date().toISOString().slice(0, 10),
    result: 'pass',
    resultLabel: '合格',
    measurements,
    schemaFields: fields,
    generatedAt: new Date().toLocaleString('zh-CN'),
  }

  const css = sanitizeCss(options.cssOverride || '')
  if (options.htmlTemplate?.trim()) {
    const html = interpolateTemplate(options.htmlTemplate, context)
    return `<!DOCTYPE html>
<html lang="zh-CN">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width,initial-scale=1">
<style>
*,*::before,*::after{box-sizing:border-box}
body{font-family:"Microsoft YaHei","PingFang SC","Helvetica Neue",Arial,sans-serif;margin:0;padding:32px 40px;color:#1d2129;background:#fff;line-height:1.6;font-size:14px}
${css}
</style>
</head>
<body>${html}${scriptPreview(options.jsOverride)}</body>
</html>`
  }

  const layout = options.layoutConfig || createFallbackLayoutFromFields(fields, options.title, options.themeColor)
  const documentHtml = renderLayoutToDocument(layout, {
    templateName: options.title || '质量检验报告',
    inspectionNo: 'QC-20260621-001',
    inspectionType: '来料检验',
    inspectionDate: new Date().toISOString().slice(0, 10),
    result: 'pass',
    resultLabel: '合格',
    measurements,
    schemaFields: fields,
    generatedAt: new Date().toLocaleString('zh-CN'),
  })
  return documentHtml.replace('</style>', `${css}\n</style>`).replace('</body>', `${scriptPreview(options.jsOverride)}</body>`)
}
