import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { setActivePinia, createPinia } from 'pinia'
import { useProjectTree } from './useProjectTree'

vi.mock('@/api/project', () => ({
  getProjectTree: vi.fn(),
  searchProjectScope: vi.fn(),
}))

vi.mock('@/stores/workContext', () => ({
  useWorkContextStore: vi.fn(() => ({
    mode: 'global',
    project_id: undefined,
    batch_id: undefined,
    enterBatch: vi.fn(),
    enterProject: vi.fn(),
    enterGlobal: vi.fn(),
  })),
}))

vi.mock('@/config/processFlow', () => ({
  saveFlowPreferences: vi.fn(),
  loadFlowPreferences: vi.fn(() => ({
    trackerMode: 'project',
    selectedBatchId: undefined,
    selectedProjectId: undefined,
  })),
}))

describe('useProjectTree', () => {
  beforeEach(() => {
    vi.clearAllMocks()
    setActivePinia(createPinia())
  })

  afterEach(() => {
    vi.clearAllMocks()
  })

  describe('初始化状态', () => {
    it('默认状态正确', async () => {
      const projectTree = useProjectTree()

      expect(projectTree.treeNodes.value).toEqual([])
      expect(projectTree.searchHits.value).toEqual([])
      expect(projectTree.loading.value).toBe(false)
      expect(projectTree.searchQuery.value).toBe('')
      expect(projectTree.flatNodes.value).toEqual([])
      expect(projectTree.treeSelectOptions.value).toEqual([])
    })
  })

  describe('treeSelectOptions 计算属性', () => {
    it('空节点数组返回空选项', async () => {
      const projectTree = useProjectTree()

      expect(projectTree.treeSelectOptions.value).toEqual([])
    })

    it('单级节点转换', async () => {
      const projectTree = useProjectTree()
      projectTree.treeNodes.value = [
        { key: 'project:1', label: '项目1', disabled: false, is_leaf: true, type: 'project', children: [] },
      ]

      expect(projectTree.treeSelectOptions.value).toEqual([
        { key: 'project:1', label: '项目1', disabled: false, isLeaf: true, children: undefined },
      ])
    })

    it('多级节点转换', async () => {
      const projectTree = useProjectTree()
      projectTree.treeNodes.value = [
        {
          key: 'project:1',
          label: '项目1',
          disabled: false,
          is_leaf: false,
          type: 'project',
          children: [
            { key: 'batch:1-1', label: '批次1-1', disabled: false, is_leaf: true, type: 'batch', children: [] },
          ],
        },
      ]

      expect(projectTree.treeSelectOptions.value).toEqual([
        {
          key: 'project:1',
          label: '项目1',
          disabled: false,
          isLeaf: false,
          children: [
            { key: 'batch:1-1', label: '批次1-1', disabled: false, isLeaf: true, children: undefined },
          ],
        },
      ])
    })

    it('group 类型节点被禁用', async () => {
      const projectTree = useProjectTree()
      projectTree.treeNodes.value = [
        { key: 'group:1', label: '分组1', disabled: false, is_leaf: false, type: 'group', children: [] },
      ]

      expect(projectTree.treeSelectOptions.value).toEqual([
        { key: 'group:1', label: '分组1', disabled: true, isLeaf: false, children: undefined },
      ])
    })
  })

  describe('flatNodes 计算属性', () => {
    it('扁平化单级节点', async () => {
      const projectTree = useProjectTree()
      const nodes = [
        { key: 'project:1', label: '项目1', type: 'project', is_leaf: true, children: [] },
        { key: 'project:2', label: '项目2', type: 'project', is_leaf: true, children: [] },
      ]
      projectTree.treeNodes.value = nodes

      expect(projectTree.flatNodes.value).toEqual(nodes)
    })

    it('扁平化多级节点', async () => {
      const projectTree = useProjectTree()
      projectTree.treeNodes.value = [
        {
          key: 'project:1',
          label: '项目1',
          type: 'project',
          is_leaf: false,
          children: [
            { key: 'batch:1-1', label: '批次1-1', type: 'batch', is_leaf: true, children: [] },
            { key: 'batch:1-2', label: '批次1-2', type: 'batch', is_leaf: true, children: [] },
          ],
        },
        { key: 'project:2', label: '项目2', type: 'project', is_leaf: true, children: [] },
      ]

      expect(projectTree.flatNodes.value).toHaveLength(4)
      expect(projectTree.flatNodes.value.map((n: any) => n.key)).toEqual(['project:1', 'batch:1-1', 'batch:1-2', 'project:2'])
    })

    it('排除 group 类型节点', async () => {
      const projectTree = useProjectTree()
      projectTree.treeNodes.value = [
        { key: 'group:1', label: '分组1', type: 'group', is_leaf: false, children: [
          { key: 'project:1', label: '项目1', type: 'project', is_leaf: true, children: [] },
        ]},
      ]

      expect(projectTree.flatNodes.value).toHaveLength(1)
      expect(projectTree.flatNodes.value[0].key).toBe('project:1')
    })
  })

  describe('loadTree', () => {
    it('加载项目树', async () => {
      const { getProjectTree } = await import('@/api/project')
      vi.mocked(getProjectTree).mockResolvedValue({ data: [
        { key: 'project:1', label: '项目1', type: 'project', is_leaf: true, children: [] },
      ] } as any)

      const projectTree = useProjectTree()
      await projectTree.loadTree()

      expect(getProjectTree).toHaveBeenCalledWith({ q: undefined, limit: 200 })
      expect(projectTree.treeNodes.value).toHaveLength(1)
      expect(projectTree.loading.value).toBe(false)
    })

    it('加载失败时 treeNodes 为空', async () => {
      const { getProjectTree } = await import('@/api/project')
      vi.mocked(getProjectTree).mockResolvedValue([])

      const projectTree = useProjectTree()
      await projectTree.loadTree()

      expect(projectTree.treeNodes.value).toEqual([])
      expect(projectTree.loading.value).toBe(false)
    })

    it('使用自定义查询参数', async () => {
      const { getProjectTree } = await import('@/api/project')
      vi.mocked(getProjectTree).mockResolvedValue([])

      const projectTree = useProjectTree()
      await projectTree.loadTree('search-query')

      expect(getProjectTree).toHaveBeenCalledWith({ q: 'search-query', limit: 200 })
    })
  })

  describe('search', () => {
    it('空查询时清空搜索结果并加载完整树', async () => {
      const { getProjectTree, searchProjectScope } = await import('@/api/project')
      vi.mocked(getProjectTree).mockResolvedValue([{ key: 'p1', label: '项目1', type: 'project', is_leaf: true, children: [] }])
      vi.mocked(searchProjectScope).mockResolvedValue([])

      const projectTree = useProjectTree()
      await projectTree.search('')

      expect(getProjectTree).toHaveBeenCalled()
      expect(searchProjectScope).not.toHaveBeenCalled()
      expect(projectTree.searchHits.value).toEqual([])
    })

    it('执行搜索并获取树和搜索结果', async () => {
      const { getProjectTree, searchProjectScope } = await import('@/api/project')
      vi.mocked(getProjectTree).mockResolvedValue({ data: [{ key: 'p1', label: '项目1', type: 'project', is_leaf: true, children: [] }] } as any)
      vi.mocked(searchProjectScope).mockResolvedValue({ data: [{ key: 'hit1', label: '匹配1', batch_id: 'b1', project_id: 'p1' }] } as any)

      const projectTree = useProjectTree()
      await projectTree.search('keyword')

      expect(getProjectTree).toHaveBeenCalledWith({ q: 'keyword', limit: 200 })
      expect(searchProjectScope).toHaveBeenCalledWith({ q: 'keyword', limit: 20 })
      expect(projectTree.searchHits.value).toHaveLength(1)
      expect(projectTree.searchQuery.value).toBe('keyword')
    })
  })

  describe('findNode', () => {
    it('查找存在的节点', async () => {
      const projectTree = useProjectTree()
      projectTree.treeNodes.value = [
        { key: 'project:1', label: '项目1', type: 'project', is_leaf: true, children: [] },
        {
          key: 'project:2',
          label: '项目2',
          type: 'project',
          is_leaf: false,
          children: [
            { key: 'batch:2-1', label: '批次2-1', type: 'batch', is_leaf: true, children: [] },
          ],
        },
      ]

      const node = projectTree.findNode('batch:2-1')

      expect(node).toBeDefined()
      expect(node?.key).toBe('batch:2-1')
    })

    it('查找不存在的节点返回 undefined', async () => {
      const projectTree = useProjectTree()
      projectTree.treeNodes.value = [
        { key: 'project:1', label: '项目1', type: 'project', is_leaf: true, children: [] },
      ]

      const node = projectTree.findNode('nonexistent')

      expect(node).toBeUndefined()
    })
  })

  describe('syncFlowPrefs', () => {
    it('同步批次节点偏好', async () => {
      const { saveFlowPreferences, loadFlowPreferences } = await import('@/config/processFlow')
      vi.mocked(loadFlowPreferences).mockReturnValue({
        trackerMode: 'project',
        selectedBatchId: undefined,
        selectedProjectId: 'old-proj',
      })

      const projectTree = useProjectTree()
      const node = {
        key: 'batch:1',
        label: '批次1',
        type: 'batch',
        batch_id: 'batch-123',
        project_id: 'project-456',
        is_leaf: true,
        children: [],
      }
      projectTree.syncFlowPrefs(node)

      expect(saveFlowPreferences).toHaveBeenCalledWith({
        trackerMode: 'batch',
        selectedBatchId: 'batch-123',
        selectedProjectId: 'project-456',
      })
    })

    it('同步项目节点偏好', async () => {
      const { saveFlowPreferences, loadFlowPreferences } = await import('@/config/processFlow')
      vi.mocked(loadFlowPreferences).mockReturnValue({
        trackerMode: 'batch',
        selectedBatchId: 'old-batch',
        selectedProjectId: undefined,
      })

      const projectTree = useProjectTree()
      const node = {
        key: 'project:1',
        label: '项目1',
        type: 'project',
        project_id: 'project-789',
        is_leaf: true,
        children: [],
      }
      projectTree.syncFlowPrefs(node)

      expect(saveFlowPreferences).toHaveBeenCalledWith({
        trackerMode: 'project',
        selectedBatchId: 'old-batch',
        selectedProjectId: 'project-789',
      })
    })
  })

  describe('enterScopeFromNode', () => {
    it('从批次节点进入批次作用域', async () => {
      const { useWorkContextStore } = await import('@/stores/workContext')
      const mockCtx = {
        enterBatch: vi.fn(),
        enterProject: vi.fn(),
        enterGlobal: vi.fn(),
      }
      useWorkContextStore.mockReturnValue(mockCtx)

      const projectTree = useProjectTree()
      const node = {
        key: 'batch:1',
        label: 'LOT001',
        type: 'batch',
        batch_id: 'batch-xyz',
        project_id: 'proj-abc',
        code: 'LOT001',
        flow_line_id: 'standard',
        current_stage: 'production',
        correlation_id: 'corr-123',
        is_leaf: true,
        children: [],
      }
      projectTree.enterScopeFromNode(node)

      expect(mockCtx.enterBatch).toHaveBeenCalledWith({
        id: 'batch-xyz',
        lot_no: 'LOT001',
        material_name: 'LOT001',
        project_id: 'proj-abc',
        flow_line_id: 'standard',
        current_stage: 'production',
        correlation_id: 'corr-123',
      })
    })

    it('从项目节点进入项目作用域', async () => {
      const { useWorkContextStore } = await import('@/stores/workContext')
      const mockCtx = {
        enterBatch: vi.fn(),
        enterProject: vi.fn(),
        enterGlobal: vi.fn(),
      }
      useWorkContextStore.mockReturnValue(mockCtx)

      const projectTree = useProjectTree()
      const node = {
        key: 'project:1',
        label: '智能工厂项目',
        type: 'project',
        project_id: 'proj-xyz',
        code: 'PRJ001',
        flow_line_id: 'custom',
        current_stage: 'procurement',
        correlation_id: 'corr-456',
        is_leaf: true,
        children: [],
      }
      projectTree.enterScopeFromNode(node)

      expect(mockCtx.enterProject).toHaveBeenCalledWith({
        id: 'proj-xyz',
        code: 'PRJ001',
        name: '智能工厂项目',
        flow_line_id: 'custom',
        current_stage: 'procurement',
        root_correlation_id: 'corr-456',
      })
    })
  })

  describe('enterScopeFromHit', () => {
    it('从批次搜索结果进入批次作用域', async () => {
      const { useWorkContextStore } = await import('@/stores/workContext')
      const mockCtx = {
        enterBatch: vi.fn(),
        enterProject: vi.fn(),
        enterGlobal: vi.fn(),
      }
      useWorkContextStore.mockReturnValue(mockCtx)

      const projectTree = useProjectTree()
      const hit = {
        key: 'hit1',
        label: 'LOT001',
        subtitle: '物料A',
        batch_id: 'batch-hit',
        project_id: 'proj-hit',
        correlation_id: 'corr-hit',
      }
      projectTree.enterScopeFromHit(hit)

      expect(mockCtx.enterBatch).toHaveBeenCalledWith({
        id: 'batch-hit',
        lot_no: 'LOT001',
        material_name: '物料A',
        project_id: 'proj-hit',
        flow_line_id: 'standard',
        current_stage: 'procurement',
        correlation_id: 'corr-hit',
      })
    })

    it('从项目搜索结果进入项目作用域', async () => {
      const { useWorkContextStore } = await import('@/stores/workContext')
      const mockCtx = {
        enterBatch: vi.fn(),
        enterProject: vi.fn(),
        enterGlobal: vi.fn(),
      }
      useWorkContextStore.mockReturnValue(mockCtx)

      const projectTree = useProjectTree()
      const hit = {
        key: 'hit2',
        label: 'PRJ002',
        subtitle: '新项目',
        project_id: 'proj-new',
        correlation_id: 'corr-new',
      }
      projectTree.enterScopeFromHit(hit)

      expect(mockCtx.enterProject).toHaveBeenCalledWith({
        id: 'proj-new',
        code: 'PRJ002',
        name: '新项目',
        flow_line_id: 'standard',
        current_stage: 'procurement',
        root_correlation_id: 'corr-new',
      })
    })
  })

  describe('selectKey', () => {
    it('null key 时进入全局视图', async () => {
      const { useWorkContextStore } = await import('@/stores/workContext')
      const mockCtx = {
        enterBatch: vi.fn(),
        enterProject: vi.fn(),
        enterGlobal: vi.fn(),
      }
      useWorkContextStore.mockReturnValue(mockCtx)

      const projectTree = useProjectTree()
      projectTree.selectKey(null)

      expect(mockCtx.enterGlobal).toHaveBeenCalled()
    })

    it('null key 且 enterScope 为 false 时不进入全局视图', async () => {
      const { useWorkContextStore } = await import('@/stores/workContext')
      const mockCtx = {
        enterBatch: vi.fn(),
        enterProject: vi.fn(),
        enterGlobal: vi.fn(),
      }
      useWorkContextStore.mockReturnValue(mockCtx)

      const projectTree = useProjectTree()
      projectTree.selectKey(null, false)

      expect(mockCtx.enterGlobal).not.toHaveBeenCalled()
    })

    it('不存在的 key 时不执行任何操作', async () => {
      const { useWorkContextStore } = await import('@/stores/workContext')
      const mockCtx = {
        enterBatch: vi.fn(),
        enterProject: vi.fn(),
        enterGlobal: vi.fn(),
      }
      useWorkContextStore.mockReturnValue(mockCtx)

      const projectTree = useProjectTree()
      projectTree.treeNodes.value = [{ key: 'p1', label: '项目1', type: 'project', is_leaf: true, children: [] }]
      projectTree.selectKey('nonexistent')

      expect(mockCtx.enterBatch).not.toHaveBeenCalled()
      expect(mockCtx.enterProject).not.toHaveBeenCalled()
    })
  })
})