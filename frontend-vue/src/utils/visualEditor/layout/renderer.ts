/**
 * layout/renderer.ts
 *
 * 增强版布局渲染引擎
 * 将 LayoutConfigV2 渲染为安全 HTML
 */

import type { LayoutConfigV2, LayoutArea } from './types'
import { generateLayoutCSS } from './engine'

// ============ 安全工具 ============

function escapeHtml(text: unknown): string {
  const s = text == null ? '' : String(text)
  return s
    .replace(/&/g, '&amp;')
    .replace(/</g, '&lt;')
    .replace(/>/g, '&gt;')
    .replace(/"/g, '&quot;')
    .replace(/'/g, '&#39;')
}

function isSafeUrl(url: string): boolean {
  if (!url) return false
  const lower = url.toLowerCase().trim()
  return (
    lower.startsWith('http://') ||
    lower.startsWith('https://') ||
    lower.startsWith('/') ||
    lower.startsWith('#') ||
    lower.startsWith('data:image/')
  )
}

function sanitizeStyle(style: string): string {
  if (!style) return ''
  return style
    ?.replace(/javascript:/gi, '')
    .replace(/expression\s*\(/gi, '')
    .replace(/@import/gi, '')
    .replace(/behavior\s*:/gi, '')
    .replace(/-moz-binding/gi, '')
}

// ============ 渲染上下文 ============
export interface RenderContext {
  [key: string]: unknown
}

// ============ 布局渲染器 ============
export class LayoutRenderer {
  private config: LayoutConfigV2
  private context: RenderContext
  private maxDepth = 10

  constructor(config: LayoutConfigV2, context: RenderContext = {}) {
    this.config = JSON.parse(JSON.stringify(config))
    this.context = context
  }

  // ============ 主渲染入口 ============

  render(): string {
    const containerStyle = this.generateContainerStyle()
    const areasHtml = this.renderAreas()
    const componentsHtml = this.renderComponents()

    return `<div class="layout-container" style="${escapeHtml(containerStyle)}">
      ${areasHtml}
      ${componentsHtml}
    </div>`
  }

  // ============ 生成容器样式 ============

  private generateContainerStyle(): string {
    const styles: string[] = []
    const c = this.config
    if (c) styles.push(`display: ${c.direction === 'grid' ? 'grid' : c.direction === 'absolute' ? 'block' : 'flex'}`)

    if (c.direction === 'row' || c.direction === 'column') {
      styles.push(`flex-direction: ${c.direction}`)
    }

    if (c.gridTemplateColumns) styles.push(`grid-template-columns: ${c.gridTemplateColumns}`)
    if (c.gridTemplateRows) styles.push(`grid-template-rows: ${c.gridTemplateRows}`)
    if (c.gridTemplateAreas) styles.push(`grid-template-areas: ${c.gridTemplateAreas}`)

    if (c.gap) styles.push(`gap: ${c.gap}`)
    if (c.padding) styles.push(`padding: ${c.padding}`)
    if (c.margin) styles.push(`margin: ${c.margin}`)
    if (c.background) styles.push(`background: ${c.background}`)
    if (c.border) styles.push(`border: ${c.border}`)
    if (c.borderRadius) styles.push(`border-radius: ${c.borderRadius}`)
    if (c.width) styles.push(`width: ${c.width}`)
    if (c.height) styles.push(`height: ${c.height}`)
    if (c.minHeight) styles.push(`min-height: ${c.minHeight}`)
    if (c.maxWidth) styles.push(`max-width: ${c.maxWidth}`)
    if (c.overflow) styles.push(`overflow: ${c.overflow}`)
    if (c.position) styles.push(`position: ${c.position}`)

    return styles.join(';')
  }

  // ============ 渲染区域 ============

  private renderAreas(): string {
    if (!this.config.areas?.length) return ''

    return this.config.areas
      .map((area) => {
        const style = this.generateAreaStyle(area)
        return `<div class="layout-area" data-area="${area.id}" style="${escapeHtml(style)}">
          <div class="area-label" style="font-size:12px;color:#86909c;margin-bottom:8px">${escapeHtml(area.name)}</div>
          <div class="area-content"></div>
        </div>`
      })
      .join('')
  }

  private generateAreaStyle(area: LayoutArea): string {
    const styles: string[] = []

    if (area.gridArea) styles.push(`grid-area: ${area.gridArea}`)
    if (area.width) styles.push(`width: ${this.sizeToCss(area.width)}`)
    if (area.height) styles.push(`height: ${this.sizeToCss(area.height)}`)
    if (area.minWidth) styles.push(`min-width: ${area.minWidth}`)
    if (area.maxWidth) styles.push(`max-width: ${area.maxWidth}`)
    if (area.minHeight) styles.push(`min-height: ${area.minHeight}`)
    if (area.maxHeight) styles.push(`max-height: ${area.maxHeight}`)
    if (area.flex) styles.push(`flex: ${area.flex}`)
    if (area.position) styles.push(`position: ${area.position}`)
    if (area.top) styles.push(`top: ${area.top}`)
    if (area.left) styles.push(`left: ${area.left}`)
    if (area.right) styles.push(`right: ${area.right}`)
    if (area.bottom) styles.push(`bottom: ${area.bottom}`)
    if (area.zIndex) styles.push(`z-index: ${area.zIndex}`)
    if (area.padding) styles.push(`padding: ${area.padding}`)
    if (area.margin) styles.push(`margin: ${area.margin}`)
    if (area.background) styles.push(`background: ${area.background}`)
    if (area.border) styles.push(`border: ${area.border}`)
    if (area.borderRadius) styles.push(`border-radius: ${area.borderRadius}`)
    if (area.overflow) styles.push(`overflow: ${area.overflow}`)

    return styles.join(';')
  }

  private sizeToCss(size: { strategy: string; value: string | number; min?: string; max?: string }): string {
    switch (size.strategy) {
      case 'fixed':
        return typeof size.value === 'number' ? `${size.value}px` : String(size.value)
      case 'percentage':
        return typeof size.value === 'number' ? `${size.value}%` : String(size.value)
      case 'fraction':
        return typeof size.value === 'number' ? `${size.value}fr` : String(size.value)
      case 'auto':
        return 'auto'
      case 'minmax':
        return `minmax(${size.min || '0px'}, ${size.max || '1fr'})`
      default:
        return String(size.value)
    }
  }

  // ============ 渲染组件 ============

  private renderComponents(): string {
    if (!this.config.components?.length) return ''

    return this.config.components
      .map((comp) => this.renderComponent(comp, 0))
      .join('')
  }

  private renderComponent(comp: any, depth: number): string {
    if (depth > this.maxDepth) return ''
    if (!comp || !comp.type) return ''

    const props = comp.props || {}
    const childrenHtml = (comp.children || [])
      .map((child: any) => this.renderComponent(child, depth + 1))
      .join('')

    switch (comp.type) {
      case 'header':
        return this.renderHeader(props)
      case 'section':
        return this.renderSection(props, childrenHtml)
      case 'card':
        return this.renderCard(props, childrenHtml)
      case 'flex-row':
        return this.renderFlexContainer(props, comp.children || [], depth, 'row')
      case 'flex-col':
        return this.renderFlexContainer(props, comp.children || [], depth, 'column')
      case 'grid':
        return this.renderGridContainer(props, comp.children || [], depth)
      case 'tabs':
        return this.renderTabsContainer(props, comp.children || [], depth)
      case 'absolute':
        return this.renderAbsoluteContainer(props, comp.children || [], depth)
      case 'columns':
        return this.renderColumns(props, comp.children || [], depth)
      case 'heading':
        return this.renderHeading(props)
      case 'text':
        return this.renderText(props)
      case 'table':
        return this.renderTable(props)
      case 'measurement-grid':
        return this.renderMeasurementGrid(props)
      case 'meta-info':
        return this.renderMetaInfo(props)
      case 'image':
        return this.renderImage(props)
      case 'signature':
        return this.renderSignature(props)
      case 'barcode':
        return this.renderBarcode(props)
      case 'qrcode':
        return this.renderQrCode(props)
      case 'chart':
        return this.renderChart(props)
      case 'richtext':
        return this.renderRichText(props)
      case 'condition':
        return this.renderCondition(props, childrenHtml)
      case 'repeat':
        return this.renderRepeat(props, comp.children || [], depth)
      case 'hr':
        return this.renderHr(props)
      case 'spacer':
        return this.renderSpacer(props)
      case 'footer':
        return this.renderFooter(props)
      default:
        return ''
    }
  }

  // ============ 组件渲染器 ============

  private renderHeader(props: Record<string, unknown>): string {
    const title = escapeHtml(props.title || this.context.templateName || '质量检验报告')
    const subtitle = escapeHtml(props.subtitle || '')
    const accent = escapeHtml(String(props.accent || '#165DFF'))
    const subtitleHtml = subtitle
      ? `<p style="margin:6px 0 0;font-size:13px;color:#4e5969">${subtitle}</p>`
      : ''
    return `<div style="text-align:center;border-bottom:3px solid ${accent};padding:24px 0 16px;margin-bottom:20px">
      <h1 style="margin:0;font-size:22px;font-weight:700;color:${accent}">${title}</h1>
      ${subtitleHtml}
    </div>`
  }

  private renderSection(props: Record<string, unknown>, childrenHtml: string): string {
    const title = escapeHtml(props.title || '')
    const titleHtml = title
      ? `<h3 style="margin:0 0 12px;font-size:15px;font-weight:600;color:#1d2129;padding-left:10px;border-left:3px solid #165DFF">${title}</h3>`
      : ''
    return `<div style="margin-bottom:20px">${titleHtml}${childrenHtml}</div>`
  }

  private renderCard(props: Record<string, unknown>, childrenHtml: string): string {
    const title = escapeHtml(props.title || '')
    const bordered = props.bordered !== false
    const shadow = props.shadow === true
    const padding = escapeHtml(String(props.padding || '16px'))
    const border = bordered ? 'border:1px solid #e5e6eb;' : ''
    const shadowStyle = shadow ? 'box-shadow:0 2px 8px rgba(0,0,0,0.06);' : ''
    const titleHtml = title
      ? `<div style="font-size:14px;font-weight:600;color:#1d2129;margin-bottom:12px;padding-bottom:8px;border-bottom:1px solid #f2f3f5">${title}</div>`
      : ''
    return `<div style="${border}${shadowStyle}border-radius:8px;padding:${padding};margin-bottom:16px;background:#fff">
      ${titleHtml}${childrenHtml}
    </div>`
  }

  private renderFlexContainer(
    props: Record<string, unknown>,
    children: any[],
    depth: number,
    direction: 'row' | 'column',
  ): string {
    const gap = escapeHtml(String(props.gap || '12px'))
    const justify = escapeHtml(String(props.justify || 'flex-start'))
    const align = escapeHtml(String(props.align || 'stretch'))
    const wrap = props.wrap === true
    const style = `display:flex;flex-direction:${direction};gap:${gap};justify-content:${justify};align-items:${align}${wrap ? ';flex-wrap:wrap' : ''}`
    const childrenHtml = children.map((c) => this.renderComponent(c, depth + 1)).join('')
    return `<div style="${style}">${childrenHtml}</div>`
  }

  private renderGridContainer(props: Record<string, unknown>, children: any[], depth: number): string {
    const gap = escapeHtml(String(props.gap || '12px'))
    const templateColumns = escapeHtml(String(props.templateColumns || ''))
    const colCount = Math.min(Math.max(Number(props.columns) || 3, 1), 12)
    const cols = templateColumns || `repeat(${colCount}, minmax(0, 1fr))`
    const style = `display:grid;grid-template-columns:${cols};gap:${gap}`
    const childrenHtml = children.map((c) => this.renderComponent(c, depth + 1)).join('')
    return `<div style="${style}">${childrenHtml}</div>`
  }

  private renderTabsContainer(props: Record<string, unknown>, children: any[], depth: number): string {
    const tabLabels = Array.isArray(props.tabLabels) ? props.tabLabels : ['标签1', '标签2']
    const activeIndex = Math.min(Math.max(Number(props.activeIndex) || 0, 0), children.length - 1)
    const labelsHtml = tabLabels
      .map((label, i) => {
        const isActive = i === activeIndex
        const style = isActive
          ? 'padding:8px 16px;font-size:13px;font-weight:600;color:#165DFF;border-bottom:2px solid #165DFF;cursor:pointer'
          : 'padding:8px 16px;font-size:13px;color:#4e5969;border-bottom:2px solid transparent;cursor:pointer'
        return `<span style="${style}">${escapeHtml(label)}</span>`
      })
      .join('')
    const activeChild = children[activeIndex]
    const contentHtml = activeChild ? this.renderComponent(activeChild, depth + 1) : ''
    return `<div style="margin-bottom:16px">
      <div style="display:flex;gap:4px;border-bottom:1px solid #e5e6eb;margin-bottom:12px">${labelsHtml}</div>
      <div>${contentHtml}</div>
    </div>`
  }

  private renderAbsoluteContainer(props: Record<string, unknown>, children: any[], depth: number): string {
    const width = escapeHtml(String(props.width || '100%'))
    const height = escapeHtml(String(props.height || '400px'))
    const style = `position:relative;width:${width};height:${height};margin-bottom:16px;background:#fafafa;border:1px dashed #e5e6eb;border-radius:8px;overflow:hidden`
    const childrenHtml = children.map((c) => this.renderComponent(c, depth + 1)).join('')
    return `<div style="${style}">${childrenHtml}</div>`
  }

  private renderColumns(props: Record<string, unknown>, children: any[], depth: number): string {
    const colCount = Math.min(Math.max(Number(props.columns) || 2, 1), 4)
    const gap = escapeHtml(String(props.gap || '16px'))
    const perCol = Math.ceil(children.length / colCount) || 1
    const cols: string[] = []
    for (let i = 0; i < colCount; i++) {
      const colChildren = children.slice(i * perCol, (i + 1) * perCol)
      const inner = colChildren.map((c) => this.renderComponent(c, depth + 1)).join('')
      cols.push(`<div style="flex:1;min-width:0">${inner}</div>`)
    }
    return `<div style="display:flex;gap:${gap};flex-wrap:wrap">${cols.join('')}</div>`
  }

  private renderHeading(props: Record<string, unknown>): string {
    const level = Math.min(Math.max(Number(props.level) || 3, 1), 6)
    const text = escapeHtml(props.text || '')
    return `<h${level} style="margin:12px 0 8px;font-weight:600;color:#1d2129">${text}</h${level}>`
  }

  private renderText(props: Record<string, unknown>): string {
    const text = escapeHtml(props.text || '')
    return `<p style="margin:8px 0;color:#4e5969;line-height:1.6">${text}</p>`
  }

  private renderTable(props: Record<string, unknown>): string {
    const headers = Array.isArray(props.headers) ? props.headers : []
    const striped = props.striped !== false
    const headerCells = headers
      ?.map((h) => `<th style="border:1px solid #e5e6eb;padding:8px 12px;background:#f2f3f5;font-weight:600;text-align:left">${escapeHtml(h)}</th>`)
      .join('')
    const rows = Array.isArray(props.rows) ? (props.rows as string[][]) : []
    const rowsHtml = rows
      .map(
        (row, i) =>
          `<tr${striped && i % 2 === 1 ? ' style="background:#fafafa"' : ''}>` +
          row.map((cell) => `<td style="border:1px solid #e5e6eb;padding:8px 12px">${escapeHtml(cell)}</td>`).join('') +
          `</tr>`,
      )
      .join('')
    return `<table style="width:100%;border-collapse:collapse;font-size:13px;margin:8px 0">
      <thead><tr>${headerCells}</tr></thead>
      <tbody>${rowsHtml}</tbody>
    </table>`
  }

  private renderMeasurementGrid(props: Record<string, unknown>): string {
    const fields = (this.context.schemaFields as any[]) || []
    const measurements = (this.context.measurements as Record<string, unknown>) || {}
    const colCount = Math.min(Math.max(Number(props.columns) || 2, 1), 4)
    const showUnit = props.showUnit !== false
    const showStatus = props.showStatus !== false

    if (!fields.length) {
      return '<p style="color:#86909c;margin:8px 0">暂无测量字段定义</p>'
    }

    const cells = fields.map((f) => {
      const val = measurements[f.key]
      const valDisplay = val != null ? escapeHtml(String(val)) : '<span style="color:#c0c4cc">—</span>'
      const unit = showUnit && f.unit ? ` <span style="color:#86909c;font-size:12px">${escapeHtml(f.unit)}</span>` : ''
      let statusBadge = ''
      if (showStatus && f.type === 'number' && val != null) {
        const numVal = Number(val)
        const passMin = f.min != null ? numVal >= f.min : true
        const passMax = f.max != null ? numVal <= f.max : true
        const isPass = passMin && passMax
        statusBadge = ` <span style="display:inline-block;padding:2px 8px;border-radius:10px;font-size:11px;font-weight:600;background:${isPass ? '#e8ffea' : '#ffece8'};color:${isPass ? '#00B42A' : '#F53F3F'}">${isPass ? '合格' : '超差'}</span>`
      }
      return `<div style="background:#f7f8fa;border:1px solid #e5e6eb;border-radius:8px;padding:12px 14px">
        <div style="font-size:12px;color:#86909c;margin-bottom:4px">${escapeHtml(f.label || f.key)}${f.required ? ' <span style="color:#F53F3F">*</span>' : ''}</div>
        <div style="font-size:14px;font-weight:500;color:#1d2129">${valDisplay}${unit}${statusBadge}</div>
      </div>`
    })

    return `<div style="display:grid;grid-template-columns:repeat(${colCount},minmax(0,1fr));gap:10px;margin:8px 0">${cells.join('')}</div>`
  }

  private renderMetaInfo(props: Record<string, unknown>): string {
    const fieldKeys = Array.isArray(props.fields) ? props.fields : ['inspection_no', 'inspection_type', 'inspection_date', 'result']
    const colCount = Math.min(Math.max(Number(props.columns) || 2, 1), 4)

    const labelMap: Record<string, string> = {
      inspection_no: '检验单号',
      inspection_type: '检验类型',
      inspection_date: '检验日期',
      result: '检验结果',
      template_name: '检验模板',
      defect_count: '缺陷数量',
      remark: '备注',
      generated_at: '生成时间',
    }

    const cells = fieldKeys.map((key) => {
      const k = String(key)
      const label = escapeHtml(labelMap[k] || k)
      const val = escapeHtml((this.context[k] as string) ?? '—')
      return `<div style="background:#f7f8fa;border:1px solid #e5e6eb;border-radius:8px;padding:12px 14px">
        <div style="font-size:12px;color:#86909c;margin-bottom:4px">${label}</div>
        <div style="font-size:14px;font-weight:500;color:#1d2129;word-break:break-all">${val}</div>
      </div>`
    })

    return `<div style="display:grid;grid-template-columns:repeat(${colCount},minmax(0,1fr));gap:10px;margin:8px 0">${cells.join('')}</div>`
  }

  private renderImage(props: Record<string, unknown>): string {
    const src = String(props.src || '')
    if (!src || !isSafeUrl(src)) return '<div style="color:#c0c4cc;text-align:center;padding:20px;border:1px dashed #e5e6eb;border-radius:8px">图片占位</div>'
    const alt = escapeHtml(props.alt || '')
    const width = escapeHtml(String(props.width || '200px'))
    return `<img src="${escapeHtml(src)}" alt="${alt}" style="max-width:100%;width:${width};border-radius:8px" />`
  }

  private renderSignature(props: Record<string, unknown>): string {
    const roles = Array.isArray(props.roles) ? props.roles : ['检验员', '审核员']
    const cells = roles.map((role) => {
      return `<div style="flex:1;text-align:center;border:1px solid #e5e6eb;border-radius:8px;padding:16px 12px;min-height:80px">
        <div style="font-size:12px;color:#86909c;margin-bottom:8px">${escapeHtml(role)}</div>
        <div style="border-bottom:1px dashed #c0c4cc;height:32px;margin-bottom:4px"></div>
        <div style="font-size:11px;color:#c0c4cc">签字 / 日期</div>
      </div>`
    })
    return `<div style="display:flex;gap:16px;margin:16px 0">${cells.join('')}</div>`
  }

  private renderBarcode(props: Record<string, unknown>): string {
    const type = String(props.type || 'qr')
    const field = String(props.field || 'inspection_no')
    const value = escapeHtml(String(this.context[field] || this.context.inspectionNo || ''))
    const label = type === 'qr' ? '二维码' : '条码'
    return `<div style="text-align:center;margin:12px 0">
      <div style="display:inline-block;padding:12px;border:1px solid #e5e6eb;border-radius:8px;background:#f7f8fa">
        <div style="width: 80px;height:80px;background:repeating-conic-gradient(#1d2129 0% 25%, #fff 0% 50%) 50% / 12px 12px;border-radius:4px;margin:0 auto 8px"></div>
        <div style="font-size:12px;color:#4e5969">${label}：${value}</div>
      </div>
    </div>`
  }

  private renderQrCode(props: Record<string, unknown>): string {
    const field = String(props.binding || props.field || 'inspection_no')
    const value = escapeHtml(String(this.context[field] || this.context.inspectionNo || ''))
    const size = Math.min(Math.max(Number(props.size) || 120, 64), 240)
    const caption = escapeHtml(String(props.caption || value))
    return `<div style="text-align:center;margin:12px 0">
      <div style="display:inline-block;padding:12px;border:1px solid #e5e6eb;border-radius:10px;background:#fff">
        <div style="width:${size}px;height:${size}px;background:linear-gradient(90deg,#1d2129 10px,transparent 10px) 0 0 / 24px 24px,linear-gradient(#1d2129 10px,transparent 10px) 0 0 / 24px 24px,#f7f8fa;border-radius:6px;margin:0 auto 8px"></div>
        <div style="font-size:12px;color:#4e5969;word-break:break-all">${caption}</div>
      </div>
    </div>`
  }

  private renderChart(props: Record<string, unknown>): string {
    const title = escapeHtml(String(props.title || '数据趋势'))
    const color = escapeHtml(String(props.color || '#165DFF'))
    const chartType = String(props.chartType || 'line')
    const width = Math.min(Math.max(Number(props.width) || 480, 180), 960)
    const height = Math.min(Math.max(Number(props.height) || 240, 120), 640)
    const bars = [42, 70, 56, 88, 64, 78]
      .map((v, i) => `<rect x="${48 + i * 48}" y="${height - 36 - v}" width="24" height="${v}" rx="5" fill="${color}" opacity="${0.45 + i * 0.08}" />`)
      .join('')
    const line = `<polyline points="48,150 96,116 144,132 192,78 240,104 288,88" fill="none" stroke="${color}" stroke-width="4" stroke-linecap="round" stroke-linejoin="round" />`
    const donut = `<circle cx="${width / 2}" cy="${height / 2}" r="58" fill="none" stroke="#e5e6eb" stroke-width="18" />
      <circle cx="${width / 2}" cy="${height / 2}" r="58" fill="none" stroke="${color}" stroke-width="18" stroke-dasharray="245 120" stroke-linecap="round" transform="rotate(-90 ${width / 2} ${height / 2})" />`
    const body = chartType === 'bar' ? bars : chartType === 'donut' ? donut : line
    return `<div style="margin:12px 0;padding:14px;border:1px solid #e5e6eb;border-radius:12px;background:#fff">
      <div style="font-size:14px;font-weight:600;color:#1d2129;margin-bottom:10px">${title}</div>
      <svg width="100%" viewBox="0 0 ${width} ${height}" role="img" aria-label="${title}">
        <line x1="36" y1="${height - 28}" x2="${width - 24}" y2="${height - 28}" stroke="#e5e6eb" />
        <line x1="36" y1="24" x2="36" y2="${height - 28}" stroke="#e5e6eb" />
        ${body}
      </svg>
    </div>`
  }

  private renderRichText(props: Record<string, unknown>): string {
    const html = sanitizeStyle(String(props.text || ''))
    const align = ['left', 'center', 'right'].includes(String(props.align)) ? String(props.align) : 'left'
    return `<div style="margin:8px 0;color:#4e5969;line-height:1.7;text-align:${align}">${html}</div>`
  }

  private renderCondition(props: Record<string, unknown>, childrenHtml: string): string {
    const field = String(props.field || '')
    if (!field) return childrenHtml
    const operator = String(props.operator || 'not-empty')
    const expected = props.value
    const actual = (this.context.measurements as Record<string, unknown>)?.[field] ?? this.context[field]

    let show = true
    switch (operator) {
      case 'empty':
        show = actual == null || actual === ''
        break
      case 'eq':
        show = String(actual ?? '') === String(expected ?? '')
        break
      case 'ne':
        show = String(actual ?? '') !== String(expected ?? '')
        break
      case 'gt':
        show = Number(actual) > Number(expected)
        break
      case 'lt':
        show = Number(actual) < Number(expected)
        break
      case 'not-empty':
      default:
        show = actual != null && actual !== ''
    }

    return show ? `<div style="margin:8px 0">${childrenHtml}</div>` : ''
  }

  private renderRepeat(props: Record<string, unknown>, children: any[], _depth: number): string {
    const field = String(props.field || '')
    const source = field ? ((this.context.measurements as Record<string, unknown>)?.[field] as unknown[]) : []
    const items = Array.isArray(source) ? source : []
    if (!items.length) return ''
    const html = items
      .slice(0, 100)
      .map((item, index) => {
        const childCtx = {
          ...this.context,
          measurements: {
            ...(this.context.measurements as Record<string, unknown> || {}),
            item,
            index: index + 1,
          },
        }
        const renderer = new LayoutRenderer({ ...this.config, components: children }, childCtx)
        return `<div style="margin-bottom:8px">${renderer.renderComponents()}</div>`
      })
      .join('')
    return `<div style="margin:8px 0">${html}</div>`
  }

  private renderHr(_props: Record<string, unknown>): string {
    return `<hr style="border:none;border-top:1px solid #e5e6eb;margin:16px 0" />`
  }

  private renderSpacer(props: Record<string, unknown>): string {
    const height = escapeHtml(String(props.height || '24px'))
    return `<div style="height:${height}"></div>`
  }

  private renderFooter(props: Record<string, unknown>): string {
    const company = escapeHtml(props.company || '智造全链路管控系统')
    const showTime = props.showTime !== false
    const time = showTime
      ? `<span>生成时间：${escapeHtml(new Date().toLocaleString('zh-CN'))}</span>`
      : ''
    return `<div style="padding:16px 0;border-top:1px solid #e5e6eb;font-size:12px;color:#86909c;display:flex;justify-content:space-between;flex-wrap:wrap;gap:8px;margin-top:20px">
      <span>${company}</span>
      ${time}
    </div>`
  }
}

// ============ 便捷函数 ============

export function renderLayoutToHTML(config: LayoutConfigV2, context: RenderContext = {}): string {
  const renderer = new LayoutRenderer(config, context)
  return renderer.render()
}

export function renderLayoutToDocument(config: LayoutConfigV2, context: RenderContext = {}): string {
  const body = renderLayoutToHTML(config, context)
  const responsiveCSS = generateLayoutCSS(config)

  return `<!DOCTYPE html>
<html lang="zh-CN">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width,initial-scale=1">
<style>
*,*::before,*::after{box-sizing:border-box}
body{font-family:"Microsoft YaHei","PingFang SC","Helvetica Neue",Arial,sans-serif;margin:0;padding:32px 40px;color:#1d2129;background:#fff;line-height:1.6;font-size:14px}
${responsiveCSS}
</style>
</head>
<body>${body}</body>
</html>`
}
