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
import { registry } from './registry'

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
    .replace(/javascript:/gi, '')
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
  // 画布
  canvas: 'div',
  rect: 'div',
  ellipse: 'div',
  text: 'div',
  // 流程图
  flowGraph: 'div',
  flowNode: 'div',
  edge: 'div',
  // 表单
  form: 'form',
  field: 'div',
  formItem: 'div',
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
  const schema = registry.getSchema(node.type)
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
    case 'image':
      const src = isSafeUrl(node.props.src || '') ? node.props.src : ''
      const alt = escapeHtml(node.props.alt || '')
      return `${openComment}<img src="${src}" alt="${alt}" style="${sanitizeStyle(
        node.props.style || '',
      )}" />${closeComment}`
    case 'text':
      return `${openComment}<div style="${getPositionStyle(node)}${sanitizeStyle(
        node.props.style || '',
      )}">${escapeHtml(node.props.text || '')}</div>${closeComment}`
    case 'rect':
    case 'ellipse':
      return `${openComment}<div style="${getPositionStyle(node)}${getShapeStyle(
        node,
      )}"></div>${closeComment}`
    case 'divider':
      return `${openComment}<hr />${closeComment}`
    case 'field':
      return `${openComment}<div class="ve-field"><label>${escapeHtml(
        node.props.label || '',
      )}</label><input type="${escapeHtml(node.props.inputType || 'text')}" placeholder="${escapeHtml(
        node.props.placeholder || '',
      )}" /></div>${closeComment}`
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

// ============ HTML 解析（简化版） ============
export function fromHTML(html: string): EditorDocument | null {
  // 简化实现：用 DOMParser 解析注释
  if (typeof DOMParser === 'undefined') return null
  const parser = new DOMParser()
  const dom = parser.parseFromString(html, 'text/html')
  // TODO: 完整解析注释重建节点树
  // 此处仅作占位，实际使用以 JSON 为主
  return null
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
