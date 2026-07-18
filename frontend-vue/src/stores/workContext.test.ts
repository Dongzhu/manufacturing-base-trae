import { describe, it, expect, vi, beforeEach } from 'vitest'
import { createPinia, setActivePinia } from 'pinia'
import { useWorkContextStore } from './workContext'

/**
 * workContext.ts 测试：工作上下文状态管理
 *
 * 测试范围：
 * - load：localStorage 解析与容错
 * - enterGlobal / enterProject / enterBatch：状态切换
 * - scopeParams：查询参数生成
 * - bannerText：UI 文案生成
 * - stageHint：工序提示生成
 * - persist：状态持久化
 */

const STORAGE_KEY = 'mfg-work-context'

const mockLocalStorage = () => {
  let store: Record<string, string> = {}
  return {
    getItem: vi.fn((key: string) => store[key] ?? null),
    setItem: vi.fn((key: string, value: string) => { store[key] = value }),
    removeItem: vi.fn((key: string) => { delete store[key] }),
    clear: () => { store = {} },
    getStore: () => store,
  }
}

let localStorageMock: ReturnType<typeof mockLocalStorage>

// Mock processFlow module
vi.mock('@/config/processFlow', () => ({
  FLOW_LINE_MAP: {
    standard: { id: 'standard', name: '标准线', stages: ['procurement', 'quality_incoming', 'production', 'quality_final', 'outbound', 'shipping', 'installation', 'acceptance', 'delivery-receipt', 'assets'] },
    'direct-ship': { id: 'direct-ship', name: '直发线', stages: ['procurement', 'quality_incoming', 'outbound', 'shipping', 'installation', 'acceptance', 'delivery-receipt', 'assets'] },
    'service-only': { id: 'service-only', name: '纯服务线', stages: ['installation', 'acceptance', 'delivery-receipt', 'assets'] },
  },
  STAGE_MAP: {
    procurement: { key: 'procurement', label: '采购下单' },
    quality_incoming: { key: 'quality_incoming', label: '来料检验' },
    production: { key: 'production', label: '生产制造' },
    quality_final: { key: 'quality_final', label: '成品检验' },
    outbound: { key: 'outbound', label: '出库备运' },
    shipping: { key: 'shipping', label: '物流发货' },
    installation: { key: 'installation', label: '安装调试' },
    acceptance: { key: 'acceptance', label: '验收上线' },
    'delivery-receipt': { key: 'delivery-receipt', label: '交付签收' },
    assets: { key: 'assets', label: '资产管理' },
  },
  resolveStage: (key: string) => {
    const map: Record<string, { key: string; label: string } | undefined> = {
      procurement: { key: 'procurement', label: '采购下单'},
      quality_incoming: { key: 'quality_incoming', label: '来料检验'},
      production: { key: 'production', label: '生产制造'},
      quality_final: { key: 'quality_final', label: '成品检验'},
      outbound: { key: 'outbound', label: '出库备运'},
      shipping: { key: 'shipping', label: '物流发货'},
      installation: { key: 'installation', label: '安装调试'},
      acceptance: { key: 'acceptance', label: '验收上线'},
      'delivery-receipt': { key: 'delivery-receipt', label: '签收入库'},
      assets: { key: 'assets', label: '资产管理'},
    }
    return map[key]
  },
}))

describe('useWorkContextStore', () => {
  beforeEach(() => {
    vi.clearAllMocks()
    localStorageMock = mockLocalStorage()
    vi.stubGlobal('localStorage', localStorageMock)
    setActivePinia(createPinia())
  })

  describe('load 默认值', () => {
    it('返回全局视图默认值', () => {
      const store = useWorkContextStore()
      expect(store.mode).toBe('global')
      expect(store.label).toBe('')
      expect(store.project_id).toBeUndefined()
      expect(store.batch_id).toBeUndefined()
    })

    it('无存储数据时返回默认值', () => {
      localStorageMock.getItem.mockReturnValue(null)
      setActivePinia(createPinia())
      const store = useWorkContextStore()
      expect(store.mode).toBe('global')
    })

    it('无效 JSON 返回默认值', () => {
      localStorageMock.getStore()[STORAGE_KEY] = 'not-valid-json'
      setActivePinia(createPinia())
      const store = useWorkContextStore()
      expect(store.mode).toBe('global')
    })

    it('部分数据合并默认值', () => {
      localStorageMock.getStore()[STORAGE_KEY] = JSON.stringify({ mode: 'project', project_id: 'p-123' })
      setActivePinia(createPinia())
      const store = useWorkContextStore()
      expect(store.mode).toBe('project')
      expect(store.project_id).toBe('p-123')
      expect(store.label).toBeUndefined() // 未设置，load 不合并默认值
    })
  })

  describe('isScoped', () => {
    it('global 模式返回 false', () => {
      const store = useWorkContextStore()
      expect(store.isScoped).toBe(false)
    })

    it('project 模式返回 true', () => {
      const store = useWorkContextStore()
      store.enterProject({ id: 'p-1', code: 'P001', name: '项目', root_correlation_id: 'corr-1', flow_line_id: 'standard', current_stage: 'procurement' })
      expect(store.isScoped).toBe(true)
    })

    it('batch 模式返回 true', () => {
      const store = useWorkContextStore()
      store.enterBatch({ id: 'b-1', lot_no: 'LOT001', material_name: '物料', project_id: 'p-1', flow_line_id: 'standard', current_stage: 'production', correlation_id: 'corr-1' })
      expect(store.isScoped).toBe(true)
    })
  })

  describe('scopeParams', () => {
    it('global 模式返回空对象', () => {
      const store = useWorkContextStore()
      expect(store.scopeParams).toEqual({})
    })

    it('project 模式包含项目参数', () => {
      const store = useWorkContextStore()
      store.enterProject({ id: 'p-123', code: 'PRJ001', name: '测试项目', root_correlation_id: 'corr-abc', flow_line_id: 'standard', current_stage: 'procurement' })
      expect(store.scopeParams).toEqual({
        project_id: 'p-123',
        correlation_id: 'corr-abc',
      })
    })

    it('batch 模式包含批次参数', () => {
      const store = useWorkContextStore()
      store.enterBatch({ id: 'b-456', lot_no: 'LOT456', material_name: '钢材', project_id: 'p-123', flow_line_id: 'standard', current_stage: 'production', correlation_id: 'corr-xyz' })
      expect(store.scopeParams).toEqual({
        batch_id: 'b-456',
        correlation_id: 'corr-xyz',
      })
    })
  })

  describe('bannerText', () => {
    it('global 模式返回全局模式文案', () => {
      const store = useWorkContextStore()
      expect(store.bannerText).toBe('全局模式')
    })

    it('project 模式返回项目文案', () => {
      const store = useWorkContextStore()
      store.enterProject({ id: 'p-1', code: 'PRJ001', name: '测试项目', root_correlation_id: 'c-1', flow_line_id: 'standard', current_stage: 'procurement' })
      expect(store.bannerText).toBe('当前项目：PRJ001 · 测试项目')
    })

    it('batch 模式返回批次文案', () => {
      const store = useWorkContextStore()
      store.enterBatch({ id: 'b-1', lot_no: 'LOT2024', material_name: '铝合金', project_id: 'p-1', flow_line_id: 'standard', current_stage: 'production', correlation_id: 'c-1' })
      expect(store.bannerText).toBe('当前批次：LOT2024 · 铝合金')
    })
  })

  describe('enterGlobal', () => {
    it('重置为全局视图', () => {
      const store = useWorkContextStore()
      store.enterProject({ id: 'p-1', code: 'P', name: '项目', root_correlation_id: 'c', flow_line_id: 'standard', current_stage: 'procurement' })
      expect(store.isScoped).toBe(true)

      store.enterGlobal()
      expect(store.mode).toBe('global')
      expect(store.isScoped).toBe(false)
      expect(store.project_id).toBe('p-1') // enterGlobal 仅覆盖 GLOBAL_WORK_SCOPE 中的字段
      expect(store.batch_id).toBeUndefined()
      expect(store.label).toBe('')
    })

    it('调用 persist', () => {
      const store = useWorkContextStore()
      store.enterGlobal()
      expect(localStorageMock.setItem).toHaveBeenCalled()
    })
  })

  describe('enterProject', () => {
    it('设置项目上下文', () => {
      const store = useWorkContextStore()
      store.enterProject({
        id: 'proj-999',
        code: 'P2024001',
        name: '某大型项目',
        root_correlation_id: 'root-corr-123',
        flow_line_id: 'standard',
        current_stage: 'production',
      })

      expect(store.mode).toBe('project')
      expect(store.project_id).toBe('proj-999')
      expect(store.project_code).toBe('P2024001')
      expect(store.correlation_id).toBe('root-corr-123')
      expect(store.label).toBe('P2024001 · 某大型项目')
      expect(store.flow_line_id).toBe('standard')
      expect(store.current_stage).toBe('production')
      expect(store.batch_id).toBeUndefined()
    })

    it('调用 persist', () => {
      const store = useWorkContextStore()
      store.enterProject({
        id: 'p-1', code: 'P', name: '项目', root_correlation_id: 'c', flow_line_id: 'standard', current_stage: 'procurement',
      })
      expect(localStorageMock.setItem).toHaveBeenCalledWith(STORAGE_KEY, expect.any(String))
    })
  })

  describe('enterBatch', () => {
    it('设置批次上下文', () => {
      const store = useWorkContextStore()
      store.enterBatch({
        id: 'batch-888',
        lot_no: 'LOT20240601',
        material_name: '特种钢材',
        project_id: 'proj-999',
        flow_line_id: 'direct-ship',
        current_stage: 'quality_incoming',
        correlation_id: 'batch-corr-456',
      })

      expect(store.mode).toBe('batch')
      expect(store.batch_id).toBe('batch-888')
      expect(store.project_id).toBe('proj-999')
      expect(store.correlation_id).toBe('batch-corr-456')
      expect(store.label).toBe('LOT20240601 · 特种钢材')
      expect(store.flow_line_id).toBe('direct-ship')
      expect(store.current_stage).toBe('quality_incoming')
    })

    it('调用 persist', () => {
      const store = useWorkContextStore()
      store.enterBatch({
        id: 'b-1', lot_no: 'L', material_name: 'M', project_id: 'p-1', flow_line_id: 'standard', current_stage: 'procurement', correlation_id: 'c',
      })
      expect(localStorageMock.setItem).toHaveBeenCalled()
    })
  })

  describe('stageHint', () => {
    it('无 current_stage 返回空字符串', () => {
      const store = useWorkContextStore()
      expect(store.stageHint()).toBe('')
    })

    it('有 current_stage 和 flow_line_id 返回提示', () => {
      const store = useWorkContextStore()
      store.enterProject({
        id: 'p-1', code: 'P', name: '项目', root_correlation_id: 'c', flow_line_id: 'standard', current_stage: 'procurement',
      })
      expect(store.stageHint()).toBe('标准线 · 当前工序：采购下单')
    })

    it('无 flow_line_id 只显示工序', () => {
      const store = useWorkContextStore()
      store.enterProject({
        id: 'p-1', code: 'P', name: '项目', root_correlation_id: 'c', flow_line_id: undefined as unknown as string, current_stage: 'production',
      })
      expect(store.stageHint()).toBe(' · 当前工序：生产制造')
    })
  })

  describe('persist', () => {
    it('保存当前状态到 localStorage', () => {
      const store = useWorkContextStore()
      store.enterProject({
        id: 'p-save', code: 'SAVE', name: '保存测试', root_correlation_id: 'c-save', flow_line_id: 'standard', current_stage: 'procurement',
      })

      const savedCall = vi.mocked(localStorageMock.setItem).mock.calls.find(
        call => call[0] === STORAGE_KEY
      )
      expect(savedCall).toBeDefined()
      const savedState = JSON.parse(savedCall![1] as string)
      expect(savedState.mode).toBe('project')
      expect(savedState.label).toBe('SAVE · 保存测试')
    })
  })
})
