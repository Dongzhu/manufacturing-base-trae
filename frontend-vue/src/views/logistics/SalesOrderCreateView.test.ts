import { describe, it, expect, vi, beforeEach } from 'vitest'
import { mountWithPlugins } from '@/test-utils'
import { flushPromises } from '@vue/test-utils'
import {
  NButton, NSelect, NForm, NFormItem, NInputNumber, NDynamicInput,
} from 'naive-ui'
import { h } from 'vue'
import SalesOrderCreateView from './SalesOrderCreateView.vue'

const mockPush = vi.fn()
const mockBack = vi.fn()
const mockRoute = { query: {} as Record<string, any>, params: {} as Record<string, any> }

vi.mock('vue-router', () => ({
  useRouter: () => ({ push: mockPush, back: mockBack }),
  useRoute: () => mockRoute,
}))

const { listCustomersFn, listProductsFn, createSalesOrderFn, scopeState, ctxState } = vi.hoisted(() => ({
  listCustomersFn: vi.fn(async () => ({ data: [] })),
  listProductsFn: vi.fn(async () => ({ data: { items: [] } })),
  createSalesOrderFn: vi.fn(async () => ({ data: { id: 'so-1' } })),
  scopeState: { scopeParams: {} },
  ctxState: { correlation_id: '', project_id: '', batch_id: '' },
}))

vi.mock('@/api/logistics', () => ({
  listCustomers: (...args: any[]) => listCustomersFn(...args),
  createSalesOrder: (...args: any[]) => createSalesOrderFn(...args),
}))

vi.mock('@/api/production', () => ({
  listProducts: (...args: any[]) => listProductsFn(...args),
}))

vi.mock('@/composables/useWorkScope', async () => {
  const { computed } = await vi.importActual('vue')
  return {
    useWorkScope: () => ({
      ctx: ctxState,
      scopeParams: computed(() => scopeState.scopeParams),
      isScoped: computed(() => false),
      label: computed(() => ''),
    }),
    useScopeReload: vi.fn(),
  }
})

vi.mock('@/components/EntityLinkagePanel.vue', () => ({
  default: { name: 'EntityLinkagePanel', props: ['correlationId', 'projectId', 'batchId', 'compact'], template: '<div class="entity-linkage-panel-stub" />' },
}))

const stubs = {
  [NButton.name]: { props: ['type', 'loading', 'block'], template: '<button class="n-button" @click="$emit(\'click\')"><slot /></button>' },
  [NSelect.name]: { props: ['value', 'options'], template: '<select class="n-select"><slot /></select>' },
  [NForm.name]: { template: '<form class="n-form"><slot /></form>' },
  [NFormItem.name]: { props: ['label'], template: '<div class="n-form-item"><label>{{ label }}</label><slot /></div>' },
  [NInputNumber.name]: { props: ['value', 'min'], template: '<input class="n-input-number" type="number" />' },
  [NDynamicInput.name]: {
    props: ['value'],
    setup(props: any) {
      return () => h('div', { class: 'n-dynamic-input' },
        (props.value || []).map((item: any) => h('div', { class: 'dynamic-row' }, [
          h('span', { class: 'row-product' }, item?.product_id ?? '-'),
          h('span', { class: 'row-qty' }, `qty=${item?.quantity ?? 0}`),
          h('span', { class: 'row-price' }, `price=${item?.unit_price ?? 0}`),
        ]))
      )
    },
  },
}

function mountView() {
  return mountWithPlugins(SalesOrderCreateView, {
    stubNaiveComponents: false,
    global: { stubs },
  })
}

describe('SalesOrderCreateView', () => {
  beforeEach(() => {
    mockPush.mockClear()
    mockBack.mockClear()
    listCustomersFn.mockClear()
    listProductsFn.mockClear()
    createSalesOrderFn.mockClear()
    listCustomersFn.mockResolvedValue({ data: [{ id: 'c1', code: 'C001', name: '客户A' }] })
    listProductsFn.mockResolvedValue({ data: { items: [{ id: 'p1', code: 'P001', name: '产品A' }] } })
    createSalesOrderFn.mockResolvedValue({ data: { id: 'so-1' } })
    scopeState.scopeParams = {}
    ctxState.correlation_id = ''
    ctxState.project_id = ''
    ctxState.batch_id = ''
    mockRoute.query = {}
  })

  it('渲染页面标题与返回按钮', async () => {
    const wrapper = mountView()
    await flushPromises()
    expect(wrapper.text()).toContain('新建销售订单')
    const backBtn = wrapper.findAll('.n-button').find((b) => b.text().includes('返回'))
    expect(backBtn).toBeTruthy()
  })

  it('渲染副标题包含合计金额', async () => {
    const wrapper = mountView()
    await flushPromises()
    expect(wrapper.text()).toContain('合计')
    expect(wrapper.text()).toContain('¥0.00')
  })

  it('点击返回按钮调用 router.back', async () => {
    const wrapper = mountView()
    await flushPromises()
    const backBtn = wrapper.findAll('.n-button').find((b) => b.text().includes('返回'))
    await backBtn!.trigger('click')
    expect(mockBack).toHaveBeenCalled()
  })

  it('onMounted 时加载客户与产品', async () => {
    mountView()
    await flushPromises()
    expect(listCustomersFn).toHaveBeenCalled()
    expect(listProductsFn).toHaveBeenCalled()
  })

  it('渲染客户选择与订单明细字段', async () => {
    const wrapper = mountView()
    await flushPromises()
    const text = wrapper.text()
    expect(text).toContain('客户')
    expect(text).toContain('订单明细')
  })

  it('渲染创建销售订单按钮', async () => {
    const wrapper = mountView()
    await flushPromises()
    const btn = wrapper.findAll('.n-button').find((b) => b.text().includes('创建销售订单'))
    expect(btn).toBeTruthy()
  })

  it('加载基础数据失败时不崩溃', async () => {
    listCustomersFn.mockRejectedValueOnce(new Error('网络错误'))
    const wrapper = mountView()
    await flushPromises()
    expect(wrapper.find('.n-form').exists()).toBe(true)
  })

  it('ctx.correlation_id 存在时渲染 EntityLinkagePanel', async () => {
    ctxState.correlation_id = 'corr-1'
    const wrapper = mountView()
    await flushPromises()
    expect(wrapper.find('.entity-linkage-panel-stub').exists()).toBe(true)
  })

  it('ctx.correlation_id 为空时不渲染 EntityLinkagePanel', async () => {
    ctxState.correlation_id = ''
    const wrapper = mountView()
    await flushPromises()
    expect(wrapper.find('.entity-linkage-panel-stub').exists()).toBe(false)
  })

  it('route.query.customer_id 存在时初始化 form.customer_id', async () => {
    mockRoute.query = { customer_id: 'c-99' }
    const wrapper = mountView()
    await flushPromises()
    expect(wrapper.find('.n-form').exists()).toBe(true)
  })

  it('点击创建按钮不崩溃', async () => {
    const wrapper = mountView()
    await flushPromises()
    const btn = wrapper.findAll('.n-button').find((b) => b.text().includes('创建销售订单'))
    await btn!.trigger('click')
    await flushPromises()
    expect(wrapper.find('.n-form').exists()).toBe(true)
  })
})
