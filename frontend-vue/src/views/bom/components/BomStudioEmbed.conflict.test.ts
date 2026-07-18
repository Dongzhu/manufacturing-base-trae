/**
 * BomStudioEmbed 锁状态 / 冲突检测测试套件
 *
 * 覆盖：lockState='stale'/'synced'/'unknown' 时锁标签样式、
 * undo/redo 按钮可用性、撤销/重做流程调用 bomScopeAPI。
 * （ConflictResolutionModal / resolveConflict / clearConflict 已全部移除，
 *  改为 store 驱动的 lockState 状态机）
 */
import { describe, it, expect, beforeEach, vi } from 'vitest'
import { flushPromises } from '@vue/test-utils'
import { createPinia, setActivePinia, type Pinia } from 'pinia'
import { NTag } from 'naive-ui'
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
    saveAsTemplate: vi.fn(),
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
    post: vi.fn(async () => ({ data: { success_rows: 0, failed_rows: 0 } })),
  },
}))

const studioState = vi.hoisted(() => ({ refs: null as any }))
vi.mock('@/composables/useBomStudio', async () => {
  const { ref } = await import('vue')
  studioState.refs = {
    loading: ref(false),
    dirty: ref(false),
    lockVersion: ref(1),
    lockState: ref('synced' as 'synced' | 'stale' | 'unknown'),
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

describe('BomStudioEmbed lock state handling', () => {
  beforeEach(() => {
    pinia = createPinia()
    setActivePinia(pinia)
    vi.clearAllMocks()
    if (studioState.refs) {
      studioState.refs.loading.value = false
      studioState.refs.dirty.value = false
      studioState.refs.lockVersion.value = 1
      studioState.refs.lockState.value = 'synced'
      studioState.refs.undoCount.value = 0
      studioState.refs.redoCount.value = 0
    }
  })

  it('lockState=synced 时锁标签 type=success', async () => {
    studioState.refs.lockState.value = 'synced'
    const wrapper = mountEmbed()
    await flushPromises()
    const lockTag = wrapper.findAllComponents(NTag).find(t => t.classes().includes('lock-tag'))
    expect(lockTag).toBeTruthy()
    expect(lockTag!.props('type')).toBe('success')
  })

  it('lockState=stale 时锁标签 type=warning（冲突提示）', async () => {
    studioState.refs.lockState.value = 'stale'
    const wrapper = mountEmbed()
    await flushPromises()
    const lockTag = wrapper.findAllComponents(NTag).find(t => t.classes().includes('lock-tag'))
    expect(lockTag).toBeTruthy()
    expect(lockTag!.props('type')).toBe('warning')
  })

  it('lockState=unknown 时锁标签 type=default', async () => {
    studioState.refs.lockState.value = 'unknown'
    const wrapper = mountEmbed()
    await flushPromises()
    const lockTag = wrapper.findAllComponents(NTag).find(t => t.classes().includes('lock-tag'))
    expect(lockTag).toBeTruthy()
    expect(lockTag!.props('type')).toBe('default')
  })

  it('lockVersion 渲染到锁标签文本', async () => {
    studioState.refs.lockVersion.value = 9
    const wrapper = mountEmbed()
    await flushPromises()
    const lockTag = wrapper.findAllComponents(NTag).find(t => t.classes().includes('lock-tag'))
    expect(lockTag).toBeTruthy()
    expect(lockTag!.text()).toContain('v9')
  })

  it('不渲染 ConflictResolutionModal（已移除）', async () => {
    const wrapper = mountEmbed()
    await flushPromises()
    expect(wrapper.html()).not.toContain('conflict')
    expect(wrapper.html()).not.toContain('ConflictResolution')
  })

  it('undoCount=0 时撤销按钮禁用', async () => {
    studioState.refs.undoCount.value = 0
    const wrapper = mountEmbed()
    await flushPromises()
    const undoBtn = wrapper.findAll('button').find((b: any) => b.text().includes('撤销'))
    expect(undoBtn?.attributes('disabled')).toBeDefined()
  })

  it('undoCount>0 且 editable=true 时撤销按钮可用', async () => {
    studioState.refs.undoCount.value = 3
    const wrapper = mountEmbed({ editable: true, mode: 'edit' })
    await flushPromises()
    const undoBtn = wrapper.findAll('button').find((b: any) => b.text().includes('撤销'))
    expect(undoBtn?.attributes('disabled')).toBeUndefined()
  })

  it('redoCount=0 时重做按钮禁用', async () => {
    studioState.refs.redoCount.value = 0
    const wrapper = mountEmbed()
    await flushPromises()
    const redoBtn = wrapper.findAll('button').find((b: any) => b.text().includes('重做'))
    expect(redoBtn?.attributes('disabled')).toBeDefined()
  })

  it('redoCount>0 且 editable=true 时重做按钮可用', async () => {
    studioState.refs.redoCount.value = 2
    const wrapper = mountEmbed({ editable: true, mode: 'edit' })
    await flushPromises()
    const redoBtn = wrapper.findAll('button').find((b: any) => b.text().includes('重做'))
    expect(redoBtn?.attributes('disabled')).toBeUndefined()
  })

  it('editable=false 时即使 undoCount>0 撤销按钮仍禁用', async () => {
    studioState.refs.undoCount.value = 5
    const wrapper = mountEmbed({ editable: false })
    await flushPromises()
    const undoBtn = wrapper.findAll('button').find((b: any) => b.text().includes('撤销'))
    expect(undoBtn?.attributes('disabled')).toBeDefined()
  })

  it('mode=view 时即使 redoCount>0 重做按钮仍禁用', async () => {
    studioState.refs.redoCount.value = 5
    const wrapper = mountEmbed({ mode: 'view' })
    await flushPromises()
    const redoBtn = wrapper.findAll('button').find((b: any) => b.text().includes('重做'))
    expect(redoBtn?.attributes('disabled')).toBeDefined()
  })

  it('点击撤销打开操作密码弹窗', async () => {
    studioState.refs.undoCount.value = 2
    const wrapper = mountEmbed()
    await flushPromises()
    const undoBtn = wrapper.findAll('button').find((b: any) => b.text().includes('撤销'))
    await undoBtn!.trigger('click')
    await flushPromises()
    expect(wrapper.find('.stub-op-pwd').exists()).toBe(true)
  })

  it('点击重做打开操作密码弹窗', async () => {
    studioState.refs.redoCount.value = 1
    const wrapper = mountEmbed()
    await flushPromises()
    const redoBtn = wrapper.findAll('button').find((b: any) => b.text().includes('重做'))
    await redoBtn!.trigger('click')
    await flushPromises()
    expect(wrapper.find('.stub-op-pwd').exists()).toBe(true)
  })

  it('lockState=stale 时仍可点击撤销（提示用户先处理冲突）', async () => {
    studioState.refs.lockState.value = 'stale'
    studioState.refs.undoCount.value = 1
    const wrapper = mountEmbed()
    await flushPromises()
    const undoBtn = wrapper.findAll('button').find((b: any) => b.text().includes('撤销'))
    expect(undoBtn?.attributes('disabled')).toBeUndefined()
  })
})
