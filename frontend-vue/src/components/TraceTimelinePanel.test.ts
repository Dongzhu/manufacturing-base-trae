import { describe, it, expect, vi, beforeEach } from 'vitest'
import { nextTick, ref } from 'vue'
import { NSpin, NButton, NSpace, NTag, NSelect } from 'naive-ui'
import { mountWithPlugins } from '@/test-utils'
import TraceTimelinePanel from './TraceTimelinePanel.vue'

const mockPush = vi.fn()
vi.mock('vue-router', () => ({
  useRouter: () => ({ push: mockPush }),
}))

// mock useTraceTimeline，控制 items/loading/error
const itemsRef = ref<any[]>([])
const loadingRef = ref(false)
const errorRef = ref<string | null>(null)
const mockReload = vi.fn()
vi.mock('@/composables/useTraceTimeline', () => ({
  useTraceTimeline: () => ({
    items: itemsRef,
    loading: loadingRef,
    error: errorRef,
    reload: mockReload,
  }),
}))

// mock useTraceTimelineSort
const sortModeRef = ref<'time_asc' | 'time_desc' | 'stage_asc' | 'stage_desc'>('time_asc')
const mockSortOptions = [
  { label: '时间升序', value: 'time_asc' },
  { label: '时间倒序', value: 'time_desc' },
]
vi.mock('@/composables/useTraceTimelineSort', () => ({
  useTraceTimelineSort: () => ({
    sortMode: sortModeRef,
    sortOptions: mockSortOptions,
  }),
}))

const NoAttrs = (template: string, props: string[] = []) => ({
  inheritAttrs: false,
  props,
  template,
})

function mountPanel(props: Record<string, unknown> = {}) {
  return mountWithPlugins(TraceTimelinePanel, {
    props: {
      correlationId: 'corr-1',
      ...props,
    },
    global: {
      stubs: {
        [NSpin.name]: NoAttrs('<div class="n-spin"><slot /></div>'),
        [NButton.name]: NoAttrs('<button class="n-button" @click="$emit(\'click\', $event)"><slot /></button>'),
        [NSpace.name]: NoAttrs('<div class="n-space"><slot /></div>'),
        [NTag.name]: NoAttrs('<span class="n-tag"><slot /></span>'),
        [NSelect.name]: NoAttrs('<div class="n-select"></div>'),
        TraceTimeline: NoAttrs('<div class="trace-timeline-stub" :items="JSON.stringify(items)" :empty-text="emptyText" :sort-mode="sortMode" :highlight-entity-id="highlightEntityId"><slot /></div>', ['items', 'emptyText', 'sortMode', 'highlightEntityId']),
      },
    },
  })
}

describe('TraceTimelinePanel', () => {
  beforeEach(() => {
    mockPush.mockReset()
    mockReload.mockReset()
    // 默认值
    itemsRef.value = []
    loadingRef.value = false
    errorRef.value = null
    sortModeRef.value = 'time_asc'
  })

  it('无 correlationId 时不渲染面板', () => {
    const wrapper = mountPanel({ correlationId: undefined })
    expect(wrapper.find('.trace-panel').exists()).toBe(false)
  })

  it('有 correlationId 时渲染面板', () => {
    const wrapper = mountPanel()
    expect(wrapper.find('.trace-panel').exists()).toBe(true)
  })

  it('默认 title 为"追溯时间轴"', () => {
    const wrapper = mountPanel()
    expect(wrapper.html()).toContain('追溯时间轴')
  })

  it('自定义 title 渲染', () => {
    const wrapper = mountPanel({ title: '工序历史' })
    expect(wrapper.html()).toContain('工序历史')
  })

  it('默认 emptyText 为"暂无追溯记录"', () => {
    const wrapper = mountPanel()
    const comp = wrapper.findComponent(TraceTimelinePanel)
    const vm = comp.vm as any
    expect(vm.emptyText).toBe('暂无追溯记录')
  })

  it('自定义 emptyText', () => {
    const wrapper = mountPanel({ emptyText: '暂未开工' })
    const comp = wrapper.findComponent(TraceTimelinePanel)
    const vm = comp.vm as any
    expect(vm.emptyText).toBe('暂未开工')
  })

  it('默认 showGraphLink=true', () => {
    const wrapper = mountPanel()
    const comp = wrapper.findComponent(TraceTimelinePanel)
    const vm = comp.vm as any
    expect(vm.showGraphLink).toBe(true)
  })

  it('showGraphLink=false 时不渲染"全链路图谱"按钮', async () => {
    itemsRef.value = [{ id: '1' }]
    const wrapper = mountPanel({ showGraphLink: false })
    await nextTick()
    const buttons = wrapper.findAll('.n-button')
    const graphBtn = buttons.find((b) => (b.text() ?? '').includes('全链路图谱'))
    expect(graphBtn).toBeUndefined()
  })

  it('showGraphLink=true 且有数据时渲染"全链路图谱"按钮', async () => {
    itemsRef.value = [{ id: '1' }]
    const wrapper = mountPanel()
    await nextTick()
    const buttons = wrapper.findAll('.n-button')
    const graphBtn = buttons.find((b) => (b.text() ?? '').includes('全链路图谱'))
    expect(graphBtn).toBeTruthy()
  })

  it('有数据且非 loading 时显示事件条数 NTag', async () => {
    itemsRef.value = [{ id: '1' }, { id: '2' }]
    const wrapper = mountPanel()
    await nextTick()
    expect(wrapper.html()).toContain('2 条')
  })

  it('点击"全链路图谱"调用 router.push', async () => {
    itemsRef.value = [{ id: '1' }]
    const wrapper = mountPanel()
    await nextTick()
    const buttons = wrapper.findAll('.n-button')
    const graphBtn = buttons.find((b) => (b.text() ?? '').includes('全链路图谱'))
    await graphBtn!.trigger('click')
    expect(mockPush).toHaveBeenCalledWith({
      name: 'trace-graph',
      query: { id: 'corr-1' },
    })
  })

  it('openGraph 在无 correlationId 时不跳转', () => {
    const wrapper = mountPanel({ correlationId: undefined })
    const comp = wrapper.findComponent(TraceTimelinePanel)
    const vm = comp.vm as any
    vm.openGraph()
    expect(mockPush).not.toHaveBeenCalled()
  })

  it('有 error 时渲染重试按钮', async () => {
    errorRef.value = '加载失败'
    const wrapper = mountPanel()
    await nextTick()
    const buttons = wrapper.findAll('.n-button')
    const retryBtn = buttons.find((b) => (b.text() ?? '').includes('重试'))
    expect(retryBtn).toBeTruthy()
  })

  it('点击重试按钮调用 reload', async () => {
    errorRef.value = '加载失败'
    const wrapper = mountPanel()
    await nextTick()
    const buttons = wrapper.findAll('.n-button')
    const retryBtn = buttons.find((b) => (b.text() ?? '').includes('重试'))
    await retryBtn!.trigger('click')
    expect(mockReload).toHaveBeenCalled()
  })

  it('有 error 时显示错误信息文本', async () => {
    errorRef.value = '加载失败'
    const wrapper = mountPanel()
    await nextTick()
    expect(wrapper.find('.trace-error').exists()).toBe(true)
    expect(wrapper.html()).toContain('加载失败')
  })

  it('无 error 时不渲染 trace-error 元素', async () => {
    const wrapper = mountPanel()
    await nextTick()
    expect(wrapper.find('.trace-error').exists()).toBe(false)
  })

  it('有 error 时不渲染 TraceTimeline 子组件', async () => {
    errorRef.value = '加载失败'
    const wrapper = mountPanel()
    await nextTick()
    expect(wrapper.find('.trace-timeline-stub').exists()).toBe(false)
  })

  it('无 error 时渲染 TraceTimeline 子组件', async () => {
    const wrapper = mountPanel()
    await nextTick()
    expect(wrapper.find('.trace-timeline-stub').exists()).toBe(true)
  })

  it('reloadToken 默认为 undefined', () => {
    const wrapper = mountPanel()
    const comp = wrapper.findComponent(TraceTimelinePanel)
    const vm = comp.vm as any
    expect(vm.reloadToken).toBeUndefined()
  })

  it('传入 reloadToken prop', () => {
    const wrapper = mountPanel({ reloadToken: 5 })
    const comp = wrapper.findComponent(TraceTimelinePanel)
    const vm = comp.vm as any
    expect(vm.reloadToken).toBe(5)
  })

  it('highlightEntityId 透传给 TraceTimeline', async () => {
    const wrapper = mountPanel({ highlightEntityId: 'po-1' })
    await nextTick()
    const timeline = wrapper.find('.trace-timeline-stub')
    expect(timeline.attributes('highlight-entity-id')).toBe('po-1')
  })

  it('hasData 在 items 为空时为 false', () => {
    itemsRef.value = []
    const wrapper = mountPanel()
    const comp = wrapper.findComponent(TraceTimelinePanel)
    const vm = comp.vm as any
    expect(vm.hasData).toBe(false)
  })

  it('hasData 在 items 非空时为 true', async () => {
    itemsRef.value = [{ id: '1' }]
    const wrapper = mountPanel()
    await nextTick()
    const comp = wrapper.findComponent(TraceTimelinePanel)
    const vm = comp.vm as any
    expect(vm.hasData).toBe(true)
    expect(vm.eventCount).toBe(1)
  })

  it('渲染排序下拉框', () => {
    const wrapper = mountPanel()
    expect(wrapper.find('.n-select').exists()).toBe(true)
  })
})
