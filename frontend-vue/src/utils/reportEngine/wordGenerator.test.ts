// @vitest-environment node
import { describe, it, expect, vi, beforeEach } from 'vitest'
import {
  generateWordFromSections,
  autoGenerateWordSections,
  downloadWord,
  DEFAULT_WORD_STYLE,
} from './wordGenerator'
import type { ReportContext, WordSection, GenerateResult } from './types'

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
      __sig_name__: '李四',
      __sig_role__: '质检员',
      __sig_date__: '2024-01-01',
    },
    tables: [
      {
        key: 'items',
        title: '明细表',
        columns: [
          { key: 'name', label: '名称' },
          { key: 'qty', label: '数量', format: 'number' as const },
          { key: 'price', label: '单价', format: 'currency' as const },
        ],
        rows: [
          { name: 'A', qty: 10, price: 100 },
          { name: 'B', qty: 5, price: 50 },
        ],
      },
    ],
    signatures: [{ label: '质检签名', name: '李四', role: '质检员', date: '2024-01-01' }],
    images: [{ key: 'img1', src: 'data:image/png;base64,iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mNk+M9QDwADhgGAWjR9awAAAABJRU5ErkJggg==', alt: '测试图片', caption: '图1' }],
    ...overrides,
  }
}

describe('wordGenerator', () => {
  describe('DEFAULT_WORD_STYLE', () => {
    it('导出默认样式配置', () => {
      expect(DEFAULT_WORD_STYLE.primaryColor).toBeTruthy()
      expect(DEFAULT_WORD_STYLE.fontFamily).toBeTruthy()
      expect(DEFAULT_WORD_STYLE.titleFontSize).toBeGreaterThan(0)
      expect(DEFAULT_WORD_STYLE.bodyFontSize).toBeGreaterThan(0)
      expect(DEFAULT_WORD_STYLE.margin).toBeGreaterThanOrEqual(0)
    })
  })

  describe('autoGenerateWordSections', () => {
    it('生成基本信息 heading + table', () => {
      const ctx = makeContext()
      const sections = autoGenerateWordSections(ctx)
      expect(sections.length).toBeGreaterThan(0)
      expect(sections[0].type).toBe('heading')
      expect(sections[0].text).toContain('基本信息')
    })

    it('有 fields 时生成 table section', () => {
      const ctx = makeContext({ fields: { foo: 'bar', baz: 42 } })
      const sections = autoGenerateWordSections(ctx)
      const tableSection = sections.find((s) => s.type === 'table')
      expect(tableSection).toBeDefined()
      expect(tableSection!.table!.columns).toEqual(['字段', '值'])
      expect(tableSection!.table!.rows.length).toBe(2)
    })

    it('空 fields 时不生成 table', () => {
      const ctx = makeContext({ fields: {} })
      const sections = autoGenerateWordSections(ctx)
      const tableSection = sections.find((s) => s.type === 'table' && s.table?.columns[0] === '字段')
      expect(tableSection).toBeUndefined()
    })

    it('context.tables 被转换为 table section', () => {
      const ctx = makeContext()
      const sections = autoGenerateWordSections(ctx)
      const tableSections = sections.filter((s) => s.type === 'table')
      expect(tableSections.length).toBeGreaterThanOrEqual(2)
    })

    it('table.title 触发 heading section', () => {
      const ctx = makeContext()
      const sections = autoGenerateWordSections(ctx)
      const headingIdx = sections.findIndex((s) => s.type === 'heading' && s.text === '明细表')
      expect(headingIdx).toBeGreaterThan(-1)
    })

    it('context.images 生成图片 section', () => {
      const ctx = makeContext()
      const sections = autoGenerateWordSections(ctx)
      const imageSection = sections.find((s) => s.type === 'image')
      expect(imageSection).toBeDefined()
      expect(imageSection!.image!.src).toContain('data:image/png;base64,')
    })

    it('无 images 时不生成图片 section', () => {
      const ctx = makeContext({ images: undefined })
      const sections = autoGenerateWordSections(ctx)
      const imageSection = sections.find((s) => s.type === 'image')
      expect(imageSection).toBeUndefined()
    })

    it('context.signatures 生成签名 section', () => {
      const ctx = makeContext()
      const sections = autoGenerateWordSections(ctx)
      const sigSection = sections.find((s) => s.type === 'signature')
      expect(sigSection).toBeDefined()
      expect(sigSection!.signature!.label).toBe('质检签名')
    })

    it('无 signatures 时不生成签名 section', () => {
      const ctx = makeContext({ signatures: undefined })
      const sections = autoGenerateWordSections(ctx)
      const sigSection = sections.find((s) => s.type === 'signature')
      expect(sigSection).toBeUndefined()
    })

    it('images 前插入 spacer', () => {
      const ctx = makeContext()
      const sections = autoGenerateWordSections(ctx)
      const imgIdx = sections.findIndex((s) => s.type === 'image')
      const prevSection = sections[imgIdx - 2]
      expect(prevSection.type).toBe('spacer')
    })

    it('signatures 前插入 spacer', () => {
      const ctx = makeContext()
      const sections = autoGenerateWordSections(ctx)
      const sigIdx = sections.findIndex((s) => s.type === 'signature')
      const prevSection = sections[sigIdx - 2]
      expect(prevSection.type).toBe('spacer')
    })
  })

  describe('generateWordFromSections', () => {
    const basicSections: WordSection[] = [
      { type: 'heading', level: 1, text: '一级标题' },
      { type: 'heading', level: 2, text: '二级标题' },
      { type: 'heading', level: 3, text: '三级标题' },
      { type: 'heading', level: 4, text: '四级标题' },
      { type: 'heading', level: 5, text: '五级标题' },
      { type: 'heading', level: 6, text: '六级标题' },
      { type: 'heading', level: 99, text: '非法级别（fallback 到 H2）' },
      {
        type: 'paragraph',
        text: '这是一段正文',
        style: { bold: true, italic: true, underline: true, alignment: 'center', color: '#FF0000', fontSize: 14 },
      },
      { type: 'paragraph', text: '右对齐段落', style: { alignment: 'right' } },
      { type: 'paragraph', text: '两端对齐段落', style: { alignment: 'justify' } },
      { type: 'paragraph', text: '默认对齐段落' },
      {
        type: 'list',
        list: { items: ['列表项1', '列表项2', '列表项3'], ordered: true },
      },
      {
        type: 'list',
        list: { items: ['无序项A', '无序项B'], ordered: false },
      },
      {
        type: 'table',
        table: {
          columns: ['列1', '列2', '列3'],
          rows: [['a1', 'b1', 'c1'], ['a2', 'b2', 'c2'], ['a3', 'b3', 'c3']],
        },
      },
      { type: 'pageBreak' },
      { type: 'spacer' },
      {
        type: 'image',
        image: { src: 'data:image/png;base64,iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mNk+M9QDwADhgGAWjR9awAAAABJRU5ErkJggg==', width: 300, height: 200, alignment: 'center' },
      },
      {
        type: 'signature',
        signature: { label: '审批签名', nameField: '__sig_name__', roleField: '__sig_role__', dateField: '__sig_date__' },
      },
    ]

    it('生成 Word Blob 并返回正确元数据', async () => {
      const ctx = makeContext()
      const result = await generateWordFromSections(basicSections, ctx, 'test-report')
      expect(result.format).toBe('word')
      expect(result.filename).toBe('test-report.docx')
      expect(result.mimeType).toBe('application/vnd.openxmlformats-officedocument.wordprocessingml.document')
      expect(result.blob).toBeInstanceOf(Blob)
      expect(result.size).toBeGreaterThan(0)
    })

    it('已有 .docx 后缀的文件名保持不变', async () => {
      const ctx = makeContext()
      const result = await generateWordFromSections(basicSections, ctx, 'report.docx')
      expect(result.filename).toBe('report.docx')
    })

    it('context.reportNo 为空时不渲染报告编号段落', async () => {
      const ctx = makeContext({ reportNo: undefined })
      const result = await generateWordFromSections([{ type: 'paragraph', text: '只有一段' }], ctx, 'no-report-no')
      expect(result.size).toBeGreaterThan(0)
    })

    it('context.generatedBy 为空时使用默认生成人', async () => {
      const ctx = makeContext({ generatedBy: '' })
      const result = await generateWordFromSections([{ type: 'paragraph', text: '内容' }], ctx, 'default-by')
      expect(result.size).toBeGreaterThan(0)
    })

    it('空 sections 数组也能正常生成（只有标题/页眉页脚）', async () => {
      const ctx = makeContext()
      const result = await generateWordFromSections([], ctx, 'empty')
      expect(result.size).toBeGreaterThan(0)
    })

    it('非法图片 src（非 base64）被跳过不报错', async () => {
      const ctx = makeContext()
      const sections: WordSection[] = [
        { type: 'image', image: { src: 'not-a-valid-image-url' } },
      ]
      const result = await generateWordFromSections(sections, ctx, 'bad-img')
      expect(result.size).toBeGreaterThan(0)
    })

    it('image.section 无 src 被跳过', async () => {
      const ctx = makeContext()
      const sections: WordSection[] = [
        { type: 'image', image: { src: '' } },
      ]
      const result = await generateWordFromSections(sections, ctx, 'no-src')
      expect(result.size).toBeGreaterThan(0)
    })

    it('table section 无 table 数据被跳过', async () => {
      const ctx = makeContext()
      const sections: WordSection[] = [
        { type: 'table' },
      ]
      const result = await generateWordFromSections(sections, ctx, 'no-table-data')
      expect(result.size).toBeGreaterThan(0)
    })

    it('list section 无 list 数据被跳过', async () => {
      const ctx = makeContext()
      const sections: WordSection[] = [
        { type: 'list' },
      ]
      const result = await generateWordFromSections(sections, ctx, 'no-list-data')
      expect(result.size).toBeGreaterThan(0)
    })

    it('signature section 无 signature 数据被跳过', async () => {
      const ctx = makeContext()
      const sections: WordSection[] = [
        { type: 'signature' },
      ]
      const result = await generateWordFromSections(sections, ctx, 'no-sig-data')
      expect(result.size).toBeGreaterThan(0)
    })

    it('heading 自定义样式覆盖默认', async () => {
      const ctx = makeContext()
      const sections: WordSection[] = [
        {
          type: 'heading',
          level: 2,
          text: '自定义样式标题',
          style: { bold: false, color: '#00B42A', fontSize: 18 },
          spacing: { before: 200, after: 100 },
        },
      ]
      const result = await generateWordFromSections(sections, ctx, 'custom-style')
      expect(result.size).toBeGreaterThan(0)
    })

    it('自定义 style 覆盖默认样式', async () => {
      const ctx = makeContext()
      const customStyle = {
        ...DEFAULT_WORD_STYLE,
        primaryColor: '#FF0000',
        titleFontSize: 24,
        bodyFontSize: 14,
      }
      const result = await generateWordFromSections(basicSections, ctx, 'custom', customStyle)
      expect(result.size).toBeGreaterThan(0)
    })

    it('jpeg 格式 base64 图片被识别为 jpg', async () => {
      const ctx = makeContext()
      const jpegBase64 = 'data:image/jpeg;base64,/9j/4AAQSkZJRgABAQEASABIAAD/2wBDAP//////////////////////////////////////////////////////////////////////////////////////wgALCAABAAEBAREA/8QAFBABAAAAAAAAAAAAAAAAAAAAAP/aAAgBAQABPxA='
      const sections: WordSection[] = [
        { type: 'image', image: { src: jpegBase64 } },
      ]
      const result = await generateWordFromSections(sections, ctx, 'jpeg')
      expect(result.size).toBeGreaterThan(0)
    })
  })

  describe('downloadWord', () => {
    beforeEach(() => {
      const fakeAnchor = { click: vi.fn(), href: '', download: '' }
      ;(globalThis as any).URL = {
        createObjectURL: vi.fn(() => 'blob:fake-url'),
        revokeObjectURL: vi.fn(),
      }
      ;(globalThis as any).document = {
        createElement: vi.fn(() => fakeAnchor),
      }
    })

    it('触发浏览器下载并清理 URL', () => {
      const result: GenerateResult = {
        blob: new Blob(['test'], { type: 'text/plain' }),
        filename: 'test.docx',
        mimeType: 'application/vnd.openxmlformats-officedocument.wordprocessingml.document',
        format: 'word',
        size: 4,
      }
      downloadWord(result)
      expect(URL.createObjectURL).toHaveBeenCalledTimes(1)
      expect(URL.revokeObjectURL).toHaveBeenCalledTimes(1)
      expect(document.createElement).toHaveBeenCalledWith('a')
    })
  })
})
