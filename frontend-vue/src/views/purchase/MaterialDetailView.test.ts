import { describe, it, expect, vi, beforeEach } from 'vitest'
import { mountWithPlugins } from '@/test-utils'
import { flushPromises } from '@vue/test-utils'
import {
  NDescriptions, NDescriptionsItem, NButton, NSpace, NSpin, NModal, NForm, NFormItem, NInput,
} from 'naive-ui'
import MaterialDetailView from './MaterialDetailView.vue'

const { state, getFn, updateFn, refsFn, pushFn } = vi.hoisted(() => ({
  state: {
    material: null as any,
    canEditCap: true,
  },
  getFn: vi.fn(async () => ({ data: state.material })),
  updateFn: vi.fn(async () => ({ data: state.material })),
  refsFn: vi.fn(async () => ({ data: {
    purchase_orders: [],
    bom_usages: [],
    inventory: [],
    outbound_orders: [],
  } })),
  pushFn: vi.fn(),
}))

vi.mock('vue-router', () => ({
  useRouter: () => ({ push: pushFn, back: vi.fn() }),
  useRoute: () => ({ params: { id: 'm1' }, query: {} }),
}))

vi.mock('@/api/purchase', () => ({
  getMaterial: (...args: any[]) => getFn(...args),
  updateMaterial: (...args: any[]) => updateFn(...args),
}))

vi.mock('@/api/references', () => ({
  getMaterialReferences: (...args: any[]) => refsFn(...args),
}))

vi.mock('@/config/displayLabels', () => ({
  formatUnit: (u: string) => u ?? '',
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
}

function mountView() {
  return mountWithPlugins(MaterialDetailView, {
    stubNaiveComponents: false,
    global: { stubs },
  })
}

function makeMaterial(overrides: Partial<any> = {}) {
  return {
    id: 'm1',
    code: 'M001',
    name: '物料A',
    spec: '10x10',
    unit: '件',
    category: '原料',
    ...overrides,
  }
}

describe('MaterialDetailView', () => {
  beforeEach(() => {
    state.material = makeMaterial()
    state.canEditCap = true
    getFn.mockClear()
    updateFn.mockClear()
    refsFn.mockClear()
    pushFn.mockClear()
  })

  it('挂载时调用 getMaterial 与 getMaterialReferences', async () => {
    mountView()
    await flushPromises()
    expect(getFn).toHaveBeenCalledWith('m1')
    expect(refsFn).toHaveBeenCalledWith('m1')
  })

  it('渲染物料编码作为页面标题', async () => {
    const wrapper = mountView()
    await flushPromises()
    expect(wrapper.text()).toContain('物料 · M001')
  })

  it('渲染返回按钮', async () => {
    const wrapper = mountView()
    await flushPromises()
    const backBtn = wrapper.findAll('.n-button').find((b) => b.text().includes('返回'))
    expect(backBtn).toBeTruthy()
  })

  it('点击返回按钮跳转 purchase-materials 列表', async () => {
    const wrapper = mountView()
    await flushPromises()
    const backBtn = wrapper.findAll('.n-button').find((b) => b.text().includes('返回'))!
    await backBtn.trigger('click')
    expect(pushFn).toHaveBeenCalledWith({ name: 'purchase-materials' })
  })

  it('渲染基本信息描述列表', async () => {
    const wrapper = mountView()
    await flushPromises()
    const text = wrapper.text()
    expect(text).toContain('基本信息')
    expect(text).toContain('编码')
    expect(text).toContain('名称')
    expect(text).toContain('规格')
    expect(text).toContain('单位')
    expect(text).toContain('分类')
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

  it('渲染多个引用面板', async () => {
    const wrapper = mountView()
    await flushPromises()
    const panels = wrapper.findAll('.reference-list-panel-stub')
    expect(panels.length).toBeGreaterThanOrEqual(4)
    expect(wrapper.text()).toContain('采购引用')
    expect(wrapper.text()).toContain('物料清单组成引用')
    expect(wrapper.text()).toContain('库存记录')
    expect(wrapper.text()).toContain('出库引用')
  })

  it('getMaterial 失败时显示错误消息', async () => {
    getFn.mockRejectedValueOnce(new Error('加载失败'))
    const wrapper = mountView()
    await flushPromises()
    expect((wrapper as any).__naive.message.error).toHaveBeenCalledWith('加载失败')
  })

  it('spec 为空时显示 —', async () => {
    state.material = makeMaterial({ spec: null })
    const wrapper = mountView()
    await flushPromises()
    expect(wrapper.text()).toContain('—')
  })

  it('category 为空时显示 —', async () => {
    state.material = makeMaterial({ category: null })
    const wrapper = mountView()
    await flushPromises()
    expect(wrapper.text()).toContain('—')
  })
})
