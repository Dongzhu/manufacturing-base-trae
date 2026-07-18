import { describe, expect, it, vi, beforeEach, afterEach } from 'vitest'
import {
  generateReport,
  downloadReport,
  previewReport,
  getMimeType,
  getFileExtension,
  getFormatLabel,
  getWebGenerationLabel,
  createDefaultStyle,
} from './index'
import type { ReportFormat, WebGeneration, StyleConfig, ReportTemplate, ReportContext } from './types'

vi.mock('./pdfGenerator', () => ({
  generateStructuredPDF: vi.fn(async (_, name) => ({
    blob: new Blob(),
    filename: name,
    mimeType: 'application/pdf',
    format: 'pdf',
    size: 1024,
  })),
  generatePDFFromHTML: vi.fn(),
  downloadPDF: vi.fn(),
  DEFAULT_PDF_STYLE: { primaryColor: '#165DFF', secondaryColor: '#00B42A', textColor: '#1D2129', backgroundColor: '#FFFFFF', borderColor: '#E5E6EB', fontFamily: 'Arial', titleFontSize: 20, bodyFontSize: 12, margin: 20, headerHeight: 15, footerHeight: 12, showPageNumber: true },
}))

vi.mock('./wordGenerator', () => ({
  generateWordFromSections: vi.fn(async (_, __, name) => ({
    blob: new Blob(),
    filename: name,
    mimeType: 'application/vnd.openxmlformats-officedocument.wordprocessingml.document',
    format: 'word',
    size: 4096,
  })),
  autoGenerateWordSections: vi.fn(),
  downloadWord: vi.fn(),
  DEFAULT_WORD_STYLE: { primaryColor: '#165DFF', secondaryColor: '#00B42A', textColor: '#1D2129', backgroundColor: '#FFFFFF', borderColor: '#E5E6EB', fontFamily: 'Arial', titleFontSize: 20, bodyFontSize: 12, margin: 20, headerHeight: 15, footerHeight: 12, showPageNumber: true },
}))

vi.mock('./excelGenerator', () => ({
  generateExcelFromSheets: vi.fn(async (_, __, name) => ({
    blob: new Blob(),
    filename: name,
    mimeType: 'application/vnd.openxmlformats-officedocument.spreadsheetml.sheet',
    format: 'excel',
    size: 8192,
  })),
  autoGenerateExcelSheets: vi.fn(),
  downloadExcel: vi.fn(),
  DEFAULT_EXCEL_STYLE: { primaryColor: '#165DFF', secondaryColor: '#00B42A', textColor: '#1D2129', backgroundColor: '#FFFFFF', borderColor: '#E5E6EB', fontFamily: 'Arial', titleFontSize: 20, bodyFontSize: 12, margin: 20, headerHeight: 15, footerHeight: 12, showPageNumber: true },
}))

vi.mock('./htmlGenerator', () => ({
  generateHTMLFile: vi.fn(async (_, name) => ({
    blob: new Blob(),
    filename: name,
    mimeType: 'text/html',
    format: 'html',
    size: 512,
  })),
  downloadHTML: vi.fn(),
}))

describe('getMimeType', () => {
  it('返回 PDF MIME 类型', () => {
    expect(getMimeType('pdf')).toBe('application/pdf')
  })

  it('返回 Word MIME 类型', () => {
    expect(getMimeType('word')).toBe('application/vnd.openxmlformats-officedocument.wordprocessingml.document')
  })

  it('返回 Excel MIME 类型', () => {
    expect(getMimeType('excel')).toBe('application/vnd.openxmlformats-officedocument.spreadsheetml.sheet')
  })

  it('返回 HTML MIME 类型', () => {
    expect(getMimeType('html')).toBe('text/html')
  })
})

describe('getFileExtension', () => {
  it('返回 PDF 扩展名', () => {
    expect(getFileExtension('pdf')).toBe('.pdf')
  })

  it('返回 Word 扩展名', () => {
    expect(getFileExtension('word')).toBe('.docx')
  })

  it('返回 Excel 扩展名', () => {
    expect(getFileExtension('excel')).toBe('.xlsx')
  })

  it('返回 HTML 扩展名', () => {
    expect(getFileExtension('html')).toBe('.html')
  })
})

describe('getFormatLabel', () => {
  it('返回 PDF 中文名', () => {
    expect(getFormatLabel('pdf')).toBe('PDF 报告')
  })

  it('返回 Word 中文名', () => {
    expect(getFormatLabel('word')).toBe('Word 文档')
  })

  it('返回 Excel 中文名', () => {
    expect(getFormatLabel('excel')).toBe('Excel 表格')
  })

  it('返回 HTML 中文名', () => {
    expect(getFormatLabel('html')).toBe('HTML 网页')
  })
})

describe('getWebGenerationLabel', () => {
  it('返回 Web 2.0 中文名', () => {
    expect(getWebGenerationLabel('web2')).toBe('Web 2.0（经典响应式）')
  })

  it('返回 Web 3.0 中文名', () => {
    expect(getWebGenerationLabel('web3')).toBe('Web 3.0（语义化+暗色模式）')
  })

  it('返回 Web 4.0 中文名', () => {
    expect(getWebGenerationLabel('web4')).toBe('Web 4.0（AI增强+3D交互）')
  })
})

describe('createDefaultStyle', () => {
  it('返回 PDF 默认样式', () => {
    const style = createDefaultStyle('pdf')
    expect(style.primaryColor).toBe('#165DFF')
    expect(style.showPageNumber).toBe(true)
  })

  it('返回 Word 默认样式', () => {
    const style = createDefaultStyle('word')
    expect(style.fontFamily).toBe('Arial')
    expect(style.margin).toBe(20)
  })

  it('返回 Excel 默认样式', () => {
    const style = createDefaultStyle('excel')
    expect(style.titleFontSize).toBe(20)
    expect(style.bodyFontSize).toBe(12)
  })

  it('未知格式返回 PDF 默认样式', () => {
    const style = createDefaultStyle('unknown' as ReportFormat)
    expect(style.primaryColor).toBe('#165DFF')
  })

  it('返回新对象引用', () => {
    const style1 = createDefaultStyle('pdf')
    const style2 = createDefaultStyle('pdf')
    style1.primaryColor = '#FF0000'
    expect(style2.primaryColor).toBe('#165DFF')
  })
})

describe('generateReport', () => {
  const defaultContext: ReportContext = {
    entityType: 'quality_report',
    title: '质量检验报告',
    generatedAt: '2026-06-26',
    fields: { inspection_no: 'INS-2026-001', result: '合格'},
  }

  const defaultTemplate: ReportTemplate = {
    id: 'template-1',
    name: '质量检验报告模板',
    description: '',
    format: 'pdf',
    entityType: 'quality_report',
    category: 'preset',
    tags: [],
    style: { primaryColor: '#165DFF', secondaryColor: '#00B42A', textColor: '#1D2129', backgroundColor: '#FFFFFF', borderColor: '#E5E6EB', fontFamily: 'Arial', titleFontSize: 20, bodyFontSize: 12, margin: 20, headerHeight: 15, footerHeight: 12, showPageNumber: true },
    isActive: true,
    sortOrder: 1,
  }

  beforeEach(() => {
    vi.clearAllMocks()
  })

  it('生成 PDF 报告', async () => {
    const result = await generateReport({
      format: 'pdf',
      template: defaultTemplate,
      context: defaultContext,
    })
    expect(result.format).toBe('pdf')
    expect(result.mimeType).toBe('application/pdf')
    expect(result.blob).toBeInstanceOf(Blob)
  })

  it('生成 Word 报告', async () => {
    const result = await generateReport({
      format: 'word',
      template: { ...defaultTemplate, format: 'word' },
      context: defaultContext,
    })
    expect(result.format).toBe('word')
    expect(result.mimeType).toBe('application/vnd.openxmlformats-officedocument.wordprocessingml.document')
  })

  it('生成 Excel 报告', async () => {
    const result = await generateReport({
      format: 'excel',
      template: { ...defaultTemplate, format: 'excel' },
      context: defaultContext,
    })
    expect(result.format).toBe('excel')
    expect(result.mimeType).toBe('application/vnd.openxmlformats-officedocument.spreadsheetml.sheet')
  })

  it('生成 HTML 报告', async () => {
    const result = await generateReport({
      format: 'html',
      template: { ...defaultTemplate, format: 'html' },
      context: defaultContext,
    })
    expect(result.format).toBe('html')
    expect(result.mimeType).toBe('text/html')
  })

  it('自定义文件名', async () => {
    const result = await generateReport({
      format: 'pdf',
      template: defaultTemplate,
      context: defaultContext,
      filename: 'custom-report',
    })
    expect(result.filename).toBe('custom-report')
  })

  it('自动生成文件名', async () => {
    const result = await generateReport({
      format: 'pdf',
      template: defaultTemplate,
      context: { ...defaultContext, reportNo: 'RPT-001' },
    })
    expect(result.filename).toBe('质量检验报告_RPT-001')
  })

  it('未知格式抛出错误', async () => {
    await expect(generateReport({
      format: 'unknown' as ReportFormat,
      template: defaultTemplate,
      context: defaultContext,
    })).rejects.toThrow('不支持的报告格式')
  })
})

describe('downloadReport', () => {
  it('下载 PDF 报告', async () => {
    const { downloadPDF } = await import('./pdfGenerator')
    const result = { blob: new Blob(), filename: 'test.pdf', mimeType: 'application/pdf', format: 'pdf' as const, size: 1024 }
    downloadReport(result)
    expect(vi.mocked(downloadPDF)).toHaveBeenCalledWith(result)
  })

  it('下载 Word 报告', async () => {
    const { downloadWord } = await import('./wordGenerator')
    const result = { blob: new Blob(), filename: 'test.docx', mimeType: 'application/vnd.openxmlformats-officedocument.wordprocessingml.document', format: 'word' as const, size: 2048 }
    downloadReport(result)
    expect(vi.mocked(downloadWord)).toHaveBeenCalledWith(result)
  })

  it('下载 Excel 报告', async () => {
    const { downloadExcel } = await import('./excelGenerator')
    const result = { blob: new Blob(), filename: 'test.xlsx', mimeType: 'application/vnd.openxmlformats-officedocument.spreadsheetml.sheet', format: 'excel' as const, size: 4096 }
    downloadReport(result)
    expect(vi.mocked(downloadExcel)).toHaveBeenCalledWith(result)
  })

  it('下载 HTML 报告', async () => {
    const { downloadHTML } = await import('./htmlGenerator')
    const result = { blob: new Blob(), filename: 'test.html', mimeType: 'text/html', format: 'html' as const, size: 512 }
    downloadReport(result)
    expect(vi.mocked(downloadHTML)).toHaveBeenCalledWith(result)
  })
})

describe('previewReport', () => {
  beforeEach(() => {
    vi.clearAllMocks()
    const URLMock = {
      createObjectURL: vi.fn(() => 'blob:url'),
      revokeObjectURL: vi.fn(),
    }
    vi.stubGlobal('URL', URLMock)
    const windowMock = {
      open: vi.fn(),
    }
    vi.stubGlobal('window', windowMock)
    vi.useFakeTimers()
  })

  afterEach(() => {
    vi.useRealTimers()
  })

  it('在新窗口预览报告', () => {
    const result = { blob: new Blob(), filename: 'test.pdf', mimeType: 'application/pdf', format: 'pdf' as const, size: 1024 }
    previewReport(result)
    expect(window.open).toHaveBeenCalledWith('blob:url', '_blank')
  })

  it('60秒后释放 URL 对象', () => {
    const result = { blob: new Blob(), filename: 'test.pdf', mimeType: 'application/pdf', format: 'pdf' as const, size: 1024 }
    previewReport(result)
    vi.advanceTimersByTime(60000)
    expect(URL.revokeObjectURL).toHaveBeenCalledWith('blob:url')
  })
})

describe('业务场景覆盖', () => {
  const context: ReportContext = {
    entityType: 'quality_report',
    title: '来料检验报告',
    reportNo: 'IQC-2026-001',
    generatedAt: '2026-06-26 10:30:00',
    generatedBy: '张三',
    fields: {
      inspection_no: 'IQC-2026-001',
      inspection_type: '来料检验',
      inspection_date: '2026-06-26',
      supplier: '深圳科技有限公司',
      material_name: '电子元器件',
      lot_no: 'LOT-2026-1001',
      result: '合格',
      defect_count: 0,
    },
    tables: [
      {
        key: 'measurements',
        title: '测量数据',
        columns: [
          { key: 'item', label: '检验项目', width: 150 },
          { key: 'standard', label: '标准值', width: 100 },
          { key: 'actual', label: '实测值', width: 100 },
          { key: 'result', label: '判定', width: 80 },
        ],
        rows: [
          { item: '尺寸A', standard: '10.0±0.5', actual: '10.2', result: '合格'},
          { item: '尺寸B', standard: '5.0±0.3', actual: '4.9', result: '合格'},
        ],
      },
    ],
    signatures: [
      { label: '检验员', name: '张三', role: '检验员', date: '2026-06-26' },
      { label: '审核员', name: '李四', role: '审核员', date: '2026-06-26' },
    ],
  }

  beforeEach(() => {
    vi.clearAllMocks()
  })

  it('生成来料检验 PDF 报告', async () => {
    const template: ReportTemplate = {
      id: 'iqc-template',
      name: '来料检验报告模板',
      description: '',
      format: 'pdf',
      entityType: 'quality_report',
      category: 'preset',
      tags: ['IQC', '检验'],
      style: { primaryColor: '#165DFF', secondaryColor: '#00B42A', textColor: '#1D2129', backgroundColor: '#FFFFFF', borderColor: '#E5E6EB', fontFamily: 'Arial', titleFontSize: 20, bodyFontSize: 12, margin: 20, headerHeight: 15, footerHeight: 12, showPageNumber: true },
      isActive: true,
      sortOrder: 1,
    }

    const result = await generateReport({
      format: 'pdf',
      template,
      context,
      filename: `来料检验报告_${context.reportNo}`,
    })

    expect(result.format).toBe('pdf')
    expect(result.filename).toBe(`来料检验报告_${context.reportNo}`)
  })

  it('生成采购订单 Excel 报表', async () => {
    const purchaseContext: ReportContext = {
      entityType: 'purchase_order',
      title: '采购订单报表',
      reportNo: 'PO-RPT-2026-001',
      generatedAt: '2026-06-26',
      fields: { total_amount: 100000, order_count: 50 },
    }

    const template: ReportTemplate = {
      id: 'po-report',
      name: '采购订单报表模板',
      description: '',
      format: 'excel',
      entityType: 'purchase_order',
      category: 'preset',
      tags: ['采购', '报表'],
      style: { primaryColor: '#165DFF', secondaryColor: '#00B42A', textColor: '#1D2129', backgroundColor: '#FFFFFF', borderColor: '#E5E6EB', fontFamily: 'Arial', titleFontSize: 20, bodyFontSize: 12, margin: 20, headerHeight: 15, footerHeight: 12, showPageNumber: true },
      isActive: true,
      sortOrder: 2,
    }

    const result = await generateReport({
      format: 'excel',
      template,
      context: purchaseContext,
    })

    expect(result.format).toBe('excel')
  })

  it('生成 HTML 格式交付验收报告', async () => {
    const deliveryContext: ReportContext = {
      entityType: 'acceptance_report',
      title: '交付验收报告',
      reportNo: 'ACPT-2026-001',
      generatedAt: '2026-06-26',
      fields: { project_name: '智能工厂项目', customer: '某制造企业', acceptance_date: '2026-06-26' },
    }

    const template: ReportTemplate = {
      id: 'acpt-template',
      name: '交付验收报告模板',
      description: '',
      format: 'html',
      entityType: 'acceptance_report',
      webGeneration: 'web3',
      category: 'preset',
      tags: ['验收', '交付'],
      style: { primaryColor: '#165DFF', secondaryColor: '#00B42A', textColor: '#1D2129', backgroundColor: '#FFFFFF', borderColor: '#E5E6EB', fontFamily: 'Arial', titleFontSize: 20, bodyFontSize: 12, margin: 20, headerHeight: 15, footerHeight: 12, showPageNumber: true },
      isActive: true,
      sortOrder: 3,
    }

    const result = await generateReport({
      format: 'html',
      template,
      context: deliveryContext,
    })

    expect(result.format).toBe('html')
  })
})
