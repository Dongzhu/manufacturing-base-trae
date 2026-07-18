import { describe, it, expect, vi, beforeEach } from 'vitest'
import { mountWithPlugins } from '@/test-utils'
import { flushPromises } from '@vue/test-utils'
import { NDescriptions, NDescriptionsItem, NTag, NButton, NSpace, NSpin } from 'naive-ui'
import { computed } from 'vue'
import CashReceiptDetailView from './CashReceiptDetailView.vue'

const mockPush = vi.fn()
const mockBack = vi.fn()
const mockRoute = { params: { id: 'r-1' } as Record<string, any> }

vi.mock('vue-router', () => ({
  useRouter: () => ({ push: mockPush, back: mockBack }),
  useRoute: () => mockRoute,
}))

const { requestGetFn } = vi.hoisted(() => ({
  requestGetFn: vi.fn(async () => ({ data: null })),
}))

vi.mock('@/api/request', () => ({
  default: {
    get: (...args: any[]) => requestGetFn(...args),
    post: vi.fn(async () => ({ data: {} })),
    put: vi.fn(async () => ({ data: {} })),
    delete: vi.fn(async () => ({ data: {} })),
  },
}))

vi.mock('@/composables/useBreakpoints', () => ({
  useBreakpoints: () => ({
    isMobile: computed(() => false),
    isDesktop: computed(() => true),
  }),
}))

const stubs = {
  [NDescriptions.name]: { props: ['column', 'labelPlacement', 'bordered'], template: '<div class="n-descriptions"><slot /></div>' },
  [NDescriptionsItem.name]: { props: ['label', 'span'], template: '<div class="n-descriptions-item"><span class="label">{{ label }}</span>: <slot /></div>' },
  [NTag.name]: { props: ['type'], template: '<span class="n-tag"><slot /></span>' },
  [NButton.name]: {
    props: ['quaternary'],
    template: '<button class="n-button" @click="$emit(\'click\')"><slot /></button>',
  },
  [NSpace.name]: { props: ['vertical'], template: '<div class="n-space"><slot /></div>' },
  [NSpin.name]: { props: ['show'], template: '<div class="n-spin"><slot v-if="!show" /></div>' },
}

function mountView() {
  return mountWithPlugins(CashReceiptDetailView, {
    stubNaiveComponents: false,
    global: { stubs },
  })
}

describe('CashReceiptDetailView', () => {
  beforeEach(() => {
    mockPush.mockClear()
    mockBack.mockClear()
    requestGetFn.mockClear()
    requestGetFn.mockResolvedValue({ data: null })
  })

  it('挂载时根据 route.params.id 调用 request.get', async () => {
    mountView()
    await flushPromises()
    expect(requestGetFn).toHaveBeenCalledWith('/finance/cash-receipts/r-1')
  })

  it('加载中时 NSpin.show=true', () => {
    requestGetFn.mockReturnValue(new Promise(() => {})) // 永不 resolve
    const wrapper = mountView()
    expect(wrapper.find('.n-spin').exists()).toBe(true)
  })

  it('有数据时渲染"收款单详情"标题', async () => {
    requestGetFn.mockResolvedValue({
      data: { id: 'r-1', receipt_no: 'CR001', amount: 100, status: 'draft', payment_method: 'cash', receipt_date: '2024-01-01' },
    })
    const wrapper = mountView()
    await flushPromises()
    expect(wrapper.text()).toContain('收款单详情')
  })

  it('有数据时渲染基本信息字段', async () => {
    requestGetFn.mockResolvedValue({
      data: { id: 'r-1', receipt_no: 'CR001', amount: 100, status: 'confirmed', payment_method: '银行转账', receipt_date: '2024-01-01', remark: '测试备注' },
    })
    const wrapper = mountView()
    await flushPromises()
    const text = wrapper.text()
    expect(text).toContain('基本信息')
    expect(text).toContain('CR001')
    expect(text).toContain('银行转账')
  })

  it('status=confirmed 时显示"已确认"标签', async () => {
    requestGetFn.mockResolvedValue({
      data: { id: 'r-1', receipt_no: 'CR001', amount: 100, status: 'confirmed' },
    })
    const wrapper = mountView()
    await flushPromises()
    expect(wrapper.text()).toContain('已确认')
  })

  it('status 非 confirmed 时显示原始状态', async () => {
    requestGetFn.mockResolvedValue({
      data: { id: 'r-1', receipt_no: 'CR001', amount: 100, status: 'draft' },
    })
    const wrapper = mountView()
    await flushPromises()
    expect(wrapper.text()).toContain('draft')
  })

  it('渲染"发票列表"按钮并触发 router.push', async () => {
    requestGetFn.mockResolvedValue({
      data: { id: 'r-1', receipt_no: 'CR001', amount: 100, status: 'confirmed' },
    })
    const wrapper = mountView()
    await flushPromises()
    const btn = wrapper.findAll('.n-button').find((b) => b.text().includes('发票列表'))
    expect(btn).toBeTruthy()
    await btn!.trigger('click')
    expect(mockPush).toHaveBeenCalled()
  })

  it('点击"返回"按钮调用 router.back', async () => {
    requestGetFn.mockResolvedValue({
      data: { id: 'r-1', receipt_no: 'CR001', amount: 100, status: 'confirmed' },
    })
    const wrapper = mountView()
    await flushPromises()
    const backBtn = wrapper.findAll('.n-button').find((b) => b.text().includes('返回'))
    expect(backBtn).toBeTruthy()
    await backBtn!.trigger('click')
    expect(mockBack).toHaveBeenCalled()
  })

  it('request.get 抛错时不崩溃', async () => {
    requestGetFn.mockRejectedValue(new Error('network'))
    const wrapper = mountView()
    await flushPromises()
    expect(wrapper.find('.n-spin').exists()).toBe(true)
  })

  it('amount 为 null 时不崩溃（边界条件）', async () => {
    requestGetFn.mockResolvedValue({
      data: { id: 'r-1', receipt_no: 'CR001', amount: null, status: 'confirmed' },
    })
    const wrapper = mountView()
    await flushPromises()
    expect(wrapper.text()).toContain('收款单详情')
  })
})
