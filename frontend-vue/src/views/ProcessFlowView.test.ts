import { describe, it, expect, vi, beforeEach } from 'vitest'
import { mountWithPlugins } from '@/test-utils'
import { flushPromises } from '@vue/test-utils'
import { NButton, NTag, NDrawer, NDrawerContent, NSpin, NSpace, NEmpty, NProgress } from 'naive-ui'
import ProcessFlowView from './ProcessFlowView.vue'
import { nextTick } from 'vue'

const mockPush = vi.fn()
const mockRouter = { push: mockPush }

vi.mock('vue-router', () => ({
  useRouter: () => mockRouter,
}))

const { state, getTrackerStagesFn, loadTrackerDataFn } = vi.hoisted(() => ({
  state: {
    trackerContextValue: {
      mode: 'project' as const,
      id: 'p-1',
      label: '测试项目',
      code: 'P001',
      flowLineId: 'standard' as const,
      currentStage: 'procurement' as const,
      correlationId: 'corr-1',
      status: 'executing' as const,
    },
    loadingValue: false,
  },
  getTrackerStagesFn: vi.fn(() => []),
  loadTrackerDataFn: vi.fn(async () => {}),
}))

vi.mock('@/composables/useProcessFlow', async () => {
  const { computed } = await vi.importActual('vue')
  return {
    useProcessFlow: () => ({
      trackerContext: computed(() => state.trackerContextValue),
      getTrackerStages: getTrackerStagesFn,
      loading: computed(() => state.loadingValue),
      loadTrackerData: loadTrackerDataFn,
    }),
  }
})

const mockGetTraceLinks = vi.fn(async () => ({ data: { links: [] } }))
vi.mock('@/api/traceability', () => ({
  getTraceLinks: (...args: any[]) => mockGetTraceLinks(...args),
}))

vi.mock('@/config/displayLabels', () => ({
  formatEntityType: (t: string) => t,
  formatStatus: (s: string) => s,
}))

vi.mock('@/config/traceEvents', () => ({
  navigateLinkageHint: vi.fn(),
}))

vi.mock('@/components/ProcessFlowTracker.vue', () => ({
  default: { name: 'ProcessFlowTracker', template: '<div class="tracker-stub" />' },
}))
vi.mock('@/components/ProcessFlowStrip.vue', () => ({
  default: { name: 'ProcessFlowStrip', template: '<div class="strip-stub" />' },
}))

// 用组件实际 name 作为 stub 键（naive-ui 组件名无 N 前缀：NButton.name === 'Button'）
const stubs = {
  [NButton.name]: { template: '<button class="n-button" @click="$emit(\'click\')"><slot /></button>' },
  [NTag.name]: { template: '<span class="n-tag"><slot /></span>' },
  [NDrawer.name]: {
    props: ['show'],
    template: '<div v-if="show" class="n-drawer"><slot /></div>',
  },
  [NDrawerContent.name]: {
    props: ['title'],
    template: '<div class="n-drawer-content"><h3>{{ title }}</h3><slot /></div>',
  },
  [NSpin.name]: { props: ['show'], template: '<div class="n-spin"><slot v-if="!show" /></div>' },
  [NSpace.name]: { template: '<div class="n-space"><slot /></div>' },
  [NEmpty.name]: { props: ['description'], template: '<div class="n-empty">{{ description }}</div>' },
  [NProgress.name]: { props: ['percentage'], template: '<div class="n-progress">{{ percentage }}</div>' },
}

function mountView() {
  return mountWithPlugins(ProcessFlowView, {
    stubNaiveComponents: false,
    global: { stubs },
  })
}

describe('ProcessFlowView', () => {
  beforeEach(() => {
    mockPush.mockClear()
    mockGetTraceLinks.mockClear()
    state.trackerContextValue = {
      mode: 'project',
      id: 'p-1',
      label: '测试项目',
      code: 'P001',
      flowLineId: 'standard',
      currentStage: 'procurement',
      correlationId: 'corr-1',
      status: 'executing',
    }
    getTrackerStagesFn.mockReturnValue([
      { key: 'procurement', icon: '🛒', shortLabel: '采购', label: '采购阶段', status: 'active', description: '采购描述', hint: '提示', route: 'purchase-orders', color: '#165DFF' },
      { key: 'production', icon: '🏭', shortLabel: '生产', label: '生产阶段', status: 'pending', description: '生产描述', hint: '提示', route: 'production-orders', color: '#00B42A' },
    ])
    state.loadingValue = false
  })

  it('渲染页面标题与刷新按钮', () => {
    const wrapper = mountView()
    const text = wrapper.text()
    expect(text).toContain('全链路工序')
    expect(text).toContain('十步工序泳道视图')
    const refreshBtn = wrapper.find('.page-header .n-button')
    expect(refreshBtn.exists()).toBe(true)
  })

  it('渲染 ProcessFlowTracker 与 ProcessFlowStrip 组件', () => {
    const wrapper = mountView()
    expect(wrapper.find('.tracker-stub').exists()).toBe(true)
    expect(wrapper.find('.strip-stub').exists()).toBe(true)
  })

  it('渲染工序泳道节点', () => {
    const wrapper = mountView()
    const lanes = wrapper.findAll('.lane-node')
    expect(lanes).toHaveLength(2)
    expect(lanes[0].classes()).toContain('status-active')
    expect(lanes[0].text()).toContain('采购')
    expect(lanes[1].classes()).toContain('status-pending')
    expect(lanes[1].text()).toContain('生产')
  })

  it('点击工序节点打开抽屉', async () => {
    const wrapper = mountView()
    const lane = wrapper.findAll('.lane-node')[0]
    await lane.trigger('click')
    await nextTick()
    expect(wrapper.find('.n-drawer').exists()).toBe(true)
  })

  it('抽屉标题显示工序图标与名称', async () => {
    const wrapper = mountView()
    await wrapper.findAll('.lane-node')[0].trigger('click')
    await nextTick()
    const title = wrapper.find('.n-drawer-content h3').text()
    expect(title).toContain('采购下单')
  })

  it('抽屉显示上下文摘要（项目名称、主线流程、当前进度）', async () => {
    const wrapper = mountView()
    await wrapper.findAll('.lane-node')[0].trigger('click')
    await nextTick()
    const text = wrapper.text()
    expect(text).toContain('所属项目')
    expect(text).toContain('测试项目')
    expect(text).toContain('主线流程')
    expect(text).toContain('当前进度')
  })

  it('抽屉渲染工序流程图节点', async () => {
    const wrapper = mountView()
    await wrapper.findAll('.lane-node')[0].trigger('click')
    await nextTick()
    const sfNodes = wrapper.findAll('.sf-node')
    expect(sfNodes.length).toBeGreaterThan(0)
  })

  it('点击工序流程图节点切换 selectedStage', async () => {
    const wrapper = mountView()
    await wrapper.findAll('.lane-node')[0].trigger('click')
    await nextTick()
    const sfNodes = wrapper.findAll('.sf-node')
    const first = sfNodes[0]
    await first.trigger('click')
    expect(first.classes()).toContain('selected')
  })

  it('点击刷新按钮调用 loadTrackerData', async () => {
    const wrapper = mountView()
    loadTrackerDataFn.mockClear()
    const refreshBtn = wrapper.find('.page-header .n-button')
    await refreshBtn.trigger('click')
    expect(loadTrackerDataFn).toHaveBeenCalled()
  })

  it('correlationId 存在时调用 getTraceLinks', async () => {
    mountView()
    await flushPromises()
    expect(mockGetTraceLinks).toHaveBeenCalledWith('corr-1')
  })

  it('correlationId 为空时不调用 getTraceLinks', async () => {
    state.trackerContextValue.correlationId = ''
    mockGetTraceLinks.mockClear()
    mountView()
    await nextTick()
    expect(mockGetTraceLinks).not.toHaveBeenCalled()
  })

  it('getTraceLinks 失败时不抛错（吞掉错误）', async () => {
    mockGetTraceLinks.mockRejectedValueOnce(new Error('network'))
    const wrapper = mountView()
    await flushPromises()
    expect(wrapper.find('.process-flow-page').exists()).toBe(true)
  })

  it('关联单据为空时显示 NEmpty', async () => {
    mockGetTraceLinks.mockResolvedValueOnce({ data: { links: [] } })
    const wrapper = mountView()
    await flushPromises()
    await wrapper.findAll('.lane-node')[0].trigger('click')
    await nextTick()
    expect(wrapper.find('.n-empty').exists()).toBe(true)
    expect(wrapper.find('.n-empty').text()).toContain('该工序暂无关联单据')
  })

  it('关联单据有数据时渲染 record-card', async () => {
    mockGetTraceLinks.mockResolvedValueOnce({
      data: {
        links: [
          {
            entity_type: 'purchase_order',
            entity_id: 'po-1',
            stage: 'procurement',
            doc_no: 'PO001',
            status: 'confirmed',
            created_at: '2024-01-01T10:00:00Z',
            route_hint: { name: 'purchase-order-detail', params: { id: 'po-1' } },
          },
        ],
      },
    })
    const wrapper = mountView()
    await flushPromises()
    await wrapper.findAll('.lane-node')[0].trigger('click')
    await nextTick()
    const cards = wrapper.findAll('.record-card')
    expect(cards.length).toBeGreaterThan(0)
    expect(cards[0].text()).toContain('PO001')
  })

  it('点击 record-card 调用 navigateLinkageHint', async () => {
    const traceEvents = await import('@/config/traceEvents')
    ;(traceEvents.navigateLinkageHint as any).mockClear()
    mockGetTraceLinks.mockResolvedValueOnce({
      data: {
        links: [
          {
            entity_type: 'purchase_order',
            entity_id: 'po-1',
            stage: 'procurement',
            doc_no: 'PO001',
            status: 'confirmed',
            created_at: '2024-01-01T10:00:00Z',
            route_hint: { name: 'purchase-order-detail', params: { id: 'po-1' } },
          },
        ],
      },
    })
    const wrapper = mountView()
    await flushPromises()
    await wrapper.findAll('.lane-node')[0].trigger('click')
    await nextTick()
    const card = wrapper.find('.record-card')
    expect(card.exists()).toBe(true)
    await card.trigger('click')
    expect(traceEvents.navigateLinkageHint).toHaveBeenCalled()
  })

  it('loading=true 时不渲染泳道（NSpin 隐藏内容）', () => {
    state.loadingValue = true
    const wrapper = mountView()
    const lanes = wrapper.findAll('.lane-node')
    expect(lanes).toHaveLength(0)
  })

  it('点击"进入该模块"按钮调用 router.push', async () => {
    const wrapper = mountView()
    await wrapper.findAll('.lane-node')[0].trigger('click')
    await nextTick()
    const btns = wrapper.findAll('.n-drawer-content .n-button')
    const enterBtn = btns.find((b) => b.text().includes('进入该模块'))
    expect(enterBtn).toBeTruthy()
    await enterBtn!.trigger('click')
    expect(mockPush).toHaveBeenCalledWith({ name: 'purchase-orders' })
  })
})
