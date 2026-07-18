import { describe, expect, it, vi, beforeEach, afterEach } from 'vitest'
import { setActivePinia, createPinia } from 'pinia'

vi.mock('@/stores/workContext', () => ({
  useWorkContextStore: vi.fn(() => ({
    mode: 'global',
    project_id: undefined,
    project_code: undefined,
    batch_id: undefined,
    correlation_id: undefined,
    label: '全局视图',
    flow_line_id: undefined,
    current_stage: undefined,
    isScoped: false,
    scopeParams: {},
  })),
}))

describe('useWorkScope', () => {
  beforeEach(() => {
    vi.clearAllMocks()
    setActivePinia(createPinia())
  })

  afterEach(() => {
    vi.clearAllMocks()
  })

  describe('初始化状态', () => {
    it('默认初始状态正确', async () => {
      const { useWorkScope } = await import('./useWorkScope')
      const scope = useWorkScope()

      expect(scope.isScoped.value).toBe(false)
      expect(scope.scopeParams.value).toEqual({})
      expect(scope.label.value).toBe('全局视图')
    })

    it('返回 ctx 引用', async () => {
      const { useWorkScope } = await import('./useWorkScope')
      const scope = useWorkScope()

      expect(scope.ctx).toBeDefined()
    })
  })

  describe('有 scope 时的状态', () => {
    it('isScoped 为 true', async () => {
      const { useWorkContextStore } = await import('@/stores/workContext')
      useWorkContextStore.mockReturnValue({
        mode: 'project',
        project_id: 'proj-1',
        project_code: 'PRJ001',
        batch_id: undefined,
        correlation_id: 'corr-1',
        label: 'PRJ001 · 项目A',
        isScoped: true,
        scopeParams: { project_id: 'proj-1', project_code: 'PRJ001', correlation_id: 'corr-1' },
      })

      const { useWorkScope } = await import('./useWorkScope')
      const scope = useWorkScope()

      expect(scope.isScoped.value).toBe(true)
      expect(scope.scopeParams.value).toEqual({ project_id: 'proj-1', project_code: 'PRJ001', correlation_id: 'corr-1' })
      expect(scope.label.value).toBe('PRJ001 · 项目A')
    })

    it('scopeParams 包含项目和批次信息', async () => {
      const { useWorkContextStore } = await import('@/stores/workContext')
      useWorkContextStore.mockReturnValue({
        mode: 'batch',
        project_id: 'project-abc',
        batch_id: 'batch-xyz',
        correlation_id: 'corr-abc',
        label: 'LOT001 · 物料X',
        isScoped: true,
        scopeParams: { project_id: 'project-abc', batch_id: 'batch-xyz', correlation_id: 'corr-abc' },
      })

      const { useWorkScope } = await import('./useWorkScope')
      const scope = useWorkScope()

      expect(scope.scopeParams.value).toHaveProperty('project_id', 'project-abc')
      expect(scope.scopeParams.value).toHaveProperty('batch_id', 'batch-xyz')
    })
  })

  describe('业务场景', () => {
    it('项目详情页 - 获取项目 scope', async () => {
      const { useWorkContextStore } = await import('@/stores/workContext')
      useWorkContextStore.mockReturnValue({
        mode: 'project',
        project_id: 'proj-123',
        project_code: 'PRJ123',
        label: 'PRJ123 · 智能工厂项目',
        isScoped: true,
        scopeParams: { project_id: 'proj-123', project_code: 'PRJ123' },
      })

      const { useWorkScope } = await import('./useWorkScope')
      const scope = useWorkScope()

      expect(scope.isScoped.value).toBe(true)
      expect(scope.scopeParams.value.project_id).toBe('proj-123')
      expect(scope.label.value).toBe('PRJ123 · 智能工厂项目')
    })

    it('批次详情页 - 获取批次 scope', async () => {
      const { useWorkContextStore } = await import('@/stores/workContext')
      useWorkContextStore.mockReturnValue({
        mode: 'batch',
        project_id: 'proj-1',
        batch_id: 'batch-001',
        label: 'LOT-2024-001 · 物料A',
        isScoped: true,
        scopeParams: { project_id: 'proj-1', batch_id: 'batch-001' },
      })

      const { useWorkScope } = await import('./useWorkScope')
      const scope = useWorkScope()

      expect(scope.scopeParams.value.batch_id).toBe('batch-001')
    })

    it('全局视图 - 无 scope', async () => {
      const { useWorkContextStore } = await import('@/stores/workContext')
      useWorkContextStore.mockReturnValue({
        mode: 'global',
        label: '全局视图',
        isScoped: false,
        scopeParams: {},
      })

      const { useWorkScope } = await import('./useWorkScope')
      const scope = useWorkScope()

      expect(scope.isScoped.value).toBe(false)
      expect(scope.scopeParams.value).toEqual({})
    })
  })
})
