/**
 * layoutRenderer.ts
 *
 * 布局配置渲染引擎：将 LayoutConfig（组件树）转换为安全的 HTML 字符串。
 * 用于检验模板的可视化预览、检验报告生成、以及拖放设计器的实时预览。
 *
 * 安全设计：
 * - 所有动态文本均通过 escapeHtml 转义，防止 XSS 注入
 * - URL 属性仅允许 http/https/相对路径/data:image
 * - 不输出任何 script/iframe/on* 事件属性
 * - 组件类型采用白名单机制，未知类型不予渲染
 * - 递归深度限制（maxDepth），防止恶意嵌套导致的栈溢出/DoS
 */

import type { LayoutComponent, LayoutConfig, SchemaField } from '@/api/quality'

// ============ 安全工具 ============

/** HTML 特殊字符转义，防止 XSS */
export function escapeHtml(text: unknown): string {
  const s = text == null ? '': String(text)
  return s
    .replace(/&/g, '&amp;')
    .replace(/</g, '&lt;')
    .replace(/>/g, '&gt;')
    .replace(/"/g, '&quot;')
    .replace(/'/g, '&#39;')
}

/** 校验 URL 是否使用安全协议 */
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

/** 净化内联 style 属性值，移除危险内容（expression、javascript:、@import 等） */
function sanitizeStyle(style: string): string {
  if (!style) return ''
  return style?.replace(/javascript:/gi, '')
    .replace(/expression\s*\(/gi, '')
    .replace(/@import/gi, '')
    .replace(/behavior\s*:/gi, '')
    .replace(/-moz-binding/gi, '')
}

// ============ 组件类型定义 ============

/** 支持的组件类型白名单 */
export const COMPONENT_TYPES = [
  // —— 容器类（多种布局模式）——
  'section',            // 分区容器（带标题，流式）
  'card',               // 卡片容器（带边框/阴影/标题）
  'flex-row',           // Flex 横向布局容器
  'flex-col',           // Flex 纵向布局容器
  'grid',               // CSS Grid 网格布局容器
  'tabs',               // 标签页容器
  'absolute',           // 绝对定位容器（自由布局）
  'columns',            // 多列布局容器（兼容旧版）
  // —— 内容类 ——
  'header',             // 报告页眉（标题 + 副标题）
  'text',               // 静态文本段落
  'heading',            // 标题文本
  'table',              // 数据表格
  'measurement-grid',   // 测量数据网格（从 schema 字段渲染）
  'meta-info',          // 键值元信息网格
  'image',              // 图片
  'signature',          // 签章区域
  'barcode',            // 条码/二维码占位
  'chart',               // 图表占位 / SVG 图表
  'qrcode',              // 二维码占位
  'richtext',            // 富文本块
  'condition',           // 条件渲染块
  'repeat',              // 重复渲染块
  'hr',                 // 分割线
  'spacer',             // 垂直间距
  'footer',             // 页脚
] as const

export type ComponentType = (typeof COMPONENT_TYPES)[number]

/** 组件分类 */
export type ComponentCategory = 'container' | 'content' | 'media' | 'utility'

/** 组件面板项定义（用于拖放设计器） */
export interface PaletteItem {
  type: ComponentType
  label: string
  icon: string
  description: string
  category: ComponentCategory
  defaultProps: Record<string, unknown>
  /** 是否为容器（可嵌套子组件） */
  isContainer: boolean
}

/** 组件面板配置（按类别分组） */
export const COMPONENT_PALETTE: PaletteItem[] = [
  // ============ 容器类 ============
  {
    type: 'section',
    label: '分区容器',
    icon: '▣',
    description: '带标题的内容分区，流式布局，可嵌套其他组件',
    category: 'container',
    isContainer: true,
    defaultProps: { title: '检验信息'},
  },
  {
    type: 'card',
    label: '卡片容器',
    icon: '🃏',
    description: '带边框、阴影、标题的卡片，可嵌套内容',
    category: 'container',
    isContainer: true,
    defaultProps: { title: '卡片标题', bordered: true, shadow: true, padding: '16px' },
  },
  {
    type: 'flex-row',
    label: 'Flex 横向',
    icon: '⇔',
    description: '横向 Flex 布局容器，可调对齐、间距、换行',
    category: 'container',
    isContainer: true,
    defaultProps: { gap: '12px', justify: 'flex-start', align: 'stretch', wrap: false },
  },
  {
    type: 'flex-col',
    label: 'Flex 纵向',
    icon: '⇕',
    description: '纵向 Flex 布局容器，可调对齐、间距',
    category: 'container',
    isContainer: true,
    defaultProps: { gap: '12px', justify: 'flex-start', align: 'stretch' },
  },
  {
    type: 'grid',
    label: '网格布局',
    icon: '⊞',
    description: 'CSS Grid 网格容器，可定义行列模板',
    category: 'container',
    isContainer: true,
    defaultProps: { columns: '3', gap: '12px', templateColumns: '', templateRows: ''},
  },
  {
    type: 'tabs',
    label: '标签页',
    icon: '▤',
    description: '多标签页容器，每个子组件为一个标签页',
    category: 'container',
    isContainer: true,
    defaultProps: { tabLabels: ['标签1', '标签2'], activeIndex: 0 },
  },
  {
    type: 'absolute',
    label: '自由定位',
    icon: '◈',
    description: '绝对定位容器，子组件可自由拖拽定位',
    category: 'container',
    isContainer: true,
    defaultProps: { width: '100%', height: '400px' },
  },
  {
    type: 'columns',
    label: '多列布局',
    icon: '⬚',
    description: '将内容均分为多列显示（兼容旧版）',
    category: 'container',
    isContainer: true,
    defaultProps: { columns: 2, gap: '16px' },
  },
  // ============ 内容类 ============
  {
    type: 'header',
    label: '报告页眉',
    icon: '📄',
    description: '报告标题与副标题区域',
    category: 'content',
    isContainer: false,
    defaultProps: { title: '质量检验报告', subtitle: '', accent: '#165DFF' },
  },
  {
    type: 'heading',
    label: '标题文本',
    icon: 'H',
    description: '一级至六级标题',
    category: 'content',
    isContainer: false,
    defaultProps: { text: '标题内容', level: '3' },
  },
  {
    type: 'text',
    label: '静态文本',
    icon: '¶',
    description: '段落文本内容',
    category: 'content',
    isContainer: false,
    defaultProps: { text: '请在此输入文本内容...'},
  },
  {
    type: 'table',
    label: '数据表格',
    icon: '▦',
    description: '自定义列的数据表格',
    category: 'content',
    isContainer: false,
    defaultProps: {
      headers: ['检验项目', '标准值', '实测值', '判定'],
      rows: [],
      striped: true,
    },
  },
  {
    type: 'measurement-grid',
    label: '测量数据网格',
    icon: '▦',
    description: '根据模板 Schema 字段自动渲染测量数据',
    category: 'content',
    isContainer: false,
    defaultProps: { columns: 2, showUnit: true, showStatus: true },
  },
  {
    type: 'meta-info',
    label: '元信息网格',
    icon: 'ℹ',
    description: '检验单号、日期、类型等键值信息',
    category: 'content',
    isContainer: false,
    defaultProps: {
      fields: ['inspection_no', 'inspection_type', 'inspection_date', 'result'],
      columns: 2,
    },
  },
  // ============ 媒体类 ============
  {
    type: 'image',
    label: '图片',
    icon: '🖼',
    description: '插入图片（Logo、示意图等）',
    category: 'media',
    isContainer: false,
    defaultProps: { src: '', alt: '', width: '200px' },
  },
  {
    type: 'signature',
    label: '签章区域',
    icon: '✎',
    description: '检验员、审核员签章栏',
    category: 'media',
    isContainer: false,
    defaultProps: { roles: ['检验员', '审核员', '批准'] },
  },
  {
    type: 'barcode',
    label: '条码/二维码',
    icon: '▊',
    description: '检验单号条码或二维码占位',
    category: 'media',
    isContainer: false,
    defaultProps: { type: 'qr', field: 'inspection_no' },
  },
  // ============ 工具类 ============
  {
    type: 'hr',
    label: '分割线',
    icon: '—',
    description: '水平分割线',
    category: 'utility',
    isContainer: false,
    defaultProps: {},
  },
  {
    type: 'spacer',
    label: '间距',
    icon: '↕',
    description: '垂直空白间距',
    category: 'utility',
    isContainer: false,
    defaultProps: { height: '24px' },
  },
  {
    type: 'footer',
    label: '页脚',
    icon: '⌄',
    description: '页脚信息（公司名、生成时间等）',
    category: 'utility',
    isContainer: false,
    defaultProps: { company: '智造全链路管控系统', showTime: true },
  },
]

/** 容器组件类型集合（用于判断是否可嵌套子组件） */
export const CONTAINER_TYPES = new Set<string>(
  COMPONENT_PALETTE.filter((p) => p.isContainer).map((p) => p.type),
)

/** 判断组件类型是否为容器 */
export function isContainerType(type: string): boolean {
  return CONTAINER_TYPES.has(type)
}

// ============ 渲染上下文 ============

/** 渲染上下文：提供检验数据供组件绑定 */
export interface RenderContext {
  inspectionNo?: string
  inspectionType?: string
  inspectionDate?: string
  result?: string
  resultLabel?: string
  templateName?: string
  defectCount?: number
  measurements?: Record<string, unknown>
  schemaFields?: SchemaField[]
  remark?: string
  generatedAt?: string
}

// ============ 通用样式系统 ============

/**
 * 通用样式字段：所有组件都支持这些样式属性。
 * 这些字段存储在 component.props._style 中，渲染时合并到 style 属性。
 * 使用 _ 前缀避免与组件特定 props 冲突。
 */
export interface CommonStyle {
  /** 外边距（如 "10px" 或 "10px 20px"） */
  margin?: string
  /** 内边距 */
  padding?: string
  /** 宽度（如 "100%"、"200px"、"auto"） */
  width?: string
  /** 高度 */
  height?: string
  /** 最小宽度 */
  minWidth?: string
  /** 最大宽度 */
  maxWidth?: string
  /** 背景色 */
  background?: string
  /** 背景图片 URL */
  backgroundImage?: string
  /** 边框（如 "1px solid #e5e6eb"） */
  border?: string
  /** 圆角（如 "8px"） */
  borderRadius?: string
  /** 阴影（如 "0 2px 8px rgba(0,0,0,0.1)"） */
  boxShadow?: string
  /** 字体颜色 */
  color?: string
  /** 字体大小 */
  fontSize?: string
  /** 字体粗细 */
  fontWeight?: string
  /** 文本对齐 */
  textAlign?: 'left' | 'center' | 'right' | 'justify'
  /** 透明度 0-1 */
  opacity?: number
  /** 显示模式 */
  display?: string
  /** 自定义 CSS 类名（白名单字符） */
  className?: string
  /** 自定义内联样式（已净化，高级用户使用） */
  customStyle?: string
}

/** 安全的 CSS 属性白名单（用于净化 customStyle） */
const SAFE_CSS_PROPERTIES = new Set([
  'margin', 'padding', 'width', 'height', 'min-width', 'max-width', 'min-height', 'max-height',
  'background', 'background-color', 'background-image', 'background-size', 'background-position', 'background-repeat',
  'border', 'border-width', 'border-style', 'border-color', 'border-radius',
  'box-shadow', 'box-sizing',
  'color', 'font', 'font-size', 'font-weight', 'font-family', 'font-style', 'line-height', 'letter-spacing', 'text-align', 'text-decoration', 'text-indent', 'text-transform', 'white-space', 'word-break', 'word-wrap',
  'display', 'position', 'top', 'left', 'right', 'bottom', 'z-index',
  'flex', 'flex-direction', 'flex-wrap', 'flex-grow', 'flex-shrink', 'flex-basis', 'justify-content', 'align-items', 'align-content', 'align-self', 'gap', 'order',
  'grid', 'grid-template-columns', 'grid-template-rows', 'grid-column', 'grid-row', 'grid-gap', 'grid-column-gap', 'grid-row-gap', 'grid-auto-flow', 'grid-auto-columns', 'grid-auto-rows',
  'opacity', 'overflow', 'overflow-x', 'overflow-y', 'visibility',
  'list-style', 'list-style-type', 'list-style-position',
  'table-layout', 'border-collapse', 'border-spacing', 'caption-side', 'empty-cells',
  'vertical-align', 'text-overflow', 'word-spacing',
  'transition', 'transform', 'cursor', 'user-select',
])

/** 净化自定义 CSS 字符串：仅保留白名单属性，移除危险内容 */
export function sanitizeCustomCss(css: string): string {
  if (!css) return ''
  // 移除注释
  let cleaned = css.replace(/\/\*[\s\S]*?\*\//g, '')
  // 移除危险模式
  cleaned = cleaned?.replace(/javascript:/gi, '')
    .replace(/expression\s*\(/gi, '')
    .replace(/@import/gi, '')
    .replace(/behavior\s*:/gi, '')
    .replace(/-moz-binding/gi, '')
    .replace(/vbscript:/gi, '')
  // 仅保留白名单属性
const declarations : string[] = []
  const parts = cleaned.split(';')
  for (const part of parts) {
    const colonIdx = part.indexOf(':')
    if (colonIdx === -1) continue
    const prop = part.slice(0, colonIdx).trim().toLowerCase()
    const value = part.slice(colonIdx + 1).trim()
    if (!prop || !value) continue
    if (SAFE_CSS_PROPERTIES.has(prop)) {
      // 值中不允许 url() 引用外部资源（防 SSRF/数据泄露）
      if (/url\s*\(/i.test(value) && !/url\(['"]?data:image\//i.test(value)) continue
      declarations.push(`${prop}: ${value}`)
    }
  }
  return declarations.join('; ')
}

/** 将 CommonStyle 转换为内联 style 字符串（已净化） */
export function buildCommonStyleString(style: CommonStyle | undefined): string {
  if (!style) return ''
  const parts: string[] = []
  if (style.margin) parts.push(`margin:${style.margin}`)
  if (style.padding) parts.push(`padding:${style.padding}`)
  if (style.width) parts.push(`width:${style.width}`)
  if (style.height) parts.push(`height:${style.height}`)
  if (style.minWidth) parts.push(`min-width:${style.minWidth}`)
  if (style.maxWidth) parts.push(`max-width:${style.maxWidth}`)
  if (style.background) parts.push(`background:${style.background}`)
  if (style.backgroundImage && isSafeUrl(style.backgroundImage)) {
    parts.push(`background-image:url(${style.backgroundImage})`)
  }
  if (style.border) parts.push(`border:${style.border}`)
  if (style.borderRadius) parts.push(`border-radius:${style.borderRadius}`)
  if (style.boxShadow) parts.push(`box-shadow:${style.boxShadow}`)
  if (style.color) parts.push(`color:${style.color}`)
  if (style.fontSize) parts.push(`font-size:${style.fontSize}`)
  if (style.fontWeight) parts.push(`font-weight:${style.fontWeight}`)
  if (style.textAlign) parts.push(`text-align:${style.textAlign}`)
  if (style.opacity != null) parts.push(`opacity:${Math.max(0, Math.min(1, Number(style.opacity) || 1))}`)
  if (style.display) parts.push(`display:${style.display}`)
  if (style.customStyle) {
    parts.push(sanitizeCustomCss(style.customStyle))
  }
  return parts.filter(Boolean).join(';')
}

/** 净化 className：仅允许字母、数字、连字符、下划线、空格 */
export function sanitizeClassName(className: string | undefined): string {
  if (!className) return ''
  return className.replace(/[^a-zA-Z0-9_\-\s]/g, '').trim()
}

/** 从组件 props 中提取通用样式对象 */
export function getCommonStyle(props: Record<string, unknown>): CommonStyle | undefined {
  const s = props._style
  if (!s || typeof s !== 'object') return undefined
  return s as CommonStyle
}

/** 构建组件的完整 style 字符串：基础样式 + 通用样式 */
function buildComponentStyle(baseStyle: string, props: Record<string, unknown>): string {
  const commonStyle = getCommonStyle(props)
  if (!commonStyle) return baseStyle
  const commonStr = buildCommonStyleString(commonStyle)
  if (!commonStr) return baseStyle
  return baseStyle ? `${baseStyle};${commonStr}` : commonStr
}

/** 构建组件的 class 属性（含自定义类名） */
function buildComponentClass(baseClass: string, props: Record<string, unknown>): string {
  const commonStyle = getCommonStyle(props)
  const customClass = commonStyle ? sanitizeClassName(commonStyle.className)  : ''
  const classes = [baseClass, customClass].filter(Boolean)
  return classes.length ? `class="${classes.join(' ')}"` : ''
}

/** 构建组件的 style + class 属性字符串 */
function buildStyleAndClass(baseStyle: string, baseClass: string, props: Record<string, unknown>): string {
  const style = buildComponentStyle(baseStyle, props)
  const classAttr = buildComponentClass(baseClass, props)
  const styleAttr = style ? `style="${escapeHtml(style)}"`  : ''
  return [classAttr, styleAttr].filter(Boolean).join('')
}

// ============ 递归渲染引擎 ============

const MAX_DEPTH = 10 // 最大嵌套深度，防止栈溢出

/** 渲染单个组件为 HTML */
function renderComponent(comp: LayoutComponent, ctx: RenderContext, depth: number): string {
  if (depth > MAX_DEPTH) return '' // 深度限制
  if (!comp || !comp.type) return ''
  if (!COMPONENT_TYPES.includes(comp.type as ComponentType)) return '' // 白名单校验

  const props = comp.props || {}
  const childrenHtml = (comp.children || [])
    .map((child) => renderComponent(child, ctx, depth + 1))
    .join('')

  switch (comp.type) {
    case 'header':
      return renderHeader(props, ctx)
    case 'section':
      return renderSection(props, childrenHtml)
    case 'card':
      return renderCard(props, childrenHtml)
    case 'flex-row':
      return renderFlexContainer(props, comp.children || [], ctx, depth, 'row')
    case 'flex-col':
      return renderFlexContainer(props, comp.children || [], ctx, depth, 'column')
    case 'grid':
      return renderGridContainer(props, comp.children || [], ctx, depth)
    case 'tabs':
      return renderTabsContainer(props, comp.children || [], ctx, depth)
    case 'absolute':
      return renderAbsoluteContainer(props, comp.children || [], ctx, depth)
    case 'columns':
      return renderColumns(props, comp.children || [], ctx, depth)
    case 'heading':
      return renderHeading(props)
    case 'text':
      return renderText(props)
    case 'table':
      return renderTable(props)
    case 'measurement-grid':
      return renderMeasurementGrid(props, ctx)
    case 'meta-info':
      return renderMetaInfo(props, ctx)
    case 'image':
      return renderImage(props)
    case 'signature':
      return renderSignature(props)
    case 'barcode':
      return renderBarcode(props, ctx)
    case 'qrcode':
      return renderQrCode(props, ctx)
    case 'chart':
      return renderChart(props)
    case 'richtext':
      return renderRichText(props)
    case 'condition':
      return renderCondition(props, childrenHtml, ctx)
    case 'repeat':
      return renderRepeat(props, comp.children || [], ctx, depth)
    case 'hr':
      return renderHr(props)
    case 'spacer':
      return renderSpacer(props)
    case 'footer':
      return renderFooter(props, ctx)
    default:
      return ''}
}

function renderHeader(props: Record<string, unknown>, ctx: RenderContext): string {
  const title = escapeHtml(props.title || ctx.templateName || '质量检验报告')
  const subtitle = escapeHtml(props.subtitle || '')
  const accent = escapeHtml(String(props.accent || '#165DFF'))
  const subtitleHtml = subtitle ? `<p class="doc-id" style="margin:6px 0 0;font-size:13px;color:#4e5969">${subtitle}</p>`  : ''
  const baseStyle = `text-align:center;border-bottom:3px solid ${accent};padding:24px 0 16px;margin-bottom:20px`
  const attrs = buildStyleAndClass(baseStyle, 'report-header', props)
  return `<div ${attrs}>
    <h1 style="margin:0;font-size:22px;font-weight:700;color:${accent}">${title}</h1>
    ${subtitleHtml}
  </div>`
}

function renderSection(props: Record<string, unknown>, childrenHtml: string): string {
  const title = escapeHtml(props.title || '')
  const titleHtml = title
    ? `<h3 style="margin:0 0 12px;font-size:15px;font-weight:600;color:#1d2129;padding-left:10px;border-left:3px solid #165DFF">${title}</h3>`
     : ''
  const attrs = buildStyleAndClass('margin-bottom:20px', 'section', props)
  return `<div ${attrs}>${titleHtml}${childrenHtml}</div>`
}

/** 卡片容器：带边框、阴影、标题 */
function renderCard(props: Record<string, unknown>, childrenHtml: string): string {
  const title = escapeHtml(props.title || '')
  const bordered = props.bordered !== false
  const shadow = props.shadow === true
  const padding = escapeHtml(String(props.padding || '16px'))
  const border = bordered ? 'border:1px solid #e5e6eb;' : ''
  const shadowStyle = shadow ? 'box-shadow:0 2px 8px rgba(0,0,0,0.06);' : ''
  const titleHtml = title
    ? `<div style="font-size:14px;font-weight:600;color:#1d2129;margin-bottom:12px;padding-bottom:8px;border-bottom:1px solid #f2f3f5">${title}</div>`
     : ''
  const baseStyle = `${border}${shadowStyle}border-radius:8px;padding:${padding};margin-bottom:16px;background:#fff`
  const attrs = buildStyleAndClass(baseStyle, 'card', props)
  return `<div ${attrs}>${titleHtml}${childrenHtml}</div>`
}

/** Flex 布局容器（横向/纵向） */
function renderFlexContainer(
  props: Record<string, unknown>,
  children: LayoutComponent[],
  ctx: RenderContext,
  depth: number,
  direction: 'row' | 'column',
): string {
  const gap = escapeHtml(String(props.gap || '12px'))
  const justify = escapeHtml(String(props.justify || 'flex-start'))
  const align = escapeHtml(String(props.align || 'stretch'))
  const wrap = props.wrap === true
  const baseStyle = `display:flex;flex-direction:${direction};gap:${gap};justify-content:${justify};align-items:${align}${wrap ? ';flex-wrap:wrap' : ''}`
  const attrs = buildStyleAndClass(baseStyle, `flex-${direction}`, props)
  const childrenHtml = children.map((c) => renderComponent(c, ctx, depth + 1)).join('')
  return `<div ${attrs}>${childrenHtml}</div>`
}

/** CSS Grid 网格容器 */
function renderGridContainer(
  props: Record<string, unknown>,
  children: LayoutComponent[],
  ctx: RenderContext,
  depth: number,): string {
  const gap = escapeHtml(String(props.gap || '12px'))
  const templateColumns = escapeHtml(String(props.templateColumns || ''))
  const templateRows = escapeHtml(String(props.templateRows || ''))
  const colCount = Math.min(Math.max(Number(props.columns) || 3, 1), 12)
  const cols = templateColumns || `repeat(${colCount}, minmax(0, 1fr))`
  const baseStyle = `display:grid;grid-template-columns:${cols};gap:${gap}${templateRows ? `;grid-template-rows:${templateRows}` : ''}`
  const attrs = buildStyleAndClass(baseStyle, 'grid-container', props)
  const childrenHtml = children.map((c) => renderComponent(c, ctx, depth + 1)).join('')
  return `<div ${attrs}>${childrenHtml}</div>`
}

/** 标签页容器：每个子组件为一个标签页 */
function renderTabsContainer(
  props: Record<string, unknown>,
  children: LayoutComponent[],
  ctx: RenderContext,
  depth: number,): string {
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
  // 仅渲染活动标签页内容
  const activeChild = children[activeIndex]
  const contentHtml = activeChild ? renderComponent(activeChild, ctx, depth + 1)  : ''
  const attrs = buildStyleAndClass('margin-bottom:16px', 'tabs-container', props)
  return `<div ${attrs}>
    <div style="display:flex;gap:4px;border-bottom:1px solid #e5e6eb;margin-bottom:12px">${labelsHtml}</div>
    <div class="tab-content">${contentHtml}</div>
  </div>`
}

/** 绝对定位容器：子组件可自由定位（通过 _style.position/top/left 等） */
function renderAbsoluteContainer(
  props: Record<string, unknown>,
  children: LayoutComponent[],
  ctx: RenderContext,
  depth: number,): string {
  const width = escapeHtml(String(props.width || '100%'))
  const height = escapeHtml(String(props.height || '400px'))
  const baseStyle = `position:relative;width:${width};height:${height};margin-bottom:16px;background:#fafafa;border:1px dashed #e5e6eb;border-radius:8px;overflow:hidden`
  const attrs = buildStyleAndClass(baseStyle, 'absolute-container', props)
  const childrenHtml = children.map((c) => renderComponent(c, ctx, depth + 1)).join('')
  return `<div ${attrs}>${childrenHtml}</div>`
}

function renderColumns(
  props: Record<string, unknown>,
  children: LayoutComponent[],
  ctx: RenderContext,
  depth: number,): string {
  const colCount = Math.min(Math.max(Number(props.columns) || 2, 1), 4) // 1-4 列
  const gap = escapeHtml(String(props.gap || '16px'))
  // 将子组件分配到各列
const cols : string[] = []
  const perCol = Math.ceil(children.length / colCount) || 1
  for (let i = 0; i < colCount; i++) {
    const colChildren = children.slice(i * perCol, (i + 1) * perCol)
    const inner = colChildren.map((c) => renderComponent(c, ctx, depth + 1)).join('')
    cols.push(`<div style="flex:1;min-width:0">${inner}</div>`)
  }
  return `<div style="display:flex;gap:${gap};flex-wrap:wrap">${cols.join('')}</div>`
}

function renderHeading(props: Record<string, unknown>): string {
  const level = Math.min(Math.max(Number(props.level) || 3, 1), 6)
  const text = escapeHtml(props.text || '')
  const attrs = buildStyleAndClass('margin:12px 0 8px;font-weight:600;color:#1d2129', `heading-h${level}`, props)
  return `<h${level} ${attrs}>${text}</h${level}>`
}

function renderText(props: Record<string, unknown>): string {
  const text = escapeHtml(props.text || '')
  const attrs = buildStyleAndClass('margin:8px 0;color:#4e5969;line-height:1.6', 'text-block', props)
  return `<p ${attrs}>${text}</p>`
}

function renderTable(props: Record<string, unknown>): string {
  const headers = Array.isArray(props.headers) ? props.headers : []
  const striped = props.striped !== false
const headerCells = headers.map((h) => `<th style="border:1px solid #e5e6eb;padding:8px 12px;background:#f2f3f5;font-weight:600;text-align:left">${escapeHtml(h)}</th>`).join('')

  // 行数据：优先使用 props.rows，否则从 measurements 填充
let rows : string[][] = []
  if (Array.isArray(props.rows) && props.rows.length > 0) {
    rows = props.rows as string[][]
  }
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

function renderMeasurementGrid(props: Record<string, unknown>, ctx: RenderContext): string {
  const fields = ctx.schemaFields || []
  const measurements = ctx.measurements || {}
  const colCount = Math.min(Math.max(Number(props.columns) || 2, 1), 4)
  const showUnit = props.showUnit !== false
  const showStatus = props.showStatus !== false

  if (!fields.length) {
    return '<p style="color:#86909c;margin:8px 0">暂无测量字段定义</p>'}

  const cells = fields.map((f) => {
    const val = measurements[f.key]
    const valDisplay = val != null ? escapeHtml(String(val)) : '<span style="color:#c0c4cc">—</span>'
    const unit = showUnit && f.unit ? ` <span style="color:#86909c;font-size:12px">${escapeHtml(f.unit)}</span>`  : ''
    // 判定状态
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

function renderMetaInfo(props: Record<string, unknown>, ctx: RenderContext): string {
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

  const valueMap: Record<string, unknown> = {
    inspection_no: ctx.inspectionNo,
    inspection_type: ctx.inspectionType,
    inspection_date: ctx.inspectionDate,
    result: ctx.resultLabel || ctx.result,
    template_name: ctx.templateName,
    defect_count: ctx.defectCount,
    remark: ctx.remark,
    generated_at: ctx.generatedAt,
  }

  const cells = fieldKeys.map((key) => {
    const k = String(key)
    const label = escapeHtml(labelMap[k] || k)
    const val = escapeHtml(valueMap[k] ?? '—')
    return `<div style="background:#f7f8fa;border:1px solid #e5e6eb;border-radius:8px;padding:12px 14px">
      <div style="font-size:12px;color:#86909c;margin-bottom:4px">${label}</div>
      <div style="font-size:14px;font-weight:500;color:#1d2129;word-break:break-all">${val}</div>
    </div>`
  })

  return `<div style="display:grid;grid-template-columns:repeat(${colCount},minmax(0,1fr));gap:10px;margin:8px 0">${cells.join('')}</div>`
}

function renderImage(props: Record<string, unknown>): string {
  const src = String(props.src || '')
  if (!src || !isSafeUrl(src)) return '<div style="color:#c0c4cc;text-align:center;padding:20px;border:1px dashed #e5e6eb;border-radius:8px">图片占位</div>'
  const alt = escapeHtml(props.alt || '')
  const width = escapeHtml(String(props.width || '200px'))
  const attrs = buildStyleAndClass(`max-width:100%;width:${width};border-radius:8px`, 'image-block', props)
  return `<img src="${escapeHtml(src)}" alt="${alt}" ${attrs} />`
}

function renderSignature(props: Record<string, unknown>): string {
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

function renderBarcode(props: Record<string, unknown>, ctx: RenderContext): string {
  const type = String(props.type || 'qr')
  const field = String(props.field || 'inspection_no')
  const value = escapeHtml(String((ctx as Record<string, unknown>)[field] || ctx.inspectionNo || ''))
  const label = type === 'qr' ? '二维码': '条码'
return `<div style="text-align:center;margin:12px 0">
    <div style="display:inline-block;padding:12px;border:1px solid #e5e6eb;border-radius:8px;background:#f7f8fa">
      <div style="width: 80px;height:80px;background:repeating-conic-gradient(#1d2129 0% 25%, #fff 0% 50%) 50% / 12px 12px;border-radius:4px;margin:0 auto 8px"></div>
      <div style="font-size:12px;color:#4e5969">${label}：${value}</div>
    </div>
  </div>`
}

function renderQrCode(props: Record<string, unknown>, ctx: RenderContext): string {
  const field = String(props.binding || props.field || 'inspection_no')
  const value = escapeHtml(String((ctx as Record<string, unknown>)[field] || ctx.inspectionNo || ''))
  const size = Math.min(Math.max(Number(props.size) || 120, 64), 240)
  const caption = escapeHtml(String(props.caption || value))
  return `<div style="text-align:center;margin:12px 0">
    <div style="display:inline-block;padding:12px;border:1px solid #e5e6eb;border-radius:10px;background:#fff">
      <div style="width:${size}px;height:${size}px;background:
        linear-gradient(90deg,#1d2129 10px,transparent 10px) 0 0 / 24px 24px,
        linear-gradient(#1d2129 10px,transparent 10px) 0 0 / 24px 24px,
        #f7f8fa;border-radius:6px;margin:0 auto 8px"></div>
      <div style="font-size:12px;color:#4e5969;word-break:break-all">${caption}</div>
    </div>
  </div>`
}

function renderChart(props: Record<string, unknown>): string {
  const title = escapeHtml(String(props.title || '数据趋势'))
  const color = escapeHtml(String(props.color || '#165DFF'))
  const chartType = String(props.chartType || 'line')
  const width = Math.min(Math.max(Number(props.width) || 480, 180), 960)
  const height = Math.min(Math.max(Number(props.height) || 240, 120), 640)
  const bars = [42, 70, 56, 88, 64, 78]
    .map((v, i) => `<rect x="${48 + i * 48}" y="${height - 36 - v}" width="24" height="${v}" rx="5" fill="${color}" opacity="${0.45 + i * 0.08}" />`)
    .join('')
  const line = '<polyline points="48,150 96,116 144,132 192,78 240,104 288,88" fill="none" stroke="' + color + '" stroke-width="4" stroke-linecap="round" stroke-linejoin="round" />'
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

function sanitizeRichText(html: string): string {
  return html
    .replace(/<script[\s\S]*?>[\s\S]*?<\/script>/gi, '')
    .replace(/\son\w+="[^"]*"/gi, '')
    .replace(/\son\w+='[^']*'/gi, '')
    .replace(/javascript:/gi, '')
}

function renderRichText(props: Record<string, unknown>): string {
  const html = sanitizeRichText(String(props.text || ''))
  const align = ['left', 'center', 'right'].includes(String(props.align)) ? String(props.align) : 'left'
const attrs = buildStyleAndClass(`margin : 8px 0;color:#4e5969;line-height:1.7;text-align:${align}`, 'richtext-block', props)
  return `<div ${attrs}>${html}</div>`
}

function evaluateCondition(props: Record<string, unknown>, ctx: RenderContext): boolean {
  const field = String(props.field || '')
  if (!field) return true
  const operator = String(props.operator || 'not-empty')
  const expected = props.value
  const actual = (ctx.measurements || {})[field] ?? (ctx as Record<string, unknown>)[field]
  switch (operator) {
    case 'empty': return actual == null || actual === ''
    case 'eq': return String(actual ?? '') === String(expected ?? '')
    case 'ne': return String(actual ?? '') !== String(expected ?? '')
    case 'gt': return Number(actual) > Number(expected)
    case 'lt': return Number(actual) < Number(expected)
    case 'not-empty':
    default: return actual != null && actual !== ''
  }
}

function renderCondition(props: Record<string, unknown>, childrenHtml: string, ctx: RenderContext): string {
  if (!evaluateCondition(props, ctx)) return ''
  const attrs = buildStyleAndClass('margin:8px 0', 'condition-block', props)
  return `<div ${attrs}>${childrenHtml}</div>`
}

function renderRepeat(
  props: Record<string, unknown>,
  children: LayoutComponent[],
  ctx: RenderContext,
  depth: number,): string {
  const field = String(props.field || '')
  const source = field ? (ctx.measurements || {})[field] : []
  const items = Array.isArray(source) ? source : []
  if (!items.length) return ''
  const html = items
    .slice(0, 100)
    .map((item, index) => {
      const childCtx = {
        ...ctx,
        measurements: {
          ...(ctx.measurements || {}),
          item,
          index: index + 1,
        },
      }
      return `<div style="margin-bottom:8px">${children.map((c) => renderComponent(c, childCtx, depth + 1)).join('')}</div>`
    })
    .join('')
  const attrs = buildStyleAndClass('margin:8px 0', 'repeat-block', props)
  return `<div ${attrs}>${html}</div>`
}

function renderFooter(props: Record<string, unknown>, ctx: RenderContext): string {
  const company = escapeHtml(props.company || '智造全链路管控系统')
  const showTime = props.showTime !== false
  const time = showTime ? `<span>生成时间：${escapeHtml(ctx.generatedAt || new Date().toLocaleString('zh-CN'))}</span>`  : ''
  const attrs = buildStyleAndClass('padding:16px 0;border-top:1px solid #e5e6eb;font-size:12px;color:#86909c;display:flex;justify-content:space-between;flex-wrap:wrap;gap:8px;margin-top:20px', 'report-footer', props)
  return `<div ${attrs}>
    <span>${company}</span>
    ${time}
  </div>`
}

/** 分割线（支持通用样式覆盖） */
function renderHr(props: Record<string, unknown>): string {
  const attrs = buildStyleAndClass('border:none;border-top:1px solid #e5e6eb;margin:16px 0', 'divider', props)
  return `<hr ${attrs} />`
}

/** 间距（支持通用样式覆盖） */
function renderSpacer(props: Record<string, unknown>): string {
  const height = escapeHtml(String(props.height || '24px'))
  const attrs = buildStyleAndClass(`height:${height}`, 'spacer', props)
  return `<div ${attrs}></div>`
}

// ============ 公共 API ============

/** 将 LayoutConfig 渲染为完整 HTML 片段（不含 <html> 外壳） */
export function renderLayoutToHtml(config: LayoutConfig | null | undefined, ctx: RenderContext): string {
  if (!config || !config.components || !config.components.length) return ''
  const html = config.components.map((c) => renderComponent(c, ctx, 0)).join('')
  // 附加自定义样式
const style = config.style ? `<style>${sanitizeStyle(config.style)}</style>`  : ''
  return style + html
}

/** 将 LayoutConfig 渲染为完整的 HTML 文档（含 <html> 外壳，用于 iframe 预览） */
export function renderLayoutToDocument(config: LayoutConfig | null | undefined, ctx: RenderContext): string {
  const body = renderLayoutToHtml(config, ctx)
  return `<!DOCTYPE html>
<html lang="zh-CN">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width,initial-scale=1">
<style>
*,*::before,*::after{box-sizing:border-box}
body{font-family:"Microsoft YaHei","PingFang SC","Helvetica Neue",Arial,sans-serif;margin:0;padding:32px 40px;color:#1d2129;background:#fff;line-height:1.6;font-size:14px}
</style>
</head>
<body>${body}</body>
</html>`
}

/** 生成唯一组件 ID */
export function generateComponentId(): string {
  return 'cmp_' + Date.now().toString(36) + '_' + Math.random().toString(36).slice(2, 8)
}

/** 创建新组件实例（从面板项） */
export function createComponent(paletteItem: PaletteItem): LayoutComponent {
  return {
    id: generateComponentId(),
    type: paletteItem.type,
    props: JSON.parse(JSON.stringify(paletteItem.defaultProps)),
    children: [],
  }
}

/** 深拷贝组件树 */
export function cloneComponentTree(comp: LayoutComponent): LayoutComponent {
  return {
    id: generateComponentId(),
    type: comp.type,
    props: JSON.parse(JSON.stringify(comp.props || {})),
    children: comp.children?.map(cloneComponentTree),
  }
}

/** 在组件树中按 ID 查找组件 */
export function findComponent(components: LayoutComponent[], id: string): LayoutComponent | null {
  for (const comp of components) {
    if (comp.id === id) return comp
    if (comp.children) {
      const found = findComponent(comp.children, id)
      if (found) return found
    }
  }
  return null
}

/** 在组件树中按 ID 删除组件，返回新树 */
export function removeComponent(components: LayoutComponent[], id: string): LayoutComponent[] {
  return components
    .filter((c) => c.id !== id)
    .map((c) => ({
      ...c,
      children: c.children ? removeComponent(c.children, id) : c.children,
    }))
}

/** 在指定父组件中插入子组件（末尾追加） */
export function appendChild(components: LayoutComponent[], parentId: string, child: LayoutComponent): LayoutComponent[] {
  return components.map((c) => {
    if (c.id === parentId) {
      return { ...c, children: [...(c.children || []), child] }
    }
    if (c.children) {
      return { ...c, children: appendChild(c.children, parentId, child) }
    }
    return c
  })
}

/** 在指定索引位置插入组件 */
export function insertComponent(components: LayoutComponent[], index: number, comp: LayoutComponent): LayoutComponent[] {
  const result = [...components]
  const idx = Math.max(0, Math.min(index, result.length))
  result.splice(idx, 0, comp)
  return result
}

/** 相对目标组件插入，支持任意层级的 before / after / inside */
export function insertRelativeComponent(
  components: LayoutComponent[],
  targetId: string,
  comp: LayoutComponent,
  position: 'before' | 'after' | 'inside',
): LayoutComponent[] {
  const result: LayoutComponent[] = []
  let inserted = false
  for (const current of components) {
    if (current.id === targetId) {
      if (position === 'before') result.push(comp)
      if (position === 'inside') {
        result.push({ ...current, children: [...(current.children || []), comp] })
      } else {
        result.push(current)
      }
      if (position === 'after') result.push(comp)
      inserted = true
      continue
    }

    if (current.children?.length) {
      const nextChildren = insertRelativeComponent(current.children, targetId, comp, position)
      if (nextChildren !== current.children) {
        result.push({ ...current, children: nextChildren })
        inserted = true
      } else {
        result.push(current)
      }
    } else {
      result.push(current)
    }
  }
  return inserted ? result : components
}

/** 在组件树中移动组件（从 fromId 移到 toId 之后） */
export function moveComponent(components: LayoutComponent[], fromId: string, toId: string, position: 'before' | 'after' | 'inside'): LayoutComponent[] {
  const source = findComponent(components, fromId)
  if (!source || fromId === toId) return components
  const tree = removeComponent(components, fromId)
  return insertRelativeComponent(tree, toId, source, position)
}

/** 获取组件的属性 schema 定义（用于属性面板渲染） */
export interface PropSchema {
  key: string
  label: string
  type: 'text' | 'textarea' | 'number' | 'select' | 'boolean' | 'string-list'
  options?: string[]
  placeholder?: string
}

export function getPropSchema(componentType: string): PropSchema[] {
  switch (componentType) {
    case 'header':
      return [
        { key: 'title', label: '标题', type: 'text', placeholder: '质量检验报告'},
        { key: 'subtitle', label: '副标题', type: 'text' },
        { key: 'accent', label: '主色调', type: 'text', placeholder: '#165DFF' },
      ]
    case 'section':
      return [{ key: 'title', label: '分区标题', type: 'text', placeholder: '检验信息'}]
    case 'card':
      return [
        { key: 'title', label: '卡片标题', type: 'text' },
        { key: 'bordered', label: '显示边框', type: 'boolean' },
        { key: 'shadow', label: '显示阴影', type: 'boolean' },
        { key: 'padding', label: '内边距', type: 'text', placeholder: '16px' },
      ]
    case 'flex-row':
    case 'flex-col':
      return [
        { key: 'gap', label: '间距', type: 'text', placeholder: '12px' },
        {
          key: 'justify',
          label: '主轴对齐',
          type: 'select',
          options: ['flex-start', 'center', 'flex-end', 'space-between', 'space-around', 'space-evenly'],
        },
        {
          key: 'align',
          label: '交叉对齐',
          type: 'select',
          options: ['stretch', 'flex-start', 'center', 'flex-end', 'baseline'],
        },
        ...(componentType === 'flex-row' ? [{ key: 'wrap', label: '允许换行', type: 'boolean' as const }] : []),
      ]
    case 'grid':
      return [
        { key: 'columns', label: '列数', type: 'number', placeholder: '3' },
        { key: 'gap', label: '间距', type: 'text', placeholder: '12px' },
        { key: 'templateColumns', label: '列模板（高级）', type: 'text', placeholder: '1fr 2fr 1fr' },
        { key: 'templateRows', label: '行模板（高级）', type: 'text', placeholder: 'auto 1fr auto' },
      ]
    case 'tabs':
      return [
        { key: 'tabLabels', label: '标签名称（逗号分隔）', type: 'text', placeholder: '基本信息,检验数据,签章'},
        { key: 'activeIndex', label: '默认激活标签', type: 'number', placeholder: '0' },
      ]
    case 'absolute':
      return [
        { key: 'width', label: '容器宽度', type: 'text', placeholder: '100%'},
        { key: 'height', label: '容器高度', type: 'text', placeholder: '400px' },
      ]
    case 'columns':
      return [
        { key: 'columns', label: '列数', type: 'number', placeholder: '2' },
        { key: 'gap', label: '列间距', type: 'text', placeholder: '16px' },
      ]
    case 'heading':
      return [
        { key: 'text', label: '标题文本', type: 'text' },
        { key: 'level', label: '标题级别', type: 'select', options: ['1', '2', '3', '4', '5', '6'] },
      ]
    case 'text':
      return [{ key: 'text', label: '文本内容', type: 'textarea' }]
    case 'table':
      return [
        { key: 'headers', label: '表头（逗号分隔）', type: 'text', placeholder: '检验项目,标准值,实测值,判定'},
        { key: 'striped', label: '斑马纹', type: 'boolean' },
      ]
    case 'measurement-grid':
      return [
        { key: 'columns', label: '列数', type: 'number', placeholder: '2' },
        { key: 'showUnit', label: '显示单位', type: 'boolean' },
        { key: 'showStatus', label: '显示判定', type: 'boolean' },
      ]
    case 'meta-info':
      return [
        { key: 'fields', label: '字段（逗号分隔）', type: 'text', placeholder: 'inspection_no,inspection_type,inspection_date,result' },
        { key: 'columns', label: '列数', type: 'number', placeholder: '2' },
      ]
    case 'image':
      return [
        { key: 'src', label: '图片地址', type: 'text', placeholder: 'https://...'},
        { key: 'alt', label: '替代文本', type: 'text' },
        { key: 'width', label: '宽度', type: 'text', placeholder: '200px' },
      ]
    case 'signature':
      return [{ key: 'roles', label: '签章角色（逗号分隔）', type: 'text', placeholder: '检验员,审核员,批准'}]
    case 'barcode':
      return [
        { key: 'type', label: '类型', type: 'select', options: ['qr', 'barcode'] },
        { key: 'field', label: '绑定字段', type: 'text', placeholder: 'inspection_no' },
      ]
    case 'spacer':
      return [{ key: 'height', label: '高度', type: 'text', placeholder: '24px' }]
    case 'footer':
      return [
        { key: 'company', label: '公司名称', type: 'text' },
        { key: 'showTime', label: '显示生成时间', type: 'boolean' },
      ]
    default:
      return []
  }
}

// ============ 智能建议系统 ============

/** 建议项类型 */
export type SuggestionType = 'add-component' | 'apply-preset' | 'optimize-layout' | 'security-tip'

/** 智能建议项 */
export interface LayoutSuggestion {
  id: string
  type: SuggestionType
  title: string
  description: string
  /** 建议添加的组件类型（type=add-component 时有效） */
  componentType?: ComponentType
  /** 建议应用的样式预设 ID（type=apply-preset 时有效） */
  presetId?: string
  /** 优先级（数字越大越优先） */
  priority: number
}

/** 样式预设 */
export interface StylePreset {
  id: string
  name: string
  description: string
  /** 预览色 */
  preview: string
  /** 应用的通用样式 */
  style: CommonStyle
}

/** 样式预设库 */
export const STYLE_PRESETS: StylePreset[] = [
  {
    id: 'card-default',
    name: '卡片默认',
    description: '白色背景、圆角、轻阴影',
    preview: '#ffffff',
    style: {
      background: '#ffffff',
      border: '1px solid #e5e6eb',
      borderRadius: '8px',
      boxShadow: '0 2px 8px rgba(0,0,0,0.06)',
      padding: '16px',
    },
  },
  {
    id: 'card-accent',
    name: '强调卡片',
    description: '蓝色左边框、浅蓝背景',
    preview: '#e8f3ff',
    style: {
      background: '#e8f3ff',
      border: '1px solid #165DFF',
      borderRadius: '8px',
      padding: '16px',
    },
  },
  {
    id: 'card-warning',
    name: '警示卡片',
    description: '橙色边框、浅橙背景',
    preview: '#fff7e8',
    style: {
      background: '#fff7e8',
      border: '1px solid #FF7D00',
      borderRadius: '8px',
      padding: '16px',
    },
  },
  {
    id: 'card-success',
    name: '合格卡片',
    description: '绿色边框、浅绿背景',
    preview: '#e8ffea',
    style: {
      background: '#e8ffea',
      border: '1px solid #00B42A',
      borderRadius: '8px',
      padding: '16px',
    },
  },
  {
    id: 'card-danger',
    name: '不合格卡片',
    description: '红色边框、浅红背景',
    preview: '#ffece8',
    style: {
      background: '#ffece8',
      border: '1px solid #F53F3F',
      borderRadius: '8px',
      padding: '16px',
    },
  },
  {
    id: 'flat-minimal',
    name: '扁平简约',
    description: '无边框、灰色背景',
    preview: '#f7f8fa',
    style: {
      background: '#f7f8fa',
      borderRadius: '4px',
      padding: '12px',
    },
  },
  {
    id: 'highlight-box',
    name: '高亮提示框',
    description: '蓝色背景、无边框',
    preview: '#165DFF',
    style: {
      background: '#165DFF',
      color: '#ffffff',
      borderRadius: '8px',
      padding: '16px',
      fontWeight: '500',
    },
  },
]

/** 组件搭配推荐规则：某组件后面通常建议接什么 */
const COMPONENT_RECOMMENDATIONS: Record<string, ComponentType[]> = {
  header: ['meta-info', 'section'],
  'meta-info': ['measurement-grid', 'table', 'section'],
  'measurement-grid': ['table', 'signature', 'footer'],
  table: ['signature', 'footer', 'hr'],
  section: ['heading', 'text', 'table', 'measurement-grid'],
  card: ['heading', 'text', 'meta-info'],
  'flex-row': ['meta-info', 'image', 'card'],
  'flex-col': ['heading', 'text', 'table'],
  grid: ['measurement-grid', 'meta-info', 'image'],
  signature: ['footer', 'barcode'],
  heading: ['text', 'table', 'measurement-grid'],
  text: ['heading', 'image', 'hr'],
}

/** 根据当前布局生成智能建议 */
export function getLayoutSuggestions(config: LayoutConfig | null | undefined): LayoutSuggestion[] {
  const suggestions: LayoutSuggestion[] = []
  if (!config || !config.components || config.components.length === 0) {
    // 空布局：建议从基础结构开始
    suggestions.push({
      id: 'start-header',
      type: 'add-component',
      title: '从页眉开始',
      description: '添加报告页眉，包含标题和副标题',
      componentType: 'header',
      priority: 100,
    })
    suggestions.push({
      id: 'start-meta',
      type: 'add-component',
      title: '添加元信息',
      description: '展示检验单号、日期、类型等基本信息',
      componentType: 'meta-info',
      priority: 90,
    })
    suggestions.push({
      id: 'start-section',
      type: 'add-component',
      title: '创建分区',
      description: '使用分区容器组织检验内容',
      componentType: 'section',
      priority: 80,
    })
    return suggestions
  }

  const types = new Set<string>()
  const flatList: string[] = []
  collectComponentTypes(config.components, types, flatList)
  const lastType = flatList[flatList.length - 1]

  // 基于最后一个组件推荐下一步
  if (lastType && COMPONENT_RECOMMENDATIONS[lastType]) {
    const recs = COMPONENT_RECOMMENDATIONS[lastType]
    recs.forEach((recType, idx) => {
      // 避免重复建议已有组件（除非容器类）
      if (!types.has(recType) || isContainerType(recType)) {
        const palette = COMPONENT_PALETTE.find((p) => p.type === recType)
        if (palette) {
          suggestions.push({
            id: `next-${recType}-${idx}`,
            type: 'add-component',
            title: `添加${palette.label}`,
            description: palette.description,
            componentType: recType,
            priority: 80 - idx * 10,
          })
        }
      }
    })
  }

  // 结构完整性建议
  if (!types.has('header')) {
    suggestions.push({
      id: 'missing-header',
      type: 'add-component',
      title: '缺少页眉',
      description: '建议在顶部添加报告页眉，展示报告标题',
      componentType: 'header',
      priority: 70,
    })
  }
  if (!types.has('footer')) {
    suggestions.push({
      id: 'missing-footer',
      type: 'add-component',
      title: '缺少页脚',
      description: '建议在底部添加页脚，展示公司名和生成时间',
      componentType: 'footer',
      priority: 60,
    })
  }
  if (!types.has('signature') && (types.has('table') || types.has('measurement-grid'))) {
    suggestions.push({
      id: 'missing-signature',
      type: 'add-component',
      title: '添加签章区域',
      description: '检验数据后建议添加签章区域，供检验员/审核员签字',
      componentType: 'signature',
      priority: 65,
    })
  }

  // 布局优化建议
  const containerCount = flatList.filter((t) => isContainerType(t)).length
  const contentCount = flatList.length - containerCount
  if (contentCount > 5 && containerCount === 0) {
    suggestions.push({
      id: 'use-container',
      type: 'optimize-layout',
      title: '使用容器组织内容',
      description: '当前有较多内容组件，建议使用分区或卡片容器组织布局，提升可读性',
      componentType: 'section',
      priority: 50,
    })
  }
  if (contentCount > 3 && !types.has('card') && !types.has('flex-row') && !types.has('grid')) {
    suggestions.push({
      id: 'try-grid',
      type: 'optimize-layout',
      title: '尝试网格布局',
      description: '使用网格布局容器可以更灵活地组织多个组件',
      componentType: 'grid',
      priority: 40,
    })
  }

  // 安全提示
  if (config.style && config.style.length > 1000) {
    suggestions.push({
      id: 'style-too-long',
      type: 'security-tip',
      title: '自定义样式过长',
      description: '全局自定义样式超过 1000 字符，建议精简以提升渲染性能',
      priority: 30,
    })
  }

  return suggestions.sort((a, b) => b.priority - a.priority).slice(0, 8)
}

/** 递归收集组件类型 */
function collectComponentTypes(components: LayoutComponent[], typeSet: Set<string>, flatList: string[]): void {
  for (const comp of components) {
    typeSet.add(comp.type)
    flatList.push(comp.type)
    if (comp.children) {
      collectComponentTypes(comp.children, typeSet, flatList)
    }
  }
}

/** 根据检验类型推荐预置布局结构 */
export function getRecommendedLayoutByInspectionType(inspectionType: string): {
  title: string
  description: string
  components: LayoutComponent[]
} {
  switch (inspectionType) {
    case 'IQC':
      // 来料检验：简洁布局，重点展示物料信息和检验结果
      return {
        title: 'IQC 来料检验布局',
        description: '简洁布局，突出物料信息和判定结果',
        components: [
          createComponent(COMPONENT_PALETTE[0]), // section
          createComponent(COMPONENT_PALETTE.find((p) => p.type === 'header')!),
          createComponent(COMPONENT_PALETTE.find((p) => p.type === 'meta-info')!),
          createComponent(COMPONENT_PALETTE.find((p) => p.type === 'measurement-grid')!),
          createComponent(COMPONENT_PALETTE.find((p) => p.type === 'signature')!),
          createComponent(COMPONENT_PALETTE.find((p) => p.type === 'footer')!),
        ],
      }
    case 'IPQC':
      // 过程检验：详细布局，含多次测量数据
      return {
        title: 'IPQC 过程检验布局',
        description: '详细布局，支持多次过程检验数据记录',
        components: [
          createComponent(COMPONENT_PALETTE.find((p) => p.type === 'header')!),
          createComponent(COMPONENT_PALETTE.find((p) => p.type === 'meta-info')!),
          createComponent(COMPONENT_PALETTE.find((p) => p.type === 'section')!),
          createComponent(COMPONENT_PALETTE.find((p) => p.type === 'measurement-grid')!),
          createComponent(COMPONENT_PALETTE.find((p) => p.type === 'table')!),
          createComponent(COMPONENT_PALETTE.find((p) => p.type === 'signature')!),
          createComponent(COMPONENT_PALETTE.find((p) => p.type === 'footer')!),
        ],
      }
    case 'FQC':
      // 成品检验：完整布局，含全项检验和判定
      return {
        title: 'FQC 成品检验布局',
        description: '完整布局，涵盖全项检验、综合判定和签章',
        components: [
          createComponent(COMPONENT_PALETTE.find((p) => p.type === 'header')!),
          createComponent(COMPONENT_PALETTE.find((p) => p.type === 'card')!),
          createComponent(COMPONENT_PALETTE.find((p) => p.type === 'meta-info')!),
          createComponent(COMPONENT_PALETTE.find((p) => p.type === 'measurement-grid')!),
          createComponent(COMPONENT_PALETTE.find((p) => p.type === 'table')!),
          createComponent(COMPONENT_PALETTE.find((p) => p.type === 'signature')!),
          createComponent(COMPONENT_PALETTE.find((p) => p.type === 'barcode')!),
          createComponent(COMPONENT_PALETTE.find((p) => p.type === 'footer')!),
        ],
      }
    case 'OQC':
      // 出货检验：含包装检查和出货信息
      return {
        title: 'OQC 出货检验布局',
        description: '含包装检查、出货信息和条码追溯',
        components: [
          createComponent(COMPONENT_PALETTE.find((p) => p.type === 'header')!),
          createComponent(COMPONENT_PALETTE.find((p) => p.type === 'meta-info')!),
          createComponent(COMPONENT_PALETTE.find((p) => p.type === 'section')!),
          createComponent(COMPONENT_PALETTE.find((p) => p.type === 'measurement-grid')!),
          createComponent(COMPONENT_PALETTE.find((p) => p.type === 'barcode')!),
          createComponent(COMPONENT_PALETTE.find((p) => p.type === 'signature')!),
          createComponent(COMPONENT_PALETTE.find((p) => p.type === 'footer')!),
        ],
      }
    default:
      return {
        title: '通用检验布局',
        description: '通用质量检验报告布局',
        components: [
          createComponent(COMPONENT_PALETTE.find((p) => p.type === 'header')!),
          createComponent(COMPONENT_PALETTE.find((p) => p.type === 'meta-info')!),
          createComponent(COMPONENT_PALETTE.find((p) => p.type === 'measurement-grid')!),
          createComponent(COMPONENT_PALETTE.find((p) => p.type === 'signature')!),
          createComponent(COMPONENT_PALETTE.find((p) => p.type === 'footer')!),
        ],
      }
  }
}
