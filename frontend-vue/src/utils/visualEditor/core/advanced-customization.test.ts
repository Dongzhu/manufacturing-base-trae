/**
 * advanced-customization.test.ts
 *
 * 测试高级定制：sanitizeCustomCss/mergeCssVariables/safeEval/runPluginHooks/
 * builtinPlugins/applyAdvancedCustomization/injectCssToHtml/builtinVariableFormatters。
 */
import { describe, it, expect } from 'vitest'
import {
  sanitizeCustomCss,
  mergeCssVariables,
  DEFAULT_CSS_VARIABLES,
  builtinThemes,
  safeEval,
  runPluginHooks,
  builtinPlugins,
  builtinVariableFormatters,
  registerUserPlugin,
  applyAdvancedCustomization,
  injectCssToHtml,
} from './advanced-customization'
import type { PluginDefinition, PluginContext } from './advanced-customization'

describe('advanced-customization.ts', () => {
  describe('DEFAULT_CSS_VARIABLES', () => {
    it('包含报告背景色变量', () => {
      expect(DEFAULT_CSS_VARIABLES['--report-bg']).toBe('#ffffff')
    })

    it('包含报告前景色变量', () => {
      expect(DEFAULT_CSS_VARIABLES['--report-fg']).toBe('#1d2129')
    })

    it('包含主色变量', () => {
      expect(DEFAULT_CSS_VARIABLES['--report-primary']).toBe('#1e40af')
    })

    it('包含字号变量', () => {
      expect(DEFAULT_CSS_VARIABLES['--report-fs-h1']).toBe('24px')
      expect(DEFAULT_CSS_VARIABLES['--report-fs-body']).toBe('14px')
    })

    it('包含间距变量', () => {
      expect(DEFAULT_CSS_VARIABLES['--report-spacing']).toBe('16px')
      expect(DEFAULT_CSS_VARIABLES['--report-spacing-sm']).toBe('8px')
    })

    it('包含圆角变量', () => {
      expect(DEFAULT_CSS_VARIABLES['--report-radius']).toBe('6px')
    })

    it('包含字体变量', () => {
      expect(DEFAULT_CSS_VARIABLES['--report-font']).toContain('PingFang SC')
      expect(DEFAULT_CSS_VARIABLES['--report-font-mono']).toContain('Menlo')
    })
  })

  describe('builtinThemes', () => {
    it('包含 default 主题（空覆盖）', () => {
      expect(builtinThemes.default).toEqual({})
    })

    it('包含 corporate 主题', () => {
      expect(builtinThemes.corporate).toBeDefined()
      expect(builtinThemes.corporate['--report-primary']).toBe('#1e40af')
    })

    it('包含 web3 主题（渐变背景）', () => {
      expect(builtinThemes.web3).toBeDefined()
      expect(builtinThemes.web3['--report-primary']).toBe('#6366f1')
      expect(builtinThemes.web3['--report-bg']).toContain('gradient')
    })

    it('包含 web4 主题', () => {
      expect(builtinThemes.web4).toBeDefined()
      expect(builtinThemes.web4['--report-primary']).toBe('#7c3aed')
    })

    it('包含 official 主题', () => {
      expect(builtinThemes.official).toBeDefined()
      expect(builtinThemes.official['--report-primary']).toBe('#dc2626')
    })
  })

  describe('sanitizeCustomCss()', () => {
    it('空输入返回空结果', () => {
      const result = sanitizeCustomCss('')
      expect(result.css).toBe('')
      expect(result.variables).toEqual({})
    })

    it('null 输入返回空结果', () => {
      const result = sanitizeCustomCss(null as any)
      expect(result.css).toBe('')
      expect(result.variables).toEqual({})
    })

    it('移除注释', () => {
      const css = '/* comment */ .test { color: red; }'
      const result = sanitizeCustomCss(css)
      expect(result.css).not.toContain('comment')
      expect(result.css).toContain('color')
    })

    it('移除 @import', () => {
      const css = '@import url("evil.css"); .test { color: red; }'
      const result = sanitizeCustomCss(css)
      expect(result.css).not.toContain('@import')
      expect(result.css).not.toContain('evil.css')
    })

    it('移除 @charset', () => {
      const css = '@charset "UTF-8"; .test { color: red; }'
      const result = sanitizeCustomCss(css)
      expect(result.css).not.toContain('@charset')
    })

    it('提取 :root 变量', () => {
      const css = ':root { --my-color: #ff0000; --my-size: 14px; } .test { color: red; }'
      const result = sanitizeCustomCss(css)
      expect(result.variables['--my-color']).toBe('#ff0000')
      expect(result.variables['--my-size']).toBe('14px')
    })

    it(':root 块从 css 中移除', () => {
      const css = ':root { --my-color: #ff0000; } .test { color: red; }'
      const result = sanitizeCustomCss(css)
      expect(result.css).not.toContain(':root')
      expect(result.css).toContain('.test')
    })

    it('过滤非白名单属性', () => {
      const css = '.test { color: red; behavior: url(evil.htc); }'
      const result = sanitizeCustomCss(css)
      expect(result.css).toContain('color')
      expect(result.css).not.toContain('behavior')
    })

    it('过滤 javascript: 值', () => {
      const css = '.test { background: javascript:alert(1); }'
      const result = sanitizeCustomCss(css)
      expect(result.css).not.toContain('javascript')
    })

    it('过滤 expression() 值', () => {
      const css = '.test { width: expression(alert(1)); }'
      const result = sanitizeCustomCss(css)
      expect(result.css).not.toContain('expression')
    })

    it('过滤 url(data:) 值', () => {
      const css = '.test { background: url(data:text/html,xxx); }'
      const result = sanitizeCustomCss(css)
      expect(result.css).not.toContain('data:')
    })

    it('拒绝恶意选择器（含 expression）', () => {
      const css = 'div[onclick=expression(alert(1))] { color: red; }'
      const result = sanitizeCustomCss(css)
      expect(result.css).toBe('')
    })

    it('接受合法的 .class 选择器', () => {
      const css = '.my-class { color: red; }'
      const result = sanitizeCustomCss(css)
      expect(result.css).toContain('.my-class')
      expect(result.css).toContain('color')
    })

    it('接受合法的 #id 选择器', () => {
      const css = '#my-id { color: blue; }'
      const result = sanitizeCustomCss(css)
      expect(result.css).toContain('#my-id')
    })

    it('接受标签选择器', () => {
      const css = 'div { color: green; }'
      const result = sanitizeCustomCss(css)
      expect(result.css).toContain('div')
    })

    it('过长的值（>500）被过滤', () => {
      const longValue = 'red '.repeat(200)
      const css = `.test { color: ${longValue}; }`
      const result = sanitizeCustomCss(css)
      expect(result.css).toBe('')
    })

    it('过长的选择器（>200）被过滤', () => {
      const longSelector = '.' + 'a'.repeat(250)
      const css = `${longSelector} { color: red; }`
      const result = sanitizeCustomCss(css)
      expect(result.css).toBe('')
    })

    it('保留合法的盒模型属性', () => {
      const css = '.test { margin: 10px; padding: 5px; width: 100px; }'
      const result = sanitizeCustomCss(css)
      expect(result.css).toContain('margin')
      expect(result.css).toContain('padding')
      expect(result.css).toContain('width')
    })

    it('保留合法的 flex 属性', () => {
      const css = '.test { display: flex; flex-direction: column; }'
      const result = sanitizeCustomCss(css)
      expect(result.css).toContain('flex')
    })
  })

  describe('mergeCssVariables()', () => {
    it('无参数返回 DEFAULT_CSS_VARIABLES', () => {
      const result = mergeCssVariables({})
      expect(result['--report-bg']).toBe(DEFAULT_CSS_VARIABLES['--report-bg'])
    })

    it('用户变量覆盖默认变量', () => {
      const result = mergeCssVariables({ '--report-bg': '#000000' })
      expect(result['--report-bg']).toBe('#000000')
    })

    it('保留未覆盖的默认变量', () => {
      const result = mergeCssVariables({ '--report-fg': '#ffffff' })
      expect(result['--report-fg']).toBe('#ffffff')
      expect(result['--report-bg']).toBe(DEFAULT_CSS_VARIABLES['--report-bg'])
    })

    it('新增变量被保留', () => {
      const result = mergeCssVariables({ '--custom-var': 'custom' })
      expect(result['--custom-var']).toBe('custom')
    })
  })

  describe('safeEval()', () => {
    const baseCtx: PluginContext = {
      doc: null,
      props: {},
      variables: {},
      output: '',
      theme: 'default',
      error: null,
    }

    it('执行简单表达式', () => {
      const result = safeEval('return 1 + 1', baseCtx)
      expect(result).toBe(2)
    })

    it('访问 context 变量', () => {
      const ctx = { ...baseCtx, variables: { x: 10 } }
      const result = safeEval('return context.variables.x * 2', ctx)
      expect(result).toBe(20)
    })

    it('拒绝 window 访问', () => {
      expect(() => safeEval('return window', baseCtx)).toThrow()
    })

    it('拒绝 document 访问', () => {
      expect(() => safeEval('return document', baseCtx)).toThrow()
    })

    it('拒绝 eval 访问', () => {
      expect(() => safeEval('return eval("1+1")', baseCtx)).toThrow()
    })

    it('拒绝 Function 访问', () => {
      expect(() => safeEval('return Function("return 1")()', baseCtx)).toThrow()
    })

    it('拒绝 fetch 访问', () => {
      expect(() => safeEval('return fetch("http://evil.com")', baseCtx)).toThrow()
    })

    it('拒绝 localStorage 访问', () => {
      expect(() => safeEval('return localStorage', baseCtx)).toThrow()
    })

    it('拒绝超长脚本（>5000 字符）', () => {
      const longScript = 'return ' + '1+'.repeat(3000) + '1'
      expect(() => safeEval(longScript, baseCtx)).toThrow()
    })
  })

  describe('runPluginHooks()', () => {
    const baseCtx: PluginContext = {
      doc: null,
      props: {},
      variables: {},
      output: 'test',
      theme: 'default',
      error: null,
    }

    it('无插件时返回原 context', () => {
      const result = runPluginHooks('afterRender', [], baseCtx)
      expect(result).toEqual(baseCtx)
    })

    it('执行匹配的钩子', () => {
      const plugin: PluginDefinition = {
        name: 'test-plugin',
        description: '测试',
        hooks: {
          afterRender: (ctx) => {
            ctx.output = ctx.output + ' modified'
            return ctx
          },
        },
      }
      const result = runPluginHooks('afterRender', [plugin], { ...baseCtx })
      expect(result.output).toBe('test modified')
    })

    it('跳过未注册的钩子', () => {
      const plugin: PluginDefinition = {
        name: 'test-plugin',
        description: '测试',
        hooks: {
          beforeRender: (ctx) => {
            ctx.output = 'before'
            return ctx
          },
        },
      }
      const result = runPluginHooks('afterRender', [plugin], { ...baseCtx })
      expect(result.output).toBe('test')
    })

    it('插件抛错被捕获并设置 error', () => {
      const plugin: PluginDefinition = {
        name: 'error-plugin',
        description: '会报错',
        hooks: {
          afterRender: () => {
            throw new Error('插件错误')
          },
        },
      }
      const result = runPluginHooks('afterRender', [plugin], { ...baseCtx })
      expect(result.error).toBeDefined()
    })

    it('多个插件按顺序执行', () => {
      const plugins: PluginDefinition[] = [
        {
          name: 'p1',
          description: '插件1',
          hooks: {
            afterRender: (ctx) => {
              ctx.output = ctx.output + ' p1'
              return ctx
            },
          },
        },
        {
          name: 'p2',
          description: '插件2',
          hooks: {
            afterRender: (ctx) => {
              ctx.output = ctx.output + ' p2'
              return ctx
            },
          },
        },
      ]
      const result = runPluginHooks('afterRender', plugins, { ...baseCtx })
      expect(result.output).toBe('test p1 p2')
    })

    it('插件返回 undefined 不影响 context', () => {
      const plugin: PluginDefinition = {
        name: 'void-plugin',
        description: '返回 undefined',
        hooks: {
          afterRender: () => {
            // 返回 undefined
          },
        },
      }
      const result = runPluginHooks('afterRender', [plugin], { ...baseCtx })
      expect(result.output).toBe('test')
    })
  })

  describe('builtinPlugins', () => {
    const baseCtx: PluginContext = {
      doc: null,
      props: {},
      variables: {},
      output: '<h1>title</h1><p>body</p>',
      theme: 'default',
      error: null,
    }

    it('包含 uppercase-titles 插件', () => {
      const p = builtinPlugins.find((x) => x.name === 'uppercase-titles')
      expect(p).toBeDefined()
      expect(p!.hooks.afterRender).toBeDefined()
    })

    it('uppercase-titles 将 H1 内容转大写', () => {
      const p = builtinPlugins.find((x) => x.name === 'uppercase-titles')!
      const ctx = { ...baseCtx, output: '<h1>hello</h1>' }
      const result = p.hooks.afterRender!(ctx) as PluginContext
      expect(result.output).toBe('<h1>HELLO</h1>')
    })

    it('包含 audit-footer 插件', () => {
      const p = builtinPlugins.find((x) => x.name === 'audit-footer')
      expect(p).toBeDefined()
      expect(p!.hooks.afterRender).toBeDefined()
    })

    it('audit-footer 追加 ReportNo 到输出', () => {
      const p = builtinPlugins.find((x) => x.name === 'audit-footer')!
      const ctx = { ...baseCtx, output: '<body>content</body>', variables: { ReportNo: 'RPT-001' } }
      const result = p.hooks.afterRender!(ctx) as PluginContext
      expect(result.output).toContain('RPT-001')
    })

    it('audit-footer 无 ReportNo 时不追加', () => {
      const p = builtinPlugins.find((x) => x.name === 'audit-footer')!
      const ctx = { ...baseCtx, output: '<body>content</body>', variables: {} }
      const result = p.hooks.afterRender!(ctx) as PluginContext
      expect(result.output).toBe('<body>content</body>')
    })
  })

  describe('builtinVariableFormatters', () => {
    it('uppercase 转大写', () => {
      expect(builtinVariableFormatters.uppercase('hello')).toBe('HELLO')
    })

    it('uppercase 处理 null/undefined', () => {
      expect(builtinVariableFormatters.uppercase(null)).toBe('')
      expect(builtinVariableFormatters.uppercase(undefined)).toBe('')
    })

    it('lowercase 转小写', () => {
      expect(builtinVariableFormatters.lowercase('HELLO')).toBe('hello')
    })

    it('trim 移除空白', () => {
      expect(builtinVariableFormatters.trim('  hello  ')).toBe('hello')
    })

    it('currency 格式化金额', () => {
      const result = builtinVariableFormatters.currency(1234.5)
      expect(result).toContain('¥')
      expect(result).toContain('1,234.50')
    })

    it('currency 处理非数字', () => {
      const result = builtinVariableFormatters.currency('abc')
      expect(result).toContain('¥')
      expect(result).toContain('0.00')
    })

    it('currency-k 大于等于 10000 转万元', () => {
      const result = builtinVariableFormatters['currency-k'](15000)
      expect(result).toContain('1.50')
      expect(result).toContain('万元')
    })

    it('currency-k 小于 10000 显示元', () => {
      const result = builtinVariableFormatters['currency-k'](999)
      expect(result).toContain('999.00')
      expect(result).toContain('元')
    })

    it('date-format 默认 YYYY-MM-DD', () => {
      const result = builtinVariableFormatters['date-format']('2026-07-05T12:00:00Z')
      expect(result).toMatch(/\d{4}-\d{2}-\d{2}/)
    })

    it('date-format 自定义格式', () => {
      const result = builtinVariableFormatters['date-format']('2026-07-05', 'YYYY/MM/DD')
      expect(result).toMatch(/\d{4}\/\d{2}\/\d{2}/)
    })

    it('date-format 无效日期返回原值', () => {
      const result = builtinVariableFormatters['date-format']('invalid-date')
      expect(result).toBe('invalid-date')
    })

    it('date-format 空值返回空字符串', () => {
      expect(builtinVariableFormatters['date-format']('')).toBe('')
      expect(builtinVariableFormatters['date-format'](null)).toBe('')
    })

    it('phone-mask 11 位手机号打码', () => {
      const result = builtinVariableFormatters['phone-mask']('13812345678')
      expect(result).toBe('138****5678')
    })

    it('phone-mask 非 11 位返回纯数字', () => {
      const result = builtinVariableFormatters['phone-mask']('1381234')
      expect(result).toBe('1381234')
    })

    it('id-card-mask 身份证打码', () => {
      const result = builtinVariableFormatters['id-card-mask']('110101199001011234')
      expect(result).toContain('**********')
      expect(result).toContain('1101')
      expect(result).toContain('1234')
    })

    it('id-card-mask 短字符串原样返回', () => {
      const result = builtinVariableFormatters['id-card-mask']('1234')
      expect(result).toBe('1234')
    })
  })

  describe('registerUserPlugin()', () => {
    it('合法插件返回原插件对象', () => {
      const plugin: PluginDefinition = {
        name: 'test',
        description: 'desc',
        hooks: {},
      }
      expect(registerUserPlugin(plugin)).toBe(plugin)
    })

    it('缺少 name 抛错', () => {
      expect(() =>
        registerUserPlugin({ name: '', description: '', hooks: {} }),
      ).toThrow()
    })

    it('缺少 hooks 抛错', () => {
      expect(() =>
        registerUserPlugin({ name: 'test', description: '', hooks: null as any }),
      ).toThrow()
    })
  })

  describe('applyAdvancedCustomization()', () => {
    it('无参数使用默认值', () => {
      const result = applyAdvancedCustomization({})
      expect(result.css).toBe('')
      expect(result.cssVariables['--report-bg']).toBe(DEFAULT_CSS_VARIABLES['--report-bg'])
      expect(result.plugins.length).toBeGreaterThanOrEqual(builtinPlugins.length)
    })

    it('应用 customCss', () => {
      const result = applyAdvancedCustomization({
        customCss: '.test { color: red; }',
      })
      expect(result.css).toContain('.test')
      expect(result.css).toContain('color')
    })

    it('应用 themeId=corporate', () => {
      const result = applyAdvancedCustomization({ themeId: 'corporate' })
      expect(result.cssVariables['--report-primary']).toBe('#1e40af')
      expect(result.cssVariables['--report-radius']).toBe('4px')
    })

    it('应用 themeId=web3', () => {
      const result = applyAdvancedCustomization({ themeId: 'web3' })
      expect(result.cssVariables['--report-primary']).toBe('#6366f1')
      expect(result.cssVariables['--report-bg']).toContain('gradient')
    })

    it('未知 themeId 使用默认主题变量', () => {
      const result = applyAdvancedCustomization({ themeId: 'non-existent' })
      expect(result.cssVariables['--report-bg']).toBe(DEFAULT_CSS_VARIABLES['--report-bg'])
    })

    it('合并 defaultVariables 和 variables', () => {
      const result = applyAdvancedCustomization({
        defaultVariables: { a: 1, b: 2 },
        variables: { b: 3, c: 4 },
      })
      expect(result.mergedVariables).toEqual({ a: 1, b: 3, c: 4 })
    })

    it('自定义插件与内置插件合并', () => {
      const customPlugin: PluginDefinition = {
        name: 'custom',
        description: '自定义',
        hooks: {},
      }
      const result = applyAdvancedCustomization({ plugins: [customPlugin] })
      expect(result.plugins).toContain(customPlugin)
      expect(result.plugins.length).toBe(builtinPlugins.length + 1)
    })

    it('CSS 变量优先级：用户 > 主题 > 默认', () => {
      const result = applyAdvancedCustomization({
        themeId: 'corporate',
        customCss: ':root { --report-primary: #custom; }',
      })
      expect(result.cssVariables['--report-primary']).toBe('#custom')
    })
  })

  describe('injectCssToHtml()', () => {
    it('包含 </head> 时插入到 head 之前', () => {
      const html = '<html><head></head><body>test</body></html>'
      const result = injectCssToHtml(html, '.test { color: red; }', { '--my-var': '#fff' })
      expect(result).toContain('<style id="report-advanced">')
      expect(result).toContain('--my-var')
      expect(result).toContain('.test')
      expect(result.indexOf('<style')).toBeLessThan(result.indexOf('</head>'))
    })

    it('包含 <head> 但无 </head> 时插入到 head 之后', () => {
      const html = '<html><head><body>test</body></html>'
      const result = injectCssToHtml(html, '.test { color: red; }', {})
      expect(result).toContain('<style id="report-advanced">')
    })

    it('无 head 时插入到开头', () => {
      const html = '<div>test</div>'
      const result = injectCssToHtml(html, '.test { color: red; }', {})
      expect(result).toContain('<style id="report-advanced">')
      expect(result.indexOf('<style')).toBe(0)
    })

    it('CSS 变量被注入到 :root 块', () => {
      const html = '<html><head></head><body></body></html>'
      const result = injectCssToHtml(html, '', { '--my-var': '#fff', '--my-size': '14px' })
      expect(result).toContain(':root {')
      expect(result).toContain('--my-var: #fff;')
      expect(result).toContain('--my-size: 14px;')
    })

    it('保留原始 HTML 内容', () => {
      const html = '<html><head></head><body><p>hello</p></body></html>'
      const result = injectCssToHtml(html, '.x{color:red}', {})
      expect(result).toContain('<p>hello</p>')
    })
  })
})
