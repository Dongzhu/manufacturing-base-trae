// @vitest-environment node
import { describe, it, expect, vi, beforeEach } from 'vitest'
import {
  generateExcelFromSheets,
  autoGenerateExcelSheets,
  downloadExcel,
  DEFAULT_EXCEL_STYLE,
} from './excelGenerator'
import type { ReportContext, ExcelSheetDef, GenerateResult } from './types'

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

describe('excelGenerator', () => {
  describe('DEFAULT_EXCEL_STYLE', () => {
    it('导出默认样式配置', () => {
      expect(DEFAULT_EXCEL_STYLE.primaryColor).toBeTruthy()
      expect(DEFAULT_EXCEL_STYLE.fontFamily).toBeTruthy()
      expect(DEFAULT_EXCEL_STYLE.titleFontSize).toBeGreaterThan(0)
      expect(DEFAULT_EXCEL_STYLE.bodyFontSize).toBeGreaterThan(0)
      expect(DEFAULT_EXCEL_STYLE.margin).toBeGreaterThan(0)
    })
  })

  describe('autoGenerateExcelSheets', () => {
    it('从 context 生成基本信息 sheet', () => {
      const ctx = makeContext()
      const sheets = autoGenerateExcelSheets(ctx)
      expect(sheets.length).toBeGreaterThanOrEqual(1)
      const infoSheet = sheets[0]
      expect(infoSheet.name).toBe('基本信息')
      expect(infoSheet.title).toBe('测试报告')
      expect(infoSheet.columns.length).toBe(2)
      expect(infoSheet.dataRows.length).toBe(5)
    })

    it('字段键被转换为驼峰式标签', () => {
      const ctx = makeContext({ fields: { user_name: 'alice', project_code: 'P001' } })
      const sheets = autoGenerateExcelSheets(ctx)
      const infoRows = sheets[0].dataRows as Array<{ field: string; value: string }>
      const labels = infoRows.map((r) => r.field)
      // 源码 replace(/_/g,'') 然后 replace(/\b\w/g, c=>c.toUpperCase())：user_name→username→Username
      expect(labels).toContain('Username')
      expect(labels).toContain('Projectcode')
    })

    it('null/undefined 字段值显示为 "-"', () => {
      const ctx = makeContext({ fields: { empty: null, missing: undefined } })
      const sheets = autoGenerateExcelSheets(ctx)
      const infoRows = sheets[0].dataRows as Array<{ field: string; value: string }>
      const values = infoRows.map((r) => r.value)
      expect(values).toContain('-')
    })

    it('context.tables 被转换为对应 sheet', () => {
      const ctx = makeContext({
        fields: { foo: 'bar' },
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
            summary: { qty: 15, price: 150 },
          },
        ],
      })
      const sheets = autoGenerateExcelSheets(ctx)
      expect(sheets.length).toBe(2)
      const tableSheet = sheets[1]
      expect(tableSheet.name).toBe('明细表')
      expect(tableSheet.columns.length).toBe(3)
      expect(tableSheet.dataRows.length).toBe(2)
      expect(tableSheet.summary).toBeDefined()
      expect(tableSheet.summary!.length).toBe(2)
      expect(tableSheet.conditionalFormatting).toBeDefined()
    })

    it('无 tables 时只生成基本信息 sheet', () => {
      const ctx = makeContext()
      const sheets = autoGenerateExcelSheets(ctx)
      expect(sheets.length).toBe(1)
    })

    it('数值列触发条件格式生成', () => {
      const ctx = makeContext({
        fields: { foo: 'bar' },
        tables: [
          {
            key: 't',
            columns: [
              { key: 'n', label: '数值', format: 'number' as const },
            ],
            rows: [{ n: 1 }],
          },
        ],
      })
      const sheets = autoGenerateExcelSheets(ctx)
      expect(sheets[1].conditionalFormatting).toBeDefined()
      expect(sheets[1].conditionalFormatting!.length).toBe(2)
      expect(sheets[1].conditionalFormatting![0].rule).toBe('greaterThan')
      expect(sheets[1].conditionalFormatting![1].rule).toBe('lessThan')
    })

    it('纯文本列不生成条件格式', () => {
      const ctx = makeContext({
        fields: { foo: 'bar' },
        tables: [
          {
            key: 't',
            columns: [{ key: 'name', label: '名称' }],
            rows: [{ name: 'X' }],
          },
        ],
      })
      const sheets = autoGenerateExcelSheets(ctx)
      expect(sheets[1].conditionalFormatting).toBeUndefined()
    })
  })

  describe('generateExcelFromSheets', () => {
    const basicSheet: ExcelSheetDef = {
      name: '测试表',
      title: '测试标题',
      columns: [
        { key: 'name', header: '名称', width: 20 },
        { key: 'amount', header: '金额', width: 15, format: 'currency' },
        { key: 'date', header: '日期', width: 12, format: 'date' },
      ],
      dataRows: [
        { name: 'A', amount: 100.5, date: '2024-01-01' },
        { name: 'B', amount: -50, date: '2024-01-02' },
        { name: 'C', amount: 0, date: '' },
      ],
      summary: [{ label: '合计：', value: '50.5' }],
      freezeRows: 1,
    }

    it('生成 Excel Blob 并返回正确元数据', async () => {
      const ctx = makeContext()
      const result = await generateExcelFromSheets([basicSheet], ctx, 'test-report')
      expect(result.format).toBe('excel')
      expect(result.filename).toBe('test-report.xlsx')
      expect(result.mimeType).toBe('application/vnd.openxmlformats-officedocument.spreadsheetml.sheet')
      expect(result.blob).toBeInstanceOf(Blob)
      expect(result.size).toBeGreaterThan(0)
    })

    it('已有 .xlsx 后缀的文件名保持不变', async () => {
      const ctx = makeContext()
      const result = await generateExcelFromSheets([basicSheet], ctx, 'report.xlsx')
      expect(result.filename).toBe('report.xlsx')
    })

    it('多个 sheet 都被创建', async () => {
      const ctx = makeContext()
      const sheets: ExcelSheetDef[] = [
        { name: 'Sheet1', columns: [{ key: 'a', header: 'A' }], dataRows: [{ a: 1 }] },
        { name: 'Sheet2', columns: [{ key: 'b', header: 'B' }], dataRows: [{ b: 2 }] },
        { name: 'Sheet3', columns: [{ key: 'c', header: 'C' }], dataRows: [{ c: 3 }] },
      ]
      const result = await generateExcelFromSheets(sheets, ctx, 'multi')
      expect(result.size).toBeGreaterThan(0)
    })

    it('无 title 的 sheet 正常生成', async () => {
      const ctx = makeContext()
      const sheet: ExcelSheetDef = {
        name: 'NoTitle',
        columns: [{ key: 'x', header: 'X' }],
        dataRows: [{ x: 'val' }],
      }
      const result = await generateExcelFromSheets([sheet], ctx, 'no-title')
      expect(result.size).toBeGreaterThan(0)
    })

    it('空数据行的 sheet 正常生成', async () => {
      const ctx = makeContext()
      const sheet: ExcelSheetDef = {
        name: 'Empty',
        columns: [{ key: 'x', header: 'X' }],
        dataRows: [],
      }
      const result = await generateExcelFromSheets([sheet], ctx, 'empty')
      expect(result.size).toBeGreaterThan(0)
    })

    it('带合并单元格的 sheet 正常生成', async () => {
      const ctx = makeContext()
      const sheet: ExcelSheetDef = {
        name: 'Merged',
        columns: [{ key: 'x', header: 'X' }, { key: 'y', header: 'Y' }],
        dataRows: [{ x: 1, y: 2 }, { x: 3, y: 4 }],
        // 用不冲突的合并范围（数据区中部，避免与标题/信息行合并冲突）
        merges: [{ start: { row: 6, col: 1 }, end: { row: 6, col: 2 } }],
      }
      const result = await generateExcelFromSheets([sheet], ctx, 'merged')
      expect(result.size).toBeGreaterThan(0)
    })

    it('带条件格式的 sheet 正常生成', async () => {
      const ctx = makeContext()
      const sheet: ExcelSheetDef = {
        name: 'CF',
        columns: [{ key: 'n', header: '数值', format: 'number' }],
        dataRows: [{ n: 1 }, { n: 2 }, { n: 3 }],
        conditionalFormatting: [
          {
            range: 'A2:A4',
            rule: 'greaterThan',
            value: 1,
            style: { backgroundColor: '#E8FFEA', fontColor: '#00B42A', bold: false },
          },
          {
            range: 'A2:A4',
            rule: 'lessThan',
            value: 2,
            style: { backgroundColor: '#FFE8E8', fontColor: '#F53F3F', bold: false },
          },
          {
            range: 'A2:A4',
            rule: 'containsText',
            value: 'test',
            style: { backgroundColor: '#E8FFEA', fontColor: '#00B42A', bold: true },
          },
          {
            range: 'A2:A4',
            rule: 'between',
            value: 1,
            style: { backgroundColor: '#F0F5FF', fontColor: '#165DFF', bold: true },
          },
        ],
      }
      const result = await generateExcelFromSheets([sheet], ctx, 'cf')
      expect(result.size).toBeGreaterThan(0)
    })

    it('带图表占位的 sheet 正常生成', async () => {
      const ctx = makeContext()
      const sheet: ExcelSheetDef = {
        name: 'Chart',
        columns: [{ key: 'x', header: 'X' }],
        dataRows: [{ x: 1 }],
        charts: [
          {
            type: 'bar',
            title: '柱状图',
            dataRange: 'A2:A4',
            position: { row: 6, col: 1 },
            size: { width: 400, height: 300 },
          },
        ],
      }
      const result = await generateExcelFromSheets([sheet], ctx, 'chart')
      expect(result.size).toBeGreaterThan(0)
    })

    it('带冻结列的 sheet 正常生成', async () => {
      const ctx = makeContext()
      const sheet: ExcelSheetDef = {
        name: 'Frozen',
        columns: [{ key: 'x', header: 'X' }],
        dataRows: [{ x: 1 }],
        freezeRows: 2,
        freezeCols: 1,
      }
      const result = await generateExcelFromSheets([sheet], ctx, 'frozen')
      expect(result.size).toBeGreaterThan(0)
    })

    it('自定义样式覆盖默认样式', async () => {
      const ctx = makeContext()
      const customStyle = {
        ...DEFAULT_EXCEL_STYLE,
        primaryColor: '#FF0000',
        titleFontSize: 24,
        bodyFontSize: 14,
      }
      const result = await generateExcelFromSheets([basicSheet], ctx, 'custom', customStyle)
      expect(result.size).toBeGreaterThan(0)
    })

    it('context.generatedBy 为空时使用默认生成人', async () => {
      const ctx = makeContext({ generatedBy: '' })
      const result = await generateExcelFromSheets([basicSheet], ctx, 'default-by')
      expect(result.size).toBeGreaterThan(0)
    })
  })

  describe('downloadExcel', () => {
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
        filename: 'test.xlsx',
        mimeType: 'application/vnd.openxmlformats-officedocument.spreadsheetml.sheet',
        format: 'excel',
        size: 4,
      }
      downloadExcel(result)
      expect(URL.createObjectURL).toHaveBeenCalledTimes(1)
      expect(URL.revokeObjectURL).toHaveBeenCalledTimes(1)
      expect(document.createElement).toHaveBeenCalledWith('a')
    })
  })
})
