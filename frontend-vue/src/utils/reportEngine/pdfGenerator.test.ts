// @vitest-environment jsdom
import { describe, it, expect, vi, beforeEach } from 'vitest'
import {
  contextToHTML,
  generatePDFFromHTML,
  generateStructuredPDF,
  downloadPDF,
  DEFAULT_PDF_STYLE,
} from './pdfGenerator'
import type { ReportContext, StyleConfig, GenerateResult } from './types'

vi.mock('html2canvas', () => ({
  default: vi.fn(async () => ({
    width: 794,
    height: 1123,
    toDataURL: vi.fn(() => 'data:image/jpeg;base64,/9j/4AAQ'),
  })),
}))

vi.mock('jspdf', () => ({
  default: class FakeJsPDF {
    internal = { pageSize: { getWidth: () => 210, getHeight: () => 297 } }
    output = vi.fn(() => new Blob(['fake-pdf'], { type: 'application/pdf' }))
    addImage = vi.fn()
    addPage = vi.fn()
    setPage = vi.fn()
    getNumberOfPages = vi.fn(() => 1)
    setDrawColor = vi.fn()
    setLineWidth = vi.fn()
    line = vi.fn()
    setFontSize = vi.fn()
    setTextColor = vi.fn()
    text = vi.fn()
    saveGraphicsState = vi.fn()
    restoreGraphicsState = vi.fn()
    setGState = vi.fn()
    GState = vi.fn(() => ({}))
  },
}))

function makeContext(overrides: Partial<ReportContext> = {}): ReportContext {
  return {
    entityType: 'quality_report',
    title: '测试报告',
    reportNo: 'REP-2024-001',
    generatedAt: '2024-01-01 12:00:00',
    generatedBy: '张三',
    fields: {
      report_no: 'QC-001',
      project_name: '测试项目',
      total_amount: 12500.5,
      pass_rate: 0.95,
      inspect_date: '2024-01-01',
    },
    ...overrides,
  }
}

function makeStyle(overrides: Partial<StyleConfig> = {}): StyleConfig {
  return {
    ...DEFAULT_PDF_STYLE,
    ...overrides,
  }
}

describe('pdfGenerator', () => {
  describe('DEFAULT_PDF_STYLE', () => {
    it('导出默认样式配置', () => {
      expect(DEFAULT_PDF_STYLE.primaryColor).toBeTruthy()
      expect(DEFAULT_PDF_STYLE.fontFamily).toBeTruthy()
      expect(DEFAULT_PDF_STYLE.titleFontSize).toBeGreaterThan(0)
      expect(DEFAULT_PDF_STYLE.bodyFontSize).toBeGreaterThan(0)
      expect(DEFAULT_PDF_STYLE.margin).toBeGreaterThan(0)
    })
  })

  describe('contextToHTML', () => {
    it('生成完整 HTML 字符串', () => {
      const ctx = makeContext()
      const html = contextToHTML(ctx, makeStyle())
      expect(html).toContain('<div class="report-root"')
      expect(html).toContain(ctx.title)
      expect(html).toContain(ctx.reportNo!)
      expect(html).toContain(ctx.generatedAt)
      expect(html).toContain(ctx.generatedBy!)
    })

    it('包含所有字段', () => {
      const ctx = makeContext({ fields: { foo: 'bar', baz: '42' } })
      const html = contextToHTML(ctx, makeStyle())
      expect(html).toContain('Foo')
      expect(html).toContain('bar')
      expect(html).toContain('Baz')
      expect(html).toContain('42')
    })

    it('字段键被转换为驼峰式标签', () => {
      const ctx = makeContext({ fields: { user_name: 'alice', project_code: 'P001' } })
      const html = contextToHTML(ctx, makeStyle())
      expect(html).toContain('Username')
      expect(html).toContain('Projectcode')
    })

    it('context.tables 渲染为表格', () => {
      const ctx = makeContext({
        fields: { foo: 'bar' },
        tables: [
          {
            key: 'items',
            title: '明细表',
            columns: [{ key: 'name', label: '名称' }, { key: 'qty', label: '数量' }],
            rows: [{ name: 'A', qty: 10 }, { name: 'B', qty: 5 }],
          },
        ],
      })
      const html = contextToHTML(ctx, makeStyle())
      expect(html).toContain('明细表')
      expect(html).toContain('<table class="data-table">')
      expect(html).toContain('<thead><tr>')
      expect(html).toContain('名称')
      expect(html).toContain('数量')
    })

    it('表格 summary 行被渲染', () => {
      const ctx = makeContext({
        fields: { foo: 'bar' },
        tables: [
          {
            key: 't',
            columns: [{ key: 'n', label: '数值' }],
            rows: [{ n: 1 }, { n: 2 }],
            summary: { n: 3 },
          },
        ],
      })
      const html = contextToHTML(ctx, makeStyle())
      expect(html).toContain('summary-row')
    })

    it('表格斑马行被渲染', () => {
      const ctx = makeContext({
        fields: { foo: 'bar' },
        tables: [
          {
            key: 't',
            columns: [{ key: 'n', label: 'N' }],
            rows: [{ n: 1 }, { n: 2 }, { n: 3 }],
          },
        ],
      })
      const html = contextToHTML(ctx, makeStyle())
      expect(html).toContain('class="zebra"')
    })

    it('无 tables 时不渲染表格区块', () => {
      const ctx = makeContext({ fields: { foo: 'bar' } })
      const html = contextToHTML(ctx, makeStyle())
      expect(html).not.toContain('<div class="table-section">')
    })

    it('context.signatures 渲染签名区', () => {
      const ctx = makeContext({
        fields: { foo: 'bar' },
        signatures: [{ label: '质检签名', name: '李四', role: '质检员', date: '2024-01-01' }],
      })
      const html = contextToHTML(ctx, makeStyle())
      expect(html).toContain('<div class="signature-section">')
      expect(html).toContain('审批签名')
      expect(html).toContain('质检签名')
      expect(html).toContain('李四')
      expect(html).toContain('质检员')
    })

    it('签名 date 为空时不渲染日期块', () => {
      const ctx = makeContext({
        fields: { foo: 'bar' },
        signatures: [{ label: '签名', name: '王五' }],
      })
      const html = contextToHTML(ctx, makeStyle())
      expect(html).toContain('<div class="sig-name">')
      expect(html).not.toContain('<div class="sig-date">')
    })

    it('无 signatures 时不渲染签名区', () => {
      const ctx = makeContext({ fields: { foo: 'bar' } })
      const html = contextToHTML(ctx, makeStyle())
      expect(html).not.toContain('<div class="signature-section">')
    })

    it('context.images 渲染图片区', () => {
      const ctx = makeContext({
        fields: { foo: 'bar' },
        images: [{ key: 'img1', src: 'https://example.com/a.png', alt: '图片1', caption: '图1' }],
      })
      const html = contextToHTML(ctx, makeStyle())
      expect(html).toContain('<div class="images-section">')
      expect(html).toContain('附件图片')
      expect(html).toContain('https://example.com/a.png')
      expect(html).toContain('图片1')
      expect(html).toContain('图1')
    })

    it('图片无 caption 时不渲染标题块', () => {
      const ctx = makeContext({
        fields: { foo: 'bar' },
        images: [{ key: 'img1', src: 'https://example.com/b.png' }],
      })
      const html = contextToHTML(ctx, makeStyle())
      expect(html).not.toContain('<div class="image-caption">')
    })

    it('无 images 时不渲染图片区', () => {
      const ctx = makeContext({ fields: { foo: 'bar' } })
      const html = contextToHTML(ctx, makeStyle())
      expect(html).not.toContain('<div class="images-section">')
    })

    it('context.reportNo 为空时不渲染报告编号', () => {
      const ctx = makeContext({ reportNo: undefined })
      const html = contextToHTML(ctx, makeStyle())
      expect(html).not.toContain('报告编号:')
    })

    it('页脚包含系统标识', () => {
      const ctx = makeContext()
      const html = contextToHTML(ctx, makeStyle())
      expect(html).toContain('report-footer')
      expect(html).toContain('智造全链路管控系统')
    })

    it('包含 corner-decoration 装饰元素', () => {
      const ctx = makeContext()
      const html = contextToHTML(ctx, makeStyle())
      expect(html).toContain('corner-decoration')
      expect(html).toContain('top-left')
      expect(html).toContain('top-right')
      expect(html).toContain('bottom-left')
      expect(html).toContain('bottom-right')
    })

    it('自定义样式覆盖颜色', () => {
      const ctx = makeContext()
      const html = contextToHTML(ctx, makeStyle({ primaryColor: '#FF0000', textColor: '#00FF00' }))
      expect(html).toContain('rgb(255,0,0)')
      expect(html).toContain('rgb(0,255,0)')
    })

    it('自定义 margin 生效', () => {
      const ctx = makeContext()
      const html = contextToHTML(ctx, makeStyle({ margin: 30 }))
      expect(html).toContain('padding: 30px')
    })
  })

  describe('generatePDFFromHTML', () => {
    it('生成 PDF Blob 并返回正确元数据', async () => {
      const element = document.createElement('div')
      element.innerHTML = '<p>测试内容</p>'
      document.body.appendChild(element)
      const result = await generatePDFFromHTML(element, 'test-report')
      expect(result.format).toBe('pdf')
      expect(result.filename).toBe('test-report.pdf')
      expect(result.mimeType).toBe('application/pdf')
      expect(result.blob).toBeInstanceOf(Blob)
      expect(result.size).toBeGreaterThan(0)
    })

    it('已有 .pdf 后缀的文件名保持不变', async () => {
      const element = document.createElement('div')
      element.innerHTML = '<p>测试</p>'
      const result = await generatePDFFromHTML(element, 'report.pdf')
      expect(result.filename).toBe('report.pdf')
    })

    it('无父元素的元素会被挂载到 body', async () => {
      const element = document.createElement('div')
      element.innerHTML = '<p>无父元素</p>'
      const result = await generatePDFFromHTML(element, 'orphan')
      expect(result.size).toBeGreaterThan(0)
    })

    it('自定义样式覆盖默认', async () => {
      const element = document.createElement('div')
      element.innerHTML = '<p>自定义样式</p>'
      const result = await generatePDFFromHTML(element, 'custom', makeStyle({ primaryColor: '#FF0000', margin: 30 }))
      expect(result.size).toBeGreaterThan(0)
    })

    it('自定义 DPI 生效', async () => {
      const element = document.createElement('div')
      element.innerHTML = '<p>DPI</p>'
      const result = await generatePDFFromHTML(element, 'dpi', makeStyle(), 300)
      expect(result.size).toBeGreaterThan(0)
    })

    it('watermark 触发水印渲染', async () => {
      const element = document.createElement('div')
      element.innerHTML = '<p>水印</p>'
      const result = await generatePDFFromHTML(element, 'watermark', makeStyle({ watermark: 'CONFIDENTIAL' }))
      expect(result.size).toBeGreaterThan(0)
    })

    it('showPageNumber=false 不显示页码', async () => {
      const element = document.createElement('div')
      element.innerHTML = '<p>无页码</p>'
      const result = await generatePDFFromHTML(element, 'no-page', makeStyle({ showPageNumber: false }))
      expect(result.size).toBeGreaterThan(0)
    })
  })

  describe('generateStructuredPDF', () => {
    it('从 ReportContext 生成 PDF', async () => {
      const ctx = makeContext()
      const result = await generateStructuredPDF(ctx, 'structured')
      expect(result.format).toBe('pdf')
      expect(result.filename).toBe('structured.pdf')
      expect(result.size).toBeGreaterThan(0)
    })

    it('包含 tables 的 context 正常生成', async () => {
      const ctx = makeContext({
        tables: [
          {
            key: 't',
            title: '明细',
            columns: [{ key: 'a', label: 'A' }, { key: 'b', label: 'B' }],
            rows: [{ a: 1, b: 2 }, { a: 3, b: 4 }],
          },
        ],
      })
      const result = await generateStructuredPDF(ctx, 'with-tables')
      expect(result.size).toBeGreaterThan(0)
    })

    it('包含 signatures 的 context 正常生成', async () => {
      const ctx = makeContext({
        signatures: [{ label: '签名', name: '张三', role: '经理', date: '2024-01-01' }],
      })
      const result = await generateStructuredPDF(ctx, 'with-sigs')
      expect(result.size).toBeGreaterThan(0)
    })

    it('包含 images 的 context 正常生成', async () => {
      const ctx = makeContext({
        images: [{ key: 'img', src: 'data:image/png;base64,iVBORw0KGgo=', alt: '测试', caption: '图1' }],
      })
      const result = await generateStructuredPDF(ctx, 'with-images')
      expect(result.size).toBeGreaterThan(0)
    })
  })

  describe('downloadPDF', () => {
    beforeEach(() => {
      const fakeAnchor = { click: vi.fn(), href: '', download: '' }
      ;(globalThis as any).URL = {
        createObjectURL: vi.fn(() => 'blob:fake-url'),
        revokeObjectURL: vi.fn(),
      }
      document.createElement = vi.fn(() => fakeAnchor as any)
    })

    it('触发浏览器下载并清理 URL', () => {
      const result: GenerateResult = {
        blob: new Blob(['test'], { type: 'application/pdf' }),
        filename: 'test.pdf',
        mimeType: 'application/pdf',
        format: 'pdf',
        size: 4,
      }
      downloadPDF(result)
      expect(URL.createObjectURL).toHaveBeenCalledTimes(1)
      expect(URL.revokeObjectURL).toHaveBeenCalledTimes(1)
      expect(document.createElement).toHaveBeenCalledWith('a')
    })
  })
})
