/**
 * bomStudio 数据一致性测试
 *
 * 覆盖：isBOMConsistent、ensureBOMConsistency、三级联动
 */
import { describe, it, expect, vi, beforeEach } from 'vitest'
import { createPinia, setActivePinia } from 'pinia'
import { useBomStudioStore } from '@/stores/bomStudio'

vi.mock('@/api/bom-scope', () => ({
  bomScopeAPI: {
    listProjectOptions: vi.fn().mockResolvedValue({ data: { items: [] } }),
    getProjectBOMsTree: vi.fn(),
    getBOMItemTree: vi.fn().mockResolvedValue({ data: null }),
  },
}))

vi.mock('@/api/bom-safety', () => ({
  bomSafetyApi: {
    createSandbox: vi.fn(),
    commitSandbox: vi.fn(),
    rollbackSandbox: vi.fn(),
  },
}))

const sampleTree = {
  project: { id: 'proj-1', name: '测试项目' },
  total_boms: 3,
  roots: [
    {
      bom: { id: 'proj-1', bom_no: 'P-1', project: { id: 'proj-1', name: '测试项目' } },
      level: 'project' as const,
      item_count: 0,
      subsystem_count: 1,
      has_children: true,
      children: [
        {
          bom: { id: 'batch-1', bom_no: 'B-1', batch: { lot_no: 'LOT-001' } },
          level: 'batch' as const,
          item_count: 0,
          subsystem_count: 1,
          has_children: true,
          children: [
            {
              bom: { id: 'prod-1', bom_no: 'PR-1', product: { name: '产品甲' } },
              level: 'product' as const,
              item_count: 5,
              subsystem_count: 0,
              has_children: false,
              children: [],
            },
          ],
        },
      ],
    },
  ],
}

describe('bomStudio 数据一致性', () => {
  beforeEach(() => {
    setActivePinia(createPinia())
  })

  it('空状态下 isBOMConsistent 返回 true', () => {
    const store = useBomStudioStore()
    expect(store.isBOMConsistent).toBe(true)
  })

  it('当前 BOM 属于当前项目时返回 true', () => {
    const store = useBomStudioStore()
    store.currentProjectId = 'proj-1'
    store.currentBomId = 'prod-1'
    store.scope = 'product'
    store.projectBOMTree = sampleTree as any

    expect(store.isBOMConsistent).toBe(true)
  })

  it('当前 BOM 不属于当前项目时返回 false', () => {
    const store = useBomStudioStore()
    store.currentProjectId = 'proj-2'
    store.currentBomId = 'prod-1'
    store.scope = 'product'
    store.projectBOMTree = sampleTree as any

    expect(store.isBOMConsistent).toBe(false)
  })

  it('ensureBOMConsistency 在不一致时重置选择', () => {
    const store = useBomStudioStore()
    store.currentProjectId = 'proj-2'
    store.currentBomId = 'prod-1'
    store.scope = 'product'
    store.selectedItemId = 'item-1'
    store.selectedNodeId = 'node-1'
    store.breadcrumb = [{ id: 'prod-1', label: 'P-1', level: 'product' }]
    store.projectBOMTree = sampleTree as any

    store.ensureBOMConsistency()

    expect(store.currentBomId).toBeNull()
    expect(store.scope).toBe('project')
    expect(store.selectedItemId).toBeNull()
    expect(store.selectedNodeId).toBeNull()
    expect(store.breadcrumb).toEqual([])
  })

  it('ensureBOMConsistency 在一致时不修改状态', () => {
    const store = useBomStudioStore()
    store.currentProjectId = 'proj-1'
    store.currentBomId = 'prod-1'
    store.scope = 'product'
    store.projectBOMTree = sampleTree as any

    store.ensureBOMConsistency()

    expect(store.currentBomId).toBe('prod-1')
    expect(store.scope).toBe('product')
  })
})

describe('bomStudio 三级联动 getters', () => {
  beforeEach(() => {
    setActivePinia(createPinia())
  })

  it('batchesForCurrentProject 返回当前项目下的所有批次', () => {
    const store = useBomStudioStore()
    store.currentProjectId = 'proj-1'
    store.projectBOMTree = sampleTree as any

    const batches = store.batchesForCurrentProject
    expect(batches).toHaveLength(1)
    expect(batches[0].bom.id).toBe('batch-1')
  })

  it('productsForCurrentBatch 返回当前批次下的所有产品', () => {
    const store = useBomStudioStore()
    store.currentProjectId = 'proj-1'
    store.currentBomId = 'batch-1'
    store.scope = 'batch'
    store.projectBOMTree = sampleTree as any

    const products = store.productsForCurrentBatch
    expect(products).toHaveLength(1)
    expect(products[0].bom.id).toBe('prod-1')
  })

  it('currentBatchNode 在 product 作用域下返回父批次', () => {
    const store = useBomStudioStore()
    store.currentProjectId = 'proj-1'
    store.currentBomId = 'prod-1'
    store.scope = 'product'
    store.projectBOMTree = sampleTree as any

    expect(store.currentBatchNode?.bom.id).toBe('batch-1')
  })

  it('currentProductNode 在 product 作用域下返回当前产品', () => {
    const store = useBomStudioStore()
    store.currentProjectId = 'proj-1'
    store.currentBomId = 'prod-1'
    store.scope = 'product'
    store.projectBOMTree = sampleTree as any

    expect(store.currentProductNode?.bom.id).toBe('prod-1')
  })
})
