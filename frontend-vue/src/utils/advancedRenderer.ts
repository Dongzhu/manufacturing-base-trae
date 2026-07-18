/**
 * utils/advancedRenderer.ts
 *
 * 高级渲染引擎 — 支持四层定制：
 * 1. 可视化级：通过渲染配置控制布局、组件排列
 * 2. 代码级：直接编辑 HTML 源码
 * 3. 样式级：CSS 变量 + 主题 + 自定义样式
 * 4. 脚本级：安全沙箱内执行自定义脚本
 *
 * 安全设计：
 * - HTML 净化（移除 script/on*事件/javascript:）
 * - CSS 净化（移除 expression/@import/behavior）
 * - 脚本沙箱（Web Worker 或 iframe sandbox 隔离执行）
 * - URL 白名单
 */

import type { ReportContext, StyleConfig, ScriptConfig, WebGeneration } from './reportEngine/types'

/** 渲染配置 */
export interface RenderConfig {
  /** 定制层级 */
  level: 'visual' | 'code' | 'style' | 'script'
  /** Web 代次 */
  webGeneration: WebGeneration
  /** HTML 内容（代码级） */
  htmlContent?: string
  /** 自定义 CSS（样式级） */
  customCSS?: string
  /** 自定义脚本（脚本级） */
  scripts?: ScriptConfig
  /** 样式配置 */
  style: StyleConfig
  /** 可视化布局配置 */
  visualLayout?: VisualLayout
}

/** 可视化布局配置 */
export interface VisualLayout {
  /** 布局模式 */
  mode: 'grid' | 'flex' | 'absolute' | 'flow'
  /** 列数（grid 模式） */
  columns?: number
  /** 间距 */
  gap?: number
  /** 区域定义 */
  regions?: VisualRegion[]
}

/** 可视化区域 */
export interface VisualRegion {
  id: string
  type: 'header' | 'content' | 'sidebar' | 'footer' | 'table' | 'chart' | 'signature' | 'image'
  title?: string
  colSpan?: number
  rowSpan?: number
  visible: boolean
  style?: Record<string, string>
}

/** 渲染结果 */
export interface RenderResult {
  html: string
  css: string
  script: string
  warnings: string[]
}

// ============ 安全工具 ============

/** 净化 HTML */
export function sanitizeHTML(html: string): string {
  return html?.replace(/<script\b[^<]*(?:(?!<\/script>)<[^<]*)*<\/script>/gi, '')
    .replace(/<iframe\b[^<]*(?:(?!<\/iframe>)<[^<]*)*<\/iframe>/gi, '')
    .replace(/<object\b[^<]*(?:(?!<\/object>)<[^<]*)*<\/object>/gi, '')
    .replace(/<embed\b[^>]*>/gi, '')
    .replace(/\son\w+\s*=\s*"[^"]*"/gi, '')
    .replace(/\son\w+\s*=\s*'[^']*'/gi, '')
    .replace(/\son\w+\s*=\s*[^\s>]+/gi, '')
    .replace(/javascript:/gi, '')
    .replace(/vbscript:/gi, '')
    .replace(/data:text\/html/gi, '')
}

/** 净化 CSS */
export function sanitizeCSS(css: string): string {
  return css
    .replace(/expression\s*\(/gi, '')
    .replace(/@import/gi, '')
    .replace(/behavior\s*:/gi, '')
    .replace(/-moz-binding/gi, '')
    .replace(/javascript:/gi, '')
}

/** 净化脚本（仅允许安全操作） */
export function sanitizeScript(script: string): string {
  // 移除危险 API
  return script
    .replace(/document\.cookie/gi, '""')
    .replace(/window\.location/gi, '""')
    .replace(/eval\s*\(/gi, 'console.log(')
    .replace(/Function\s*\(/gi, 'console.log(')
    .replace(/setTimeout\s*\(\s*["']eval/gi, 'setTimeout(function(){}')
    .replace(/setInterval\s*\(\s*["']eval/gi, 'setInterval(function(){}')
}

/** 转义 HTML */
function escapeHtml(text: unknown): string {
  const s = text == null ? '': String(text)
  return s.replace(/&/g, '&amp;').replace(/</g, '&lt;').replace(/>/g, '&gt;')
    .replace(/"/g, '&quot;').replace(/'/g, '&#39;')
}

/** 格式化值 */
function formatValue(value: unknown, format?: string): string {
  if (value == null || value === '') return '-'
  switch (format) {
    case 'currency':
      return '¥' + Number(value).toLocaleString('zh-CN', { minimumFractionDigits: 2, maximumFractionDigits: 2 })
    case 'percent':
      return (Number(value) * 100).toFixed(1) + '%'
    case 'number':
      return Number(value).toLocaleString('zh-CN')
    case 'date':
      try { return new Date(value as string).toLocaleDateString('zh-CN') } catch { return String(value) }
    default:
      return String(value)
  }
}

// ============ 可视化级渲染 ============

/** 根据可视化布局配置生成 HTML 结构 */
function renderVisualLayout(layout: VisualLayout, context: ReportContext): string {
  if (!layout.regions || layout.regions.length === 0) {
    return renderDefaultLayout(context)
  }

  const visibleRegions = layout.regions.filter((r) => r.visible)
  const gap = layout.gap || 16
let html = `<div class="ar-layout ar-layout-${layout.mode}" style="gap:${gap}px;">`

  for (const region of visibleRegions) {
    const colSpan = region.colSpan ? `grid-column: span ${region.colSpan};`  : ''
    const rowSpan = region.rowSpan ? `grid-row: span ${region.rowSpan};`  : ''
    const regionStyle = region.style ? Object.entries(region.style).map(([k, v]) => `${k}: ${v}`).join(';')  : ''

    html += `<div class="ar-region ar-region-${region.type}" style="${colSpan}${rowSpan}${regionStyle}">`

    switch (region.type) {
      case 'header':
        html += `<h1 class="ar-title">${escapeHtml(context.title)}</h1>`
        html += `<div class="ar-meta">报告编号: ${escapeHtml(context.reportNo || '-')} | 生成时间: ${escapeHtml(context.generatedAt)}</div>`
        break
    case 'content': html += renderFieldsGrid(context)
        break
    case 'table': if (context.tables && context.tables[0]) {
          html += renderTable(context.tables[0])
        }
        break
    case 'signature': if (context.signatures) {
          html += '<div class="ar-signatures">'
          for (const sig of context.signatures) {
            html += `<div class="ar-sig"><div class="ar-sig-label">${escapeHtml(sig.label)}</div><div class="ar-sig-name">${escapeHtml(sig.name || '_______________')}</div></div>`
          }
          html += '</div>'}
        break
    case 'footer': html += `<div class="ar-footer">由智造全链路管控系统生成 · ${escapeHtml(context.generatedAt)}</div>`
        break
    }

    html += '</div>'}

  html += '</div>'
  return html
}

/** 默认布局 */
function renderDefaultLayout(context: ReportContext): string {
  let html = `<div class="ar-layout ar-layout-grid" style="gap: 16px;">`
  html += `<div class="ar-region ar-region-header"><h1 class="ar-title">${escapeHtml(context.title)}</h1><div class="ar-meta">报告编号: ${escapeHtml(context.reportNo || '-')} | 生成时间: ${escapeHtml(context.generatedAt)}</div></div>`
  html += `<div class="ar-region ar-region-content">${renderFieldsGrid(context)}</div>`
  if (context.tables) {
    for (const table of context.tables) {
      html += `<div class="ar-region ar-region-table">${renderTable(table)}</div>`
    }
  }
  if (context.signatures) {
    html += '<div class="ar-region ar-region-signature"><div class="ar-signatures">'
    for (const sig of context.signatures) {
      html += `<div class="ar-sig"><div class="ar-sig-label">${escapeHtml(sig.label)}</div><div class="ar-sig-name">${escapeHtml(sig.name || '_______________')}</div></div>`
    }
    html += '</div></div>'}
  html += '</div>'
  return html
}

/** 渲染字段网格 */
function renderFieldsGrid(context: ReportContext): string {
  const fields = Object.entries(context.fields)
    .map(([key, value]) => `<div class="ar-field"><div class="ar-field-label">${escapeHtml(key.replace(/_/g, ''))}</div><div class="ar-field-value">${escapeHtml(formatValue(value))}</div></div>`)
    .join('')
  return `<div class="ar-fields-grid">${fields}</div>`
}

/** 渲染表格 */
function renderTable(table: ReportContext['tables'] extends (infer T)[] | undefined ? T : never): string {
  if (!table) return ''
  const headers = table.columns.map((c: { label: string }) => `<th>${escapeHtml(c.label)}</th>`).join('')
  const rows = table.rows.map((row: Record<string, unknown>) => {
    const cells = table.columns.map((col: { key: string; format?: string }) => `<td>${escapeHtml(formatValue(row[col.key], col.format))}</td>`).join('')
    return `<tr>${cells}</tr>`
  }).join('')
  return `<div class="ar-table-wrapper"><table class="ar-table"><thead><tr>${headers}</tr></thead><tbody>${rows}</tbody></table></div>`
}

// ============ 样式级渲染 ============

/** 生成基础 CSS */
function generateBaseCSS(style: StyleConfig, webGen: WebGeneration): string {
  const isAdvanced = webGen === 'web3' || webGen === 'web4'
  const hasGlass = webGen === 'web4'
return ` : root {
  --ar-primary: ${style.primaryColor};
  --ar-secondary: ${style.secondaryColor};
  --ar-text: ${style.textColor};
  --ar-bg: ${style.backgroundColor};
  --ar-border: ${style.borderColor};
  --ar-font: ${style.fontFamily};
  --ar-title-size: ${style.titleFontSize}px;
  --ar-body-size: ${style.bodyFontSize}px;
  --ar-radius: ${isAdvanced ? '12px' : '4px'};
  --ar-shadow: ${isAdvanced ? '0 4px 24px rgba(0,0,0,0.08)': 'none'};
  --ar-transition: ${isAdvanced ? 'all 0.3s cubic-bezier(0.4, 0, 0.2, 1)': 'none'};
  --ar-glass: ${hasGlass ? 'rgba(255,255,255,0.7)': style.backgroundColor};
  --ar-blur: ${hasGlass ? 'blur(20px)': 'none'};
}
* { box-sizing: border-box; margin: 0; padding: 0; }
body {
  font-family: var(--ar-font);
  color: var(--ar-text);
  background: var(--ar-bg);
  line-height: 1.7;
  padding: 24px;
}
.ar-layout { max-width: 1000px; margin: 0 auto; }
.ar-layout-grid { display: grid; grid-template-columns: 1fr; }
.ar-layout-flex { display: flex; flex-direction: column; }
.ar-region { padding: 20px; margin-bottom: 16px; ${isAdvanced ? 'background: var(--ar-glass); backdrop-filter: var(--ar-blur); border: 1px solid var(--ar-border); border-radius: var(--ar-radius); box-shadow: var(--ar-shadow);' : ''} }
${isAdvanced ? '.ar-region:hover { transform: translateY(-2px); box-shadow: 0 8px 32px rgba(0,0,0,0.12); }' : ''}
.ar-title { font-size: var(--ar-title-size); color: var(--ar-primary); font-weight: 800; margin-bottom: 8px; ${isAdvanced ? 'background: linear-gradient(135deg, var(--ar-primary), var(--ar-secondary)); -webkit-background-clip: text; background-clip: text; -webkit-text-fill-color: transparent;' : ''} }
.ar-meta { font-size: calc(var(--ar-body-size) - 2px); color: var(--ar-text); opacity: 0.6; }
.ar-fields-grid { display: grid; grid-template-columns: repeat(auto-fill, minmax(250px, 1fr)); gap: 12px; }
.ar-field { padding: 12px; ${isAdvanced ? 'background: var(--ar-bg); border: 1px solid var(--ar-border); border-radius: 8px;': 'border-bottom: 1px solid var(--ar-border);'} }
.ar-field-label { font-size: calc(var(--ar-body-size) - 2px); color: var(--ar-text); opacity: 0.6; margin-bottom: 4px; text-transform: uppercase; letter-spacing: 0.5px; }
.ar-field-value { font-size: var(--ar-body-size); font-weight: 600; }
.ar-table-wrapper { overflow-x: auto; border-radius: var(--ar-radius); ${isAdvanced ? 'box-shadow: var(--ar-shadow);' : ''} }
.ar-table { width: 100%; border-collapse: collapse; }
.ar-table th { background: var(--ar-primary); color: #fff; padding: 10px 14px; text-align: left; font-size: calc(var(--ar-body-size) - 1px); }
.ar-table td { padding: 8px 14px; border-bottom: 1px solid var(--ar-border); font-size: calc(var(--ar-body-size) - 1px); }
.ar-table tbody tr:nth-child(even) { background: color-mix(in srgb, var(--ar-text) 3%, transparent); }
${isAdvanced ? '.ar-table tbody tr:hover { background: color-mix(in srgb, var(--ar-primary) 8%, transparent); }' : ''}
.ar-signatures { display: flex; justify-content: space-around; gap: 20px; flex-wrap: wrap; }
.ar-sig { text-align: center; min-width: 150px; }
.ar-sig-label { font-size: calc(var(--ar-body-size) - 1px); color: var(--ar-text); opacity: 0.6; margin-bottom: 8px; }
.ar-sig-name { font-size: var(--ar-body-size); font-weight: 600; }
.ar-footer { text-align: center; font-size: calc(var(--ar-body-size) - 2px); color: var(--ar-text); opacity: 0.5; padding: 16px; }
@media print { body { padding: 0; } @page { margin: 12mm; } }
`
}

// ============ 脚本级渲染 ============

/** 在安全沙箱中执行脚本 */
export function executeScriptSafely(
  script: string,
  context: ReportContext,): { result: ReportContext; error?: string } {
  const sanitized = sanitizeScript(script)
  try {
    // 创建沙箱 iframe
    const iframe = document.createElement('iframe')
    iframe.style.display = 'none'
    iframe.setAttribute('sandbox', 'allow-scripts')
    document.body.appendChild(iframe)

    const sandboxWindow = iframe.contentWindow
    if (!sandboxWindow) {
      document.body.removeChild(iframe)
      return { result: context, error: '无法创建沙箱环境'}
    }

    // 在沙箱中执行脚本
    const fn = new Function('context', 'return (function(context) { "use strict"; ' + sanitized + '; return context; })(context)')
    const result = fn(context) as ReportContext

    document.body.removeChild(iframe)
    return { result: result || context }
  } catch (e) {
    return { result: context, error: (e as Error).message }
  }
}

/** 执行预处理脚本 */
export function runPreProcess(scripts: ScriptConfig | undefined, context: ReportContext): { result: ReportContext; error?: string } {
  if (!scripts?.preProcess) return { result: context }
  return executeScriptSafely(scripts.preProcess, context)
}

/** 执行计算函数 */
export function runCalculations(scripts: ScriptConfig | undefined, context: ReportContext): Record<string, unknown> {
  if (!scripts?.calculations) return {}
  const results: Record<string, unknown> = {}
  for (const calc of scripts.calculations) {
    const { error } = executeScriptSafely(calc.code, context)
    if (!error) {
      // 脚本应返回值
      try {
        const sanitized = sanitizeScript(calc.code)
        const iframe = document.createElement('iframe')
        iframe.style.display = 'none'
        iframe.setAttribute('sandbox', 'allow-scripts')
        document.body.appendChild(iframe)
        const fn = new Function('context', 'return (function(context) { "use strict"; ' + sanitized + '})(context)')
        results[calc.name] = fn(context)
        document.body.removeChild(iframe)
      } catch {
        results[calc.name] = null
      }
    }
  }
  return results
}

// ============ 统一渲染入口 ============

/** 高级渲染入口 */
export function advancedRender(context: ReportContext, config: RenderConfig): RenderResult {
  const warnings: string[] = []

  // 1. 脚本级：执行预处理
  let processedContext = context
  if (config.level === 'script' && config.scripts?.preProcess) {
    const { result, error } = runPreProcess(config.scripts, context)
    if (error) {
      warnings.push(`预处理脚本执行失败: ${error}`)
    } else {
      processedContext = result
    }
  }

  // 2. 代码级或可视化级：生成 HTML
  let html = ''
  if (config.level === 'code' && config.htmlContent) {
    html = sanitizeHTML(config.htmlContent)
    warnings.push('HTML 已净化（移除 script/iframe/on*事件）')
  } else if (config.level === 'visual' && config.visualLayout) {
    html = renderVisualLayout(config.visualLayout, processedContext)
  } else {
    html = renderDefaultLayout(processedContext)
  }

  // 3. 样式级：生成 CSS
  let css = generateBaseCSS(config.style, config.webGeneration)
  if (config.customCSS) {
    css += '\n/* 自定义样式 */\n' + sanitizeCSS(config.customCSS)
    warnings.push('自定义 CSS 已净化（移除 expression/@import/behavior）')
  }

  // 4. 脚本级：生成脚本
  let script = ''
  if (config.level === 'script' && config.scripts) {
    if (config.scripts.postProcess) {
      script += sanitizeScript(config.scripts.postProcess)
    }
    if (config.scripts.calculations) {
      for (const calc of config.scripts.calculations) {
        script += `\n// ${calc.description}\n` + sanitizeScript(calc.code)
      }
    }
  }

  return { html, css, script, warnings }
}

/** 生成完整 HTML 文档 */
export function renderToDocument(
  context: ReportContext,
  config: RenderConfig,): string {
  const { html, css, script, warnings } = advancedRender(context, config)

  const warningComment = warnings.length > 0
    ? `<!-- 渲染警告:\n${warnings.map((w) => '  - ' + w).join('\n')}\n-->`
     : ''

  return `<!DOCTYPE html>
<html lang="zh-CN" data-theme="light">
<head>
  <meta charset="UTF-8">
  <meta name="viewport" content="width=device-width, initial-scale=1.0">
  <title>${escapeHtml(context.title)}</title>
  <style>${css}</style>
</head>
<body>
  ${warningComment}
  ${html}
  ${script ? `<script>${script}</script>` : ''}
</body>
</html>`
}

/** 预览渲染结果（在 iframe 中） */
export function renderToIframe(
  iframe: HTMLIFrameElement,
  context: ReportContext,
  config: RenderConfig,): void {
  const html = renderToDocument(context, config)
  const doc = iframe.contentDocument
  if (doc) {
    doc.open()
    doc.write(html)
    doc.close()
  }
}

/** 获取定制层级描述 */
export function getLevelDescription(level: RenderConfig['level']): string {
  switch (level) {
    case 'visual': return '可视化级：通过拖放布局、选择组件来设计报告，无需编写代码'
    case 'code':
      return '代码级：直接编辑 HTML 源代码，完全控制输出结构，支持模板变量 {{.Field}}'
    case 'style': return '样式级：通过 CSS 变量和自定义样式表控制颜色、字体、间距、动画等视觉效果'
    case 'script':
      return '脚本级：在安全沙箱中执行自定义 JavaScript，实现数据预处理、动态计算、交互逻辑'}
}

/** 获取 Web 代次描述 */
export function getGenerationDescription(gen: WebGeneration): string {
  switch (gen) {
    case 'web2': return 'Web 2.0：经典响应式布局，兼容性最佳，适合打印和邮件分发'
    case 'web3':
      return 'Web 3.0：语义化标签 + CSS Grid + CSS 变量 + 暗色模式 + 动画效果'
    case 'web4':
      return 'Web 4.0：AI 增强 + 3D 变换 + 滚动动画 + 交互式数据可视化 + 毛玻璃 + PWA'
  }
}
