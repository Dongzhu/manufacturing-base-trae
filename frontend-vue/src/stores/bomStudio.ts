import { defineStore, acceptHMRUpdate } from 'pinia'
import { bomScopeAPI } from '@/api/bom-scope'
import { bomSafetyApi } from '@/api/bom-safety'

export type BomScope = 'project' | 'batch' | 'product'
export type BomViewMode = 'tree' | 'canvas2d' | 'relation' | 'decompose' | 'view3d' | 'explode-3d' | 'model-editor' | 'process' | 'diff'

export interface ProjectOption {
  id: string
  code: string
  name: string
  status: string
}

export interface BOMProduct {
  id: string
  code: string
  name: string
  spec?: string
  unit?: string
  category?: string
}

export interface BOMProject {
  id: string
  code: string
  name: string
  status?: string
  customer_name?: string
  remark?: string
}

export interface BOMBatch {
  id: string
  lot_no: string
  project_id?: string
  quantity?: number
  unit?: string
  lifecycle?: string
  current_stage?: string
  remark?: string
}

export interface BOMInfo {
  id: string
  bom_no: string
  version: string
  status?: string
  is_active?: boolean
  product_id?: string
  project_id?: string
  batch_id?: string
  parent_bom_id?: string
  bom_type?: string
  bom_scope?: string
  remark?: string
  created_at?: string
  updated_at?: string
  product?: BOMProduct
  project?: BOMProject
  batch?: BOMBatch
}

export interface ProjectBOMNode {
  bom: BOMInfo
  level: BomScope
  item_count: number
  subsystem_count: number
  children?: ProjectBOMNode[]
  has_children: boolean
  parent_bom_id?: string
}

export interface ProjectBOMTree {
  project?: { id: string; name?: string; code?: string }
  roots: ProjectBOMNode[]
  total_boms: number
  generated_at?: string
}

export interface BOMItemTreeNode {
  id: string
  node_type: 'root' | 'subsystem' | 'item' | 'part'
  level: number
  level_label: string
  code: string
  name: string
  spec?: string
  quantity: number
  unit: string
  material_type?: string
  make_or_buy?: string
  is_key_part: boolean
  is_critical: boolean
  is_virtual: boolean
  is_auxiliary: boolean
  position_no?: string
  sort_order: number
  process_stage?: string
  sub_process?: string
  workstation?: string
  scrap_rate: number
  lead_time_days: number
  remark?: string
  children?: BOMItemTreeNode[]
  has_children: boolean
  item_count: number
}

export interface BreadcrumbItem {
  id: string
  label: string
  level: BomScope
}

export type SandboxStatus = 'idle' | 'editing' | 'committing' | 'discarded' | 'committed'
export type ScopePasswordAction = '' | 'commit' | 'rollback' | 'approve' | 'set_password' | 'property_save'

export interface ScopePasswordModalState {
  visible: boolean
  scope: string
  refId: string
  action: ScopePasswordAction
}

export type DataChangeType = 'project-switch' | 'batch-switch' | 'product-switch' | 'bom-select' | 'item-tree-update' | 'tree-refresh' | 'scope-change' | 'view-change' | 'data-refresh' | 'search-complete' | 'undo-redo' | 'bom-update' | '3d-state-change'

export interface NodeTransform3D {
  nodeId: string
  position: [number, number, number]
  rotation: [number, number, number]
  scale: [number, number, number]
}

export interface Scene3DState {
  cameraPosition?: [number, number, number]
  cameraTarget?: [number, number, number]
  explodeFactor?: number
  selectedItemId?: string | null
  nodeTransforms?: NodeTransform3D[]
  viewMode?: 'assembly' | 'explode'
  labelsVisible?: boolean
  gridVisible?: boolean
  vrEnabled?: boolean
}

export const DataChangeTypes: DataChangeType[] = ['project-switch', 'batch-switch', 'product-switch', 'bom-select', 'item-tree-update', 'tree-refresh', 'scope-change', 'view-change', 'data-refresh', 'search-complete', 'undo-redo', 'bom-update', '3d-state-change']

export interface DataChangeEvent {
  type: DataChangeType
  payload: Record<string, any>
  timestamp: number
  source?: string
}

type DataChangeListener = (event: DataChangeEvent) => void

interface ListenerEntry {
  callback: DataChangeListener
  types: DataChangeType[]
}

export interface SearchResultItem {
  id: string
  code: string
  name: string
  level: number
  path: string[]
  score: number
}

export interface HistoryEntry {
  id: string
  timestamp: number
  action: string
  bomItemTree: BOMItemTreeNode | null
  selectedItemId: string | null
  expandedItemKeys: string[]
}

interface DataCache<T> {
  data: T
  timestamp: number
  expiresAt: number
  accessCount: number
}

interface BomStudioState {
  scope: BomScope
  currentProjectId: string | null
  currentRootBomId: string | null
  currentBatchBomId: string | null
  currentProductBomId: string | null
  currentBomId: string | null
  projectOptions: ProjectOption[]
  projectBOMTree: ProjectBOMTree | null
  projectBOMTreeLoading: boolean
  projectBOMTreeError: string | null
  bomItemTree: BOMItemTreeNode | null
  bomItemTreeLoading: boolean
  bomItemTreeError: string | null
  expandedItemKeys: Set<string>
  selectedItemId: string | null
  selectedNodeId: string | null
  crossViewSelectedItemId: string | null
  crossViewSelectedNodeId: string | null
  scene3DState: Map<string, Scene3DState>
  dirty: boolean
  loading: boolean
  viewMode: BomViewMode
  lockVersion: number
  lockState: 'synced' | 'stale' | 'unknown'
  breadcrumb: BreadcrumbItem[]
  sandboxSessionId: string | null
  sandboxStatus: SandboxStatus
  pendingApprovalCount: number
  scopePasswordModal: ScopePasswordModalState
  lastOperationId: string | null
  pendingApprovalId: string | null
  projectBOMTreeCache: Map<string, DataCache<ProjectBOMTree>>
  bomItemTreeCache: Map<string, DataCache<BOMItemTreeNode>>
  cacheTTL: number
  maxCacheSize: number
  searchQuery: string
  searchResults: SearchResultItem[]
  isSearching: boolean
  searchError: string | null
  searchDebounceTimer: ReturnType<typeof setTimeout> | null
  historyStack: HistoryEntry[]
  historyIndex: number
  maxHistorySize: number
  changeListeners: Map<string, ListenerEntry>
  lastDataChangeEvent: DataChangeEvent | null
  changeEventHistory: DataChangeEvent[]
  maxChangeEventHistory: number
  contextMenuVisible: boolean
  contextMenuPosition: { x: number; y: number }
  contextMenuNode: BOMItemTreeNode | null
  editModalVisible: boolean
  editFormData: BOMItemTreeNode | null
  propertyPanelEditing: boolean
  propertyEditType: 'bom' | 'item' | null
  propertyEditData: Record<string, any> | null
  propertySaving: boolean
  bomDataRevision: number
}

export const useBomStudioStore = defineStore('bomStudio', {
  state: (): BomStudioState => ({
    scope: 'project',
    currentProjectId: null,
    currentRootBomId: null,
    currentBatchBomId: null,
    currentProductBomId: null,
    currentBomId: null,
    projectOptions: [],
    projectBOMTree: null,
    projectBOMTreeLoading: false,
    projectBOMTreeError: null,
    bomItemTree: null,
    bomItemTreeLoading: false,
    bomItemTreeError: null,
    expandedItemKeys: new Set<string>(),
    selectedItemId: null,
    selectedNodeId: null,
    crossViewSelectedItemId: null,
    crossViewSelectedNodeId: null,
    dirty: false,
    loading: false,
    viewMode: 'tree',
    lockVersion: 0,
    lockState: 'unknown',
    breadcrumb: [],
    sandboxSessionId: null,
    sandboxStatus: 'idle',
    pendingApprovalCount: 0,
    scopePasswordModal: { visible: false, scope: '', refId: '', action: '' },
    lastOperationId: null,
    pendingApprovalId: null,
    projectBOMTreeCache: new Map(),
    bomItemTreeCache: new Map(),
    cacheTTL: 5 * 60 * 1000,
    maxCacheSize: 20,
    searchQuery: '',
    searchResults: [],
    isSearching: false,
    searchError: null,
    searchDebounceTimer: null,
    historyStack: [],
    historyIndex: -1,
    maxHistorySize: 50,
    changeListeners: new Map(),
    lastDataChangeEvent: null,
    changeEventHistory: [],
    maxChangeEventHistory: 100,
    contextMenuVisible: false,
    contextMenuPosition: { x: 0, y: 0 },
    contextMenuNode: null,
    editModalVisible: false,
    editFormData: null,
    propertyPanelEditing: false,
    propertyEditType: null,
    propertyEditData: null,
    propertySaving: false,
    bomDataRevision: 0,
    scene3DState: new Map(),
  }),

  getters: {
    currentBomNode: (s): ProjectBOMNode | null => {
      if (!s.projectBOMTree || !s.currentBomId) return null
      return findNodeInTree(s.projectBOMTree.roots, s.currentBomId)
    },
    hasProjectContext: (s) => !!s.currentProjectId,
    bomItemCount: (s) => s.projectBOMTree?.total_boms ?? 0,
    isAnyLoading: (s) => s.loading || s.projectBOMTreeLoading || s.bomItemTreeLoading,
    isBOMConsistent: (s): boolean => {
      if (!s.currentBomId || !s.currentProjectId || !s.projectBOMTree?.roots?.length) {
        return true
      }
      const currentNode = findNodeInTree(s.projectBOMTree.roots, s.currentBomId)
      if (!currentNode) return false
      // 找到当前节点所属的根项目
      const rootProjectNode = findRootProject(s.projectBOMTree.roots, s.currentBomId)
      if (!rootProjectNode) return false
      // 根项目 BOM 的 project_id 应等于 currentProjectId
      return rootProjectNode.bom.project_id === s.currentProjectId
    },

    batchesForCurrentProject: (s): ProjectBOMNode[] => {
      if (!s.projectBOMTree?.roots?.length) return []
      const rootId = s.currentRootBomId
      if (rootId) {
        const root = s.projectBOMTree.roots.find(r => r.bom.id === rootId)
        if (root) return root.children || []
      }
      const root = s.projectBOMTree.roots.find(r =>
        r.bom.id === s.currentProjectId || r.bom.project_id === s.currentProjectId
      )
      if (root) return root.children || []
      return s.projectBOMTree.roots[0]?.children || []
    },

    productsForCurrentBatch: (s): ProjectBOMNode[] => {
      if (!s.projectBOMTree?.roots?.length) return []
      const batchId = s.currentBatchBomId
      if (batchId) {
        for (const root of s.projectBOMTree.roots) {
          const batch = (root.children || []).find(b => b.bom.id === batchId)
          if (batch) return batch.children || []
        }
      }
      for (const root of s.projectBOMTree.roots) {
        for (const batch of root.children || []) {
          if (batch.bom.id === s.currentBomId) return batch.children || []
        }
      }
      return []
    },

    currentBatchNode: (s): ProjectBOMNode | null => {
      if (!s.projectBOMTree?.roots?.length) return null
      const batchId = s.currentBatchBomId
      if (!batchId) return null
      for (const root of s.projectBOMTree.roots) {
        const found = (root.children || []).find(b => b.bom.id === batchId)
        if (found) return found
      }
      return null
    },

    currentProductNode: (s): ProjectBOMNode | null => {
      if (!s.projectBOMTree?.roots?.length) return null
      const productId = s.currentProductBomId
      if (!productId) return null
      for (const root of s.projectBOMTree.roots) {
        for (const batch of root.children || []) {
          const found = (batch.children || []).find(p => p.bom.id === productId)
          if (found) return found
        }
      }
      return null
    },

    currentRootNode: (s): ProjectBOMNode | null => {
      if (!s.projectBOMTree?.roots?.length) return null
      const rootId = s.currentRootBomId
      if (rootId) {
        return s.projectBOMTree.roots.find(r => r.bom.id === rootId) || null
      }
      return s.projectBOMTree.roots[0] || null
    },

    hasBatches: (s): boolean => {
      return s.projectBOMTree?.roots?.some(r => r.children?.length) || false
    },

    hasProducts: (s): boolean => {
      if (!s.projectBOMTree?.roots?.length) return false
      for (const root of s.projectBOMTree.roots) {
        for (const batch of root.children || []) {
          if (batch.children?.length) return true
        }
      }
      return false
    },

    canUndo: (s): boolean => s.historyIndex > 0,
    canRedo: (s): boolean => s.historyIndex < s.historyStack.length - 1,
    hasSearchResults: (s): boolean => s.searchResults.length > 0,

    selectedBOMItem: (s): BOMItemTreeNode | null => {
      if (!s.bomItemTree || !s.selectedItemId) return null
      return findItemInTree(s.bomItemTree, s.selectedItemId)
    },

    crossViewSelectedBOMItem: (s): BOMItemTreeNode | null => {
      if (!s.bomItemTree || !s.crossViewSelectedItemId) return null
      return findItemInTree(s.bomItemTree, s.crossViewSelectedItemId)
    },
  },

  actions: {
    setScope(scope: BomScope) {
      this.scope = scope
    },

    async switchScope(scope: BomScope) {
      if (!this.projectBOMTree?.roots?.length) {
        this.scope = scope
        return
      }

      if (scope === 'project') {
        const rootId = this.currentRootBomId || this.projectBOMTree.roots[0]?.bom.id
        if (rootId) {
          await this.selectBOM(rootId, 'project')
        } else {
          this.scope = scope
        }
      } else if (scope === 'batch') {
        if (this.currentBatchBomId) {
          await this.selectBOM(this.currentBatchBomId, 'batch')
        } else {
          const root = this.currentRootNode || this.projectBOMTree.roots[0]
          if (root) {
            this.currentRootBomId = root.bom.id
            const firstBatch = (root.children || []).find(c => c.level === 'batch')
            if (firstBatch) {
              this.currentBatchBomId = firstBatch.bom.id
              await this.selectBOM(firstBatch.bom.id, 'batch')
            } else {
              this.scope = scope
            }
          } else {
            this.scope = scope
          }
        }
      } else if (scope === 'product') {
        if (this.currentProductBomId) {
          await this.selectBOM(this.currentProductBomId, 'product')
        } else {
          const root = this.currentRootNode || this.projectBOMTree.roots[0]
          if (root) {
            this.currentRootBomId = root.bom.id
            let foundBatch: ProjectBOMNode | null = null
            let foundProduct: ProjectBOMNode | null = null
            for (const batch of (root.children || [])) {
              if (batch.level !== 'batch') continue
              const product = (batch.children || []).find(c => c.level === 'product')
              if (product) {
                foundBatch = batch
                foundProduct = product
                break
              }
            }
            if (foundBatch && foundProduct) {
              this.currentBatchBomId = foundBatch.bom.id
              this.currentProductBomId = foundProduct.bom.id
              await this.selectBOM(foundProduct.bom.id, 'product')
            } else {
              this.scope = scope
            }
          } else {
            this.scope = scope
          }
        }
      }
    },

    setViewMode(mode: BomViewMode) {
      if (this.viewMode === mode) return
      this.viewMode = mode
      this.emitDataChange('view-change', { viewMode: mode }, 'setViewMode')
      if (this.currentBomId && !this.bomItemTree && !this.bomItemTreeLoading) {
        this.loadBOMItemTree(this.currentBomId).catch(err => {
          console.error('[BOM Studio] setViewMode loadBOMItemTree failed:', err)
        })
      }
    },

    setSelectedNode(nodeId: string | null) {
      this.selectedNodeId = nodeId
    },

    setDirty(val: boolean) {
      this.dirty = val
    },

    setLockVersion(version: number) {
      this.lockVersion = version
      this.lockState = 'synced'
    },

    async requestWithRetry<T>(fn: () => Promise<T>, maxRetries: number = 2, delay: number = 1000): Promise<T> {
      let lastError: any = null
      for (let i = 0; i <= maxRetries; i++) {
        try {
          return await fn()
        } catch (e: any) {
          lastError = e
          const status = e?.response?.status
          // 400/401/403/404/422: 业务错误，重试无意义，立即抛出
          // 500+: 仅在 502/503/504 网关错误时重试
          if (status === 400 || status === 401 || status === 403 || status === 404 || status === 422) {
            throw e
          }
          if (status && status >= 500 && status !== 502 && status !== 503 && status !== 504) {
            // 真正的服务端错误（500/501 等），不重试
            throw e
          }
          if (i < maxRetries) {
            const waitTime = delay * Math.pow(2, i) + Math.random() * 200
            await new Promise(r => setTimeout(r, waitTime))
          }
        }
      }
      throw lastError
    },

    evictLeastUsedCache(cache: Map<string, DataCache<any>>, maxSize: number) {
      if (cache.size <= maxSize) return
      let minAccess = Infinity
      let minKey: string | null = null
      cache.forEach((item, key) => {
        if (item.accessCount < minAccess) {
          minAccess = item.accessCount
          minKey = key
        }
      })
      if (minKey) {
        cache.delete(minKey)
      }
    },

    getCachedProjectBOMTree(projectId: string): ProjectBOMTree | null {
      const cached = this.projectBOMTreeCache.get(projectId)
      if (cached && Date.now() < cached.expiresAt) {
        cached.accessCount++
        return cached.data
      }
      return null
    },

    cacheProjectBOMTree(projectId: string, tree: ProjectBOMTree) {
      this.evictLeastUsedCache(this.projectBOMTreeCache, this.maxCacheSize)
      this.projectBOMTreeCache.set(projectId, {
        data: tree,
        timestamp: Date.now(),
        expiresAt: Date.now() + this.cacheTTL,
        accessCount: 1,
      })
    },

    getCachedBOMItemTree(bomId: string): BOMItemTreeNode | null {
      const cached = this.bomItemTreeCache.get(bomId)
      if (cached && Date.now() < cached.expiresAt) {
        cached.accessCount++
        return cached.data
      }
      return null
    },

    cacheBOMItemTree(bomId: string, tree: BOMItemTreeNode) {
      this.evictLeastUsedCache(this.bomItemTreeCache, this.maxCacheSize)
      this.bomItemTreeCache.set(bomId, {
        data: tree,
        timestamp: Date.now(),
        expiresAt: Date.now() + this.cacheTTL,
        accessCount: 1,
      })
    },

    clearCache() {
      this.projectBOMTreeCache.clear()
      this.bomItemTreeCache.clear()
    },

    clearProjectCache(projectId: string) {
      this.projectBOMTreeCache.delete(projectId)
    },

    clearBOMCache(bomId: string) {
      this.bomItemTreeCache.delete(bomId)
    },

    onDataChange(listenerId: string, callback: DataChangeListener, types?: DataChangeType[]) {
      this.changeListeners.set(listenerId, {
        callback,
        types: types || DataChangeTypes,
      })
    },

    offDataChange(listenerId: string) {
      this.changeListeners.delete(listenerId)
    },

    emitDataChange(type: DataChangeType, payload: Record<string, any> = {}, source?: string) {
      const event: DataChangeEvent = {
        type,
        payload,
        timestamp: Date.now(),
        source,
      }

      this.lastDataChangeEvent = event

      this.changeEventHistory.push(event)
      if (this.changeEventHistory.length > this.maxChangeEventHistory) {
        this.changeEventHistory.shift()
      }

      for (const [, entry] of this.changeListeners) {
        if (!entry.types.length || entry.types.includes(type)) {
          try {
            entry.callback(event)
          } catch (e) {
            console.error('[BOM Studio] Data change listener error:', e)
          }
        }
      }
    },

    getRecentChangeEvents(limit: number = 10): DataChangeEvent[] {
      return [...this.changeEventHistory].reverse().slice(0, limit)
    },

    async loadProjectOptions() {
      try {
        const r: any = await this.requestWithRetry(() => bomScopeAPI.listProjectOptions())
        const items = r?.items || []
        if (items.length > 0) {
          this.projectOptions = items.map((item: any) => ({
            id: item.id,
            code: item.code || item.project_code || '',
            name: item.name || item.project_name || '',
            status: item.status || '',
          }))
          return this.projectOptions
        }
      } catch (e: any) {
        console.warn('[BOM Studio] loadProjectOptions API failed:', e?.message)
        throw e
      }
      this.projectOptions = []
      return this.projectOptions
    },

    async switchProject(projectId: string, forceRefresh = false) {
      if (!projectId) {
        this.currentProjectId = null
        this.currentRootBomId = null
        this.currentBatchBomId = null
        this.currentProductBomId = null
        this.projectBOMTree = null
        this.currentBomId = null
        this.selectedNodeId = null
        this.crossViewSelectedNodeId = null
        this.selectedItemId = null
        this.crossViewSelectedItemId = null
        this.breadcrumb = []
        this.scope = 'project'
        this.bomItemTree = null
        return
      }

      this.currentProjectId = projectId
      this.currentRootBomId = null
      this.currentBatchBomId = null
      this.currentProductBomId = null
      this.projectBOMTreeError = null
      this.projectBOMTreeLoading = true
      this.currentBomId = null
      this.scope = 'project'
      this.selectedNodeId = null
      this.crossViewSelectedNodeId = null
      this.selectedItemId = null
      this.crossViewSelectedItemId = null
      this.bomItemTree = null
      this.bomItemTreeLoading = false
      this.bomItemTreeError = null
      this.breadcrumb = []
      this.dirty = false

      try {
        if (!forceRefresh) {
          const cached = this.getCachedProjectBOMTree(projectId)
          if (cached) {
            if (this.currentProjectId !== projectId) return
            this.projectBOMTree = cached
            await this.selectBestInitialBOM(cached)
            if (this.currentProjectId !== projectId) return
            this.projectBOMTreeLoading = false
            try { localStorage.setItem('bom_studio_last_project_id', projectId) } catch { /* ignore */ }
            this.emitDataChange('project-switch', {
              projectId,
              bomCount: cached.total_boms,
              fromCache: true,
            }, 'switchProject')
            return cached
          }
        }

        const r: any = await this.requestWithRetry(() => bomScopeAPI.getProjectBOMsTree(projectId))
        if (this.currentProjectId !== projectId) {
          console.warn('[BOM Studio] switchProject stale response, discarding:', projectId)
          return
        }
        const data: ProjectBOMTree = r?.roots ? r : null

        if (!data?.roots?.length || data.total_boms === 0) {
          this.projectBOMTreeError = '该项目暂无 BOM 数据'
          this.projectBOMTree = { project: data?.project || { id: projectId }, roots: [], total_boms: 0 }
          this.projectBOMTreeLoading = false
          return data
        }

        this.cacheProjectBOMTree(projectId, data)
        this.projectBOMTree = data

        await this.selectBestInitialBOM(data)

        if (this.currentProjectId !== projectId) return

        try { localStorage.setItem('bom_studio_last_project_id', projectId) } catch { /* ignore */ }

        this.emitDataChange('project-switch', {
          projectId,
          bomCount: data.total_boms,
        }, 'switchProject')

      } catch (e: any) {
        if (this.currentProjectId !== projectId) return
        this.projectBOMTreeError = e?.message || '加载项目 BOM 树失败'
        console.error('[BOM Studio] switchProject failed:', e)
      } finally {
        if (this.currentProjectId === projectId) {
          this.projectBOMTreeLoading = false
        }
      }

      return this.projectBOMTree
    },

    findBomPath(bomId: string): { root: ProjectBOMNode | null; batch: ProjectBOMNode | null; product: ProjectBOMNode | null } {
      if (!this.projectBOMTree?.roots?.length) return { root: null, batch: null, product: null }
      for (const root of this.projectBOMTree.roots) {
        if (root.bom.id === bomId) return { root, batch: null, product: null }
        for (const batch of root.children || []) {
          if (batch.bom.id === bomId) return { root, batch, product: null }
          for (const product of batch.children || []) {
            if (product.bom.id === bomId) return { root, batch, product }
          }
        }
      }
      return { root: null, batch: null, product: null }
    },

    async selectBestInitialBOM(tree: ProjectBOMTree) {
      if (!tree?.roots?.length) return

      type Candidate = { root: ProjectBOMNode; batch: ProjectBOMNode | null; product: ProjectBOMNode | null; score: number }
      const candidates: Candidate[] = []

      for (const root of tree.roots) {
        candidates.push({
          root,
          batch: null,
          product: null,
          score: root.item_count * 100 + (root.has_children ? 5 : 0) + 1,
        })
        const batches = (root.children || []).filter(c => c.level === 'batch')
        for (const batch of batches) {
          const hasProducts = (batch.children || []).some(c => c.level === 'product')
          candidates.push({
            root,
            batch,
            product: null,
            score: batch.item_count * 100 + (hasProducts ? 5 : 0) + 10,
          })
          const products = (batch.children || []).filter(c => c.level === 'product')
          for (const product of products) {
            candidates.push({
              root,
              batch,
              product,
              score: product.item_count * 100 + 20,
            })
          }
        }
      }

      candidates.sort((a, b) => b.score - a.score)
      const best = candidates[0]
      if (!best) return

      const bestRoot = best.root
      const bestBatch = best.batch
      const bestProduct = best.product

      this.currentRootBomId = bestRoot.bom.id
      this.currentBatchBomId = bestBatch?.bom.id || null
      this.currentProductBomId = bestProduct?.bom.id || null

      if (bestProduct) {
        await this.selectBOM(bestProduct.bom.id, 'product')
      } else if (bestBatch) {
        await this.selectBOM(bestBatch.bom.id, 'batch')
      } else {
        await this.selectBOM(bestRoot.bom.id, 'project')
      }
    },

    async switchBatch(batchBomId: string) {
      if (!batchBomId || !this.projectBOMTree) return

      const { root, batch } = this.findBomPath(batchBomId)
      if (!root || !batch) {
        console.warn('[BOM Studio] Batch BOM not found:', batchBomId)
        return
      }

      if (this.currentBomId === batch.bom.id && this.scope === 'batch') return

      this.currentRootBomId = root.bom.id
      this.currentBatchBomId = batch.bom.id
      this.currentProductBomId = null
      this.bomItemTree = null
      this.crossViewSelectedItemId = null
      this.crossViewSelectedNodeId = null
      await this.selectBOM(batch.bom.id, 'batch')
      this.emitDataChange('batch-switch', {
        batchBomId,
        projectId: this.currentProjectId,
      }, 'switchBatch')
    },

    async switchProduct(productBomId: string) {
      if (!productBomId || !this.projectBOMTree) return

      const { root, batch, product } = this.findBomPath(productBomId)
      if (!root || !batch || !product) {
        console.warn('[BOM Studio] Product BOM not found:', productBomId)
        return
      }

      if (this.currentBomId === product.bom.id && this.scope === 'product') return

      this.currentRootBomId = root.bom.id
      this.currentBatchBomId = batch.bom.id
      this.currentProductBomId = product.bom.id
      this.bomItemTree = null
      this.crossViewSelectedItemId = null
      this.crossViewSelectedNodeId = null
      await this.selectBOM(product.bom.id, 'product')
      this.emitDataChange('product-switch', {
        productBomId,
        projectId: this.currentProjectId,
      }, 'switchProduct')
    },

  async reloadAllData() {
    this.clearCache()
    if (this.currentProjectId) {
      await this.switchProject(this.currentProjectId, true)
      this.emitDataChange('data-refresh', {
        projectId: this.currentProjectId,
      }, 'reloadAllData')
    }
  },

  async reloadCurrentBOM() {
    if (this.currentBomId) {
      this.clearBOMCache(this.currentBomId)
      await this.loadBOMItemTree(this.currentBomId, true)
    }
  },

  ensureBOMConsistency() {
    if (!this.isBOMConsistent && this.currentProjectId) {
      console.warn('[BOM Studio] BOM consistency check failed, resetting selection')
      this.currentBomId = null
      this.currentRootBomId = null
      this.currentBatchBomId = null
      this.currentProductBomId = null
      this.scope = 'project'
      this.selectedNodeId = null
      this.crossViewSelectedNodeId = null
      this.selectedItemId = null
      this.crossViewSelectedItemId = null
      this.breadcrumb = []
      this.bomItemTree = null
    }
  },

    async refreshProjectTree() {
      if (this.currentProjectId) {
        this.clearProjectCache(this.currentProjectId)
        await this.switchProject(this.currentProjectId, true)
      }
    },

    async selectBOM(bomId: string, level: BomScope) {
      if (!bomId) return
      const isSameBom = this.currentBomId === bomId
      this.currentBomId = bomId
      this.scope = level

      const path = this.findBomPath(bomId)
      if (path.root) this.currentRootBomId = path.root.bom.id
      if (path.batch) this.currentBatchBomId = path.batch.bom.id
      if (path.product) {
        this.currentProductBomId = path.product.bom.id
      } else if (level === 'batch') {
        this.currentProductBomId = null
      } else if (level === 'project') {
        this.currentBatchBomId = null
        this.currentProductBomId = null
      }

      this.selectedNodeId = bomId
      this.crossViewSelectedNodeId = bomId
      this.dirty = false
      this.breadcrumb = this.buildBreadcrumb(bomId, level)
      if (!isSameBom) {
        this.selectedItemId = null
        this.crossViewSelectedItemId = null
        await this.loadBOMItemTree(bomId)
      }
      this.emitDataChange('bom-select', {
        bomId,
        level,
      }, 'selectBOM')
    },

    async loadBOMItemTree(bomId: string, forceRefresh = false) {
      this.expandedItemKeys = new Set<string>()
      this.selectedItemId = null

      if (!forceRefresh) {
        const cached = this.getCachedBOMItemTree(bomId)
        if (cached) {
          this.bomItemTree = cached
          this.bomItemTreeLoading = false
          this.bomItemTreeError = null
          this.expandInitialLevel()
          return cached
        }
      }

      this.bomItemTreeLoading = true
      this.bomItemTreeError = null

      try {
        const r: any = await this.requestWithRetry(() => bomScopeAPI.getBOMItemTree(bomId))
        if (this.currentBomId !== bomId) {
          console.warn('[BOM Studio] loadBOMItemTree stale response, discarding:', bomId)
          return null
        }
        const data: BOMItemTreeNode = r?.id ? r : null

        if (!data) {
          this.bomItemTreeError = '未获取到物料项数据'
          this.bomItemTree = null
          return null
        }

        this.cacheBOMItemTree(bomId, data)
        this.bomItemTree = data
        this.expandInitialLevel()
        this.emitDataChange('item-tree-update', {
          bomId,
          itemCount: countItems(data),
        }, 'loadBOMItemTree')
        return data

      } catch (e: any) {
        if (this.currentBomId !== bomId) return null
        this.bomItemTreeError = e?.message || '加载物料项树失败'
        console.error('[BOM Studio] loadBOMItemTree failed:', e)
        this.bomItemTree = null
        return null
      } finally {
        if (this.currentBomId === bomId) {
          this.bomItemTreeLoading = false
        }
      }
    },

    async reloadCurrentBOMItemTree() {
      if (this.currentBomId) {
        await this.loadBOMItemTree(this.currentBomId, true)
      }
    },

    async updateBOM(bomId: string, data: { bom_no?: string; remark?: string; version?: number }, opPassword?: string) {
      try {
        const node = findNodeInTree(this.projectBOMTree?.roots || [], bomId)
        if (!node) {
          throw new Error('BOM节点不存在')
        }

        let r: any
        if (node.level === 'project') {
          r = await bomScopeAPI.updateProjectBOM(node.bom.project_id || '', bomId, data, opPassword)
        } else if (node.level === 'batch') {
          r = await bomScopeAPI.updateBatchBOM(node.bom.batch_id || '', bomId, data, opPassword)
        } else {
          r = await bomScopeAPI.updateProductBOM(node.bom.product_id || '', bomId, data, opPassword)
        }

        if (r) {
          Object.assign(node.bom, { ...node.bom, ...data, version: String(data.version) || node.bom.version })
          this.bomDataRevision++
          this.clearProjectCache(this.currentProjectId || '')
          this.emitDataChange('bom-update', { bomId, level: node.level, data }, 'updateBOM')
        }

        return r
      } catch (e: any) {
        console.error('[BOM Studio] updateBOM failed:', e)
        throw e
      }
    },

    expandInitialLevel() {
      if (!this.bomItemTree) return
      this.expandedItemKeys.clear()
      const expandToLevel = (node: BOMItemTreeNode, currentLevel: number) => {
        if (currentLevel <= 3) {
          this.expandedItemKeys.add(node.id)
          node.children?.forEach(child => expandToLevel(child, currentLevel + 1))
        }
      }
      expandToLevel(this.bomItemTree, 1)
    },

    toggleItemExpanded(key: string) {
      if (this.expandedItemKeys.has(key)) {
        const collapseFrom = (node: BOMItemTreeNode) => {
          this.expandedItemKeys.delete(node.id)
          node.children?.forEach(collapseFrom)
        }
        const findNode = (node: BOMItemTreeNode): BOMItemTreeNode | null => {
          if (node.id === key) return node
          for (const child of node.children || []) {
            const found = findNode(child)
            if (found) return found
          }
          return null
        }
        if (this.bomItemTree) {
          const node = findNode(this.bomItemTree)
          if (node) collapseFrom(node)
        }
      } else {
        const expandTo = (node: BOMItemTreeNode) => {
          this.expandedItemKeys.add(node.id)
          node.children?.forEach(expandTo)
        }
        const findNode = (node: BOMItemTreeNode): BOMItemTreeNode | null => {
          if (node.id === key) return node
          for (const child of node.children || []) {
            const found = findNode(child)
            if (found) return found
          }
          return null
        }
        if (this.bomItemTree) {
          const node = findNode(this.bomItemTree)
          if (node) expandTo(node)
        }
      }
    },

    expandAllItems() {
      const collectKeys = (node: BOMItemTreeNode) => {
        this.expandedItemKeys.add(node.id)
        node.children?.forEach(collectKeys)
      }
      if (this.bomItemTree) collectKeys(this.bomItemTree)
    },

    collapseAllItems() {
      this.expandedItemKeys.clear()
      if (this.bomItemTree) {
        this.expandedItemKeys.add(this.bomItemTree.id)
      }
    },

    selectItem(itemId: string | null) {
      this.selectedItemId = itemId
    },

    selectItemCrossView(itemId: string | null) {
      this.crossViewSelectedItemId = itemId
      this.selectedItemId = itemId
    },

    selectNodeCrossView(nodeId: string | null) {
      this.crossViewSelectedNodeId = nodeId
      this.selectedNodeId = nodeId
    },

    addBOMItem(item: BOMItemTreeNode, parentId: string | undefined) {
      if (!parentId || !this.bomItemTree) return
      const newId = `item_${Date.now()}_${Math.random().toString(36).substr(2, 9)}`
      const newItem: BOMItemTreeNode = {
        ...item,
        id: newId,
        has_children: false,
        item_count: 0,
      }
      const insertRecursive = (node: BOMItemTreeNode): boolean => {
        if (node.id === parentId) {
          if (!node.children) node.children = []
          node.children.push(newItem)
          node.has_children = true
          node.item_count = node.children.length
          return true
        }
        for (const child of node.children || []) {
          if (insertRecursive(child)) return true
        }
        return false
      }
      insertRecursive(this.bomItemTree)
      this.dirty = true
      this.expandedItemKeys.add(parentId)
    },

    updateBOMItem(item: BOMItemTreeNode) {
      if (!this.bomItemTree) return
      const updateRecursive = (node: BOMItemTreeNode): boolean => {
        if (node.id === item.id) {
          Object.assign(node, item)
          return true
        }
        for (const child of node.children || []) {
          if (updateRecursive(child)) return true
        }
        return false
      }
      updateRecursive(this.bomItemTree)
      this.bomDataRevision++
      this.dirty = true
    },

    deleteBOMItem(itemId: string) {
      if (!this.bomItemTree) return
      const deleteRecursive = (node: BOMItemTreeNode, parent: BOMItemTreeNode | null): boolean => {
        const children = node.children || []
        for (let i = 0; i < children.length; i++) {
          if (children[i].id === itemId) {
            children.splice(i, 1)
            if (parent) {
              parent.has_children = children.length > 0
              parent.item_count = children.length
            }
            return true
          }
          if (deleteRecursive(children[i], node)) return true
        }
        return false
      }
      deleteRecursive(this.bomItemTree, null)
      this.dirty = true
      if (this.selectedItemId === itemId) {
        this.selectedItemId = null
      }
      this.expandedItemKeys.delete(itemId)
    },

    showContextMenu(node: BOMItemTreeNode, position: { x: number; y: number }) {
      this.contextMenuNode = node
      this.contextMenuPosition = position
      this.contextMenuVisible = true
    },

    hideContextMenu() {
      this.contextMenuVisible = false
      this.contextMenuNode = null
    },

    openEditDialog(node: BOMItemTreeNode) {
      this.editFormData = { ...node }
      this.editModalVisible = true
      this.contextMenuVisible = false
    },

    openAddChildDialog(parentNode: BOMItemTreeNode) {
      const level = (parentNode.level || 0) + 1
      const labels = ['', 'BOM根', '子系统', '组件', '零件', '配件', '原材料', '辅料']
      this.editFormData = {
        id: '',
        node_type: 'part',
        level,
        level_label: labels[level] || '零配件',
        code: '',
        name: '',
        spec: '',
        quantity: 1,
        unit: '个',
        material_type: '',
        make_or_buy: 'buy',
        position_no: '',
        process_stage: '',
        workstation: '',
        is_key_part: false,
        is_critical: false,
        is_virtual: false,
        is_auxiliary: false,
        sort_order: (parentNode.children?.length || 0) + 1,
        scrap_rate: 0,
        lead_time_days: 7,
        has_children: false,
        item_count: 0,
      }
      this.editModalVisible = true
      this.contextMenuVisible = false
    },

    closeEditDialog() {
      this.editModalVisible = false
      this.editFormData = null
    },

    saveEdit() {
      if (!this.editFormData || !this.editFormData.name) {
        return false
      }
      if (this.editFormData.id) {
        this.updateBOMItem(this.editFormData)
      } else {
        this.addBOMItem(this.editFormData, this.contextMenuNode?.id)
      }
      this.closeEditDialog()
      return true
    },

    setSearchQuery(query: string) {
      this.searchQuery = query
      if (!query.trim()) {
        this.searchResults = []
        this.searchError = null
        return
      }
      if (this.searchDebounceTimer) {
        clearTimeout(this.searchDebounceTimer)
      }
      this.searchDebounceTimer = setTimeout(() => {
        this.performSearch(query)
      }, 200) as unknown as ReturnType<typeof setTimeout>
    },

    async performSearch(query: string) {
      if (!query.trim()) {
        this.searchResults = []
        this.searchError = null
        return
      }

      this.isSearching = true
      this.searchError = null

      try {
        const results: SearchResultItem[] = []
        if (this.bomItemTree) {
          this.searchInTree(this.bomItemTree, query, [], results)
        }
        if (this.projectBOMTree) {
          for (const root of this.projectBOMTree.roots) {
            this.searchInBOMNode(root, query, [], results)
          }
        }
        results.sort((a, b) => b.score - a.score)
        this.searchResults = results
      } catch (e: any) {
        this.searchError = e?.message || '搜索失败'
        this.searchResults = []
      } finally {
        this.isSearching = false
      }
    },

    searchInTree(node: BOMItemTreeNode, query: string, path: string[], results: SearchResultItem[]) {
      const q = query.toLowerCase()
      let score = 0
      if (node.code.toLowerCase().includes(q)) score += 5
      if (node.name.toLowerCase().includes(q)) score += 4
      if (node.spec?.toLowerCase().includes(q)) score += 2

      if (score > 0) {
        results.push({
          id: node.id,
          code: node.code,
          name: node.name,
          level: node.level,
          path: [...path, node.name],
          score,
        })
      }

      node.children?.forEach(child => {
        this.searchInTree(child, query, [...path, node.name], results)
      })
    },

    searchInBOMNode(node: ProjectBOMNode, query: string, path: string[], results: SearchResultItem[]) {
      const q = query.toLowerCase()
      let score = 0
      if (node.bom.bom_no.toLowerCase().includes(q)) score += 5
      if (node.bom.product?.name?.toLowerCase().includes(q)) score += 4
      if (node.bom.project?.name?.toLowerCase().includes(q)) score += 4
      if (node.bom.batch?.lot_no?.toLowerCase().includes(q)) score += 3

      if (score > 0) {
        const displayName = node.bom.product?.name || node.bom.project?.name || node.bom.batch?.lot_no || node.bom.bom_no
        results.push({
          id: node.bom.id,
          code: node.bom.bom_no,
          name: displayName,
          level: node.level === 'project' ? 0 : node.level === 'batch' ? 1 : 2,
          path: [...path, displayName],
          score,
        })
      }

      node.children?.forEach(child => {
        this.searchInBOMNode(child, query, [...path, node.bom.bom_no], results)
      })
    },

    clearSearch() {
      this.searchQuery = ''
      this.searchResults = []
      this.searchError = null
    },

    pushHistory(action: string) {
      const entry: HistoryEntry = {
        id: `${Date.now()}-${Math.random().toString(36).slice(2, 9)}`,
        timestamp: Date.now(),
        action,
        bomItemTree: this.bomItemTree ? JSON.parse(JSON.stringify(this.bomItemTree)) : null,
        selectedItemId: this.selectedItemId,
        expandedItemKeys: Array.from(this.expandedItemKeys),
      }

      if (this.historyIndex < this.historyStack.length - 1) {
        this.historyStack = this.historyStack.slice(0, this.historyIndex + 1)
      }

      this.historyStack.push(entry)

      if (this.historyStack.length > this.maxHistorySize) {
        this.historyStack.shift()
      } else {
        this.historyIndex++
      }
    },

    undo() {
      if (!this.canUndo) return

      this.historyIndex--
      const entry = this.historyStack[this.historyIndex]
      if (entry) {
        this.bomItemTree = entry.bomItemTree
        this.selectedItemId = entry.selectedItemId
        this.expandedItemKeys = new Set(entry.expandedItemKeys)
        this.dirty = this.historyIndex < this.historyStack.length - 1
      }
    },

    redo() {
      if (!this.canRedo) return

      this.historyIndex++
      const entry = this.historyStack[this.historyIndex]
      if (entry) {
        this.bomItemTree = entry.bomItemTree
        this.selectedItemId = entry.selectedItemId
        this.expandedItemKeys = new Set(entry.expandedItemKeys)
        this.dirty = this.historyIndex < this.historyStack.length - 1
      }
    },

    clearHistory() {
      this.historyStack = []
      this.historyIndex = -1
    },

    buildBreadcrumb(bomId: string, level: BomScope): BreadcrumbItem[] {
      if (!this.projectBOMTree) return [{ id: bomId, label: bomId, level }]
      if (level === 'project') {
        const root = this.projectBOMTree.roots.find(r => r.bom.id === bomId)
        const displayName = root?.bom.project?.name || root?.bom.bom_no || bomId
        return [{ id: bomId, label: displayName, level: 'project' }]
      }
      if (level === 'batch') {
        for (const root of this.projectBOMTree.roots) {
          const batch = (root.children || []).find(c => c.bom.id === bomId)
          if (batch) {
            const rootName = root.bom.project?.name || root.bom.bom_no || root.bom.id
            const batchName = batch.bom.batch?.lot_no || batch.bom.bom_no || batch.bom.id
            return [
              { id: root.bom.id, label: rootName, level: 'project' },
              { id: batch.bom.id, label: batchName, level: 'batch' },
            ]
          }
        }
        return [{ id: bomId, label: bomId, level: 'batch' }]
      }
      for (const root of this.projectBOMTree.roots) {
        for (const batch of root.children || []) {
          const product = (batch.children || []).find(c => c.bom.id === bomId)
          if (product) {
            const rootName = root.bom.project?.name || root.bom.bom_no || root.bom.id
            const batchName = batch.bom.batch?.lot_no || batch.bom.bom_no || batch.bom.id
            const productName = product.bom.product?.name || product.bom.bom_no || product.bom.id
            return [
              { id: root.bom.id, label: rootName, level: 'project' },
              { id: batch.bom.id, label: batchName, level: 'batch' },
              { id: product.bom.id, label: productName, level: 'product' },
            ]
          }
        }
      }
      return [{ id: bomId, label: bomId, level: 'product' }]
    },

    async initProjectContext(forceProjectId?: string) {
      let projectId = forceProjectId
      if (!projectId) {
        try {
          projectId = localStorage.getItem('bom_studio_last_project_id') || undefined
        } catch { /* ignore */ }
      }
      await this.loadProjectOptions()

      const validProjectIds = new Set(this.projectOptions.map(p => p.id))
      if (projectId && !validProjectIds.has(projectId)) {
        console.warn('[BOM Studio] Project ID not found in options, falling back to first project:', projectId)
        projectId = undefined
        try { localStorage.removeItem('bom_studio_last_project_id') } catch { /* ignore */ }
      }

      if (projectId) {
        await this.switchProject(projectId)
      } else if (this.projectOptions.length > 0) {
        await this.switchProject(this.projectOptions[0].id)
      }
    },

    async enterSandbox(bomId: string, scope: BomScope) {
      if (!bomId) return
      const r: any = await bomSafetyApi.createSandbox(bomId, scope)
      this.sandboxSessionId = r?.id || null
      this.sandboxStatus = 'editing'
    },

    async commitSandbox(scopePassword: string) {
      if (!this.sandboxSessionId) return
      this.sandboxStatus = 'committing'
      try {
        const r: any = await bomSafetyApi.commitSandbox(this.sandboxSessionId, scopePassword)
        this.lastOperationId = r?.operation_id || null
        this.sandboxStatus = 'committed'
        this.sandboxSessionId = null
        await this.refreshProjectTree()
      } catch (e) {
        this.sandboxStatus = 'editing'
        throw e
      }
    },

    async discardSandbox() {
      if (!this.sandboxSessionId) return
      await bomSafetyApi.discardSandbox(this.sandboxSessionId)
      this.sandboxStatus = 'discarded'
      this.sandboxSessionId = null
    },

    requestScopePassword(action: ScopePasswordAction) {
      this.scopePasswordModal = {
        visible: true,
        scope: this.scope,
        refId: this.currentBomId || this.currentProjectId || '',
        action,
      }
    },

    closeScopePasswordModal() {
      this.scopePasswordModal.visible = false
    },

    async rollbackOperation(operationId: string, scopePassword: string) {
      await bomSafetyApi.rollback(operationId, scopePassword)
      await this.refreshProjectTree()
    },

    async loadPendingApprovals() {
      try {
        const r: any = await bomSafetyApi.listApprovals({ status: 'pending', page: 1, page_size: 100 })
        this.pendingApprovalCount = r?.total || 0
      } catch { /* ignore */ }
    },

    startPropertyEdit(type: 'bom' | 'item') {
      if (type === 'bom') {
        const node = this.currentBomNode
        if (!node) return
        this.propertyEditType = 'bom'
        this.propertyEditData = { ...node.bom }
      } else if (type === 'item') {
        const item = this.selectedBOMItem || this.crossViewSelectedBOMItem
        if (!item) return
        this.propertyEditType = 'item'
        this.propertyEditData = { ...item }
      }
      this.propertyPanelEditing = true
    },

    cancelPropertyEdit() {
      this.propertyPanelEditing = false
      this.propertyEditType = null
      this.propertyEditData = null
      this.propertySaving = false
    },

    updatePropertyEditField(field: string, value: any) {
      if (this.propertyEditData) {
        this.propertyEditData[field] = value
      }
    },

    async savePropertyEdit(_operationPassword?: string) {
      if (!this.propertyEditType || !this.propertyEditData || this.propertySaving) return false
      this.propertySaving = true

      try {
        if (this.propertyEditType === 'bom') {
          const bomId = this.propertyEditData.id
          await this.updateBOM(bomId, {
            bom_no: this.propertyEditData.bom_no,
            remark: this.propertyEditData.remark,
            version: parseInt(this.propertyEditData.version) || 1,
          }, _operationPassword)
        } else if (this.propertyEditType === 'item') {
          const itemData = { ...this.propertyEditData } as BOMItemTreeNode
          this.updateBOMItem(itemData)
        }

        this.dirty = true
        this.cancelPropertyEdit()
        this.emitDataChange('bom-update', { type: this.propertyEditType }, 'savePropertyEdit')
        return true
      } catch (e: any) {
        console.error('[BOM Studio] savePropertyEdit failed:', e)
        throw e
      } finally {
        this.propertySaving = false
      }
    },

    getScene3DState(bomId?: string): Scene3DState {
      const id = bomId || this.currentBomId
      if (!id) return {}
      return this.scene3DState.get(id) || {}
    },

    setScene3DState(partial: Partial<Scene3DState>, bomId?: string) {
      const id = bomId || this.currentBomId
      if (!id) return
      const current = this.scene3DState.get(id) || {}
      const updated = { ...current, ...partial }
      this.scene3DState.set(id, updated)
      this.emitDataChange('3d-state-change', { bomId: id, state: updated }, 'setScene3DState')
    },

    setCameraState(position: [number, number, number], target: [number, number, number]) {
      this.setScene3DState({ cameraPosition: position, cameraTarget: target })
    },

    setExplodeFactor(factor: number) {
      this.setScene3DState({ explodeFactor: factor })
    },

    setNodeTransforms(transforms: NodeTransform3D[]) {
      this.setScene3DState({ nodeTransforms: transforms })
    },

    save3DStateToLocalStorage() {
      try {
        const serialized: Record<string, any> = {}
        this.scene3DState.forEach((v, k) => { serialized[k] = v })
        localStorage.setItem('bom_studio_3d_states', JSON.stringify(serialized))
      } catch { /* ignore */ }
    },

    load3DStateFromLocalStorage() {
      try {
        const raw = localStorage.getItem('bom_studio_3d_states')
        if (raw) {
          const data = JSON.parse(raw) as Record<string, Scene3DState>
          this.scene3DState.clear()
          Object.entries(data).forEach(([k, v]) => this.scene3DState.set(k, v))
        }
      } catch { /* ignore */ }
    },
  },
})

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

function findRootProject(roots: ProjectBOMNode[], bomId: string): ProjectBOMNode | null {
  for (const root of roots) {
    if (root.bom.id === bomId) return root
    if (root.children?.length) {
      const found = findNodeInTree(root.children, bomId)
      if (found) return root
    }
  }
  return null
}

function countItems(node: BOMItemTreeNode): number {
  let count = 1
  node.children?.forEach(child => {
    count += countItems(child)
  })
  return count
}

function findItemInTree(node: BOMItemTreeNode, itemId: string): BOMItemTreeNode | null {
  if (node.id === itemId) return node
  if (node.children) {
    for (const child of node.children) {
      const found = findItemInTree(child, itemId)
      if (found) return found
    }
  }
  return null
}

if (import.meta.hot) {
  import.meta.hot.accept(acceptHMRUpdate(useBomStudioStore, import.meta.hot))
}