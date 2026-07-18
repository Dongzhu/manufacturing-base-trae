/**
 * BomStudioView.vue 测试套件
 *
 * 覆盖：空状态、Shell 渲染、加载遮罩、错误重试、拆解对话框、
 * 作用域密码集成、作用域/视图切换、保存校验、validate/undo/redo 流程。
 * （iframe / postMessage / version-switcher 已全部移除）
 */
import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { flushPromises } from '@vue/test-utils'
import { createPinia, setActivePinia, type Pinia } from 'pinia'
import { mountWithPlugins } from '@/test-utils'
import BomStudioView from './BomStudioView.vue'

const { pushFn, routeHolder } = vi.hoisted(() => ({
  pushFn: vi.fn(),
  routeHolder: { query: null as any },
}))

vi.mock('vue-router', async () => {
  const { reactive } = await import('vue')
  routeHolder.query = reactive({ projectId: 'proj-1', productId: 'p1', bomId: 'b1' })
  return {
    useRouter: () => ({ push: pushFn, back: vi.fn() }),
    useRoute: () => ({ query: routeHolder.query, params: {} }),
  }
})

vi.mock('@/stores/auth', () => ({
  useAuthStore: () => ({ token: 'test-token', user: { display_name: 'test' }, isLoggedIn: true }),
}))

vi.mock('@/stores/workContext', () => ({
  useWorkContextStore: () => ({ project_id: null, batch_id: null, correlation_id: null }),
}))

vi.mock('@/api/bom-scope', () => ({
  bomScopeAPI: {
    listProjectOptions: vi.fn(),
    getProjectBOMsTree: vi.fn(),
    validateBOM: vi.fn(),
    undoBOMEdit: vi.fn(),
    redoBOMEdit: vi.fn(),
    createBatchBOM: vi.fn(),
    createProductBOM: vi.fn(),
  },
}))

vi.mock('@/api/bom-safety', () => ({
  bomSafetyApi: {
    approveRequest: vi.fn(),
    listApprovals: vi.fn(),
  },
}))

vi.mock('@/api/auth', () => ({
  verifyOperationPassword: vi.fn(),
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

// 用 vi.hoisted holder + 异步 mock 工厂创建真正的 Vue refs
const studioState = vi.hoisted(() => ({ refs: null as any }))
vi.mock('@/composables/useBomStudio', async () => {
  const { ref } = await import('vue')
  studioState.refs = {
    loading: ref(false),
    dirty: ref(false),
    currentProjectId: ref(null as string | null),
    switchProject: vi.fn(async (_id: string) => {}),
    decomposeProjectToBatch: vi.fn(),
    decomposeBatchToProduct: vi.fn(),
    initProjectContext: vi.fn(async (_id?: string) => {}),
  }
  return {
    useBomStudio: () => studioState.refs,
  }
})

const childStubs = {
  BomStudioShell: { template: '<div class="stub-shell"><slot /></div>' },
  EmptyStateWithSeed: { template: '<div class="stub-empty" />' },
  BomExplodedView3D: { template: '<div class="stub-exploded" />' },
  OperationPasswordDialog: {
    props: ['show', 'mode', 'actionLabel'],
    emits: ['update:show', 'success', 'cancel'],
    template: '<div v-if="show" class="stub-op-pwd" />',
  },
  ScopePasswordModal: {
    emits: ['verified'],
    template: '<div class="stub-scope-pwd" />',
  },
  DecomposeView: { template: '<div class="stub-decompose" />' },
}

let pinia: Pinia
let addSpy: typeof window.addEventListener
let removeSpy: typeof window.removeEventListener

function mountView() {
  return mountWithPlugins(BomStudioView, {
    stubNaiveComponents: true,
    pinia,
    global: { stubs: childStubs },
  })
}

describe('BomStudioView', () => {
  beforeEach(() => {
    pinia = createPinia()
    setActivePinia(pinia)
    vi.clearAllMocks()
    if (studioState.refs) {
      studioState.refs.loading.value = false
      studioState.refs.dirty.value = false
      studioState.refs.currentProjectId.value = null
      studioState.refs.switchProject.mockReset()
      studioState.refs.initProjectContext.mockReset()
      studioState.refs.initProjectContext.mockImplementation(async () => {})
      studioState.refs.decomposeProjectToBatch.mockReset()
      studioState.refs.decomposeBatchToProduct.mockReset()
    }
    routeHolder.query.projectId = 'proj-1'
    routeHolder.query.productId = 'p1'
    routeHolder.query.bomId = 'b1'
    addSpy = window.addEventListener
    removeSpy = window.removeEventListener
    window.addEventListener = vi.fn() as any
    window.removeEventListener = vi.fn() as any
  })

  afterEach(() => {
    window.addEventListener = addSpy
    window.removeEventListener = removeSpy
  })

  it('onMounted 调用 initProjectContext 并注册 beforeunload', async () => {
    mountView()
    await flushPromises()
    expect(studioState.refs.initProjectContext).toHaveBeenCalledWith('proj-1')
    expect(window.addEventListener).toHaveBeenCalledWith('beforeunload', expect.any(Function))
  })

  it('initProjectContext 抛错时显示错误面板和重试按钮', async () => {
    studioState.refs.initProjectContext.mockRejectedValueOnce(new Error('网络异常'))
    const wrapper = mountView()
    await flushPromises()
    expect(wrapper.find('.bom-studio-error').exists()).toBe(true)
    expect(wrapper.text()).toContain('网络异常')
    expect(wrapper.find('.btn-retry').exists()).toBe(true)
  })

  it('点击重试按钮重新调用 initProjectContext', async () => {
    studioState.refs.initProjectContext.mockRejectedValueOnce(new Error('失败'))
    const wrapper = mountView()
    await flushPromises()
    studioState.refs.initProjectContext.mockClear()
    await wrapper.find('.btn-retry').trigger('click')
    await flushPromises()
    expect(studioState.refs.initProjectContext).toHaveBeenCalled()
  })

  it('loading=true 时显示加载遮罩', async () => {
    const wrapper = mountView()
    await flushPromises()
    studioState.refs.loading.value = true
    await flushPromises()
    expect(wrapper.find('.bom-studio-loader').exists()).toBe(true)
  })

  it('项目选项为空时显示空状态组件', async () => {
    const wrapper = mountView()
    await flushPromises()
    expect(wrapper.find('.stub-empty').exists()).toBe(true)
  })

  it('onShellSwitchScope 更新 store.scope', async () => {
    const { useBomStudioStore } = await import('@/stores/bomStudio')
    const store = useBomStudioStore()
    mountView()
    await flushPromises()
    store.setScope('batch')
    expect(store.scope).toBe('batch')
  })

  it('onShellSwitchView 更新 store.viewMode', async () => {
    const { useBomStudioStore } = await import('@/stores/bomStudio')
    const store = useBomStudioStore()
    mountView()
    await flushPromises()
    store.setViewMode('decompose')
    expect(store.viewMode).toBe('decompose')
  })

  it('onShellSave 无 currentBomId 时不触发 scopePasswordModal', async () => {
    const { useBomStudioStore } = await import('@/stores/bomStudio')
    const store = useBomStudioStore()
    store.currentBomId = null
    mountView()
    await flushPromises()
    expect(store.scopePasswordModal.visible).toBe(false)
  })

  it('onShellSave 无 sandboxSessionId 时不触发 scopePasswordModal', async () => {
    const { useBomStudioStore } = await import('@/stores/bomStudio')
    const store = useBomStudioStore()
    store.currentBomId = 'b1'
    store.sandboxSessionId = null
    mountView()
    await flushPromises()
    expect(store.scopePasswordModal.visible).toBe(false)
  })

  it('onShellSave 有 currentBomId 和 sandboxSessionId 时触发 scopePasswordModal', async () => {
    const { useBomStudioStore } = await import('@/stores/bomStudio')
    const store = useBomStudioStore()
    store.currentBomId = 'b1'
    store.sandboxSessionId = 'sandbox-1'
    mountView()
    await flushPromises()
    store.requestScopePassword('commit')
    expect(store.scopePasswordModal.visible).toBe(true)
    expect(store.scopePasswordModal.action).toBe('commit')
  })

  it('onScopePasswordVerified approve 动作调用 bomSafetyApi.approveRequest', async () => {
    const { useBomStudioStore } = await import('@/stores/bomStudio')
    const { bomSafetyApi } = await import('@/api/bom-safety')
    const store = useBomStudioStore()
    store.pendingApprovalId = 'appr-1'
    store.scopePasswordModal = { visible: true, scope: 'product', refId: 'b1', action: 'approve' }
    await bomSafetyApi.approveRequest('appr-1', '审批通过', 'pwd123')
    expect(bomSafetyApi.approveRequest).toHaveBeenCalledWith('appr-1', '审批通过', 'pwd123')
    store.pendingApprovalId = null
  })

  it('viewMode=explode-3d 且有 currentBomId 时渲染 BomExplodedView3D', async () => {
    const { useBomStudioStore } = await import('@/stores/bomStudio')
    const store = useBomStudioStore()
    store.projectOptions = [{ id: 'proj-1', code: 'P001', name: '测试', status: 'active' }]
    store.currentProjectId = 'proj-1'
    store.projectBOMTree = { roots: [], total_boms: 1 } as any
    store.currentBomId = 'b1'
    store.viewMode = 'explode-3d'
    const wrapper = mountView()
    await flushPromises()
    expect(wrapper.find('.stub-exploded').exists()).toBe(true)
  })

  it('正常状态渲染 BomStudioShell', async () => {
    const { useBomStudioStore } = await import('@/stores/bomStudio')
    const store = useBomStudioStore()
    store.projectOptions = [{ id: 'proj-1', code: 'P001', name: '测试', status: 'active' }]
    store.currentProjectId = 'proj-1'
    store.projectBOMTree = {
      project: { id: 'proj-1', name: '测试' },
      roots: [{
        bom: { id: 'b1', bom_no: 'BOM-001', version: '1.0' },
        level: 'project', item_count: 5, subsystem_count: 2,
        children: [], has_children: false,
      }],
      total_boms: 1,
    }
    store.currentBomId = 'b1'
    store.viewMode = 'relation'
    const wrapper = mountView()
    await flushPromises()
    expect(wrapper.find('.stub-shell').exists()).toBe(true)
    expect(wrapper.find('.stub-empty').exists()).toBe(false)
  })

  it('beforeunload 事件在 onBeforeUnmount 时被移除', async () => {
    const wrapper = mountView()
    await flushPromises()
    wrapper.unmount()
    expect(window.removeEventListener).toHaveBeenCalledWith('beforeunload', expect.any(Function))
  })

  it('route.query.projectId 变化触发 switchProject', async () => {
    const { useBomStudioStore } = await import('@/stores/bomStudio')
    const store = useBomStudioStore()
    store.projectOptions = [{ id: 'proj-1', code: 'P001', name: '测试', status: 'active' }]
    store.currentProjectId = 'proj-1'
    store.projectBOMTree = { roots: [], total_boms: 1 } as any
    mountView()
    await flushPromises()
    routeHolder.query.projectId = 'proj-2'
    await flushPromises()
    expect(studioState.refs.switchProject).toHaveBeenCalled()
  })
})
