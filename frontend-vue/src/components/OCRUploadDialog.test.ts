import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { NModal, NUpload } from 'naive-ui'
import OCRUploadDialog from './OCRUploadDialog.vue'
import { mountWithPlugins } from '@/test-utils'

const mockExtractOCR = vi.fn()
const mockUploadFile = vi.fn()
vi.mock('@/api/files', () => ({
  extractOCR: (...args: unknown[]) => mockExtractOCR(...args),
  uploadFile: (...args: unknown[]) => mockUploadFile(...args),
}))
vi.mock('@/config/displayLabels', () => ({
  formatFileFormat: (f: string) => f.toUpperCase(),
}))

beforeEach(() => {
  document.body.innerHTML = ''
  mockExtractOCR.mockReset()
  mockUploadFile.mockReset()
})

afterEach(() => {
  document.body.innerHTML = ''
  vi.restoreAllMocks()
})

function mountDialog(props: Record<string, unknown> = {}) {
  return mountWithPlugins(OCRUploadDialog, {
    props: {
      entityType: 'inspection',
      entityId: 'insp-1',
      show: true,
      ...props,
    },
    global: {
      stubs: {
        [NModal.name]: { template: '<div class="modal-stub"><slot /></div>' },
        [NUpload.name]: { template: '<div class="upload-stub"><slot /></div>' },
      },
    },
  })
}

describe('OCRUploadDialog', () => {
  it('show=true 时渲染 modal', () => {
    const wrapper = mountDialog()
    const html = wrapper.html()
    expect(html).toContain('报告识别录入')
  })

  it('渲染提示文案', () => {
    const wrapper = mountDialog()
    const text = wrapper.text()
    expect(text).toContain('支持上传')
  })

  it('onUpload 调用 extractOCR 并显示置信度', async () => {
    mockExtractOCR.mockResolvedValue({
      data: {
        confidence: 0.95,
        source_format: 'txt',
        measurements: { thickness: 10 },
        layout_hints: [{ label: '厚度', value: '10' }],
      },
    })
    const wrapper = mountDialog()
    const vm = wrapper.findComponent(OCRUploadDialog).vm as any
    await vm.onUpload({ file: { file: new File(['data'], 'test.txt') } })
    expect(mockExtractOCR).toHaveBeenCalled()
    expect((wrapper as any).__naive.message.success).toHaveBeenCalledWith(
      expect.stringContaining('95%'),
    )
  })

  it('onUpload 失败显示错误消息', async () => {
    mockExtractOCR.mockRejectedValue(new Error('识别服务不可用'))
    const wrapper = mountDialog()
    const vm = wrapper.findComponent(OCRUploadDialog).vm as any
    await vm.onUpload({ file: { file: new File(['data'], 'test.txt') } })
    expect((wrapper as any).__naive.message.error).toHaveBeenCalledWith('识别服务不可用')
  })

  it('onUpload 无文件时不调用 API', async () => {
    const wrapper = mountDialog()
    const vm = wrapper.findComponent(OCRUploadDialog).vm as any
    await vm.onUpload({ file: { file: null } })
    expect(mockExtractOCR).not.toHaveBeenCalled()
  })

  it('apply 无结果时不执行', async () => {
    const wrapper = mountDialog()
    const comp = wrapper.findComponent(OCRUploadDialog)
    const vm = comp.vm as any
    await vm.apply()
    expect(mockUploadFile).not.toHaveBeenCalled()
    expect(comp.emitted('extracted')).toBeFalsy()
  })

  it('apply 有结果时上传文件并 emit extracted', async () => {
    mockUploadFile.mockResolvedValue({})
    const wrapper = mountDialog()
    const comp = wrapper.findComponent(OCRUploadDialog)
    const vm = comp.vm as any
    // 模拟已有识别结果和源文件
    vm.result = { confidence: 0.9, source_format: 'txt', measurements: { a: 1 }, layout_hints: [] }
    vm.sourceFile = new File(['data'], 'report.txt')
    await vm.apply()
    expect(mockUploadFile).toHaveBeenCalledWith(expect.objectContaining({
      entity_type: 'inspection',
      entity_id: 'insp-1',
      category: 'original_report',
    }))
    expect(comp.emitted('extracted')).toBeTruthy()
    const emitted = comp.emitted('extracted')![0]
    expect(emitted[0]).toEqual({ a: 1 })
  })

  it('apply 上传失败仍 emit extracted 并警告', async () => {
    mockUploadFile.mockRejectedValue(new Error('网络错误'))
    const wrapper = mountDialog()
    const comp = wrapper.findComponent(OCRUploadDialog)
    const vm = comp.vm as any
    vm.result = { confidence: 0.9, source_format: 'txt', measurements: { a: 1 }, layout_hints: [] }
    vm.sourceFile = new File(['data'], 'report.txt')
    await vm.apply()
    expect((wrapper as any).__naive.message.warning).toHaveBeenCalledWith(
      expect.stringContaining('备份失败'),
    )
    expect(comp.emitted('extracted')).toBeTruthy()
  })

  it('apply 后重置状态', async () => {
    mockUploadFile.mockResolvedValue({})
    const wrapper = mountDialog()
    const comp = wrapper.findComponent(OCRUploadDialog)
    const vm = comp.vm as any
    vm.result = { confidence: 0.9, source_format: 'txt', measurements: {}, layout_hints: [] }
    vm.sourceFile = new File(['data'], 'report.txt')
    await vm.apply()
    expect(vm.result).toBeNull()
    expect(vm.sourceFile).toBeNull()
  })

  it('entityType/entityId 传递给 uploadFile', async () => {
    mockUploadFile.mockResolvedValue({})
    const wrapper = mountDialog({ entityType: 'order', entityId: 'ord-9' })
    const vm = wrapper.findComponent(OCRUploadDialog).vm as any
    vm.result = { confidence: 0.9, source_format: 'txt', measurements: {}, layout_hints: [] }
    vm.sourceFile = new File(['data'], 'report.txt')
    await vm.apply()
    expect(mockUploadFile).toHaveBeenCalledWith(expect.objectContaining({
      entity_type: 'order',
      entity_id: 'ord-9',
    }))
  })
})
