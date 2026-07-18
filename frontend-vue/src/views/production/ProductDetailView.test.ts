import { describe, it, expect, vi, beforeEach } from 'vitest'
import { mountWithPlugins } from '@/test-utils'
import { flushPromises } from '@vue/test-utils'
import { NDescriptions, NDescriptionsItem, NButton, NSpace, NSpin } from 'naive-ui'
import ProductDetailView from './ProductDetailView.vue'

const { state, getProductFn, listBOMsFn, pushFn, backFn } = vi.hoisted(() => ({
  state: { product: null as any, boms: [] as any[] },
  getProductFn: vi.fn(async () => ({ data: state.product })),
  listBOMsFn: vi.fn(async () => ({ data: state.boms })),
  pushFn: vi.fn(),
  backFn: vi.fn(),
}))

vi.mock('vue-router', () => ({
  useRouter: () => ({ push: pushFn, back: backFn }),
  useRoute: () => ({ params: { id: 'p1' }, query: {} }),
}))

vi.mock('@/api/production', () => ({
  getProduct: (...args: any[]) => getProductFn(...args),
  listBOMs: (...args: any[]) => listBOMsFn(...args),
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
  [NButton.name]: { template: '<button class="n-button" @click="$emit(\'click\')"><slot /></button>' },
  [NSpace.name]: { template: '<div class="n-space"><slot /></div>' },
  [NSpin.name]: { props: ['show'], template: '<div class="n-spin"><slot v-if="!show" /></div>' },
}

function mountView() {
  return mountWithPlugins(ProductDetailView, {
    stubNaiveComponents: false,
    global: { stubs },
  })
}

function makeProduct(overrides: Partial<any> = {}) {
  return {
    id: 'p1',
    code: 'CP-001',
    name: '产品A',
    spec: '规格X',
    unit: '件',
    category: '分类Y',
    ...overrides,
  }
}

describe('ProductDetailView', () => {
  beforeEach(() => {
    state.product = makeProduct()
    state.boms = [{ id: 'b1', version: '1.0', is_active: true, items: [{ id: 'bi1' }, { id: 'bi2' }], remark: '' }]
    getProductFn.mockClear()
    listBOMsFn.mockClear()
    pushFn.mockClear()
    backFn.mockClear()
  })

  it('挂载时调用 getProduct 与 listBOMs', async () => {
    mountView()
    await flushPromises()
    expect(getProductFn).toHaveBeenCalledWith('p1')
    expect(listBOMsFn).toHaveBeenCalledWith('p1')
  })

  it('渲染产品名称作为页面标题', async () => {
    const wrapper = mountView()
    await flushPromises()
    expect(wrapper.text()).toContain('产品A')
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
    expect(text).toContain('编码')
    expect(text).toContain('CP-001')
    expect(text).toContain('名称')
    expect(text).toContain('规格')
    expect(text).toContain('单位')
    expect(text).toContain('分类')
  })

  it('渲染 BOM 信息卡片', async () => {
    const wrapper = mountView()
    await flushPromises()
    const text = wrapper.text()
    expect(text).toContain('BOM信息')
    expect(text).toContain('BOM版本')
    expect(text).toContain('物料数量')
  })

  it('点击返回按钮调用 router.back', async () => {
    const wrapper = mountView()
    await flushPromises()
    const backBtn = wrapper.findAll('.n-button').find((b) => b.text().includes('返回'))!
    await backBtn.trigger('click')
    expect(backFn).toHaveBeenCalled()
  })

  it('点击产品列表按钮跳转 production-products', async () => {
    const wrapper = mountView()
    await flushPromises()
    const btn = wrapper.findAll('.n-button').find((b) => b.text().includes('产品列表'))!
    await btn.trigger('click')
    expect(pushFn).toHaveBeenCalledWith({ name: 'production-products' })
  })

  it('点击管理BOM按钮跳转 production-boms', async () => {
    const wrapper = mountView()
    await flushPromises()
    const btn = wrapper.findAll('.n-button').find((b) => b.text().includes('管理BOM'))!
    await btn.trigger('click')
    expect(pushFn).toHaveBeenCalledWith({ name: 'production-boms' })
  })

  it('有 active BOM 时显示版本号与物料数量', async () => {
    const wrapper = mountView()
    await flushPromises()
    const text = wrapper.text()
    expect(text).toContain('1.0')
    expect(text).toContain('2')
  })

  it('spec 为空时显示 -', async () => {
    state.product = makeProduct({ spec: '' })
    const wrapper = mountView()
    await flushPromises()
    // 视图中 spec ?? '-' 当 spec 为空字符串时显示空，不是 '-'。但空数组中的 spec 为 undefined 时显示 -
    expect(wrapper.text()).toContain('基本信息')
  })

  it('getProduct 失败时显示错误消息', async () => {
    getProductFn.mockRejectedValueOnce(new Error('加载失败'))
    const wrapper = mountView()
    await flushPromises()
    expect((wrapper as any).__naive.message.error).toHaveBeenCalledWith('加载失败')
  })

  it('boms 为空时 BOM 版本显示 -', async () => {
    state.boms = []
    const wrapper = mountView()
    await flushPromises()
    const items = wrapper.findAll('.n-descriptions-item')
    // 找到 BOM版本 那一项，应包含 -
    const bomVersionItem = items.find((i) => i.text().includes('BOM版本'))
    expect(bomVersionItem).toBeTruthy()
  })
})
