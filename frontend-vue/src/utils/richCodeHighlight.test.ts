import { describe, expect, it } from 'vitest'
import {
  highlight,
  extractTemplateVariables,
  CODE_SNIPPETS,
  CSS_THEMES,
  type HighlightLanguage,
} from './richCodeHighlight'

describe('richCodeHighlight', () => {
  describe('highlight 基础行为', () => {
    it('空字符串返回空', () => {
      expect(highlight('')).toBe('')
      expect(highlight('', 'html')).toBe('')
      expect(highlight('', 'css')).toBe('')
      expect(highlight('', 'js')).toBe('')
    })

    it('默认语言为 html', () => {
      const result = highlight('<div>test</div>')
      expect(result).toContain('token-tag')
    })

    it('纯文本原样 escape', () => {
      const result = highlight('hello & world <test>', 'html')
      expect(result).toContain('&amp;')
      expect(result).toContain('&lt;')
      expect(result).toContain('&gt;')
    })

    it('永不抛异常 - 任意输入都安全', () => {
      const inputs = [null, undefined, '<>]]//**/', '\\', '\x00', '\n\r\t']
      for (const input of inputs) {
        expect(() => highlight(input as any, 'html')).not.toThrow()
        expect(() => highlight(input as any, 'css')).not.toThrow()
        expect(() => highlight(input as any, 'js')).not.toThrow()
      }
    })
  })

  describe('HTML 高亮', () => {
    it('识别标签名', () => {
      const result = highlight('<div></div>', 'html')
      expect(result).toContain('<span class="token-tag">div</span>')
      expect(result).toContain('&lt;')
      expect(result).toContain('&gt;')
    })

    it('识别自闭合标签', () => {
      const result = highlight('<img src="test.png" />', 'html')
      expect(result).toContain('token-tag')
      expect(result).toContain('img')
      expect(result).toContain('token-attr')
      expect(result).toContain('src')
      expect(result).toContain('token-string')
      expect(result).toContain('test.png')
    })

    it('识别属性名和字符串值', () => {
      const result = highlight('<div class="foo" id=\'bar\'>', 'html')
      expect(result).toContain('<span class="token-attr">class</span>')
      expect(result).toContain('<span class="token-attr">id</span>')
      expect(result).toContain('token-string')
      expect(result).toContain('foo')
      expect(result).toContain('bar')
    })

    it('识别 HTML 注释', () => {
      const result = highlight('<!-- comment -->', 'html')
      expect(result).toContain('token-comment')
      expect(result).toContain('comment')
    })

    it('识别未闭合注释（容错）', () => {
      const result = highlight('<!-- unclosed comment', 'html')
      expect(result).toContain('token-comment')
    })

    it('未闭合标签（无闭合 >）按文本处理', () => {
      const result = highlight('<div class="test"', 'html')
      expect(result).toContain('&lt;')
      expect(result).toContain('div')
    })

    it('文本内容中的模板变量', () => {
      const result = highlight('hello {{ Name }} world', 'html')
      expect(result).toContain('token-var')
      expect(result).toContain('{{ Name }}')
    })

    it('属性值中的模板变量', () => {
      const result = highlight('<div class="{{ .Class }}">', 'html')
      expect(result).toContain('token-var')
      expect(result).toContain('{{ .Class }}')
    })
  })

  describe('CSS 高亮', () => {
    it('识别选择器和属性', () => {
      const result = highlight('body { color: red; }', 'css')
      expect(result).toContain('token-keyword')
      expect(result).toContain('body')
      expect(result).toContain('token-attr')
      expect(result).toContain('color')
    })

    it('识别数值和单位', () => {
      const result = highlight('div { width: 100px; margin: 1.5em; }', 'css')
      expect(result).toContain('token-number')
      expect(result).toContain('100px')
      expect(result).toContain('1.5em')
    })

    it('识别颜色值', () => {
      const result = highlight('div { color: #fff; background: #1a2b3c; }', 'css')
      expect(result).toContain('token-number')
    })

    it('识别字符串', () => {
      const result = highlight('div { content: "hello"; }', 'css')
      expect(result).toContain('token-string')
      expect(result).toContain('hello')
    })

    it('识别单行字符串中的转义', () => {
      const result = highlight('div { content: "he\\"llo"; }', 'css')
      expect(result).toContain('token-string')
    })

    it('识别 CSS 注释', () => {
      const result = highlight('/* comment */ body { }', 'css')
      expect(result).toContain('token-comment')
      expect(result).toContain('comment')
    })

    it('未闭合注释（容错）', () => {
      const result = highlight('/* unclosed', 'css')
      expect(result).toContain('token-comment')
    })

    it('嵌套大括号处理', () => {
      const result = highlight('@media (max-width: 600px) { div { color: red; } }', 'css')
      expect(result).toContain('token-keyword')
      expect(result).toContain('token-attr')
    })

    it('百分比单位识别', () => {
      const result = highlight('div { width: 50%; }', 'css')
      expect(result).toContain('token-number')
      expect(result).toContain('50')
      expect(result).toContain('%')
    })

    it('无声明的规则块不崩溃', () => {
      expect(() => highlight('div { }', 'css')).not.toThrow()
      expect(() => highlight('div { ; }', 'css')).not.toThrow()
    })
  })

  describe('JavaScript 高亮', () => {
    it('识别关键字', () => {
      const result = highlight('const x = 1', 'js')
      expect(result).toContain('token-keyword')
      expect(result).toContain('const')
    })

    it('识别字符串（双引号）', () => {
      const result = highlight('const s = "hello world"', 'js')
      expect(result).toContain('token-string')
      expect(result).toContain('hello world')
    })

    it('识别字符串（单引号）', () => {
      const result = highlight("const s = 'hello'", 'js')
      expect(result).toContain('token-string')
      expect(result).toContain('hello')
    })

    it('识别模板字符串', () => {
      const result = highlight('const s = `template`', 'js')
      expect(result).toContain('token-string')
      expect(result).toContain('template')
    })

    it('识别数字', () => {
      const result = highlight('const n = 123', 'js')
      expect(result).toContain('token-number')
      expect(result).toContain('123')
    })

    it('识别小数', () => {
      const result = highlight('const n = 3.14', 'js')
      expect(result).toContain('token-number')
      expect(result).toContain('3.14')
    })

    it('识别单行注释', () => {
      const result = highlight('// single line', 'js')
      expect(result).toContain('token-comment')
      expect(result).toContain('single line')
    })

    it('识别多行注释', () => {
      const result = highlight('/* multi\nline */', 'js')
      expect(result).toContain('token-comment')
    })

    it('未闭合字符串（容错）', () => {
      expect(() => highlight('const s = "unclosed', 'js')).not.toThrow()
    })

    it('关键字边界：非关键字标识符不高亮', () => {
      const result = highlight('myVar functionName', 'js')
      const keywordCount = (result.match(/token-keyword/g) || []).length
      expect(keywordCount).toBe(0)
    })

    it('字符串中的转义字符处理', () => {
      const result = highlight('const s = "he\\"llo"', 'js')
      expect(result).toContain('token-string')
    })

    it('模板字符串中的模板变量', () => {
      const result = highlight('const s = `{{ .Value }}`', 'js')
      expect(result).toContain('token-var')
    })

    it('代码中的模板变量', () => {
      const result = highlight('let x = {% expr %};', 'js')
      expect(result).toContain('token-var')
    })
  })

  describe('extractTemplateVariables', () => {
    it('抽取双花括号变量', () => {
      const result = extractTemplateVariables('hello {{ Name }} world {{ .Value }}')
      expect(result).toContain('Name')
      expect(result).toContain('.Value')
    })

    it('抽取百分号模板变量', () => {
      const result = extractTemplateVariables('{% if x %} content {% endif %}')
      expect(result.length).toBeGreaterThan(0)
    })

    it('空字符串返回空数组', () => {
      expect(extractTemplateVariables('')).toEqual([])
    })

    it('无变量返回空数组', () => {
      expect(extractTemplateVariables('no variables here')).toEqual([])
    })

    it('变量名含点号和连字符', () => {
      const result = extractTemplateVariables('{{ user.name }} {{ item-id }}')
      expect(result).toContain('user.name')
      expect(result).toContain('item-id')
    })

    it('变量名前后空白不影响提取', () => {
      const result = extractTemplateVariables('{{  Name  }}')
      expect(result).toContain('Name')
    })

    it('多个变量按顺序返回', () => {
      const result = extractTemplateVariables('{{ A }} {{ B }} {{ C }}')
      expect(result).toEqual(['A', 'B', 'C'])
    })
  })

  describe('CODE_SNIPPETS 完整性', () => {
    it('所有片段具有必需字段', () => {
      for (const snippet of CODE_SNIPPETS) {
        expect(snippet.id).toBeTruthy()
        expect(snippet.label).toBeTruthy()
        expect(snippet.description).toBeTruthy()
        expect(snippet.category).toBeTruthy()
        expect(snippet.html).toBeTruthy()
        expect(['structure', 'content', 'media', 'meta']).toContain(snippet.category)
      }
    })

    it('片段 ID 唯一', () => {
      const ids = CODE_SNIPPETS.map((s) => s.id)
      const unique = new Set(ids)
      expect(unique.size).toBe(ids.length)
    })

    it('所有分类至少有一个片段', () => {
      const categories = new Set(CODE_SNIPPETS.map((s) => s.category))
      expect(categories.has('structure')).toBe(true)
      expect(categories.has('content')).toBe(true)
      expect(categories.has('media')).toBe(true)
      expect(categories.has('meta')).toBe(true)
    })
  })

  describe('CSS_THEMES 完整性', () => {
    it('所有主题具有必需字段', () => {
      for (const theme of CSS_THEMES) {
        expect(theme.id).toBeTruthy()
        expect(theme.name).toBeTruthy()
        expect(theme.description).toBeTruthy()
        expect(theme.css).toBeTruthy()
      }
    })

    it('主题 ID 唯一', () => {
      const ids = CSS_THEMES.map((t) => t.id)
      const unique = new Set(ids)
      expect(unique.size).toBe(ids.length)
    })

    it('包含 default 主题', () => {
      expect(CSS_THEMES.some((t) => t.id === 'default')).toBe(true)
    })
  })

  describe('安全性 - XSS 防护', () => {
    it('HTML 模式中转义 <script> 标签内容', () => {
      const result = highlight('<script>alert(1)</script>', 'html')
      expect(result).not.toContain('<script>')
      expect(result).toContain('&lt;')
      expect(result).toContain('&gt;')
      expect(result).toContain('alert(1)')
    })

    it('CSS 模式中转义特殊字符', () => {
      const result = highlight('body { content: "<b>xss</b>"; }', 'css')
      expect(result).not.toContain('<b>')
      expect(result).toContain('&lt;b&gt;')
    })

    it('JS 模式中转义 HTML 特殊字符', () => {
      const result = highlight('const x = "<img src=x onerror=alert(1)>"', 'js')
      expect(result).not.toContain('<img')
      expect(result).toContain('&lt;img')
    })
  })

  describe('边界与极端情况', () => {
    it('超长输入不崩溃', () => {
      const longHtml = '<div>' + 'a'.repeat(10000) + '</div>'
      expect(() => highlight(longHtml, 'html')).not.toThrow()
    })

    it('全是特殊字符的输入', () => {
      expect(() => highlight('<<<>>>""\'\'{{}}', 'html')).not.toThrow()
      expect(() => highlight('{{{}}}', 'html')).not.toThrow()
    })

    it('Unicode 字符处理', () => {
      const result = highlight('<div>中文 测试 🎉</div>', 'html')
      expect(result).toContain('中文')
      expect(result).toContain('🎉')
    })

    it('三种语言对同一输入均有输出', () => {
      const input = 'hello {{ Var }} "test" /* comment */ 123'
const langs : HighlightLanguage[] = ['html', 'css', 'js']
      for (const lang of langs) {
        const result = highlight(input, lang)
        expect(result).toBeTruthy()
        expect(typeof result).toBe('string')
      }
    })
  })
})
