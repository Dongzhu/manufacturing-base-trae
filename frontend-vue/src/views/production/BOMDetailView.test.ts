import { describe, it, expect, vi, beforeEach } from 'vitest'
import { mountWithPlugins } from '@/test-utils'
import { flushPromises } from '@vue/test-utils'
import {
  NDescriptions, NDescriptionsItem, NTag, NButton, NSpace, NSpin, NDataTable, NPopconfirm,
} from 'naive-ui'
import BOMDetailView from './BOMDetailView.vue'

const { state, getFn, deleteFn, pushFn, backFn } = vi.hoisted(() => ({
  state: { bom: null as any },
  getFn: vi.fn(async () => ({ data: state.bom })),
  deleteFn: vi.fn(async () => ({ data: {} })),
  pushFn: vi.fn(),
  backFn: vi.fn(),
}))

vi.mock('vue-router', () => ({
  useRouter: () => ({ push: pushFn, back: backFn }),
  useRoute: () => ({ params: { id: 'b1' }, query: {} }),
}))

vi.mock('@/api/production', () => ({
  getBOM: (...args: any[]) => getFn(...args),
  deleteBOM: (...args: any[]) => deleteFn(...args),
}))

vi.mock('@/composables/useBreakpoints', async () => {
  const { computed } = await vi.importActual('vue')
  return {
    useBreakpoints: () => ({ isMobile: computed(() => false), isDesktop: computed(() => true) }),
  }
})

const stubs = {
  [NDescriptions.name]: { template: '<div class="n-descriptions"><slot /></div>' },
  [NDescriptionsItem.name]: { props: ['label'], template: '<div class="n-descriptions-item"><span>{{ label }}</span><slot /></div>' },
  [NTag.name]: { template: '<span class="n-tag"><slot /></span>' },
  [NButton.name]: { template: '<button class="n-button" @click="$emit(\'click\')"><slot /></button>' },
  [NSpace.name]: { template: '<div class="n-space"><slot /></div>' },
  [NSpin.name]: { props: ['show'], template: '<div class="n-spin"><slot v-if="!show" /></div>' },
  [NDataTable.name]: { props: ['data', 'columns'], template: '<div class="n-data-table"><slot /></div>' },
  [NPopconfirm.name]: { template: '<div class="n-popconfirm"><slot /><slot name="trigger" /></div>' },
}

function mountView() {
  return mountWithPlugins(BOMDetailView, {
    stubNaiveComponents: false,
    global: { stubs },
  })
}

function makeBom(overrides: Partial<any> = {}) {
  return {
    id: 'b1',
    product_id: 'p1',
    version: '1.0',
    is_active: true,
    remark: '',
    items: [
      { id: 'bi1', material_id: 'm1', material: { code: 'M001', name: '物料A', unit: '件' }, quantity: 10, unit: '件' },
    ],
    ...overrides,
  }
}

describe('BOMDetailView', () => {
  beforeEach(() => {
    state.bom = makeBom()
    getFn.mockClear()
    deleteFn.mockClear()
    pushFn.mockClear()
    backFn.mockClear()
  })

  it('挂载时调用 getBOM 加载详情', async () => {
    mountView()
    await flushPromises()
    expect(getFn).toHaveBeenCalledWith('b1')
  })

  it('渲染 BOM 版本号', async () => {
    const wrapper = mountView()
    await flushPromises()
    expect(wrapper.text()).toContain('1.0')
  })

  it('渲染返回按钮', async () => {
    const wrapper = mountView()
    await flushPromises()
    expect(wrapper.text()).toContain('返回')
  })

  it('渲染基本信息描述列表', async () => {
    const wrapper = mountView()
    await flushPromises()
    const text = wrapper.text()
    expect(text).toContain('基本信息')
    expect(text).toContain('BOM ID')
    expect(text).toContain('产品ID')
    expect(text).toContain('版本')
    expect(text).toContain('状态')
  })

  it('is_active=true 时状态显示启用', async () => {
    const wrapper = mountView()
    await flushPromises()
    expect(wrapper.text()).toContain('启用')
  })

  it('is_active=false 时状态显示停用', async () => {
    state.bom = makeBom({ is_active: false })
    const wrapper = mountView()
    await flushPromises()
    expect(wrapper.text()).toContain('停用')
  })

  it('有 remark 时渲染备注项', async () => {
    state.bom = makeBom({ remark: '特殊备注' })
    const wrapper = mountView()
    await flushPromises()
    expect(wrapper.text()).toContain('备注')
    expect(wrapper.text()).toContain('特殊备注')
  })

  it('有 items 时渲染物料清单表格', async () => {
    const wrapper = mountView()
    await flushPromises()
    expect(wrapper.text()).toContain('物料清单')
    expect(wrapper.find('.n-data-table').exists()).toBe(true)
  })

  it('items 为空时不渲染表格', async () => {
    state.bom = makeBom({ items: [] })
    const wrapper = mountView()
    await flushPromises()
    expect(wrapper.find('.n-data-table').exists()).toBe(false)
  })

  it('渲染编辑与删除按钮', async () => {
    const wrapper = mountView()
    await flushPromises()
    const text = wrapper.text()
    expect(text).toContain('编辑')
    expect(text).toContain('删除')
  })

  it('getBOM 失败时显示错误消息', async () => {
    getFn.mockRejectedValueOnce(new Error('加载失败'))
    const wrapper = mountView()
    await flushPromises()
    expect((wrapper as any).__naive.message.error).toHaveBeenCalledWith('加载失败')
  })

  it('点击返回按钮调用 router.back', async () => {
    const wrapper = mountView()
    await flushPromises()
    const backBtn = wrapper.findAll('.n-button').find((b) => b.text().includes('返回'))!
    await backBtn.trigger('click')
    expect(backFn).toHaveBeenCalled()
  })
})
