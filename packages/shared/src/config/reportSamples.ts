const now = () => new Date().toLocaleString('zh-CN', { hour12: false })

/** 报告模板预览用的示例数据，按 entity_type 区分 */
export function reportSampleData(entityType: string): Record<string, unknown> {
  switch (entityType) {
    case 'purchase_order':
      return {
        OrderNo: 'PO-2026-0042',
        SupplierName: '华东精密零部件有限公司',
        Status: '已审批',
        Currency: 'CNY',
        TotalAmount: 128600.5,
        OrderDate: '2026-06-10',
        Remark: '加急订单，请优先安排发货。',
        GeneratedAt: now(),
        Items: [
          { MaterialCode: 'MAT-001', MaterialName: '304不锈钢板', Quantity: 200, UnitPrice: 85.5, Amount: 17100, LotNo: 'LOT-A01' },
          { MaterialCode: 'MAT-018', MaterialName: 'M6 内六角螺栓', Quantity: 5000, UnitPrice: 0.32, Amount: 1600, LotNo: '' },
        ],
      }
    case 'shipment':
      return {
        ShipmentNo: 'SH-2026-0088',
        Carrier: '顺丰速运',
        TrackingNo: 'SF1234567890',
        CustomerName: '华东智造集团',
        Status: '运输中',
        StatusCode: 'in_transit',
        ShippingDate: '2026-06-12',
        SalesOrderNo: 'SO-2026-0031',
        GeneratedAt: now(),
        Tracks: [
          { Time: '2026-06-12 09:30', Status: '已发货', Location: '上海仓库' },
          { Time: '2026-06-12 14:20', Status: '运输中', Location: '苏州转运中心' },
          { Time: '2026-06-13 08:00', Status: '运输中', Location: '南京分拨站' },
        ],
      }
    case 'acceptance_report':
      return {
        DocNo: 'AC-2026-0015',
        Status: '已确认',
        Remark: '设备运行稳定，文档资料齐全，同意验收。',
        验收日期: '2026-06-14',
        验收人: '张工',
        设备编号: 'EQ-LINE-03',
        GeneratedAt: now(),
      }
    case 'quality_report':
    default:
      return {
        InspectionNo: 'QC-2026-001',
        InspectionType: 'IQC',
        TemplateName: '来料检验标准模板',
        Result: '合格',
        ResultCode: 'pass',
        DefectCount: 0,
        InspectionDate: '2026-06-14 10:30:00',
        Remark: '外观与尺寸均符合图纸要求。',
        GeneratedAt: now(),
        Measurements: { 关键尺寸: 10.02, 外观: '良好', 硬度: 'HRC 42' },
      }
  }
}

export const REPORT_ENTITY_LABELS: Record<string, string> = {
  quality_report: '质检报告',
  purchase_order: '采购单',
  shipment: '发货单',
  acceptance_report: '验收报告',
}
