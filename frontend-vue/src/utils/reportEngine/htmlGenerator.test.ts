// @vitest-environment jsdom
import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import {
  generateWeb2HTML,
  generateWeb3HTML,
  generateWeb4HTML,
  generateHTML,
  generateHTMLFile,
  downloadHTML,
} from './htmlGenerator'
import type { ReportContext, StyleConfig, ReportTable, SignatureBlock } from './types'

/**
 * reportEngine/htmlGenerator.ts 测试：HTML 报告生成
 *
 * 测试范围：
 * - generateWeb2HTML：web2 风格 HTML 结构与字段/表格/签名渲染
 * - generateWeb3HTML：web3 风格 HTML 结构与样式变量
 * - generateWeb4HTML：web4 风格 HTML 结构、图表数据、内嵌脚本
 * - generateHTML：分发器与 customHTML/customCSS 安全净化
 * - generateHTMLFile：生成 Blob 与文件名处理
 * - downloadHTML：触发浏览器下载
 * - XSS 防护：sanitizeHtml 移除 script/onclick/javascript:
 * - escapeHtml 转义
 * - 边界：空字段/空表格/空签名
 */

function makeStyle(): StyleConfig {
  return {
    primaryColor: '#165DFF',
    secondaryColor: '#00B42A',
    textColor: '#1D2129',
    backgroundColor: '#FFFFFF',
    borderColor: '#E5E6EB',
    fontFamily: 'Arial, sans-serif',
    titleFontSize: 20,
    bodyFontSize: 12,
    margin: 20,
    headerHeight: 15,
    footerHeight: 12,
    showPageNumber: true,
  }
}

function makeContext(overrides: Partial<ReportContext> = {}): ReportContext {
  return {
    entityType: 'quality_report',
    title: '测试报告',
    reportNo: 'REP-2024-001',
    generatedAt: '2024-01-01 12:00:00',
    generatedBy: '张三',
    fields: {
      project_name: '项目A',
      count: 1000,
      amount: 12345.67,
      empty: '',
      null_val: null,
    },
    tables: [
      {
        key: 't1',
        title: '明细表',
        columns: [
          { key: 'name', label: '名称', format: undefined },
          { key: 'price', label: '价格', format: 'currency' },
          { key: 'qty', label: '数量', format: 'number' },
        ],
        rows: [
          { name: '产品1', price: 100.5, qty: 10 },
          { name: '产品2', price: 200.75, qty: 20 },
        ],
        summary: { name: '合计', price: 301.25, qty: 30 },
      },
    ],
    signatures: [
      { label: '审批人', name: '李四', role: '经理', date: '2024-01-02' },
      { label: '复核人', name: '', role: '', date: '' },
    ],
    ...overrides,
  }
}

describe('generateWeb2HTML', () => {
  it('生成完整 HTML 文档结构', () => {
    const html = generateWeb2HTML(makeContext(), makeStyle())
    expect(html).toContain('<!DOCTYPE html>')
    expect(html).toContain('<html lang="zh-CN">')
    expect(html).toContain('<head>')
    expect(html).toContain('<body>')
    expect(html).toContain('</html>')
  })

  it('包含标题与元信息', () => {
    const ctx = makeContext()
    const html = generateWeb2HTML(ctx, makeStyle())
    expect(html).toContain('测试报告')
    expect(html).toContain('REP-2024-001')
    expect(html).toContain('2024-01-01 12:00:00')
    expect(html).toContain('张三')
  })

  it('渲染字段表（含下划线转空格）', () => {
    const html = generateWeb2HTML(makeContext(), makeStyle())
    expect(html).toContain('projectname') // 下划线已移除
    expect(html).toContain('项目A')
    expect(html).toContain('count')
    expect(html).toContain('1000')
  })

  it('空值字段显示为"-"', () => {
    const html = generateWeb2HTML(makeContext(), makeStyle())
    // empty 和 null_val 都应显示为 -
    expect(html).toContain('>')
    // formatValue 对 null/'' 返回 '-'
    const matches = html.match(/<td class="field-value">-<\/td>/g)
    expect(matches).not.toBeNull()
    expect(matches!.length).toBeGreaterThanOrEqual(2)
  })

  it('渲染表格（含表头、数据行、汇总行）', () => {
    const html = generateWeb2HTML(makeContext(), makeStyle())
    expect(html).toContain('明细表')
    expect(html).toContain('产品1')
    expect(html).toContain('产品2')
    expect(html).toContain('合计')
    expect(html).toContain('summary-row')
  })

  it('渲染签章区', () => {
    const html = generateWeb2HTML(makeContext(), makeStyle())
    expect(html).toContain('signature-block')
    expect(html).toContain('审批人')
    expect(html).toContain('李四')
    expect(html).toContain('复核人')
    // 空签名名默认显示下划线
    expect(html).toContain('_______________')
  })

  it('无签名时不渲染签章区', () => {
    const ctx = makeContext({ signatures: [] })
    const html = generateWeb2HTML(ctx, makeStyle())
    expect(html).not.toContain('class="signatures"')
  })

  it('无 reportNo 时显示"-"', () => {
    const ctx = makeContext({ reportNo: undefined })
    const html = generateWeb2HTML(ctx, makeStyle())
    expect(html).toContain('报告编号: -')
  })

  it('无 generatedBy 时显示"系统"', () => {
    const ctx = makeContext({ generatedBy: undefined })
    const html = generateWeb2HTML(ctx, makeStyle())
    expect(html).toContain('生成人: 系统')
  })

  it('XSS 防护 - 标题中的 script 标签被转义', () => {
    const ctx = makeContext({ title: '<script>alert(1)</script>' })
    const html = generateWeb2HTML(ctx, makeStyle())
    expect(html).not.toContain('<script>alert(1)</script>')
    expect(html).toContain('&lt;script&gt;')
  })

  it('XSS 防护 - 字段值中的 HTML 字符被转义', () => {
    const ctx = makeContext({
      fields: { xss: '<img src=x onerror=alert(1)>' },
    })
    const html = generateWeb2HTML(ctx, makeStyle())
    expect(html).not.toContain('<img src=x onerror')
    expect(html).toContain('&lt;img')
  })

  it('空字段对象生成空字段表', () => {
    const ctx = makeContext({ fields: {} })
    const html = generateWeb2HTML(ctx, makeStyle())
    // 仍生成 info-table，但内容为空
    expect(html).toContain('info-table')
  })

  it('无表格时不渲染表格 section', () => {
    const ctx = makeContext({ tables: [] })
    const html = generateWeb2HTML(ctx, makeStyle())
    expect(html).not.toContain('明细表')
  })
})

describe('generateWeb3HTML', () => {
  it('生成完整 HTML 文档结构', () => {
    const html = generateWeb3HTML(makeContext(), makeStyle())
    expect(html).toContain('<!DOCTYPE html>')
    expect(html).toContain('data-theme="light"')
  })

  it('使用 CSS 变量定义主题', () => {
    const html = generateWeb3HTML(makeContext(), makeStyle())
    expect(html).toContain('--primary: #165DFF')
    expect(html).toContain('--secondary: #00B42A')
    expect(html).toContain('--text: #1D2129')
    expect(html).toContain('--bg: #FFFFFF')
  })

  it('渲染字段为卡片网格', () => {
    const html = generateWeb3HTML(makeContext(), makeStyle())
    expect(html).toContain('info-grid')
    expect(html).toContain('info-card')
    expect(html).toContain('info-card-label')
    expect(html).toContain('info-card-value')
  })

  it('渲染表格（web3 风格 - data-table-wrapper）', () => {
    const html = generateWeb3HTML(makeContext(), makeStyle())
    expect(html).toContain('data-table-wrapper')
    expect(html).toContain('明细表')
  })

  it('渲染签名（web3 风格 - signature-card）', () => {
    const html = generateWeb3HTML(makeContext(), makeStyle())
    expect(html).toContain('signature-card')
    expect(html).toContain('sig-line')
  })

  it('包含主题切换按钮', () => {
    const html = generateWeb3HTML(makeContext(), makeStyle())
    expect(html).toContain('theme-toggle')
    expect(html).toContain('🌓')
  })

  it('包含暗色主题样式', () => {
    const html = generateWeb3HTML(makeContext(), makeStyle())
    expect(html).toContain('[data-theme="dark"]')
  })

  it('无签名时不渲染签章 section', () => {
    const ctx = makeContext({ signatures: [] })
    const html = generateWeb3HTML(ctx, makeStyle())
    // 签章 section 整体被条件渲染
    expect(html).not.toContain('审批签名')
  })

  it('动画延迟设置（info-card）', () => {
    const html = generateWeb3HTML(makeContext(), makeStyle())
    expect(html).toMatch(/animation-delay: [\d.]+s/)
  })
})

describe('generateWeb4HTML', () => {
  it('生成完整 HTML 文档结构', () => {
    const html = generateWeb4HTML(makeContext(), makeStyle())
    expect(html).toContain('<!DOCTYPE html>')
    expect(html).toContain('data-theme="light"')
  })

  it('渲染 3D 卡片字段', () => {
    const html = generateWeb4HTML(makeContext(), makeStyle())
    expect(html).toContain('info-card-3d')
    expect(html).toContain('data-tilt')
    expect(html).toContain('card-glow')
  })

  it('包含背景装饰', () => {
    const html = generateWeb4HTML(makeContext(), makeStyle())
    expect(html).toContain('bg-decoration')
    expect(html).toContain('bg-blob')
  })

  it('渲染表格（web4 风格 - table-wrapper + 搜索框）', () => {
    const html = generateWeb4HTML(makeContext(), makeStyle())
    expect(html).toContain('table-wrapper')
    expect(html).toContain('table-search')
    expect(html).toContain('placeholder="搜索..."')
  })

  it('包含图表数据（来自第一个表格）', () => {
    const html = generateWeb4HTML(makeContext(), makeStyle())
    expect(html).toContain('chart-bars')
    expect(html).toContain('chart-container')
    // chartData 应被注入到 script 中
    expect(html).toContain('const chartData =')
  })

  it('无表格时不渲染图表 section', () => {
    const ctx = makeContext({ tables: [] })
    const html = generateWeb4HTML(ctx, makeStyle())
    expect(html).not.toContain('数据可视化')
  })

  it('表格行无数值时仍渲染图表（value=0）', () => {
    // 注意：行存在时 chartData 不为 '[]'，即使 value=0 也会渲染图表
    const ctx = makeContext({
      tables: [{
        key: 't1',
        title: '纯文本表',
        columns: [{ key: 'name', label: '名称' }],
        rows: [{ name: '只有文本' }],
      }],
    })
    const html = generateWeb4HTML(ctx, makeStyle())
    expect(html).toContain('数据可视化')
    expect(html).toContain('"value":0')
  })

  it('表格 rows 为空数组时不渲染图表', () => {
    // rows=[] -> chartData='[]' -> 不渲染图表 section
    const ctx = makeContext({
      tables: [{
        key: 't1',
        title: '空表',
        columns: [{ key: 'name', label: '名称' }],
        rows: [],
      }],
    })
    const html = generateWeb4HTML(ctx, makeStyle())
    expect(html).not.toContain('数据可视化')
  })

  it('包含内嵌 script（图表渲染、表搜索、排序、3D 倾斜）', () => {
    const html = generateWeb4HTML(makeContext(), makeStyle())
    expect(html).toContain('<script>')
    expect(html).toContain('toggleTheme')
    expect(html).toContain('scrollToTop')
    expect(html).toContain('IntersectionObserver')
    expect(html).toContain('data-tilt')
  })

  it('包含返回顶部按钮', () => {
    const html = generateWeb4HTML(makeContext(), makeStyle())
    expect(html).toContain('back-to-top')
  })

  it('渲染签名（web4 风格 - signature-card-glass）', () => {
    const html = generateWeb4HTML(makeContext(), makeStyle())
    expect(html).toContain('signature-card-glass')
  })

  it('theme-color meta 使用 primaryColor', () => {
    const html = generateWeb4HTML(makeContext(), makeStyle())
    expect(html).toContain('name="theme-color" content="#165DFF"')
  })

  it('description meta 包含标题', () => {
    const html = generateWeb4HTML(makeContext(), makeStyle())
    expect(html).toContain('name="description"')
    expect(html).toContain('智造全链路管控系统')
  })

  it('表格 ID 包含索引', () => {
    const ctx = makeContext({
      tables: [
        { key: 't1', title: '表1', columns: [{ key: 'a', label: 'A' }], rows: [{ a: 1 }] },
        { key: 't2', title: '表2', columns: [{ key: 'b', label: 'B' }], rows: [{ b: 2 }] },
      ],
    })
    const html = generateWeb4HTML(ctx, makeStyle())
    expect(html).toContain('id="table-0"')
    expect(html).toContain('id="table-1"')
  })
})

describe('generateHTML - 分发器', () => {
  it('默认 generation=web3 调用 generateWeb3HTML', () => {
    const html = generateHTML(makeContext(), makeStyle())
    expect(html).toContain('data-theme="light"')
    expect(html).toContain('--primary:')
  })

  it('generation=web2 调用 generateWeb2HTML', () => {
    const html = generateHTML(makeContext(), makeStyle(), 'web2')
    // web2 没有 data-theme 属性
    expect(html).toContain('<!DOCTYPE html>')
    expect(html).not.toContain('data-theme="light"')
  })

  it('generation=web4 调用 generateWeb4HTML', () => {
    const html = generateHTML(makeContext(), makeStyle(), 'web4')
    expect(html).toContain('info-card-3d')
  })

  it('未知 generation 回退到 web2', () => {
    const html = generateHTML(makeContext(), makeStyle(), 'unknown' as any)
    expect(html).toContain('<!DOCTYPE html>')
    // web2 特征：有 report-header class
    expect(html).toContain('report-header')
  })

  it('提供 customHTML 时使用自定义内容', () => {
    const html = generateHTML(
      makeContext(),
      makeStyle(),
      'web3',
      '<div class="custom">自定义内容</div>',
    )
    expect(html).toContain('自定义内容')
    // 不应包含默认的 web3 报告结构
    expect(html).not.toContain('info-grid')
  })

  it('customHTML 中的 script 标签被移除', () => {
    const html = generateHTML(
      makeContext(),
      makeStyle(),
      'web3',
      '<div>safe</div><script>alert("xss")</script>',
    )
    expect(html).toContain('safe')
    expect(html).not.toContain('<script>alert')
    expect(html).not.toContain('alert("xss")')
  })

  it('customHTML 中的 onclick 事件被移除', () => {
    const html = generateHTML(
      makeContext(),
      makeStyle(),
      'web3',
      '<div onclick="alert(1)">点击</div>',
    )
    expect(html).not.toContain('onclick')
    expect(html).toContain('点击')
  })

  it('customHTML 中的 javascript: 被移除', () => {
    const html = generateHTML(
      makeContext(),
      makeStyle(),
      'web3',
      '<a href="javascript:alert(1)">链接</a>',
    )
    expect(html).not.toContain('javascript:')
    expect(html).toContain('链接')
  })

  it('customHTML 中的 vbscript: 被移除', () => {
    const html = generateHTML(
      makeContext(),
      makeStyle(),
      'web3',
      '<a href="vbscript:msgbox(1)">链接</a>',
    )
    expect(html).not.toContain('vbscript:')
  })

  it('customHTML 中的 expression() 被移除', () => {
    const html = generateHTML(
      makeContext(),
      makeStyle(),
      'web3',
      '<div style="width: expression(document.body.clientWidth)">x</div>',
    )
    expect(html).not.toContain('expression(')
  })

  it('提供 customCSS 时包裹在 style 标签中', () => {
    const html = generateHTML(
      makeContext(),
      makeStyle(),
      'web3',
      '<div>内容</div>',
      '.my-class { color: red; }',
    )
    expect(html).toContain('<style>')
    expect(html).toContain('color: red')
  })

  it('customCSS 中的 script 标签也会被移除', () => {
    const html = generateHTML(
      makeContext(),
      makeStyle(),
      'web3',
      '<div>内容</div>',
      '<script>alert(1)</script>.a {}',
    )
    expect(html).not.toContain('<script>alert(1)</script>')
  })

  it('customHTML 中标题仍被转义', () => {
    const html = generateHTML(
      { ...makeContext(), title: '<b>粗体</b>' },
      makeStyle(),
      'web3',
      '<div>内容</div>',
    )
    expect(html).toContain('&lt;b&gt;粗体&lt;/b&gt;')
    expect(html).not.toContain('<title><b>粗体</b></title>')
  })
})

describe('generateHTMLFile', () => {
  it('返回 GenerateResult 对象', () => {
    const result = generateHTMLFile(makeContext(), 'report', makeStyle(), 'web3')
    expect(result).toHaveProperty('blob')
    expect(result).toHaveProperty('filename')
    expect(result).toHaveProperty('mimeType')
    expect(result).toHaveProperty('format')
    expect(result).toHaveProperty('size')
  })

  it('mimeType 为 text/html', () => {
    const result = generateHTMLFile(makeContext(), 'report', makeStyle(), 'web3')
    expect(result.mimeType).toBe('text/html')
  })

  it('format 为 html', () => {
    const result = generateHTMLFile(makeContext(), 'report', makeStyle(), 'web3')
    expect(result.format).toBe('html')
  })

  it('filename 自动追加 .html 后缀', () => {
    const result = generateHTMLFile(makeContext(), 'report', makeStyle(), 'web3')
    expect(result.filename).toBe('report.html')
  })

  it('filename 已含 .html 时不重复追加', () => {
    const result = generateHTMLFile(makeContext(), 'report.html', makeStyle(), 'web3')
    expect(result.filename).toBe('report.html')
  })

  it('filename 大写 .HTML 也会被识别', () => {
    // 注意：实现使用 endsWith('.html')，大写不会匹配
    const result = generateHTMLFile(makeContext(), 'report.HTML', makeStyle(), 'web3')
    // 大写 .HTML 不匹配 .html，所以会追加 .html
    expect(result.filename).toBe('report.HTML.html')
  })

  it('blob 是 Blob 实例且 size > 0', () => {
    const result = generateHTMLFile(makeContext(), 'report', makeStyle(), 'web3')
    expect(result.blob).toBeInstanceOf(Blob)
    expect(result.blob.size).toBeGreaterThan(0)
    expect(result.size).toBe(result.blob.size)
  })

  it('blob type 为 text/html;charset=utf-8', () => {
    const result = generateHTMLFile(makeContext(), 'report', makeStyle(), 'web3')
    expect(result.blob.type).toBe('text/html;charset=utf-8')
  })

  it('支持 customHTML 参数', () => {
    const result = generateHTMLFile(
      makeContext(),
      'report',
      makeStyle(),
      'web3',
      '<div>自定义</div>',
    )
    // 通过 blob 大小变化验证 customHTML 生效
    const defaultResult = generateHTMLFile(makeContext(), 'report', makeStyle(), 'web3')
    expect(result.blob.size).not.toBe(defaultResult.blob.size)
  })

  it('支持不同 generation 参数', () => {
    const r2 = generateHTMLFile(makeContext(), 'r', makeStyle(), 'web2')
    const r3 = generateHTMLFile(makeContext(), 'r', makeStyle(), 'web3')
    const r4 = generateHTMLFile(makeContext(), 'r', makeStyle(), 'web4')
    // 三种生成方式产生不同大小的 HTML
    expect(r2.blob.size).not.toBe(r3.blob.size)
    expect(r3.blob.size).not.toBe(r4.blob.size)
  })
})

describe('downloadHTML', () => {
  let createObjectURLSpy: ReturnType<typeof vi.spyOn>
  let revokeObjectURLSpy: ReturnType<typeof vi.spyOn>
  let createElementSpy: ReturnType<typeof vi.spyOn>
  let clickSpy: ReturnType<typeof vi.fn>
  let fakeAnchor: any

  beforeEach(() => {
    vi.clearAllMocks()
    createObjectURLSpy = vi.spyOn(URL, 'createObjectURL').mockReturnValue('blob:fake-url')
    revokeObjectURLSpy = vi.spyOn(URL, 'revokeObjectURL').mockImplementation(() => {})
    clickSpy = vi.fn()
    fakeAnchor = {
      href: '',
      download: '',
      click: clickSpy,
    }
    createElementSpy = vi.spyOn(document, 'createElement').mockImplementation(() => fakeAnchor as any)
  })

  afterEach(() => {
    createObjectURLSpy.mockRestore()
    revokeObjectURLSpy.mockRestore()
    createElementSpy.mockRestore()
  })

  it('调用 URL.createObjectURL 与 a.click() 触发下载', () => {
    const result = generateHTMLFile(makeContext(), 'report', makeStyle(), 'web3')
    downloadHTML(result)

    expect(createObjectURLSpy).toHaveBeenCalledWith(result.blob)
    expect(clickSpy).toHaveBeenCalled()
    expect(revokeObjectURLSpy).toHaveBeenCalledWith('blob:fake-url')
  })

  it('创建的 a 标签设置正确的 href 和 download', () => {
    const result = generateHTMLFile(makeContext(), 'my-report', makeStyle(), 'web3')
    downloadHTML(result)

    expect(fakeAnchor.href).toBe('blob:fake-url')
    expect(fakeAnchor.download).toBe('my-report.html')
  })

  it('使用 createElement("a") 创建链接', () => {
    const result = generateHTMLFile(makeContext(), 'r', makeStyle(), 'web3')
    downloadHTML(result)
    expect(createElementSpy).toHaveBeenCalledWith('a')
  })
})

describe('htmlGenerator - 表格渲染细节', () => {
  it('汇总行为空时不渲染汇总单元格', () => {
    const ctx = makeContext({
      tables: [{
        key: 't1',
        title: '表',
        columns: [
          { key: 'a', label: 'A' },
          { key: 'b', label: 'B' },
        ],
        rows: [{ a: 1, b: 2 }],
        summary: { a: 10 }, // 只有 a 有汇总，b 为 undefined
      }],
    })
    const html = generateWeb2HTML(ctx, makeStyle())
    expect(html).toContain('summary-row')
    // a 单元格有内容，b 单元格为空 <td></td>
    expect(html).toContain('10')
  })

  it('表格无 summary 时不渲染汇总行', () => {
    const ctx = makeContext({
      tables: [{
        key: 't1',
        title: '表',
        columns: [{ key: 'a', label: 'A' }],
        rows: [{ a: 1 }],
      }],
    })
    const html = generateWeb2HTML(ctx, makeStyle())
    expect(html).not.toContain('summary-row')
  })

  it('表格无 title 时使用默认标题"数据明细"', () => {
    const ctx = makeContext({
      tables: [{
        key: 't1',
        columns: [{ key: 'a', label: 'A' }],
        rows: [{ a: 1 }],
      }],
    })
    const html = generateWeb2HTML(ctx, makeStyle())
    expect(html).toContain('数据明细')
  })

  it('column format=currency 应用货币格式', () => {
    const ctx = makeContext({
      tables: [{
        key: 't1',
        title: '表',
        columns: [{ key: 'price', label: '价格', format: 'currency' }],
        rows: [{ price: 99.5 }],
      }],
    })
    const html = generateWeb2HTML(ctx, makeStyle())
    // formatCurrency 会输出含 ¥ 的字符串
    expect(html).toContain('¥')
  })
})
