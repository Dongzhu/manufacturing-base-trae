/**
 * core/reportExport.ts
 *
 * 报告导出引擎：
 *   exportToHTML(doc, theme, variables)  -> 下载 HTML
 *   exportToWord(doc, theme, variables)  -> 下载 .doc
 *   exportToPDF(doc, theme, variables)   -> 调用浏览器打印为 PDF
 *   exportToCSV(doc, variables)           -> 导出数据表格为 CSV
 *   exportToXLSX(doc, variables)          -> 导出数据表格为 XLSX（SheetJS 样式）
 *
 * 设计原则：
 *   - 零依赖（不引入第三方库），通过 Blob / 打印 / 数据 URI 实现
 *   - 与 schemas.ts 的新节点类型（reportHeader、dataTable、chart、metricsCard、
 *     toc、watermark、sectionHeader、signature、variableLoop、dataBlock、
 *     quoteBlock、pageNumber、reportFooter、pageBreak）对齐
 *   - 主题来自 themes.ts
 *   - 变量来自 templates.ts（applyVariables 已处理 doc 的 {{xxx}}）
 */

import type { EditorDocument, VisualNode } from './types'
import { applyVariables } from './templates'
import { getTheme, themeToInlineCss, themeToCssVars, type Theme } from './themes'

// ============ 工具函数 ============

function parseJSON<T = any>(text: string, fallback: T): T {
  try { return JSON.parse(text) as T }
  catch { return fallback }
}

function escapeHtml(s: any): string {
  if (s === null || s === undefined) return ''
  return String(s)
    .replace(/&/g, '&amp;')
    .replace(/</g, '&lt;')
    .replace(/>/g, '&gt;')
    .replace(/"/g, '&quot;')
    .replace(/'/g, '&#39;')
}

function formatNumber(val: any, kind: string): string {
  if (val === null || val === undefined || val === '') return String(val)
  const n = typeof val === 'number' ? val : Number(val)
  if (Number.isNaN(n)) return String(val)
  if (kind === 'currency') return '¥ ' + n.toLocaleString('zh-CN')
  if (kind === 'number') return n.toLocaleString('zh-CN')
  if (kind === 'percent') return n + '%'
  return String(val)
}

function downloadBlob(blob: Blob, filename: string) {
  const url = URL.createObjectURL(blob)
  const a = document.createElement('a')
  a.href = url
  a.download = filename
  document.body.appendChild(a)
  a.click()
  setTimeout(() => {
    URL.revokeObjectURL(url)
    document.body.removeChild(a)
  }, 100)
}

// ============ SVG 图表生成（零依赖） ============

function renderChartSvg(node: VisualNode): string {
  const p = node.props || {}
  const labels: string[] = parseJSON(p.labels, [])
  const series: { name: string; data: number[]; color?: string }[] = parseJSON(p.series, [])
  const kind = p.kind || 'column'
  const height = Number(p.height || 280)
  const width = 760
  const padding = { top: 40, right: 40, bottom: 50, left: 60 }
  const chartW = width - padding.left - padding.right
  const chartH = height - padding.top - padding.bottom
  const title = p.title || ''
  const showLegend = p.showLegend !== false
  const showValue = !!p.showValue
  const accent = '#1e40af'

  const allValues = series.flatMap((s) => s.data)
  const maxV = Math.max(...allValues, 1)
  const minV = Math.min(...allValues, 0)

  let body = ''
  if (kind === 'pie' || kind === 'donut') {
    // 饼图：只取第一个系列
    const data = series[0]?.data || []
    const total = data.reduce((a, b) => a + b, 0) || 1
    const cx = width / 2, cy = height / 2, r = Math.min(chartW, chartH) / 2 - 10
    const innerR = kind === 'donut' ? r * 0.55 : 0
    let cumAngle = -Math.PI / 2
    data.forEach((v, i) => {
      const angle = (v / total) * Math.PI * 2
      const x1 = cx + r * Math.cos(cumAngle)
      const y1 = cy + r * Math.sin(cumAngle)
      cumAngle += angle
      const x2 = cx + r * Math.cos(cumAngle)
      const y2 = cy + r * Math.sin(cumAngle)
      const largeArc = angle > Math.PI ? 1 : 0
      const color = series[0]?.color || palette(i)
      let d = `M ${cx} ${cy} L ${x1} ${y1} A ${r} ${r} 0 ${largeArc} 1 ${x2} ${y2} Z`
      if (innerR > 0) {
        const xi1 = cx + innerR * Math.cos(cumAngle - angle)
        const yi1 = cy + innerR * Math.sin(cumAngle - angle)
        const xi2 = cx + innerR * Math.cos(cumAngle)
        const yi2 = cy + innerR * Math.sin(cumAngle)
        d = `M ${x1} ${y1} A ${r} ${r} 0 ${largeArc} 1 ${x2} ${y2} L ${xi2} ${yi2} A ${innerR} ${innerR} 0 ${largeArc} 0 ${xi1} ${yi1} Z`
      }
      body += `<path d="${d}" fill="${color}" stroke="#fff" stroke-width="2" opacity="0.92"/>`
      if (showValue) {
        const midAngle = cumAngle - angle / 2
        const lx = cx + (r * 0.65) * Math.cos(midAngle)
        const ly = cy + (r * 0.65) * Math.sin(midAngle)
        const pct = ((v / total) * 100).toFixed(1)
        body += `<text x="${lx}" y="${ly}" text-anchor="middle" font-size="12" fill="#fff" font-weight="bold">${pct}%</text>`
      }
    })
    if (showLegend) {
      body += renderLegend(series[0]?.data.map((_v, i) => ({ name: labels[i] || '项 ' + (i + 1), color: series[0]?.color || palette(i) })) || [], width)
    }
  } else if (kind === 'line' || kind === 'area') {
    const step = chartW / Math.max(labels.length - 1, 1)
    // 坐标轴
    body += `<line x1="${padding.left}" y1="${padding.top}" x2="${padding.left}" y2="${padding.top + chartH}" stroke="#c7d2fe" stroke-width="1"/>`
    body += `<line x1="${padding.left}" y1="${padding.top + chartH}" x2="${padding.left + chartW}" y2="${padding.top + chartH}" stroke="#c7d2fe" stroke-width="1"/>`
    // 网格线
    for (let i = 1; i <= 4; i++) {
      const y = padding.top + chartH - (chartH / 4) * i
      const val = (minV + (maxV - minV) * (i / 4)).toFixed(0)
      body += `<line x1="${padding.left}" y1="${y}" x2="${padding.left + chartW}" y2="${y}" stroke="#e5e7eb" stroke-dasharray="2 3"/>`
      body += `<text x="${padding.left - 8}" y="${y + 4}" text-anchor="end" font-size="11" fill="#64748b">${val}</text>`
    }
    // X 轴标签
    labels.forEach((lb, i) => {
      const x = padding.left + step * i
      body += `<text x="${x}" y="${padding.top + chartH + 18}" text-anchor="middle" font-size="12" fill="#475569">${escapeHtml(lb)}</text>`
    })
    series.forEach((s, si) => {
      const color = s.color || palette(si)
      const pts = s.data.map((v, i) => {
        const x = padding.left + step * i
        const y = padding.top + chartH - ((v - minV) / (maxV - minV || 1)) * chartH
        return `${x},${y}`
      })
      if (kind === 'area') {
        const areaPath = `M ${padding.left} ${padding.top + chartH} L ` + pts.join(' L ') + ` L ${padding.left + chartW} ${padding.top + chartH} Z`
        body += `<path d="${areaPath}" fill="${color}" opacity="0.18"/>`
      }
      body += `<polyline points="${pts.join('')}" fill="none" stroke="${color}" stroke-width="3" stroke-linecap="round" stroke-linejoin="round"/>`
      s.data.forEach((v, i) => {
        const x = padding.left + step * i
        const y = padding.top + chartH - ((v - minV) / (maxV - minV || 1)) * chartH
        body += `<circle cx="${x}" cy="${y}" r="4" fill="#fff" stroke="${color}" stroke-width="2"/>`
        if (showValue) body += `<text x="${x}" y="${y - 10}" text-anchor="middle" font-size="11" fill="#334155">${v}</text>`
      })
    })
    if (showLegend) body += renderLegend(series.map((s, i) => ({ name: s.name, color: s.color || palette(i) })), width)
  } else if (kind === 'bar') {
    // 水平条形
    const hStep = chartH / Math.max(labels.length, 1)
    const barH = hStep * 0.55
    labels.forEach((lb, i) => {
      body += `<text x="${padding.left - 8}" y="${padding.top + hStep * i + hStep / 2 + 4}" text-anchor="end" font-size="12" fill="#475569">${escapeHtml(lb)}</text>`
    })
    series.forEach((s) => {
      const color = s.color || accent
      s.data.forEach((v, i) => {
        const barW = (v / maxV) * chartW
        const y = padding.top + hStep * i + (hStep - barH) / 2
        body += `<rect x="${padding.left}" y="${y}" width="${barW}" height="${barH}" fill="${color}" rx="4"/>`
        if (showValue) body += `<text x="${padding.left + barW + 6}" y="${y + barH / 2 + 4}" font-size="11" fill="#334155">${v}</text>`
      })
      if (showLegend) body += renderLegend([{ name: s.name, color }], width)
    })
  } else {
    // 柱形图（默认）
    const nGroups = labels.length
    const nSeries = series.length
    const groupW = chartW / nGroups
    const barW = Math.min(32, groupW * 0.8 / Math.max(nSeries, 1))
    body += `<line x1="${padding.left}" y1="${padding.top + chartH}" x2="${padding.left + chartW}" y2="${padding.top + chartH}" stroke="#c7d2fe" stroke-width="1"/>`
    for (let i = 1; i <= 4; i++) {
      const y = padding.top + chartH - (chartH / 4) * i
      body += `<line x1="${padding.left}" y1="${y}" x2="${padding.left + chartW}" y2="${y}" stroke="#e5e7eb" stroke-dasharray="2 3"/>`
    }
    labels.forEach((lb, i) => {
      const cx = padding.left + groupW * i + groupW / 2
      body += `<text x="${cx}" y="${padding.top + chartH + 18}" text-anchor="middle" font-size="12" fill="#475569">${escapeHtml(lb)}</text>`
      series.forEach((s, si) => {
        const color = s.color || palette(si)
        const v = s.data[i] || 0
        const h = ((v - minV) / (maxV - minV || 1)) * chartH
        const x = cx - (nSeries * barW) / 2 + si * barW
        const y = padding.top + chartH - h
        body += `<rect x="${x}" y="${y}" width="${barW - 2}" height="${h}" fill="${color}" rx="3"/>`
        if (showValue) body += `<text x="${x + barW / 2 - 1}" y="${y - 6}" text-anchor="middle" font-size="11" fill="#334155">${v}</text>`
      })
    })
    if (showLegend) body += renderLegend(series.map((s, i) => ({ name: s.name, color: s.color || palette(i) })), width)
  }

  return `<div class="ve-chart" style="margin:16px 0;">
    <div style="font-size:14px;font-weight:600;color:#1f2937;margin-bottom:8px;">${escapeHtml(title)}</div>
    <svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 ${width} ${height}" style="width:100%;max-width: 800px;height:auto;background:#fff;border:1px solid #e5e7eb;border-radius:8px;">${body}</svg>
  </div>`
}

function renderLegend(items: { name: string; color: string }[], width: number): string {
  const parts = items.map((it, i) => `<span style="display:inline-flex;align-items:center;margin:4px 12px 4px 0;font-size:12px;color:#334155;"><span style="display:inline-block;width: 10px;height:10px;background:${it.color};border-radius:2px;margin-right:6px;"></span>${escapeHtml(it.name || '系列 ' + (i + 1))}</span>`)
  // 使用 foreignObject 放 HTML 文本
return `<foreignObject x="0" y="0" width="${width}" height="24"><div xmlns="http://www.w3.org/1999/xhtml" style="padding:4px 16px;font-family:system-ui,sans-serif;">${parts.join('')}</div></foreignObject>`
}

function palette(i: number): string {
  const colors = ['#1e40af', '#ea580c', '#16a34a', '#b91c1c', '#7c3aed', '#0891b2', '#c026d3', '#65a30d', '#f59e0b', '#0e7490']
  return colors[i % colors.length]
}

// ============ 节点渲染 ============

function renderDocChildren(doc: EditorDocument, parentId: string, ctx: RenderCtx): string {
  const parent = doc.nodes[parentId]
  if (!parent) return ''
  const childrenIds = [...parent.children]
  // 按 index 排序
  childrenIds.sort((a, b) => {
    const na = doc.nodes[a], nb = doc.nodes[b]
    return (na?.index || '').localeCompare(nb?.index || '')
  })
  return childrenIds.map((id) => renderNode(doc.nodes[id], doc, ctx)).join('')
}

interface RenderCtx {
  theme: Theme
  pageCounter: { current: number; total: number }
  hasPageBreakTag: boolean
}

function renderNode(node: VisualNode | undefined, doc: EditorDocument, ctx: RenderCtx): string {
  if (!node) return ''
  const p = node.props || {}
  const accent = p.accent || ctx.theme.colors.primary
  switch (node.type) {
    case 'paragraph':
      return `<p style="text-align:${p.align || 'left'};line-height:1.7;margin:8px 0;color:${ctx.theme.colors.text};">${escapeHtml(p.text || '')}</p>`
    case 'heading': {
      const level = Number(p.level || 2)
      const sizes = [0, 26, 22, 18, 16, 14]
      const size = sizes[level] || 16
return `<h${level} style="font-size:${size}px;color:${ctx.theme.colors.primary};margin:18px 0 8px;font-weight:700;line-height:1.35;">${escapeHtml(p.text || '')}</h${level}>`
    }
    case 'list':
      return `<${(p.ordered ? 'ol' : 'ul')} style="line-height:1.8;padding-left:22px;margin:8px 0;color:${ctx.theme.colors.text};">
        ${store_getChildrenInline(doc, node.id).map((c) => `<li>${escapeHtml((c.props?.text as string) || '')}</li>`).join('')}
      </${(p.ordered ? 'ol' : 'ul')}>`
    case 'quote':
      return `<blockquote style="border-left:4px solid ${accent};padding:10px 16px;background:${ctx.theme.colors.surface};color:${ctx.theme.colors.textSecondary};margin:12px 0;font-style:italic;">${escapeHtml(p.text || '')}${p.cite ? `<br/><small>— ${escapeHtml(p.cite)}</small>` : ''}</blockquote>`
    case 'image':
      return `<div style="margin:12px 0;text-align:center;"><img src="${escapeHtml(p.src || '')}" alt="${escapeHtml(p.alt || '')}" style="max-width:100%;" /></div>`
    case 'divider':
      return `<hr style="border:none;border-top:1px solid ${ctx.theme.colors.border};margin:18px 0;"/>`
    case 'spacer':
      return `<div style="height:${p.height || 24}px;"></div>`
    case 'codeBlock':
      return `<pre style="background:${ctx.theme.colors.surface};padding:12px;border:1px solid ${ctx.theme.colors.border};border-radius:6px;white-space:pre-wrap;font-family:${ctx.theme.fonts.mono};color:${ctx.theme.colors.text};font-size:12.5px;">${escapeHtml(p.code || '')}</pre>`
    case 'callout': {
      const calloutVariant = ['info', 'success', 'warning', 'error'].includes(String(p.variant)) ? String(p.variant) as 'info' | 'success' | 'warning' | 'error' : 'info'
const color = { info: '#0891b2', success: '#16a34a', warning: '#f59e0b', error: '#dc2626' }[calloutVariant] || accent
return `<div style="display:flex;gap:8px;padding:12px 16px;border-left:4px solid ${color};background:${ctx.theme.colors.surface};color:${ctx.theme.colors.text};border-radius:6px;margin:12px 0;">
        <span style="font-size:18px;">${escapeHtml(p.icon || '💡')}</span>
        <div style="flex:1;line-height:1.7;">${escapeHtml(p.text || '')}</div>
      </div>`
    }
    case 'badge': {
      const badgeVariant = ['primary', 'success', 'warning', 'error', 'default'].includes(String(p.variant)) ? String(p.variant) as 'primary' | 'success' | 'warning' | 'error' | 'default' : 'default'
const color = { primary: '#1e40af', success: '#16a34a', warning: '#f59e0b', error: '#dc2626', default: '#64748b' }[badgeVariant] || accent
return `<span style="display:inline-block;padding:3px 10px;border-radius:12px;background:${color};color:#fff;font-size:12px;margin:0 4px;">${escapeHtml(p.text || '')}</span>`
    }
    case 'pageBreak':
      return `<div style="page-break-after:always;break-after:page;"></div>`
    case 'link':
      return `<a href="${escapeHtml(p.href || '#')}" style="color:${accent};text-decoration:underline;">${escapeHtml(p.text || p.href || '')}</a>`
    case 'imageGallery': {
      const images: { src: string; alt?: string }[] = parseJSON(p.images, [])
      return `<div style="display:grid;grid-template-columns:repeat(${p.columns || 3},1fr);gap:8px;margin:12px 0;">${images.map((i) => `<img src="${escapeHtml(i.src)}" alt="${escapeHtml(i.alt || '')}" style="width:100%;border-radius:6px;" />`).join('')}</div>`
    }

    // === 报告专用节点 ===
    case 'reportHeader':
      return `<div class="ve-report-header" style="padding:24px 0;border-bottom:3px solid ${accent};margin-bottom:16px;">
        <div style="display:flex;justify-content:space-between;align-items:flex-start;gap:16px;">
          <div>
            <h1 style="margin:0;font-size:28px;color:${accent};font-weight:700;">${escapeHtml(p.title || '')}</h1>
            <div style="color:${ctx.theme.colors.textSecondary};margin-top:6px;font-size:14px;">${escapeHtml(p.subtitle || '')}</div>
            ${p.company ? `<div style="margin-top:8px;color:${ctx.theme.colors.text};font-size:13px;">${escapeHtml(p.company)}</div>` : ''}
          </div>
          ${p.logoUrl ? `<div><img src="${escapeHtml(p.logoUrl)}" style="max-width: 120px;max-height:60px;"/></div>` : ''}
        </div>
        <div style="margin-top:12px;color:${ctx.theme.colors.textSecondary};font-size:12px;">${escapeHtml(p.date || '')}</div>
      </div>`

    case 'reportFooter':
      return `<div class="ve-report-footer" style="margin-top:32px;padding-top:12px;border-top:1px solid ${ctx.theme.colors.border};color:${ctx.theme.colors.textSecondary};font-size:11px;text-align:center;page-break-inside:avoid;">
        ${escapeHtml(p.text || '')}${p.showPageNumber ? `<span style="margin-left:12px;">第 ${ctx.pageCounter.current} 页 / 共 ${ctx.pageCounter.total} 页</span>` : ''}
      </div>`

    case 'pageNumber': {
      const fmt = p.format || 'simple'
      const zh = fmt === 'chinese' ? `第 ${ctx.pageCounter.current} 页 / 共 ${ctx.pageCounter.total} 页` : (fmt === 'english' ? `Page ${ctx.pageCounter.current} / ${ctx.pageCounter.total}` : `${ctx.pageCounter.current}/${ctx.pageCounter.total}`)
      return `<div style="text-align:${p.align || 'center'};color:${ctx.theme.colors.textSecondary};font-size:11px;">${zh}</div>`
    }

    case 'dataTable': {
      const columns: { label: string; key: string; width?: string; align?: string; format?: string }[] = parseJSON(p.columns, [])
      const rows: any[] = parseJSON(p.rows, [])
      const striped = p.striped !== false
      const bordered = p.bordered !== false
      const compact = !!p.compact
      const hl = String(p.highlightColumn || '')
      const pad = compact ? '6px 8px' : '10px 12px'
      const borderStyle = bordered ? `border:1px solid ${ctx.theme.colors.border};` : 'border-bottom:1px solid ' + ctx.theme.colors.border + ';'
      let html = ''
      if (p.caption) html += `<div style="font-weight:600;color:${ctx.theme.colors.text};margin:16px 0 6px;font-size:14px;">${escapeHtml(p.caption)}</div>`
      html += `<table style="width:100%;border-collapse:collapse;${borderStyle}font-size:${compact ? 12:13}px;">`
      html += '<thead><tr>'
      columns.forEach((c) => {
        html += `<th style="${borderStyle}padding:${pad};background:${ctx.theme.colors.surface};color:${ctx.theme.colors.primary};text-align:${c.align === 'right' ? 'right' : c.align === 'center' ? 'center' : 'left'};font-weight:600;">${escapeHtml(c.label)}</th>`
      })
      html += '</tr></thead><tbody>'
      rows.forEach((row, i) => {
        const bg = striped && i % 2 === 1 ? ctx.theme.colors.surface : '#fff'
        html += `<tr style="background:${bg};">`
        columns.forEach((c) => {
          const val = row[c.key]
          const isHl = hl === c.key
          const fmt = formatNumber(val, c.format || '')
          html += `<td style="${borderStyle}padding:${pad};color:${isHl ? ctx.theme.colors.primary:ctx.theme.colors.text};font-weight:${isHl ? 600:400};text-align:${c.align === 'right' ? 'right' : c.align === 'center' ? 'center' : 'left'};">${escapeHtml(fmt)}</td>`
        })
        html += '</tr>'})
      html += '</tbody></table>'
      return html
    }

    case 'chart':
      return renderChartSvg(node)

    case 'metricsCard': {
      const layout = p.layout || 'standard'
      if (layout === 'hero') {
        return `<div class="ve-metrics-card" style="padding:20px;border:1px solid ${ctx.theme.colors.border};border-radius:10px;background:linear-gradient(135deg,#ffffff,${ctx.theme.colors.surface});box-shadow:${ctx.theme.shadow.small};margin:12px 0;text-align:center;">
          <div style="font-size:44px;">${escapeHtml(p.icon || '📊')}</div>
          <div style="color:${ctx.theme.colors.textSecondary};font-size:12px;margin-top:4px;">${escapeHtml(p.label || '')}</div>
          <div style="font-size:32px;font-weight:700;color:${accent};margin-top:4px;">${escapeHtml(p.value || '')}</div>
          <div style="color:${ctx.theme.colors.textSecondary};font-size:12px;margin-top:4px;">${escapeHtml(p.delta || '')} ${escapeHtml(p.unit || '')}</div>
        </div>`
      }
      return `<div class="ve-metrics-card" style="display:flex;align-items:center;gap:12px;padding:14px;border:1px solid ${ctx.theme.colors.border};border-radius:8px;background:#fff;box-shadow:${ctx.theme.shadow.small};margin:8px 0;">
        <div style="width: 44px;height:44px;border-radius:10px;background:${accent}15;color:${accent};display:flex;align-items:center;justify-content:center;font-size:22px;">${escapeHtml(p.icon || '📊')}</div>
        <div style="flex:1;">
          <div style="color:${ctx.theme.colors.textSecondary};font-size:12px;">${escapeHtml(p.label || '')}</div>
          <div style="font-size:22px;font-weight:700;color:${ctx.theme.colors.text};line-height:1.25;">${escapeHtml(p.value || '')}</div>
          <div style="color:${ctx.theme.colors.textSecondary};font-size:11px;">${escapeHtml(p.delta || '')} ${escapeHtml(p.unit || '')}</div>
        </div>
      </div>`
    }

    case 'toc':
      // 简化：直接生成占位目录文本（在 HTML/PDF 中可再由浏览器生成目录）
      return `<div class="ve-toc" style="margin:12px 0;padding:12px 16px;border:1px dashed ${ctx.theme.colors.border};border-radius:6px;background:${ctx.theme.colors.surface};">
        <div style="font-weight:700;color:${ctx.theme.colors.primary};margin-bottom:8px;">${escapeHtml(p.title || '目录')}</div>
        <div style="color:${ctx.theme.colors.textSecondary};font-size:12px;">（自动目录 — 在 Word / PDF 中可通过标题样式自动生成）</div>
      </div>`

    case 'watermark': {
      // 通过在每个页面覆盖背景实现（使用 CSS ::before + fixed 定位）
      return `<div class="ve-watermark-tag" data-text="${escapeHtml(p.text || '')}" data-color="${escapeHtml(p.color || '#64748b')}" data-opacity="${p.opacity || 0.08}" data-rotate="${p.rotate || -30}" data-size="${p.fontSize || 48}"></div>`
    }

    case 'sectionHeader': {
      const layout = p.layout || 'standard'
const noTxt = p.number ? escapeHtml(p.number)  : ''
      if (layout === 'sidebar') {
        return `<div style="display:flex;align-items:flex-start;gap:16px;margin:20px 0 10px;">
          ${noTxt ? `<div style="min-width: 56px;height:56px;border-radius:10px;background:${accent};color:#fff;display:flex;align-items:center;justify-content:center;font-size:18px;font-weight:700;">${noTxt}</div>` : ''}
          <div style="flex:1;">
            <h2 style="margin:0;font-size:20px;color:${accent};font-weight:700;">${escapeHtml(p.title || '')}</h2>
            ${p.subtitle ? `<div style="color:${ctx.theme.colors.textSecondary};font-size:12px;margin-top:4px;">${escapeHtml(p.subtitle || '')}</div>` : ''}
          </div>
        </div>`
      }
      if (layout === 'underline') {
        return `<div style="margin:20px 0 10px;padding-bottom:8px;border-bottom:2px solid ${accent};">
          <h2 style="margin:0;font-size:20px;color:${accent};font-weight:700;">${escapeHtml(p.title || '')}</h2>
          ${p.subtitle ? `<div style="color:${ctx.theme.colors.textSecondary};font-size:12px;margin-top:4px;">${escapeHtml(p.subtitle || '')}</div>` : ''}
        </div>`
      }
      return `<div style="margin:20px 0 10px;">
        <h2 style="margin:0;font-size:20px;color:${accent};font-weight:700;">${noTxt ? `<span style="margin-right:8px;">${noTxt}</span>` : ''}${escapeHtml(p.title || '')}</h2>
        ${p.subtitle ? `<div style="color:${ctx.theme.colors.textSecondary};font-size:12px;margin-top:4px;">${escapeHtml(p.subtitle || '')}</div>` : ''}
      </div>`
    }

    case 'signature':
      return `<div style="display:inline-block;margin:16px 48px 16px 0;min-width: 220px;vertical-align:top;">
        <div style="color:${ctx.theme.colors.textSecondary};font-size:12px;">${escapeHtml(p.role || '')}</div>
        <div style="margin-top:32px;border-bottom:1px solid ${ctx.theme.colors.border};padding-bottom:4px;color:${ctx.theme.colors.text};font-size:14px;">${escapeHtml(p.name || '')}</div>
        <div style="color:${ctx.theme.colors.textSecondary};font-size:11px;margin-top:4px;">${escapeHtml(p.date || '')}</div>
      </div>`

    case 'variableLoop': {
      const items: any[] = parseJSON(p.sampleItems, [])
      const templateText = p.itemTemplate || '{{label}}'
      return `<div style="margin:12px 0;">
        ${p.title ? `<div style="font-weight:600;color:${ctx.theme.colors.text};margin-bottom:6px;">${escapeHtml(p.title)}</div>` : ''}
        <ul style="line-height:1.9;">
          ${items.map((it, idx) => {
            let line = templateText
            Object.keys(it).forEach((k) => { line = line.split('{{' + k + '}}').join(escapeHtml(it[k])) })
            line = line.split('{{idx}}').join(String(idx + 1))
            return `<li style="color:${ctx.theme.colors.text};">${line}</li>`
          }).join('')}
        </ul>
      </div>`
    }

    case 'dataBlock': {
      const items: { label: string; value: string }[] = parseJSON(p.items, [])
      const layout = p.layout || 'row'
const box = (it: { label: string; value: string }) =>
        `<div style="padding:10px 14px;background:${ctx.theme.colors.surface};border:1px solid ${ctx.theme.colors.border};border-radius:8px;">
          <div style="font-size:11px;color:${ctx.theme.colors.textSecondary};">${escapeHtml(it.label)}</div>
          <div style="font-size:18px;font-weight:600;color:${accent};margin-top:4px;">${escapeHtml(it.value)}</div>
        </div>`
      let inner = ''
      if (layout === 'grid') {
        inner = `<div style="display:grid;grid-template-columns:repeat(2,1fr);gap:8px;">${items.map(box).join('')}</div>`
      } else if (layout === 'column') {
        inner = `<div style="display:flex;flex-direction:column;gap:8px;">${items.map(box).join('')}</div>`
      } else {
        inner = `<div style="display:flex;flex-wrap:wrap;gap:8px;">${items.map((it) => `<div style="flex:1;min-width: 140px;">${box(it)}</div>`).join('')}</div>`
      }
      return `<div style="margin:12px 0;">
        ${p.title ? `<div style="display:flex;align-items:center;gap:6px;font-weight:600;color:${ctx.theme.colors.text};margin-bottom:8px;"><span>${escapeHtml(p.icon || '')}</span><span>${escapeHtml(p.title)}</span></div>` : ''}
        ${inner}
      </div>`
    }

    case 'quoteBlock': {
      const sizeMap = { normal: 14, large: 18, xlarge: 22 }
      const fs = (sizeMap as any)[p.size || 'large'] || 18
return `<blockquote style="padding:16px 24px;border-left:6px solid ${accent};background:${ctx.theme.colors.surface};color:${ctx.theme.colors.text};margin:16px 0;border-radius:6px;">
        <div style="font-size:${fs}px;line-height:1.5;font-weight:600;">${escapeHtml(p.text || '')}</div>
        ${p.author ? `<div style="margin-top:8px;color:${ctx.theme.colors.textSecondary};font-size:12px;">— ${escapeHtml(p.author)}</div>` : ''}
      </blockquote>`
    }

    default:
      return ''}
}

// 辅助：store.getChildren 的轻量实现
function store_getChildrenInline(doc: EditorDocument, parentId: string): VisualNode[] {
  const parent = doc.nodes[parentId]
  if (!parent) return []
  const list = parent.children.map((id) => doc.nodes[id]).filter(Boolean)
  list.sort((a, b) => (a.index || '').localeCompare(b.index || ''))
  return list
}

// ============ 构建完整 HTML 报告 ============

export function buildReportHTML(
  document: EditorDocument,
  options: { themeId?: string; variables?: Record<string, any>; filename?: string } = {},
): string {
  const theme = getTheme(options.themeId || 'classic-blue')
  const variables = options.variables || {}
  const doc = applyVariables(document, variables)

  // 先估算 total pages（简化为 1，实际由浏览器分页决定）
  const ctx: RenderCtx = { theme, pageCounter: { current: 1, total: 1 }, hasPageBreakTag: false }

  const body = renderDocChildren(doc, doc.rootId, ctx)
  const title = doc.meta.title || 'Report'

  // 水印样式：若包含 watermark 节点，注入 watermark
  const watermarkNodes = Object.values(doc.nodes).filter((n) => n.type === 'watermark')
  let watermarkStyle = ''
  if (watermarkNodes.length) {
    const wm = watermarkNodes[0].props || {}
    watermarkStyle = `
    body::before {
      content: "${escapeHtml(wm.text || '机密')}";
      position: fixed;
      top: 40%; left: 20%;
      font-size: ${wm.fontSize || 48}px;
      color: ${wm.color || '#64748b'};
      opacity: ${wm.opacity || 0.08};
      transform: rotate(${wm.rotate || -30}deg);
      pointer-events: none;
      letter-spacing: 0.5em;
      font-weight: 700;
      z-index: 0;
      white-space: pre;
    }`
  }

  const css = `
    @page { size: A4; margin: 18mm 16mm; }
    * { box-sizing: border-box; }
    html, body { background: #fff; color: ${theme.colors.text}; }
    body {
      font-family: ${theme.fonts.body};
      font-size: 14px;
      line-height: 1.7;
      padding: 10mm 0;
      position: relative;
    }
    .page { max-width: 780px; margin: 0 auto; padding: 0 10mm; position: relative; z-index: 1; }
    h1, h2, h3 { font-family: ${theme.fonts.heading}; color: ${theme.colors.primary}; }
    h1 { font-size: 26px; }
    h2 { font-size: 20px; }
    table { font-family: ${theme.fonts.body}; }
    ${watermarkStyle}
    @media print {
      body { padding: 0; background: #fff; }
      .page { max-width: none; padding: 0; }
    }
  ` + themeToInlineCss(theme)

  return `<!DOCTYPE html>
<html lang="zh-CN"><head>
  <meta charset="UTF-8" />
  <title>${escapeHtml(title)}</title>
  <style>${css}</style>
</head><body>
  <div class="page">${body}</div>
</body></html>`
}

// ============ 导出：HTML ============

export function exportToHTML(
  doc: EditorDocument,
  options: { themeId?: string; variables?: Record<string, any>; filename?: string } = {},
) {
  const html = buildReportHTML(doc, options)
  const blob = new Blob([html], { type: 'text/html;charset=utf-8' })
  downloadBlob(blob, (options.filename || (doc.meta.title || 'report')) + '.html')
}

// ============ 导出：Word（.doc / MS HTML） ============

export function exportToWord(
  doc: EditorDocument,
  options: { themeId?: string; variables?: Record<string, any>; filename?: string } = {},
) {
  // Word 可以直接读取 HTML，使用 application/msword MIME
const html = buildReportHTML(doc, { ...options, themeId : options.themeId || 'classic-blue' })
  const wordHtml = `<html xmlns:o='urn:schemas-microsoft-com:office:office' xmlns:w='urn:schemas-microsoft-com:office:word' xmlns='http://www.w3.org/TR/REC-html40'>
  <head><meta charset='utf-8'><title>${escapeHtml(doc.meta.title || 'report')}</title>
  <!--[if gte mso 9]><xml><w:WordDocument><w:View>Print</w:View><w:Zoom>100</w:Zoom></w:WordDocument></xml><![endif]-->
  </head><body>${html.replace(/^[\s\S]*?<body[^>]*>/, '').replace(/<\/body>\s*<\/html>\s*$/, '')}</body></html>`
  const blob = new Blob(['\ufeff', wordHtml], { type: 'application/msword' })
  downloadBlob(blob, (options.filename || (doc.meta.title || 'report')) + '.doc')
}

// ============ 导出：PDF（浏览器打印） ============

export function exportToPDF(
  doc: EditorDocument,
  options: { themeId?: string; variables?: Record<string, any>; filename?: string } = {},
) {
  const html = buildReportHTML(doc, options)
  const blob = new Blob([html], { type: 'text/html;charset=utf-8' })
  const url = URL.createObjectURL(blob)
  const w = window.open(url, '_blank')
  if (!w) {
    alert('请允许浏览器打开新窗口以便打印为 PDF')
    return
  }
  w.onload = () => {
    setTimeout(() => {
      try { w!.print() } catch {}
    }, 600)
  }
  setTimeout(() => URL.revokeObjectURL(url), 30000)
}

// ============ 导出：CSV / XLSX（将数据表格输出为纯数据） ============

function collectDataTables(doc: EditorDocument): { caption: string; columns: any[]; rows: any[] }[] {
  const tables: { caption: string; columns: any[]; rows: any[] }[] = []
  Object.values(doc.nodes).forEach((n) => {
    if (n.type === 'dataTable') {
      const columns = parseJSON<any[]>(n.props.columns, [])
      const rows = parseJSON<any[]>(n.props.rows, [])
      tables.push({ caption: n.props.caption || '数据表', columns, rows })
    }
  })
  return tables
}

export function exportToCSV(
  doc: EditorDocument,
  options: { variables?: Record<string, any>; filename?: string } = {},
) {
  const processed = applyVariables(doc, options.variables || {})
  const tables = collectDataTables(processed)
  if (!tables.length) { alert('当前文档未包含数据表'); return }

  const lines: string[] = []
  tables.forEach((t, i) => {
    if (i > 0) lines.push('')
    lines.push(`"${(t.caption || '表 ' + (i + 1)).replace(/"/g, '""')}"`)
    const headers = t.columns.map((c) => `"${(c.label || c.key).replace(/"/g, '""')}"`)
    lines.push(headers.join(','))
    t.rows.forEach((r) => {
      const row = t.columns.map((c) => {
        const v = r[c.key]
        if (v === null || v === undefined) return '""'
        return `"${String(v).replace(/"/g, '""')}"`
      })
      lines.push(row.join(','))
    })
  })
  const blob = new Blob(['\ufeff' + lines.join('\n')], { type: 'text/csv;charset=utf-8' })
  downloadBlob(blob, (options.filename || (doc.meta.title || 'report')) + '.csv')
}

// XLSX：以 SpreadsheetML XML（被 Excel 原生读取）格式输出
export function exportToXLSX(
  doc: EditorDocument,
  options: { variables?: Record<string, any>; filename?: string } = {},
) {
  const processed = applyVariables(doc, options.variables || {})
  const tables = collectDataTables(processed)
  if (!tables.length) { alert('当前文档未包含数据表'); return }

  const ssRow = (cells: string[]) => `  <Row>${cells.map((c) => `    <Cell><Data ss:Type="String">${escapeHtml(c)}</Data></Cell>`).join('\n')}</Row>`

  let xml = `<?xml version="1.0" encoding="UTF-8"?>
<?mso-application progid="Excel.Sheet"?>
<Workbook xmlns="urn:schemas-microsoft-com:office:spreadsheet" xmlns : ss="urn:schemas-microsoft-com:office:spreadsheet">
 <Styles>
  <Style ss:ID="Default" ss:Name="Normal">
   <Font ss:FontName="SimSun" x:CharSet="134" ss:Size="11" xmlns:x="urn:schemas-microsoft-com:office:excel"/>
  </Style>
  <Style ss:ID="Header">
   <Font ss:Bold="1"/>
   <Interior ss:Color="#EEF4FF" ss:Pattern="Solid"/>
  </Style>
 </Styles>
 <Worksheet ss:Name="${escapeHtml(doc.meta.title || 'Report').slice(0, 28)}">
  <Table>`
  tables.forEach((t, i) => {
    if (i > 0) xml += '<Row><Cell ss:Index="1" ss:StyleID="Default"><Data ss:Type="String"></Data></Cell></Row>'
    xml += `  <Row><Cell ss:StyleID="Header"><Data ss:Type="String">${escapeHtml(t.caption || '表 ' + (i + 1))}</Data></Cell></Row>`
    xml += '  ' + ssRow(t.columns.map((c) => c.label || c.key)).replace(/^  /, '')
    t.rows.forEach((r) => { xml += '  ' + ssRow(t.columns.map((c) => String(r[c.key] ?? ''))).replace(/^  /, '') })
  })
  xml += `  </Table>
 </Worksheet>
</Workbook>`
  const blob = new Blob(['\ufeff' + xml], { type: 'application/vnd.ms-excel' })
  downloadBlob(blob, (options.filename || (doc.meta.title || 'report')) + '.xls')
}

// ============ 快速打印（当前编辑器内容） ============

export function printDocument(doc: EditorDocument, options: { themeId?: string; variables?: Record<string, any> } = {}) {
  const html = buildReportHTML(doc, options)
  const blob = new Blob([html], { type: 'text/html;charset=utf-8' })
  const url = URL.createObjectURL(blob)
  const w = window.open(url, '_blank')
  if (!w) { alert('请允许浏览器打开新窗口'); return }
  w.onload = () => setTimeout(() => w!.print(), 600)
  setTimeout(() => URL.revokeObjectURL(url), 30000)
}

export { themeToCssVars }
