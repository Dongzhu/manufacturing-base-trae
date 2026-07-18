/**
 * config/reportTemplates.ts
 *
 * 预置报告模板库 — PDF / Word / Excel / HTML 参考样板。
 * 每种格式提供多个行业级模板，支持深度定制。
 */

import type { ReportTemplate, StyleConfig } from '@/utils/reportEngine/types'

/** 共享默认样式 */
const baseStyle: StyleConfig = {
  primaryColor: '#165DFF',
  secondaryColor: '#00B42A',
  textColor: '#1D2129',
  backgroundColor: '#FFFFFF',
  borderColor: '#E5E6EB',
  fontFamily: "'PingFang SC', 'Microsoft YaHei', 'Helvetica Neue', Arial, sans-serif",
  titleFontSize: 20,
  bodyFontSize: 12,
  margin: 20,
  headerHeight: 15,
  footerHeight: 12,
  showPageNumber: true,
}

/** 蓝色商务样式 */
const blueBusinessStyle: StyleConfig = {
  ...baseStyle,
  primaryColor: '#165DFF',
  secondaryColor: '#00B42A',
}

/** 绿色质检样式 */
const greenQualityStyle: StyleConfig = {
  ...baseStyle,
  primaryColor: '#00B42A',
  secondaryColor: '#165DFF',
}

/** 橙色警示样式 */
const orangeAlertStyle: StyleConfig = {
  ...baseStyle,
  primaryColor: '#FF9A2E',
  secondaryColor: '#F53F3F',
}

/** 紫色高端样式 */
const purplePremiumStyle: StyleConfig = {
  ...baseStyle,
  primaryColor: '#722ED1',
  secondaryColor: '#165DFF',
}

/** 暗色科技样式 */
const darkTechStyle: StyleConfig = {
  ...baseStyle,
  primaryColor: '#165DFF',
  secondaryColor: '#00B42A',
  textColor: '#E5EAF3',
  backgroundColor: '#101418',
  borderColor: '#2A323D',
}

// ============ PDF 模板 ============

/** PDF 质检报告模板 */
const pdfQualityReport: ReportTemplate = {
  id: 'pdf-quality-report',
  name: '质检报告（PDF 标准版）',
  description: '适用于来料检验(IQC)、过程检验(IPQC)、成品检验(FQC)、出货检验(OQC)的标准 PDF 报告模板，含检验项表格、测量数据、判定结果和签名区',
  format: 'pdf',
  entityType: 'quality_report',
  category: 'preset',
  tags: ['质检', 'IQC', 'IPQC', 'FQC', 'OQC', '标准'],
  style: greenQualityStyle,
  sortOrder: 1,
  isActive: true,
}

/** PDF 采购订单模板 */
const pdfPurchaseOrder: ReportTemplate = {
  id: 'pdf-purchase-order',
  name: '采购订单（PDF 商务版）',
  description: '标准采购订单 PDF 模板，含供应商信息、物料明细、金额汇总、付款条件，蓝色商务风格',
  format: 'pdf',
  entityType: 'purchase_order',
  category: 'preset',
  tags: ['采购', '订单', '商务'],
  style: blueBusinessStyle,
  sortOrder: 2,
  isActive: true,
}

/** PDF 发货单模板 */
const pdfShipmentNotice: ReportTemplate = {
  id: 'pdf-shipment-notice',
  name: '发货通知单（PDF 物流版）',
  description: '物流发货通知单 PDF 模板，含收发货信息、运输方式、货物清单，支持条码和签名',
  format: 'pdf',
  entityType: 'shipment',
  category: 'preset',
  tags: ['物流', '发货', '运输'],
  style: blueBusinessStyle,
  sortOrder: 3,
  isActive: true,
}

/** PDF 验收报告模板 */
const pdfAcceptanceReport: ReportTemplate = {
  id: 'pdf-acceptance-report',
  name: '验收报告（PDF 正式版）',
  description: '项目验收报告 PDF 模板，含验收标准、检验结果、遗留问题、验收结论，紫色高端风格',
  format: 'pdf',
  entityType: 'acceptance_report',
  category: 'preset',
  tags: ['验收', '项目', '正式'],
  style: purplePremiumStyle,
  sortOrder: 4,
  isActive: true,
}

/** PDF 不合格品报告 */
const pdfNonConformance: ReportTemplate = {
  id: 'pdf-nonconformance',
  name: '不合格品处置报告（PDF 警示版）',
  description: '不合格品处置报告，含缺陷描述、原因分析、处置决定，橙色警示风格突出风险',
  format: 'pdf',
  entityType: 'quality_report',
  category: 'preset',
  tags: ['不合格', '缺陷', '处置', '警示'],
  style: orangeAlertStyle,
  sortOrder: 5,
  isActive: true,
}

// ============ Word 模板 ============

/** Word 质检报告模板 */
const wordQualityReport: ReportTemplate = {
  id: 'word-quality-report',
  name: '质检报告（Word 可编辑版）',
  description: '可编辑的 Word 格式质检报告，含标题/段落/表格/签名，支持后续编辑修改',
  format: 'word',
  entityType: 'quality_report',
  category: 'preset',
  tags: ['质检', 'Word', '可编辑'],
  style: greenQualityStyle,
  wordStructure: [
    { type: 'heading', level: 2, text: '一、检验基本信息', spacing: { before: 200, after: 100 } },
    { type: 'paragraph', text: '本报告记录本次检验的基本信息、检验项目、测量数据和最终判定结果。'},
    { type: 'heading', level: 2, text: '二、检验项目与结果', spacing: { before: 200, after: 100 } },
    {
      type: 'table',
      table: {
        columns: ['序号', '检验项', '标准值', '实测值', '单位', '判定'],
        rows: [
          ['1', '尺寸长度', '100±0.5', '', 'mm', ''],
          ['2', '表面粗糙度', 'Ra1.6', '', 'μm', ''],
          ['3', '硬度', 'HRC45-50', '', 'HRC', ''],
        ],
      },
    },
    { type: 'heading', level: 2, text: '三、检验结论', spacing: { before: 200, after: 100 } },
    { type: 'paragraph', text: '根据以上检验结果，本次检验判定为：____________' },
    { type: 'spacer' },
    { type: 'heading', level: 2, text: '四、审批签名', spacing: { before: 200, after: 100 } },
    {
      type: 'signature',
      signature: { label: '检验员', nameField: 'inspector_name', roleField: 'inspector_role', dateField: 'inspect_date' },
    },
    {
      type: 'signature',
      signature: { label: '复核人', nameField: 'reviewer_name', roleField: 'reviewer_role', dateField: 'review_date' },
    },
    {
      type: 'signature',
      signature: { label: '批准人', nameField: 'approver_name', roleField: 'approver_role', dateField: 'approve_date' },
    },
  ],
  sortOrder: 10,
  isActive: true,
}

/** Word 采购合同模板 */
const wordPurchaseContract: ReportTemplate = {
  id: 'word-purchase-contract',
  name: '采购合同（Word 正式版）',
  description: '正式采购合同 Word 模板，含合同条款、物料明细、付款方式、违约责任，蓝色商务风格',
  format: 'word',
  entityType: 'purchase_order',
  category: 'preset',
  tags: ['采购', '合同', '正式'],
  style: blueBusinessStyle,
  wordStructure: [
    { type: 'heading', level: 1, text: '采购合同', spacing: { before: 300, after: 200 } },
    { type: 'paragraph', text: '合同编号：____________' },
    { type: 'paragraph', text: '签订日期：____________' },
    { type: 'heading', level: 2, text: '第一条 合同标的', spacing: { before: 200, after: 100 } },
    {
      type: 'table',
      table: {
        columns: ['序号', '物料名称', '规格型号', '数量', '单位', '单价(元)', '金额(元)'],
        rows: [
          ['1', '', '', '', '', '', ''],
          ['2', '', '', '', '', '', ''],
        ],
      },
    },
    { type: 'heading', level: 2, text: '第二条 质量标准', spacing: { before: 200, after: 100 } },
    { type: 'paragraph', text: '供方提供的产品应符合国家标准及需方技术要求。'},
    { type: 'heading', level: 2, text: '第三条 付款方式', spacing: { before: 200, after: 100 } },
    { type: 'list', list: { items: ['预付款：合同总价的 30%', '发货款：合同总价的 60%', '验收款：合同总价的 10%'], ordered: true } },
    { type: 'heading', level: 2, text: '第四条 签署', spacing: { before: 200, after: 100 } },
    { type: 'spacer' },
    {
      type: 'signature',
      signature: { label: '供方代表', nameField: 'supplier_name', roleField: 'supplier_role', dateField: 'sign_date' },
    },
    {
      type: 'signature',
      signature: { label: '需方代表', nameField: 'buyer_name', roleField: 'buyer_role', dateField: 'sign_date' },
    },
  ],
  sortOrder: 11,
  isActive: true,
}

/** Word 项目验收报告 */
const wordAcceptanceReport: ReportTemplate = {
  id: 'word-acceptance-report',
  name: '项目验收报告（Word 详细版）',
  description: '详细的项目验收报告 Word 模板，含验收依据、验收内容、验收结论、遗留问题及整改计划',
  format: 'word',
  entityType: 'acceptance_report',
  category: 'preset',
  tags: ['验收', '项目', '详细'],
  style: purplePremiumStyle,
  wordStructure: [
    { type: 'heading', level: 1, text: '项目验收报告', spacing: { before: 300, after: 200 } },
    { type: 'heading', level: 2, text: '一、项目概况', spacing: { before: 200, after: 100 } },
    { type: 'paragraph', text: '项目名称：____________' },
    { type: 'paragraph', text: '项目编号：____________' },
    { type: 'paragraph', text: '建设内容：____________' },
    { type: 'heading', level: 2, text: '二、验收依据', spacing: { before: 200, after: 100 } },
    { type: 'list', list: { items: ['项目合同书', '技术规格书', '国家标准规范', '设计文件'], ordered: true } },
    { type: 'heading', level: 2, text: '三、验收内容', spacing: { before: 200, after: 100 } },
    {
      type: 'table',
      table: {
        columns: ['序号', '验收项', '标准要求', '实际情况', '结论'],
        rows: [
          ['1', '设备安装', '安装牢固、接线正确', '', ''],
          ['2', '功能测试', '全部功能正常', '', ''],
          ['3', '性能测试', '满足技术指标', '', ''],
          ['4', '文档资料', '完整齐全', '', ''],
        ],
      },
    },
    { type: 'heading', level: 2, text: '四、验收结论', spacing: { before: 200, after: 100 } },
    { type: 'paragraph', text: '经验收组检查，本项目：____________' },
    { type: 'heading', level: 2, text: '五、遗留问题及整改计划', spacing: { before: 200, after: 100 } },
    { type: 'paragraph', text: '（如无遗留问题，填写"无"）'},
    { type: 'pageBreak' },
    { type: 'heading', level: 2, text: '六、验收组签名', spacing: { before: 200, after: 100 } },
    {
      type: 'signature',
      signature: { label: '验收组长', nameField: 'leader_name', roleField: 'leader_role', dateField: 'accept_date' },
    },
    {
      type: 'signature',
      signature: { label: '建设单位代表', nameField: 'builder_name', roleField: 'builder_role', dateField: 'accept_date' },
    },
    {
      type: 'signature',
      signature: { label: '监理单位代表', nameField: 'supervisor_name', roleField: 'supervisor_role', dateField: 'accept_date' },
    },
  ],
  sortOrder: 12,
  isActive: true,
}

// ============ Excel 模板 ============

/** Excel 质检数据模板 */
const excelQualityData: ReportTemplate = {
  id: 'excel-quality-data',
  name: '质检数据汇总表（Excel 分析版）',
  description: '质检数据 Excel 汇总表，含检验记录、测量数据、合格率统计，支持条件格式高亮和自动筛选',
  format: 'excel',
  entityType: 'quality_report',
  category: 'preset',
  tags: ['质检', '数据', '分析', '统计'],
  style: greenQualityStyle,
  excelSheets: [
    {
      name: '检验记录',
      title: '质量检验记录汇总表',
      columns: [
        { key: 'inspection_no', header: '检验编号', width: 18 },
        { key: 'inspection_type', header: '检验类型', width: 12 },
        { key: 'product_name', header: '产品名称', width: 25 },
        { key: 'batch_no', header: '批次号', width: 18 },
        { key: 'inspect_date', header: '检验日期', width: 14, format: 'date' },
        { key: 'sample_count', header: '抽样数', width: 10, format: 'number' },
        { key: 'pass_count', header: '合格数', width: 10, format: 'number' },
        { key: 'fail_count', header: '不合格数', width: 10, format: 'number' },
        { key: 'pass_rate', header: '合格率', width: 10, format: 'percent' },
        { key: 'result', header: '判定', width: 10 },
        { key: 'inspector', header: '检验员', width: 12 },
      ],
      dataRows: [
        { inspection_no: 'IQC-2026-001', inspection_type: 'IQC', product_name: '不锈钢板材 304', batch_no: 'B20260601', inspect_date: '2026-06-01', sample_count: 50, pass_count: 48, fail_count: 2, pass_rate: 0.96, result: '合格', inspector: '张三'},
        { inspection_no: 'IQC-2026-002', inspection_type: 'IQC', product_name: '铝合金型材 6063', batch_no: 'B20260602', inspect_date: '2026-06-02', sample_count: 30, pass_count: 30, fail_count: 0, pass_rate: 1.0, result: '合格', inspector: '李四'},
        { inspection_no: 'IPQC-2026-001', inspection_type: 'IPQC', product_name: 'PCB 电路板 V2', batch_no: 'B20260603', inspect_date: '2026-06-03', sample_count: 100, pass_count: 95, fail_count: 5, pass_rate: 0.95, result: '合格', inspector: '王五'},
        { inspection_no: 'FQC-2026-001', inspection_type: 'FQC', product_name: '储能逆变器 10kW', batch_no: 'B20260604', inspect_date: '2026-06-04', sample_count: 20, pass_count: 18, fail_count: 2, pass_rate: 0.9, result: '让步接收', inspector: '赵六'},
      ],
      summary: [
        { label: '总抽样数', value: '200', colSpan: 5 },
        { label: '总合格数', value: '191' },
      ],
      freezeRows: 2,
      conditionalFormatting: [
        { range: 'I3:I6', rule: 'greaterThan', value: 0.95, style: { backgroundColor: '#E8FFEA', fontColor: '#00B42A' } },
        { range: 'I3:I6', rule: 'lessThan', value: 0.9, style: { backgroundColor: '#FFF0F0', fontColor: '#F53F3F', bold: true } },
        { range: 'J3:J6', rule: 'containsText', value: '合格', style: { backgroundColor: '#E8FFEA', fontColor: '#00B42A' } },
      ],
    },
    {
      name: '合格率统计',
      title: '各类型检验合格率统计',
      columns: [
        { key: 'type', header: '检验类型', width: 15 },
        { key: 'total', header: '总批次', width: 10, format: 'number' },
        { key: 'pass', header: '合格批次', width: 10, format: 'number' },
        { key: 'fail', header: '不合格批次', width: 10, format: 'number' },
        { key: 'rate', header: '合格率', width: 10, format: 'percent' },
      ],
      dataRows: [
        { type: 'IQC 来料检验', total: 2, pass: 2, fail: 0, rate: 1.0 },
        { type: 'IPQC 过程检验', total: 1, pass: 1, fail: 0, rate: 1.0 },
        { type: 'FQC 成品检验', total: 1, pass: 0, fail: 1, rate: 0.0 },
      ],
      freezeRows: 2,
    },
  ],
  sortOrder: 20,
  isActive: true,
}

/** Excel 采购明细模板 */
const excelPurchaseDetail: ReportTemplate = {
  id: 'excel-purchase-detail',
  name: '采购订单明细表（Excel 财务版）',
  description: '采购订单 Excel 明细表，含物料明细、单价、金额、汇总，支持货币格式和条件格式',
  format: 'excel',
  entityType: 'purchase_order',
  category: 'preset',
  tags: ['采购', '明细', '财务'],
  style: blueBusinessStyle,
  excelSheets: [
    {
      name: '采购明细',
      title: '采购订单明细表',
      columns: [
        { key: 'order_no', header: '订单编号', width: 18 },
        { key: 'supplier', header: '供应商', width: 25 },
        { key: 'material', header: '物料名称', width: 20 },
        { key: 'spec', header: '规格型号', width: 18 },
        { key: 'qty', header: '数量', width: 10, format: 'number' },
        { key: 'unit', header: '单位', width: 8 },
        { key: 'price', header: '单价', width: 12, format: 'currency' },
        { key: 'amount', header: '金额', width: 14, format: 'currency' },
        { key: 'delivery_date', header: '交货日期', width: 14, format: 'date' },
        { key: 'status', header: '状态', width: 10 },
      ],
      dataRows: [
        { order_no: 'PO-2026-001', supplier: '上海钢铁有限公司', material: '不锈钢板材', spec: '304 2B 1.5mm, qty: 500', unit: '张', price: 280, amount: 140000, delivery_date: '2026-06-15', status: '已下单'},
        { order_no: 'PO-2026-002', supplier: '深圳电子科技', material: 'PCB电路板', spec: 'V2 双面, qty: 1000', unit: '块', price: 45, amount: 45000, delivery_date: '2026-06-20', status: '已发货'},
        { order_no: 'PO-2026-003', supplier: '苏州精密机械', material: '铝合金型材', spec: '6063-T5, qty: 200', unit: '根', price: 85, amount: 17000, delivery_date: '2026-06-18', status: '已签收'},
      ],
      summary: [
        { label: '合计金额', value: '¥202,000.00', colSpan: 7 },
      ],
      freezeRows: 2,
      conditionalFormatting: [
        { range: 'H3:H5', rule: 'greaterThan', value: 100000, style: { backgroundColor: '#FFF7E8', fontColor: '#FF9A2E', bold: true } },
      ],
    },
  ],
  sortOrder: 21,
  isActive: true,
}

/** Excel 库存盘点模板 */
const excelInventoryCheck: ReportTemplate = {
  id: 'excel-inventory-check',
  name: '库存盘点表（Excel 仓储版）',
  description: '库存盘点 Excel 模板，含物料编码、账面数量、实盘数量、差异、差异率，支持条件格式高亮差异',
  format: 'excel',
  entityType: 'quality_report',
  category: 'preset',
  tags: ['库存', '盘点', '仓储'],
  style: blueBusinessStyle,
  excelSheets: [
    {
      name: '盘点记录',
      title: '仓库库存盘点表',
      columns: [
        { key: 'material_code', header: '物料编码', width: 18 },
        { key: 'material_name', header: '物料名称', width: 25 },
        { key: 'spec', header: '规格', width: 15 },
        { key: 'warehouse', header: '仓库', width: 12 },
        { key: 'book_qty', header: '账面数量', width: 12, format: 'number' },
        { key: 'actual_qty', header: '实盘数量', width: 12, format: 'number' },
        { key: 'diff', header: '差异', width: 10, format: 'number' },
        { key: 'diff_rate', header: '差异率', width: 10, format: 'percent' },
        { key: 'remark', header: '备注', width: 20 },
      ],
      dataRows: [
        { material_code: 'M001', material_name: '不锈钢板材 304', spec: '1.5mm', warehouse: '原料仓', book_qty: 500, actual_qty: 498, diff: -2, diff_rate: -0.004, remark: '正常损耗'},
        { material_code: 'M002', material_name: 'PCB电路板 V2', spec: '双面', warehouse: '电子仓', book_qty: 1000, actual_qty: 1000, diff: 0, diff_rate: 0, remark: ''},
        { material_code: 'M003', material_name: '铝合金型材', spec: '6063-T5', warehouse: '原料仓', book_qty: 200, actual_qty: 195, diff: -5, diff_rate: -0.025, remark: '待查'},
      ],
      freezeRows: 2,
      conditionalFormatting: [
        { range: 'G3:G5', rule: 'lessThan', value: 0, style: { backgroundColor: '#FFF0F0', fontColor: '#F53F3F' } },
        { range: 'G3:G5', rule: 'greaterThan', value: 0, style: { backgroundColor: '#FFF7E8', fontColor: '#FF9A2E' } },
      ],
    },
  ],
  sortOrder: 22,
  isActive: true,
}

// ============ HTML 模板 ============

/** HTML Web 3.0 质检报告 */
const htmlWeb3Quality: ReportTemplate = {
  id: 'html-web3-quality',
  name: '质检报告（Web 3.0 交互版）',
  description: '基于 Web 3.0 技术的交互式质检报告，支持暗色模式切换、卡片悬动效、语义化标签、CSS Grid 布局',
  format: 'html',
  entityType: 'quality_report',
  webGeneration: 'web3',
  category: 'preset',
  tags: ['质检', 'Web3.0', '交互', '暗色模式'],
  style: greenQualityStyle,
  sortOrder: 30,
  isActive: true,
}

/** HTML Web 4.0 数据报告 */
const htmlWeb4Data: ReportTemplate = {
  id: 'html-web4-data',
  name: '数据报告（Web 4.0 沉浸版）',
  description: '基于 Web 4.0 技术的沉浸式数据报告，含 3D 卡片、滚动动画、交互式图表、毛玻璃效果、动态背景',
  format: 'html',
  entityType: 'quality_report',
  webGeneration: 'web4',
  category: 'preset',
  tags: ['数据', 'Web4.0', '3D', '沉浸', 'AI增强'],
  style: darkTechStyle,
  sortOrder: 31,
  isActive: true,
}

/** HTML Web 4.0 采购分析 */
const htmlWeb4Purchase: ReportTemplate = {
  id: 'html-web4-purchase',
  name: '采购分析报告（Web 4.0 可视化版）',
  description: 'Web 4.0 采购分析报告，含交互式数据图表、表格搜索排序、3D 动画卡片、PWA 支持',
  format: 'html',
  entityType: 'purchase_order',
  webGeneration: 'web4',
  category: 'preset',
  tags: ['采购', '分析', 'Web4.0', '可视化'],
  style: blueBusinessStyle,
  sortOrder: 32,
  isActive: true,
}

/** HTML Web 2.0 经典报告 */
const htmlWeb2Classic: ReportTemplate = {
  id: 'html-web2-classic',
  name: '经典报告（Web 2.0 简约版）',
  description: '传统 Web 2.0 风格报告，简约响应式布局，兼容性最佳，适合打印和邮件',
  format: 'html',
  entityType: 'quality_report',
  webGeneration: 'web2',
  category: 'preset',
  tags: ['经典', 'Web2.0', '简约', '打印'],
  style: baseStyle,
  sortOrder: 33,
  isActive: true,
}

// ============ 导出 ============

/** 所有预置模板 */
export const PRESET_REPORT_TEMPLATES: ReportTemplate[] = [
  // PDF
  pdfQualityReport,
  pdfPurchaseOrder,
  pdfShipmentNotice,
  pdfAcceptanceReport,
  pdfNonConformance,
  // Word
  wordQualityReport,
  wordPurchaseContract,
  wordAcceptanceReport,
  // Excel
  excelQualityData,
  excelPurchaseDetail,
  excelInventoryCheck,
  // HTML
  htmlWeb3Quality,
  htmlWeb4Data,
  htmlWeb4Purchase,
  htmlWeb2Classic,
]

/** 按格式获取模板 */
export function getTemplatesByFormat(format: ReportTemplate['format']): ReportTemplate[] {
  return PRESET_REPORT_TEMPLATES.filter((t) => t.format === format)
}

/** 按实体类型获取模板 */
export function getTemplatesByEntity(entityType: string): ReportTemplate[] {
  return PRESET_REPORT_TEMPLATES.filter((t) => t.entityType === entityType)
}

/** 获取模板分类标签 */
export function getTemplateCategories(): Array<{ key: string; label: string; icon: string; count: number }> {
  return [
    { key: 'pdf', label: 'PDF 报告', icon: '📄', count: getTemplatesByFormat('pdf').length },
    { key: 'word', label: 'Word 文档', icon: '📝', count: getTemplatesByFormat('word').length },
    { key: 'excel', label: 'Excel 表格', icon: '📊', count: getTemplatesByFormat('excel').length },
    { key: 'html', label: 'HTML 网页', icon: '🌐', count: getTemplatesByFormat('html').length },
  ]
}

/** 根据 ID 获取模板 */
export function getTemplateById(id: string): ReportTemplate | undefined {
  return PRESET_REPORT_TEMPLATES.find((t) => t.id === id)
}
