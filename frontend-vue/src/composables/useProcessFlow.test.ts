import { describe, expect, it, vi, beforeEach, afterEach } from 'vitest'
import { setActivePinia, createPinia } from 'pinia'

vi.mock('@/api/project', () => ({
  listProjects: vi.fn(),
  listBatches: vi.fn(),
}))

vi.mock('@/config/processFlow', () => ({
  FLOW_LINES: [
    { id: 'standard', name: '标准线'},
    { id: 'direct-ship', name: '直发线'},
  ],
  FLOW_LINE_MAP: {
    standard: { id: 'standard', name: '标准线', stages: ['procurement', 'production'] },
    'direct-ship': { id: 'direct-ship', name: '直发线', stages: ['procurement', 'outbound'] },
  },
  STAGE_MAP: {
    procurement: { key: 'procurement', order: 1, label: '采购'},
    production: { key: 'production', order: 2, label: '生产'},
    outbound: { key: 'outbound', order: 3, label: '出库'},
  },
  loadFlowPreferences: vi.fn(() => ({
    activeFlowLineId: 'standard',
    trackerMode: 'project',
    selectedProjectId: '',
    selectedBatchId: '',
  })),
  saveFlowPreferences: vi.fn(),
  getStageStatus: vi.fn((stageKey: string) => {
    if (stageKey === 'procurement') return 'completed'
    return 'pending'
  }),
  getFlowProgress: vi.fn(() => 30),
}))

describe('useProcessFlow', () => {
  beforeEach(() => {
    vi.clearAllMocks()
    setActivePinia(createPinia())
  })

  afterEach(() => {
    vi.clearAllMocks()
  })

  describe('初始化状态', () => {
    it('默认初始状态正确', async () => {
      const { listProjects, listBatches } = await import('@/api/project')
      listProjects.mockResolvedValue({ data: { items: [], total: 0 } } as any)
      listBatches.mockResolvedValue({ data: { items: [], total: 0 } } as any)

      const { useProcessFlow } = await import('./useProcessFlow')
      const flow = useProcessFlow()

      // useProcessFlow 首次调用会触发 bootstrap 自动加载，等待其完成后再断言
      await flow.loadTrackerData()

      expect(flow.loading.value).toBe(false)
      expect(flow.projects.value).toEqual([])
      expect(flow.batches.value).toEqual([])
      expect(flow.activeFlowLine.value).toBeDefined()
    })

    it('trackerContext 在无数据时返回默认值', async () => {
      const { useProcessFlow } = await import('./useProcessFlow')
      const flow = useProcessFlow()

      const ctx = flow.trackerContext.value
      expect(ctx.mode).toBe('project')
      expect(ctx.label).toBe('暂无项目')
      expect(ctx.flowLineId).toBe('standard')
    })
  })

  describe('loadTrackerData', () => {
    it('加载成功后填充项目和批次数据', async () => {
      const { listProjects, listBatches } = await import('@/api/project')
      listProjects.mockResolvedValue({
        data: {
          items: [
            { id: 'p1', code: 'PRJ001', name: '项目一', customer: '客户A', flow_line_id: 'standard', status: 'executing', current_stage: 'procurement', root_correlation_id: 'corr-p1' },
          ],
          total: 1,
        },
      } as any)
      listBatches.mockResolvedValue({
        data: {
          items: [
            { id: 'b1', lot_no: 'LOT001', material_name: '物料A', project_id: 'p1', project_name: '项目一', flow_line_id: 'standard', current_stage: 'production', correlation_id: 'corr-b1' },
          ],
          total: 1,
        },
      } as any)

      const { useProcessFlow } = await import('./useProcessFlow')
      const flow = useProcessFlow()

      await flow.loadTrackerData()

      expect(listProjects).toHaveBeenCalled()
      expect(listBatches).toHaveBeenCalled()
      expect(flow.projects.value).toHaveLength(1)
      expect(flow.projects.value[0].id).toBe('p1')
      expect(flow.projects.value[0].code).toBe('PRJ001')
      expect(flow.projects.value[0].customer).toBe('客户A')
      expect(flow.batches.value).toHaveLength(1)
      expect(flow.batches.value[0].lotNo).toBe('LOT001')
      expect(flow.batches.value[0].materialName).toBe('物料A')
    })

    it('API 失败时返回空数组', async () => {
      const { listProjects, listBatches } = await import('@/api/project')
      listProjects.mockRejectedValue(new Error('API error'))
      listBatches.mockRejectedValue(new Error('API error'))

      const { useProcessFlow } = await import('./useProcessFlow')
      const flow = useProcessFlow()

      await flow.loadTrackerData()

      expect(flow.projects.value).toEqual([])
      expect(flow.batches.value).toEqual([])
      expect(flow.loading.value).toBe(false)
    })

    it('自动选择第一个项目', async () => {
      const { listProjects, listBatches } = await import('@/api/project')
      const { saveFlowPreferences } = await import('@/config/processFlow')
      listProjects.mockResolvedValue({
        data: {
          items: [
            { id: 'p1', code: 'PRJ001', name: '项目一', customer: '客户A', flow_line_id: 'standard', status: 'executing', current_stage: 'procurement', root_correlation_id: 'corr-p1' },
            { id: 'p2', code: 'PRJ002', name: '项目二', customer: '客户B', flow_line_id: 'standard', status: 'planning', current_stage: 'procurement', root_correlation_id: 'corr-p2' },
          ],
          total: 2,
        },
      } as any)
      listBatches.mockResolvedValue({ data: { items: [], total: 0 } } as any)

      const { useProcessFlow } = await import('./useProcessFlow')
      const flow = useProcessFlow()
      // 重置偏好以避免前序测试遗留的 selectedProjectId/selectedBatchId 导致跳过自动选择
      flow.prefs.value.selectedProjectId = ''
      flow.prefs.value.selectedBatchId = ''

      await flow.loadTrackerData()

      expect(saveFlowPreferences).toHaveBeenCalled()
      expect(flow.selectedProject.value?.id).toBe('p1')
    })

    it('自动选择第一个批次', async () => {
      const { listProjects, listBatches } = await import('@/api/project')
      const { saveFlowPreferences } = await import('@/config/processFlow')
      listProjects.mockResolvedValue({ data: { items: [], total: 0 } } as any)
      listBatches.mockResolvedValue({
        data: {
          items: [
            { id: 'b1', lot_no: 'LOT001', material_name: '物料A', project_id: 'p1', project_name: '项目一', flow_line_id: 'standard', current_stage: 'production', correlation_id: 'corr-b1' },
          ],
          total: 1,
        },
      } as any)

      const { useProcessFlow } = await import('./useProcessFlow')
      const flow = useProcessFlow()
      // 重置偏好以避免前序测试遗留的 selectedProjectId/selectedBatchId 导致跳过自动选择
      flow.prefs.value.selectedProjectId = ''
      flow.prefs.value.selectedBatchId = ''

      await flow.loadTrackerData()

      expect(saveFlowPreferences).toHaveBeenCalled()
      expect(flow.selectedBatch.value?.id).toBe('b1')
    })
  })

  describe('trackerContext', () => {
    it('project 模式下返回项目上下文', async () => {
      const { listProjects, listBatches } = await import('@/api/project')
      listProjects.mockResolvedValue({
        data: {
          items: [
            { id: 'p1', code: 'PRJ001', name: '项目一', customer: '客户A', flow_line_id: 'standard', status: 'executing', current_stage: 'production', root_correlation_id: 'corr-p1' },
          ],
          total: 1,
        },
      } as any)
      listBatches.mockResolvedValue({ data: { items: [], total: 0 } } as any)

      const { useProcessFlow } = await import('./useProcessFlow')
      const flow = useProcessFlow()

      await flow.loadTrackerData()

      const ctx = flow.trackerContext.value
      expect(ctx.mode).toBe('project')
      expect(ctx.id).toBe('p1')
      expect(ctx.label).toBe('项目一')
      expect(ctx.code).toBe('PRJ001')
      expect(ctx.status).toBe('executing')
      expect(ctx.currentStage).toBe('production')
    })

    it('batch 模式下返回批次上下文', async () => {
      const { listProjects, listBatches } = await import('@/api/project')
      listProjects.mockResolvedValue({ data: { items: [], total: 0 } } as any)
      listBatches.mockResolvedValue({
        data: {
          items: [
            { id: 'b1', lot_no: 'LOT001', material_name: '物料A', project_id: 'p1', project_name: '项目一', flow_line_id: 'standard', current_stage: 'procurement', correlation_id: 'corr-b1' },
          ],
          total: 1,
        },
      } as any)

      const { useProcessFlow } = await import('./useProcessFlow')
      const flow = useProcessFlow()

      await flow.loadTrackerData()
      flow.setTrackerMode('batch')

      const ctx = flow.trackerContext.value
      expect(ctx.mode).toBe('batch')
      expect(ctx.id).toBe('b1')
      expect(ctx.label).toBe('物料A')
      expect(ctx.code).toBe('LOT001')
    })

    it('batch 模式无批次时返回默认值', async () => {
      const { listProjects, listBatches } = await import('@/api/project')
      listProjects.mockResolvedValue({ data: { items: [], total: 0 } } as any)
      listBatches.mockResolvedValue({ data: { items: [], total: 0 } } as any)

      const { useProcessFlow } = await import('./useProcessFlow')
      const flow = useProcessFlow()

      await flow.loadTrackerData()
      flow.setTrackerMode('batch')

      const ctx = flow.trackerContext.value
      expect(ctx.mode).toBe('batch')
      expect(ctx.label).toBe('暂无批次')
    })
  })

  describe('偏好设置操作', () => {
    it('setFlowLine 更新 activeFlowLineId', async () => {
      const { saveFlowPreferences } = await import('@/config/processFlow')

      const { useProcessFlow } = await import('./useProcessFlow')
      const flow = useProcessFlow()

      flow.setFlowLine('direct-ship')

      expect(saveFlowPreferences).toHaveBeenCalled()
      expect(flow.activeFlowLine.value?.id).toBe('direct-ship')
    })

    it('setTrackerMode 更新 trackerMode', async () => {
      const { saveFlowPreferences } = await import('@/config/processFlow')

      const { useProcessFlow } = await import('./useProcessFlow')
      const flow = useProcessFlow()

      flow.setTrackerMode('batch')

      expect(saveFlowPreferences).toHaveBeenCalled()
    })

    it('setSelectedProject 更新 selectedProjectId', async () => {
      const { saveFlowPreferences } = await import('@/config/processFlow')

      const { useProcessFlow } = await import('./useProcessFlow')
      const flow = useProcessFlow()

      flow.setSelectedProject('p123')

      expect(saveFlowPreferences).toHaveBeenCalled()
    })

    it('setSelectedBatch 更新 selectedBatchId', async () => {
      const { saveFlowPreferences } = await import('@/config/processFlow')

      const { useProcessFlow } = await import('./useProcessFlow')
      const flow = useProcessFlow()

      flow.setSelectedBatch('b123')

      expect(saveFlowPreferences).toHaveBeenCalled()
    })

    it('reloadPrefs 重新加载偏好设置', async () => {
      const { loadFlowPreferences } = await import('@/config/processFlow')
      loadFlowPreferences.mockReturnValue({
        activeFlowLineId: 'direct-ship',
        trackerMode: 'batch',
        selectedProjectId: 'p1',
        selectedBatchId: 'b1',
      })

      const { useProcessFlow } = await import('./useProcessFlow')
      const flow = useProcessFlow()

      flow.reloadPrefs()

      expect(loadFlowPreferences).toHaveBeenCalled()
    })
  })

  describe('跟踪器数据', () => {
    it('getTrackerStages 返回当前流程的工序列表', async () => {
      const { listProjects, listBatches } = await import('@/api/project')
      listProjects.mockResolvedValue({
        data: {
          items: [
            { id: 'p1', code: 'PRJ001', name: '项目一', customer: '客户A', flow_line_id: 'standard', status: 'executing', current_stage: 'production', root_correlation_id: 'corr-p1' },
          ],
          total: 1,
        },
      } as any)
      listBatches.mockResolvedValue({ data: { items: [], total: 0 } } as any)

      const { useProcessFlow } = await import('./useProcessFlow')
      const flow = useProcessFlow()

      await flow.loadTrackerData()

      const stages = flow.getTrackerStages()
      expect(stages).toBeDefined()
      expect(Array.isArray(stages)).toBe(true)
    })

    it('getTrackerProgress 返回进度百分比', async () => {
      const { useProcessFlow } = await import('./useProcessFlow')
      const flow = useProcessFlow()

      const progress = flow.getTrackerProgress()
      expect(typeof progress).toBe('number')
      expect(progress).toBe(30)
    })
  })

  describe('数据转换', () => {
    it('loadTrackerData 正确转换项目字段', async () => {
      const { listProjects, listBatches } = await import('@/api/project')
      listProjects.mockResolvedValue({
        data: {
          items: [
            { id: 'p1', code: 'PRJ001', name: '项目一', customer: '客户A', flow_line_id: 'standard', status: 'executing', current_stage: 'production', root_correlation_id: 'corr-p1' },
          ],
          total: 1,
        },
      } as any)
      listBatches.mockResolvedValue({ data: { items: [], total: 0 } } as any)

      const { useProcessFlow } = await import('./useProcessFlow')
      const flow = useProcessFlow()

      await flow.loadTrackerData()

      const project = flow.projects.value[0]
      expect(project.id).toBe('p1')
      expect(project.code).toBe('PRJ001')
      expect(project.customer).toBe('客户A')
      expect(project.flowLineId).toBe('standard')
      expect(project.correlationId).toBe('corr-p1')
    })

    it('loadTrackerData 正确转换批次字段', async () => {
      const { listProjects, listBatches } = await import('@/api/project')
      listProjects.mockResolvedValue({ data: { items: [], total: 0 } } as any)
      listBatches.mockResolvedValue({
        data: {
          items: [
            { id: 'b1', lot_no: 'LOT001', material_name: '物料A', project_id: 'p1', project_name: '项目一', flow_line_id: 'standard', current_stage: 'production', correlation_id: 'corr-b1' },
          ],
          total: 1,
        },
      } as any)

      const { useProcessFlow } = await import('./useProcessFlow')
      const flow = useProcessFlow()

      await flow.loadTrackerData()

      const batch = flow.batches.value[0]
      expect(batch.id).toBe('b1')
      expect(batch.lotNo).toBe('LOT001')
      expect(batch.materialName).toBe('物料A')
      expect(batch.projectId).toBe('p1')
      expect(batch.correlationId).toBe('corr-b1')
    })
  })
})