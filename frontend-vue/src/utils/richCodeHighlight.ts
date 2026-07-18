/**
 * richCodeHighlight.ts
 *
 * 纯 TypeScript 代码高亮器（不依赖任何第三方库）。
 * 输入源代码字符串，返回带 <span class="token-xxx"> 标记的 HTML 字符串。
 * 供 RichCodeEditor.vue 的 overlay 层使用。
 *
 * 支持语言：
 *   - html : 标签、属性名、属性值（字符串）、注释、模板变量 {{ }} / {%%}
 *   - css  : 选择器、属性名、属性值、数字、字符串、注释
 *   - js    : 关键字、字符串、数字、注释、模板变量
 *
 * 设计原则：
 *   - 基于正则表达式的逐 Token 扫描
 *   - 不进行真正解析（容忍语法错误，适用于编辑器场景）
 *   - 任何输入都返回安全高亮，永不抛异常
 *
 * 暴露的 CSS 类名（请在宿主页面提供对应样式）：
 *   - token-tag     HTML 标签名
 *   - token-attr    属性名
 *   - token-string  字符串字面量
 *   - token-number  数字
 *   - token-comment 注释
 *   - token-keyword 关键字（JS/CSS 属性名）
 *   - token-var     模板变量 {{ ... }} / {% ... %}
 *   - token-punct   标点符号（可选）
 */

export type HighlightLanguage = 'html' | 'css' | 'js'

// ============ 公共工具 ============

/** HTML 字符转义（保护高亮输出） */
function escapeHtml(text: string): string {
  return text
    .replace(/&/g, '&amp;')
    .replace(/</g, '&lt;')
    .replace(/>/g, '&gt;')
}

/** 生成带 token 类名的 span */
function token(cls: string, content: string): string {
  return `<span class="token-${cls}">${content}</span>`
}

// ============ 模板变量扫描：{{ ... }} 与 {% ... %} ============
/**
 * 扫描文本中的模板变量，将其包裹为 token-var。
 * 扫描结果是 { text, isVar } 片段数组。
 */
function splitTemplateVars(input: string): Array<{ text: string; isVar: boolean }> {
  const out: Array<{ text: string; isVar: boolean }> = []
  // 匹配 {{ ... }} 或 {% ... %}（非贪婪）
  const re = /\{\{[\s\S]*?\}\}|\{%[\s\S]*?%\}/g
  let lastIndex = 0
let m : RegExpExecArray | null
  while ((m = re.exec(input)) !== null) {
    if (m.index > lastIndex) {
      out.push({ text: input.slice(lastIndex, m.index), isVar: false })
    }
    out.push({ text: m[0], isVar: true })
    lastIndex = re.lastIndex
  }
  if (lastIndex < input.length) {
    out.push({ text: input.slice(lastIndex), isVar: false })
  }
  if (out.length === 0) out.push({ text: input, isVar: false })
  return out
}

// ============ CSS 高亮 ============
/**
 * CSS 高亮策略：
 *  - 注释 /* ... *\/
 *  - 字符串 "..." / '...'
 *  - 选择器 { } 之外的部分整体视为 selector
 *  - { } 内部的 属性名 : 值; 视为 prop / value
 *  - 值中的数字 / 颜色单独高亮
 */
function highlightCss(source: string): string {
  let result = ''
  let i = 0
  const len = source.length
  while (i < len) {
    const ch = source[i]
    const next = source[i + 1]

    // 注释 /* ... */
    if (ch === '/' && next === '*') {
      const end = source.indexOf('*/', i + 2)
      const stop = end === -1 ? len : end + 2
      result += token('comment', escapeHtml(source.slice(i, stop)))
      i = stop
      continue
    }
    // 字符串 "..." / '...'
    if (ch === '"' || ch === "'") {
      const quote = ch
      let j = i + 1
      while (j < len && source[j] !== quote) {
        if (source[j] === '\\') j += 2
        else j++
      }
      if (j >= len) j = len
      else j += 1
      const raw = source.slice(i, j)
      // 字符串内部再做模板变量扫描
      const parts = splitTemplateVars(raw)
      const inner = parts?.map((p) => (p.isVar ? token('var', escapeHtml(p.text))  : escapeHtml(p.text)))
        .join('')
      result += token('string', inner)
      i = j
      continue
    }
    // 规则块 body：选择器 { ... }
    // 找到当前位置后最近的 {
    const braceIdx = source.indexOf('{', i)
    if (braceIdx !== -1) {
      // 选择器部分（i 到 braceIdx）
      const selector = source.slice(i, braceIdx)
      result += token('keyword', escapeHtml(selector)) + '{'
      // 找到匹配的 }
      let depth = 1
      let j = braceIdx + 1
      while (j < len && depth > 0) {
        if (source[j] === '{') depth++
        else if (source[j] === '}') depth--
        else if (source[j] === '"' || source[j] === "'") {
          const q = source[j]
          j++
          while (j < len && source[j] !== q) {
            if (source[j] === '\\') j += 2
            else j++
          }
        } else if (source[j] === '/' && source[j + 1] === '*') {
          const end = source.indexOf('*/', j + 2)
          if (end === -1) j = len
          else j = end + 2
          continue
        }
        j++
      }
      const body = source.slice(braceIdx + 1, j - 1)
      // body 中按 ; 拆分声明，每个声明按 : 拆分 prop / value
      result += highlightCssBody(body)
      result += '}'
      i = j
      continue
    }
    // 未识别的文本（如 @import 等）
    result += escapeHtml(ch)
    i++
  }
  return result
}

function highlightCssBody(body: string): string {
  const declarations = body.split(';')
  return declarations
    .map((decl, idx) => {
      const colonPos = decl.indexOf(':')
      if (colonPos === -1) {
        // 可能是注释或变量，按字面扫描
        return highlightCssAtoms(decl)
      }
      const prop = decl.slice(0, colonPos)
      const value = decl.slice(colonPos + 1)
      return (
        token('attr', escapeHtml(prop)) +
        ':' +
        highlightCssAtoms(value) +
        (idx < declarations.length - 1 ? ';' : '')
      )
    })
    .join(';')
}

function highlightCssAtoms(value: string): string {
  // 数字：123 / 12.5 / 10px / .5em 等
  // 颜色：#fff / #ffffff
  // 字符串
  let out = ''
  let i = 0
  while (i < value.length) {
    const ch = value[i]
    // 字符串
    if (ch === '"' || ch === "'") {
      const q = ch
      let j = i + 1
      while (j < value.length && value[j] !== q) {
        if (value[j] === '\\') j += 2
        else j++
      }
      if (j >= value.length) j = value.length
      else j += 1
      out += token('string', escapeHtml(value.slice(i, j)))
      i = j
      continue
    }
    // 颜色
    const colorMatch = /^#[0-9a-fA-F]{3,8}\b/.exec(value.slice(i))
    if (colorMatch) {
      out += token('number', escapeHtml(colorMatch[0]))
      i += colorMatch[0].length
      continue
    }
    // 数字 + 单位
const numMatch = /^\d*\.?\d+(?:px|em|rem|%|vh|vw|pt|pc|in|cm|mm|ex|ch|vmin|vmax)?\b/.exec(
      value.slice(i),
    )
    if (numMatch) {
      out += token('number', escapeHtml(numMatch[0]))
      i += numMatch[0].length
      continue
    }
    // 模板变量
    const varParts = splitTemplateVars(value[i])
    // 只在单个字符层面：若当前字符起是模板变量则处理
    const rest = value.slice(i)
    const vm = /^(\{\{[\s\S]*?\}\}|\{%[\s\S]*?%\})/.exec(rest)
    if (vm) {
      out += token('var', escapeHtml(vm[0]))
      i += vm[0].length
      continue
    }
    out += escapeHtml(ch)
    i++
    // 消弭未使用的 varParts 警告
    void varParts
  }
  return out
}

// ============ JavaScript 高亮（基础版） ============

const JS_KEYWORDS = new Set([
  'var', 'let', 'const', 'function', 'return', 'if', 'else', 'for', 'while', 'do',
  'switch', 'case', 'break', 'continue', 'new', 'class', 'extends', 'super', 'this',
  'throw', 'try', 'catch', 'finally', 'typeof', 'instanceof', 'in', 'of', 'delete',
  'void', 'null', 'undefined', 'true', 'false', 'async', 'await', 'yield', 'import',
  'from', 'export', 'default', 'as', 'static', 'public', 'private', 'protected',
  'interface', 'type', 'enum', 'implements',
])

function highlightJs(source: string): string {
  let result = ''
  let i = 0
  const len = source.length
  while (i < len) {
    const ch = source[i]
    const next = source[i + 1]

    // 单行注释
    if (ch === '/' && next === '/') {
      const end = source.indexOf('\n', i)
      const stop = end === -1 ? len : end
      result += token('comment', escapeHtml(source.slice(i, stop)))
      i = stop
      continue
    }
    // 多行注释
    if (ch === '/' && next === '*') {
      const end = source.indexOf('*/', i + 2)
      const stop = end === -1 ? len : end + 2
      result += token('comment', escapeHtml(source.slice(i, stop)))
      i = stop
      continue
    }
    // 字符串 / 模板字符串
    if (ch === '"' || ch === "'" || ch === '`') {
      const quote = ch
      let j = i + 1
      while (j < len && source[j] !== quote) {
        if (source[j] === '\\') j += 2
        else j++
      }
      if (j >= len) j = len
      else j += 1
      const raw = source.slice(i, j)
      const parts = splitTemplateVars(raw)
      const inner = parts?.map((p) => (p.isVar ? token('var', escapeHtml(p.text))  : escapeHtml(p.text)))
        .join('')
      result += token('string', inner)
      i = j
      continue
    }
    // 关键字 / 标识符
    if (/[A-Za-z_$]/.test(ch)) {
      let j = i + 1
      while (j < len && /[A-Za-z0-9_$]/.test(source[j])) j++
      const word = source.slice(i, j)
      if (JS_KEYWORDS.has(word)) {
        result += token('keyword', escapeHtml(word))
      } else {
        // 再做一次模板变量扫描（不太可能命中）
        const parts = splitTemplateVars(word)
        const inner = parts?.map((p) => (p.isVar ? token('var', escapeHtml(p.text))  : escapeHtml(p.text)))
          .join('')
        result += inner
      }
      i = j
      continue
    }
    // 数字
    if (/[0-9]/.test(ch) || (ch === '.' && /[0-9]/.test(next || ''))) {
      let j = i
      while (j < len && /[0-9a-fA-FxXoObB._]/.test(source[j])) j++
      // 若末尾是字母（如 hex），仅接受合法数字
      result += token('number', escapeHtml(source.slice(i, j)))
      i = j
      continue
    }
    // 模板变量（在代码自由文本中）
    const rest = source.slice(i)
    const vm = /^(\{\{[\s\S]*?\}\}|\{%[\s\S]*?%\})/.exec(rest)
    if (vm) {
      result += token('var', escapeHtml(vm[0]))
      i += vm[0].length
      continue
    }
    result += escapeHtml(ch)
    i++
  }
  return result
}

// ============ HTML 高亮 ============
/**
 * HTML 高亮策略：
 *  - 注释 <!-- ... -->
 *  - 标签 <name ...> / </name> / <name ... />
 *  - 在标签内部：属性名 = "值"
 *  - 文本内容中扫描模板变量 {{ }} / {% %}
 */
function highlightHtml(source: string): string {
  let result = ''
  let i = 0
  const len = source.length
  while (i < len) {
    // 注释
    if (source.startsWith('<!--', i)) {
      const end = source.indexOf('-->', i + 4)
      const stop = end === -1 ? len : end + 3
      result += token('comment', escapeHtml(source.slice(i, stop)))
      i = stop
      continue
    }
    // 标签 <...>
    if (source[i] === '<') {
      const end = source.indexOf('>', i)
      const stop = end === -1 ? len : end + 1
      const raw = source.slice(i, stop)
      result += highlightHtmlTag(raw)
      i = stop
      continue
    }
    // 文本内容
    // 读取到下一个 '<'
    const nextLt = source.indexOf('<', i)
    const stop = nextLt === -1 ? len : nextLt
    const text = source.slice(i, stop)
    const parts = splitTemplateVars(text)
    const inner = parts?.map((p) => (p.isVar ? token('var', escapeHtml(p.text))  : escapeHtml(p.text)))
      .join('')
    result += inner
    i = stop
  }
  return result
}

function highlightHtmlTag(tag: string): string {
  // tag 形如 <div class="foo"> 或 </div> 或 <img /> 或 <input />
  const m = /^(<\/?)([A-Za-z][A-Za-z0-9-]*)((?:\s|.)*?)(\/?>)$/.exec(tag)
  if (!m) {
    return escapeHtml(tag)
  }
  const open = m[1] // '<' or '</'
  const name = m[2]
  const attrs = m[3]
  const close = m[4] // '>' or '/>'
  return (
    escapeHtml(open) +
    token('tag', escapeHtml(name)) +
    highlightHtmlAttrs(attrs) +
    escapeHtml(close)
  )
}

function highlightHtmlAttrs(attrs: string): string {
  let out = ''
  let i = 0
  while (i < attrs.length) {
    const ch = attrs[i]
    // 空白
    if (/\s/.test(ch)) {
      out += ch
      i++
      continue
    }
    // 属性名 = 值
if (/[A-Za-z_ : ]/.test(ch)) {
      let j = i + 1
while (j < attrs.length && /[A-Za-z0-9_ : .-]/.test(attrs[j])) j++
      const name = attrs.slice(i, j)
      out += token('attr', escapeHtml(name))
      i = j
      // 可能跟 = "value" / 'value' / value
      // 跳过 =
      if (attrs[i] === '=') {
        out += '='
        i++
        // 跳过可选空白
        while (i < attrs.length && /\s/.test(attrs[i])) {
          out += attrs[i]
          i++
        }
        // 字符串值
        if (attrs[i] === '"' || attrs[i] === "'") {
          const q = attrs[i]
          let k = i + 1
          while (k < attrs.length && attrs[k] !== q) k++
          if (k >= attrs.length) k = attrs.length
          else k += 1
          const raw = attrs.slice(i, k)
          const parts = splitTemplateVars(raw)
          const inner = parts?.map((p) => (p.isVar ? token('var', escapeHtml(p.text))  : escapeHtml(p.text)))
            .join('')
          out += token('string', inner)
          i = k
          continue
        }
        // 裸值（直到空白或 >）
        let k = i
        while (k < attrs.length && !/\s/.test(attrs[k]) && attrs[k] !== '>') k++
        out += escapeHtml(attrs.slice(i, k))
        i = k
        continue
      }
      continue
    }
    out += escapeHtml(ch)
    i++
  }
  return out
}

// ============ 公共入口 ============

/**
 * 将源代码字符串渲染为高亮 HTML。
 * 输出中的原始文本已 escapeHtml，故可直接作为 innerHTML 使用。
 */
export function highlight(source: string, language: HighlightLanguage = 'html'): string {
  if (!source) return ''
  switch (language) {
    case 'css':
      return highlightCss(source)
    case 'js':
      return highlightJs(source)
    case 'html':
    default:
      return highlightHtml(source)
  }
}

/**
 * 从字符串中抽取所有模板变量占位符（{{ FieldName }} 或 {% ... %}）。
 * 供 RichCodeEditor 的「变量插入面板」识别当前使用情况。
 */
export function extractTemplateVariables(source: string): string[] {
  const re = /\{\{\s*([\w.\-]+)\s*\}\}|\{%[\s\S]*?%\}/g
const out : string[] = []
  let m: RegExpExecArray | null
  while ((m = re.exec(source)) !== null) {
    out.push(m[1] ? m[1] : m[0])
  }
  return out
}

/**
 * 预设代码片段库：插入表格/分区/标题/签名/二维码/图表/水印/页眉/页脚。
 */
export interface CodeSnippet {
  id: string
  label: string
  description: string
  category: 'structure' | 'content' | 'media' | 'meta'
  html: string
}

export const CODE_SNIPPETS: CodeSnippet[] = [
  {
    id: 'header',
    label: '页眉',
    description: '包含报告标题与副标题区域',
    category: 'structure',
    html: `<header style="text-align:center;border-bottom:2px solid #165DFF;padding:12px 0 16px;margin-bottom:16px">
  <h1 style="margin:0;font-size:20px;font-weight:700;color:#165DFF">{{ .Title || "质量检验报告" }}</h1>
  <p style="margin:6px 0 0;font-size:12px;color:#4e5969">{{ .Subtitle }}</p>
</header>`,
  },
  {
    id: 'section',
    label: '分区容器',
    description: '带标题的内容分区',
    category: 'structure',
    html: `<section style="margin-bottom:16px">
  <h3 style="margin:0 0 8px;font-size:14px;font-weight:600;padding-left:8px;border-left:3px solid #165DFF">分区标题</h3>
  <div style="font-size:13px;line-height:1.6;color:#4e5969">内容区域…</div>
</section>`,
  },
  {
    id: 'title',
    label: '标题',
    description: '二级 / 三级标题',
    category: 'content',
    html: `<h2 style="font-size:16px;font-weight:600;color:#1d2129;margin:12px 0 8px">标题内容</h2>`,
  },
  {
    id: 'table',
    label: '检验表格',
    description: '含表头的数据表格，斑马纹样式',
    category: 'content',
    html: `<table style="width:100%;border-collapse:collapse;font-size:13px;margin:8px 0">
  <thead>
    <tr style="background:#f2f3f5">
      <th style="border:1px solid #e5e6eb;padding:6px 10px;text-align:left">检验项目</th>
      <th style="border:1px solid #e5e6eb;padding:6px 10px;text-align:left">标准值</th>
      <th style="border:1px solid #e5e6eb;padding:6px 10px;text-align:left">实测值</th>
      <th style="border:1px solid #e5e6eb;padding:6px 10px;text-align:left">判定</th>
    </tr>
  </thead>
  <tbody>
    {{ range .Items }}
    <tr>
      <td style="border:1px solid #e5e6eb;padding:6px 10px">{{ .Name }}</td>
      <td style="border:1px solid #e5e6eb;padding:6px 10px">{{ .Standard }}</td>
      <td style="border:1px solid #e5e6eb;padding:6px 10px">{{ .Actual }}</td>
      <td style="border:1px solid #e5e6eb;padding:6px 10px">{{ .Result }}</td>
    </tr>
    {{ end }}
  </tbody>
</table>`,
  },
  {
    id: 'signature',
    label: '签章区',
    description: '多角色签章区（检验员 / 审核员 / 批准）',
    category: 'meta',
    html: `<div style="display:flex;gap:16px;margin:20px 0">
  <div style="flex:1;text-align:center;border:1px solid #e5e6eb;border-radius:6px;padding:12px;min-height:72px">
    <div style="font-size:12px;color:#86909c;margin-bottom:6px">检验员</div>
    <div style="border-bottom:1px dashed #c0c4cc;height:28px"></div>
    <div style="font-size:11px;color:#c0c4cc">签字 / 日期</div>
  </div>
  <div style="flex:1;text-align:center;border:1px solid #e5e6eb;border-radius:6px;padding:12px;min-height:72px">
    <div style="font-size:12px;color:#86909c;margin-bottom:6px">审核员</div>
    <div style="border-bottom:1px dashed #c0c4cc;height:28px"></div>
    <div style="font-size:11px;color:#c0c4cc">签字 / 日期</div>
  </div>
  <div style="flex:1;text-align:center;border:1px solid #e5e6eb;border-radius:6px;padding:12px;min-height:72px">
    <div style="font-size:12px;color:#86909c;margin-bottom:6px">批准</div>
    <div style="border-bottom:1px dashed #c0c4cc;height:28px"></div>
    <div style="font-size:11px;color:#c0c4cc">签字 / 日期</div>
  </div>
</div>`,
  },
  {
    id: 'qrcode',
    label: '二维码占位',
    description: '后端渲染时会替换为真实二维码',
    category: 'media',
    html: `<div style="text-align:center;margin:12px 0">
  <div style="display:inline-block;padding:12px;border:1px solid #e5e6eb;border-radius:8px;background:#f7f8fa">
    <div style="width: 96px;height:96px;background:repeating-conic-gradient(#1d2129 0% 25%, #fff 0% 50%) 50% / 10px 10px;border-radius:4px;margin:0 auto 8px"></div>
    <div style="font-size:12px;color:#4e5969">{{ .InspectionNo }}</div>
  </div>
</div>`,
  },
  {
    id: 'chart',
    label: '图表（SVG）',
    description: '折线图 / 柱状图 / 圆环图占位',
    category: 'media',
    html: `<figure style="margin:12px 0;text-align:center">
  <svg width="480" height="240" viewBox="0 0 480 240" xmlns="http://www.w3.org/2000/svg" style="max-width:100%;border:1px solid #e5e6eb;border-radius:8px;background:#fff">
    <!-- 坐标轴 -->
    <line x1="40" y1="200" x2="460" y2="200" stroke="#c0c4cc" stroke-width="1"/>
    <line x1="40" y1="20"  x2="40"  y2="200" stroke="#c0c4cc" stroke-width="1"/>
    <!-- 示例折线（需由后端根据数据替换 path） -->
    <polyline fill="none" stroke="#165DFF" stroke-width="2"
      points="40,160 120,120 200,140 280,80 360,100 440,50"/>
  </svg>
  <figcaption style="font-size:12px;color:#86909c;margin-top:6px">图：检验项趋势</figcaption>
</figure>`,
  },
  {
    id: 'watermark',
    label: '水印',
    description: '页面背景水印文字',
    category: 'meta',
    html: `<div style="position:fixed;inset:0;pointer-events:none;opacity:.08;z-index:0;
  background-image:repeating-linear-gradient(-30deg,transparent 0 160px,#1d2129 160px 161px);
  color:#1d2129;font-size:32px;font-weight:700;text-align:center;line-height:600px">
  质量检验报告 · CONFIDENTIAL
</div>`,
  },
  {
    id: 'footer',
    label: '页脚',
    description: '公司名与生成时间',
    category: 'meta',
    html: `<footer style="margin-top:24px;padding:12px 0;border-top:1px solid #e5e6eb;font-size:12px;color:#86909c;display:flex;justify-content:space-between">
  <span>{{ .Company }}</span>
  <span>生成时间：{{ .GeneratedAt }}</span>
</footer>`,
  },
]

/**
 * 推荐的 CSS 主题（供 RichCodeEditor 的 CSS 注入面板一键应用）。
 */
export interface CssTheme {
  id: string
  name: string
  description: string
  css: string
}

export const CSS_THEMES: CssTheme[] = [
  {
    id: 'default',
    name: '默认蓝色主题',
    description: '蓝白极简，适合标准报告',
    css: `body { font-family: "Microsoft YaHei", "PingFang SC", sans-serif; color:#1d2129; background:#fff; padding:24px 32px; }
h1,h2,h3 { color:#165DFF; font-weight:600; }
table { border-collapse:collapse; }
th { background:#f2f3f5; }
`,
  },
  {
    id: 'warm',
    name: '温暖橙色',
    description: '适合制造行业报告',
    css: `body { font-family: "Microsoft YaHei", sans-serif; color:#2b1f10; background:#fffaf0; padding:24px 32px; }
h1,h2,h3 { color:#FF7D00; }
table th { background:#fff1e0; color:#7a3d00; }
`,
  },
  {
    id: 'dark',
    name: '深色模式（打印时忽略）',
    description: '适合在屏上预览',
    css: `body { background:#1d2129; color:#e5e6eb; padding:24px 32px; }
h1,h2,h3 { color:#7bb5ff; }
table th { background:#2a3042; color:#e5e6eb; }
`,
  },
  {
    id: 'print',
    name: '打印优化',
    description: '去背景、细边框、A4 分页',
    css: `@page { size:A4; margin:18mm 16mm; }
body { font-family: "SimSun","Microsoft YaHei",serif; color:#111; }
* { box-shadow:none !important; }
`,
  },
]
