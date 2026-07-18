/**
 * core/serialize.ts
 *
 * 序列化：JSON ↔ HTML 双向。
 * 参考 WordPress Gutenberg 区块注释方案：HTML 注释保留结构信息，普通渲染不丢失。
 *
 * 安全设计（沿用主项目 layoutRenderer.ts）：
 * - 动态文本 escapeHtml
 * - URL 白名单
 * - CSS 净化
 * - 节点类型白名单
 */

import type { EditorDocument, VisualNode, SerializedDocument } from './types'

const VERSION = '1.0'

// ============ 安全工具 ============
export function escapeHtml(text: unknown): string {
  const s = text == null ? '' : String(text)
  return s
    .replace(/&/g, '&amp;')
    .replace(/</g, '&lt;')
    .replace(/>/g, '&gt;')
    .replace(/"/g, '&quot;')
    .replace(/'/g, '&#39;')
}

export function isSafeUrl(url: string): boolean {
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

export function sanitizeStyle(style: string): string {
  if (!style) return ''
  return style
    ?.replace(/javascript:/gi, '')
    .replace(/expression\s*\(/gi, '')
    .replace(/@import/gi, '')
    .replace(/behavior\s*:/gi, '')
}

export function sanitizeClassName(cls: string): string {
  if (!cls) return ''
  return cls.replace(/[^a-zA-Z0-9_\s-]/g, '')
}

// ============ JSON 序列化 ============
export function toJSON(doc: EditorDocument): string {
  const serialized: SerializedDocument = {
    version: VERSION,
    type: doc.type,
    document: doc,
  }
  return JSON.stringify(serialized, null, 2)
}

export function fromJSON(json: string): EditorDocument {
  const parsed = JSON.parse(json) as SerializedDocument
  return parsed.document
}

// ============ HTML 序列化（参考 Gutenberg 注释方案） ============

/** 节点类型 → HTML 标签映射 */
const NODE_TAG: Record<string, string> = {
  doc: 'div',
  paragraph: 'p',
  heading: 'h2',
  list: 'ul',
  listItem: 'li',
  quote: 'blockquote',
  image: 'img',
  table: 'table',
  tableRow: 'tr',
  tableCell: 'td',
  divider: 'hr',
  spacer: 'div',
  templateVar: 'span',
  codeBlock: 'pre',
  callout: 'div',
  badge: 'span',
  pageBreak: 'div',
  link: 'a',
  imageGallery: 'div',
  // 画布
  canvas: 'div',
  rect: 'div',
  ellipse: 'div',
  text: 'div',
  line: 'div',
  arrow: 'div',
  stickyNote: 'div',
  // 流程图
  flowGraph: 'div',
  flowNode: 'div',
  edge: 'div',
  // 表单
  form: 'form',
  field: 'div',
  formItem: 'div',
  button: 'button',
  formDivider: 'div',
  rating: 'div',
  slider: 'div',
  dateRange: 'div',
  // 通用
  group: 'div',
  root: 'div',
}

export function toHTML(doc: EditorDocument): string {
  const root = doc.nodes[doc.rootId]
  if (!root) return ''
  return renderNode(root, doc)
}

function renderNode(node: VisualNode, doc: EditorDocument): string {
  const tag = NODE_TAG[node.type] || 'div'
  const children = node.children
    .map((cid) => doc.nodes[cid])
    .filter(Boolean)
    .sort((a, b) => (a.index < b.index ? -1 : 1))
    .map((child) => renderNode(child, doc))
    .join('')

  // 节点类型注释（参考 Gutenberg）
  const openComment = `<!-- ve:${node.type} ${JSON.stringify({
    id: node.id,
    props: node.props,
    ...(node.position ? { position: node.position } : {}),
    ...(node.size ? { size: node.size } : {}),
    ...(node.source ? { source: node.source, target: node.target } : {}),
  })} -->`
  const closeComment = `<!-- /ve:${node.type} -->`

  // 根据类型渲染内容
  let content = ''
  switch (node.type) {
    case 'paragraph':
    case 'heading':
    case 'quote':
      content = escapeHtml(node.props.text || '')
      break
    case 'listItem':
      content = escapeHtml(node.props.text || '') + children
      break
    case 'image': {
      const src = isSafeUrl(node.props.src || '') ? node.props.src : ''
      const alt = escapeHtml(node.props.alt || '')
      return `${openComment}<img src="${src}" alt="${alt}" style="${sanitizeStyle(
        node.props.style || '',
      )}" />${closeComment}`
    }
    case 'text':
      return `${openComment}<div style="${getPositionStyle(node)}${sanitizeStyle(
        node.props.style || '',
      )}">${escapeHtml(node.props.text || '')}</div>${closeComment}`
    case 'rect':
    case 'ellipse':
    case 'line':
    case 'arrow':
    case 'stickyNote':
      return `${openComment}<div style="${getPositionStyle(node)}${getShapeStyle(
        node,
      )}">${node.type === 'stickyNote' ? escapeHtml(node.props.text || '') : ''}</div>${closeComment}`
    case 'divider':
      return `${openComment}<hr />${closeComment}`
    case 'field':
      return `${openComment}<div class="ve-field"><label>${escapeHtml(
        node.props.label || '',
      )}</label><input type="${escapeHtml(node.props.inputType || 'text')}" placeholder="${escapeHtml(
        node.props.placeholder || '',
      )}" /></div>${closeComment}`
    case 'templateVar': {
      // 关键：模板变量输出为 Go template 语法 {{.Field}}
      const field = node.props.field || 'FieldName'
      const prefix = escapeHtml(node.props.prefix || '')
      const suffix = escapeHtml(node.props.suffix || '')
      const varExpr = `{{.${field}}}`
      return `${openComment}<span class="ve-template-var">${prefix}${varExpr}${suffix}</span>${closeComment}`
    }
    case 'codeBlock':
      return `${openComment}<pre><code class="language-${escapeHtml(
        node.props.language || 'text',
      )}">${escapeHtml(node.props.code || '')}</code></pre>${closeComment}`
    case 'callout': {
      const variant = escapeHtml(node.props.variant || 'info')
      const icon = escapeHtml(node.props.icon || '💡')
      const text = escapeHtml(node.props.text || '')
      return `${openComment}<div class="ve-callout ve-callout-${variant}"><span class="ve-callout-icon">${icon}</span><span>${text}</span></div>${closeComment}`
    }
    case 'badge': {
      const variant = escapeHtml(node.props.variant || 'default')
      const text = escapeHtml(node.props.text || '')
      return `${openComment}<span class="ve-badge ve-badge-${variant}">${text}</span>${closeComment}`
    }
    case 'pageBreak':
      return `${openComment}<div class="ve-page-break" style="page-break-after: always;"></div>${closeComment}`
    case 'link': {
      const href = isSafeUrl(node.props.href || '') ? node.props.href : '#'
      const target = node.props.newTab ? ' target="_blank"' : ''
      const text = escapeHtml(node.props.text || '')
      return `${openComment}<a href="${escapeHtml(href)}"${target}>${text}</a>${closeComment}`
    }
    case 'imageGallery': {
      let imgs = ''
      try {
        const list = JSON.parse(node.props.images || '[]')
        if (Array.isArray(list)) {
          imgs = list
            ?.map((img: { src: string; alt?: string }) => {
              const src = isSafeUrl(img.src || '') ? img.src : ''
              const alt = escapeHtml(img.alt || '')
              return `<img src="${src}" alt="${alt}" />`
            })
            .join('')
        }
      } catch {
        /* 忽略 JSON 解析失败 */
      }
      return `${openComment}<div class="ve-image-gallery" style="display:grid;gap:8px;">${imgs}</div>${closeComment}`
    }
    case 'button': {
      const btnType = escapeHtml(node.props.btnType || 'primary')
      const text = escapeHtml(node.props.text || '')
      const action = node.props.action === 'submit' ? ' type="submit"' : node.props.action === 'reset' ? ' type="reset"' : ''
      return `${openComment}<button class="ve-btn ve-btn-${btnType}"${action}>${text}</button>${closeComment}`
    }
    case 'formDivider': {
      const text = escapeHtml(node.props.text || '')
      return text
        ? `${openComment}<div class="ve-form-divider"><span>${text}</span></div>${closeComment}`
        : `${openComment}<hr class="ve-form-divider" />${closeComment}`
    }
    case 'rating':
      return `${openComment}<div class="ve-field"><label>${escapeHtml(
        node.props.label || '',
      )}</label><div class="ve-rating" data-max="${escapeHtml(String(node.props.max || 5))}">★★★★★</div></div>${closeComment}`
    case 'slider':
      return `${openComment}<div class="ve-field"><label>${escapeHtml(
        node.props.label || '',
      )}</label><input type="range" min="${escapeHtml(String(node.props.min || 0))}" max="${escapeHtml(
        String(node.props.max || 100),
      )}" step="${escapeHtml(String(node.props.step || 1))}" /></div>${closeComment}`
    case 'dateRange':
      return `${openComment}<div class="ve-field"><label>${escapeHtml(
        node.props.label || '',
      )}</label><input type="date" /> ~ <input type="date" /></div>${closeComment}`
    default:
      content = children
  }

  const styleAttr = node.props.style
    ? ` style="${sanitizeStyle(node.props.style)}"`
    : ''
  return `${openComment}<${tag}${styleAttr}>${content}</${tag}>${closeComment}`
}

function getPositionStyle(node: VisualNode): string {
  if (!node.position) return ''
  const pos = `position:absolute;left:${node.position.x}px;top:${node.position.y}px;`
  const size = node.size
    ? `width:${node.size!.width}px;height:${node.size!.height}px;`
    : ''
  return pos + size
}

function getShapeStyle(node: VisualNode): string {
  const props = node.props
  const bg = props.fill || 'transparent'
  const border = props.stroke
    ? `border:${props.strokeWidth || 1}px solid ${props.stroke};`
    : ''
  const radius = node.type === 'ellipse' ? 'border-radius:50%;' : ''
  return `background:${bg};${border}${radius}`
}

// ============ HTML 解析（基于 Gutenberg 注释方案） ============
/**
 * 解析策略：
 *  1. 用 DOMParser 解析 HTML
 *  2. 优先用 HTML 注释 `<!-- ve:TYPE {...} -->` 重建节点
 *  3. 找不到注释时按标签语义降级推断
 *  4. 文本节点中若含 {{.Field}} 占位符，拆分为 prefix + templateVar + suffix
 */
function fractional(i: number): string {
  return 'a' + i.toString(36).padStart(4, '0')
}

function newId(prefix: string, i: number): string {
  return `${prefix}-${Date.now().toString(36)}-${i}`
}

function makeRoot(doc: EditorDocument, title: string): string {
  const rootId = 'root-' + Date.now().toString(36)
  doc.rootId = rootId
  doc.nodes[rootId] = {
    id: rootId,
    type: 'doc',
    parentId: null,
    index: 'a0',
    props: {},
    children: [],
  }
  doc.meta = doc.meta || { title, background: '#ffffff', zoom: 1, scrollX: 0, scrollY: 0 }
  if (title) doc.meta.title = title
  return rootId
}

function tryParseJsonSafe<T = any>(s: string | null | undefined, fallback: T): T {
  if (!s) return fallback
  try {
    return JSON.parse(s) as T
  } catch {
    return fallback
  }
}

/**
 * 从已构建的根节点中扫描并处理 {{.Field}} / {{path|default}} / {{path|format}} 占位符。
 * 拆分段落文本为 prefix + templateVar + suffix 三段。
 * 返回被替换/拆分的节点数量。
 *
 * 支持的格式表达式：
 * - {{.Field}} - 基础变量
 * - {{.Field|default:xxx}} - 默认值
 * - {{.Field|format:currency}} - 货币格式化
 * - {{.Field|format:date}} - 日期格式化
 * - {{.Nested.Field}} - 嵌套对象访问
 * - {{range .Items}}{{.Field}}{{end}} - 循环遍历
 */
function splitTemplateVarsInDoc(doc: EditorDocument): number {
  let replaced = 0
  const TEMPLATE_VAR_RE = /\{\{\s*([\w.\-|]+)\s*\}\}/g
  const FORMAT_RE = /format:(\w+)/
  const DEFAULT_RE = /default:(.+)/

  Object.values(doc.nodes).forEach((node) => {
    if (!node) return
    if (!['paragraph', 'heading', 'quote', 'listItem', 'tableCell', 'callout', 'badge', 'text'].includes(node.type)) return
    const text = String(node.props.text ?? '')
    if (!text || !TEMPLATE_VAR_RE.test(text)) return

    TEMPLATE_VAR_RE.lastIndex = 0
    const parentId = node.parentId
    if (!parentId) return
    const parent = doc.nodes[parentId]
    if (!parent) return

    const insertIndex = parent.children.indexOf(node.id)
    const originalId = node.id
    const childrenToInsert: string[] = []
    let cursor = 0
    let m: RegExpExecArray | null
    let counter = 0
    while ((m = TEMPLATE_VAR_RE.exec(text)) !== null) {
      const [whole, expr] = m
      const start = m.index
      const end = start + whole.length
      if (start > cursor) {
        const pid = newId('n', counter++)
        doc.nodes[pid] = {
          id: pid,
          type: node.type,
          parentId,
          index: fractional(insertIndex >= 0 ? insertIndex : 0) + '-' + counter,
          props: { ...node.props, text: text.slice(cursor, start) },
          children: [],
        }
        childrenToInsert.push(pid)
      }
      const parts = expr.split('|')
      const path = parts[0].trim()
      let format = 'raw'
      let defaultValue = ''
      for (let i = 1; i < parts.length; i++) {
        const opt = parts[i].trim()
        const formatMatch = opt.match(FORMAT_RE)
        const defaultMatch = opt.match(DEFAULT_RE)
        if (formatMatch) format = formatMatch[1]
        if (defaultMatch) defaultValue = defaultMatch[1]
      }

      const vid = newId('v', counter++)
      doc.nodes[vid] = {
        id: vid,
        type: 'templateVar',
        parentId,
        index: fractional(insertIndex >= 0 ? insertIndex : 0) + '-' + counter,
        props: {
          field: path,
          format,
          prefix: '',
          suffix: '',
          default: defaultValue,
        },
        children: [],
      }
      childrenToInsert.push(vid)
      cursor = end
      replaced++
    }
    if (cursor < text.length) {
      const pid = newId('n', counter++)
      doc.nodes[pid] = {
        id: pid,
        type: node.type,
        parentId,
        index: fractional(insertIndex >= 0 ? insertIndex : 0) + '-' + counter,
        props: { ...node.props, text: text.slice(cursor) },
        children: [],
      }
      childrenToInsert.push(pid)
    }

    if (childrenToInsert.length > 0) {
      const spliceAt = insertIndex >= 0 ? insertIndex : parent.children.length
      parent.children.splice(spliceAt, 1, ...childrenToInsert)
      delete doc.nodes[originalId]
    }
  })

  return replaced
}

function buildNodeFromComment(
  type: string,
  payload: Record<string, any>,
  id: string,
  parentId: string,
  index: string,
): VisualNode {
  return {
    id,
    type,
    parentId,
    index,
    props: payload.props || {},
    children: [],
    ...(payload.position ? { position: payload.position } : {}),
    ...(payload.size ? { size: payload.size } : {}),
    ...(payload.source || payload.target ? { source: payload.source, target: payload.target } : {}),
  }
}

function inferNodeFromElement(el: HTMLElement, id: string, parentId: string, index: string): VisualNode {
  const tag = el.tagName.toLowerCase()
  const text = el.textContent || ''
  const style = el.getAttribute('style') || ''
  const cls = el.getAttribute('class') || ''
  const props: Record<string, any> = {}

  if (style) props.style = sanitizeStyle(style)

  let type = 'paragraph'
  switch (tag) {
    case 'h1': case 'h2': case 'h3': case 'h4': case 'h5': case 'h6':
      type = 'heading'
      props.text = text
      props.level = parseInt(tag[1], 10)
      if (el.getAttribute('align')) props.align = el.getAttribute('align')
      break
    case 'p':
      type = 'paragraph'
      props.text = text
      if (el.getAttribute('align')) props.align = el.getAttribute('align')
      break
    case 'ul':
    case 'ol':
      type = 'list'
      props.ordered = tag === 'ol'
      break
    case 'li':
      type = 'listItem'
      props.text = text
      break
    case 'blockquote':
      type = 'quote'
      props.text = text
      break
    case 'hr':
      type = 'divider'
      break
    case 'img':
      type = 'image'
      props.src = isSafeUrl(el.getAttribute('src') || '') ? el.getAttribute('src') : ''
      props.alt = el.getAttribute('alt') || ''
      break
    case 'pre':
      type = 'codeBlock'
      props.code = text
      props.language = 'text'
      break
    case 'code':
      type = 'codeBlock'
      props.code = text
      props.language = 'text'
      break
    case 'a':
      type = 'link'
      props.text = text
      props.href = isSafeUrl(el.getAttribute('href') || '') ? el.getAttribute('href') : '#'
      props.newTab = el.getAttribute('target') === '_blank'
      break
    case 'table':
      type = 'table'
      props.bordered = true
      props.width = el.getAttribute('width') || '100%'
      break
    case 'thead':
      type = 'group'
      break
    case 'tbody':
      type = 'group'
      break
    case 'tr':
      type = 'tableRow'
      break
    case 'th':
    case 'td':
      type = 'tableCell'
      props.text = text
      props.colSpan = el.getAttribute('colspan') ? parseInt(el.getAttribute('colspan')!, 10) : 1
      props.rowSpan = el.getAttribute('rowspan') ? parseInt(el.getAttribute('rowspan')!, 10) : 1
      props.align = el.getAttribute('align') || 'left'
      break
    case 'span': {
      if (cls.includes('ve-template-var')) {
        type = 'templateVar'
        const m = text.match(/\{\{\s*\.?([\w.]+)\s*\}\}/)
        props.field = m?.[1] || 'FieldName'
      } else if (cls.includes('ve-badge')) {
        type = 'badge'
        props.text = text
        props.variant = cls.match(/ve-badge-(\w+)/)?.[1] || 'default'
      } else {
        type = 'text'
        props.text = text
      }
      break
    }
    case 'div': {
      if (cls.includes('ve-callout')) {
        type = 'callout'
        props.text = text
        props.variant = cls.match(/ve-callout-(\w+)/)?.[1] || 'info'
      } else if (cls.includes('ve-page-break')) {
        type = 'pageBreak'
      } else if (cls.includes('ve-image-gallery')) {
        type = 'imageGallery'
        props.images = '[]'
        props.columns = 3
      } else if (cls.includes('ve-spacer')) {
        type = 'spacer'
      } else {
        type = 'group'
        props.text = text || undefined
      }
      break
    }
    case 'strong': case 'b':
      type = 'text'
      props.text = text
      props.style = (props.style || '') + 'font-weight:bold;'
      break
    case 'em':
    case 'i':
      type = 'text'
      props.text = text
      props.style = (props.style || '') + 'font-style:italic;'
      break
    case 'br':
      type = 'spacer'
      break
    case 'caption':
      type = 'text'
      props.text = text
      props.style = (props.style || '') + 'text-align:center;font-weight:bold;'
      break
    case 'colgroup':
    case 'col':
      type = 'group'
      break
    default:
      type = 'paragraph'
      props.text = text
  }
  return { id, type, parentId, index, props, children: [] }
}

export function fromHTML(html: string): EditorDocument | null {
  if (!html || typeof DOMParser === 'undefined') return null
  const parser = new DOMParser()
  const dom = parser.parseFromString(html, 'text/html')
  const doc: EditorDocument = {
    id: 'doc-' + Date.now().toString(36),
    type: 'document',
    nodes: {},
    rootId: '',
    meta: { title: '导入的文档', background: '#ffffff', zoom: 1, scrollX: 0, scrollY: 0 },
  }
  const rootId = makeRoot(doc, '导入的文档')

  // 第一遍：尝试从 <!-- ve:type {...} --> 注释重建
  const usedIds = new Set<string>()
  const allNodes: Array<{ node: VisualNode; parentId: string }> = []

  // 解析 body 的子元素（按 DOM 顺序递归扫描注释）
  function walk(element: Element, parentId: string) {
    let idx = 0
    // 先按子节点序列扫描，每个子节点可能是注释或元素
    Array.from(element.childNodes).forEach((child) => {
      if (child.nodeType === 8) {
        // Comment 节点
        const commentText = child.textContent || ''
        const openMatch = commentText.match(/^ve:([\w-]+)\s+([\s\S]*)$/)
        const closeMatch = commentText.match(/^\/ve:([\w-]+)$/)
        if (openMatch) {
          const type = openMatch[1]
          const payload = tryParseJsonSafe<Record<string, any>>(openMatch[2].trim(), {})
          const id = payload.id || newId('n', idx)
          if (!usedIds.has(id)) {
            const node = buildNodeFromComment(type, payload, id, parentId, fractional(idx))
            doc.nodes[id] = node
            allNodes.push({ node, parentId })
            usedIds.add(id)
            idx++
          }
        } else if (closeMatch) {
          // 结束注释，无需处理
        }
        return
      }
      if (child.nodeType !== 1) return // 跳过空白文本
      const el = child as HTMLElement
      // 元素可能带 ve: 注释包装（之前 toHTML 输出的结构）
      // 检查是否首个子节点为注释
      const firstChild = el.childNodes[0]
      if (firstChild && firstChild.nodeType === 8) {
        const openMatch = (firstChild.textContent || '').match(/^ve:([\w-]+)\s+([\s\S]*)$/)
        if (openMatch) {
          const type = openMatch[1]
          const payload = tryParseJsonSafe<Record<string, any>>(openMatch[2].trim(), {})
          const id = payload.id || newId('n', idx)
          if (!usedIds.has(id)) {
            const node = buildNodeFromComment(type, payload, id, parentId, fractional(idx))
            doc.nodes[id] = node
            doc.nodes[parentId].children.push(id)
            usedIds.add(id)
            idx++
          }
          return
        }
      }
      // 推断模式
      const id = newId('n', idx)
      const node = inferNodeFromElement(el, id, parentId, fractional(idx))
      doc.nodes[id] = node
      doc.nodes[parentId].children.push(id)
      usedIds.add(id)
      idx++
      // 递归处理子元素（容器节点）
      if (el.children.length > 0) {
        walk(el, id)
      }
    })
  }

  walk(dom.body, rootId)

  if (Object.keys(doc.nodes).length <= 1) {
    return null
  }
  return doc
}

// ============ 模板专用 HTML 生成 ============

/**
 * 生成适合模板系统的干净 HTML（去除 ve 注释）。
 * 用于与主项目报告模板系统集成：可视化编辑器 → HTML → 保存为模板。
 *
 * 模板变量节点（templateVar）会输出为 Go template 语法 {{.Field}}。
 */
export function toTemplateHTML(doc: EditorDocument): string {
  const raw = toHTML(doc)
  // 去除 ve 注释：<!-- ve:xxx {...} --> 和 <!-- /ve:xxx -->
  return raw
    ?.replace(/<!-- ve:[\s\S]*?-->/g, '')
    .replace(/<!-- \/ve:[\s\S]*?-->/g, '')
    .trim()
}

/**
 * 从现有 HTML 模板创建文档（用于编辑已有模板）。
 * 解析 HTML 中的 {{.Field}} 为 templateVar 节点。
 */
export function fromTemplateHTML(html: string, title = '导入的模板'): EditorDocument | null {
  if (typeof DOMParser === 'undefined') return null
  // 1. 优先尝试 fromHTML（带 ve: 注释的完整结构）
  const fromAnnotated = fromHTML(html)
  if (fromAnnotated) {
    fromAnnotated.meta = { ...fromAnnotated.meta, title }
    fromAnnotated.type = 'document'
    // 2. 拆分文本中的 {{.Field}} → templateVar
    splitTemplateVarsInDoc(fromAnnotated)
    return fromAnnotated
  }

  // 3. 兜底：纯 HTML 解析（无注释），重建节点
  const parser = new DOMParser()
  const dom = parser.parseFromString(html, 'text/html')
  const doc: EditorDocument = {
    id: 'doc-' + Date.now().toString(36),
    type: 'document',
    nodes: {},
    rootId: '',
    meta: { title, background: '#ffffff', zoom: 1, scrollX: 0, scrollY: 0 },
  }
  const rootId = makeRoot(doc, title)

  let sortIdx = 0
  function frac(i: number): string {
    return 'a' + i.toString(36).padStart(4, '0')
  }

  // 遍历 body 子元素（递归）
  function walk(parent: Element, parentId: string) {
    Array.from(parent.childNodes).forEach((node) => {
      if (node.nodeType === 3) {
        // 文本节点
        const text = node.textContent?.trim()
        if (!text) return
        const id = newId('n', sortIdx)
        doc.nodes[id] = {
          id, type: 'paragraph', parentId, index: frac(sortIdx),
          props: { text, align: 'left' }, children: [],
        }
        doc.nodes[parentId].children.push(id)
        sortIdx++
      } else if (node.nodeType === 1) {
        const el = node as HTMLElement
        const id = newId('n', sortIdx)
        const inferred = inferNodeFromElement(el, id, parentId, frac(sortIdx))
        doc.nodes[id] = inferred
        doc.nodes[parentId].children.push(id)
        sortIdx++
        // 递归
        if (el.children.length > 0) walk(el, id)
      }
    })
  }
  walk(dom.body, rootId)

  // 拆分文本中的 {{.Field}} → templateVar
  splitTemplateVarsInDoc(doc)
  return doc
}

// ============ 完整 HTML 文档导出 ============

/**
 * 生成可独立打开的完整 HTML 文档（含样式与打印支持）。
 * 用于"导出 HTML"和"打印"功能。
 */
export function toStandaloneHTML(doc: EditorDocument): string {
  const body = toHTML(doc)
  const title = escapeHtml(doc.meta.title || '可视化编辑器导出')
  const editorType = escapeHtml(doc.type)
  const baseStyle = `
    * { box-sizing: border-box; }
    body {
      margin: 0;
      padding: 24px;
      font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', 'PingFang SC', 'Microsoft YaHei', sans-serif;
      color: #1f2329;
      background: #fff;
      line-height: 1.6;
    }
    .ve-export-header {
      display: flex;
      justify-content: space-between;
      align-items: center;
      padding-bottom: 12px;
      margin-bottom: 16px;
      border-bottom: 1px solid #e4e7ed;
    }
    .ve-export-title { font-size: 18px; font-weight: 600; }
    .ve-export-meta { font-size: 12px; color: #909399; }
    .ve-canvas-root, .ve-flow-root, .ve-mindmap-root, .ve-architecture-root {
      position: relative;
      min-height: 400px;
    }
    /* 画布类编辑器需要相对定位容器 */
    [data-ve-root="canvas"], [data-ve-root="flow"], [data-ve-root="mindmap"], [data-ve-root="architecture"] {
      position: relative;
      min-height: 600px;
      background: #fafafa;
      border: 1px dashed #e4e7ed;
    }
    /* 表单导出样式 */
    .ve-field { margin-bottom: 12px; }
    .ve-field label { display: block; margin-bottom: 4px; font-size: 13px; color: #606266; }
    .ve-field input, .ve-field textarea, .ve-field select {
      width: 100%;
      padding: 6px 10px;
      border: 1px solid #dcdfe6;
      border-radius: 4px;
      font-size: 13px;
    }
    @media print {
      body { padding: 0; }
      .ve-export-header { display: none; }
      [data-ve-root] { border: none; background: transparent; }
      .ve-no-print { display: none !important; }
      @page { margin: 12mm; }
    }
  `
  return `<!DOCTYPE html>
<html lang="zh-CN">
<head>
  <meta charset="UTF-8" />
  <meta name="viewport" content="width=device-width, initial-scale=1.0" />
  <meta name="generator" content="visual-editor-prototype" />
  <title>${title}</title>
  <style>${baseStyle}</style>
</head>
<body>
  <div class="ve-export-header">
    <div class="ve-export-title">${title}</div>
    <div class="ve-export-meta">${editorType} · ${new Date().toLocaleString('zh-CN')}</div>
  </div>
  <div data-ve-root="${editorType}">${body}</div>
</body>
</html>`
}

/** 触发浏览器打印当前文档 */
export function printDocument(doc: EditorDocument): void {
  const html = toStandaloneHTML(doc)
  const iframe = document.createElement('iframe')
  iframe.style.position = 'fixed'
  iframe.style.right = '0'
  iframe.style.bottom = '0'
  iframe.style.width = '0'
  iframe.style.height = '0'
  iframe.style.border = '0'
  document.body.appendChild(iframe)
  const docWrite = iframe.contentWindow?.document
  if (!docWrite) {
    document.body.removeChild(iframe)
    return
  }
  docWrite.open()
  docWrite.write(html)
  docWrite.close()
  // 等待 iframe 内容渲染后打印
  iframe.onload = () => {
    try {
      iframe.contentWindow?.focus()
      iframe.contentWindow?.print()
    } finally {
      // 延迟移除，避免某些浏览器打印对话框未完成
      setTimeout(() => {
        if (iframe.parentNode) document.body.removeChild(iframe)
      }, 1000)
    }
  }
}

/** 下载 HTML 文件 */
export function downloadHTML(doc: EditorDocument): void {
  const html = toStandaloneHTML(doc)
  const blob = new Blob([html], { type: 'text/html;charset=utf-8' })
  const url = URL.createObjectURL(blob)
  const a = document.createElement('a')
  a.href = url
  a.download = `${doc.meta.title || 'document'}.html`
  a.click()
  URL.revokeObjectURL(url)
}
