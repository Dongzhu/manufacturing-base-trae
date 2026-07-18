import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { NButton, NUpload, NDropdown, NModal, NSpace } from 'naive-ui'
import ImportExportToolbar from './ImportExportToolbar.vue'
import { mountWithPlugins } from '@/test-utils'

const mockExportEntity = vi.fn()
const mockImportEntity = vi.fn()
vi.mock('@/api/dataio', () => ({
  exportEntity: (...args: unknown[]) => mockExportEntity(...args),
  importEntity: (...args: unknown[]) => mockImportEntity(...args),
}))

vi.mock('@/config/displayLabels', () => ({
  formatFileFormat: (f: string) => f.toUpperCase(),
}))

vi.mock('@/config/entityCapabilities', () => ({
  getEntityCapability: (entity: string) => {
    if (entity === 'readonly') return { import: false, export: false }
    if (entity === 'import-only') return { import: true, export: false }
    return { import: true, export: true }
  },
}))

beforeEach(() => {
  mockExportEntity.mockReset()
  mockImportEntity.mockReset()
})

afterEach(() => {
  vi.restoreAllMocks()
})

// naive-ui 组件的内部 name 无 N 前缀（NButton.name === 'Button'），
// mountWithPlugins 默认 stub 键 'n-button' 不匹配。这里用组件实际 name 显式 stub
// 并透传 slot，避免真实渲染触发 jsdom 的 insertBefore / setAttribute / css-render 错误。
function mountToolbar(props: Record<string, unknown>) {
  return mountWithPlugins(ImportExportToolbar, {
    props: { entity: 'order', ...props },
    global: {
      stubs: {
        [NButton.name]: { template: '<button class="n-button"><slot /></button>' },
        [NUpload.name]: { template: '<div class="upload-stub"><slot /></div>' },
        [NDropdown.name]: { template: '<div class="dropdown-stub"><slot /></div>' },
        [NModal.name]: true,
        [NSpace.name]: { template: '<div class="n-space"><slot /></div>' },
      },
    },
  })
}

describe('ImportExportToolbar', () => {
  it('默认渲染导出和导入按钮', () => {
    const wrapper = mountToolbar({})
    const text = wrapper.text()
    expect(text).toContain('导出')
    expect(text).toContain('导入')
  })

  it('label prop 追加到按钮文案', () => {
    const wrapper = mountToolbar({ label: '订单' })
    const text = wrapper.text()
    expect(text).toContain('导出订单')
    expect(text).toContain('导入订单')
  })

  it('importable=false 时不渲染导入按钮', () => {
    const wrapper = mountToolbar({ importable: false })
    const text = wrapper.text()
    expect(text).not.toContain('导入')
    expect(text).toContain('导出')
  })

  it('exportable=false 时不渲染导出按钮', () => {
    const wrapper = mountToolbar({ exportable: false })
    const text = wrapper.text()
    expect(text).not.toContain('导出')
    expect(text).toContain('导入')
  })

  it('entity capability 控制可见性（readonly）', () => {
    const wrapper = mountToolbar({ entity: 'readonly' })
    const text = wrapper.text()
    expect(text).not.toContain('导出')
    expect(text).not.toContain('导入')
  })

  it('entity capability import-only 只显示导入', () => {
    const wrapper = mountToolbar({ entity: 'import-only' })
    const text = wrapper.text()
    expect(text).toContain('导入')
    expect(text).not.toContain('导出')
  })

  it('导出成功调用 exportEntity', async () => {
    const blob = new Blob(['data'], { type: 'text/csv' })
    const mockResponse = {
      ok: true,
      headers: { get: () => 'attachment; filename="orders.csv"' },
      blob: () => Promise.resolve(blob),
    }
    mockExportEntity.mockResolvedValue(mockResponse)

    const wrapper = mountToolbar({})
    // 在 mount 之后 spy document.createElement，避免破坏 Vue 渲染
    const clickSpy = vi.fn()
    const anchorMock = { click: clickSpy, href: '', download: '' }
    const createElementSpy = vi.spyOn(document, 'createElement').mockReturnValue(anchorMock as any)
    const urlSpy = vi.spyOn(URL, 'createObjectURL').mockReturnValue('blob:test')
    const revokeSpy = vi.spyOn(URL, 'revokeObjectURL').mockImplementation(() => {})

    const vm = wrapper.findComponent(ImportExportToolbar).vm as any
    await vm.onExport('csv')

    expect(mockExportEntity).toHaveBeenCalledWith('order', 'csv', undefined)
    expect(clickSpy).toHaveBeenCalled()
    expect((wrapper as any).__naive.message.success).toHaveBeenCalled()

    createElementSpy.mockRestore()
    urlSpy.mockRestore()
    revokeSpy.mockRestore()
  })

  it('导出失败显示错误消息', async () => {
    mockExportEntity.mockResolvedValue({
      ok: false,
      headers: { get: () => null },
      blob: () => Promise.resolve(new Blob()),
    })
    const wrapper = mountToolbar({})
    const vm = wrapper.findComponent(ImportExportToolbar).vm as any
    await vm.onExport('csv')
    expect((wrapper as any).__naive.message.error).toHaveBeenCalled()
  })

  it('导入成功显示结果', async () => {
    mockImportEntity.mockResolvedValue({
      data: { success_rows: 10, failed_rows: 2, errors: ['行3: 格式错误'] },
    })
    const wrapper = mountToolbar({})
    const comp = wrapper.findComponent(ImportExportToolbar)
    const vm = comp.vm as any
    await vm.onImport({ file: { file: new File(['data'], 'test.csv') } as any })
    expect(mockImportEntity).toHaveBeenCalled()
    expect((wrapper as any).__naive.message.success).toHaveBeenCalled()
    expect(vm.showResult).toBe(true)
    expect(vm.importSummary).toContain('成功 10 行')
    expect(vm.importErrors).toHaveLength(1)
    expect(comp.emitted('imported')).toBeTruthy()
  })

  it('导入失败显示错误消息', async () => {
    mockImportEntity.mockRejectedValue(new Error('网络错误'))
    const wrapper = mountToolbar({})
    const vm = wrapper.findComponent(ImportExportToolbar).vm as any
    await vm.onImport({ file: { file: new File(['data'], 'test.csv') } as any })
    expect((wrapper as any).__naive.message.error).toHaveBeenCalledWith('网络错误')
  })

  it('exportParams 传递给 exportEntity', async () => {
    const mockResponse = {
      ok: true,
      headers: { get: () => null },
      blob: () => Promise.resolve(new Blob()),
    }
    mockExportEntity.mockResolvedValue(mockResponse)

    const wrapper = mountToolbar({ exportParams: { status: 'active' } })
    const createElementSpy = vi.spyOn(document, 'createElement').mockReturnValue({ click: vi.fn(), href: '', download: '' } as any)
    const urlSpy = vi.spyOn(URL, 'createObjectURL').mockReturnValue('blob:test')
    const revokeSpy = vi.spyOn(URL, 'revokeObjectURL').mockImplementation(() => {})

    const vm = wrapper.findComponent(ImportExportToolbar).vm as any
    await vm.onExport('json')
    expect(mockExportEntity).toHaveBeenCalledWith('order', 'json', { status: 'active' })

    createElementSpy.mockRestore()
    urlSpy.mockRestore()
    revokeSpy.mockRestore()
  })
})
