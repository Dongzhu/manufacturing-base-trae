import { describe, it, expect, vi, beforeEach } from 'vitest'
import { nextTick } from 'vue'
import { createPinia, setActivePinia, type Pinia } from 'pinia'
import WorkContextBar from './WorkContextBar.vue'
import { mountWithPlugins } from '@/test-utils'
import { useWorkContextStore } from '@/stores/workContext'

const mockPush = vi.fn()
vi.mock('vue-router', () => ({
  useRouter: () => ({ push: mockPush }),
}))

describe('WorkContextBar', () => {
  let pinia: Pinia

  beforeEach(() => {
    mockPush.mockClear()
    pinia = createPinia()
    setActivePinia(pinia)
  })

  function mountBar() {
    return mountWithPlugins(WorkContextBar, { pinia })
  }

  it('ctx.isScoped=false 时不渲染 NAlert', () => {
    const wrapper = mountBar()
    expect(wrapper.find('.work-context-bar').exists()).toBe(false)
  })

  it('ctx.isScoped=true（项目模式）时渲染 NAlert', async () => {
    const store = useWorkContextStore()
    store.enterProject({
      id: 'p-1',
      code: 'PRJ001',
      name: '测试项目',
      root_correlation_id: 'corr-1',
      flow_line_id: 'standard',
      current_stage: 'procurement',
    })
    const wrapper = mountBar()
    await nextTick()
    expect(wrapper.find('.work-context-bar').exists()).toBe(true)
  })

  it('ctx.isScoped=true（批次模式）时渲染 NAlert', async () => {
    const store = useWorkContextStore()
    store.enterBatch({
      id: 'b-1',
      lot_no: 'LOT2024',
      material_name: '铝合金',
      project_id: 'p-1',
      flow_line_id: 'standard',
      current_stage: 'production',
      correlation_id: 'c-1',
    })
    const wrapper = mountBar()
    await nextTick()
    expect(wrapper.find('.work-context-bar').exists()).toBe(true)
  })

  it('渲染 bannerText 文案', async () => {
    const store = useWorkContextStore()
    store.enterProject({
      id: 'p-1',
      code: 'PRJ001',
      name: '智造项目',
      root_correlation_id: 'c',
      flow_line_id: 'standard',
      current_stage: 'procurement',
    })
    const wrapper = mountBar()
    await nextTick()
    expect(wrapper.find('.context-title').text()).toContain('当前项目：PRJ001 · 智造项目')
  })

  it('渲染「隔离视图」标签', async () => {
    const store = useWorkContextStore()
    store.enterProject({
      id: 'p-1',
      code: 'P',
      name: '项目',
      root_correlation_id: 'c',
      flow_line_id: 'standard',
      current_stage: 'procurement',
    })
    const wrapper = mountBar()
    await nextTick()
    expect(wrapper.text()).toContain('隔离视图')
  })

  it('渲染 hint 工序提示文案', async () => {
    const store = useWorkContextStore()
    store.enterProject({
      id: 'p-1',
      code: 'P',
      name: '项目',
      root_correlation_id: 'c',
      flow_line_id: 'standard',
      current_stage: 'production',
    })
    const wrapper = mountBar()
    await nextTick()
    const hint = wrapper.find('.hint')
    expect(hint.exists()).toBe(true)
    expect(hint.text()).toContain('当前工序')
    expect(hint.text()).toContain('生产制造')
  })

  it('点击「退出隔离」调用 ctx.enterGlobal 并跳转 dashboard', async () => {
    const store = useWorkContextStore()
    store.enterProject({
      id: 'p-1',
      code: 'P',
      name: '项目',
      root_correlation_id: 'c',
      flow_line_id: 'standard',
      current_stage: 'procurement',
    })
    expect(store.isScoped).toBe(true)
    const wrapper = mountBar()
    await nextTick()
    const buttons = wrapper.findAll('.n-button')
    const exitBtn = buttons.find((b) => (b.text() ?? '').includes('退出隔离'))
    expect(exitBtn).toBeTruthy()
    await exitBtn!.trigger('click')
    expect(store.isScoped).toBe(false)
    expect(store.mode).toBe('global')
    expect(mockPush).toHaveBeenCalledWith({ name: 'dashboard' })
  })

  it('点击「驾驶舱指标」跳转 dashboard 但不退出隔离', async () => {
    const store = useWorkContextStore()
    store.enterProject({
      id: 'p-1',
      code: 'P',
      name: '项目',
      root_correlation_id: 'c',
      flow_line_id: 'standard',
      current_stage: 'procurement',
    })
    const wrapper = mountBar()
    await nextTick()
    const buttons = wrapper.findAll('.n-button')
    const dashboardBtn = buttons.find((b) => (b.text() ?? '').includes('驾驶舱指标'))
    expect(dashboardBtn).toBeTruthy()
    await dashboardBtn!.trigger('click')
    // 仍处于隔离视图
    expect(store.isScoped).toBe(true)
    expect(mockPush).toHaveBeenCalledWith({ name: 'dashboard' })
  })

  it('无 current_stage 时 hint 为空但仍渲染 NAlert', async () => {
    const store = useWorkContextStore()
    store.enterProject({
      id: 'p-1',
      code: 'P',
      name: '项目',
      root_correlation_id: 'c',
      flow_line_id: 'standard',
      current_stage: undefined as unknown as string,
    })
    const wrapper = mountBar()
    await nextTick()
    expect(wrapper.find('.work-context-bar').exists()).toBe(true)
    const hint = wrapper.find('.hint')
    expect(hint.exists()).toBe(true)
    expect(hint.text()).toBe('')
  })
})
