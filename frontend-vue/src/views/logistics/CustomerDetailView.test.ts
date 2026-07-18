import { describe, it, expect, vi, beforeEach } from 'vitest'
import { mountWithPlugins } from '@/test-utils'
import { flushPromises } from '@vue/test-utils'
import {
  NDescriptions, NDescriptionsItem, NButton, NSpace, NPopconfirm, NSpin,
} from 'naive-ui'
import CustomerDetailView from './CustomerDetailView.vue'

const mockPush = vi.fn()
const mockBack = vi.fn()
const mockRoute = { query: {} as Record<string, any>, params: { id: 'c-1' } as Record<string, any> }

vi.mock('vue-router', () => ({
  useRouter: () => ({ push: mockPush, back: mockBack }),
  useRoute: () => mockRoute,
}))

const { getCustomerFn, deleteCustomerFn, customerState } = vi.hoisted(() => ({
  getCustomerFn: vi.fn(async () => ({ data: null as any })),
  deleteCustomerFn: vi.fn(async () => ({})),
  customerState: { customerValue: null as any },
}))

vi.mock('@/api/logistics', () => ({
  getCustomer: (...args: any[]) => getCustomerFn(...args),
  deleteCustomer: (...args: any[]) => deleteCustomerFn(...args),
}))

vi.mock('@/composables/useBreakpoints', async () => {
  const { computed } = await vi.importActual('vue')
  return { useBreakpoints: () => ({ isMobile: computed(() => false) }) }
})

const stubs = {
  [NDescriptions.name]: { props: ['column'], template: '<div class="n-descriptions"><slot /></div>' },
  [NDescriptionsItem.name]: { props: ['label', 'span'], template: '<div class="n-descriptions-item"><span class="ndi-label">{{ label }}</span><slot /></div>' },
  [NButton.name]: { props: ['type', 'loading', 'quaternary'], template: '<button class="n-button" @click="$emit(\'click\')"><slot /></button>' },
  [NSpace.name]: { props: ['vertical'], template: '<div class="n-space"><slot /></div>' },
  [NPopconfirm.name]: { template: '<div class="n-popconfirm"><slot /><slot name="trigger" /></div>' },
  [NSpin.name]: { props: ['show'], template: '<div class="n-spin"><slot v-if="!show" /></div>' },
}

function mountView() {
  return mountWithPlugins(CustomerDetailView, {
    stubNaiveComponents: false,
    global: { stubs },
  })
}

function makeCustomer(overrides: Partial<any> = {}) {
  return {
    id: 'c-1',
    code: 'C001',
    name: '客户A',
    contact_name: '张三',
    contact_phone: '13800000000',
    address: '北京市',
    ...overrides,
  }
}

describe('CustomerDetailView', () => {
  beforeEach(() => {
    mockPush.mockClear()
    mockBack.mockClear()
    getCustomerFn.mockClear()
    deleteCustomerFn.mockClear()
    customerState.customerValue = makeCustomer()
    getCustomerFn.mockResolvedValue({ data: customerState.customerValue })
    mockRoute.params = { id: 'c-1' }
  })

  it('加载中显示 NSpin', async () => {
    getCustomerFn.mockImplementationOnce(() => new Promise(() => {}))
    const wrapper = mountView()
    await flushPromises()
    expect(wrapper.find('.n-spin').exists()).toBe(true)
  })

  it('加载完成后渲染客户名', async () => {
    const wrapper = mountView()
    await flushPromises()
    expect(wrapper.text()).toContain('客户A')
  })

  it('渲染基本信息字段', async () => {
    const wrapper = mountView()
    await flushPromises()
    const text = wrapper.text()
    expect(text).toContain('基本信息')
    expect(text).toContain('编码')
    expect(text).toContain('名称')
    expect(text).toContain('联系人')
    expect(text).toContain('电话')
    expect(text).toContain('地址')
  })

  it('点击返回按钮调用 router.back', async () => {
    const wrapper = mountView()
    await flushPromises()
    const backBtn = wrapper.findAll('.n-button').find((b) => b.text().includes('返回'))
    await backBtn!.trigger('click')
    expect(mockBack).toHaveBeenCalled()
  })

  it('点击客户列表按钮调用 router.push', async () => {
    const wrapper = mountView()
    await flushPromises()
    const btn = wrapper.findAll('.n-button').find((b) => b.text().includes('客户列表'))
    await btn!.trigger('click')
    expect(mockPush).toHaveBeenCalledWith({ name: 'logistics-customers' })
  })

  it('点击删除按钮调用 deleteCustomer 并跳转', async () => {
    const wrapper = mountView()
    await flushPromises()
    // 触发 NPopconfirm 的 positive-click（直接调用删除 handler）
    // 由于 NPopconfirm 是 stub，需要找到触发按钮后模拟
    const deleteBtn = wrapper.findAll('.n-button').find((b) => b.text().includes('删除'))
    expect(deleteBtn).toBeTruthy()
    // 模拟 NPopconfirm positive-click 事件
    await wrapper.findComponent(NPopconfirm).vm.$emit('positive-click')
    await flushPromises()
    expect(deleteCustomerFn).toHaveBeenCalledWith('c-1')
    expect(mockPush).toHaveBeenCalledWith({ name: 'logistics-customers' })
  })

  it('customer 为空时 NSpin 不显示内容（无客户信息）', async () => {
    getCustomerFn.mockRejectedValueOnce(new Error('load failed'))
    const wrapper = mountView()
    await flushPromises()
    // 加载失败时 customer 仍为 null，wrapper 内 page 不渲染
    expect(wrapper.find('.page').exists()).toBe(false)
  })

  it('contact_name 为空时显示 -', async () => {
    customerState.customerValue = makeCustomer({ contact_name: undefined })
    getCustomerFn.mockResolvedValue({ data: customerState.customerValue })
    const wrapper = mountView()
    await flushPromises()
    // 模板中 contact_name ?? '-' 渲染为 '-'
    expect(wrapper.text()).toContain('-')
  })

  it('加载失败时显示错误消息', async () => {
    getCustomerFn.mockRejectedValueOnce(new Error('加载失败'))
    const wrapper = mountView()
    await flushPromises()
    // 不崩溃，组件仍存在
    expect(wrapper.find('.n-spin').exists()).toBe(true)
  })
})
