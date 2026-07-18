import { describe, it, expect } from 'vitest'
import {
  ENTITY_TYPE_LABELS,
  EVENT_TYPE_LABELS,
  formatEntityType,
  formatEventType,
  formatStatus,
  formatStageKey,
  formatTraceNodeLabel,
  formatTraceNodeType,
  formatInspectionType,
  INSPECTION_TYPE_LABELS,
  INSPECTION_TYPE_OPTIONS,
  formatFileFormat,
  formatUnit,
  formatTransactionType,
  formatFileCategory,
  formatFileSize,
  formatHealthStatus,
  formatRole,
  formatLinkCode,
  FILE_FORMAT_LABELS,
  UNIT_LABELS,
  TRANSACTION_TYPE_LABELS,
  FILE_CATEGORY_LABELS,
  HEALTH_STATUS_LABELS,
  ROLE_LABELS,
} from './displayLabels'

describe('formatEntityType', () => {
  it('已知类型返回中文名称', () => {
    expect(formatEntityType('purchase_order')).toBe('采购订单')
    expect(formatEntityType('production_order')).toBe('生产工单')
    expect(formatEntityType('quality_inspection')).toBe('质量检验')
    expect(formatEntityType('shipment')).toBe('物流发货')
    expect(formatEntityType('invoice')).toBe('财务发票')
    expect(formatEntityType('contract')).toBe('合同')
  })

  it('inspection 和 quality_inspection 都映射为"质量检验"', () => {
    expect(formatEntityType('inspection')).toBe('质量检验')
    expect(formatEntityType('quality_inspection')).toBe('质量检验')
  })

  it('未知类型返回原始值', () => {
    expect(formatEntityType('unknown_type')).toBe('unknown_type')
  })

  it('空值返回"—"', () => {
    expect(formatEntityType('')).toBe('—')
    expect(formatEntityType(undefined as any)).toBe('—')
  })
})

describe('formatEventType', () => {
  it('已知点号事件返回中文描述', () => {
    expect(formatEventType('purchase.created')).toBe('采购单已创建')
    expect(formatEventType('purchase.approve')).toBe('采购单已审批')
    expect(formatEventType('production.start')).toBe('生产已开工')
    expect(formatEventType('shipment.delivered')).toBe('已签收')
    expect(formatEventType('invoice.paid')).toBe('发票已付款')
  })

  it('split/merge 事件返回中文', () => {
    expect(formatEventType('split')).toBe('批次拆分')
    expect(formatEventType('merge')).toBe('批次合并')
  })

  it('已知点号事件返回 EVENT_TYPE_LABELS 值', () => {
    expect(formatEventType('purchase.receive')).toBe('采购单已收货')
    expect(formatEventType('production.complete')).toBe('生产已完工')
    expect(formatEventType('shipment.created')).toBe('发货单已创建')
  })

  it('未知点号事件按"模块+动作"组装（回退路径）', () => {
    // outbound.pack 不在 EVENT_TYPE_LABELS，走 MODULE_LABELS + ACTION_LABELS 回退
    expect(formatEventType('outbound.pack')).toBe('出库单已打包')
    expect(formatEventType('invoice.sent')).toBe('发票已发送')
  })

  it('未知模块的点号事件回退', () => {
    // 未知模块 + 未知动作 → 最终回退到原始值
    expect(formatEventType('unknown.action')).toBe('unknown.action')
  })

  it('下划线后端事件 PURCHASE_ORDER_* 解析', () => {
    // TRACE_EVENT_LABELS 优先匹配
    expect(formatEventType('PURCHASE_ORDER_shipped')).toBe('采购单确认发货')
    // PURCHASE_ORDER_close 不在 TRACE_EVENT_LABELS（有 closed），走下划线解析
    expect(formatEventType('PURCHASE_ORDER_close')).toBe('采购单已关闭')
  })

  it('下划线后端事件 PRODUCTION_ORDER_* 解析', () => {
    // PRODUCTION_ORDER_complete 不在 TRACE_EVENT_LABELS（有 completed），走下划线解析
    expect(formatEventType('PRODUCTION_ORDER_complete')).toBe('生产工单已完工')
  })

  it('下划线后端事件 SHIPMENT_* 解析', () => {
    // TRACE_EVENT_LABELS 优先匹配
    expect(formatEventType('SHIPMENT_delivered')).toBe('发货单已签收')
  })

  it('下划线后端事件 QUALITY_INSPECTION_* 解析', () => {
    // QUALITY_INSPECTION_submit 不在 TRACE_EVENT_LABELS，走下划线解析
    expect(formatEventType('QUALITY_INSPECTION_submit')).toBe('质量检验已提交')
  })

  it('INVENTORY_ 事件解析', () => {
    // TRACE_EVENT_LABELS 优先匹配
    expect(formatEventType('INVENTORY_receipt')).toBe('物料入库登记')
  })

  it('WORKFLOW_ 事件解析', () => {
    const result = formatEventType('WORKFLOW_approval_step1')
    expect(result).toContain('流程：')
  })

  it('空值返回"—"', () => {
    expect(formatEventType('')).toBe('—')
  })

  it('纯动作事件（无点号无下划线）返回动作标签', () => {
    expect(formatEventType('approve')).toBe('已审批')
    expect(formatEventType('reject')).toBe('已驳回')
  })

  it('完全未知的事件返回原始值', () => {
    expect(formatEventType('totally_unknown')).toBe('totally_unknown')
  })
})

describe('formatStatus', () => {
  it('已知采购订单状态返回中文', () => {
    expect(formatStatus('draft')).toBe('草稿')
    expect(formatStatus('submitted')).toBe('已提交')
    expect(formatStatus('approved')).toBe('已审批')
    expect(formatStatus('rejected')).toBe('已驳回')
    expect(formatStatus('shipped')).toBe('已发货')
  })

  it('通用状态返回中文', () => {
    expect(formatStatus('pass')).toBe('合格')
    expect(formatStatus('fail')).toBe('不合格')
    expect(formatStatus('pending')).toBe('待检')
    expect(formatStatus('active')).toBe('活跃')
    expect(formatStatus('inactive')).toBe('停用')
    expect(formatStatus('completed')).toBe('已完成')
    expect(formatStatus('overdue')).toBe('逾期')
    expect(formatStatus('paid')).toBe('已付款')
  })

  it('未知状态返回原始值', () => {
    expect(formatStatus('unknown_status')).toBe('unknown_status')
  })

  it('空值返回"—"', () => {
    expect(formatStatus('')).toBe('—')
  })
})

describe('formatStageKey', () => {
  it('已知阶段 key 返回中文标签', () => {
    const result = formatStageKey('procurement')
    expect(typeof result).toBe('string')
    expect(result.length).toBeGreaterThan(0)
  })

  it('未知阶段 key 返回原始值', () => {
    expect(formatStageKey('unknown_stage')).toBe('unknown_stage')
  })
})

describe('formatTraceNodeLabel', () => {
  it('空值返回"—"', () => {
    expect(formatTraceNodeLabel('')).toBe('—')
  })

  it('TraceID 返回"链路起点"', () => {
    expect(formatTraceNodeLabel('TraceID')).toBe('链路起点')
    expect(formatTraceNodeLabel('链路起点')).toBe('链路起点')
  })

  it('"暂无关联节点"原样返回', () => {
    expect(formatTraceNodeLabel('暂无关联节点')).toBe('暂无关联节点')
  })

  it('"单号 (状态)"格式解析为"单号 · 状态"', () => {
    const result = formatTraceNodeLabel('PO-2024-001 (draft)')
    expect(result).toBe('PO-2024-001 · 草稿')
  })

  it('"单号 (unknown_status)"中未知状态原样保留', () => {
    const result = formatTraceNodeLabel('PO-2024-001 (xyz)')
    expect(result).toBe('PO-2024-001 · xyz')
  })

  it('已知事件类型返回事件描述', () => {
    expect(formatTraceNodeLabel('purchase.created')).toBe('采购单已创建')
  })

  it('其他文本按事件类型格式化', () => {
    expect(formatTraceNodeLabel('approve')).toBe('已审批')
  })
})

describe('formatTraceNodeType', () => {
  it('与 formatEntityType 行为一致', () => {
    expect(formatTraceNodeType('purchase_order')).toBe('采购订单')
    expect(formatTraceNodeType('shipment')).toBe('物流发货')
  })

  it('空值返回"—"', () => {
    expect(formatTraceNodeType('')).toBe('—')
  })
})

describe('formatInspectionType', () => {
  it('已知检验类型返回中文', () => {
    expect(formatInspectionType('IQC')).toBe('来料检验')
    expect(formatInspectionType('IPQC')).toBe('过程检验')
    expect(formatInspectionType('FQC')).toBe('成品检验')
    expect(formatInspectionType('OQC')).toBe('出货检验')
  })

  it('未知类型返回原始值', () => {
    expect(formatInspectionType('UNKNOWN')).toBe('UNKNOWN')
  })

  it('空值返回"—"', () => {
    expect(formatInspectionType('')).toBe('—')
  })

  it('INSPECTION_TYPE_OPTIONS 包含全部 4 种类型', () => {
    expect(INSPECTION_TYPE_OPTIONS).toHaveLength(4)
    const values = INSPECTION_TYPE_OPTIONS.map((o) => o.value)
    expect(values).toEqual(['IQC', 'IPQC', 'FQC', 'OQC'])
  })
})

describe('formatFileFormat', () => {
  it('已知格式返回中文', () => {
    expect(formatFileFormat('json')).toBe('结构化数据')
    expect(formatFileFormat('csv')).toBe('表格数据')
    expect(formatFileFormat('xlsx')).toBe('电子表格工作簿')
    expect(formatFileFormat('pdf')).toBe('版式文档')
    expect(formatFileFormat('html')).toBe('网页报告')
  })

  it('大写格式也能识别', () => {
    expect(formatFileFormat('PDF')).toBe('版式文档')
    expect(formatFileFormat('JSON')).toBe('结构化数据')
  })

  it('图片格式返回"图片"', () => {
    expect(formatFileFormat('png')).toBe('图片')
    expect(formatFileFormat('jpg')).toBe('图片')
    expect(formatFileFormat('jpeg')).toBe('图片')
  })

  it('未知格式返回原始值', () => {
    expect(formatFileFormat('unknown')).toBe('unknown')
  })

  it('空值返回"—"', () => {
    expect(formatFileFormat('')).toBe('—')
  })
})

describe('formatUnit', () => {
  it('已知单位返回中文', () => {
    expect(formatUnit('pcs')).toBe('件')
    expect(formatUnit('kg')).toBe('千克')
    expect(formatUnit('m')).toBe('米')
    expect(formatUnit('L')).toBe('升')
    expect(formatUnit('set')).toBe('套')
    expect(formatUnit('box')).toBe('箱')
  })

  it('pc 与 pcs 都映射为"件"', () => {
    expect(formatUnit('pc')).toBe('件')
    expect(formatUnit('pcs')).toBe('件')
  })

  it('未知单位返回原始值', () => {
    expect(formatUnit('unknown')).toBe('unknown')
  })

  it('空值返回"—"', () => {
    expect(formatUnit('')).toBe('—')
  })
})

describe('formatTransactionType', () => {
  it('receipt 返回"入库"', () => {
    expect(formatTransactionType('receipt')).toBe('入库')
  })

  it('issue 返回"出库"', () => {
    expect(formatTransactionType('issue')).toBe('出库')
  })

  it('未知类型返回原始值', () => {
    expect(formatTransactionType('unknown')).toBe('unknown')
  })

  it('空值返回"—"', () => {
    expect(formatTransactionType('')).toBe('—')
  })
})

describe('formatFileCategory', () => {
  it('已知分类返回中文', () => {
    expect(formatFileCategory('attachment')).toBe('附件')
    expect(formatFileCategory('original_report')).toBe('原始报告')
    expect(formatFileCategory('report')).toBe('报告')
    expect(formatFileCategory('backup')).toBe('备份')
    expect(formatFileCategory('photo')).toBe('照片')
    expect(formatFileCategory('certificate')).toBe('证书')
  })

  it('未知分类返回原始值', () => {
    expect(formatFileCategory('unknown')).toBe('unknown')
  })

  it('空值返回"—"', () => {
    expect(formatFileCategory('')).toBe('—')
  })
})

describe('formatFileSize', () => {
  it('0 或负数返回"—"', () => {
    expect(formatFileSize(0)).toBe('—')
    expect(formatFileSize(-1)).toBe('—')
  })

  it('小于 1KB 返回"字节"', () => {
    expect(formatFileSize(1)).toBe('1 字节')
    expect(formatFileSize(512)).toBe('512 字节')
    expect(formatFileSize(1023)).toBe('1023 字节')
  })

  it('1KB-1MB 返回"千字节"', () => {
    expect(formatFileSize(1024)).toBe('1.0 千字节')
    expect(formatFileSize(1536)).toBe('1.5 千字节')
    expect(formatFileSize(1024 * 1024 - 1)).toMatch(/千字节$/)
  })

  it('大于等于 1MB 返回"兆字节"', () => {
    expect(formatFileSize(1024 * 1024)).toBe('1.0 兆字节')
    expect(formatFileSize(2 * 1024 * 1024)).toBe('2.0 兆字节')
    expect(formatFileSize(1024 * 1024 * 10)).toBe('10.0 兆字节')
  })
})

describe('formatHealthStatus', () => {
  it('已知状态返回中文', () => {
    expect(formatHealthStatus('ok')).toBe('系统正常')
    expect(formatHealthStatus('offline')).toBe('后端离线')
    expect(formatHealthStatus('checking')).toBe('检测中')
    expect(formatHealthStatus('degraded')).toBe('部分异常')
  })

  it('未知状态返回原始值', () => {
    expect(formatHealthStatus('unknown')).toBe('unknown')
  })

  it('空值返回"—"', () => {
    expect(formatHealthStatus('')).toBe('—')
  })
})

describe('formatRole', () => {
  it('已知角色返回中文', () => {
    expect(formatRole('admin')).toBe('系统管理员')
    expect(formatRole('super_admin')).toBe('超级管理员')
    expect(formatRole('operator')).toBe('操作员')
    expect(formatRole('viewer')).toBe('只读用户')
    expect(formatRole('quality')).toBe('质检员')
    expect(formatRole('warehouse')).toBe('仓管员')
    expect(formatRole('finance')).toBe('财务')
  })

  it('未知角色返回原始值', () => {
    expect(formatRole('unknown')).toBe('unknown')
  })

  it('空值返回"—"', () => {
    expect(formatRole('')).toBe('—')
  })
})

describe('formatLinkCode', () => {
  it('空值返回"—"', () => {
    expect(formatLinkCode(undefined)).toBe('—')
    expect(formatLinkCode(null)).toBe('—')
    expect(formatLinkCode('')).toBe('—')
  })

  it('短 ID（<=12 字符）原样返回', () => {
    expect(formatLinkCode('abc123')).toBe('abc123')
    expect(formatLinkCode('short-id-12')).toBe('short-id-12')
  })

  it('长 UUID 去横杠取前 8 位大写', () => {
    const uuid = '550e8400-e29b-41d4-a716-446655440000'
    const result = formatLinkCode(uuid)
    expect(result).toBe('550E8400')
  })

  it('12 字符以下的 UUID 原样返回', () => {
    expect(formatLinkCode('a-b-c-d-e-f')).toBe('a-b-c-d-e-f')
  })
})

describe('常量导出完整性', () => {
  it('ENTITY_TYPE_LABELS 包含所有业务实体', () => {
    const keys = Object.keys(ENTITY_TYPE_LABELS)
    expect(keys).toContain('purchase_order')
    expect(keys).toContain('production_order')
    expect(keys).toContain('shipment')
    expect(keys).toContain('contract')
    expect(keys).toContain('project')
    expect(keys.length).toBeGreaterThanOrEqual(20)
  })

  it('EVENT_TYPE_LABELS 包含核心事件', () => {
    expect(EVENT_TYPE_LABELS['purchase.created']).toBe('采购单已创建')
    expect(EVENT_TYPE_LABELS['production.complete']).toBe('生产已完工')
    expect(EVENT_TYPE_LABELS['split']).toBe('批次拆分')
    expect(EVENT_TYPE_LABELS['merge']).toBe('批次合并')
  })

  it('FILE_FORMAT_LABELS 包含常见格式', () => {
    expect(FILE_FORMAT_LABELS.json).toBe('结构化数据')
    expect(FILE_FORMAT_LABELS.pdf).toBe('版式文档')
  })

  it('UNIT_LABELS 包含常见单位', () => {
    expect(UNIT_LABELS.pcs).toBe('件')
    expect(UNIT_LABELS.kg).toBe('千克')
  })

  it('TRANSACTION_TYPE_LABELS 包含入库/出库', () => {
    expect(TRANSACTION_TYPE_LABELS.receipt).toBe('入库')
    expect(TRANSACTION_TYPE_LABELS.issue).toBe('出库')
  })

  it('FILE_CATEGORY_LABELS 包含附件/报告/备份', () => {
    expect(FILE_CATEGORY_LABELS.attachment).toBe('附件')
    expect(FILE_CATEGORY_LABELS.report).toBe('报告')
    expect(FILE_CATEGORY_LABELS.backup).toBe('备份')
  })

  it('HEALTH_STATUS_LABELS 包含 ok/offline', () => {
    expect(HEALTH_STATUS_LABELS.ok).toBe('系统正常')
    expect(HEALTH_STATUS_LABELS.offline).toBe('后端离线')
  })

  it('ROLE_LABELS 包含 admin/operator', () => {
    expect(ROLE_LABELS.admin).toBe('系统管理员')
    expect(ROLE_LABELS.operator).toBe('操作员')
  })

  it('INSPECTION_TYPE_LABELS 包含 4 种检验类型', () => {
    expect(Object.keys(INSPECTION_TYPE_LABELS)).toHaveLength(4)
  })
})
