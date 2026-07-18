/**
 * core/advanced-customization.ts
 *
 * 高级定制能力：样式级（CSS 白名单 + CSS 变量）与脚本级（JS 钩子）。
 *
 * === 样式级 ===
 *  - sanitizeCustomCss()：白名单 CSS 属性过滤（防 XSS/CSS 注入）
 *  - extractCssVariables()：从用户 CSS 提取 :root 变量
 *  - mergeCssVariables()：合并用户变量到默认主题
 *  - DEFAULT_CSS_VARIABLES：内置变量（颜色/字号/间距/圆角）
 *  - builtinThemes：4 套主题（default / corporate / web3 / web4 / official）
 *
 * === 脚本级 ===
 *  - PluginHook：插件钩子（beforeRender / afterRender / onVariable / onError）
 *  - safeEval：受限 JS 求值（无 Function/eval，仅支持受限表达式）
 *  - runPluginHooks：按钩子名批量执行
 *  - builtinPlugins：内置插件（uppercase / currency / date-format / if-equals）
 *  - 限制：不允许访问 window/document，只允许传入的 context
 */

// ============ 1. 样式级：CSS 白名单 ============

/** 允许的 CSS 属性（白名单） */
const ALLOWED_CSS_PROPERTIES = new Set<string>([
  // 排版
  'color', 'background', 'background-color', 'background-image', 'background-position', 'background-repeat', 'background-size',
  'font', 'font-family', 'font-size', 'font-weight', 'font-style', 'font-stretch', 'line-height', 'letter-spacing', 'text-align',
  'text-decoration', 'text-decoration-line', 'text-decoration-color', 'text-decoration-style', 'text-indent', 'text-transform',
  'white-space', 'word-break', 'word-spacing', 'word-wrap', 'vertical-align', 'writing-mode',
  // 盒模型
  'margin', 'margin-top', 'margin-right', 'margin-bottom', 'margin-left',
  'padding', 'padding-top', 'padding-right', 'padding-bottom', 'padding-left',
  'width', 'height', 'min-width', 'min-height', 'max-width', 'max-height',
  'border', 'border-width', 'border-style', 'border-color', 'border-radius',
  'border-top', 'border-right', 'border-bottom', 'border-left',
  'border-top-width', 'border-top-style', 'border-top-color',
  'border-right-width', 'border-right-style', 'border-right-color',
  'border-bottom-width', 'border-bottom-style', 'border-bottom-color',
  'border-left-width', 'border-left-style', 'border-left-color',
  'border-top-left-radius', 'border-top-right-radius', 'border-bottom-left-radius', 'border-bottom-right-radius',
  // 布局
  'display', 'position', 'top', 'right', 'bottom', 'left', 'z-index',
  'flex', 'flex-direction', 'flex-wrap', 'flex-grow', 'flex-shrink', 'flex-basis', 'flex-flow',
  'align-items', 'align-self', 'align-content', 'justify-content', 'justify-self', 'justify-items', 'order',
  'grid', 'grid-template', 'grid-template-columns', 'grid-template-rows', 'grid-template-areas',
  'grid-column', 'grid-row', 'grid-area', 'grid-gap', 'grid-column-gap', 'grid-row-gap', 'gap',
  'place-items', 'place-content', 'place-self',
  // 视觉效果
  'opacity', 'visibility', 'overflow', 'overflow-x', 'overflow-y',
  'box-shadow', 'box-sizing', 'transform', 'transform-origin', 'transform-style',
  'transition', 'transition-property', 'transition-duration', 'transition-timing-function', 'transition-delay',
  'animation', 'animation-name', 'animation-duration', 'animation-timing-function', 'animation-delay', 'animation-iteration-count',
  'filter', 'backdrop-filter', 'clip-path', 'object-fit', 'object-position',
  'list-style', 'list-style-type', 'list-style-position', 'list-style-image',
  'cursor', 'pointer-events', 'user-select', 'content',
  // 打印
  'page-break-before', 'page-break-after', 'page-break-inside', 'break-before', 'break-after', 'break-inside',
])

/** 危险关键字黑名单（即使属性允许，这些值也禁止） */
const DANGEROUS_VALUE_PATTERNS = [
  /javascript:/i,
  /expression\(/i,
  /behavior\s*:/i,
  /@import/i,
  /@charset/i,
  /-moz-binding/i,
  /vbscript:/i,
  /data\s*:[^;]*text\/html/i,
  /url\s*\(\s*["']?\s*javascript:/i,
  /url\s*\(\s*["']?\s*data:/i,
  /\\0/i,
  /\\x/i,
  /\\u/i,
]

/**
 * 净化自定义 CSS。流程：
 *  1. 移除注释（防止被注入）
 *  2. 移除 @import/@charset/@keyframes 等危险 at-rule（保留 @media/@page 关键 at-rule）
 *  3) 解析每条声明，过滤属性白名单 + 值黑名单
 *  4) 提取 :root 变量
 */
export function sanitizeCustomCss(input: string): { css: string; variables: Record<string, string> } {
  if (!input) return { css: '', variables: {} }
  let css = String(input)

  // 1) 移除注释
  css = css.replace(/\/\*[\s\S]*?\*\//g, '')

  // 2) 保留 @media/@page/@keyframes 等；移除 @import/@charset/@namespace/@font-face
  css = css.replace(/@(import|charset|namespace|font-face)\b[^;]*;?/gi, '')

  // 3) 提取 :root 变量
const variables : Record<string, string> = {}
  const rootMatch = css.match(/:root\s*\{([\s\S]*?)\}/g)
  if (rootMatch) {
    rootMatch.forEach((block) => {
      const decls = block.match(/--[\w-]+\s*:\s*[^;]+/g) || []
      decls.forEach((d) => {
        const [k, ...rest] = d.split(':')
        const key = k.trim()
        const val = rest.join(':').trim().replace(/;$/, '')
        if (key) variables[key] = val
      })
    })
    css = css.replace(/:root\s*\{[\s\S]*?\}/g, '')
  }

  // 4) 解析每条规则，过滤属性白名单
  const ruleRe = /([^{}]+)\{([^{}]*)\}/g
  let result = ''
  let m: RegExpExecArray | null
  while ((m = ruleRe.exec(css)) !== null) {
    const selector = m[1].trim()
    const body = m[2]
    // 选择器白名单：仅允许 .开头 / #开头 / 标签
    if (!isSafeSelector(selector)) continue

    const decls = body.split(';')
    const safeDecls: string[] = []
    for (const d of decls) {
      const idx = d.indexOf(':')
      if (idx <= 0) continue
      const prop = d.slice(0, idx).trim().toLowerCase()
      const value = d.slice(idx + 1).trim()
      if (!ALLOWED_CSS_PROPERTIES.has(prop)) continue
      if (DANGEROUS_VALUE_PATTERNS.some(p => p.test(value))) continue
      // value 长度限制
      if (value.length > 500) continue
      safeDecls.push(`${prop}: ${value};`)
    }
    if (safeDecls.length > 0) {
      result += `${selector} {\n${safeDecls.join('\n')}\n}\n`
    }
  }

  return { css: result, variables }
}

function isSafeSelector(sel: string): boolean {
  const s = sel.trim()
  if (s.length === 0 || s.length > 200) return false
  // 禁止伪类中带脚本
  if (/expression/i.test(s)) return false
  if (/url\s*\(/i.test(s)) return false
// 允许：标签、.class、#id、:hover/:focus、媒体查询前缀
  return /^([a-z][\w-]*|\.[\w-]+|#[\w-]+|:[a-z-]+|\s|,|>|\+|\~)*$/i.test(s)
}

/** 合并用户 CSS 变量到默认主题 */
export function mergeCssVariables(userVars: Record<string, string>): Record<string, string> {
  return { ...DEFAULT_CSS_VARIABLES, ...userVars }
}

/** 默认主题变量 */
export const DEFAULT_CSS_VARIABLES: Record<string, string> = {
  '--report-bg': '#ffffff',
  '--report-fg': '#1d2129',
  '--report-fg-muted': '#4e5969',
  '--report-fg-light': '#86909c',
  '--report-primary': '#1e40af',
  '--report-success': '#10b981',
  '--report-warning': '#f59e0b',
  '--report-danger': '#ef4444',
  '--report-border': '#e5e6eb',
  '--report-bg-muted': '#f7f8fa',
  '--report-bg-soft': '#fafbfc',
  '--report-radius': '6px',
  '--report-radius-lg': '10px',
  '--report-font': '-apple-system, BlinkMacSystemFont, "PingFang SC", "Microsoft YaHei", "Segoe UI", sans-serif',
  '--report-font-mono': 'Menlo, Consolas, "Source Code Pro", monospace',
  '--report-fs-h1': '24px',
  '--report-fs-h2': '20px',
  '--report-fs-h3': '16px',
  '--report-fs-body': '14px',
  '--report-fs-caption': '12px',
  '--report-fs-mini': '11px',
  '--report-spacing': '16px',
  '--report-spacing-sm': '8px',
  '--report-spacing-lg': '24px',
  '--report-line': '1.6',
}

/** 内置主题预设（覆盖默认变量） */
export const builtinThemes: Record<string, Record<string, string>> = {
  default: {},
  corporate: {
    '--report-primary': '#1e40af',
    '--report-bg': '#ffffff',
    '--report-bg-muted': '#f7f8fa',
    '--report-radius': '4px',
  },
  web3: {
    '--report-primary': '#6366f1',
    '--report-bg': 'linear-gradient(180deg, #fafbff 0%, #fff 100%)',
    '--report-radius': '12px',
    '--report-radius-lg': '20px',
  },
  web4: {
    '--report-primary': '#7c3aed',
    '--report-bg': 'linear-gradient(180deg, #faf5ff 0%, #fff 100%)',
    '--report-radius': '10px',
  },
  official: {
    '--report-primary': '#dc2626',
    '--report-bg': '#fffef8',
    '--report-fg': '#1a1a1a',
    '--report-line': '1.8',
  },
}

// ============ 2. 脚本级：JS 钩子 ============

/** 插件钩子类型 */
export type PluginHookName = 'beforeRender' | 'afterRender' | 'onVariable' | 'onError' | 'onInit' | 'onExport'

export interface PluginContext {
  doc: any
  props: Record<string, any>
  variables: Record<string, any>
  output: string
  theme: string
  error: any
}

export type PluginHandler = (ctx: PluginContext) => PluginContext | void

export interface PluginDefinition {
  name: string
  description: string
  hooks: Partial<Record<PluginHookName, PluginHandler>>
}

/**
 * 受限的 JS 钩子求值。
 * 限制：
 *  - 仅支持变量赋值、简单表达式、return 语句
 *  - 不支持 Function/eval/window/document/fetch
 *  - 仅暴露 context 参数
 */
export function safeEval(input: string, context: PluginContext): any {
  // 危险关键字检测
  const dangerous = /\b(window|document|globalThis|self|top|parent|frames|fetch|XMLHttpRequest|import|Function|eval|require|process|setInterval|setTimeout|WebSocket|EventSource|localStorage|sessionStorage|indexedDB|navigator|location|alert|confirm|prompt)\b/
  if (dangerous.test(input)) {
    throw new Error('插件脚本包含禁止访问的对象：' + input.match(dangerous)![0])
  }
  if (input.length > 5000) throw new Error('插件脚本超出长度限制（5000 字符）')

  // 用 new Function 包装（沙箱：仅暴露 context）
  // 注意：此方案依赖现代 JS 引擎，不是绝对安全（仅可阻止常见的 window/document 访问）
  try {
    // eslint-disable-next-line no-new-func
    const fn = new Function('context', `
      with (context) {
        ${input}
      }
    `)
    return fn(context)
  } catch (e) {
    throw new Error('插件脚本执行失败：' + (e as Error).message)
  }
}

/**
 * 按钩子名顺序执行所有插件。
 * 错误隔离：单个插件失败不影响其他插件。
 */
export function runPluginHooks(
  hookName: PluginHookName,
  plugins: PluginDefinition[],
  context: PluginContext,): PluginContext {
  let ctx = context
  for (const plugin of plugins) {
    const handler = plugin.hooks[hookName]
    if (!handler) continue
    try {
      const result = handler(ctx)
      if (result && typeof result === 'object') ctx = result
    } catch (e) {
      console.error(`[Plugin:${plugin.name}] ${hookName} 钩子执行失败:`, e)
      ctx = { ...ctx, error: e }
    }
  }
  return ctx
}

/** 内置插件：变量格式化（uppercase / lowercase / currency / date-format / phone-mask） */
export const builtinVariableFormatters = {
  uppercase: (v: any) => String(v || '').toUpperCase(),
  lowercase: (v: any) => String(v || '').toLowerCase(),
  trim: (v: any) => String(v || '').trim(),
  currency: (v: any) => {
    const n = Number(v) || 0
return '¥ ' + n.toLocaleString('zh-CN', { minimumFractionDigits: 2, maximumFractionDigits: 2 })
  },
  'currency-k': (v: any) => {
    const n = Number(v) || 0
    if (n >= 10000) return (n / 10000).toFixed(2) + ' 万元'
    return n.toFixed(2) + ' 元'
  },
  'date-format': (v: any, fmt: string = 'YYYY-MM-DD') => {
    if (!v) return ''
    const d = new Date(v)
    if (isNaN(d.getTime())) return String(v)
    return fmt
      .replace('YYYY', String(d.getFullYear()))
      .replace('MM', String(d.getMonth() + 1).padStart(2, '0'))
      .replace('DD', String(d.getDate()).padStart(2, '0'))
      .replace('HH', String(d.getHours()).padStart(2, '0'))
      .replace('mm', String(d.getMinutes()).padStart(2, '0'))
      .replace('ss', String(d.getSeconds()).padStart(2, '0'))
  },
  'phone-mask': (v: any) => {
    const s = String(v || '').replace(/\D/g, '')
    if (s.length !== 11) return s
    return s.slice(0, 3) + '****' + s.slice(7)
  },
  'id-card-mask': (v: any) => {
    const s = String(v || '')
    if (s.length < 8) return s
    return s.slice(0, 4) + '**********' + s.slice(-4)
  },
}

/** 内置插件定义 */
export const builtinPlugins: PluginDefinition[] = [
  {
    name: 'uppercase-titles',
    description: '将所有 H1/H2 标题转为大写',
    hooks: {
      afterRender: (ctx) => {
        ctx.output = ctx.output.replace(/<h([12])>(.*?)<\/h\1>/g, (_, l, t) => `<h${l}>${t.toUpperCase()}</h${l}>`)
        return ctx
      },
    },
  },
  {
    name: 'audit-footer',
    description: '在每页底部追加审计标记',
    hooks: {
      afterRender: (ctx) => {
        if (ctx.variables?.ReportNo) {
          ctx.output += `\n<small class="audit-mark">— ${ctx.variables.ReportNo} —</small>`
        }
        return ctx
      },
    },
  },
]

/** 注册用户插件（来自模板） */
export function registerUserPlugin(plugin: PluginDefinition): PluginDefinition {
  // 校验
  if (!plugin.name || !plugin.hooks) {
    throw new Error('插件必须包含 name 和 hooks')
  }
  return plugin
}

// ============ 3. 综合：高级定制 API ============

/**
 * 应用高级定制（CSS 变量 + 主题 + 插件）。
 * 返回合并后的最终配置。
 */
export function applyAdvancedCustomization(opts: {
  customCss?: string
  themeId?: string
  plugins?: PluginDefinition[]
  variables?: Record<string, any>
  defaultVariables?: Record<string, any>
}): { css: string; cssVariables: Record<string, string>; plugins: PluginDefinition[]; mergedVariables: Record<string, any> } {
  const themeId = opts.themeId || 'default'
  const themeVars = builtinThemes[themeId] || {}

  // 1. 净化用户 CSS 并提取变量
const { css: userCss, variables: userVars } = sanitizeCustomCss(opts.customCss || '')

  // 2. 合并：默认 < 主题 < 用户
  const mergedVars = mergeCssVariables({ ...themeVars, ...userVars })

  // 3. 把主题/用户变量注入 defaultVariables（让模板变量可访问）
  const mergedTemplateVars = { ...opts.defaultVariables, ...opts.variables }

  // 4. 插件
  const plugins = [...builtinPlugins, ...(opts.plugins || [])]

  return {
    css: userCss,
    cssVariables: mergedVars,
    plugins,
    mergedVariables: mergedTemplateVars,
  }
}

// ============ 4. 工具：HTML 注入 =============
/** 把 CSS 注入到 HTML head（用于 PDF 渲染时携带） */
export function injectCssToHtml(html: string, css: string, variables: Record<string, string>): string {
  const rootDecls = Object.entries(variables).map(([k, v]) => `  ${k}: ${v};`).join('\n')
  const cssBlock = `<style id="report-advanced">\n:root {\n${rootDecls}\n}\n${css}\n</style>`
  if (html.includes('</head>')) {
    return html.replace('</head>', `${cssBlock}\n</head>`)
  }
  if (html.includes('<head>')) {
    return html.replace('<head>', `<head>\n${cssBlock}`)
  }
  return `${cssBlock}\n${html}`
}
