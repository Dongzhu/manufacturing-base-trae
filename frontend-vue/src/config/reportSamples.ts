const now = () => new Date().toLocaleString('zh-CN', { hour12: false })

export function reportSampleData(entityType: string): Record<string, unknown> {
  switch (entityType) {
    case 'purchase_order':
      return {
        OrderNo: 'PO-2026-0042',
        SupplierCode: 'SUP-HD001',
        SupplierName: '华东精密零部件有限公司',
        ContactName: '王经理',
        ContactPhone: '138-1234-5678',
        Status: '已审批',
        Currency: 'CNY',
        TotalAmount: 128600.50,
        TaxAmount: 16718.07,
        OrderDate: '2026-06-10',
        DeliveryDate: '2026-06-20',
        PaymentTerm: '月结30天',
        ShippingAddress: '上海市浦东新区张江高科技园区科苑路88号',
        ContractNo: 'CT-2026-SH001',
        ProjectName: '上海智慧工厂一期',
        Remark: '加急订单，请优先安排发货。',
        GeneratedAt: now(),
        Items: [
          { MaterialCode: 'MAT-001', MaterialName: '304不锈钢板 1.5mm', Quantity: 200, UnitPrice: 85.5, Amount: 17100, LotNo: 'LOT-A01', Description: '符合GB/T 3280-2015标准'},
          { MaterialCode: 'MAT-018', MaterialName: 'M6 内六角螺栓 DIN912', Quantity: 5000, UnitPrice: 0.32, Amount: 1600, LotNo: 'LOT-B05', Description: '碳钢镀锌'},
          { MaterialCode: 'MAT-023', MaterialName: '工业级密封胶', Quantity: 50, UnitPrice: 45.00, Amount: 2250, LotNo: 'LOT-C12', Description: '耐高温型'},
        ],
      }
    case 'shipment':
      return {
        ShipmentNo: 'SH-2026-0088',
        Carrier: '顺丰速运',
        CarrierCode: 'SF',
        TrackingNo: 'SF1234567890',
        CustomerName: '华东智造集团',
        CustomerCode: 'CUST-HD001',
        CustomerAddress: '江苏省苏州市工业园区金鸡湖大道1000号',
        ContactPerson: '李工',
        ContactPhone: '139-8765-4321',
        Status: '运输中',
        StatusCode: 'in_transit',
        ShippingDate: '2026-06-12 09:30',
        EstimatedDeliveryDate: '2026-06-14 18:00',
        SalesOrderNo: 'SO-2026-0031',
        ContractNo: 'CT-2026-SH001',
        ProjectName: '上海智慧工厂一期',
        GoodsValue: 85600.00,
        Weight: 125.5,
        Volume: 4.2,
        Remark: '易碎品，小心轻放',
        GeneratedAt: now(),
        Tracks: [
          { Time: '2026-06-12 09:30', Status: '已发货', Location: '上海仓库', Operator: '张师傅'},
          { Time: '2026-06-12 14:20', Status: '运输中', Location: '苏州转运中心', Operator: '系统'},
          { Time: '2026-06-13 08:00', Status: '运输中', Location: '南京分拨站', Operator: '系统'},
          { Time: '2026-06-13 16:30', Status: '派送中', Location: '苏州市区', Operator: '王派送'},
        ],
      }
    case 'acceptance_report':
      return {
        DocNo: 'AC-2026-0015',
        AcceptanceType: '设备验收',
        Status: '已确认',
        AcceptanceDate: '2026-06-14',
        Acceptor: '张工程师',
        AcceptorDepartment: '技术部',
        EquipmentNo: 'EQ-LINE-03',
        EquipmentName: 'CNC加工中心 VMC-850',
        ProductCode: 'PROD-CNC-003',
        ProductName: '立式加工中心',
        ContractNo: 'CT-2026-SH001',
        ProjectName: '上海智慧工厂一期',
        SupplierName: '华东精密机械有限公司',
        InstallationDate: '2026-06-10',
        PassedItems: 15,
        FailedItems: 0,
        Remark: '设备运行稳定，文档资料齐全，同意验收。',
        GeneratedAt: now(),
        AcceptanceCriteria: [
          { Item: '外观检查', Standard: '无划痕、无变形', Result: '合格'},
          { Item: '主轴转速', Standard: '8000rpm', Result: '合格'},
          { Item: '定位精度', Standard: '±0.005mm', Result: '合格'},
          { Item: '冷却系统', Standard: '正常运行', Result: '合格'},
          { Item: '润滑系统', Standard: '油位正常', Result: '合格'},
        ],
      }
    case 'quality_report':
    default:
      return {
        InspectionNo: 'QC-2026-001',
        InspectionType: 'IQC',
        InspectionTypeName: '来料检验',
        TemplateName: '来料检验标准模板',
        Result: '合格',
        ResultCode: 'pass',
        DefectCount: 0,
        InspectionDate: '2026-06-14 10:30:00',
        Inspector: '陈质检员',
        LotNo: 'LOT-A01',
        MaterialCode: 'MAT-001',
        MaterialName: '304不锈钢板 1.5mm',
        ProductCode: 'PROD-SS-001',
        ProductName: '不锈钢板材',
        ContractNo: 'CT-2026-SH001',
        ProjectName: '上海智慧工厂一期',
        Status: '已完成',
        Remark: '外观与尺寸均符合图纸要求。',
        GeneratedAt: now(),
        Measurements: {
          '关键尺寸(mm)': { Standard: '9.8-10.2', Actual: 10.02, Deviation: '+0.02', Result: '合格'},
          '厚度(mm)': { Standard: '1.45-1.55', Actual: 1.51, Deviation: '+0.01', Result: '合格'},
          '硬度(HRC)': { Standard: '40-45', Actual: 42, Deviation: '0', Result: '合格'},
          '外观': { Standard: '无划痕', Actual: '良好', Deviation: '-', Result: '合格'},
          '表面粗糙度': { Standard: 'Ra≤1.6', Actual: 'Ra 1.2', Deviation: '-', Result: '合格'},
        },
      }
  }
}

export const REPORT_ENTITY_LABELS: Record<string, string> = {
  quality_report: '质检报告',
  purchase_order: '采购单',
  shipment: '发货单',
  acceptance_report: '验收报告',
}