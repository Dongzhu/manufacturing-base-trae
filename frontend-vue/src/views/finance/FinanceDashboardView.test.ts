import { describe, it, expect, vi, beforeEach } from 'vitest'
import { mountWithPlugins } from '@/test-utils'
import { flushPromises } from '@vue/test-utils'
import {
  NCard, NGrid, NGi, NStatistic, NButton, NTabs, NTabPane,
  NTag, NList, NListItem, NEmpty, NProgress,
} from 'naive-ui'
import { computed } from 'vue'
import FinanceDashboardView from './FinanceDashboardView.vue'

const mockPush = vi.fn()
vi.mock('vue-router', () => ({
  useRouter: () => ({ push: mockPush }),
  useRoute: () => ({ query: {}, params: {} }),
}))

const {
  listInvFn, listPayFn, statsFn, listCashFn,
} = vi.hoisted(() => ({
  listInvFn: vi.fn(async () => ({ data: { items: [], total: 0 } })),
  listPayFn: vi.fn(async () => ({ data: { items: [], total: 0 } })),
  statsFn: vi.fn(async () => ({ data: [] })),
  listCashFn: vi.fn(async () => ({ data: { items: [], total: 0 } })),
}))

vi.mock('@/api/finance', () => ({
  listInvoices: (...args: any[]) => listInvFn(...args),
  listPayments: (...args: any[]) => listPayFn(...args),
  getCashReceiptStats: (...args: any[]) => statsFn(...args),
  listCashReceipts: (...args: any[]) => listCashFn(...args),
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
  default: {
    name: 'PageHeader',
    props: ['title', 'subtitle'],
    template: '<div class="page-header-stub"><h1>{{ title }}</h1><p>{{ subtitle }}</p><slot name="actions" /></div>',
  },
}))

const stubs = {
  [NCard.name]: {
    props: ['title', 'hoverable'],
    template: '<div class="n-card" @click="$emit(\'click\')"><div v-if="title" class="n-card-title">{{ title }}</div><slot /></div>',
  },
  [NGrid.name]: { props: ['cols'], template: '<div class="n-grid"><slot /></div>' },
  [NGi.name]: { props: ['span'], template: '<div class="n-gi"><slot /></div>' },
  [NStatistic.name]: {
    props: ['value', 'label'],
    template: '<div class="n-statistic">{{ value }}</div>',
  },
  [NButton.name]: {
    props: ['type', 'size', 'loading'],
    template: '<button class="n-button" @click="$emit(\'click\')"><slot /></button>',
  },
  [NTabs.name]: { props: ['type'], template: '<div class="n-tabs"><slot /></div>' },
  [NTabPane.name]: { props: ['name', 'tab'], template: '<div class="n-tab-pane"><span class="n-tab-label">{{ tab }}</span><slot /></div>' },
  [NTag.name]: { props: ['size', 'type'], template: '<span class="n-tag"><slot /></span>' },
  [NList.name]: { props: ['size', 'bordered'], template: '<div class="n-list"><slot /></div>' },
  [NListItem.name]: { template: '<div class="n-list-item"><slot /></div>' },
  [NEmpty.name]: { props: ['description'], template: '<div class="n-empty">{{ description }}</div>' },
  [NProgress.name]: {
    props: ['percentage', 'color', 'showIndicator', 'height'],
    template: '<div class="n-progress">{{ percentage }}</div>',
  },
}

function mountView() {
  return mountWithPlugins(FinanceDashboardView, {
    stubNaiveComponents: false,
    global: { stubs },
  })
}

describe('FinanceDashboardView', () => {
  beforeEach(() => {
    mockPush.mockClear()
    listInvFn.mockClear()
    listPayFn.mockClear()
    statsFn.mockClear()
    listCashFn.mockClear()
    listInvFn.mockResolvedValue({ data: { items: [], total: 0 } })
    listPayFn.mockResolvedValue({ data: { items: [], total: 0 } })
    statsFn.mockResolvedValue({ data: [] })
    listCashFn.mockResolvedValue({ data: { items: [], total: 0 } })
  })

  it('渲染 root 容器', () => {
    const wrapper = mountView()
    expect(wrapper.find('.finance-dashboard').exists()).toBe(true)
  })

  it('渲染 PageHeader（标题"财务管理"）', () => {
    const wrapper = mountView()
    expect(wrapper.find('.page-header-stub').exists()).toBe(true)
    expect(wrapper.text()).toContain('财务管理')
  })

  it('渲染 4 个统计卡片（应收账款总额/应付账款总额/净现金流/待审批单据）', () => {
    const wrapper = mountView()
    const text = wrapper.text()
    expect(text).toContain('应收账款总额')
    expect(text).toContain('应付账款总额')
    expect(text).toContain('净现金流')
    expect(text).toContain('待审批单据')
  })

  it('渲染"资金性质分布"卡片', () => {
    const wrapper = mountView()
    expect(wrapper.text()).toContain('资金性质分布')
  })

  it('渲染资金性质 Tab（收款构成/付款构成）', () => {
    const wrapper = mountView()
    const text = wrapper.text()
    expect(text).toContain('收款构成')
    expect(text).toContain('付款构成')
  })

  it('渲染"快捷操作"卡片', () => {
    const wrapper = mountView()
    expect(wrapper.text()).toContain('快捷操作')
  })

  it('渲染"子模块导航"卡片', () => {
    const wrapper = mountView()
    expect(wrapper.text()).toContain('子模块导航')
  })

  it('渲染"最近交易"卡片', () => {
    const wrapper = mountView()
    expect(wrapper.text()).toContain('最近交易')
  })

  it('渲染快捷操作按钮（登记收款/登记付款/新建发票/项目结算）', () => {
    const wrapper = mountView()
    const text = wrapper.text()
    expect(text).toContain('登记收款')
    expect(text).toContain('登记付款')
    expect(text).toContain('新建发票')
    expect(text).toContain('项目结算')
  })

  it('点击快捷操作按钮调用 router.push', async () => {
    const wrapper = mountView()
    const quickBtns = wrapper.findAll('.quick-actions .n-button')
    expect(quickBtns.length).toBeGreaterThan(0)
    await quickBtns[0].trigger('click')
    expect(mockPush).toHaveBeenCalled()
  })

  it('点击子模块导航卡片调用 router.push', async () => {
    const wrapper = mountView()
    const moduleCards = wrapper.findAll('.module-card')
    expect(moduleCards.length).toBeGreaterThan(0)
    await moduleCards[0].trigger('click')
    expect(mockPush).toHaveBeenCalled()
  })

  it('挂载时调用所有数据加载 API', async () => {
    mountView()
    await flushPromises()
    expect(listInvFn).toHaveBeenCalled()
    expect(listPayFn).toHaveBeenCalled()
    expect(statsFn).toHaveBeenCalledWith('receivable', expect.anything())
    expect(statsFn).toHaveBeenCalledWith('payable', expect.anything())
  })

  it('listInvoices 抛错时不崩溃', async () => {
    listInvFn.mockRejectedValue(new Error('network'))
    const wrapper = mountView()
    await flushPromises()
    expect(wrapper.find('.finance-dashboard').exists()).toBe(true)
  })
})
