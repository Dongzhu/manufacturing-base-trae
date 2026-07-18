import { describe, it, expect, vi, beforeEach } from 'vitest'
import { mountWithPlugins } from '@/test-utils'
import { flushPromises } from '@vue/test-utils'
import { NCard, NGrid, NGi, NStatistic, NTabs, NTabPane } from 'naive-ui'
import { computed } from 'vue'
import PayableListView from './PayableListView.vue'

vi.mock('vue-router', () => ({
  useRouter: () => ({ push: vi.fn() }),
  useRoute: () => ({ query: {}, params: {} }),
}))

const { statsFn, listFn } = vi.hoisted(() => ({
  statsFn: vi.fn(async () => ({ data: [] })),
  listFn: vi.fn(async () => ({ data: { items: [], total: 0 } })),
}))

vi.mock('@/api/finance', () => ({
  getCashReceiptStats: (...args: any[]) => statsFn(...args),
  listCashReceipts: (...args: any[]) => listFn(...args),
}))

vi.mock('@/composables/useWorkScope', async () => {
  const { computed } = await vi.importActual('vue')
  return {
    useWorkScope: () => ({
      scopeParams: computed(() => ({})),
      isScoped: computed(() => false),
      label: computed(() => ''),
    }),
    useScopeReload: (cb: any, opts?: any) => {
      if (opts?.immediate) cb()
    },
  }
})

vi.mock('@/composables/useBreakpoints', () => ({
  useBreakpoints: () => ({
    isMobile: computed(() => false),
    isDesktop: computed(() => true),
  }),
}))

vi.mock('./CashReceiptList.vue', () => ({
  default: {
    name: 'CashReceiptList',
    props: ['title', 'subtitle', 'direction', 'fundType', 'showCreate', 'showFilter'],
    template: '<div class="cash-receipt-list-stub">{{ title }} - {{ direction }}</div>',
  },
}))

const stubs = {
  [NCard.name]: { props: ['loading'], template: '<div class="n-card"><slot /></div>' },
  [NGrid.name]: { props: ['cols'], template: '<div class="n-grid"><slot /></div>' },
  [NGi.name]: { template: '<div class="n-gi"><slot /></div>' },
  [NStatistic.name]: { props: ['value'], template: '<div class="n-statistic">{{ value }}</div>' },
  [NTabs.name]: { props: ['value'], template: '<div class="n-tabs"><slot /></div>' },
  [NTabPane.name]: { props: ['name', 'tab'], template: '<div class="n-tab-pane"><span class="n-tab-label">{{ tab }}</span><slot /></div>' },
}

function mountView() {
  return mountWithPlugins(PayableListView, {
    stubNaiveComponents: false,
    global: { stubs },
  })
}

describe('PayableListView', () => {
  beforeEach(() => {
    statsFn.mockClear()
    listFn.mockClear()
    statsFn.mockResolvedValue({ data: [] })
    listFn.mockResolvedValue({ data: { items: [], total: 0 } })
  })

  it('渲染 root 容器', () => {
    const wrapper = mountView()
    expect(wrapper.find('.payable-view').exists()).toBe(true)
  })

  it('渲染 5 个统计卡片', () => {
    const wrapper = mountView()
    expect(wrapper.findAll('.stat-card').length).toBe(5)
  })

  it('渲染卡片标签（付款总额/备付金支付/保证金支付/货款支付/待审核单据）', () => {
    const wrapper = mountView()
    const text = wrapper.text()
    expect(text).toContain('付款总额')
    expect(text).toContain('备付金支付')
    expect(text).toContain('保证金支付')
    expect(text).toContain('货款支付')
    expect(text).toContain('待审核单据')
  })

  it('挂载时调用 getCashReceiptStats(payable) 与 listCashReceipts', async () => {
    mountView()
    await flushPromises()
    expect(statsFn).toHaveBeenCalledWith('payable')
    expect(listFn).toHaveBeenCalled()
  })

  it('渲染 4 个 Tab（全部付款/备付金支付/保证金支付/货款支付）', () => {
    const wrapper = mountView()
    const text = wrapper.text()
    expect(text).toContain('全部付款')
    expect(text).toContain('备付金支付')
    expect(text).toContain('保证金支付')
    expect(text).toContain('货款支付')
  })

  it('渲染嵌入的 CashReceiptList 子组件', () => {
    const wrapper = mountView()
    expect(wrapper.find('.cash-receipt-list-stub').exists()).toBe(true)
  })

  it('有统计数据时按 fund_type 分类金额', async () => {
    statsFn.mockResolvedValue({
      data: [
        { fund_type: 'imprest', amount: 100 },
        { fund_type: 'guarantee', amount: 200 },
        { fund_type: 'goods', amount: 300 },
      ],
    })
    const wrapper = mountView()
    await flushPromises()
    const text = wrapper.text()
    expect(text).toContain('100')
    expect(text).toContain('200')
    expect(text).toContain('300')
  })

  it('statsFn 抛错时不崩溃', async () => {
    statsFn.mockRejectedValue(new Error('network'))
    const wrapper = mountView()
    await flushPromises()
    expect(wrapper.find('.payable-view').exists()).toBe(true)
  })

  it('listFn 抛错时不崩溃', async () => {
    listFn.mockRejectedValue(new Error('network'))
    const wrapper = mountView()
    await flushPromises()
    expect(wrapper.find('.payable-view').exists()).toBe(true)
  })
})
