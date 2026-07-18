import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { NCard, NSelect, NInput, NButton, NTag, NSkeleton, NEmpty, NPopover, NGrid, NGridItem, NIcon } from 'naive-ui'
import ReportTemplateGallery from './ReportTemplateGallery.vue'
import { mountWithPlugins } from '@/test-utils'

const mockListCustomTemplates = vi.fn()
vi.mock('@/api/templates', () => ({
  listCustomTemplates: (...args: unknown[]) => mockListCustomTemplates(...args),
}))

beforeEach(() => {
  document.body.innerHTML = ''
  mockListCustomTemplates.mockReset()
  mockListCustomTemplates.mockResolvedValue({ data: [] })
})

afterEach(() => {
  document.body.innerHTML = ''
})

function makeTemplate(overrides: Record<string, unknown> = {}) {
  return {
    id: 'tpl-1',
    template_name: '质检报告模板',
    template_code: 'RPT-001',
    entity_type: 'quality_report',
    description: '系统预置质检报告模板',
    category: 'report',
    is_default: true,
    tags: '质检,默认',
    version: 1,
    content: '<html></html>',
    layout_config: '<html></html>',
    created_at: '2024-01-01T00:00:00Z',
    updated_at: '2024-01-01T00:00:00Z',
    ...overrides,
  }
}

function mountGallery(props: Record<string, unknown> = {}) {
  return mountWithPlugins(ReportTemplateGallery, {
    props: { presetOnly: true, ...props },
    global: {
      stubs: {
        [NCard.name]: { template: '<div class="n-card-stub"><slot /><slot name="header" /></div>' },
        [NSelect.name]: { template: '<div class="n-select-stub"></div>' },
        [NInput.name]: { template: '<div class="n-input-stub"></div>' },
        [NButton.name]: { template: '<button class="n-button"><slot /></button>' },
        [NTag.name]: { template: '<span class="n-tag"><slot /></span>' },
        [NSkeleton.name]: { template: '<div class="n-skeleton-stub"></div>' },
        [NEmpty.name]: { template: '<div class="n-empty-stub"><slot /></div>' },
        [NPopover.name]: { template: '<div class="n-popover-stub"><slot /><slot name="trigger" /></div>' },
        [NGrid.name]: { template: '<div class="n-grid-stub"><slot /></div>' },
        [NGridItem.name]: { template: '<div class="n-grid-item-stub"><slot /></div>' },
        [NIcon.name]: { template: '<span class="n-icon-stub"><slot /></span>' },
      },
    },
  })
}

async function waitForLoad() {
  await new Promise(r => setTimeout(r, 50))
}

describe('ReportTemplateGallery', () => {
  it('渲染工具栏（搜索框 + 业务筛选 + 刷新按钮）', async () => {
    const wrapper = mountGallery()
    await waitForLoad()
    expect(wrapper.find('.gallery-toolbar').exists()).toBe(true)
    expect(wrapper.find('.n-input-stub').exists()).toBe(true)
    expect(wrapper.find('.n-select-stub').exists()).toBe(true)
    expect(wrapper.text()).toContain('刷新')
  })

  it('渲染主题色样例区（5 套）', async () => {
    const wrapper = mountGallery()
    await waitForLoad()
    expect(wrapper.find('.theme-row').exists()).toBe(true)
    expect(wrapper.findAll('.theme-card').length).toBe(5)
    expect(wrapper.text()).toContain('主题色样例')
  })

  it('渲染主题色样例名称', async () => {
    const wrapper = mountGallery()
    await waitForLoad()
    expect(wrapper.text()).toContain('蓝商务')
    expect(wrapper.text()).toContain('绿质检')
    expect(wrapper.text()).toContain('橙警示')
    expect(wrapper.text()).toContain('紫高端')
    expect(wrapper.text()).toContain('暗色科技')
  })

  it('onMounted 调用 listCustomTemplates', async () => {
    mountGallery()
    await waitForLoad()
    expect(mockListCustomTemplates).toHaveBeenCalled()
    expect(mockListCustomTemplates).toHaveBeenCalledWith(expect.objectContaining({ status: 'active', page_size: 100 }))
  })

  it('loading=true 时渲染骨架屏', async () => {
    mockListCustomTemplates.mockReturnValue(new Promise(() => {})) // 永不 resolve
    const wrapper = mountGallery()
    await waitForLoad()
    expect(wrapper.find('.n-skeleton-stub').exists()).toBe(true)
  })

  it('load 失败时显示 message.error 并清空 templates', async () => {
    mockListCustomTemplates.mockRejectedValue(new Error('网络错误'))
    const wrapper = mountGallery()
    await waitForLoad()
    expect((wrapper as any).__naive.message.error).toHaveBeenCalledWith(
      expect.stringContaining('网络错误'),
    )
    const vm = wrapper.findComponent(ReportTemplateGallery).vm as any
    expect(vm.templates).toEqual([])
  })

  it('load 失败时 message.error 包含未知错误 fallback', async () => {
    mockListCustomTemplates.mockRejectedValue('not-an-error-object')
    const wrapper = mountGallery()
    await waitForLoad()
    expect((wrapper as any).__naive.message.error).toHaveBeenCalledWith(
      expect.stringContaining('未知错误'),
    )
  })

  it('load 成功后渲染业务预置模板卡片', async () => {
    mockListCustomTemplates.mockResolvedValue([makeTemplate()])
    const wrapper = mountGallery()
    await waitForLoad()
    expect(wrapper.text()).toContain('质检报告模板')
    expect(wrapper.text()).toContain('RPT-001')
  })

  it('load 成功返回数组格式', async () => {
    mockListCustomTemplates.mockResolvedValue([makeTemplate(), makeTemplate({ id: 'tpl-2' })])
    const wrapper = mountGallery()
    await waitForLoad()
    const vm = wrapper.findComponent(ReportTemplateGallery).vm as any
    expect(vm.templates).toHaveLength(2)
  })

  it('load 成功返回 { items } 格式', async () => {
    mockListCustomTemplates.mockResolvedValue({ items: [makeTemplate()] })
    const wrapper = mountGallery()
    await waitForLoad()
    const vm = wrapper.findComponent(ReportTemplateGallery).vm as any
    expect(vm.templates).toHaveLength(1)
  })

  it('presetOnly=true 默认只显示 is_default+category=report 模板', async () => {
    mockListCustomTemplates.mockResolvedValue([
      makeTemplate({ id: 'preset-1', is_default: true, category: 'report' }),
      makeTemplate({ id: 'user-1', is_default: false, category: 'report', template_name: '用户自定义' }),
      makeTemplate({ id: 'other-1', is_default: true, category: 'invoice', template_name: '发票模板' }),
    ])
    const wrapper = mountGallery()
    await waitForLoad()
    const vm = wrapper.findComponent(ReportTemplateGallery).vm as any
    expect(vm.filtered.length).toBe(1)
    expect(vm.filtered[0].id).toBe('preset-1')
  })

  it('presetOnly=false 显示全部 active 模板', async () => {
    mockListCustomTemplates.mockResolvedValue([
      makeTemplate({ id: 'preset-1', is_default: true, category: 'report' }),
      makeTemplate({ id: 'user-1', is_default: false, category: 'report', template_name: '用户模板' }),
    ])
    const wrapper = mountGallery({ presetOnly: false })
    await waitForLoad()
    const vm = wrapper.findComponent(ReportTemplateGallery).vm as any
    expect(vm.filtered.length).toBe(2)
  })

  it('搜索关键字按 template_name 过滤', async () => {
    mockListCustomTemplates.mockResolvedValue([
      makeTemplate({ id: 'a', template_name: '质检报告A', is_default: true, category: 'report' }),
      makeTemplate({ id: 'b', template_name: '采购报告B', is_default: true, category: 'report' }),
    ])
    const wrapper = mountGallery()
    await waitForLoad()
    const vm = wrapper.findComponent(ReportTemplateGallery).vm as any
    vm.search = '采购'
    await wrapper.vm.$nextTick()
    expect(vm.filtered.length).toBe(1)
    expect(vm.filtered[0].id).toBe('b')
  })

  it('搜索关键字按 template_code 过滤', async () => {
    mockListCustomTemplates.mockResolvedValue([
      makeTemplate({ id: 'a', template_code: 'RPT-Q-001', is_default: true, category: 'report' }),
      makeTemplate({ id: 'b', template_code: 'RPT-P-002', is_default: true, category: 'report' }),
    ])
    const wrapper = mountGallery()
    await waitForLoad()
    const vm = wrapper.findComponent(ReportTemplateGallery).vm as any
    vm.search = 'P-002'
    await wrapper.vm.$nextTick()
    expect(vm.filtered.length).toBe(1)
    expect(vm.filtered[0].id).toBe('b')
  })

  it('按 entity_type 过滤', async () => {
    mockListCustomTemplates.mockResolvedValue([
      makeTemplate({ id: 'a', entity_type: 'quality_report', is_default: true, category: 'report' }),
      makeTemplate({ id: 'b', entity_type: 'purchase_order', is_default: true, category: 'report' }),
    ])
    const wrapper = mountGallery()
    await waitForLoad()
    const vm = wrapper.findComponent(ReportTemplateGallery).vm as any
    vm.filterEntity = 'purchase_order'
    await wrapper.vm.$nextTick()
    expect(vm.filtered.length).toBe(1)
    expect(vm.filtered[0].id).toBe('b')
  })

  it('entityFilterOptions 从 templates 派生', async () => {
    mockListCustomTemplates.mockResolvedValue([
      makeTemplate({ id: 'a', entity_type: 'quality_report', is_default: false, category: 'report' }),
      makeTemplate({ id: 'b', entity_type: 'shipment', is_default: false, category: 'report' }),
    ])
    const wrapper = mountGallery({ presetOnly: false })
    await waitForLoad()
    const vm = wrapper.findComponent(ReportTemplateGallery).vm as any
    const opts = vm.entityFilterOptions
    expect(opts).toHaveLength(2)
    const labels = opts.map((o: any) => o.label)
    expect(labels).toContain('质检报告')
    expect(labels).toContain('发货报告')
  })

  it('点击主题色样例 emit select 并 message.success', async () => {
    const wrapper = mountGallery()
    await waitForLoad()
    const comp = wrapper.findComponent(ReportTemplateGallery)
    const themeCards = wrapper.findAll('.theme-card')
    expect(themeCards.length).toBe(5)
    await themeCards[0].trigger('click')
    expect(comp.emitted('select')).toBeTruthy()
    const last = comp.emitted('select')!.slice(-1)[0]
    expect(last[0]).toHaveProperty('content')
    expect(last[0]).toHaveProperty('template_code')
    expect((wrapper as any).__naive.message.success).toHaveBeenCalledWith(
      expect.stringContaining('已载入'),
    )
  })

  it('onPick emit select 并 message.success', async () => {
    mockListCustomTemplates.mockResolvedValue([makeTemplate()])
    const wrapper = mountGallery()
    await waitForLoad()
    const comp = wrapper.findComponent(ReportTemplateGallery)
    const vm = comp.vm as any
    vm.onPick(makeTemplate())
    expect(comp.emitted('select')).toBeTruthy()
    expect((wrapper as any).__naive.message.success).toHaveBeenCalledWith(
      expect.stringContaining('已载入'),
    )
  })

  it('isPreset 判断：is_default=true 且 category=report 才是预置', () => {
    const wrapper = mountGallery()
    const vm = wrapper.findComponent(ReportTemplateGallery).vm as any
    expect(vm.isPreset({ is_default: true, category: 'report' })).toBe(true)
    expect(vm.isPreset({ is_default: false, category: 'report' })).toBe(false)
    expect(vm.isPreset({ is_default: true, category: 'invoice' })).toBe(false)
    expect(vm.isPreset({ is_default: false, category: 'invoice' })).toBe(false)
  })

  it('load 暴露给父组件可调用', async () => {
    mockListCustomTemplates.mockResolvedValue([makeTemplate()])
    const wrapper = mountGallery()
    await waitForLoad()
    const comp = wrapper.findComponent(ReportTemplateGallery)
    expect(typeof (comp.vm as any).load).toBe('function')
    mockListCustomTemplates.mockClear()
    await (comp.vm as any).load()
    expect(mockListCustomTemplates).toHaveBeenCalled()
  })

  it('load 成功返回空数组时显示 NEmpty', async () => {
    mockListCustomTemplates.mockResolvedValue([])
    const wrapper = mountGallery()
    await waitForLoad()
    expect(wrapper.find('.n-empty-stub').exists()).toBe(true)
    // NEmpty stub 不渲染 description prop，只检查 stub 存在
  })

  it('load 返回 { data: [] } 格式（向后兼容）', async () => {
    // 注意：源码只处理 Array 或 res.items，不处理 res.data，此处验证不报错
    mockListCustomTemplates.mockResolvedValue({ data: [makeTemplate()] })
    const wrapper = mountGallery()
    await waitForLoad()
    const vm = wrapper.findComponent(ReportTemplateGallery).vm as any
    // 既不是数组也没有 items，所以 templates 应为 []
    expect(vm.templates).toEqual([])
  })
})
