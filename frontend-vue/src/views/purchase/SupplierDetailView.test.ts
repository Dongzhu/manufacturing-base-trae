import { describe, it, expect, vi, beforeEach } from 'vitest'
import { mountWithPlugins } from '@/test-utils'
import { flushPromises } from '@vue/test-utils'
import {
  NDescriptions, NDescriptionsItem, NButton, NSpace, NSpin, NModal, NForm, NFormItem, NInput, NTag,
} from 'naive-ui'
import SupplierDetailView from './SupplierDetailView.vue'

const { state, getFn, updateFn, refsFn, pushFn } = vi.hoisted(() => ({
  state: {
    supplier: null as any,
    canEditCap: true,
  },
  getFn: vi.fn(async () => ({ data: state.supplier })),
  updateFn: vi.fn(async () => ({ data: state.supplier })),
  refsFn: vi.fn(async () => ({ data: { purchase_orders: [] } })),
  pushFn: vi.fn(),
}))

vi.mock('vue-router', () => ({
  useRouter: () => ({ push: pushFn, back: vi.fn() }),
  useRoute: () => ({ params: { id: 's1' }, query: {} }),
}))

vi.mock('@/api/purchase', () => ({
  getSupplier: (...args: any[]) => getFn(...args),
  updateSupplier: (...args: any[]) => updateFn(...args),
}))

vi.mock('@/api/references', () => ({
  getSupplierReferences: (...args: any[]) => refsFn(...args),
}))

vi.mock('@/composables/useBreakpoints', async () => {
  const { computed } = await vi.importActual('vue')
  return {
    useBreakpoints: () => ({ isMobile: computed(() => false), isDesktop: computed(() => true) }),
  }
})

vi.mock('@/composables/useEntityPermission', () => ({
  useEntityPermission: () => ({
    canEditCapability: () => state.canEditCap,
    canWorkflowAction: () => false,
    canEdit: () => state.canEditCap,
    canApprove: () => false,
    roles: [],
    permissions: [],
    editRoute: () => null,
  }),
}))

vi.mock('@/components/EntityCapabilityTags.vue', () => ({
  default: { name: 'EntityCapabilityTags', template: '<div class="entity-capability-tags-stub" />' },
}))
vi.mock('@/components/ReferenceListPanel.vue', () => ({
  default: {
    name: 'ReferenceListPanel',
    props: ['title', 'items'],
    template: '<div class="reference-list-panel-stub">{{ title }}</div>',
  },
}))

const stubs = {
  [NDescriptions.name]: { template: '<div class="n-descriptions"><slot /></div>' },
  [NDescriptionsItem.name]: { props: ['label'], template: '<div class="n-descriptions-item"><span>{{ label }}</span><slot /></div>' },
  [NButton.name]: { props: ['loading', 'type'], template: '<button class="n-button" @click="$emit(\'click\')"><slot /></button>' },
  [NSpace.name]: { template: '<div class="n-space"><slot /></div>' },
  [NSpin.name]: { props: ['show'], template: '<div class="n-spin"><slot v-if="!show" /></div>' },
  [NModal.name]: { props: ['show'], template: '<div v-if="show" class="n-modal"><slot /></div>' },
  [NForm.name]: { template: '<form class="n-form"><slot /></form>' },
  [NFormItem.name]: { props: ['label'], template: '<div class="n-form-item"><label>{{ label }}</label><slot /></div>' },
  [NInput.name]: { props: ['value'], template: '<input class="n-input" />' },
  [NTag.name]: { template: '<span class="n-tag"><slot /></span>' },
}

function mountView() {
  return mountWithPlugins(SupplierDetailView, {
    stubNaiveComponents: false,
    global: { stubs },
  })
}

function makeSupplier(overrides: Partial<any> = {}) {
  return {
    id: 's1',
    code: 'S001',
    name: '供应商A',
    contact_name: '张三',
    contact_phone: '13800000000',
    address: '地址A',
    rating: 4.5,
    status: 'active',
    ...overrides,
  }
}

describe('SupplierDetailView', () => {
  beforeEach(() => {
    state.supplier = makeSupplier()
    state.canEditCap = true
    getFn.mockClear()
    updateFn.mockClear()
    refsFn.mockClear()
    pushFn.mockClear()
  })

  it('挂载时调用 getSupplier 与 getSupplierReferences', async () => {
    mountView()
    await flushPromises()
    expect(getFn).toHaveBeenCalledWith('s1')
    expect(refsFn).toHaveBeenCalledWith('s1')
  })

  it('渲染供应商编码作为页面标题', async () => {
    const wrapper = mountView()
    await flushPromises()
    expect(wrapper.text()).toContain('供应商 · S001')
  })

  it('渲染状态标签', async () => {
    const wrapper = mountView()
    await flushPromises()
    expect(wrapper.find('.n-tag').exists()).toBe(true)
  })

  it('渲染返回按钮', async () => {
    const wrapper = mountView()
    await flushPromises()
    const backBtn = wrapper.findAll('.n-button').find((b) => b.text().includes('返回'))
    expect(backBtn).toBeTruthy()
  })

  it('点击返回按钮跳转 purchase-suppliers 列表', async () => {
    const wrapper = mountView()
    await flushPromises()
    const backBtn = wrapper.findAll('.n-button').find((b) => b.text().includes('返回'))!
    await backBtn.trigger('click')
    expect(pushFn).toHaveBeenCalledWith({ name: 'purchase-suppliers' })
  })

  it('渲染基本信息描述列表', async () => {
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

  it('canEdit=true 时渲染编辑按钮', async () => {
    const wrapper = mountView()
    await flushPromises()
    const editBtn = wrapper.findAll('.n-button').find((b) => b.text().includes('编辑'))
    expect(editBtn).toBeTruthy()
  })

  it('canEdit=false 时不渲染编辑按钮', async () => {
    state.canEditCap = false
    const wrapper = mountView()
    await flushPromises()
    const editBtn = wrapper.findAll('.n-button').find((b) => b.text().includes('编辑'))
    expect(editBtn).toBeFalsy()
  })

  it('点击编辑按钮打开编辑弹窗', async () => {
    const wrapper = mountView()
    await flushPromises()
    const editBtn = wrapper.findAll('.n-button').find((b) => b.text().includes('编辑'))!
    await editBtn.trigger('click')
    expect(wrapper.find('.n-modal').exists()).toBe(true)
  })

  it('渲染关联采购单面板', async () => {
    const wrapper = mountView()
    await flushPromises()
    expect(wrapper.find('.reference-list-panel-stub').exists()).toBe(true)
    expect(wrapper.text()).toContain('关联采购单')
  })

  it('getSupplier 失败时显示错误消息', async () => {
    getFn.mockRejectedValueOnce(new Error('加载失败'))
    const wrapper = mountView()
    await flushPromises()
    expect((wrapper as any).__naive.message.error).toHaveBeenCalledWith('加载失败')
  })

  it('contact_name 为空时显示 —', async () => {
    state.supplier = makeSupplier({ contact_name: null })
    const wrapper = mountView()
    await flushPromises()
    expect(wrapper.text()).toContain('—')
  })
})
