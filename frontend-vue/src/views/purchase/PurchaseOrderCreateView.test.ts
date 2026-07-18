import { describe, it, expect, vi, beforeEach } from 'vitest'
import { mountWithPlugins } from '@/test-utils'
import { flushPromises } from '@vue/test-utils'
import {
  NForm, NFormItem, NSelect, NInput, NInputNumber, NButton, NSteps, NStep, NSpace, NDynamicInput,
} from 'naive-ui'
import PurchaseOrderCreateView from './PurchaseOrderCreateView.vue'

const { state, listSuppliersFn, listMaterialsFn, createFn, pushFn, backFn } = vi.hoisted(() => ({
  state: {
    suppliers: [{ id: 's1', code: 'S001', name: '供应商A' }],
    materials: [{ id: 'm1', code: 'M001', name: '物料A' }],
  },
  listSuppliersFn: vi.fn(async () => ({ data: { items: state.suppliers, total: state.suppliers.length } })),
  listMaterialsFn: vi.fn(async () => ({ data: { items: state.materials, total: state.materials.length } })),
  createFn: vi.fn(async () => ({ data: { id: 'po-new' } })),
  pushFn: vi.fn(),
  backFn: vi.fn(),
}))

vi.mock('vue-router', () => ({
  useRouter: () => ({ push: pushFn, back: backFn }),
}))

vi.mock('@/api/purchase', () => ({
  listSuppliers: (...args: any[]) => listSuppliersFn(...args),
  listMaterials: (...args: any[]) => listMaterialsFn(...args),
  createOrder: (...args: any[]) => createFn(...args),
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
  [NSteps.name]: { props: ['current'], template: '<div class="n-steps"><slot /></div>' },
  [NStep.name]: { props: ['title'], template: '<div class="n-step">{{ title }}</div>' },
  [NSpace.name]: { template: '<div class="n-space"><slot /></div>' },
  [NDynamicInput.name]: { props: ['value'], template: '<div class="n-dynamic-input"><slot /></div>' },
}

function mountView() {
  return mountWithPlugins(PurchaseOrderCreateView, {
    stubNaiveComponents: false,
    global: { stubs },
  })
}

describe('PurchaseOrderCreateView', () => {
  beforeEach(() => {
    state.suppliers = [{ id: 's1', code: 'S001', name: '供应商A' }]
    state.materials = [{ id: 'm1', code: 'M001', name: '物料A' }]
    listSuppliersFn.mockClear()
    listMaterialsFn.mockClear()
    createFn.mockClear()
    pushFn.mockClear()
    backFn.mockClear()
  })

  it('渲染页面标题与返回按钮', () => {
    const wrapper = mountView()
    expect(wrapper.text()).toContain('新建采购单')
    expect(wrapper.text()).toContain('选择供应商、填写明细并提交审批')
  })

  it('渲染 3 个步骤', () => {
    const wrapper = mountView()
    const text = wrapper.text()
    expect(text).toContain('选择供应商')
    expect(text).toContain('填写明细')
    expect(text).toContain('确认提交')
  })

  it('挂载时并行加载供应商与物料', async () => {
    mountView()
    await flushPromises()
    expect(listSuppliersFn).toHaveBeenCalled()
    expect(listMaterialsFn).toHaveBeenCalled()
  })

  it('step=1 时显示供应商选择表单', () => {
    const wrapper = mountView()
    const text = wrapper.text()
    expect(text).toContain('供应商')
    expect(text).toContain('备注')
  })

  it('点击返回按钮调用 router.back', async () => {
    const wrapper = mountView()
    const backBtn = wrapper.findAll('.n-button').find((b) => b.text().includes('返回'))!
    await backBtn.trigger('click')
    expect(backFn).toHaveBeenCalled()
  })

  it('未选供应商时 submit 提示警告', async () => {
    const wrapper = mountView()
    await flushPromises()
    const comp = wrapper.findComponent(PurchaseOrderCreateView)
    ;(comp.vm as any).form.supplier_id = null
    await (comp.vm as any).submit()
    expect((wrapper as any).__naive.message.warning).toHaveBeenCalledWith('请选择供应商')
    expect(createFn).not.toHaveBeenCalled()
  })

  it('无明细时 submit 提示警告', async () => {
    const wrapper = mountView()
    await flushPromises()
    const comp = wrapper.findComponent(PurchaseOrderCreateView)
    ;(comp.vm as any).form.supplier_id = 's1'
    ;(comp.vm as any).form.items = [{ material_id: null, quantity: 0, unit_price: 0, lot_no: '' }]
    await (comp.vm as any).submit()
    expect((wrapper as any).__naive.message.warning).toHaveBeenCalledWith('请添加至少一条明细')
  })

  it('创建成功后跳转详情页', async () => {
    const wrapper = mountView()
    await flushPromises()
    const comp = wrapper.findComponent(PurchaseOrderCreateView)
    ;(comp.vm as any).form.supplier_id = 's1'
    ;(comp.vm as any).form.items = [{ material_id: 'm1', quantity: 5, unit_price: 10, lot_no: '' }]
    await (comp.vm as any).submit()
    await flushPromises()
    expect(createFn).toHaveBeenCalled()
    expect((wrapper as any).__naive.message.success).toHaveBeenCalledWith('采购单创建成功')
    expect(pushFn).toHaveBeenCalledWith({ name: 'purchase-order-detail', params: { id: 'po-new' } })
  })

  it('创建失败时显示错误消息', async () => {
    createFn.mockRejectedValueOnce(new Error('创建失败'))
    const wrapper = mountView()
    await flushPromises()
    const comp = wrapper.findComponent(PurchaseOrderCreateView)
    ;(comp.vm as any).form.supplier_id = 's1'
    ;(comp.vm as any).form.items = [{ material_id: 'm1', quantity: 5, unit_price: 10, lot_no: '' }]
    await (comp.vm as any).submit()
    await flushPromises()
    expect((wrapper as any).__naive.message.error).toHaveBeenCalledWith('创建失败')
  })

  it('ctx.correlation_id 为空时不渲染 EntityLinkagePanel', () => {
    const wrapper = mountView()
    expect(wrapper.find('.entity-linkage-panel-stub').exists()).toBe(false)
  })
})
