import { ref, computed, onBeforeUnmount, onMounted, watch } from 'vue'
import { useWorkContextStore } from '@/stores/workContext'
import { useBomStudioStore, type BomScope } from '@/stores/bomStudio'
import {
  listMaterialCategories,
  listRecentMaterials,
  listFavoriteMaterials,
  recordRecentMaterial,
  addFavoriteMaterial,
  removeFavoriteMaterial,
  searchMaterials,
  type Material,
  type MaterialCategoryStat,
} from '@/api/purchase'
import { bomScopeAPI } from '@/api/bom-scope'

export interface BomStudioOptions {
  studioBasePath?: string
  version?: 'v3' | 'v4'
  scope?: 'project' | 'batch' | 'product'
  mode?: 'edit' | 'view'
  onReady?: () => void
  onDirty?: (dirty: boolean) => void
  onSaved?: (bomId?: string) => void
  onError?: (msg: string) => void
  onNavigate?: (route: string) => void
  onConflict?: (payload: any) => void
  onLockChange?: (info: { bomId: string; lockVersion: number; state: 'synced' | 'stale' | 'unknown' }) => void
  onMaterialSelect?: (payload: { materialId: string; nodeIds: string[] }) => void
  onNodeSelect?: (payload: { nodeId: string; materialId?: string; compId?: string }) => void
  onItems?: (payload: { items: any[]; subsystems?: any[] }) => void
  onMetaChange?: (payload: {
    type: 'favorite' | 'recent'
    action: 'add' | 'remove'
    materialId: string
  }) => void
  onSubsystemCreated?: (payload: {
    bomId: string
    subsystem: { code: string; name: string; sort_order?: number; remark?: string }
  }) => void
  onNodeUpdated?: (payload: { nodeId: string; prop: string; val: any }) => void
}

export function useBomStudio(options: BomStudioOptions = {}) {
  const workCtx = useWorkContextStore()
  const bomStore = useBomStudioStore()

  const loading = computed({
    get: () => bomStore.loading || bomStore.projectBOMTreeLoading,
    set: (v: boolean) => { bomStore.loading = v },
  })
  const dirty = computed({
    get: () => bomStore.dirty,
    set: (v: boolean) => {
      bomStore.dirty = v
      options.onDirty?.(v)
    },
  })
  const currentScope = computed({
    get: () => bomStore.scope,
    set: (s: BomScope) => bomStore.setScope(s),
  })
  const currentProjectId = computed({
    get: () => bomStore.currentProjectId,
    set: (id: string | null) => { if (id) void switchProject(id) },
  })

  const lockVersion = computed(() => bomStore.lockVersion)
  const lockState = computed(() => bomStore.lockState)
  const undoCount = ref(0)
  const redoCount = ref(0)
  const conflictPayload = ref<any>(null)

  const recentMaterials = ref<Material[]>([])
  const favoriteMaterials = ref<Material[]>([])
  const materialCategories = ref<MaterialCategoryStat[]>([])
  const metaLoading = ref(false)
  const metaError = ref<string | null>(null)

  async function switchScope(s: BomScope) {
    await bomStore.switchScope(s)
  }

  function notifyMaterialSelect(materialId: string, nodeIds: string[] = []) {
    options.onMaterialSelect?.({ materialId, nodeIds })
  }

  function notifyNodeSelect(nodeId: string, node: any) {
    options.onNodeSelect?.({
      nodeId,
      materialId: node?.materialId || node?.material_id,
      compId: node?.compId,
    })
  }

  async function loadCategories() {
    try {
      const r: any = await listMaterialCategories()
      const items = Array.isArray(r) ? r : (r?.items || [])
      materialCategories.value = items
      return materialCategories.value
    } catch (e: any) {
      metaError.value = e?.message || '分类加载失败'
      console.warn('[BOM Studio] loadCategories failed:', metaError.value)
      return []
    }
  }

  async function loadRecents(limit = 20) {
    try {
      const r: any = await listRecentMaterials(limit)
      const items = Array.isArray(r) ? r : (r?.items || [])
      recentMaterials.value = items
      return recentMaterials.value
    } catch (e: any) {
      metaError.value = e?.message || '最近使用加载失败'
      console.warn('[BOM Studio] loadRecents failed:', metaError.value)
      return []
    }
  }

  async function loadFavorites() {
    try {
      const r: any = await listFavoriteMaterials()
      const items = Array.isArray(r) ? r : (r?.items || [])
      favoriteMaterials.value = items
      return favoriteMaterials.value
    } catch (e: any) {
      metaError.value = e?.message || '收藏加载失败'
      console.warn('[BOM Studio] loadFavorites failed:', metaError.value)
      return []
    }
  }

  async function loadAllMeta() {
    metaLoading.value = true
    metaError.value = null
    try {
      const [cats, recents, favs] = await Promise.all([
        loadCategories(),
        loadRecents(20),
        loadFavorites(),
      ])
      return { categories: cats, recents, favorites: favs }
    } finally {
      metaLoading.value = false
    }
  }

  async function addRecent(materialId: string) {
    try {
      await recordRecentMaterial(materialId)
      await loadRecents(20)
      options.onMetaChange?.({ type: 'recent', action: 'add', materialId })
    } catch (e: any) {
      console.warn('[BOM Studio] addRecent failed:', e?.message)
    }
  }

  async function toggleFavorite(materialId: string) {
    const isFav = favoriteMaterials.value.some(m => m.id === materialId)
    try {
      if (isFav) {
        await removeFavoriteMaterial(materialId)
        options.onMetaChange?.({ type: 'favorite', action: 'remove', materialId })
      } else {
        await addFavoriteMaterial(materialId)
        options.onMetaChange?.({ type: 'favorite', action: 'add', materialId })
      }
      await loadFavorites()
    } catch (e: any) {
      metaError.value = e?.message || '收藏操作失败'
      console.warn('[BOM Studio] toggleFavorite failed:', metaError.value)
    }
  }

  async function searchMaterialList(params: { search?: string; category?: string; page?: number; page_size?: number }) {
    const r = await searchMaterials({ page: 1, page_size: 50, ...params })
    return r
  }

  async function switchProject(projectId: string) {
    await bomStore.switchProject(projectId)
  }

  async function refreshProjectTree() {
    await bomStore.refreshProjectTree()
  }

  async function decomposeProjectToBatch(payload: {
    project_bom_id: string
    batch_id: string
    bom_no: string
    version: string
    remark?: string
  }, operationPassword?: string) {
    const createRes: any = await bomScopeAPI.createBatchBOM(payload.batch_id, {
      parent_bom_id: payload.project_bom_id,
      bom_no: payload.bom_no,
      version: payload.version,
      remark: payload.remark,
    }, operationPassword)
    const newBOM = createRes
    await refreshProjectTree()
    const newBomId = newBOM?.id || newBOM?.bom_id
    if (newBomId) {
      bomStore.selectBOM(newBomId, 'batch')
    }
    return newBOM
  }

  async function decomposeBatchToProduct(payload: {
    batch_bom_id: string
    product_id: string
    bom_no: string
    version: string
    remark?: string
  }, operationPassword?: string) {
    const createRes: any = await bomScopeAPI.createProductBOM(payload.product_id, {
      parent_bom_id: payload.batch_bom_id,
      bom_no: payload.bom_no,
      version: payload.version,
      remark: payload.remark,
    }, operationPassword)
    const newBOM = createRes
    await refreshProjectTree()
    const newBomId = newBOM?.id || newBOM?.bom_id
    if (newBomId) {
      bomStore.selectBOM(newBomId, 'product')
    }
    return newBOM
  }

  let isInitialized = false
  let isSyncingContext = false

  async function initProjectContext(forceProjectId?: string) {
    isSyncingContext = true
    try {
      let projectId = forceProjectId
      if (!projectId) {
        try {
          projectId = localStorage.getItem('bom_studio_last_project_id') || undefined
        } catch { /* ignore */ }
      }
      await bomStore.loadProjectOptions()

      const validProjectIds = new Set(bomStore.projectOptions.map(p => p.id))

      if (projectId && !validProjectIds.has(projectId)) {
        console.warn('[BOM Studio] Project ID not found in options, falling back to first project:', projectId)
        projectId = undefined
        try { localStorage.removeItem('bom_studio_last_project_id') } catch { /* ignore */ }
      }

      if (!projectId && workCtx.project_id && validProjectIds.has(workCtx.project_id)) {
        projectId = workCtx.project_id
      }

      if (projectId) {
        await bomStore.switchProject(projectId)
      } else if (bomStore.projectOptions.length > 0) {
        await bomStore.switchProject(bomStore.projectOptions[0].id)
      }

      if (bomStore.currentProjectId && bomStore.currentProjectId !== workCtx.project_id) {
        const proj = bomStore.projectOptions.find(p => p.id === bomStore.currentProjectId)
        if (proj) {
          workCtx.enterProject({
            id: proj.id,
            code: proj.code,
            name: proj.name,
            flow_line_id: 'standard',
            current_stage: 'procurement',
            root_correlation_id: '',
          })
        }
      }
    } finally {
      isSyncingContext = false
      isInitialized = true
    }
  }

  const stopWatchWorkCtx = watch(() => workCtx.project_id, (newProjectId) => {
    if (!isInitialized || isSyncingContext) return
    if (!newProjectId) return
    if (newProjectId === bomStore.currentProjectId) return
    const validProjectIds = new Set(bomStore.projectOptions.map(p => p.id))
    if (!validProjectIds.has(newProjectId)) return
    isSyncingContext = true
    bomStore.switchProject(newProjectId).finally(() => {
      isSyncingContext = false
    })
  })

  const stopWatchBomStore = watch(() => bomStore.currentProjectId, (newProjectId) => {
    if (!isInitialized || isSyncingContext) return
    if (!newProjectId) return
    if (newProjectId === workCtx.project_id) return
    const proj = bomStore.projectOptions.find(p => p.id === newProjectId)
    if (proj) {
      isSyncingContext = true
      workCtx.enterProject({
        id: proj.id,
        code: proj.code,
        name: proj.name,
        flow_line_id: 'standard',
        current_stage: 'procurement',
        root_correlation_id: '',
      })
      isSyncingContext = false
    }
  })

  onMounted(() => {
    loadAllMeta().catch(() => { /* 静默失败：物料元数据不阻塞主功能 */ })
  })

  onBeforeUnmount(() => {
    stopWatchWorkCtx()
    stopWatchBomStore()
  })

  return {
    loading,
    dirty,
    currentScope,
    currentProjectId,
    lockVersion,
    lockState,
    undoCount,
    redoCount,
    conflictPayload,
    recentMaterials,
    favoriteMaterials,
    materialCategories,
    metaLoading,
    metaError,
    switchScope,
    notifyMaterialSelect,
    notifyNodeSelect,
    loadCategories,
    loadRecents,
    loadFavorites,
    loadAllMeta,
    addRecent,
    toggleFavorite,
    searchMaterialList,
    switchProject,
    refreshProjectTree,
    decomposeProjectToBatch,
    decomposeBatchToProduct,
    initProjectContext,
    bomStore,
  }
}
