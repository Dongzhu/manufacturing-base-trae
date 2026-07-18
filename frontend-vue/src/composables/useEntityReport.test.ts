import { describe, it, expect, vi, beforeEach, afterEach, beforeAll, afterAll } from 'vitest'
import { useEntityReport } from './useEntityReport'

vi.mock('@/api/files', () => ({
  getFileDownloadUrl: vi.fn((fileId) => `/download/${fileId}`),
}))

vi.mock('./useReportPreview', () => ({
  useReportPreview: vi.fn(() => ({
    showPreview: { value: false },
    previewHtml: { value: '' },
    previewTitle: { value: '' },
    previewFilename: { value: '' },
    openReportPreview: vi.fn(() => Promise.resolve('preview-url')),
  })),
}))

vi.mock('naive-ui', () => ({
  useMessage: vi.fn(() => ({
    success: vi.fn(),
    warning: vi.fn(),
    error: vi.fn(),
  })),
}))

describe('useEntityReport', () => {
  const mockWindowOpen = vi.fn()

  beforeAll(() => {
    vi.stubGlobal('window', {
      open: mockWindowOpen,
    })
  })

  afterAll(() => {
    vi.unstubAllGlobals()
  })

  beforeEach(() => {
    vi.clearAllMocks()
  })

  function makeConfig(overrides: Record<string, unknown> = {}) {
    return {
      preview: () => Promise.resolve('<html></html>'),
      generate: () => Promise.resolve({
        data: {
          report_url: '/report.html',
          file_id: 'file-123',
        },
      }),
      previewTitle: () => '质量报告',
      previewFilename: () => 'quality.html',
      ...overrides,
    }
  }

  describe('初始化', () => {
    it('默认状态为空', () => {
      const report = useEntityReport(makeConfig())

      expect(report.generating.value).toBe(false)
      expect(report.reportUrl.value).toBe('')
      expect(report.pdfReportUrl.value).toBe('')
      expect(report.showPreview.value).toBe(false)
      expect(report.previewHtml.value).toBe('')
    })

    it('loadFromRecord 加载已有报告链接', () => {
      const report = useEntityReport(makeConfig())

      report.loadFromRecord({
        report_url: '/report.html',
        pdf_report_url: '/report.pdf',
      })

      expect(report.reportUrl.value).toBe('/report.html')
      expect(report.pdfReportUrl.value).toBe('/report.pdf')
    })

    it('loadFromRecord 缺失字段时回退为空字符串', () => {
      const report = useEntityReport(makeConfig())

      report.loadFromRecord({})

      expect(report.reportUrl.value).toBe('')
      expect(report.pdfReportUrl.value).toBe('')
    })
  })

  describe('onPreview', () => {
    it('调用 openReportPreview 传入 preview 函数与标题/文件名', async () => {
      const { useReportPreview } = await import('./useReportPreview')
      const mockPreview = {
        showPreview: { value: false },
        previewHtml: { value: '' },
        previewTitle: { value: '' },
        previewFilename: { value: '' },
        openReportPreview: vi.fn(() => Promise.resolve('preview-url')),
      }
      useReportPreview.mockReturnValue(mockPreview)

      const previewFn = () => Promise.resolve('<html></html>')
      const report = useEntityReport({
        preview: previewFn,
        generate: makeConfig().generate,
        previewTitle: () => '质量报告',
        previewFilename: () => 'quality.html',
      })

      await report.onPreview()

      expect(mockPreview.openReportPreview).toHaveBeenCalledWith(
        previewFn,
        { title: '质量报告', filename: 'quality.html' },
      )
    })
  })

  describe('onGenerate', () => {
    it('生成报告（含 PDF）', async () => {
      const { getFileDownloadUrl } = await import('@/api/files')
      const report = useEntityReport({
        preview: () => Promise.resolve(''),
        previewTitle: () => '质量报告',
        previewFilename: () => 'quality.html',
        generate: () => Promise.resolve({
          data: {
            report_url: '/report.html',
            file_id: 'file-123',
            pdf_file_id: 'pdf-456',
            pdf_report_url: '/report.pdf',
          },
        }),
      })

      await report.onGenerate()

      expect(report.reportUrl.value).toBe('/report.html')
      expect(report.pdfReportUrl.value).toBe('/report.pdf')
      expect(getFileDownloadUrl).toHaveBeenCalledWith('pdf-456')
      expect(mockWindowOpen).toHaveBeenCalledWith('/download/pdf-456', '_blank')
    })

    it('生成报告（无 PDF）', async () => {
      const { getFileDownloadUrl } = await import('@/api/files')
      const report = useEntityReport({
        preview: () => Promise.resolve(''),
        previewTitle: () => '质量报告',
        previewFilename: () => 'quality.html',
        generate: () => Promise.resolve({
          data: {
            report_url: '/report.html',
            file_id: 'file-789',
          },
        }),
      })

      await report.onGenerate()

      expect(getFileDownloadUrl).toHaveBeenCalledWith('file-789')
      expect(mockWindowOpen).toHaveBeenCalledWith('/download/file-789', '_blank')
    })

    it('生成被禁用时给出警告且不调用 generate', async () => {
      const { useMessage } = await import('naive-ui')
      const mockMessage = { success: vi.fn(), warning: vi.fn(), error: vi.fn() }
      useMessage.mockReturnValue(mockMessage)

      const generate = vi.fn()
      const report = useEntityReport({
        preview: () => Promise.resolve(''),
        previewTitle: () => '质量报告',
        previewFilename: () => 'quality.html',
        generate,
        generateDisabled: () => true,
      })

      await report.onGenerate()

      expect(mockMessage.warning).toHaveBeenCalledWith('当前状态不可生成报告')
      expect(generate).not.toHaveBeenCalled()
      expect(report.generating.value).toBe(false)
    })

    it('自定义成功消息（含 PDF）', async () => {
      const { useMessage } = await import('naive-ui')
      const mockMessage = { success: vi.fn(), warning: vi.fn(), error: vi.fn() }
      useMessage.mockReturnValue(mockMessage)

      const report = useEntityReport({
        preview: () => Promise.resolve(''),
        previewTitle: () => '质量报告',
        previewFilename: () => 'quality.html',
        generate: () => Promise.resolve({
          data: {
            report_url: '/report.html',
            file_id: 'file-123',
            pdf_file_id: 'pdf-456',
          },
        }),
        generateSuccessMessage: (hasPdf: boolean) => (hasPdf ? 'PDF 已生成' : '报告已生成'),
      })

      await report.onGenerate()

      expect(mockMessage.success).toHaveBeenCalledWith('PDF 已生成')
    })

    it('默认成功消息（无 PDF）', async () => {
      const { useMessage } = await import('naive-ui')
      const mockMessage = { success: vi.fn(), warning: vi.fn(), error: vi.fn() }
      useMessage.mockReturnValue(mockMessage)

      const report = useEntityReport({
        preview: () => Promise.resolve(''),
        previewTitle: () => '质量报告',
        previewFilename: () => 'quality.html',
        generate: () => Promise.resolve({
          data: {
            report_url: '/report.html',
            file_id: 'file-123',
          },
        }),
      })

      await report.onGenerate()

      expect(mockMessage.success).toHaveBeenCalledWith('报告已生成')
    })

    it('默认成功消息（含 PDF）', async () => {
      const { useMessage } = await import('naive-ui')
      const mockMessage = { success: vi.fn(), warning: vi.fn(), error: vi.fn() }
      useMessage.mockReturnValue(mockMessage)

      const report = useEntityReport({
        preview: () => Promise.resolve(''),
        previewTitle: () => '质量报告',
        previewFilename: () => 'quality.html',
        generate: () => Promise.resolve({
          data: {
            report_url: '/report.html',
            file_id: 'file-123',
            pdf_file_id: 'pdf-456',
          },
        }),
      })

      await report.onGenerate()

      expect(mockMessage.success).toHaveBeenCalledWith('版式报告已生成')
    })

    it('生成失败时显示 Error 消息', async () => {
      const { useMessage } = await import('naive-ui')
      const mockMessage = { success: vi.fn(), warning: vi.fn(), error: vi.fn() }
      useMessage.mockReturnValue(mockMessage)

      const report = useEntityReport({
        preview: () => Promise.resolve(''),
        previewTitle: () => '质量报告',
        previewFilename: () => 'quality.html',
        generate: () => Promise.reject(new Error('网络错误')),
      })

      await report.onGenerate()

      expect(mockMessage.error).toHaveBeenCalledWith('网络错误')
      expect(report.generating.value).toBe(false)
    })

    it('生成失败时非 Error 对象显示默认错误', async () => {
      const { useMessage } = await import('naive-ui')
      const mockMessage = { success: vi.fn(), warning: vi.fn(), error: vi.fn() }
      useMessage.mockReturnValue(mockMessage)

      const report = useEntityReport({
        preview: () => Promise.resolve(''),
        previewTitle: () => '质量报告',
        previewFilename: () => 'quality.html',
        generate: () => Promise.reject('some string'),
      })

      await report.onGenerate()

      expect(mockMessage.error).toHaveBeenCalledWith('生成失败')
      expect(report.generating.value).toBe(false)
    })

    it('生成过程中 generating 状态正确切换', async () => {
      const report = useEntityReport({
        preview: () => Promise.resolve(''),
        previewTitle: () => '质量报告',
        previewFilename: () => 'quality.html',
        generate: () => new Promise((resolve) => {
          setTimeout(() => resolve({
            data: { report_url: '/report.html', file_id: 'file-1' },
          }), 10)
        }),
      })

      const promise = report.onGenerate()
      expect(report.generating.value).toBe(true)
      await promise
      expect(report.generating.value).toBe(false)
    })
  })
})
