import { describe, it, expect, vi, beforeEach } from 'vitest'
import { mountWithPlugins } from '@/test-utils'
import { flushPromises } from '@vue/test-utils'
import {
  NCard, NSpace, NGrid, NGi, NStatistic, NTabs, NTabPane, NList, NListItem,
  NTag, NEmpty,
} from 'naive-ui'
import { computed } from 'vue'
import CashReceiptHubView from './CashReceiptHubView.vue'

const mockPush = vi.fn()
vi.mock('vue-router', () => ({
  useRouter: () => ({ push: mockPush }),
  useRoute: () => ({ query: {}, params: {} }),
}))

const { statsFn, listFn } = vi.hoisted(() => ({
  statsFn: vi.fn(async () => ({ data: [] })),
  listFn: vi.fn(async () => ({ data: { items: [], total: 0 } })),
}))

vi.mock('@/api/finance', () => ({
  getCashReceiptStats: (...args: any[]) => statsFn(...args),
  listCashReceipts: (...args: any[]) => listFn(...args),
  CASH_RECEIPT_FUND_LABELS: { imprest: '备付金', guarantee: '保证金', goods: '货款' },
  CASH_RECEIPT_STATUS_LABELS: {
    draft: { label: '草稿', type: 'default' },
    submitted: { label: '待审核', type: 'warning' },
    approved: { label: '已审核', type: 'info' },
    posted: { label: '已记账', type: 'success' },
    reconciled: { label: '已核销', type: 'success' },
    cancelled: { label: '已作废', type: 'default' },
    void: { label: '已撤销', type: 'error' },
    rejected: { label: '已退回', type: 'error' },
  },
}))

vi.mock('@/utils/quantityValidator', () => ({
  roundAmount: (n: number) => Math.round(n * 100) / 100,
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

vi.mock('@/components/PageHeader.vue', () => ({
  default: { name: 'PageHeader', props: ['title', 'subtitle'],
    template: '<div class="page-header-stub"><h1>{{ title }}</h1><p>{{ subtitle }}</p></div>' },
}))

const stubs = {
  [NCard.name]: {
    props: ['title', 'hoverable'],
    template: '<div class="n-card" @click="$emit(\'click\')"><div v-if="title" class="n-card-title">{{ title }}</div><slot /></div>',
  },
  [NSpace.name]: { props: ['vertical', 'size'], template: '<div class="n-space"><slot /></div>' },
  [NGrid.name]: { props: ['cols'], template: '<div class="n-grid"><slot /></div>' },
  [NGi.name]: { props: ['span'], template: '<div class="n-gi"><slot /></div>' },
  [NStatistic.name]: {
    props: ['value', 'label'],
    template: '<div class="n-statistic"><span v-if="label">{{ label }}</span>{{ value }}</div>',
  },
  [NTabs.name]: { props: ['type'], template: '<div class="n-tabs"><slot /></div>' },
  [NTabPane.name]: { props: ['name', 'tab'], template: '<div class="n-tab-pane"><span class="n-tab-label">{{ tab }}</span><slot /></div>' },
  [NList.name]: { props: ['size', 'bordered'], template: '<div class="n-list"><slot /></div>' },
  [NListItem.name]: { template: '<div class="n-list-item"><slot /></div>' },
  [NTag.name]: { props: ['size', 'type'], template: '<span class="n-tag"><slot /></span>' },
  [NEmpty.name]: { props: ['description'], template: '<div class="n-empty">{{ description }}</div>' },
}

function mountView() {
  return mountWithPlugins(CashReceiptHubView, {
    stubNaiveComponents: false,
    global: { stubs },
  })
}

describe('CashReceiptHubView', () => {
  beforeEach(() => {
    mockPush.mockClear()
    statsFn.mockClear()
    listFn.mockClear()
    statsFn.mockResolvedValue({ data: [] })
    listFn.mockResolvedValue({ data: { items: [], total: 0 } })
  })

  it('渲染 root 容器 cash-hub', () => {
    const wrapper = mountView()
    expect(wrapper.find('.cash-hub').exists()).toBe(true)
  })

  it('渲染 PageHeader（标题"收付款管理"）', () => {
    const wrapper = mountView()
    expect(wrapper.find('.page-header-stub').exists()).toBe(true)
    expect(wrapper.text()).toContain('收付款管理')
  })

  it('渲染 4 个统计卡片（收款总额/付款总额/净现金流/待审核单据）', () => {
    const wrapper = mountView()
    const text = wrapper.text()
    expect(text).toContain('收款总额')
    expect(text).toContain('付款总额')
    expect(text).toContain('净现金流')
    expect(text).toContain('待审核单据')
  })

  it('渲染总览卡片（收款总额/付款总额）', () => {
    const wrapper = mountView()
    const overviewCards = wrapper.findAll('.overview-card')
    expect(overviewCards.length).toBe(2)
  })

  it('渲染资金性质 Tab（收款构成/付款构成）', () => {
    const wrapper = mountView()
    const text = wrapper.text()
    expect(text).toContain('收款构成')
    expect(text).toContain('付款构成')
  })

  it('渲染 6 个资金性质卡片（备付金/保证金/货款 × 收付）', () => {
    const wrapper = mountView()
    expect(wrapper.findAll('.fund-card').length).toBe(6)
  })

  it('挂载时调用 getCashReceiptStats 和 listCashReceipts', async () => {
    mountView()
    await flushPromises()
    expect(statsFn).toHaveBeenCalledWith('receivable')
    expect(statsFn).toHaveBeenCalledWith('payable')
    expect(listFn).toHaveBeenCalled()
  })

  it('空数据时渲染待办事项空状态', async () => {
    const wrapper = mountView()
    await flushPromises()
    expect(wrapper.find('.n-empty').exists()).toBe(true)
  })

  it('有数据时显示待办列表项', async () => {
    listFn.mockImplementation(async (params: any) => {
      if (params.status === 'submitted' && params.direction === 'receivable') {
        return {
          data: {
            items: [
              { id: '1', receipt_no: 'CR001', direction: 'receivable', fund_type: 'imprest', amount: 100, status: 'submitted', counterparty_name: '客户A' },
            ],
            total: 1,
          },
        }
      }
      return { data: { items: [], total: 0 } }
    })
    const wrapper = mountView()
    await flushPromises()
    expect(wrapper.find('.todo-item').exists()).toBe(true)
    expect(wrapper.text()).toContain('CR001')
  })

  it('渲染最近交易卡片', () => {
    const wrapper = mountView()
    expect(wrapper.text()).toContain('最近交易')
  })

  it('渲染财务规范说明卡片', () => {
    const wrapper = mountView()
    expect(wrapper.text()).toContain('财务规范说明')
  })

  it('点击总览卡片调用 router.push', async () => {
    const wrapper = mountView()
    const overviewCard = wrapper.findAll('.overview-card')[0]
    await overviewCard.trigger('click')
    expect(mockPush).toHaveBeenCalled()
  })
})
