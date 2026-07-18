/**
 * useBomStudio.ts 测试套件
 *
 * 覆盖：项目 BOM 树管理、作用域切换、拆解操作、上下文初始化
 * （iframe/postMessage 代码已移除，测试改为纯 composable 调用）
 */
import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { nextTick } from 'vue'
import { createPinia, setActivePinia } from 'pinia'
import { useBomStudio } from '@/composables/useBomStudio'

// mock @/api/bom-scope
vi.mock('@/api/bom-scope', () => ({
  bomScopeAPI: {
    listProjectOptions: vi.fn(),
    getProjectBOMsTree: vi.fn(),
    createBatchBOM: vi.fn(),
    createProductBOM: vi.fn(),
  },
}))

// mock @/api/purchase（物料分类/最近/收藏）
vi.mock('@/api/purchase', () => ({
  listMaterialCategories: vi.fn().mockResolvedValue({ data: { items: [] } }),
  listRecentMaterials: vi.fn().mockResolvedValue({ data: { items: [] } }),
  listFavoriteMaterials: vi.fn().mockResolvedValue({ data: { items: [] } }),
  recordRecentMaterial: vi.fn(),
  addFavoriteMaterial: vi.fn(),
  removeFavoriteMaterial: vi.fn(),
  searchMaterials: vi.fn().mockResolvedValue({ data: { items: [] } }),
}))

// mock @/stores/auth
vi.mock('@/stores/auth', () => ({
  useAuthStore: () => ({ token: 'test-token', user: { id: 'u1' } }),
}))

// mock @/stores/workContext
vi.mock('@/stores/workContext', () => ({
  useWorkContextStore: () => ({ project_id: null, batch_id: null, correlation_id: null }),
}))

const { bomScopeAPI } = await import('@/api/bom-scope')

function setupScopeMocks() {
  ;(bomScopeAPI.listProjectOptions as any).mockResolvedValue({
    data: { items: [{ id: 'proj-1', code: 'P001', name: '测试项目', status: 'active' }] },
  })
  ;(bomScopeAPI.getProjectBOMsTree as any).mockResolvedValue({
    data: {
      project: { id: 'proj-1', name: '测试项目' },
      total_boms: 1,
      roots: [{
        bom: { id: 'b1', bom_no: 'BOM-001', version: '1.0', status: 'draft' },
        level: 'project',
        item_count: 5,
        subsystem_count: 2,
        children: [],
        has_children: false,
      }],
    },
  })
  ;(bomScopeAPI.createBatchBOM as any).mockResolvedValue({ data: { id: 'b2', bom_no: 'BOM-001-B01' } })
  ;(bomScopeAPI.createProductBOM as any).mockResolvedValue({ data: { id: 'b3', bom_no: 'BOM-001-P01' } })
}

describe('useBomStudio', () => {
  beforeEach(() => {
    setActivePinia(createPinia())
    vi.clearAllMocks()
    setupScopeMocks()
    localStorage.clear()
  })
  afterEach(() => {
    localStorage.clear()
  })

  it('初始状态：loading=false, dirty=false, currentProjectId=null', () => {
    const s = useBomStudio()
    expect(s.loading.value).toBe(false)
    expect(s.dirty.value).toBe(false)
    expect(s.currentProjectId.value).toBeNull()
  })

  it('初始 projectBOMTree 为 null 且 currentProjectId 为 null', () => {
    const s = useBomStudio()
    expect(s.bomStore.projectBOMTree).toBeNull()
    expect(s.currentProjectId.value).toBeNull()
  })

  it('应暴露 projectBOMTree 加载状态', () => {
    const s = useBomStudio()
    expect(s.bomStore.projectBOMTreeLoading).toBe(false)
    expect(s.bomStore.projectBOMTreeError).toBeNull()
  })

  it('应暴露 projectOptions 列表（默认空数组）', () => {
    const s = useBomStudio()
    expect(Array.isArray(s.bomStore.projectOptions)).toBe(true)
    expect(s.bomStore.projectOptions.length).toBe(0)
  })

  it('应暴露 loadProjectOptions / switchProject / refreshProjectTree 方法', () => {
    const s = useBomStudio()
    expect(typeof s.bomStore.loadProjectOptions).toBe('function')
    expect(typeof s.switchProject).toBe('function')
    expect(typeof s.refreshProjectTree).toBe('function')
  })

  it('应暴露 decomposeProjectToBatch / decomposeBatchToProduct 拆解方法', () => {
    const s = useBomStudio()
    expect(typeof s.decomposeProjectToBatch).toBe('function')
    expect(typeof s.decomposeBatchToProduct).toBe('function')
  })

  it('应暴露 initProjectContext 初始化方法', () => {
    const s = useBomStudio()
    expect(typeof s.initProjectContext).toBe('function')
  })

  it('loadProjectOptions 调用 API 并填充 projectOptions', async () => {
    const s = useBomStudio()
    await s.bomStore.loadProjectOptions()
    expect(bomScopeAPI.listProjectOptions).toHaveBeenCalled()
    expect(s.bomStore.projectOptions.length).toBe(1)
    expect(s.bomStore.projectOptions[0].id).toBe('proj-1')
  })

  it('switchProject 调用 getProjectBOMsTree 并填充 projectBOMTree', async () => {
    const s = useBomStudio()
    await s.switchProject('proj-1')
    expect(bomScopeAPI.getProjectBOMsTree).toHaveBeenCalledWith('proj-1')
    expect(s.bomStore.projectBOMTree).toBeTruthy()
    expect(s.bomStore.projectBOMTree!.total_boms).toBe(1)
    expect(s.currentProjectId.value).toBe('proj-1')
  })

  it('switchProject 持久化 projectId 到 localStorage', async () => {
    const s = useBomStudio()
    await s.switchProject('proj-1')
    expect(localStorage.getItem('bom_studio_last_project_id')).toBe('proj-1')
  })

  it('switchScope 同步 store 的 scope', () => {
    const s = useBomStudio()
    s.switchScope('batch')
    expect(s.currentScope.value).toBe('batch')
  })

  it('switchScope 相同值不重复设置', () => {
    const s = useBomStudio()
    s.switchScope('product') // 默认就是 product
    expect(s.currentScope.value).toBe('product')
  })

  it('refreshProjectTree 重新加载当前项目树', async () => {
    const s = useBomStudio()
    await s.switchProject('proj-1')
    ;(bomScopeAPI.getProjectBOMsTree as any).mockClear()
    await s.refreshProjectTree()
    expect(bomScopeAPI.getProjectBOMsTree).toHaveBeenCalledWith('proj-1')
  })

  it('decomposeProjectToBatch 调用 createBatchBOM 并刷新树', async () => {
    const s = useBomStudio()
    await s.switchProject('proj-1')
    const newBOM = await s.decomposeProjectToBatch({
      project_bom_id: 'b1',
      batch_id: 'batch-1',
      bom_no: 'BOM-001-B01',
      version: '1.0',
    }, 'op-pwd')
    expect(bomScopeAPI.createBatchBOM).toHaveBeenCalledWith('batch-1', expect.objectContaining({
      parent_bom_id: 'b1',
      bom_no: 'BOM-001-B01',
    }), 'op-pwd')
    expect(newBOM).toBeTruthy()
  })

  it('decomposeBatchToProduct 调用 createProductBOM 并刷新树', async () => {
    const s = useBomStudio()
    await s.switchProject('proj-1')
    const newBOM = await s.decomposeBatchToProduct({
      batch_bom_id: 'b2',
      product_id: 'prod-1',
      bom_no: 'BOM-001-P01',
      version: '1.0',
    }, 'op-pwd')
    expect(bomScopeAPI.createProductBOM).toHaveBeenCalledWith('prod-1', expect.objectContaining({
      parent_bom_id: 'b2',
      bom_no: 'BOM-001-P01',
    }), 'op-pwd')
    expect(newBOM).toBeTruthy()
  })

  it('initProjectContext 从 localStorage 恢复上次项目', async () => {
    localStorage.setItem('bom_studio_last_project_id', 'proj-1')
    const s = useBomStudio()
    await s.initProjectContext()
    expect(s.currentProjectId.value).toBe('proj-1')
    expect(s.bomStore.projectBOMTree).toBeTruthy()
  })

  it('initProjectContext 使用 forceProjectId 覆盖 localStorage', async () => {
    localStorage.setItem('bom_studio_last_project_id', 'proj-old')
    const s = useBomStudio()
    await s.initProjectContext('proj-1')
    expect(s.currentProjectId.value).toBe('proj-1')
  })

  it('应暴露 lockVersion / lockState / undoCount / redoCount 状态', () => {
    const s = useBomStudio()
    expect(s.lockVersion.value).toBe(0)
    expect(s.lockState.value).toBe('unknown')
    expect(s.undoCount.value).toBe(0)
    expect(s.redoCount.value).toBe(0)
  })

  it('应暴露物料相关状态和方法', () => {
    const s = useBomStudio()
    expect(Array.isArray(s.recentMaterials.value)).toBe(true)
    expect(Array.isArray(s.favoriteMaterials.value)).toBe(true)
    expect(Array.isArray(s.materialCategories.value)).toBe(true)
    expect(typeof s.loadAllMeta).toBe('function')
    expect(typeof s.addRecent).toBe('function')
    expect(typeof s.toggleFavorite).toBe('function')
    expect(typeof s.searchMaterialList).toBe('function')
  })
})
