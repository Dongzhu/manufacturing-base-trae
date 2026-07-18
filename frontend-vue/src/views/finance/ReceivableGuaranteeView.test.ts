import { describe, it, expect, vi, beforeEach } from 'vitest'
import { mountWithPlugins } from '@/test-utils'
import { flushPromises } from '@vue/test-utils'
import { NCard, NGrid, NGi, NStatistic } from 'naive-ui'
import { computed } from 'vue'
import ReceivableGuaranteeView from './ReceivableGuaranteeView.vue'

vi.mock('vue-router', () => ({
  useRouter: () => ({ push: vi.fn() }),
  useRoute: () => ({ query: {}, params: {} }),
}))

const { listFn } = vi.hoisted(() => ({
  listFn: vi.fn(async () => ({ data: { items: [], total: 0 } })),
}))

vi.mock('@/api/finance', () => ({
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
    template: '<div class="cash-receipt-list-stub">{{ title }}</div>',
  },
}))

const stubs = {
  [NCard.name]: { props: ['loading'], template: '<div class="n-card"><slot /></div>' },
  [NGrid.name]: { props: ['cols'], template: '<div class="n-grid"><slot /></div>' },
  [NGi.name]: { template: '<div class="n-gi"><slot /></div>' },
  [NStatistic.name]: { props: ['value'], template: '<div class="n-statistic">{{ value }}</div>' },
}

function mountView() {
  return mountWithPlugins(ReceivableGuaranteeView, {
    stubNaiveComponents: false,
    global: { stubs },
  })
}

describe('ReceivableGuaranteeView', () => {
  beforeEach(() => {
    listFn.mockClear()
    listFn.mockResolvedValue({ data: { items: [], total: 0 } })
  })

  it('渲染 root 容器', () => {
    const wrapper = mountView()
    expect(wrapper.find('.receivable-guarantee').exists()).toBe(true)
  })

  it('渲染 4 个统计卡片', () => {
    const wrapper = mountView()
    expect(wrapper.findAll('.stat-card').length).toBe(4)
  })

  it('渲染卡片标签（保证金收款总额/已到账金额/待审核金额/单据总数）', () => {
    const wrapper = mountView()
    const text = wrapper.text()
    expect(text).toContain('保证金收款总额')
    expect(text).toContain('已到账金额')
    expect(text).toContain('待审核金额')
    expect(text).toContain('单据总数')
  })

  it('挂载时调用 listCashReceipts 并传入 receivable + guarantee', async () => {
    mountView()
    await flushPromises()
    expect(listFn).toHaveBeenCalledWith(expect.objectContaining({
      direction: 'receivable',
      fund_type: 'guarantee',
    }))
  })

  it('有数据时正确累计金额（不排除任何状态）', async () => {
    listFn.mockResolvedValue({
      data: {
        items: [
          { id: '1', amount: 100, status: 'approved' },
          { id: '2', amount: 200, status: 'submitted' },
          { id: '3', amount: 300, status: 'void' }, // 不排除（与 imprest 不同）
        ],
        total: 3,
      },
    })
    const wrapper = mountView()
    await flushPromises()
    const text = wrapper.text()
    // 总额 = 100 + 200 + 300 = 600
    expect(text).toContain('600')
  })

  it('已到账金额只统计 approved/posted/reconciled', async () => {
    listFn.mockResolvedValue({
      data: {
        items: [
          { id: '1', amount: 100, status: 'approved' },
          { id: '2', amount: 50, status: 'posted' },
          { id: '3', amount: 999, status: 'submitted' },
        ],
        total: 3,
      },
    })
    const wrapper = mountView()
    await flushPromises()
    // 已到账 = 100 + 50 = 150
    expect(wrapper.text()).toContain('150')
  })

  it('渲染嵌入的 CashReceiptList 子组件', () => {
    const wrapper = mountView()
    expect(wrapper.find('.cash-receipt-list-stub').exists()).toBe(true)
  })

  it('listFn 抛错时不崩溃', async () => {
    listFn.mockRejectedValue(new Error('network'))
    const wrapper = mountView()
    await flushPromises()
    expect(wrapper.find('.receivable-guarantee').exists()).toBe(true)
  })
})
