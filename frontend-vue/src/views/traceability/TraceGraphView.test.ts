import { describe, it, expect, vi, beforeEach } from 'vitest'
import { mountWithPlugins } from '@/test-utils'
import { flushPromises } from '@vue/test-utils'
import {
  NButton, NEmpty, NInput, NSelect, NSpace, NSpin,
} from 'naive-ui'
import TraceGraphView from './TraceGraphView.vue'

const mockPush = vi.fn()
const mockBack = vi.fn()
const mockRoute = { query: {} as Record<string, any>, params: {} as Record<string, any> }

vi.mock('vue-router', () => ({
  useRouter: () => ({ push: mockPush, back: mockBack }),
  useRoute: () => mockRoute,
}))

const { timelineState, scopeState } = vi.hoisted(() => ({
  timelineState: {
    itemsValue: [] as any[],
    loadingValue: false,
    errorValue: null as string | null,
  },
  scopeState: {
    scopeLabel: '',
    isScoped: false,
    correlationId: '',
  },
}))

vi.mock('@/composables/useBreakpoints', async () => {
  const { computed } = await vi.importActual('vue')
  return { useBreakpoints: () => ({ isMobile: computed(() => false) }) }
})

vi.mock('@/composables/useWorkScope', async () => {
  const { computed } = await vi.importActual('vue')
  return {
    useWorkScope: () => ({
      ctx: { correlation_id: scopeState.correlationId },
      scopeParams: computed(() => ({})),
      isScoped: computed(() => scopeState.isScoped),
      label: computed(() => scopeState.scopeLabel),
    }),
  }
})

vi.mock('@/composables/useTraceTimeline', async () => {
  const { ref, computed } = await vi.importActual('vue')
  return {
    useTraceTimeline: () => ({
      items: computed(() => timelineState.itemsValue),
      loading: computed(() => timelineState.loadingValue),
      error: computed(() => timelineState.errorValue),
      reload: vi.fn(async () => {}),
    }),
  }
})

vi.mock('@/composables/useTraceTimelineSort', async () => {
  const { ref } = await vi.importActual('vue')
  return {
    useTraceTimelineSort: () => ({
      sortMode: ref('time-desc'),
      sortOptions: [
        { label: '时间倒序', value: 'time-desc' },
        { label: '时间正序', value: 'time-asc' },
      ],
    }),
  }
})

vi.mock('@/components/EntityLinkagePanel.vue', () => ({
  default: {
    name: 'EntityLinkagePanel',
    props: ['correlationId', 'compact'],
    template: '<div class="entity-linkage-panel-stub" />',
  },
}))
vi.mock('@/components/TraceTimeline.vue', () => ({
  default: {
    name: 'TraceTimeline',
    props: ['items', 'sortMode'],
    template: '<div class="trace-timeline-stub"><div v-for="(item, i) in items" :key="i" class="timeline-item">{{ item.title }}</div></div>',
  },
}))
vi.mock('@/components/EmptyHint.vue', () => ({
  default: {
    name: 'EmptyHint',
    props: ['title', 'description', 'actionLabel'],
    emits: ['action'],
    template: '<div class="empty-hint-stub">{{ title }}</div>',
  },
}))

const stubs = {
  [NButton.name]: { props: ['type', 'loading', 'size', 'quaternary'], template: '<button class="n-button" @click="$emit(\'click\')"><slot /></button>' },
  [NInput.name]: { props: ['value'], template: '<input class="n-input" :value="value" />', emits: ['update:value'] },
  [NSelect.name]: { props: ['value', 'options', 'size'], template: '<select class="n-select" />', emits: ['update:value'] },
  [NSpace.name]: { props: ['size', 'vertical'], template: '<div class="n-space"><slot /></div>' },
  [NSpin.name]: { props: ['show'], template: '<div class="n-spin"><slot /></div>' },
  [NEmpty.name]: { props: ['description'], template: '<div class="n-empty">{{ description }}</div>' },
}

function mountView() {
  return mountWithPlugins(TraceGraphView, {
    stubNaiveComponents: false,
    global: { stubs },
  })
}

describe('TraceGraphView', () => {
  beforeEach(() => {
    mockPush.mockClear()
    mockBack.mockClear()
    mockRoute.query = {}
    timelineState.itemsValue = []
    timelineState.loadingValue = false
    timelineState.errorValue = null
    scopeState.scopeLabel = ''
    scopeState.isScoped = false
    scopeState.correlationId = ''
  })

  it('渲染页面标题', () => {
    const wrapper = mountView()
    expect(wrapper.text()).toContain('全链路追溯')
  })

  it('渲染返回按钮', () => {
    const wrapper = mountView()
    const backBtn = wrapper.findAll('.n-button').find((b) => b.text().includes('返回'))
    expect(backBtn).toBeTruthy()
  })

  it('点击返回按钮调用 router.back', async () => {
    const wrapper = mountView()
    const backBtn = wrapper.findAll('.n-button').find((b) => b.text().includes('返回'))
    await backBtn!.trigger('click')
    expect(mockBack).toHaveBeenCalled()
  })

  it('非 scoped 模式显示默认副标题', () => {
    const wrapper = mountView()
    expect(wrapper.text()).toContain('输入链路标识，查看跨模块关联节点与时间线')
  })

  it('scoped 模式显示工作上下文副标题', () => {
    scopeState.isScoped = true
    scopeState.correlationId = 'corr-1'
    scopeState.scopeLabel = '项目A · 批次B'
    mockRoute.query = { id: 'corr-1' }
    const wrapper = mountView()
    expect(wrapper.text()).toContain('当前工作上下文')
    expect(wrapper.text()).toContain('项目A · 批次B')
  })

  it('无 traceId 时显示 NEmpty 引导提示', () => {
    const wrapper = mountView()
    expect(wrapper.find('.n-empty').exists()).toBe(true)
    expect(wrapper.text()).toContain('请输入链路标识')
  })

  it('有 traceId 但无数据时显示 EmptyHint', async () => {
    mockRoute.query = { id: 'corr-1' }
    const wrapper = mountView()
    await flushPromises()
    expect(wrapper.find('.empty-hint-stub').exists()).toBe(true)
    expect(wrapper.find('.empty-hint-stub').text()).toContain('暂无追溯节点')
  })

  it('有数据时渲染 TraceTimeline', async () => {
    mockRoute.query = { id: 'corr-1' }
    timelineState.itemsValue = [
      { id: 't1', title: '事件A' },
      { id: 't2', title: '事件B' },
    ]
    const wrapper = mountView()
    await flushPromises()
    expect(wrapper.find('.trace-timeline-stub').exists()).toBe(true)
    expect(wrapper.findAll('.timeline-item')).toHaveLength(2)
    expect(wrapper.text()).toContain('共 2 条追溯记录')
  })

  it('加载中显示 NSpin', async () => {
    mockRoute.query = { id: 'corr-1' }
    timelineState.loadingValue = true
    const wrapper = mountView()
    await flushPromises()
    expect(wrapper.find('.n-spin').exists()).toBe(true)
  })

  it('出错时显示错误信息和重试按钮', async () => {
    mockRoute.query = { id: 'corr-1' }
    timelineState.errorValue = '加载失败'
    const wrapper = mountView()
    await flushPromises()
    expect(wrapper.text()).toContain('加载失败')
    const retryBtn = wrapper.findAll('.n-button').find((b) => b.text().includes('重试'))
    expect(retryBtn).toBeTruthy()
  })

  it('有 traceId 时渲染 EntityLinkagePanel', async () => {
    mockRoute.query = { id: 'corr-1' }
    const wrapper = mountView()
    await flushPromises()
    expect(wrapper.find('.entity-linkage-panel-stub').exists()).toBe(true)
  })

  it('渲染查询按钮', () => {
    const wrapper = mountView()
    const btn = wrapper.findAll('.n-button').find((b) => b.text().includes('查询'))
    expect(btn).toBeTruthy()
  })
})
