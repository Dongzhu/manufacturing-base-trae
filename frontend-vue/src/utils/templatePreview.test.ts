import { describe, expect, it } from 'vitest'
import {
  buildFieldSampleValues,
  buildTemplatePreviewHtml,
  createFallbackLayoutFromFields,
} from './templatePreview'
import type { SchemaField } from '@/api/quality'

describe('templatePreview', () => {
  const fields: SchemaField[] = [
    { key: 'dimension', type: 'number', label: '尺寸', unit: 'mm', min: 9.8, max: 10.2, required: true },
    { key: 'appearance', type: 'select', label: '外观', options: ['良好', '有瑕疵'] },
    { key: 'remark', type: 'textarea', label: '备注', placeholder: '输入备注'},
  ]

  it('从字段定义生成可用于预览的样例数据', () => {
    const values = buildFieldSampleValues(fields)

    expect(values.dimension).toBe(10)
    expect(values.appearance).toBe('良好')
    expect(values.remark).toBe('输入备注')
  })

  it('没有布局配置时从字段定义生成兜底报告布局', () => {
    const layout = createFallbackLayoutFromFields(fields, '来料检验模板', '#0ea5e9')

    expect(layout.components[0].type).toBe('header')
    expect(layout.components.some((component) => component.type === 'measurement-grid')).toBe(true)
    expect(JSON.stringify(layout)).toContain('来料检验模板')
  })

  it('合成 HTML/CSS/Layout 覆盖后的预览文档', () => {
    const html = buildTemplatePreviewHtml({
      title: '过程检验报告',
      fields,
      htmlTemplate: '<main><h1>{{templateName}}</h1><p>{{measurements.appearance}}</p></main>',
      cssOverride: 'h1 { color: #f97316; }',
      jsOverride: 'context.resultLabel = "通过";',
      layoutConfig: null,
      themeColor: '#f97316',
      values: { appearance: '良好'},
    })

    expect(html).toContain('<style>')
    expect(html).toContain('color: #f97316')
    expect(html).toContain('过程检验报告')
    expect(html).toContain('良好')
    expect(html).toContain('脚本覆盖预览')
  })
})
