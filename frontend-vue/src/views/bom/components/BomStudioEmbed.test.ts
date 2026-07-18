/**
 * BomStudioEmbed.vue 测试套件
 *
 * 覆盖：工具栏按钮渲染、作用域/锁状态标签、只读模式、DecomposeView 渲染、
 * 保存/撤销/重做/导出/导入/另存为模板流程、操作密码集成。
 * （iframe / postMessage / sendToFrame 已全部移除，改为 G6 DecomposeView + store 驱动）
 */
import { describe, it, expect, beforeEach, vi } from 'vitest'
import { flushPromises } from '@vue/test-utils'
import { createPinia, setActivePinia, type Pinia } from 'pinia'
import { NModal } from 'naive-ui'
import { mountWithPlugins } from '@/test-utils'
import BomStudioEmbed from './BomStudioEmbed.vue'

const pushFn = vi.fn()

vi.mock('vue-router', () => ({
  useRouter: () => ({ push: pushFn }),
}))

vi.mock('@/stores/auth', () => ({
  useAuthStore: () => ({ token: 'test-token', user: { id: 'u1' }, isLoggedIn: true }),
}))

vi.mock('@/stores/workContext', () => ({
  useWorkContextStore: () => ({ project_id: null, batch_id: null, correlation_id: null }),
}))

vi.mock('@/api/bom-scope', () => ({
  bomScopeAPI: {
    saveAsTemplate: vi.fn(async () => ({ data: { id: 'tpl-1' } })),
    undoBOMEdit: vi.fn(async () => ({ data: {} })),
    redoBOMEdit: vi.fn(async () => ({ data: {} })),
  },
}))

vi.mock('@/api/auth', () => ({
  verifyOperationPassword: vi.fn(async () => ({ data: {} })),
  setOperationPassword: vi.fn(),
  getOperationPasswordStatus: vi.fn(async () => ({ data: { has_operation_password: true } })),
}))

vi.mock('@/api/purchase', () => ({
  listMaterialCategories: vi.fn(async () => ({ data: { items: [] } })),
  listRecentMaterials: vi.fn(async () => ({ data: { items: [] } })),
  listFavoriteMaterials: vi.fn(async () => ({ data: { items: [] } })),
  recordRecentMaterial: vi.fn(),
  addFavoriteMaterial: vi.fn(),
  removeFavoriteMaterial: vi.fn(),
  searchMaterials: vi.fn(async () => ({ data: { items: [] } })),
}))

vi.mock('@/api/request', () => ({
  request: {
    get: vi.fn(async () => new Blob(['csv'])),
    post: vi.fn(async () => ({ data: { success_rows: 5, failed_rows: 0 } })),
  },
}))

// 用 vi.hoisted 创建 holder，mock 工厂内用动态 import 获取 ref 并创建真正的 Vue refs
const studioState = vi.hoisted(() => ({ refs: null as any }))
vi.mock('@/composables/useBomStudio', async () => {
  const { ref } = await import('vue')
  studioState.refs = {
    loading: ref(false),
    dirty: ref(false),
    lockVersion: ref(0),
    lockState: ref('unknown' as 'synced' | 'stale' | 'unknown'),
    undoCount: ref(0),
    redoCount: ref(0),
  }
  return {
    useBomStudio: () => studioState.refs,
  }
})

const childStubs = {
  DecomposeView: { template: '<div class="stub-decompose" />' },
  OperationPasswordDialog: {
    props: ['show', 'mode', 'actionLabel'],
    emits: ['update:show', 'success', 'cancel'],
    template: '<div v-if="show" class="stub-op-pwd" />',
  },
}

let pinia: Pinia

function mountEmbed(props: Record<string, any> = {}) {
  return mountWithPlugins(BomStudioEmbed, {
    props: { bomId: 'B1', scope: 'product', ...props },
    stubNaiveComponents: true,
    pinia,
    global: { stubs: childStubs },
  })
}

describe('BomStudioEmbed', () => {
  beforeEach(() => {
    pinia = createPinia()
    setActivePinia(pinia)
    vi.clearAllMocks()
    if (studioState.refs) {
      studioState.refs.loading.value = false
      studioState.refs.dirty.value = false
      studioState.refs.lockVersion.value = 0
      studioState.refs.lockState.value = 'unknown'
      studioState.refs.undoCount.value = 0
      studioState.refs.redoCount.value = 0
    }
  })

  it('渲染工具栏所有按钮（保存/撤销/重做/全屏/刷新/另存为模板/导出/导入）', async () => {
    const wrapper = mountEmbed()
    await flushPromises()
    const text = wrapper.text()
    expect(text).toContain('保存')
    expect(text).toContain('撤销')
    expect(text).toContain('重做')
    expect(text).toContain('全屏编辑')
    expect(text).toContain('刷新')
    expect(text).toContain('另存为模板')
    expect(text).toContain('导出')
    expect(text).toContain('导入')
  })

  it('渲染作用域标签（产品级）', async () => {
    const wrapper = mountEmbed({ scope: 'product' })
    await flushPromises()
    expect(wrapper.text()).toContain('产品级')
  })

  it('渲染作用域标签（批次级）', async () => {
    const wrapper = mountEmbed({ scope: 'batch' })
    await flushPromises()
    expect(wrapper.text()).toContain('批次级')
  })

  it('渲染作用域标签（项目级）', async () => {
    const wrapper = mountEmbed({ scope: 'project' })
    await flushPromises()
    expect(wrapper.text()).toContain('项目级')
  })

  it('mode=view 时显示只读标签', async () => {
    const wrapper = mountEmbed({ mode: 'view' })
    await flushPromises()
    expect(wrapper.text()).toContain('只读')
  })

  it('mode=edit 时不显示只读标签', async () => {
    const wrapper = mountEmbed({ mode: 'edit' })
    await flushPromises()
    expect(wrapper.text()).not.toContain('只读')
  })

  it('dirty=true 时显示未保存指示', async () => {
    studioState.refs.dirty.value = true
    const wrapper = mountEmbed()
    await flushPromises()
    expect(wrapper.text()).toContain('未保存')
  })

  it('dirty=false 时不显示未保存指示', async () => {
    studioState.refs.dirty.value = false
    const wrapper = mountEmbed()
    await flushPromises()
    expect(wrapper.text()).not.toContain('未保存')
  })

  it('lockVersion 渲染到锁标签', async () => {
    studioState.refs.lockVersion.value = 7
    const wrapper = mountEmbed()
    await flushPromises()
    expect(wrapper.text()).toContain('v7')
  })

  it('editable=false 禁用保存/撤销/重做/另存为模板按钮', async () => {
    const wrapper = mountEmbed({ editable: false })
    await flushPromises()
    const buttons = wrapper.findAll('button')
    const saveBtn = buttons.find((b: any) => b.text().includes('保存'))
    const undoBtn = buttons.find((b: any) => b.text().includes('撤销'))
    const redoBtn = buttons.find((b: any) => b.text().includes('重做'))
    const tplBtn = buttons.find((b: any) => b.text().includes('另存为模板'))
    expect(saveBtn?.attributes('disabled')).toBeDefined()
    expect(undoBtn?.attributes('disabled')).toBeDefined()
    expect(redoBtn?.attributes('disabled')).toBeDefined()
    expect(tplBtn?.attributes('disabled')).toBeDefined()
  })

  it('有 bomId 时渲染 DecomposeView', async () => {
    const wrapper = mountEmbed({ bomId: 'B1' })
    await flushPromises()
    expect(wrapper.find('.stub-decompose').exists()).toBe(true)
  })

  it('loading=true 时显示加载遮罩', async () => {
    studioState.refs.loading.value = true
    const wrapper = mountEmbed()
    await flushPromises()
    expect(wrapper.find('.studio-embed-loader').exists()).toBe(true)
    expect(wrapper.text()).toContain('BOM Studio 正在加载')
  })

  it('点击全屏编辑跳转 production-bom-studio', async () => {
    const wrapper = mountEmbed({ bomId: 'B1', scope: 'product', productId: 'P1' })
    await flushPromises()
    const btn = wrapper.findAll('button').find((b: any) => b.text().includes('全屏编辑'))
    expect(btn).toBeTruthy()
    await btn!.trigger('click')
    expect(pushFn).toHaveBeenCalledWith({
      name: 'production-bom-studio',
      query: { bomId: 'B1', scope: 'product', productId: 'P1' },
    })
  })

  it('点击另存为模板打开模板弹窗', async () => {
    const wrapper = mountEmbed()
    await flushPromises()
    const btn = wrapper.findAll('button').find((b: any) => b.text().includes('另存为模板'))
    await btn!.trigger('click')
    await flushPromises()
    const modals = wrapper.findAllComponents(NModal)
    const tplModal = modals.find(m => m.props('title') === '另存为 BOM 模板')
    expect(tplModal).toBeTruthy()
    expect(tplModal!.props('show')).toBe(true)
  })

  it('渲染 BOM 统计标签（bomItemCount）', async () => {
    const wrapper = mountEmbed()
    await flushPromises()
    const statsTag = wrapper.find('[data-testid="bom-stats-tag"]')
    expect(statsTag.exists()).toBe(true)
    expect(statsTag.text()).toContain('项')
  })

  it('点击保存无 sandboxSessionId 时提示进入沙箱', async () => {
    studioState.refs.dirty.value = true
    const wrapper = mountEmbed({ bomId: 'B1' })
    await flushPromises()
    const saveBtn = wrapper.findAll('button').find((b: any) => b.text().includes('保存'))
    await saveBtn!.trigger('click')
    await flushPromises()
    const naive = (wrapper as any).__naive
    expect(naive.message.info).toHaveBeenCalledWith(
      '请先进入沙箱编辑模式（在全屏 BOM Studio 中点击"进入编辑"）',
    )
  })

  it('点击刷新调用 store.refreshProjectTree', async () => {
    const { useBomStudioStore } = await import('@/stores/bomStudio')
    const store = useBomStudioStore()
    const spy = vi.spyOn(store, 'refreshProjectTree').mockResolvedValue(undefined)
    const wrapper = mountEmbed()
    await flushPromises()
    const btn = wrapper.findAll('button').find((b: any) => b.text().includes('刷新'))
    await btn!.trigger('click')
    await flushPromises()
    expect(spy).toHaveBeenCalled()
  })

  it('undoCount=0 时撤销按钮禁用', async () => {
    studioState.refs.undoCount.value = 0
    const wrapper = mountEmbed()
    await flushPromises()
    const undoBtn = wrapper.findAll('button').find((b: any) => b.text().includes('撤销'))
    expect(undoBtn?.attributes('disabled')).toBeDefined()
  })

  it('redoCount=0 时重做按钮禁用', async () => {
    studioState.refs.redoCount.value = 0
    const wrapper = mountEmbed()
    await flushPromises()
    const redoBtn = wrapper.findAll('button').find((b: any) => b.text().includes('重做'))
    expect(redoBtn?.attributes('disabled')).toBeDefined()
  })

  it('mount 时 selectBOM 同步到 store', async () => {
    const { useBomStudioStore } = await import('@/stores/bomStudio')
    const store = useBomStudioStore()
    mountEmbed({ bomId: 'B1', scope: 'batch' })
    await flushPromises()
    expect(store.currentBomId).toBe('B1')
    expect(store.scope).toBe('batch')
  })

  it('watch props.bomId 变化时同步 store', async () => {
    const { useBomStudioStore } = await import('@/stores/bomStudio')
    const store = useBomStudioStore()
    const wrapper = mountEmbed({ bomId: 'B1', scope: 'product' })
    await flushPromises()
    expect(store.currentBomId).toBe('B1')
    await wrapper.setProps({ bomId: 'B2' })
    await flushPromises()
    expect(store.currentBomId).toBe('B2')
  })
})
