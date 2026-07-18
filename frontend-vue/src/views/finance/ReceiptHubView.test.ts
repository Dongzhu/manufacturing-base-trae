import { describe, it, expect, vi, beforeEach } from 'vitest'
import { mountWithPlugins } from '@/test-utils'
import { flushPromises } from '@vue/test-utils'
import {
  NCard, NSpace, NGrid, NGi, NButton, NStatistic,
} from 'naive-ui'
import { computed } from 'vue'
import ReceiptHubView from './ReceiptHubView.vue'

const mockPush = vi.fn()
vi.mock('vue-router', () => ({
  useRouter: () => ({ push: mockPush }),
  useRoute: () => ({ query: {}, params: {} }),
}))

const { listInvFn, listPayFn } = vi.hoisted(() => ({
  listInvFn: vi.fn(async () => ({ data: { items: [], total: 0 } })),
  listPayFn: vi.fn(async () => ({ data: { items: [], total: 0 } })),
}))

vi.mock('@/api/finance', () => ({
  listInvoices: (...args: any[]) => listInvFn(...args),
  listPayments: (...args: any[]) => listPayFn(...args),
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

vi.mock('@/components/PageHeader.vue', () => ({
  default: { name: 'PageHeader', props: ['title', 'subtitle'],
    template: '<div class="page-header-stub"><h1>{{ title }}</h1><p>{{ subtitle }}</p></div>' },
}))

const stubs = {
  [NCard.name]: {
    props: ['title', 'hoverable'],
    template: '<div class="n-card" @click="$emit(\'click\')"><div v-if="title" class="n-card-title">{{ title }}</div><slot /></div>',
  },
  [NSpace.name]: { props: ['align', 'wrapItem'], template: '<div class="n-space"><slot /></div>' },
  [NGrid.name]: { props: ['cols'], template: '<div class="n-grid"><slot /></div>' },
  [NGi.name]: { props: ['span'], template: '<div class="n-gi"><slot /></div>' },
  [NButton.name]: {
    props: ['type', 'size'],
    template: '<button class="n-button" @click="$emit(\'click\')"><slot /></button>',
  },
  [NStatistic.name]: {
    props: ['value', 'label'],
    template: '<div class="n-statistic"><span v-if="label">{{ label }}</span>{{ value }}</div>',
  },
}

function mountView() {
  return mountWithPlugins(ReceiptHubView, {
    stubNaiveComponents: false,
    global: { stubs },
  })
}

describe('ReceiptHubView', () => {
  beforeEach(() => {
    mockPush.mockClear()
    listInvFn.mockClear()
    listPayFn.mockClear()
    listInvFn.mockResolvedValue({ data: { items: [], total: 0 } })
    listPayFn.mockResolvedValue({ data: { items: [], total: 0 } })
  })

  it('渲染 root 容器', () => {
    const wrapper = mountView()
    expect(wrapper.find('.receipt-hub').exists()).toBe(true)
  })

  it('渲染 PageHeader（标题"开发收款管理"）', () => {
    const wrapper = mountView()
    expect(wrapper.find('.page-header-stub').exists()).toBe(true)
    expect(wrapper.text()).toContain('开发收款管理')
  })

  it('渲染 3 个统计卡片（发票总额/已收款/待收款）', () => {
    const wrapper = mountView()
    const text = wrapper.text()
    expect(text).toContain('发票总额')
    expect(text).toContain('已收款')
    expect(text).toContain('待收款')
  })

  it('渲染"子模块"标题', () => {
    const wrapper = mountView()
    expect(wrapper.text()).toContain('子模块')
  })

  it('渲染 2 个子模块卡片（财务结算/收款记录）', () => {
    const wrapper = mountView()
    const text = wrapper.text()
    expect(text).toContain('财务结算')
    expect(text).toContain('收款记录')
  })

  it('渲染"业务模型"卡片', () => {
    const wrapper = mountView()
    expect(wrapper.text()).toContain('业务模型')
  })

  it('挂载时调用 listInvoices 与 listPayments', async () => {
    mountView()
    await flushPromises()
    expect(listInvFn).toHaveBeenCalled()
    expect(listPayFn).toHaveBeenCalled()
  })

  it('点击子模块卡片调用 router.push', async () => {
    const wrapper = mountView()
    const moduleCards = wrapper.findAll('.module-card')
    expect(moduleCards.length).toBe(2)
    await moduleCards[0].trigger('click')
    expect(mockPush).toHaveBeenCalled()
  })

  it('listInvoices 抛错时不崩溃', async () => {
    listInvFn.mockRejectedValue(new Error('network'))
    const wrapper = mountView()
    await flushPromises()
    expect(wrapper.find('.receipt-hub').exists()).toBe(true)
  })

  it('有发票与收款数据时正确计算待收款', async () => {
    listInvFn.mockResolvedValue({
      data: {
        items: [
          { id: '1', total_amount: 1000 },
          { id: '2', total_amount: 500 },
        ],
        total: 2,
      },
    })
    listPayFn.mockResolvedValue({
      data: {
        items: [{ id: 'p1', amount: 300 }],
        total: 1,
      },
    })
    const wrapper = mountView()
    await flushPromises()
    // 发票总额 = 1500, 已收款 = 300, 待收款 = 1200
    expect(wrapper.text()).toContain('1500')
    expect(wrapper.text()).toContain('1200')
  })
})
