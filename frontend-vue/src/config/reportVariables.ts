/** 报告模板可用变量说明（Go template 语法 {{.FieldName}}） */
export const REPORT_TEMPLATE_VARIABLES: Record<string, Array<{ name: string; desc: string }>> = {
  quality_report: [
    { name: 'InspectionNo', desc: '检验单号' },
    { name: 'InspectionType', desc: '检验类型（IQC/IPQC 等）' },
    { name: 'TemplateName', desc: '检验模板名称' },
    { name: 'Result', desc: '结论（合格/不合格/待检）' },
    { name: 'ResultCode', desc: '结论代码（pass/fail/pending）' },
    { name: 'DefectCount', desc: '缺陷数' },
    { name: 'InspectionDate', desc: '检验日期' },
    { name: 'Measurements', desc: '测量数据（map，可用 range 遍历）' },
    { name: 'Remark', desc: '备注' },
    { name: 'GeneratedAt', desc: '报告生成时间' },
    { name: 'SealsHTML', desc: '电子印章 HTML 区块（系统自动生成，一般直接插入 {{.SealsHTML}}）' },
  ],
  purchase_order: [
    { name: 'OrderNo', desc: '采购单号' },
    { name: 'SupplierName', desc: '供应商名称' },
    { name: 'Status', desc: '状态' },
    { name: 'Currency', desc: '币种' },
    { name: 'TotalAmount', desc: '合计金额' },
    { name: 'OrderDate', desc: '订单日期' },
    { name: 'Items', desc: '明细行（MaterialCode/MaterialName/Quantity/UnitPrice/Amount/LotNo）' },
    { name: 'Remark', desc: '备注' },
    { name: 'GeneratedAt', desc: '报告生成时间' },
  ],
  shipment: [
    { name: 'ShipmentNo', desc: '发货单号' },
    { name: 'Carrier', desc: '承运商' },
    { name: 'TrackingNo', desc: '运单号' },
    { name: 'CustomerName', desc: '客户名称' },
    { name: 'Status', desc: '状态' },
    { name: 'ShippingDate', desc: '发货日期' },
    { name: 'Tracks', desc: '物流轨迹（Time/Status/Location）' },
    { name: 'GeneratedAt', desc: '报告生成时间' },
  ],
  acceptance_report: [
    { name: 'DocNo', desc: '验收单号' },
    { name: 'Status', desc: '状态' },
    { name: 'Remark', desc: '备注' },
    { name: 'GeneratedAt', desc: '报告生成时间' },
  ],
}

export function insertTemplateVariable(current: string, variable: string): string {
  const token = `{{.${variable}}}`
  return current ? `${current}${token}` : token
}
