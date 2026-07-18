import { describe, it, expect, beforeEach, vi } from 'vitest'
import {
  resolveStage,
  getStageStatus,
  getFlowProgress,
  loadFlowPreferences,
  saveFlowPreferences,
  DEFAULT_FLOW_PREFERENCES,
  PROCESS_STAGES,
  STAGE_MAP,
  FLOW_LINE_MAP,
  buildNavSections,
  resolveEntityStage,
  fixedStageByType,
  type ProcessStageKey,
  type FlowLineId,
  type StageStatus,
} from './processFlow'

/**
 * processFlow.ts 测试：工序流程核心配置（V2.0 十步工序）
 *
 * 测试范围：
 * - resolveStage：工序解析
 * - getStageStatus：工序状态计算
 * - getFlowProgress：进度百分比计算
 * - loadFlowPreferences/saveFlowPreferences：偏好设置持久化
 * - buildNavSections：导航结构构建
 * - resolveEntityStage/fixedStageByType：实体工序映射
 *
 * 这些是业务关键流程的核心逻辑，涉及多工序流转和状态判断。
 */

describe('resolveStage', () => {
  describe('通过 key 解析', () => {
    it('解析有效工序 key', () => {
      const stages: ProcessStageKey[] = [
        'procurement', 'quality_incoming', 'production', 'quality_final', 'outbound',
        'shipping', 'installation', 'acceptance', 'delivery-receipt', 'assets',
      ]
      for (const key of stages) {
        const stage = resolveStage(key)
        expect(stage).toBeDefined()
        expect(stage?.key).toBe(key)
      }
    })

    it('解析无效 key 返回 undefined', () => {
      expect(resolveStage('invalid')).toBeUndefined()
      expect(resolveStage('')).toBeUndefined()
    })
  })

  describe('通过标签解析', () => {
    it('解析中文标签', () => {
      expect(resolveStage('采购')?.key).toBe('procurement')
      expect(resolveStage('采购下单')?.key).toBe('procurement')
      expect(resolveStage('来料检验')?.key).toBe('quality_incoming')
      expect(resolveStage('来料检')?.key).toBe('quality_incoming')
      expect(resolveStage('生产')?.key).toBe('production')
      expect(resolveStage('生产制造')?.key).toBe('production')
      expect(resolveStage('成品检验')?.key).toBe('quality_final')
      expect(resolveStage('成品检')?.key).toBe('quality_final')
      expect(resolveStage('质检')?.key).toBe('quality_incoming')
      expect(resolveStage('质量检验')?.key).toBe('quality_incoming')
      expect(resolveStage('出库')?.key).toBe('outbound')
      expect(resolveStage('出库备运')?.key).toBe('outbound')
      expect(resolveStage('发货')?.key).toBe('shipping')
      expect(resolveStage('物流发货')?.key).toBe('shipping')
      expect(resolveStage('签收')?.key).toBe('delivery-receipt')
      expect(resolveStage('签收入库')?.key).toBe('delivery-receipt')
      expect(resolveStage('安装')?.key).toBe('installation')
      expect(resolveStage('安装调试')?.key).toBe('installation')
      expect(resolveStage('验收')?.key).toBe('acceptance')
      expect(resolveStage('验收上线')?.key).toBe('acceptance')
      expect(resolveStage('资产')?.key).toBe('assets')
      expect(resolveStage('资产管理')?.key).toBe('assets')
    })

    it('向后兼容旧 quality 标签', () => {
      expect(resolveStage('quality')?.key).toBe('quality_incoming')
    })

    it('无效标签返回 undefined', () => {
      expect(resolveStage('未知工序')).toBeUndefined()
    })
  })

  describe('优先级', () => {
    it('key 优先于标签', () => {
      const stage = resolveStage('quality_incoming')
      expect(stage?.key).toBe('quality_incoming')
    })
  })
})

describe('getStageStatus', () => {
  describe('标准制造交付线', () => {
    const flowLineId: FlowLineId = 'standard'

    it('当前工序为 active', () => {
      expect(getStageStatus('production', 'production', flowLineId)).toBe('active')
      expect(getStageStatus('quality_incoming', 'quality_incoming', flowLineId)).toBe('active')
      expect(getStageStatus('quality_final', 'quality_final', flowLineId)).toBe('active')
    })

    it('已完成工序为 completed', () => {
      expect(getStageStatus('procurement', 'production', flowLineId)).toBe('completed')
      expect(getStageStatus('quality_incoming', 'production', flowLineId)).toBe('completed')
      expect(getStageStatus('production', 'quality_final', flowLineId)).toBe('completed')
      expect(getStageStatus('procurement', 'assets', flowLineId)).toBe('completed')
    })

    it('未到达工序为 pending', () => {
      expect(getStageStatus('quality_final', 'procurement', flowLineId)).toBe('pending')
      expect(getStageStatus('assets', 'production', flowLineId)).toBe('pending')
    })

    it('最后工序完成时全部为 completed', () => {
      expect(getStageStatus('procurement', 'assets', flowLineId)).toBe('completed')
      expect(getStageStatus('production', 'assets', flowLineId)).toBe('completed')
      expect(getStageStatus('quality_incoming', 'assets', flowLineId)).toBe('completed')
      expect(getStageStatus('quality_final', 'assets', flowLineId)).toBe('completed')
      expect(getStageStatus('assets', 'assets', flowLineId)).toBe('active')
    })
  })

  describe('直发调拨线', () => {
    const flowLineId: FlowLineId = 'direct-ship'

    it('跳过的工序为 skipped', () => {
      expect(getStageStatus('production', 'procurement', flowLineId)).toBe('skipped')
      expect(getStageStatus('production', 'quality_incoming', flowLineId)).toBe('skipped')
      expect(getStageStatus('production', 'assets', flowLineId)).toBe('skipped')
      expect(getStageStatus('quality_final', 'procurement', flowLineId)).toBe('skipped')
    })

    it('包含的工序正常计算状态', () => {
      expect(getStageStatus('procurement', 'quality_incoming', flowLineId)).toBe('completed')
      expect(getStageStatus('quality_incoming', 'quality_incoming', flowLineId)).toBe('active')
      expect(getStageStatus('shipping', 'quality_incoming', flowLineId)).toBe('pending')
    })
  })

  describe('纯服务上线线', () => {
    const flowLineId: FlowLineId = 'service-only'

    it('跳过大部分工序', () => {
      expect(getStageStatus('procurement', 'installation', flowLineId)).toBe('skipped')
      expect(getStageStatus('production', 'installation', flowLineId)).toBe('skipped')
      expect(getStageStatus('quality_incoming', 'installation', flowLineId)).toBe('skipped')
      expect(getStageStatus('quality_final', 'installation', flowLineId)).toBe('skipped')
      expect(getStageStatus('outbound', 'installation', flowLineId)).toBe('skipped')
      expect(getStageStatus('shipping', 'installation', flowLineId)).toBe('skipped')
    })

    it('包含的工序正常计算', () => {
      expect(getStageStatus('installation', 'installation', flowLineId)).toBe('active')
      expect(getStageStatus('acceptance', 'installation', flowLineId)).toBe('pending')
      expect(getStageStatus('installation', 'acceptance', flowLineId)).toBe('completed')
      expect(getStageStatus('delivery-receipt', 'acceptance', flowLineId)).toBe('pending')
    })
  })

  describe('边界情况', () => {
    it('无效工序 key 返回 pending', () => {
      expect(getStageStatus('invalid' as ProcessStageKey, 'production', 'standard')).toBe('pending')
      expect(getStageStatus('production', 'invalid' as ProcessStageKey, 'standard')).toBe('pending')
    })

    it('无效流程线返回 pending', () => {
      expect(getStageStatus('production', 'production', 'invalid' as FlowLineId)).toBe('pending')
    })
  })
})

describe('getFlowProgress', () => {
  describe('标准制造交付线', () => {
    const flowLineId: FlowLineId = 'standard'
    const totalStages = 10

    it('第一工序进度 10%', () => {
      expect(getFlowProgress(flowLineId, 'procurement')).toBe(Math.round((1 / totalStages) * 100))
    })

    it('中间工序进度递增', () => {
      expect(getFlowProgress(flowLineId, 'quality_incoming')).toBe(Math.round((2 / totalStages) * 100))
      expect(getFlowProgress(flowLineId, 'production')).toBe(Math.round((3 / totalStages) * 100))
      expect(getFlowProgress(flowLineId, 'quality_final')).toBe(Math.round((4 / totalStages) * 100))
      expect(getFlowProgress(flowLineId, 'outbound')).toBe(Math.round((5 / totalStages) * 100))
      expect(getFlowProgress(flowLineId, 'shipping')).toBe(Math.round((6 / totalStages) * 100))
      expect(getFlowProgress(flowLineId, 'installation')).toBe(Math.round((7 / totalStages) * 100))
      expect(getFlowProgress(flowLineId, 'acceptance')).toBe(Math.round((8 / totalStages) * 100))
      expect(getFlowProgress(flowLineId, 'delivery-receipt')).toBe(Math.round((9 / totalStages) * 100))
    })

    it('最后工序进度 100%', () => {
      expect(getFlowProgress(flowLineId, 'assets')).toBe(100)
    })
  })

  describe('直发调拨线', () => {
    const flowLineId: FlowLineId = 'direct-ship'
    const totalStages = 8

    it('按实际工序数计算进度', () => {
      expect(getFlowProgress(flowLineId, 'procurement')).toBe(Math.round((1 / totalStages) * 100))
      expect(getFlowProgress(flowLineId, 'quality_incoming')).toBe(Math.round((2 / totalStages) * 100))
      expect(getFlowProgress(flowLineId, 'assets')).toBe(100)
    })
  })

  describe('纯服务上线线', () => {
    const flowLineId: FlowLineId = 'service-only'
    const totalStages = 4

    it('仅计算包含的工序', () => {
      expect(getFlowProgress(flowLineId, 'installation')).toBe(Math.round((1 / totalStages) * 100))
      expect(getFlowProgress(flowLineId, 'acceptance')).toBe(Math.round((2 / totalStages) * 100))
      expect(getFlowProgress(flowLineId, 'delivery-receipt')).toBe(Math.round((3 / totalStages) * 100))
      expect(getFlowProgress(flowLineId, 'assets')).toBe(100)
    })
  })

  describe('无效输入', () => {
    it('无效工序返回 0', () => {
      expect(getFlowProgress('standard', 'invalid' as ProcessStageKey)).toBe(0)
    })

    it('无效流程线返回 0', () => {
      expect(getFlowProgress('invalid' as FlowLineId, 'procurement')).toBe(0)
    })
  })
})

describe('loadFlowPreferences', () => {
  beforeEach(() => {
    localStorage.clear()
    vi.clearAllMocks()
  })

  it('无存储时返回默认值', () => {
    const prefs = loadFlowPreferences()
    expect(prefs).toEqual(DEFAULT_FLOW_PREFERENCES)
  })

  it('解析有效存储', () => {
    const stored = {
      activeFlowLineId: 'direct-ship',
      trackerMode: 'batch',
      selectedProjectId: 'PRJ123',
      selectedBatchId: 'BAT456',
    }
    localStorage.setItem('mfg-flow-preferences', JSON.stringify(stored))
    const prefs = loadFlowPreferences()
    expect(prefs).toEqual(stored)
  })

  it('部分存储合并默认值', () => {
    const stored = { activeFlowLineId: 'service-only' }
    localStorage.setItem('mfg-flow-preferences', JSON.stringify(stored))
    const prefs = loadFlowPreferences()
    expect(prefs.activeFlowLineId).toBe('service-only')
    expect(prefs.trackerMode).toBe(DEFAULT_FLOW_PREFERENCES.trackerMode)
    expect(prefs.selectedProjectId).toBe(DEFAULT_FLOW_PREFERENCES.selectedProjectId)
  })

  it('无效 JSON 返回默认值', () => {
    localStorage.setItem('mfg-flow-preferences', 'invalid-json')
    const prefs = loadFlowPreferences()
    expect(prefs).toEqual(DEFAULT_FLOW_PREFERENCES)
  })

  it('解析错误返回默认值', () => {
    localStorage.setItem('mfg-flow-preferences', '{malformed}')
    const prefs = loadFlowPreferences()
    expect(prefs).toEqual(DEFAULT_FLOW_PREFERENCES)
  })
})

describe('saveFlowPreferences', () => {
  beforeEach(() => {
    localStorage.clear()
    vi.clearAllMocks()
  })

  it('保存完整偏好', () => {
    const prefs = {
      activeFlowLineId: 'direct-ship',
      trackerMode: 'batch',
      selectedProjectId: 'PRJ123',
      selectedBatchId: 'BAT456',
    }
    saveFlowPreferences(prefs)
    const stored = JSON.parse(localStorage.getItem('mfg-flow-preferences') || '')
    expect(stored).toEqual(prefs)
  })

  it('保存后可正确加载', () => {
    const prefs = {
      activeFlowLineId: 'service-only',
      trackerMode: 'project',
      selectedProjectId: 'PRJ789',
      selectedBatchId: '',
    }
    saveFlowPreferences(prefs)
    const loaded = loadFlowPreferences()
    expect(loaded).toEqual(prefs)
  })
})

describe('buildNavSections', () => {
  it('返回非空导航结构', () => {
    const sections = buildNavSections()
    expect(sections.length).toBeGreaterThan(0)
  })

  it('包含仪表盘入口', () => {
    const sections = buildNavSections()
    const dashboard = sections.find(s => s.key === 'dashboard')
    expect(dashboard).toBeDefined()
    expect(dashboard?.type).toBe('item')
    expect(dashboard?.label).toBe('智能驾驶舱')
  })

  it('包含全链路工序分组', () => {
    const sections = buildNavSections()
    const processGroup = sections.find(s => s.key === 'nav-group-business')
    expect(processGroup).toBeDefined()
    expect(processGroup?.type).toBe('group')
    expect(processGroup?.label).toBe('全链路工序')
    expect(processGroup?.children?.length).toBeGreaterThan(0)
  })

  it('工序按倒序排列（侧栏显示）', () => {
    const sections = buildNavSections()
    const processGroup = sections.find(s => s.key === 'nav-group-business')
    const children = processGroup?.children || []
    const firstStage = children[0]
    expect(firstStage?.key).toBeDefined()
    expect(firstStage?.key).toContain('assets')
  })

  it('包含所有主要工序分组', () => {
    const sections = buildNavSections()
    const processGroup = sections.find(s => s.key === 'nav-group-business')
    const children = processGroup?.children || []
    const keys = children.map(c => c.key)
    expect(keys).toContain('assets-group')
    expect(keys).toContain('delivery-receipt-group')
    expect(keys).toContain('acceptance-group')
    expect(keys).toContain('installation-group')
    expect(keys).toContain('shipping-group')
    expect(keys).toContain('outbound-group')
    expect(keys).toContain('quality-group')
    expect(keys).toContain('production-group')
    expect(keys).toContain('procurement-group')
  })

  it('包含协同支撑分组', () => {
    const sections = buildNavSections()
    const supportGroup = sections.find(s => s.key === 'nav-group-support')
    expect(supportGroup).toBeDefined()
    expect(supportGroup?.type).toBe('group')
    expect(supportGroup?.children?.length).toBeGreaterThan(0)
  })

  it('包含系统分组', () => {
    const sections = buildNavSections()
    const systemGroup = sections.find(s => s.key === 'nav-group-system')
    expect(systemGroup).toBeDefined()
    expect(systemGroup?.type).toBe('group')
  })

  it('包含分隔线', () => {
    const sections = buildNavSections()
    const dividers = sections.filter(s => s.type === 'divider')
    expect(dividers.length).toBeGreaterThan(0)
  })
})

describe('PROCESS_STAGES 常量', () => {
  it('包含 10 个工序', () => {
    expect(PROCESS_STAGES.length).toBe(10)
  })

  it('工序按 order 递增', () => {
    for (let i = 1; i < PROCESS_STAGES.length; i++) {
      expect(PROCESS_STAGES[i].order).toBeGreaterThan(PROCESS_STAGES[i - 1].order)
    }
  })

  it('每个工序有完整属性', () => {
    for (const stage of PROCESS_STAGES) {
      expect(stage.key).toBeDefined()
      expect(stage.order).toBeGreaterThan(0)
      expect(stage.label).toBeDefined()
      expect(stage.shortLabel).toBeDefined()
      expect(stage.icon).toBeDefined()
      expect(stage.color).toBeDefined()
      expect(stage.route).toBeDefined()
      expect(stage.description).toBeDefined()
      expect(stage.hint).toBeDefined()
      expect(stage.phase).toBeDefined()
      expect(stage.menuKey).toBeDefined()
    }
  })

  it('phase 分类正确', () => {
    const supplyStages = PROCESS_STAGES.filter(s => s.phase === 'supply')
    const deliveryStages = PROCESS_STAGES.filter(s => s.phase === 'delivery')
    const closeStages = PROCESS_STAGES.filter(s => s.phase === 'close')
    expect(supplyStages.length).toBe(5)
    expect(deliveryStages.length).toBe(3)
    expect(closeStages.length).toBe(2)
  })
})

describe('STAGE_MAP 常量', () => {
  it('包含所有工序 key', () => {
    const keys: ProcessStageKey[] = [
      'procurement', 'quality_incoming', 'production', 'quality_final', 'outbound',
      'shipping', 'installation', 'acceptance', 'delivery-receipt', 'assets',
    ]
    for (const key of keys) {
      expect(STAGE_MAP[key]).toBeDefined()
      expect(STAGE_MAP[key].key).toBe(key)
    }
  })
})

describe('FLOW_LINE_MAP 常量', () => {
  it('包含三条主线', () => {
    expect(FLOW_LINE_MAP['standard']).toBeDefined()
    expect(FLOW_LINE_MAP['direct-ship']).toBeDefined()
    expect(FLOW_LINE_MAP['service-only']).toBeDefined()
  })

  it('标准线包含全部 10 个工序', () => {
    expect(FLOW_LINE_MAP['standard'].stages.length).toBe(10)
  })

  it('直发线跳过生产和成品检验', () => {
    expect(FLOW_LINE_MAP['direct-ship'].stages).not.toContain('production')
    expect(FLOW_LINE_MAP['direct-ship'].stages).not.toContain('quality_final')
    expect(FLOW_LINE_MAP['direct-ship'].skipped?.some(s => s.key === 'production')).toBe(true)
    expect(FLOW_LINE_MAP['direct-ship'].skipped?.some(s => s.key === 'quality_final')).toBe(true)
  })

  it('纯服务线包含 4 个工序', () => {
    expect(FLOW_LINE_MAP['service-only'].stages.length).toBe(4)
    expect(FLOW_LINE_MAP['service-only'].stages).toEqual(['installation', 'acceptance', 'delivery-receipt', 'assets'])
  })
})

describe('fixedStageByType', () => {
  it('固定工序实体类型返回正确工序', () => {
    expect(fixedStageByType('purchase_order')).toBe('procurement')
    expect(fixedStageByType('production_order')).toBe('production')
    expect(fixedStageByType('outbound_order')).toBe('outbound')
    expect(fixedStageByType('shipment')).toBe('shipping')
    expect(fixedStageByType('delivery_receipt')).toBe('delivery-receipt')
    expect(fixedStageByType('installation')).toBe('installation')
    expect(fixedStageByType('acceptance')).toBe('acceptance')
    expect(fixedStageByType('asset')).toBe('assets')
    expect(fixedStageByType('invoice')).toBe('assets')
    expect(fixedStageByType('payment')).toBe('assets')
  })

  it('非固定工序类型返回 undefined', () => {
    expect(fixedStageByType('contract')).toBeUndefined()
    expect(fixedStageByType('sales_order')).toBeUndefined()
    expect(fixedStageByType('quality_inspection')).toBeUndefined()
  })
})

describe('resolveEntityStage', () => {
  it('固定工序类型优先使用固定映射', () => {
    expect(resolveEntityStage('invoice', 'procurement')).toBe('assets')
    expect(resolveEntityStage('payment', 'shipping')).toBe('assets')
    expect(resolveEntityStage('purchase_order', 'quality_incoming')).toBe('procurement')
  })

  it('可变工序类型使用 rawStage 解析', () => {
    expect(resolveEntityStage('contract', 'procurement')).toBe('procurement')
    expect(resolveEntityStage('sales_order', 'shipping')).toBe('shipping')
    expect(resolveEntityStage('quality_inspection', 'quality_incoming')).toBe('quality_incoming')
  })

  it('无 rawStage 时使用回退映射', () => {
    expect(resolveEntityStage('contract')).toBe('procurement')
    expect(resolveEntityStage('sales_order')).toBe('shipping')
    expect(resolveEntityStage('field_document')).toBe('delivery-receipt')
    expect(resolveEntityStage('quality_inspection')).toBe('quality_incoming')
    expect(resolveEntityStage('project')).toBe('procurement')
    expect(resolveEntityStage('goods_batch')).toBe('procurement')
  })
})
