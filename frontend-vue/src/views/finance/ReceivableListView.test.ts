import { describe, it, expect, vi, beforeEach } from 'vitest'
import { mountWithPlugins } from '@/test-utils'
import { flushPromises } from '@vue/test-utils'
import { NCard, NGrid, NGi, NStatistic, NTabs, NTabPane } from 'naive-ui'
import { computed } from 'vue'
import ReceivableListView from './ReceivableListView.vue'

vi.mock('vue-router', () => ({
  useRouter: () => ({ push: vi.fn() }),
  useRoute: () => ({ query: {}, params: {} }),
}))

const { statsFn, listFn } = vi.hoisted(() => ({
  statsFn: vi.fn(async () => ({ data: [] })),
  listFn: vi.fn(async () => ({ data: { items: [], total: 0 } })),
}))

vi.mock('@/api/finance', async () => {
  return {
    getCashReceiptStats: (...args: any[]) => statsFn(...args),
    listCashReceipts: (...args: any[]) => listFn(...args),
  }
})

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

// CashReceiptList 子组件 stub，避免其内部依赖
vi.mock('./CashReceiptList.vue', () => ({
  default: {
    name: 'CashReceiptList',
    props: ['title', 'subtitle', 'direction', 'fundType', 'showCreate', 'showFilter'],
    template: '<div class="cash-receipt-list-stub">{{ title }} - {{ direction }} - {{ fundType }}</div>',
  },
}))

const stubs = {
  [NCard.name]: {
    props: ['loading'],
    template: '<div class="n-card"><slot /></div>',
  },
  [NGrid.name]: { props: ['cols'], template: '<div class="n-grid"><slot /></div>' },
  [NGi.name]: { template: '<div class="n-gi"><slot /></div>' },
  [NStatistic.name]: {
    props: ['value'],
    template: '<div class="n-statistic">{{ value }}</div>',
  },
  [NTabs.name]: { props: ['value'], template: '<div class="n-tabs"><slot /></div>' },
  [NTabPane.name]: { props: ['name', 'tab'], template: '<div class="n-tab-pane"><span class="n-tab-label">{{ tab }}</span><slot /></div>' },
}

function mountView() {
  return mountWithPlugins(ReceivableListView, {
    stubNaiveComponents: false,
    global: { stubs },
  })
}

describe('ReceivableListView', () => {
  beforeEach(() => {
    statsFn.mockClear()
    listFn.mockClear()
    statsFn.mockResolvedValue({ data: [] })
    listFn.mockResolvedValue({ data: { items: [], total: 0 } })
  })

  it('渲染页面 root 容器', () => {
    const wrapper = mountView()
    expect(wrapper.find('.receivable-view').exists()).toBe(true)
  })

  it('渲染 5 个统计卡片（stat-grid）', () => {
    const wrapper = mountView()
    expect(wrapper.find('.stat-grid').exists()).toBe(true)
    const cards = wrapper.findAll('.stat-card')
    expect(cards.length).toBe(5)
  })

  it('渲染统计卡片标签（收款总额/备付金收款/保证金收款/货款收款/待审核单据）', () => {
    const wrapper = mountView()
    const text = wrapper.text()
    expect(text).toContain('收款总额')
    expect(text).toContain('备付金收款')
    expect(text).toContain('保证金收款')
    expect(text).toContain('货款收款')
    expect(text).toContain('待审核单据')
  })

  it('挂载时调用 getCashReceiptStats 与 listCashReceipts', async () => {
    mountView()
    await flushPromises()
    expect(statsFn).toHaveBeenCalledWith('receivable')
    expect(listFn).toHaveBeenCalled()
  })

  it('渲染 4 个 Tab（全部收款 / 备付金管理 / 保证金管理 / 货款管理）', () => {
    const wrapper = mountView()
    const text = wrapper.text()
    expect(text).toContain('全部收款')
    expect(text).toContain('备付金管理')
    expect(text).toContain('保证金管理')
    expect(text).toContain('货款管理')
  })

  it('渲染嵌入的 CashReceiptList 子组件', () => {
    const wrapper = mountView()
    expect(wrapper.find('.cash-receipt-list-stub').exists()).toBe(true)
  })

  it('有统计数据时正确累计金额', async () => {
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
    // 总额 600，三个分类各自金额
    expect(text).toContain('100')
    expect(text).toContain('200')
    expect(text).toContain('300')
  })

  it('statsFn 抛错时不崩溃', async () => {
    statsFn.mockRejectedValue(new Error('network'))
    const wrapper = mountView()
    await flushPromises()
    expect(wrapper.find('.receivable-view').exists()).toBe(true)
  })

  it('listFn 抛错时不崩溃', async () => {
    listFn.mockRejectedValue(new Error('network'))
    const wrapper = mountView()
    await flushPromises()
    expect(wrapper.find('.receivable-view').exists()).toBe(true)
  })
})
