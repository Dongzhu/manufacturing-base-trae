import { describe, it, expect } from 'vitest'
import {
  ENTITY_CAPABILITIES,
  FIELD_CAPABILITY_KEYS,
  getEntityCapability,
  getFieldModuleCapability,
  getStageCapabilities,
  capabilityTags,
  type EntityCapability,
} from './entityCapabilities'

describe('config/entityCapabilities.ts', () => {
  describe('ENTITY_CAPABILITIES 数据完整性', () => {
    it('每个能力都有 key/stage/label/route', () => {
      for (const cap of ENTITY_CAPABILITIES) {
        expect(cap.key).toBeTruthy()
        expect(cap.stage).toBeTruthy()
        expect(cap.label).toBeTruthy()
        expect(cap.route).toBeTruthy()
      }
    })

    it('key 唯一', () => {
      const keys = ENTITY_CAPABILITIES.map((c) => c.key)
      expect(new Set(keys).size).toBe(keys.length)
    })

    it('route 唯一', () => {
      const routes = ENTITY_CAPABILITIES.map((c) => c.route)
      expect(new Set(routes).size).toBe(routes.length)
    })

    it('包含核心工序实体', () => {
      const keys = ENTITY_CAPABILITIES.map((c) => c.key)
      expect(keys).toContain('suppliers')
      expect(keys).toContain('purchase_orders')
      expect(keys).toContain('production_orders')
      expect(keys).toContain('quality_inspections')
      expect(keys).toContain('shipments')
      expect(keys).toContain('sales_orders')
      expect(keys).toContain('delivery_receipts')
      expect(keys).toContain('installations')
      expect(keys).toContain('acceptances')
      expect(keys).toContain('assets')
    })

    it('包含协同支撑模块', () => {
      const keys = ENTITY_CAPABILITIES.map((c) => c.key)
      expect(keys).toContain('contracts')
      expect(keys).toContain('contract_templates')
      expect(keys).toContain('invoices')
      expect(keys).toContain('custom_templates')
      expect(keys).toContain('report_seals')
      expect(keys).toContain('visual_editor')
      expect(keys).toContain('trace')
    })

    it('包含财务相关模块', () => {
      const keys = ENTITY_CAPABILITIES.map((c) => c.key)
      expect(keys).toContain('cash_receipts')
      expect(keys).toContain('customs_payments')
      expect(keys).toContain('goods_settlement')
      expect(keys).toContain('project_settlement')
      expect(keys).toContain('purchase_invoices')
      expect(keys).toContain('signature_manage')
    })
  })

  describe('FIELD_CAPABILITY_KEYS', () => {
    it('映射 4 个现场模块', () => {
      expect(Object.keys(FIELD_CAPABILITY_KEYS).sort()).toEqual(
        ['acceptances', 'assets', 'delivery-receipts', 'installations'].sort(),
      )
    })

    it('映射值都在 ENTITY_CAPABILITIES 中', () => {
      const keys = ENTITY_CAPABILITIES.map((c) => c.key)
      for (const capKey of Object.values(FIELD_CAPABILITY_KEYS)) {
        expect(keys).toContain(capKey)
      }
    })
  })

  describe('getEntityCapability', () => {
    it('按 key 查找', () => {
      const cap = getEntityCapability('purchase_orders')
      expect(cap).toBeDefined()
      expect(cap?.key).toBe('purchase_orders')
      expect(cap?.label).toBe('采购订单')
      expect(cap?.stage).toBe('procurement')
    })

    it('按 data_io_key 查找', () => {
      const cap = getEntityCapability('field_delivery_receipts')
      expect(cap).toBeDefined()
      expect(cap?.key).toBe('delivery_receipts')
    })

    it('key 优先于 data_io_key', () => {
      // suppliers 的 key 和 data_io_key 都是 suppliers
      const cap = getEntityCapability('suppliers')
      expect(cap?.key).toBe('suppliers')
    })

    it('未知 key 返回 undefined', () => {
      expect(getEntityCapability('nonexistent_key')).toBeUndefined()
    })

    it('purchase_orders 有审批动作', () => {
      const cap = getEntityCapability('purchase_orders')
      expect(cap?.approve).toBe(true)
      expect(cap?.approve_actions).toEqual([
        'submit', 'approve', 'reject', 'ship', 'receive', 'close', 'cancel',
      ])
      expect(cap?.template_types).toEqual(['purchase_order'])
    })

    it('projects 是顶级模块', () => {
      const cap = getEntityCapability('projects')
      expect(cap?.stage).toBe('__top_level')
      expect(cap?.label).toBe('项目管理')
    })
  })

  describe('getFieldModuleCapability', () => {
    it('delivery-receipts 映射到 delivery_receipts', () => {
      const cap = getFieldModuleCapability('delivery-receipts')
      expect(cap?.key).toBe('delivery_receipts')
      expect(cap?.label).toBe('签收入库')
    })

    it('installations 映射到 installations', () => {
      const cap = getFieldModuleCapability('installations')
      expect(cap?.key).toBe('installations')
      expect(cap?.label).toBe('安装调试')
    })

    it('acceptances 映射到 acceptances', () => {
      const cap = getFieldModuleCapability('acceptances')
      expect(cap?.key).toBe('acceptances')
      expect(cap?.label).toBe('验收上线')
    })

    it('assets 映射到 assets', () => {
      const cap = getFieldModuleCapability('assets')
      expect(cap?.key).toBe('assets')
      expect(cap?.label).toBe('资产管理')
    })

    it('未知模块返回 undefined', () => {
      expect(getFieldModuleCapability('unknown')).toBeUndefined()
    })
  })

  describe('getStageCapabilities', () => {
    it('procurement 阶段返回供应商+物料+采购订单', () => {
      const caps = getStageCapabilities('procurement')
      const keys = caps.map((c) => c.key)
      expect(keys).toContain('suppliers')
      expect(keys).toContain('materials')
      expect(keys).toContain('purchase_orders')
    })

    it('production 阶段包含生产工单+BOM+产品', () => {
      const caps = getStageCapabilities('production')
      const keys = caps.map((c) => c.key)
      expect(keys).toContain('production_orders')
      expect(keys).toContain('boms')
      expect(keys).toContain('bom_studio')
      expect(keys).toContain('products')
    })

    it('quality 阶段包含检验+模板', () => {
      const caps = getStageCapabilities('quality')
      const keys = caps.map((c) => c.key)
      expect(keys).toContain('quality_inspections')
      expect(keys).toContain('quality_templates')
    })

    it('shipping 阶段包含发货+客户+销售订单', () => {
      const caps = getStageCapabilities('shipping')
      const keys = caps.map((c) => c.key)
      expect(keys).toContain('shipments')
      expect(keys).toContain('customers')
      expect(keys).toContain('sales_orders')
    })

    it('support 阶段包含协同支撑模块', () => {
      const caps = getStageCapabilities('support')
      expect(caps.length).toBeGreaterThan(10)
      const keys = caps.map((c) => c.key)
      expect(keys).toContain('contracts')
      expect(keys).toContain('invoices')
    })

    it('未知阶段返回空数组', () => {
      expect(getStageCapabilities('nonexistent' as never)).toEqual([])
    })
  })

  describe('capabilityTags', () => {
    it('全功能实体生成所有标签', () => {
      const cap: EntityCapability = {
        key: 'test', stage: 'test', label: '测试', route: 'test',
        create: true, read: true, update: true, delete: true,
        correct: true, approve: true, report_template: true,
        import: true, export: true,
      }
      expect(capabilityTags(cap)).toEqual([
        '新建', '查询', '编辑', '删除', '修正', '审批', '报告模板', '导入', '导出',
      ])
    })

    it('只读实体只生成查询+导出', () => {
      const cap: EntityCapability = {
        key: 'readonly', stage: 'test', label: '只读', route: 'test',
        read: true, export: true,
      }
      expect(capabilityTags(cap)).toEqual(['查询', '导出'])
    })

    it('无任何能力的实体返回空数组', () => {
      const cap: EntityCapability = {
        key: 'empty', stage: 'test', label: '空', route: 'test',
      }
      expect(capabilityTags(cap)).toEqual([])
    })

    it('payments 只有查询和导出', () => {
      const cap = getEntityCapability('payments')
      expect(capabilityTags(cap!)).toEqual(['查询', '导出'])
    })

    it('purchase_orders 有修正+审批+报告模板', () => {
      const cap = getEntityCapability('purchase_orders')
      const tags = capabilityTags(cap!)
      expect(tags).toContain('修正')
      expect(tags).toContain('审批')
      expect(tags).toContain('报告模板')
      expect(tags).toContain('导出')
      expect(tags).not.toContain('导入')
    })

    it('quality_inspections 有导入+导出', () => {
      const cap = getEntityCapability('quality_inspections')
      const tags = capabilityTags(cap!)
      expect(tags).toContain('导入')
      expect(tags).toContain('导出')
    })
  })
})
