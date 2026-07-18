/**
 * core/templates.ts
 *
 * 模板引擎：
 *   - 模板类型定义
 *   - 模板注册/检索
 *   - 变量填充 (applyVariables / substituteVariables)
 *
 * 用法：
 *   // 在 presetTemplates.ts 里：
 *   templateRegistry.register(myTemplate)
 *
 *   // 在 UI 层：
 *   const doc = templateRegistry.get('pdf-business-review').document
 *   store.loadDocument(JSON.parse(JSON.stringify(doc)))
 *   // 同时准备 templateVariables = { company: '示例', ... }
 */

import type { EditorDocument, VisualNode } from './types'
import { store } from './store'

// ============ 类型定义 ============

export type TemplateCategory =
  | 'pdf-report' // PDF 报告
  | 'word-document' // Word 文档
  | 'spreadsheet' // 电子表格（基于 table/metrics 节点构建）
  | 'web3' // Web 3.0 网页（现代响应式）
  | 'web4' // Web 4.0 / AI 产品页（含卡片、交互式排版）

export interface TemplateMeta {
  id: string
  title: string
  description: string
  category: TemplateCategory
  icon?: string // emoji 或 图标名
  tags: string[]
  /** 推荐主题 id（themeId）*/
  themeId?: string
  /** 模板所需变量（给用户在"变量面板"填写） */
  variables?: TemplateVariableDef[]
}

export interface TemplateVariableDef {
  key: string
  label?: string
  type?: 'string' | 'number' | 'date'
  default?: string | number
}

export interface Template {
  meta: TemplateMeta
  /** 初次加载时给变量赋的默认值（可为空对象） */
  initialValues: Record<string, any>
  /** 文档节点树 —— 结构与 EditorDocument 一致 */
  document: EditorDocument
}

// ============ 模板注册表 ============

class TemplateRegistry {
  private map = new Map<string, Template>()

  register(tpl: Template) {
    this.map.set(tpl.meta.id, tpl)
    return this
  }

  registerAll(tpls: Template[]) {
    tpls.forEach((t) => this.register(t))
    return this
  }

  get(id: string): Template | undefined {
    return this.map.get(id)
  }

  getAll(): Template[] {
    return Array.from(this.map.values())
  }

  getByCategory(cat: TemplateCategory): Template[] {
    return this.getAll().filter((t) => t.meta.category === cat)
  }

  ids(): string[] {
    return Array.from(this.map.keys())
  }
}

export const templateRegistry = new TemplateRegistry()

// ============ 变量填充 ============

/**
 * 格式化值函数
 */
function formatValue(value: any, format: string): string {
  if (value == null) return ''
  switch (format) {
    case 'currency':
      return typeof value === 'number' ? value.toLocaleString('zh-CN', { minimumFractionDigits: 2 }) : String(value)
    case 'date':
      if (value instanceof Date) return value.toLocaleDateString('zh-CN')
      try {
        const d = new Date(value)
        if (!isNaN(d.getTime())) return d.toLocaleDateString('zh-CN')
      } catch { /* ignore */ }
      return String(value)
    case 'datetime':
      if (value instanceof Date) return value.toLocaleString('zh-CN')
      try {
        const d = new Date(value)
        if (!isNaN(d.getTime())) return d.toLocaleString('zh-CN')
      } catch { /* ignore */ }
      return String(value)
    case 'number':
      return typeof value === 'number' ? value.toLocaleString('zh-CN') : String(value)
    case 'percent':
      return typeof value === 'number' ? (value * 100).toFixed(2) + '%' : String(value)
    case 'upper':
      return String(value).toUpperCase()
    case 'lower':
      return String(value).toLowerCase()
    case 'trim':
      return String(value).trim()
    case 'yesno':
      return value ? '是' : '否'
    case 'passfail':
      return value === 'pass' || value === true || value === 1 ? '合格' : '不合格'
    default:
      return String(value)
  }
}

/**
 * 对整个文档节点树应用变量替换。
 * 支持：
 *   - {{.Field}}  /  {{.Nested.Field}}
 *   - {{.Field|default:xxx}} - 默认值
 *   - {{.Field|format:currency}} - 货币格式化
 *   - {{.Field|format:date}} - 日期格式化
 *   - {{range .Items}}{{.Field}}{{end}} - 循环遍历（简单支持）
 */
export function applyVariables(
  doc: EditorDocument,
  values: Record<string, any>,
): EditorDocument {
  const cloned: EditorDocument = JSON.parse(JSON.stringify(doc))

  const getVal = (key: string, context?: Record<string, any>): any => {
    const ctx = context || values
    const parts = key.split('.')
    let cur: any = ctx
    for (const p of parts) {
      if (cur == null) return undefined
      if (Array.isArray(cur)) {
        const idx = parseInt(p, 10)
        if (!isNaN(idx)) {
          cur = cur[idx]
        } else {
          cur = cur.find((item: any) => item && typeof item === 'object' && p in item)
          if (!cur) return undefined
        }
      } else {
        cur = cur[p]
      }
    }
    return cur
  }

  const substitute = (text: string, context?: Record<string, any>): string => {
    if (text == null) return ''
    return String(text).replace(/\{\{\s*([\w.\-|]+)\s*\}\}/g, (_m, expr: string) => {
      const parts = expr.split('|')
      const path = parts[0].trim()
      let format = 'raw'
      let defaultValue: string | undefined = undefined

      for (let i = 1; i < parts.length; i++) {
        const opt = parts[i].trim()
        const formatMatch = opt.match(/format:(\w+)/)
        const defaultMatch = opt.match(/default:(.+)/)
        if (formatMatch) format = formatMatch[1]
        if (defaultMatch) defaultValue = defaultMatch[1]
      }

      const v = getVal(path.replace(/^\./, ''), context)
      if (v === undefined || v === null || v === '') {
        return defaultValue !== undefined ? defaultValue : `{{${expr}}}`
      }
      return formatValue(v, format)
    })
  }

  const interpolate = (text: any, context?: Record<string, any>): any => {
    if (typeof text !== 'string') return text
    return substitute(text, context)
  }

  const walkProps = (obj: any, context?: Record<string, any>): any => {
    if (obj == null) return obj
    if (typeof obj === 'string') return interpolate(obj, context)
    if (Array.isArray(obj)) return obj.map((item) => walkProps(item, context))
    if (typeof obj === 'object') {
      const out: Record<string, any> = {}
      for (const k of Object.keys(obj)) out[k] = walkProps(obj[k], context)
      return out
    }
    return obj
  }

  Object.values(cloned.nodes).forEach((node: any) => {
    if (node.type === 'templateVar') {
      const field = node.props.field || ''
      const format = node.props.format || 'raw'
      const defaultValue = node.props.default
      const cleanField = field.replace(/^\./, '')
      const v = getVal(cleanField)

      if (v !== undefined && v !== null && v !== '') {
        node.props.text = formatValue(v, format)
      } else {
        node.props.text = defaultValue || ''
      }
    } else {
      node.props = walkProps(node.props)
    }
  })

  return cloned
}

/**
 * 简单字符串插值 —— 用于 UI 层直接替换 text/node 属性。
 */
export function substituteVariables(text: string, values: Record<string, any>): string {
  if (text == null) return ''

  const getVal = (key: string): any => {
    const parts = key.split('.')
    let cur: any = values
    for (const p of parts) {
      if (cur == null) return undefined
      cur = cur[p]
    }
    return cur
  }

  return String(text).replace(/\{\{\s*([\w.\-|]+)\s*\}\}/g, (_m, expr: string) => {
    const parts = expr.split('|')
    const path = parts[0].trim()
    let format = 'raw'
    let defaultValue: string | undefined = undefined

    for (let i = 1; i < parts.length; i++) {
      const opt = parts[i].trim()
      const formatMatch = opt.match(/format:(\w+)/)
      const defaultMatch = opt.match(/default:(.+)/)
      if (formatMatch) format = formatMatch[1]
      if (defaultMatch) defaultValue = defaultMatch[1]
    }

    const v = getVal(path.replace(/^\./, ''))
    if (v === undefined || v === null || v === '') {
      return defaultValue !== undefined ? defaultValue : `{{${expr}}}`
    }
    return formatValue(v, format)
  })
}

// ============ 将模板加载到编辑器 ============

export function loadTemplateToStore(template: Template): EditorDocument {
  const doc = JSON.parse(JSON.stringify(template.document))
  // 确保 ID 唯一（避免与已存储冲突）
  doc.id = 'doc-' + Date.now().toString(36) + '-' + Math.random().toString(36).slice(2, 6)
  store.loadDocument(doc)
  return doc
}

// ============ 工具：递归构建节点树辅助 ============

export function buildDocumentFromNodes(
  type: EditorDocument['type'],
  title: string,
  nodes: VisualNode[],
  rootChildrenIds: string[],
  meta?: Partial<EditorDocument['meta']>,): EditorDocument {
  const nodeMap: Record<string, VisualNode> = {}
  nodes.forEach((n) => (nodeMap[n.id] = n))

  // 确保根节点存在
const rootId : string = 'root'
  nodeMap[rootId] = {
    id: rootId,
    type: 'root',
    parentId: null,
    index: '',
    props: {},
    children: rootChildrenIds,
  }

  return {
    id: 'doc-' + Date.now().toString(36),
    type,
    nodes: nodeMap,
    rootId,
    meta: {
      title,
      author: '',
      createdAt: new Date().toISOString(),
      updatedAt: new Date().toISOString(),
      background: '#ffffff',
      zoom: 1,
      scrollX: 0,
      scrollY: 0,
      ...(meta || {}),
    },
  }
}
