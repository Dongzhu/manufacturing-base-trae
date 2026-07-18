import { ref, computed, watch, onUnmounted } from 'vue'
import { useBomStudioStore, type ProjectBOMTree, type BOMItemTreeNode, type ProjectBOMNode } from '@/stores/bomStudio'
import { bomScopeAPI } from '@/api/bom-scope'

export interface UseBomDataOptions {
  autoRefresh?: boolean
  cacheEnabled?: boolean
}

export interface BomDataState<T = any> {
  data: T | null
  loading: boolean
  error: string | null
  lastUpdated: number | null
}

export function useBomData(options: UseBomDataOptions = {}) {
  const store = useBomStudioStore()
  const { autoRefresh = true, cacheEnabled = true } = options

  const projectTreeState = ref<BomDataState<ProjectBOMTree>>({
    data: null,
    loading: false,
    error: null,
    lastUpdated: null,
  })

  const itemTreeState = ref<BomDataState<BOMItemTreeNode>>({
    data: null,
    loading: false,
    error: null,
    lastUpdated: null,
  })

  const processRouteState = ref<BomDataState>({
    data: null,
    loading: false,
    error: null,
    lastUpdated: null,
  })

  const relationGraphState = ref<BomDataState>({
    data: null,
    loading: false,
    error: null,
    lastUpdated: null,
  })

  const currentProjectId = computed(() => store.currentProjectId)
  const currentBomId = computed(() => store.currentBomId)
  const currentScope = computed(() => store.scope)
  const projectBOMTree = computed(() => store.projectBOMTree)
  const bomItemTree = computed(() => store.bomItemTree)
  const isAnyLoading = computed(() => store.isAnyLoading)

  const batches = computed(() => {
    if (!projectBOMTree.value?.roots?.length) return []
    return projectBOMTree.value.roots.flatMap(r => r.children || [])
  })

  const products = computed(() => {
    if (!projectBOMTree.value?.roots?.length) return []
    const items: ProjectBOMNode[] = []
    for (const root of projectBOMTree.value.roots) {
      for (const batch of root.children || []) {
        items.push(...(batch.children || []))
      }
    }
    return items
  })

  const currentBatch = computed(() => {
    if (!currentBomId.value || currentScope.value === 'project') return null
    for (const root of projectBOMTree.value?.roots || []) {
      const found = (root.children || []).find(b => b.bom.id === currentBomId.value)
      if (found) return found
      for (const batch of root.children || []) {
        const foundInBatch = (batch.children || []).find(p => p.bom.id === currentBomId.value)
        if (foundInBatch) return batch
      }
    }
    return null
  })

  const currentProduct = computed(() => {
    if (!currentBomId.value || currentScope.value !== 'product') return null
    for (const root of projectBOMTree.value?.roots || []) {
      for (const batch of root.children || []) {
        const found = (batch.children || []).find(p => p.bom.id === currentBomId.value)
        if (found) return found
      }
    }
    return null
  })

  async function fetchProjectBOMTree(projectId: string, forceRefresh = false): Promise<ProjectBOMTree | null> {
    projectTreeState.value.loading = true
    projectTreeState.value.error = null

    try {
      if (!forceRefresh && cacheEnabled) {
        const cached = store.getCachedProjectBOMTree(projectId)
        if (cached) {
          projectTreeState.value.data = cached
          projectTreeState.value.lastUpdated = Date.now()
          projectTreeState.value.loading = false
          return cached
        }
      }

      const r: any = await bomScopeAPI.getProjectBOMsTree(projectId)
      const data: ProjectBOMTree = r

      if (!data?.roots?.length || data.total_boms === 0) {
        projectTreeState.value.error = '该项目暂无 BOM 数据'
        projectTreeState.value.data = null
        projectTreeState.value.loading = false
        return null
      }

      if (cacheEnabled) {
        store.cacheProjectBOMTree(projectId, data)
      }

      projectTreeState.value.data = data
      projectTreeState.value.lastUpdated = Date.now()
      return data

    } catch (e: any) {
      projectTreeState.value.error = e?.message || '加载项目 BOM 树失败'
      console.error('[useBomData] fetchProjectBOMTree failed:', e)
      return null
    } finally {
      projectTreeState.value.loading = false
    }
  }

  async function fetchBOMItemTree(bomId: string, forceRefresh = false): Promise<BOMItemTreeNode | null> {
    itemTreeState.value.loading = true
    itemTreeState.value.error = null

    try {
      if (!forceRefresh && cacheEnabled) {
        const cached = store.getCachedBOMItemTree(bomId)
        if (cached) {
          itemTreeState.value.data = cached
          itemTreeState.value.lastUpdated = Date.now()
          itemTreeState.value.loading = false
          return cached
        }
      }

      const r: any = await bomScopeAPI.getBOMItemTree(bomId)
      const data: BOMItemTreeNode = r || null

      if (!data) {
        itemTreeState.value.error = '未获取到物料项数据'
        itemTreeState.value.data = null
        itemTreeState.value.loading = false
        return null
      }

      if (cacheEnabled) {
        store.cacheBOMItemTree(bomId, data)
      }

      itemTreeState.value.data = data
      itemTreeState.value.lastUpdated = Date.now()
      return data

    } catch (e: any) {
      itemTreeState.value.error = e?.message || '加载物料项树失败'
      console.error('[useBomData] fetchBOMItemTree failed:', e)
      return null
    } finally {
      itemTreeState.value.loading = false
    }
  }

  async function fetchProcessRoute(bomId: string): Promise<any | null> {
    processRouteState.value.loading = true
    processRouteState.value.error = null

    try {
      const r: any = await bomScopeAPI.getProcessRoute(bomId)
      const data = r || null

      if (!data) {
        processRouteState.value.error = '未获取到工艺路线数据'
        processRouteState.value.data = null
        processRouteState.value.loading = false
        return null
      }

      processRouteState.value.data = data
      processRouteState.value.lastUpdated = Date.now()
      return data

    } catch (e: any) {
      processRouteState.value.error = e?.message || '加载工艺路线失败'
      console.error('[useBomData] fetchProcessRoute failed:', e)
      return null
    } finally {
      processRouteState.value.loading = false
    }
  }

  async function fetchRelationGraph(bomId: string): Promise<any | null> {
    relationGraphState.value.loading = true
    relationGraphState.value.error = null

    try {
      const r: any = await bomScopeAPI.getRelationGraph(bomId)
      const data = r || null

      if (!data) {
        relationGraphState.value.error = '未获取到关系图数据'
        relationGraphState.value.data = null
        relationGraphState.value.loading = false
        return null
      }

      relationGraphState.value.data = data
      relationGraphState.value.lastUpdated = Date.now()
      return data

    } catch (e: any) {
      relationGraphState.value.error = e?.message || '加载关系图失败'
      console.error('[useBomData] fetchRelationGraph failed:', e)
      return null
    } finally {
      relationGraphState.value.loading = false
    }
  }

  async function switchProject(projectId: string) {
    await store.switchProject(projectId)
    if (store.projectBOMTree) {
      projectTreeState.value.data = store.projectBOMTree
      projectTreeState.value.lastUpdated = Date.now()
    }
    itemTreeState.value.data = null
    itemTreeState.value.lastUpdated = null
    processRouteState.value.data = null
    processRouteState.value.lastUpdated = null
    relationGraphState.value.data = null
    relationGraphState.value.lastUpdated = null
  }

  async function switchBatch(batchId: string) {
    const node = batches.value.find(b => b.bom.id === batchId)
    if (node) {
      await store.selectBOM(batchId, 'batch')
      if (store.bomItemTree) {
        itemTreeState.value.data = store.bomItemTree
        itemTreeState.value.lastUpdated = Date.now()
      }
      processRouteState.value.data = null
      processRouteState.value.lastUpdated = null
      relationGraphState.value.data = null
      relationGraphState.value.lastUpdated = null
    }
  }

  async function switchProduct(productId: string) {
    const node = products.value.find(p => p.bom.id === productId)
    if (node) {
      await store.selectBOM(productId, 'product')
      if (store.bomItemTree) {
        itemTreeState.value.data = store.bomItemTree
        itemTreeState.value.lastUpdated = Date.now()
      }
      processRouteState.value.data = null
      processRouteState.value.lastUpdated = null
      relationGraphState.value.data = null
      relationGraphState.value.lastUpdated = null
    }
  }

  async function refreshAll() {
    if (!currentProjectId.value) return

    await store.refreshProjectTree()

    if (store.projectBOMTree) {
      projectTreeState.value.data = store.projectBOMTree
      projectTreeState.value.lastUpdated = Date.now()
    }

    if (currentBomId.value) {
      await store.reloadCurrentBOMItemTree()
      if (store.bomItemTree) {
        itemTreeState.value.data = store.bomItemTree
        itemTreeState.value.lastUpdated = Date.now()
      }
    }
  }

  async function refreshBOMItemTree() {
    if (currentBomId.value) {
      await store.reloadCurrentBOMItemTree()
      if (store.bomItemTree) {
        itemTreeState.value.data = store.bomItemTree
        itemTreeState.value.lastUpdated = Date.now()
      }
    }
  }

  function clearCache() {
    store.clearCache()
    projectTreeState.value.data = null
    itemTreeState.value.data = null
    processRouteState.value.data = null
    relationGraphState.value.data = null
  }

  function getProjectBOMTree(): ProjectBOMTree | null {
    return store.projectBOMTree || projectTreeState.value.data
  }

  function getBOMItemTree(): BOMItemTreeNode | null {
    return store.bomItemTree || itemTreeState.value.data
  }

  function getNodeById(nodeId: string): ProjectBOMNode | null {
    const tree = getProjectBOMTree()
    if (!tree?.roots?.length) return null
    return findNodeInTree(tree.roots, nodeId)
  }

  function getBatchesForProject(projectId: string): ProjectBOMNode[] {
    const tree = getProjectBOMTree()
    if (!tree?.roots?.length) return []
    const root = tree.roots.find(r => r.bom.id === projectId)
    return root?.children || []
  }

  function getProductsForBatch(batchId: string): ProjectBOMNode[] {
    const tree = getProjectBOMTree()
    if (!tree?.roots?.length) return []
    for (const root of tree.roots) {
      const batch = (root.children || []).find(b => b.bom.id === batchId)
      if (batch) return batch.children || []
    }
    return []
  }

  let watcher1: any, watcher2: any

  if (autoRefresh) {
    watcher1 = watch(currentProjectId, async (newId) => {
      if (newId) {
        await fetchProjectBOMTree(newId)
      }
    })

    watcher2 = watch(currentBomId, async (newId) => {
      if (newId) {
        await Promise.all([
          fetchBOMItemTree(newId),
          fetchProcessRoute(newId),
          fetchRelationGraph(newId),
        ])
      } else {
        itemTreeState.value.data = null
        processRouteState.value.data = null
        relationGraphState.value.data = null
      }
    })
  }

  onUnmounted(() => {
    if (watcher1) watcher1()
    if (watcher2) watcher2()
  })

  return {
    currentProjectId,
    currentBomId,
    currentScope,
    projectBOMTree,
    bomItemTree,
    batches,
    products,
    currentBatch,
    currentProduct,
    projectTreeState,
    itemTreeState,
    processRouteState,
    relationGraphState,
    isAnyLoading,
    fetchProjectBOMTree,
    fetchBOMItemTree,
    fetchProcessRoute,
    fetchRelationGraph,
    switchProject,
    switchBatch,
    switchProduct,
    refreshAll,
    refreshBOMItemTree,
    clearCache,
    getProjectBOMTree,
    getBOMItemTree,
    getNodeById,
    getBatchesForProject,
    getProductsForBatch,
    store,
  }
}

function findNodeInTree(nodes: ProjectBOMNode[], bomId: string): ProjectBOMNode | null {
  for (const n of nodes) {
    if (n.bom.id === bomId) return n
    if (n.children?.length) {
      const found = findNodeInTree(n.children, bomId)
      if (found) return found
    }
  }
  return null
}