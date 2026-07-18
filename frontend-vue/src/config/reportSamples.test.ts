import { describe, expect, it } from 'vitest'
import { reportSampleData, REPORT_ENTITY_LABELS } from './reportSamples'

describe('reportSamples', () => {
  describe('reportSampleData', () => {
    it('purchase_order 返回采购单数据', () => {
      const data = reportSampleData('purchase_order')
      expect(data.OrderNo).toBe('PO-2026-0042')
      expect(data.SupplierName).toBe('华东精密零部件有限公司')
      expect(data.Status).toBe('已审批')
      expect(data.Currency).toBe('CNY')
      expect(Array.isArray(data.Items)).toBe(true)
      expect(data.Items?.length).toBe(3)
    })

    it('purchase_order 包含物料明细', () => {
      const data = reportSampleData('purchase_order')
      const items = data.Items as Array<Record<string, unknown>>
      expect(items[0].MaterialCode).toBe('MAT-001')
      expect(items[0].MaterialName).toBe('304不锈钢板 1.5mm')
      expect(items[0].Quantity).toBe(200)
    })

    it('shipment 返回发货单数据', () => {
      const data = reportSampleData('shipment')
      expect(data.ShipmentNo).toBe('SH-2026-0088')
      expect(data.Carrier).toBe('顺丰速运')
      expect(data.Status).toBe('运输中')
      expect(Array.isArray(data.Tracks)).toBe(true)
      expect(data.Tracks?.length).toBe(4)
    })

    it('acceptance_report 返回验收报告数据', () => {
      const data = reportSampleData('acceptance_report')
      expect(data.DocNo).toBe('AC-2026-0015')
      expect(data.AcceptanceType).toBe('设备验收')
      expect(data.Status).toBe('已确认')
      expect(Array.isArray(data.AcceptanceCriteria)).toBe(true)
      expect(data.AcceptanceCriteria?.length).toBe(5)
    })

    it('quality_report 返回质检报告数据（默认）', () => {
      const data = reportSampleData('quality_report')
      expect(data.InspectionNo).toBe('QC-2026-001')
      expect(data.InspectionType).toBe('IQC')
      expect(data.Result).toBe('合格')
      expect(data.Measurements).toBeDefined()
    })

    it('未知类型回退到 quality_report', () => {
      const data = reportSampleData('unknown_type')
      expect(data.InspectionNo).toBe('QC-2026-001')
    })

    it('空字符串回退到 quality_report', () => {
      const data = reportSampleData('')
      expect(data.InspectionNo).toBe('QC-2026-001')
    })

    it('所有类型包含 GeneratedAt 时间戳', () => {
      const types = ['purchase_order', 'shipment', 'acceptance_report', 'quality_report']
      for (const type of types) {
        const data = reportSampleData(type)
        expect(data.GeneratedAt).toBeTruthy()
        expect(typeof data.GeneratedAt).toBe('string')
      }
    })

    it('measurements 包含测量数据', () => {
      const data = reportSampleData('quality_report')
      const measurements = data.Measurements as Record<string, Record<string, unknown>>
      expect(measurements['关键尺寸(mm)']).toBeDefined()
      expect(measurements['关键尺寸(mm)'].Actual).toBe(10.02)
      expect(measurements['关键尺寸(mm)'].Result).toBe('合格')
    })
  })

  describe('REPORT_ENTITY_LABELS', () => {
    it('包含所有支持的实体类型', () => {
      expect(REPORT_ENTITY_LABELS.quality_report).toBe('质检报告')
      expect(REPORT_ENTITY_LABELS.purchase_order).toBe('采购单')
      expect(REPORT_ENTITY_LABELS.shipment).toBe('发货单')
      expect(REPORT_ENTITY_LABELS.acceptance_report).toBe('验收报告')
    })

    it('包含 4 个实体类型', () => {
      expect(Object.keys(REPORT_ENTITY_LABELS).length).toBe(4)
    })
  })
})
