import { describe, it, expect, vi, beforeEach } from 'vitest'
import { mountWithPlugins } from '@/test-utils'
import { flushPromises } from '@vue/test-utils'
import { NForm, NFormItem, NSelect, NInput, NInputNumber, NButton } from 'naive-ui'
import ProductionOrderCreateView from './ProductionOrderCreateView.vue'

const { state, listProductsFn, listBOMsFn, createFn, pushFn, backFn } = vi.hoisted(() => ({
  state: {
    products: [{ id: 'p1', code: 'CP-001', name: '产品A' }],
    bomsByProduct: {} as Record<string, any[]>,
    throwError: false,
  },
  listProductsFn: vi.fn(async () => ({ data: { items: state.products, total: state.products.length } })),
  listBOMsFn: vi.fn(async (id: string) => ({ data: state.bomsByProduct[id] ?? [] })),
  createFn: vi.fn(async () => ({ data: { id: 'po-new' } })),
  pushFn: vi.fn(),
  backFn: vi.fn(),
}))

vi.mock('vue-router', () => ({
  useRouter: () => ({ push: pushFn, back: backFn }),
}))

vi.mock('@/api/production', () => ({
  listProducts: (...args: any[]) => listProductsFn(...args),
  listBOMs: (...args: any[]) => listBOMsFn(...args),
  createProductionOrder: (...args: any[]) => createFn(...args),
}))

vi.mock('@/composables/useBreakpoints', async () => {
  const { computed } = await vi.importActual('vue')
  return {
    useBreakpoints: () => ({ isMobile: computed(() => false), isDesktop: computed(() => true) }),
  }
})

vi.mock('@/composables/useWorkScope', async () => {
  const { computed } = await vi.importActual('vue')
  return {
    useWorkScope: () => ({
      scopeParams: computed(() => ({})),
      isScoped: computed(() => false),
      label: computed(() => ''),
      ctx: { correlation_id: '', project_id: '', batch_id: '' },
    }),
    useScopeReload: vi.fn(),
  }
})

vi.mock('@/components/EntityLinkagePanel.vue', () => ({
  default: { name: 'EntityLinkagePanel', template: '<div class="entity-linkage-panel-stub" />' },
}))

const stubs = {
  [NForm.name]: { template: '<form class="n-form"><slot /></form>' },
  [NFormItem.name]: { props: ['label', 'required'], template: '<div class="n-form-item"><label>{{ label }}</label><slot /></div>' },
  [NSelect.name]: { props: ['value', 'options'], template: '<select class="n-select" />' },
  [NInput.name]: { props: ['value'], template: '<input class="n-input" />' },
  [NInputNumber.name]: { props: ['value', 'min'], template: '<input class="n-input-number" type="number" />' },
  [NButton.name]: { props: ['loading', 'type'], template: '<button class="n-button" @click="$emit(\'click\')"><slot /></button>' },
}

function mountView() {
  return mountWithPlugins(ProductionOrderCreateView, {
    stubNaiveComponents: false,
    global: { stubs },
  })
}

describe('ProductionOrderCreateView', () => {
  beforeEach(() => {
    state.products = [{ id: 'p1', code: 'CP-001', name: '产品A' }]
    state.bomsByProduct = {
      p1: [{ id: 'b1', version: '1.0', is_active: true }],
    }
    state.throwError = false
    listProductsFn.mockClear()
    listBOMsFn.mockClear()
    createFn.mockClear()
    pushFn.mockClear()
    backFn.mockClear()
  })

  it('渲染页面标题与返回按钮', () => {
    const wrapper = mountView()
    expect(wrapper.text()).toContain('新建生产工单')
    expect(wrapper.text()).toContain('选择产品与物料清单，下达制造任务')
    expect(wrapper.text()).toContain('返回')
  })

  it('渲染表单字段标签', () => {
    const wrapper = mountView()
    const text = wrapper.text()
    expect(text).toContain('产品')
    expect(text).toContain('物料清单')
    expect(text).toContain('计划数量')
    expect(text).toContain('备注')
  })

  it('挂载时调用 listProducts 加载产品选项', async () => {
    mountView()
    await flushPromises()
    expect(listProductsFn).toHaveBeenCalled()
  })

  it('渲染创建按钮', () => {
    const wrapper = mountView()
    const btn = wrapper.findAll('.n-button').find((b) => b.text().includes('创建'))
    expect(btn).toBeTruthy()
  })

  it('点击返回按钮调用 router.back', async () => {
    const wrapper = mountView()
    const backBtn = wrapper.findAll('.n-button').find((b) => b.text().includes('返回'))!
    await backBtn.trigger('click')
    expect(backFn).toHaveBeenCalled()
  })

  it('未选择产品时点击创建提示警告', async () => {
    const wrapper = mountView()
    await flushPromises()
    const comp = wrapper.findComponent(ProductionOrderCreateView)
    ;(comp.vm as any).form.product_id = null
    const createBtn = wrapper.findAll('.n-button').find((b) => b.text().includes('创建'))!
    await createBtn.trigger('click')
    await flushPromises()
    expect((wrapper as any).__naive.message.warning).toHaveBeenCalledWith('请选择产品')
    expect(createFn).not.toHaveBeenCalled()
  })

  it('选择产品后调用 listBOMs 加载物料清单', async () => {
    const wrapper = mountView()
    await flushPromises()
    const comp = wrapper.findComponent(ProductionOrderCreateView)
    await (comp.vm as any).onProductChange('p1')
    await flushPromises()
    expect(listBOMsFn).toHaveBeenCalledWith('p1')
  })

  it('创建成功后调用 message.success 并跳转详情页', async () => {
    const wrapper = mountView()
    await flushPromises()
    const comp = wrapper.findComponent(ProductionOrderCreateView)
    ;(comp.vm as any).form.product_id = 'p1'
    ;(comp.vm as any).form.bom_id = 'b1'
    await (comp.vm as any).submit()
    await flushPromises()
    expect(createFn).toHaveBeenCalled()
    expect((wrapper as any).__naive.message.success).toHaveBeenCalledWith('工单创建成功')
    expect(pushFn).toHaveBeenCalledWith({ name: 'production-order-detail', params: { id: 'po-new' } })
  })

  it('创建失败时调用 message.error', async () => {
    createFn.mockRejectedValueOnce(new Error('网络错误'))
    const wrapper = mountView()
    await flushPromises()
    const comp = wrapper.findComponent(ProductionOrderCreateView)
    ;(comp.vm as any).form.product_id = 'p1'
    await (comp.vm as any).submit()
    await flushPromises()
    expect((wrapper as any).__naive.message.error).toHaveBeenCalledWith('网络错误')
  })

  it('ctx.correlation_id 为空时不渲染 EntityLinkagePanel', () => {
    const wrapper = mountView()
    expect(wrapper.find('.entity-linkage-panel-stub').exists()).toBe(false)
  })
})
