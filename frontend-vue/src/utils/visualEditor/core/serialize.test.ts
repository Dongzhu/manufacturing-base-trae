import { describe, expect, it } from 'vitest'
import {
  escapeHtml,
  isSafeUrl,
  sanitizeStyle,
  sanitizeClassName,
  toJSON,
  fromJSON,
  toHTML,
  toTemplateHTML,
} from './serialize'
import type { EditorDocument } from './types'
function createTestDoc() : EditorDocument {
  const rootId = 'root-test'
  return {
    id: 'doc-test',
    type: 'document',
    nodes: {
      [rootId]: {
        id: rootId,
        type: 'doc',
        parentId: null,
        index: 'n0',
        props: {},
        children: ['p1'],
      },
      p1: {
        id: 'p1',
        type: 'paragraph',
        parentId: rootId,
        index: 'n1',
        props: { text: 'Hello World' },
        children: [],
      },
    },
    rootId,
    meta: { title: 'Test', background: '#ffffff', zoom: 1, scrollX: 0, scrollY: 0 },
  }
}

describe('escapeHtml', () => {
  it('转义 HTML 特殊字符', () => {
    const input = '<div class="test">Hello & World</div>'
    const result = escapeHtml(input)
    expect(result).toBe('&lt;div class=&quot;test&quot;&gt;Hello &amp; World&lt;/div&gt;')
  })

  it('转义单引号', () => {
    expect(escapeHtml("it's a test")).toBe('it&#39;s a test')
  })

  it('null 返回空字符串', () => {
    expect(escapeHtml(null)).toBe('')
  })

  it('undefined 返回空字符串', () => {
    expect(escapeHtml(undefined)).toBe('')
  })

  it('数字转换为字符串', () => {
    expect(escapeHtml(42)).toBe('42')
  })

  it('对象转换为字符串', () => {
    expect(escapeHtml({ key: 'value' })).toBe('[object Object]')
  })
})

describe('isSafeUrl', () => {
  it('允许 http:// 协议', () => {
    expect(isSafeUrl('http://example.com')).toBe(true)
  })

  it('允许 https:// 协议', () => {
    expect(isSafeUrl('https://example.com')).toBe(true)
  })

  it('允许相对路径', () => {
    expect(isSafeUrl('/path/to/resource')).toBe(true)
  })

  it('允许锚点链接', () => {
    expect(isSafeUrl('#section')).toBe(true)
  })

  it('允许 data:image/ 协议', () => {
    expect(isSafeUrl('data:image/png;base64,abc')).toBe(true)
  })

  it('拒绝 javascript: 协议', () => {
    expect(isSafeUrl('javascript:alert(1)')).toBe(false)
  })

  it('拒绝 vbscript: 协议', () => {
    expect(isSafeUrl('vbscript:alert(1)')).toBe(false)
  })

  it('拒绝 data:text/html 协议', () => {
    expect(isSafeUrl('data:text/html,<script>alert(1)</script>')).toBe(false)
  })

  it('空字符串返回 false', () => {
    expect(isSafeUrl('')).toBe(false)
  })

  it('trim 处理前后空格', () => {
    expect(isSafeUrl('  https://example.com  ')).toBe(true)
  })

  it('大小写不敏感', () => {
    expect(isSafeUrl('HTTPS://EXAMPLE.COM')).toBe(true)
  })
})

describe('sanitizeStyle', () => {
  it('移除 javascript: 伪协议', () => {
    const input = 'background: url(javascript:alert(1));'
    const result = sanitizeStyle(input)
    expect(result).not.toContain('javascript:')
  })

  it('移除 expression()', () => {
    const input = 'width: expression(alert(1));'
    const result = sanitizeStyle(input)
    expect(result).not.toContain('expression')
  })

  it('移除 @import', () => {
    const input = '@import url(evil.css);'
    const result = sanitizeStyle(input)
    expect(result).not.toContain('@import')
  })

  it('移除 behavior:', () => {
    const input = 'behavior: url(ie.htc);'
    const result = sanitizeStyle(input)
    expect(result).not.toContain('behavior')
  })

  it('正常样式保持不变', () => {
    const input = 'color: red; font-size: 14px; margin: 10px;'
    expect(sanitizeStyle(input)).toBe(input)
  })

  it('空字符串返回空字符串', () => {
    expect(sanitizeStyle('')).toBe('')
  })
})

describe('sanitizeClassName', () => {
  it('移除非字母数字字符', () => {
    const input = 'class-name_test!@#$%^&*()'
    const result = sanitizeClassName(input)
    expect(result).toBe('class-name_test')
  })

  it('允许连字符和下划线', () => {
    const input = 'my-class_name'
    expect(sanitizeClassName(input)).toBe(input)
  })

  it('允许空格', () => {
    const input = 'class1 class2'
    expect(sanitizeClassName(input)).toBe(input)
  })

  it('空字符串返回空字符串', () => {
    expect(sanitizeClassName('')).toBe('')
  })

  it('纯特殊字符返回空字符串', () => {
    expect(sanitizeClassName('!@#$%')).toBe('')
  })
})

describe('toJSON', () => {
  it('序列化文档为 JSON', () => {
    const doc = createTestDoc()
    const json = toJSON(doc)
    const parsed = JSON.parse(json)
    expect(parsed.version).toBe('1.0')
    expect(parsed.type).toBe('document')
    expect(parsed.document.id).toBe('doc-test')
  })

  it('包含文档完整结构', () => {
    const doc = createTestDoc()
    const json = toJSON(doc)
    const parsed = JSON.parse(json)
    expect(parsed.document.nodes).toHaveProperty('root-test')
    expect(parsed.document.nodes).toHaveProperty('p1')
    expect(parsed.document.rootId).toBe('root-test')
  })
})

describe('fromJSON', () => {
  it('从 JSON 解析文档', () => {
    const doc = createTestDoc()
    const json = toJSON(doc)
    const parsed = fromJSON(json)
    expect(parsed.id).toBe('doc-test')
    expect(parsed.type).toBe('document')
    expect(parsed.rootId).toBe('root-test')
  })

  it('保留节点数据', () => {
    const doc = createTestDoc()
    const json = toJSON(doc)
    const parsed = fromJSON(json)
    expect(parsed.nodes['p1'].props.text).toBe('Hello World')
  })
})

describe('toHTML', () => {
  it('生成 HTML 字符串', () => {
    const doc = createTestDoc()
    const html = toHTML(doc)
    expect(typeof html).toBe('string')
    expect(html).toContain('ve:doc')
    expect(html).toContain('ve:paragraph')
  })

  it('包含节点注释', () => {
    const doc = createTestDoc()
    const html = toHTML(doc)
    expect(html).toContain('<!-- ve:')
    expect(html).toContain('<!-- /ve:')
  })

  it('转义文本内容', () => {
    const doc = createTestDoc()
    doc.nodes['p1'].props.text = '<script>alert(1)</script>'
    const html = toHTML(doc)
    expect(html).toContain('&lt;script&gt;alert(1)&lt;/script&gt;')
  })
})

describe('toTemplateHTML', () => {
  it('生成不含 ve 注释的 HTML', () => {
    const doc = createTestDoc()
    const html = toTemplateHTML(doc)
    expect(html).not.toContain('<!-- ve:')
    expect(html).not.toContain('<!-- /ve:')
  })

  it('生成干净的 HTML', () => {
    const doc = createTestDoc()
    const html = toTemplateHTML(doc)
    expect(html).toContain('<p>')
    expect(html).toContain('Hello World')
  })
})

describe('安全边界情况', () => {
  it('防止 XSS 注入 - script 标签', () => {
    const doc = createTestDoc()
    doc.nodes['p1'].props.text = '<script>alert("XSS")</script>'
    const html = toHTML(doc)
    expect(html).toContain('&lt;script&gt;')
    expect(html).toContain('&lt;/script&gt;')
  })

  it('防止 XSS 注入 - onload 属性', () => {
    const doc = createTestDoc()
    doc.nodes['p1'].props = { text: '<img src=x onerror=alert(1)>'}
    const html = toHTML(doc)
    expect(html).toContain('&lt;img')
    expect(html).toContain('onerror=alert(1)')
  })

  it('防止 XSS 注入 - javascript URL', () => {
    const doc = createTestDoc()
    doc.nodes['p1'].props = { text: '<a href="javascript:alert(1)">Click</a>'}
    const html = toHTML(doc)
    expect(html).toContain('&lt;a')
  })

  it('模板变量输出为 Go template 语法', () => {
    const rootId = 'root-test'
const doc : EditorDocument = {
      id: 'doc-test',
      type: 'document',
      nodes: {
        [rootId]: {
          id: rootId,
          type: 'doc',
          parentId: null,
          index: 'n0',
          props: {},
          children: ['v1'],
        },
        v1: {
          id: 'v1',
          type: 'templateVar',
          parentId: rootId,
          index: 'n1',
          props: { field: 'OrderNo', prefix: '订单: ', suffix: ''},
          children: [],
        },
      },
      rootId,
      meta: { title: 'Test', background: '#ffffff', zoom: 1, scrollX: 0, scrollY: 0 },
    }
    const html = toHTML(doc)
    expect(html).toContain('{{.OrderNo}}')
  })
})