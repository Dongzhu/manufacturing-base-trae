import { describe, it, expect, vi, beforeEach } from 'vitest'
import { mountWithPlugins } from '@/test-utils'
import { flushPromises } from '@vue/test-utils'
import {
  NDescriptions, NDescriptionsItem, NTag, NButton, NSpace, NPopconfirm, NSpin, NDataTable,
} from 'naive-ui'
import SalesOrderDetailView from './SalesOrderDetailView.vue'

const mockPush = vi.fn()
const mockBack = vi.fn()
const mockRoute = { query: {} as Record<string, any>, params: { id: 'so-1' } as Record<string, any> }

vi.mock('vue-router', () => ({
  useRouter: () => ({ push: mockPush, back: mockBack }),
  useRoute: () => mockRoute,
}))

const { getSalesOrderFn, deleteSalesOrderFn, orderState } = vi.hoisted(() => ({
  getSalesOrderFn: vi.fn(async () => ({ data: null as any })),
  deleteSalesOrderFn: vi.fn(async () => ({})),
  orderState: { orderValue: null as any },
}))

vi.mock('@/api/logistics', () => ({
  getSalesOrder: (...args: any[]) => getSalesOrderFn(...args),
  deleteSalesOrder: (...args: any[]) => deleteSalesOrderFn(...args),
  SALES_ORDER_STATUS: { draft: '草稿', confirmed: '已确认', shipped: '已发货', closed: '已关闭', cancelled: '已取消' },
}))

vi.mock('@/composables/useBreakpoints', async () => {
  const { computed } = await vi.importActual('vue')
  return { useBreakpoints: () => ({ isMobile: computed(() => false) }) }
})

const stubs = {
  [NDescriptions.name]: { props: ['column'], template: '<div class="n-descriptions"><slot /></div>' },
  [NDescriptionsItem.name]: { props: ['label', 'span'], template: '<div class="n-descriptions-item"><span class="ndi-label">{{ label }}</span><slot /></div>' },
  [NTag.name]: { props: ['type'], template: '<span class="n-tag"><slot /></span>' },
  [NButton.name]: { props: ['type', 'loading', 'quaternary'], template: '<button class="n-button" @click="$emit(\'click\')"><slot /></button>' },
  [NSpace.name]: { props: ['vertical'], template: '<div class="n-space"><slot /></div>' },
  [NPopconfirm.name]: { template: '<div class="n-popconfirm"><slot /><slot name="trigger" /></div>' },
  [NSpin.name]: { props: ['show'], template: '<div class="n-spin"><slot v-if="!show" /></div>' },
  [NDataTable.name]: {
    props: ['columns', 'data'],
    template: '<div class="n-data-table"><div v-for="(row, i) in data" :key="i" class="data-row">{{ row.product?.name }}</div></div>',
  },
}

function mountView() {
  return mountWithPlugins(SalesOrderDetailView, {
    stubNaiveComponents: false,
    global: { stubs },
  })
}

function makeOrder(overrides: Partial<any> = {}) {
  return {
    id: 'so-1',
    order_no: 'SO001',
    customer: { id: 'c1', name: '客户A' },
    status: 'draft',
    total_amount: 100.50,
    created_at: '2024-01-01T10:00:00Z',
    remark: '测试备注',
    items: [
      { id: 'i1', product_id: 'p1', product: { id: 'p1', code: 'P001', name: '产品A' }, quantity: 2, unit_price: 50, amount: 100 },
    ],
    ...overrides,
  }
}

describe('SalesOrderDetailView', () => {
  beforeEach(() => {
    mockPush.mockClear()
    mockBack.mockClear()
    getSalesOrderFn.mockClear()
    deleteSalesOrderFn.mockClear()
    orderState.orderValue = makeOrder()
    getSalesOrderFn.mockResolvedValue({ data: orderState.orderValue })
    mockRoute.params = { id: 'so-1' }
  })

  it('加载中显示 NSpin', async () => {
    getSalesOrderFn.mockImplementationOnce(() => new Promise(() => {}))
    const wrapper = mountView()
    await flushPromises()
    expect(wrapper.find('.n-spin').exists()).toBe(true)
  })

  it('加载完成后渲染订单号', async () => {
    const wrapper = mountView()
    await flushPromises()
    expect(wrapper.text()).toContain('SO001')
  })

  it('渲染基本信息字段', async () => {
    const wrapper = mountView()
    await flushPromises()
    const text = wrapper.text()
    expect(text).toContain('基本信息')
    expect(text).toContain('订单号')
    expect(text).toContain('客户')
    expect(text).toContain('状态')
    expect(text).toContain('金额')
    expect(text).toContain('创建时间')
  })

  it('渲染订单明细数据表格', async () => {
    const wrapper = mountView()
    await flushPromises()
    expect(wrapper.text()).toContain('订单明细')
    expect(wrapper.find('.n-data-table').exists()).toBe(true)
    expect(wrapper.findAll('.data-row')).toHaveLength(1)
    expect(wrapper.text()).toContain('产品A')
  })

  it('status=draft 时显示删除按钮', async () => {
    orderState.orderValue = makeOrder({ status: 'draft' })
    getSalesOrderFn.mockResolvedValue({ data: orderState.orderValue })
    const wrapper = mountView()
    await flushPromises()
    const btn = wrapper.findAll('.n-button').find((b) => b.text().includes('删除'))
    expect(btn).toBeTruthy()
  })

  it('status=confirmed 时不显示删除按钮', async () => {
    orderState.orderValue = makeOrder({ status: 'confirmed' })
    getSalesOrderFn.mockResolvedValue({ data: orderState.orderValue })
    const wrapper = mountView()
    await flushPromises()
    const btn = wrapper.findAll('.n-button').find((b) => b.text() === '删除')
    expect(btn).toBeFalsy()
  })

  it('点击返回按钮调用 router.back', async () => {
    const wrapper = mountView()
    await flushPromises()
    const backBtn = wrapper.findAll('.n-button').find((b) => b.text().includes('返回'))
    await backBtn!.trigger('click')
    expect(mockBack).toHaveBeenCalled()
  })

  it('点击返回列表按钮调用 router.push', async () => {
    const wrapper = mountView()
    await flushPromises()
    const btn = wrapper.findAll('.n-button').find((b) => b.text().includes('返回列表'))
    await btn!.trigger('click')
    expect(mockPush).toHaveBeenCalledWith({ name: 'sales-orders' })
  })

  it('点击新建销售订单按钮调用 router.push', async () => {
    const wrapper = mountView()
    await flushPromises()
    const btn = wrapper.findAll('.n-button').find((b) => b.text().includes('新建销售订单'))
    await btn!.trigger('click')
    expect(mockPush).toHaveBeenCalledWith({ name: 'sales-orders-create' })
  })

  it('点击删除按钮触发删除并跳转', async () => {
    orderState.orderValue = makeOrder({ status: 'draft' })
    getSalesOrderFn.mockResolvedValue({ data: orderState.orderValue })
    const wrapper = mountView()
    await flushPromises()
    await wrapper.findComponent(NPopconfirm).vm.$emit('positive-click')
    await flushPromises()
    expect(deleteSalesOrderFn).toHaveBeenCalledWith('so-1')
    expect(mockPush).toHaveBeenCalledWith({ name: 'sales-orders' })
  })

  it('remark 存在时显示备注字段', async () => {
    orderState.orderValue = makeOrder({ remark: '特殊备注' })
    getSalesOrderFn.mockResolvedValue({ data: orderState.orderValue })
    const wrapper = mountView()
    await flushPromises()
    expect(wrapper.text()).toContain('备注')
    expect(wrapper.text()).toContain('特殊备注')
  })
})
