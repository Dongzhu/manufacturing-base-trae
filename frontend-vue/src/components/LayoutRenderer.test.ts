import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import LayoutRenderer from './LayoutRenderer.vue'
import { mountWithPlugins } from '@/test-utils'

const mockRenderLayoutToDocument = vi.fn()
vi.mock('@/utils/visualEditor/layout/renderer', () => ({
  renderLayoutToDocument: (...args: unknown[]) => mockRenderLayoutToDocument(...args),
}))

beforeEach(() => {
  mockRenderLayoutToDocument.mockReset()
  mockRenderLayoutToDocument.mockReturnValue('<html><body>mock</body></html>')
})

afterEach(() => {
  vi.restoreAllMocks()
})

async function waitForDebounce(ms = 300) {
  await new Promise((r) => setTimeout(r, ms))
}

function mountRenderer(props: Record<string, unknown> = {}) {
  return mountWithPlugins(LayoutRenderer, {
    props: {
      config: { components: [], areas: [] },
      ...props,
    },
  })
}

describe('LayoutRenderer', () => {
  it('config 为 null 时渲染空状态', () => {
    const wrapper = mountRenderer({ config: null })
    const text = wrapper.text()
    expect(text).toContain('暂无布局配置')
  })

  it('config 为 undefined 时渲染空状态', () => {
    const wrapper = mountRenderer({ config: undefined })
    expect(wrapper.text()).toContain('暂无布局配置')
  })

  it('有 config 时渲染 iframe', async () => {
    const wrapper = mountRenderer()
    await waitForDebounce()
    const iframe = wrapper.find('iframe')
    expect(iframe.exists()).toBe(true)
  })

  it('iframe 使用 sandbox="allow-same-origin"', async () => {
    const wrapper = mountRenderer()
    await waitForDebounce()
    const iframe = wrapper.find('iframe')
    expect(iframe.attributes('sandbox')).toBe('allow-same-origin')
  })

  it('height prop 设置 iframe 高度', async () => {
    const wrapper = mountRenderer({ height: '800px' })
    await waitForDebounce()
    const iframe = wrapper.find('iframe')
    expect(iframe.attributes('style')).toContain('height')
  })

  it('bordered=true（默认）添加 bordered class', () => {
    const wrapper = mountRenderer()
    expect(wrapper.find('.layout-renderer.bordered').exists()).toBe(true)
  })

  it('bordered=false 不添加 bordered class', () => {
    const wrapper = mountRenderer({ bordered: false })
    expect(wrapper.find('.layout-renderer.bordered').exists()).toBe(false)
  })

  it('printMode=true 添加 print-mode class', () => {
    const wrapper = mountRenderer({ printMode: true })
    expect(wrapper.find('.layout-renderer.print-mode').exists()).toBe(true)
  })

  it('初始 rendering 状态为 true', () => {
    const wrapper = mountRenderer()
    const vm = wrapper.findComponent(LayoutRenderer).vm as any
    expect(vm.rendering).toBe(true)
  })

  it('防抖后调用 renderLayoutToDocument', async () => {
    const wrapper = mountRenderer()
    await waitForDebounce()
    expect(mockRenderLayoutToDocument).toHaveBeenCalled()
  })

  it('renderLayoutToDocument 返回的 HTML 设置到 srcdoc', async () => {
    mockRenderLayoutToDocument.mockReturnValue('<html><body>custom</body></html>')
    const wrapper = mountRenderer()
    await waitForDebounce()
    const iframe = wrapper.find('iframe')
    expect(iframe.attributes('srcdoc')).toContain('custom')
  })

  it('config 为 null 时不调用 renderLayoutToDocument', async () => {
    mockRenderLayoutToDocument.mockClear()
    const wrapper = mountRenderer({ config: null })
    await waitForDebounce()
    expect(mockRenderLayoutToDocument).not.toHaveBeenCalled()
  })

  it('HTML 包含打印样式', async () => {
    mockRenderLayoutToDocument.mockReturnValue('<html><head></head><body>content</body></html>')
    const wrapper = mountRenderer()
    await waitForDebounce()
    const iframe = wrapper.find('iframe')
    const srcdoc = iframe.attributes('srcdoc') || ''
    expect(srcdoc).toContain('@media print')
  })

  it('schemaFields 传入默认上下文', async () => {
    mockRenderLayoutToDocument.mockReturnValue('<html></html>')
    const wrapper = mountRenderer({
      schemaFields: [
        { key: 'thickness', type: 'number', min: 5, label: '厚度' },
        { key: 'color', type: 'text', label: '颜色' },
      ],
    })
    await waitForDebounce()
    expect(mockRenderLayoutToDocument).toHaveBeenCalled()
    const ctxArg = mockRenderLayoutToDocument.mock.calls[0][1]
    expect(ctxArg.measurements.thickness).toBe(5)
    expect(ctxArg.measurements.color).toBe('示例值')
  })

  it('context prop 合并到默认上下文', async () => {
    mockRenderLayoutToDocument.mockReturnValue('<html></html>')
    const wrapper = mountRenderer({
      context: { inspectionNo: 'CUSTOM-001' },
    })
    await waitForDebounce()
    const ctxArg = mockRenderLayoutToDocument.mock.calls[0][1]
    expect(ctxArg.inspectionNo).toBe('CUSTOM-001')
  })

  it('防抖后 rendering 状态为 false', async () => {
    const wrapper = mountRenderer()
    await waitForDebounce()
    const vm = wrapper.findComponent(LayoutRenderer).vm as any
    expect(vm.rendering).toBe(false)
  })
})
