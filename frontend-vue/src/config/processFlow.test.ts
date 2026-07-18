import { describe, it, expect } from 'vitest'
import {
  resolveStage,
  fixedStageByType,
  resolveEntityStage,
  getStageStatus,
  getFlowProgress,
  STAGE_MAP,
  FLOW_LINE_MAP,
  STAGE_LABEL_TO_KEY,
  PROCESS_STAGES,
  STAGES_CHRONOLOGICAL,
  STAGES_SIDEBAR_ORDER,
  hasAdminAccess,
} from './processFlow'
import type { ProcessStageKey, FlowLineId } from './processFlow'

/**
 * processFlow.ts 测试：核心工序流转配置
 *
 * 测试范围：
 * - resolveStage：工序解析（中文/英文键）
 * - fixedStageByType：实体类型固定工序映射
 * - resolveEntityStage：实体链接工序归一化
 * - getStageStatus：工序状态计算（completed/active/pending/skipped）
 * - getFlowProgress：流程进度百分比
 * - FLOW_LINE_MAP：多条主线流程配置
 * - STAGE_LABEL_TO_KEY：中文工序键映射
 */

describe('resolveStage', () => {
  it('英文键直接解析', () => {
    expect(resolveStage('procurement')?.key).toBe('procurement')
    expect(resolveStage('production')?.key).toBe('production')
    expect(resolveStage('shipping')?.key).toBe('shipping')
    expect(resolveStage('assets')?.key).toBe('assets')
  })

  it('中文键通过映射解析', () => {
    expect(resolveStage('采购')?.key).toBe('procurement')
    expect(resolveStage('采购下单')?.key).toBe('procurement')
    expect(resolveStage('来料检验')?.key).toBe('quality_incoming')
    expect(resolveStage('生产制造')?.key).toBe('production')
    expect(resolveStage('成品检验')?.key).toBe('quality_final')
    expect(resolveStage('发货')?.key).toBe('shipping')
    expect(resolveStage('安装调试')?.key).toBe('installation')
    expect(resolveStage('验收上线')?.key).toBe('acceptance')
    expect(resolveStage('签收入库')?.key).toBe('delivery-receipt')
    expect(resolveStage('资产管理')?.key).toBe('assets')
  })

  it('数据库实际英文阶段名解析', () => {
    expect(resolveStage('quality_incoming')?.key).toBe('quality_incoming')
    expect(resolveStage('quality_final')?.key).toBe('quality_final')
    expect(resolveStage('execution')?.key).toBe('procurement')
  })

  it('向后兼容：旧数据 quality 映射到 quality_incoming', () => {
    expect(resolveStage('quality')?.key).toBe('quality_incoming')
    expect(resolveStage('质检')?.key).toBe('quality_incoming')
    expect(resolveStage('质量检验')?.key).toBe('quality_incoming')
  })

  it('空键返回 undefined', () => {
    expect(resolveStage('')).toBeUndefined()
    expect(resolveStage(undefined as unknown as string)).toBeUndefined()
  })

  it('未知键返回 undefined', () => {
    expect(resolveStage('unknown_stage')).toBeUndefined()
    expect(resolveStage('未知工序')).toBeUndefined()
  })
})

describe('fixedStageByType', () => {
  it('实体类型固定工序映射', () => {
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

  it('可变工序实体类型返回 undefined', () => {
    expect(fixedStageByType('contract')).toBeUndefined()
    expect(fixedStageByType('sales_order')).toBeUndefined()
    expect(fixedStageByType('field_document')).toBeUndefined()
    expect(fixedStageByType('quality_inspection')).toBeUndefined()
    expect(fixedStageByType('project')).toBeUndefined()
    expect(fixedStageByType('goods_batch')).toBeUndefined()
  })
})

describe('resolveEntityStage', () => {
  it('优先使用实体类型固定工序', () => {
    // invoice/payment 恒属 assets，即使传入错误的 rawStage
    expect(resolveEntityStage('invoice', 'procurement')).toBe('assets')
    expect(resolveEntityStage('payment', 'shipping')).toBe('assets')
    expect(resolveEntityStage('purchase_order', 'production')).toBe('procurement')
    expect(resolveEntityStage('production_order', 'shipping')).toBe('production')
  })

  it('无固定工序时解析 rawStage', () => {
    expect(resolveEntityStage('contract', 'procurement')).toBe('procurement')
    expect(resolveEntityStage('sales_order', 'shipping')).toBe('shipping')
    expect(resolveEntityStage('quality_inspection', 'quality_incoming')).toBe('quality_incoming')
  })

  it('rawStage 无效时使用回退工序', () => {
    expect(resolveEntityStage('contract')).toBe('procurement')
    expect(resolveEntityStage('sales_order')).toBe('shipping')
    expect(resolveEntityStage('field_document')).toBe('delivery-receipt')
    expect(resolveEntityStage('quality_inspection')).toBe('quality_incoming')
    expect(resolveEntityStage('project')).toBe('procurement')
    expect(resolveEntityStage('goods_batch')).toBe('procurement')
  })

  it('未知实体类型返回 undefined', () => {
    expect(resolveEntityStage('unknown_entity')).toBeUndefined()
  })
})

describe('getStageStatus', () => {
  it('标准线：工序状态计算', () => {
    const flowLineId: FlowLineId = 'standard'
    
    // 当前在 procurement，后续工序 pending
    expect(getStageStatus('procurement', 'procurement', flowLineId)).toBe('active')
    expect(getStageStatus('quality_incoming', 'procurement', flowLineId)).toBe('pending')
    expect(getStageStatus('production', 'procurement', flowLineId)).toBe('pending')
    
    // 当前在 production，之前 completed
    expect(getStageStatus('procurement', 'production', flowLineId)).toBe('completed')
    expect(getStageStatus('quality_incoming', 'production', flowLineId)).toBe('completed')
    expect(getStageStatus('production', 'production', flowLineId)).toBe('active')
    expect(getStageStatus('quality_final', 'production', flowLineId)).toBe('pending')
    
    // 当前在 assets，所有之前 completed
    expect(getStageStatus('procurement', 'assets', flowLineId)).toBe('completed')
    expect(getStageStatus('shipping', 'assets', flowLineId)).toBe('completed')
    expect(getStageStatus('assets', 'assets', flowLineId)).toBe('active')
  })

  it('直发线：跳过工序返回 skipped', () => {
    const flowLineId: FlowLineId = 'direct-ship'
    
    // production 和 quality_final 被跳过
    expect(getStageStatus('production', 'procurement', flowLineId)).toBe('skipped')
    expect(getStageStatus('quality_final', 'procurement', flowLineId)).toBe('skipped')
    
    // 其他工序正常
    expect(getStageStatus('procurement', 'procurement', flowLineId)).toBe('active')
    expect(getStageStatus('quality_incoming', 'procurement', flowLineId)).toBe('pending')
    expect(getStageStatus('shipping', 'procurement', flowLineId)).toBe('pending')
  })

  it('纯服务线：跳过前置工序', () => {
    const flowLineId: FlowLineId = 'service-only'
    
    // 跳过 procurement/quality_incoming/production/quality_final/outbound/shipping
    expect(getStageStatus('procurement', 'installation', flowLineId)).toBe('skipped')
    expect(getStageStatus('production', 'installation', flowLineId)).toBe('skipped')
    expect(getStageStatus('shipping', 'installation', flowLineId)).toBe('skipped')
    
    // 包含的工序正常
    expect(getStageStatus('installation', 'installation', flowLineId)).toBe('active')
    expect(getStageStatus('acceptance', 'installation', flowLineId)).toBe('pending')
    expect(getStageStatus('assets', 'acceptance', flowLineId)).toBe('pending')
  })

  it('无效工序键返回 skipped（不在流程线中）或 pending（无法解析）', () => {
    // 'unknown' 不在 standard 线的 stages 数组中，返回 'skipped'
    expect(getStageStatus('unknown' as ProcessStageKey, 'procurement', 'standard')).toBe('skipped')
    // 'procurement' 在 standard 线中，但 currentStage 'unknown' 无法解析，返回 'pending'
    expect(getStageStatus('procurement', 'unknown' as ProcessStageKey, 'standard')).toBe('pending')
  })
})

describe('getFlowProgress', () => {
  it('标准线：进度百分比', () => {
    const flowLineId: FlowLineId = 'standard'
    
    // 10 步工序，每步 10%
    expect(getFlowProgress(flowLineId, 'procurement')).toBe(10)
    expect(getFlowProgress(flowLineId, 'quality_incoming')).toBe(20)
    expect(getFlowProgress(flowLineId, 'production')).toBe(30)
    expect(getFlowProgress(flowLineId, 'quality_final')).toBe(40)
    expect(getFlowProgress(flowLineId, 'outbound')).toBe(50)
    expect(getFlowProgress(flowLineId, 'shipping')).toBe(60)
    expect(getFlowProgress(flowLineId, 'installation')).toBe(70)
    expect(getFlowProgress(flowLineId, 'acceptance')).toBe(80)
    expect(getFlowProgress(flowLineId, 'delivery-receipt')).toBe(90)
    expect(getFlowProgress(flowLineId, 'assets')).toBe(100)
  })

  it('直发线：8 步工序', () => {
    const flowLineId: FlowLineId = 'direct-ship'
    
    // 8 步工序
    expect(getFlowProgress(flowLineId, 'procurement')).toBe(13) // Math.round(1/8 * 100) = 13
    expect(getFlowProgress(flowLineId, 'quality_incoming')).toBe(25) // Math.round(2/8 * 100) = 25
    expect(getFlowProgress(flowLineId, 'outbound')).toBe(38) // Math.round(3/8 * 100) = 38
    expect(getFlowProgress(flowLineId, 'shipping')).toBe(50)
    expect(getFlowProgress(flowLineId, 'assets')).toBe(100)
  })

  it('纯服务线：4 步工序', () => {
    const flowLineId: FlowLineId = 'service-only'
    
    // 4 步工序
    expect(getFlowProgress(flowLineId, 'installation')).toBe(25)
    expect(getFlowProgress(flowLineId, 'acceptance')).toBe(50)
    expect(getFlowProgress(flowLineId, 'delivery-receipt')).toBe(75)
    expect(getFlowProgress(flowLineId, 'assets')).toBe(100)
  })

  it('无效工序返回 0', () => {
    expect(getFlowProgress('standard', 'unknown' as ProcessStageKey)).toBe(0)
  })
})

describe('STAGE_MAP', () => {
  it('包含所有工序键', () => {
    const expectedKeys: ProcessStageKey[] = [
      'procurement', 'quality_incoming', 'production', 'quality_final',
      'outbound', 'shipping', 'installation', 'acceptance', 'delivery-receipt', 'assets'
    ]
    for (const key of expectedKeys) {
      expect(STAGE_MAP[key]).toBeDefined()
      expect(STAGE_MAP[key].key).toBe(key)
    }
  })

  it('工序属性完整', () => {
    const stage = STAGE_MAP['procurement']
    expect(stage.order).toBe(1)
    expect(stage.label).toBe('采购下单')
    expect(stage.shortLabel).toBe('采购')
    expect(stage.icon).toBe('🛒')
    expect(stage.color).toBe('#165DFF')
    expect(stage.route).toBe('purchase-orders')
    expect(stage.phase).toBe('supply')
    expect(stage.menuKey).toBe('purchase-orders')
  })
})

describe('STAGE_LABEL_TO_KEY', () => {
  it('中文键映射完整', () => {
    expect(STAGE_LABEL_TO_KEY['采购']).toBe('procurement')
    expect(STAGE_LABEL_TO_KEY['来料检验']).toBe('quality_incoming')
    expect(STAGE_LABEL_TO_KEY['生产']).toBe('production')
    expect(STAGE_LABEL_TO_KEY['成品检验']).toBe('quality_final')
    expect(STAGE_LABEL_TO_KEY['出库']).toBe('outbound')
    expect(STAGE_LABEL_TO_KEY['发货']).toBe('shipping')
    expect(STAGE_LABEL_TO_KEY['安装']).toBe('installation')
    expect(STAGE_LABEL_TO_KEY['验收']).toBe('acceptance')
    expect(STAGE_LABEL_TO_KEY['签收']).toBe('delivery-receipt')
    expect(STAGE_LABEL_TO_KEY['资产']).toBe('assets')
  })

  it('数据库英文键映射', () => {
    expect(STAGE_LABEL_TO_KEY['quality_incoming']).toBe('quality_incoming')
    expect(STAGE_LABEL_TO_KEY['quality_final']).toBe('quality_final')
    expect(STAGE_LABEL_TO_KEY['execution']).toBe('procurement')
  })

  it('向后兼容映射', () => {
    expect(STAGE_LABEL_TO_KEY['quality']).toBe('quality_incoming')
    expect(STAGE_LABEL_TO_KEY['质检']).toBe('quality_incoming')
  })
})

describe('PROCESS_STAGES', () => {
  it('包含 10 个工序', () => {
    expect(PROCESS_STAGES.length).toBe(10)
  })

  it('工序顺序正确', () => {
    for (let i = 0; i < PROCESS_STAGES.length; i++) {
      expect(PROCESS_STAGES[i].order).toBe(i + 1)
    }
  })
})

describe('STAGES_CHRONOLOGICAL', () => {
  it('按时间正序排列', () => {
    for (let i = 0; i < STAGES_CHRONOLOGICAL.length - 1; i++) {
      expect(STAGES_CHRONOLOGICAL[i].order).toBeLessThan(STAGES_CHRONOLOGICAL[i + 1].order)
    }
  })
})

describe('STAGES_SIDEBAR_ORDER', () => {
  it('按时间倒序排列', () => {
    for (let i = 0; i < STAGES_SIDEBAR_ORDER.length - 1; i++) {
      expect(STAGES_SIDEBAR_ORDER[i].order).toBeGreaterThan(STAGES_SIDEBAR_ORDER[i + 1].order)
    }
  })
})

describe('FLOW_LINE_MAP', () => {
  it('包含三条主线', () => {
    expect(FLOW_LINE_MAP['standard']).toBeDefined()
    expect(FLOW_LINE_MAP['direct-ship']).toBeDefined()
    expect(FLOW_LINE_MAP['service-only']).toBeDefined()
  })

  it('标准线包含 10 步工序', () => {
    expect(FLOW_LINE_MAP['standard'].stages.length).toBe(10)
  })

  it('直发线跳过 production 和 quality_final', () => {
    const line = FLOW_LINE_MAP['direct-ship']
    expect(line.stages).not.toContain('production')
    expect(line.stages).not.toContain('quality_final')
    expect(line.skipped?.some(s => s.key === 'production')).toBe(true)
    expect(line.skipped?.some(s => s.key === 'quality_final')).toBe(true)
  })

  it('纯服务线仅包含后 4 步', () => {
    const line = FLOW_LINE_MAP['service-only']
    expect(line.stages).toEqual(['installation', 'acceptance', 'delivery-receipt', 'assets'])
    expect(line.skipped?.length).toBe(6)
  })
})

describe('工序阶段分组', () => {
  it('supply 阶段包含前 5 步', () => {
    const supplyStages = PROCESS_STAGES.filter(s => s.phase === 'supply')
    expect(supplyStages.length).toBe(5)
    expect(supplyStages.map(s => s.key)).toEqual([
      'procurement', 'quality_incoming', 'production', 'quality_final', 'outbound'
    ])
  })

  it('delivery 阶段包含中间 3 步', () => {
    const deliveryStages = PROCESS_STAGES.filter(s => s.phase === 'delivery')
    expect(deliveryStages.length).toBe(3)
    expect(deliveryStages.map(s => s.key)).toEqual(['shipping', 'installation', 'acceptance'])
  })

  it('close 阶段包含后 2 步', () => {
    const closeStages = PROCESS_STAGES.filter(s => s.phase === 'close')
    expect(closeStages.length).toBe(2)
    expect(closeStages.map(s => s.key)).toEqual(['delivery-receipt', 'assets'])
  })
})