/**
 * core/template-presets.ts
 *
 * 高级模板预设库（按 5 大类）：
 *  - pdf-report       PDF 报告（标准 A4、连续报告、年度报表）
 *  - word-document    Word 文档（合同/公文/通知/证明/红头文件）
 *  - spreadsheet      精美电子表格（数据看板/分析表/对账单）
 *  - web3             Web 3.0 现代 Web（落地页/产品介绍/营销页）
 *  - web4             Web 4.0 AI/Web3 增强（智能仪表盘/AI 分析报告/数据故事）
 *
 * 每个 Template 实例包含：
 *  - meta：分类/标题/描述/标签/图标/变量定义
 *  - document：可视化编辑器可直接加载的 EditorDocument
 *  - initialValues：示例数据
 *
 * 设计要点：
 *  - 所有节点使用 schemas.ts 中已注册的 Schema
 *  - 占位符使用 {{.Field}} 形式，与 Go html/template 兼容
 *  - 提供 default 语法 {{path|默认值}} 保证回退
 */

import type { TemplateVariableDef } from './templates'
import type { EditorDocument, VisualNode } from './types'

// ============ 工具：构造节点并加入 doc ============
function makeNode(
  partial: Partial<VisualNode> & { id: string; type: string; props: Record<string, any> },
  parentId: string,
  index: string,): VisualNode {
  return {
    id: partial.id,
    type: partial.type,
    parentId,
    index,
    props: partial.props,
    children: partial.children ?? [],
    ...(partial.position ? { position: partial.position } : {}),
    ...(partial.size ? { size: partial.size } : {}),
  } as VisualNode
}

/** 构建简单文档（无嵌套） */
function buildFlatDoc(
  docId: string,
  title: string,
  nodes: Array<{ id: string; type: string; props: Record<string, any> }>,
  rootChildrenIds: string[],): EditorDocument {
  const nodesMap: Record<string, VisualNode> = {}
  nodes.forEach((n, i) => {
    nodesMap[n.id] = makeNode(
      { id: n.id, type: n.type, props: n.props },
      'root',
      'a' + i.toString(36).padStart(4, '0'),
    )
  })
  const root: VisualNode = {
    id: 'root',
    type: 'doc',
    parentId: null,
    index: 'a0',
    props: {},
    children: rootChildrenIds,
  }
  nodesMap['root'] = root
  return {
    id: docId,
    type: 'document',
    nodes: nodesMap,
    rootId: 'root',
    meta: { title, background: '#ffffff', zoom: 1, scrollX: 0, scrollY: 0 },
  }
}

// ============ 1. PDF 报告类预设 ============
const pdfReportVars: TemplateVariableDef[] = [
  { key: 'ReportTitle', label: '报告标题', type: 'string', default: '2026 年 Q2 质量分析报告'},
  { key: 'ReportNo', label: '报告编号', type: 'string', default: 'RPT-2026-Q2-001' },
  { key: 'Company', label: '公司名称', type: 'string', default: '某某制造有限公司'},
  { key: 'Department', label: '部门', type: 'string', default: '质量管理部'},
  { key: 'Author', label: '编制人', type: 'string', default: '张三'},
  { key: 'Reviewer', label: '审核人', type: 'string', default: '李四'},
  { key: 'Date', label: '日期', type: 'date', default: '2026-06-21' },
  { key: 'Period', label: '统计周期', type: 'string', default: '2026 Q2' },
  { key: 'TotalInspections', label: '检验总数', type: 'number', default: 1280 },
  { key: 'PassRate', label: '合格率 (%)', type: 'number', default: 98.4 },
  { key: 'DefectRate', label: '不良率 (%)', type: 'number', default: 1.6 },
  { key: 'OnTimeDelivery', label: '准时交付率 (%)', type: 'number', default: 96.2 },
]

const pdfReportNodes = [
  { id: 'rh', type: 'reportHeader', props: { title: '{{.ReportTitle}}', subtitle: 'PDF Report', company: '{{.Company}}', date: '{{.Date}}', logoUrl: '', showPage: true, bgColor: '#1e40af' } },
  { id: 'sec1', type: 'sectionHeader', props: { number: '01', title: '执行摘要', subtitle: 'Executive Summary', accent: '#1e40af', layout: 'standard' } },
  { id: 'sum1', type: 'paragraph', props: { text: '本报告覆盖 {{.Period}} 期间的质量管理全流程，包含来料、过程、成品、发货等环节。整体合格率 {{.PassRate}}%，环比上期提升 1.2%。'} },
  { id: 'mb1', type: 'metricsCard', props: { label: '检验总数', value: '{{.TotalInspections}}', delta: '+8.2%', unit: '次', icon: '🔍', accent: '#1e40af', layout: 'standard' } },
  { id: 'mb2', type: 'metricsCard', props: { label: '合格率', value: '{{.PassRate}}%', delta: '+1.2%', unit: '', icon: '✅', accent: '#10b981', layout: 'standard' } },
  { id: 'mb3', type: 'metricsCard', props: { label: '不良率', value: '{{.DefectRate}}%', delta: '-0.4%', unit: '', icon: '⚠', accent: '#f59e0b', layout: 'standard' } },
  { id: 'mb4', type: 'metricsCard', props: { label: '准时交付', value: '{{.OnTimeDelivery}}%', delta: '+0.6%', unit: '', icon: '🚚', accent: '#3b82f6', layout: 'standard' } },
  { id: 'ch1', type: 'chart', props: { title: '月度质量趋势', kind: 'line', labels: '["1月","2月","3月","4月","5月","6月"]', series: '[{"name":"合格率(%)","data":[97.2,97.8,98.1,98.0,98.3,98.4],"color":"#1e40af"}]', height: 280, showLegend: true, showValue: true } },
  { id: 'sec2', type: 'sectionHeader', props: { number: '02', title: '关键发现', subtitle: 'Key Findings', accent: '#1e40af', layout: 'standard' } },
  { id: 'db1', type: 'dataBlock', props: { title: 'TOP 5 缺陷类型', icon: '⚠', items: '[{"label":"外观划伤","value":"32%"},{"label":"尺寸超差","value":"24%"},{"label":"色差","value":"18%"},{"label":"功能异常","value":"14%"},{"label":"包装破损","value":"12%"}]', layout: 'grid', accent: '#ef4444' } },
  { id: 'sec3', type: 'sectionHeader', props: { number: '03', title: '改善措施', subtitle: 'Improvement Actions', accent: '#1e40af', layout: 'standard' } },
  { id: 'qb1', type: 'quoteBlock', props: { text: '坚持"零缺陷"理念，从源头预防，强化过程控制。', author: '质量管理方针', accent: '#1e40af', size: 'large' } },
  { id: 'sig1', type: 'signature', props: { role: '编制', name: '{{.Author}}', date: '{{.Date}}', showLine: true } },
  { id: 'sig2', type: 'signature', props: { role: '审核', name: '{{.Reviewer}}', date: '{{.Date}}', showLine: true } },
  { id: 'rf', type: 'reportFooter', props: { text: '© {{.Company}}  保密文件 · 限内部传阅', showPageNumber: true, pageFormat: 'chinese', borderColor: '#1e40af' } },
]

// ============ 2. Word 文档类预设（合同/公文/证明） ============
const wordContractVars: TemplateVariableDef[] = [
  { key: 'ContractNo', label: '合同编号', type: 'string', default: 'CT-2026-001' },
  { key: 'PartyA', label: '甲方', type: 'string', default: '某某制造有限公司'},
  { key: 'PartyB', label: '乙方', type: 'string', default: '某某供应商有限公司'},
  { key: 'SignerA', label: '甲方代表', type: 'string', default: '王经理'},
  { key: 'SignerB', label: '乙方代表', type: 'string', default: '李总'},
  { key: 'Amount', label: '合同金额 (元)', type: 'number', default: 1280000 },
  { key: 'SignDate', label: '签订日期', type: 'date', default: '2026-06-21' },
  { key: 'StartDate', label: '生效日期', type: 'date', default: '2026-07-01' },
  { key: 'EndDate', label: '终止日期', type: 'date', default: '2027-06-30' },
  { key: 'DeliveryAddress', label: '交付地址', type: 'string', default: '上海市浦东新区张江高科技园区'},
  { key: 'PaymentTerm', label: '付款条件', type: 'string', default: '合同签订后预付 30%，验收合格后付 65%，质保期满付 5%'},
]

const wordContractNodes = [
  { id: 'h1', type: 'heading', props: { text: '采 购 合 同', level: 1, align: 'center' } },
  { id: 'p1', type: 'paragraph', props: { text: '合同编号：{{.ContractNo}}'} },
  { id: 'p2', type: 'paragraph', props: { text: '签订日期：{{.SignDate}}'} },
  { id: 'div1', type: 'divider', props: {} },
  { id: 'p3', type: 'paragraph', props: { text: '甲方（采购方）：{{.PartyA}}'} },
  { id: 'p4', type: 'paragraph', props: { text: '乙方（供应方）：{{.PartyB}}'} },
  { id: 'p5', type: 'paragraph', props: { text: '根据《中华人民共和国民法典》及相关法律法规，甲乙双方在平等、自愿的基础上，经友好协商，就甲方采购乙方产品事宜达成如下协议，以资共同遵守。'} },
  { id: 'h2', type: 'heading', props: { text: '第一条 标的与价款', level: 2, align: 'left' } },
  { id: 'p6', type: 'paragraph', props: { text: '1.1 产品名称、规格、型号、数量详见附件《采购清单》。'} },
  { id: 'p7', type: 'paragraph', props: { text: '1.2 合同总金额：人民币 {{.Amount}} 元（大写：壹佰贰拾捌万元整）。'} },
  { id: 'p8', type: 'paragraph', props: { text: '1.3 付款条件：{{.PaymentTerm}}。'} },
  { id: 'h3', type: 'heading', props: { text: '第二条 交付与验收', level: 2, align: 'left' } },
  { id: 'p9', type: 'paragraph', props: { text: '2.1 交付地址：{{.DeliveryAddress}}。'} },
  { id: 'p10', type: 'paragraph', props: { text: '2.2 交付时间：自 {{.StartDate}} 起至 {{.EndDate}} 止分批交付。'} },
  { id: 'p11', type: 'paragraph', props: { text: '2.3 验收标准：按国家相关标准及双方约定的技术规范执行。'} },
  { id: 'h4', type: 'heading', props: { text: '第三条 质量保证与违约责任', level: 2, align: 'left' } },
  { id: 'p12', type: 'paragraph', props: { text: '3.1 乙方对所供产品提供自验收合格之日起 12 个月的质保期。'} },
  { id: 'p13', type: 'paragraph', props: { text: '3.2 任何一方违约，应按《民法典》有关规定承担违约责任。'} },
  { id: 'h5', type: 'heading', props: { text: '第四条 争议解决', level: 2, align: 'left' } },
  { id: 'p14', type: 'paragraph', props: { text: '4.1 因本合同发生的争议，双方协商解决；协商不成的，提交甲方所在地人民法院诉讼解决。'} },
  { id: 'h6', type: 'heading', props: { text: '第五条 附则', level: 2, align: 'left' } },
  { id: 'p15', type: 'paragraph', props: { text: '5.1 本合同自双方签字盖章之日起生效。'} },
  { id: 'p16', type: 'paragraph', props: { text: '5.2 本合同一式贰份，甲乙双方各执壹份，具有同等法律效力。'} },
  { id: 'div2', type: 'divider', props: {} },
  { id: 'sig1', type: 'signature', props: { role: '甲方（盖章）', name: '{{.SignerA}}', date: '{{.SignDate}}', showLine: true } },
  { id: 'sig2', type: 'signature', props: { role: '乙方（盖章）', name: '{{.SignerB}}', date: '{{.SignDate}}', showLine: true } },
]

const wordOfficialVars: TemplateVariableDef[] = [
  { key: 'DocNo', label: '文件编号', type: 'string', default: '〔2026〕第 018 号'},
  { key: 'Title', label: '文件标题', type: 'string', default: '关于开展 2026 年度全面质量管理体系审核的通知'},
  { key: 'Issuer', label: '发文单位', type: 'string', default: '质量管理部'},
  { key: 'IssueDate', label: '发文日期', type: 'date', default: '2026-06-21' },
  { key: 'Recipient', label: '主送', type: 'string', default: '各部门、各分厂'},
  { key: 'Signer', label: '签发人', type: 'string', default: '张部长'},
  { key: 'Summary', label: '事由摘要', type: 'string', default: '为持续提升公司质量管理体系运行有效性'},
]

const wordOfficialNodes = [
  { id: 'h1', type: 'heading', props: { text: '{{.Issuer}} 文件', level: 2, align: 'center' } },
  { id: 'p1', type: 'paragraph', props: { text: '{{.DocNo}}'} },
  { id: 'div1', type: 'divider', props: {} },
  { id: 'p2', type: 'paragraph', props: { text: '主送：{{.Recipient}}'} },
  { id: 'p3', type: 'paragraph', props: { text: '事由：{{.Summary}}'} },
  { id: 'h2', type: 'heading', props: { text: '{{.Title}}', level: 1, align: 'center' } },
  { id: 'p4', type: 'paragraph', props: { text: '各部门、各分厂：'} },
  { id: 'p5', type: 'paragraph', props: { text: '为深入贯彻落实公司"质量第一、用户至上"的方针，根据《质量管理体系 要求》（GB/T 19001-2016）以及公司 2026 年度质量管理工作计划，经研究决定开展 2026 年度全面质量管理体系内部审核工作。现将有关事项通知如下：'} },
  { id: 'p6', type: 'paragraph', props: { text: '一、审核时间：2026 年 7 月 1 日至 7 月 15 日。'} },
  { id: 'p7', type: 'paragraph', props: { text: '二、审核范围：覆盖公司各职能部门、生产厂区及关键业务流程。'} },
  { id: 'p8', type: 'paragraph', props: { text: '三、审核组组成：由质量管理部牵头，相关部门业务骨干参加。'} },
  { id: 'p9', type: 'paragraph', props: { text: '四、工作要求：各部门要高度重视，积极配合，确保审核工作顺利开展。'} },
  { id: 'p10', type: 'paragraph', props: { text: '特此通知。'} },
  { id: 'sig1', type: 'signature', props: { role: '签发', name: '{{.Signer}}', date: '{{.IssueDate}}', showLine: true } },
  { id: 'p11', type: 'paragraph', props: { text: '{{.Issuer}}'} },
  { id: 'p12', type: 'paragraph', props: { text: '{{.IssueDate}}'} },
]

const wordCertificateVars: TemplateVariableDef[] = [
  { key: 'CertNo', label: '证明编号', type: 'string', default: 'CERT-2026-001' },
  { key: 'CertType', label: '证明类型', type: 'string', default: '产品合格证'},
  { key: 'ProductName', label: '产品名称', type: 'string', default: '304 不锈钢板材'},
  { key: 'ProductSpec', label: '规格型号', type: 'string', default: '1.2mm × 1220mm × 2440mm' },
  { key: 'Quantity', label: '数量', type: 'string', default: '200 张'},
  { key: 'BatchNo', label: '批次号', type: 'string', default: 'BATCH-2026-0618-A' },
  { key: 'Inspector', label: '检验员', type: 'string', default: '陈质检'},
  { key: 'IssueDate', label: '出具日期', type: 'date', default: '2026-06-21' },
  { key: 'ValidUntil', label: '有效期', type: 'date', default: '2027-06-20' },
]

const wordCertificateNodes = [
  { id: 'h1', type: 'heading', props: { text: '{{.CertType}}', level: 1, align: 'center' } },
  { id: 'p0', type: 'paragraph', props: { text: 'CERTIFICATE OF CONFORMANCE', align: 'center' } },
  { id: 'div0', type: 'divider', props: {} },
  { id: 'p1', type: 'paragraph', props: { text: '证明编号：{{.CertNo}}'} },
  { id: 'p2', type: 'paragraph', props: { text: '本公司郑重声明，下列产品经严格检验，符合相关技术标准与合同要求，特此证明合格，准予出厂。'} },
  { id: 'h2', type: 'heading', props: { text: '产品信息', level: 3, align: 'left' } },
  { id: 'l1', type: 'listItem', props: { text: '产品名称：{{.ProductName}}'} },
  { id: 'l2', type: 'listItem', props: { text: '规格型号：{{.ProductSpec}}'} },
  { id: 'l3', type: 'listItem', props: { text: '数量：{{.Quantity}}'} },
  { id: 'l4', type: 'listItem', props: { text: '批次号：{{.BatchNo}}'} },
  { id: 'h3', type: 'heading', props: { text: '检验信息', level: 3, align: 'left' } },
  { id: 'l5', type: 'listItem', props: { text: '检验员：{{.Inspector}}'} },
  { id: 'l6', type: 'listItem', props: { text: '出具日期：{{.IssueDate}}'} },
  { id: 'l7', type: 'listItem', props: { text: '有效期至：{{.ValidUntil}}'} },
  { id: 'c1', type: 'callout', props: { text: '本证书仅对所列批次产品有效，复印件无效。', variant: 'warning', icon: '⚠'} },
  { id: 'sig1', type: 'signature', props: { role: '质量负责人', name: '{{.Inspector}}', date: '{{.IssueDate}}', showLine: true } },
  { id: 'p10', type: 'paragraph', props: { text: '签发单位（盖章）', align: 'right' } },
]

// ============ 3. 精美电子表格类预设 ============
const spreadsheetDashboardVars: TemplateVariableDef[] = [
  { key: 'ReportTitle', label: '报表标题', type: 'string', default: '2026 Q2 销售业绩仪表盘'},
  { key: 'Period', label: '统计周期', type: 'string', default: '2026 Q2' },
  { key: 'TotalRevenue', label: '总营收', type: 'number', default: 8642000 },
  { key: 'TotalCost', label: '总成本', type: 'number', default: 5320000 },
  { key: 'GrossProfit', label: '毛利润', type: 'number', default: 3322000 },
  { key: 'GrossMargin', label: '毛利率 (%)', type: 'number', default: 38.4 },
  { key: 'NewCustomers', label: '新增客户', type: 'number', default: 42 },
  { key: 'ReorderRate', label: '复购率 (%)', type: 'number', default: 68.5 },
]

const spreadsheetDashboardNodes = [
  { id: 'h1', type: 'heading', props: { text: '{{.ReportTitle}}', level: 1, align: 'center' } },
  { id: 'p1', type: 'paragraph', props: { text: '数据周期：{{.Period}} | 报表日期：2026-06-21', align: 'center' } },
  { id: 'div1', type: 'divider', props: {} },
  { id: 'dt1', type: 'dataTable', props: {
    caption: '表 1 关键经营指标',
    columns: '[\n ? {"label" : "指标","key":"metric","width":"30%","align":"left"},\n ? {"label" : "本期","key":"current","align":"right","format":"currency"},\n ? {"label" : "上期","key":"previous","align":"right","format":"currency"},\n ? {"label" : "环比","key":"delta","align":"right","format":"percent"}\n]',
    rows: '[\n ? {"metric" : "总营收","current":8642000,"previous":7820000,"delta":10.51},\n ? {"metric" : "总成本","current":5320000,"previous":4980000,"delta":6.83},\n ? {"metric" : "毛利润","current":3322000,"previous":2840000,"delta":16.97},\n ? {"metric" : "新增客户","current":42,"previous":36,"delta":16.67},\n ? {"metric" : "复购率","current":68.5,"previous":62.3,"delta":9.95}\n]',
    striped: true, bordered: true, compact: false, highlightColumn: 'metric',
  } },
  { id: 'ch1', type: 'chart', props: { title: '各业务线营收占比', kind: 'pie', labels: '["产品A","产品B","产品C","服务","其他"]', series: '[{"name":"营收(万元)","data":[3248,2890,1560,762,182],"color":"#1e40af"}]', height: 320, showLegend: true, showValue: true } },
  { id: 'dt2', type: 'dataTable', props: {
    caption: '表 2 各业务线营收明细',
    columns: '[\n ? {"label" : "业务线","key":"line","width":"35%","align":"left"},\n ? {"label" : "营收","key":"revenue","align":"right","format":"currency"},\n ? {"label" : "成本","key":"cost","align":"right","format":"currency"},\n ? {"label" : "利润","key":"profit","align":"right","format":"currency"},\n ? {"label" : "毛利率","key":"margin","align":"right","format":"percent"}\n]',
    rows: '[\n ? {"line" : "产品线 A","revenue":3248000,"cost":1820000,"profit":1428000,"margin":43.97},\n ? {"line" : "产品线 B","revenue":2890000,"cost":1890000,"profit":1000000,"margin":34.60},\n ? {"line" : "产品线 C","revenue":1560000,"cost":980000,"profit":580000,"margin":37.18},\n ? {"line" : "服务收入","revenue":762000,"cost":450000,"profit":312000,"margin":40.94},\n ? {"line" : "其他","revenue":182000,"cost":180000,"profit":2000,"margin":1.10}\n]',
    striped: true, bordered: true, compact: true, highlightColumn: '',
  } },
  { id: 'qb1', type: 'quoteBlock', props: { text: '营收同比增长 10.5%，毛利率提升 1.2 个百分点，整体经营趋势向好。', author: '战略分析', accent: '#1e40af', size: 'large' } },
]

const spreadsheetReconciliationVars: TemplateVariableDef[] = [
  { key: 'Period', label: '对账周期', type: 'string', default: '2026-06' },
  { key: 'CustomerName', label: '客户名称', type: 'string', default: '华东智造集团'},
  { key: 'BeginningBalance', label: '期初余额', type: 'number', default: 156000 },
  { key: 'TotalSales', label: '本期销售', type: 'number', default: 528000 },
  { key: 'TotalReceipts', label: '本期收款', type: 'number', default: 480000 },
  { key: 'EndingBalance', label: '期末余额', type: 'number', default: 204000 },
]

const spreadsheetReconciliationNodes = [
  { id: 'h1', type: 'heading', props: { text: '客 户 对 账 单', level: 1, align: 'center' } },
  { id: 'p1', type: 'paragraph', props: { text: '对账周期：{{.Period}}', align: 'center' } },
  { id: 'p2', type: 'paragraph', props: { text: '客户名称：{{.CustomerName}}', align: 'center' } },
  { id: 'div1', type: 'divider', props: {} },
  { id: 'dt1', type: 'dataTable', props: {
    caption: '表 1 往来明细',
    columns: '[\n ? {"label" : "日期","key":"date","width":"20%","align":"left"},\n ? {"label" : "单据","key":"doc","width":"20%","align":"left"},\n ? {"label" : "摘要","key":"memo","width":"30%","align":"left"},\n ? {"label" : "借方","key":"debit","align":"right","format":"currency"},\n ? {"label" : "贷方","key":"credit","align":"right","format":"currency"},\n ? {"label" : "余额","key":"balance","align":"right","format":"currency"}\n]',
    rows: '[\n ? {"date" : "2026-06-01","doc":"期初","memo":"期初余额","debit":156000,"credit":0,"balance":156000},\n ? {"date" : "2026-06-08","doc":"SO-001","memo":"销售出库","debit":128000,"credit":0,"balance":284000},\n ? {"date" : "2026-06-15","doc":"RC-001","memo":"收款","debit":0,"credit":180000,"balance":104000},\n ? {"date" : "2026-06-22","doc":"SO-002","memo":"销售出库","debit":228000,"credit":0,"balance":332000},\n ? {"date" : "2026-06-28","doc":"RC-002","memo":"收款","debit":0,"credit":300000,"balance":32000},\n ? {"date" : "2026-06-30","doc":"调整","memo":"其他","debit":172000,"credit":0,"balance":204000}\n]',
    striped: true, bordered: true, compact: false, highlightColumn: 'balance',
  } },
  { id: 'dt2', type: 'dataTable', props: {
    caption: '表 2 余额汇总',
    columns: '[\n ? {"label" : "项目","key":"item","width":"40%","align":"left"},\n ? {"label" : "金额","key":"amount","align":"right","format":"currency"}\n]',
    rows: '[\n ? {"item" : "期初余额","amount":156000},\n ? {"item" : "本期销售合计","amount":528000},\n ? {"item" : "本期收款合计","amount":480000},\n ? {"item" : "期末余额","amount":204000}\n]',
    striped: true, bordered: true, compact: true, highlightColumn: 'amount',
  } },
  { id: 'sig1', type: 'signature', props: { role: '客户确认', name: '', date: '', showLine: true } },
]

// ============ 4. Web 3.0 现代 Web 类预设 ============
const web3LandingVars: TemplateVariableDef[] = [
  { key: 'Brand', label: '品牌名', type: 'string', default: '智造云'},
  { key: 'Slogan', label: '口号', type: 'string', default: '让工业制造更智能'},
  { key: 'Hero', label: '主标题', type: 'string', default: '一站式智能制造协同平台'},
  { key: 'Subhero', label: '副标题', type: 'string', default: '从订单到交付，全流程数字化、可视化、智能化'},
  { key: 'CTA', label: '行动号召', type: 'string', default: '免费试用'},
  { key: 'Feature1', label: '特性 1', type: 'string', default: '全流程追溯：每个产品、每个工序、每个零件都可追溯'},
  { key: 'Feature2', label: '特性 2', type: 'string', default: '实时数据看板：经营、生产、质量一目了然'},
  { key: 'Feature3', label: '特性 3', type: 'string', default: 'AI 智能分析：自动识别异常、预测风险'},
  { key: 'CustomerCount', label: '客户数', type: 'string', default: '500+'},
  { key: 'IndustryCount', label: '行业数', type: 'string', default: '20+'},
  { key: 'DataVolume', label: '日均数据量', type: 'string', default: '100万+'},
]

const web3LandingNodes = [
  { id: 'sec1', type: 'sectionHeader', props: { number: '', title: '{{.Hero}}', subtitle: '{{.Subhero}}', accent: '#1e40af', layout: 'standard' } },
  { id: 'qb1', type: 'quoteBlock', props: { text: '{{.Slogan}}', author: '{{.Brand}}', accent: '#1e40af', size: 'xlarge' } },
  { id: 'btn1', type: 'button', props: { text: '{{.CTA}}', btnType: 'primary', action: 'none' } },
  { id: 'sec2', type: 'sectionHeader', props: { number: '01', title: '核心能力', subtitle: 'Core Capabilities', accent: '#1e40af', layout: 'standard' } },
  { id: 'db1', type: 'dataBlock', props: { title: '产品三大核心能力', icon: '⚡', items: '[{"label":"{{.Feature1}}","value":""},{"label":"{{.Feature2}}","value":""},{"label":"{{.Feature3}}","value":""}]', layout: 'column', accent: '#1e40af' } },
  { id: 'sec3', type: 'sectionHeader', props: { number: '02', title: '数据说话', subtitle: 'By the Numbers', accent: '#1e40af', layout: 'standard' } },
  { id: 'mb1', type: 'metricsCard', props: { label: '企业客户', value: '{{.CustomerCount}}', delta: '', unit: '家', icon: '🏢', accent: '#1e40af', layout: 'hero' } },
  { id: 'mb2', type: 'metricsCard', props: { label: '覆盖行业', value: '{{.IndustryCount}}', delta: '', unit: '个', icon: '🌐', accent: '#10b981', layout: 'hero' } },
  { id: 'mb3', type: 'metricsCard', props: { label: '日均处理', value: '{{.DataVolume}}', delta: '', unit: '条', icon: '📊', accent: '#3b82f6', layout: 'hero' } },
  { id: 'sec4', type: 'sectionHeader', props: { number: '03', title: '客户成功故事', subtitle: 'Customer Stories', accent: '#1e40af', layout: 'standard' } },
  { id: 'qb2', type: 'quoteBlock', props: { text: '「自从使用智造云后，我们的生产效率提升了 35%，不良率下降了 60%。」', author: '—— 华东智造集团 CIO', accent: '#10b981', size: 'large' } },
]

const web3ProductVars: TemplateVariableDef[] = [
  { key: 'ProductName', label: '产品名', type: 'string', default: '智造云 MES' },
  { key: 'Tagline', label: '标语', type: 'string', default: '让车间管理像玩游戏一样简单'},
  { key: 'Intro', label: '介绍', type: 'string', default: '专为离散制造业打造的执行系统，让生产计划、车间执行、质量管理、设备管理一目了然。'},
  { key: 'Module1', label: '模块 1', type: 'string', default: '生产计划：可视化的工单排程，智能优化产能'},
  { key: 'Module2', label: '模块 2', type: 'string', default: '车间执行：扫码报工，实时进度透明'},
  { key: 'Module3', label: '模块 3', type: 'string', default: '质量管理：SPC 实时分析，异常自动告警'},
  { key: 'Module4', label: '模块 4', type: 'string', default: '设备管理：OEE 自动计算，维保智能提醒'},
]

const web3ProductNodes = [
  { id: 'h1', type: 'heading', props: { text: '{{.ProductName}}', level: 1, align: 'center' } },
  { id: 'qb1', type: 'quoteBlock', props: { text: '{{.Tagline}}', author: '产品介绍', accent: '#1e40af', size: 'xlarge' } },
  { id: 'p1', type: 'paragraph', props: { text: '{{.Intro}}', align: 'left' } },
  { id: 'sec1', type: 'sectionHeader', props: { number: '01', title: '核心模块', subtitle: 'Core Modules', accent: '#1e40af', layout: 'standard' } },
  { id: 'db1', type: 'dataBlock', props: { title: '四大核心模块', icon: '🧩', items: '[{"label":"{{.Module1}}","value":""},{"label":"{{.Module2}}","value":""},{"label":"{{.Module3}}","value":""},{"label":"{{.Module4}}","value":""}]', layout: 'column', accent: '#1e40af' } },
  { id: 'sec2', type: 'sectionHeader', props: { number: '02', title: '客户价值', subtitle: 'Why Choose Us', accent: '#1e40af', layout: 'standard' } },
  { id: 'ch1', type: 'chart', props: { title: '客户价值提升（典型案例）', kind: 'bar', labels: '["生产效率","不良率下降","库存周转","设备OEE"]', series: '[{"name":"提升幅度(%)","data":[35,-60,45,28],"color":"#10b981"}]', height: 280, showLegend: true, showValue: true } },
  { id: 'btn1', type: 'button', props: { text: '预约演示', btnType: 'primary', action: 'none' } },
]

// ============ 5. Web 4.0 AI 增强类预设 ============
const web4AIInsightVars: TemplateVariableDef[] = [
  { key: 'InsightTitle', label: '洞察报告标题', type: 'string', default: 'AI 智能洞察：2026 Q2 经营质量报告'},
  { key: 'Period', label: '分析周期', type: 'string', default: '2026 Q2' },
  { key: 'TotalRevenue', label: '营收', type: 'number', default: 8642000 },
  { key: 'YoY', label: '同比 (%)', type: 'number', default: 18.4 },
  { key: 'AIConfidence', label: 'AI 置信度 (%)', type: 'number', default: 92.5 },
  { key: 'AnomalyCount', label: '异常数', type: 'number', default: 3 },
  { key: 'Prediction', label: 'Q3 预测', type: 'string', default: '预计营收 9800 万元（±5%），环比增长 13.4%'},
  { key: 'Recommendation', label: 'AI 建议', type: 'string', default: '建议增加产线 B 的产能 15%，并启动客户回访计划提升复购率'},
  { key: 'ModelVersion', label: 'AI 模型版本', type: 'string', default: 'InsightNet v3.2' },
]

const web4AIInsightNodes = [
  { id: 'rh', type: 'reportHeader', props: { title: '{{.InsightTitle}}', subtitle: 'AI-Powered Insight Report', company: '智造云 AI Lab', date: '{{.Period}}', logoUrl: '', showPage: true, bgColor: '#7c3aed' } },
  { id: 'sec1', type: 'sectionHeader', props: { number: '01', title: 'AI 执行摘要', subtitle: 'AI Executive Summary', accent: '#7c3aed', layout: 'sidebar' } },
  { id: 'qb1', type: 'quoteBlock', props: { text: '{{.Prediction}}', author: 'AI 预测引擎 · 置信度 {{.AIConfidence}}%', accent: '#7c3aed', size: 'xlarge' } },
  { id: 'mb1', type: 'metricsCard', props: { label: '本期营收', value: '{{.TotalRevenue}}', delta: '+{{.YoY}}%', unit: '元', icon: '💎', accent: '#7c3aed', layout: 'standard' } },
  { id: 'mb2', type: 'metricsCard', props: { label: 'AI 置信度', value: '{{.AIConfidence}}%', delta: '+1.2%', unit: '', icon: '🎯', accent: '#10b981', layout: 'standard' } },
  { id: 'mb3', type: 'metricsCard', props: { label: '检测异常', value: '{{.AnomalyCount}}', delta: '-2', unit: '项', icon: '⚠', accent: '#f59e0b', layout: 'standard' } },
  { id: 'mb4', type: 'metricsCard', props: { label: 'AI 模型', value: '{{.ModelVersion}}', delta: '', unit: '', icon: '🧠', accent: '#3b82f6', layout: 'standard' } },
  { id: 'sec2', type: 'sectionHeader', props: { number: '02', title: 'AI 关键发现', subtitle: 'Key Findings', accent: '#7c3aed', layout: 'sidebar' } },
  { id: 'db1', type: 'dataBlock', props: { title: 'AI 自动识别的关键洞察', icon: '🔮', items: '[\n ? {"label" : "营收增长引擎","value":"产品线 A 贡献 38% 增量"},\n ? {"label" : "风险预警","value":"原料价格上涨 8%，Q3 成本可能上升"},\n ? {"label" : "客户行为","value":"3 家头部客户复购率下降，需关注"},\n ? {"label" : "运营优化","value":"产线 B 排程冲突 5 次/周"},\n ? {"label" : "增长机会","value":"华东市场渗透率仅 12%，空间巨大"}\n]', layout: 'column', accent: '#7c3aed' } },
  { id: 'sec3', type: 'sectionHeader', props: { number: '03', title: '趋势预测', subtitle: 'Trend Forecasting', accent: '#7c3aed', layout: 'sidebar' } },
  { id: 'ch1', type: 'chart', props: { title: '未来 4 个季度营收预测（AI 模型）', kind: 'area', labels: '["Q2 2026","Q3 2026","Q4 2026","Q1 2027"]', series: '[{"name":"实际/预测营收(万元)","data":[864,980,1120,1280],"color":"#7c3aed"},{"name":"置信区间上限","data":[864,1029,1206,1434],"color":"#a78bfa"},{"name":"置信区间下限","data":[864,931,1034,1126],"color":"#c4b5fd"}]', height: 320, showLegend: true, showValue: false } },
  { id: 'sec4', type: 'sectionHeader', props: { number: '04', title: 'AI 建议', subtitle: 'AI Recommendations', accent: '#7c3aed', layout: 'sidebar' } },
  { id: 'c1', type: 'callout', props: { text: '{{.Recommendation}}', variant: 'info', icon: '💡'} },
  { id: 'sig1', type: 'signature', props: { role: 'AI 报告签发', name: '{{.ModelVersion}}', date: '2026-06-21', showLine: true } },
  { id: 'rf', type: 'reportFooter', props: { text: 'AI 自动生成 · 仅供参考', showPageNumber: true, pageFormat: 'chinese', borderColor: '#7c3aed' } },
]

const web4DashboardVars: TemplateVariableDef[] = [
  { key: 'DashboardTitle', label: '仪表盘标题', type: 'string', default: '实时运营仪表盘'},
  { key: 'RefreshTime', label: '刷新时间', type: 'string', default: '2026-06-21 14:30:00' },
  { key: 'ActiveOrders', label: '在制工单', type: 'number', default: 42 },
  { key: 'TodayOutput', label: '今日产量', type: 'number', default: 1280 },
  { key: 'QualityRate', label: '实时合格率', type: 'number', default: 99.2 },
  { key: 'EquipmentOEE', label: '设备 OEE', type: 'number', default: 86.5 },
]

const web4DashboardNodes = [
  { id: 'h1', type: 'heading', props: { text: '{{.DashboardTitle}}', level: 1, align: 'center' } },
  { id: 'p1', type: 'paragraph', props: { text: '数据刷新时间：{{.RefreshTime}} · AI 自动分析中', align: 'center' } },
  { id: 'div1', type: 'divider', props: {} },
  { id: 'sec1', type: 'sectionHeader', props: { number: '01', title: '实时 KPI', subtitle: 'Live KPIs', accent: '#7c3aed', layout: 'sidebar' } },
  { id: 'mb1', type: 'metricsCard', props: { label: '在制工单', value: '{{.ActiveOrders}}', delta: '+5', unit: '个', icon: '📋', accent: '#7c3aed', layout: 'hero' } },
  { id: 'mb2', type: 'metricsCard', props: { label: '今日产量', value: '{{.TodayOutput}}', delta: '+12%', unit: '件', icon: '📦', accent: '#10b981', layout: 'hero' } },
  { id: 'mb3', type: 'metricsCard', props: { label: '实时合格率', value: '{{.QualityRate}}%', delta: '+0.3%', unit: '', icon: '✅', accent: '#3b82f6', layout: 'hero' } },
  { id: 'mb4', type: 'metricsCard', props: { label: '设备 OEE', value: '{{.EquipmentOEE}}%', delta: '+1.8%', unit: '', icon: '⚙', accent: '#f59e0b', layout: 'hero' } },
  { id: 'sec2', type: 'sectionHeader', props: { number: '02', title: 'AI 异常检测', subtitle: 'AI Anomaly Detection', accent: '#7c3aed', layout: 'sidebar' } },
  { id: 'c1', type: 'callout', props: { text: 'AI 检测到产线 3 号设备的振动信号异常（置信度 87%），建议安排预防性维护。', variant: 'warning', icon: '🤖'} },
  { id: 'ch1', type: 'chart', props: { title: '近 24 小时关键指标', kind: 'line', labels: '["00","04","08","12","16","20","24"]', series: '[{"name":"产量","data":[180,120,260,340,320,280,200],"color":"#7c3aed"},{"name":"合格率","data":[99,98,99,99,99,99,99],"color":"#10b981"}]', height: 280, showLegend: true, showValue: false } },
]

// ============ 注册到 templateRegistry ============
import { templateRegistry } from './templates'

export function registerBuiltInTemplates() {
  // --- PDF 报告 ---
  templateRegistry.register({
    meta: { id: 'pdf-quality-quarterly', title: '质量分析季报', description: 'A4 横向 PDF 报告模板，含执行摘要、关键指标、图表、改善措施', category: 'pdf-report', icon: '📊', tags: ['报告', '质量', 'PDF'], variables: pdfReportVars, themeId: 'corporate' },
    document: buildFlatDoc('pdf-quality-quarterly', '质量分析季报', pdfReportNodes, pdfReportNodes.map(n => n.id)),
    initialValues: Object.fromEntries(pdfReportVars.map(v => [v.key, v.default])),
  })
  templateRegistry.register({
    meta: { id: 'pdf-operations-monthly', title: '运营月报', description: '运营 KPI 月度报告，4 大指标卡 + 趋势图 + 数据表', category: 'pdf-report', icon: '📈', tags: ['报告', '运营', 'PDF'], variables: pdfReportVars, themeId: 'corporate' },
    document: buildFlatDoc('pdf-operations-monthly', '运营月报', pdfReportNodes, pdfReportNodes.map(n => n.id)),
    initialValues: Object.fromEntries(pdfReportVars.map(v => [v.key, v.default])),
  })

  // --- Word 文档 ---
  templateRegistry.register({
    meta: { id: 'word-purchase-contract', title: '采购合同', description: '标准采购合同模板，含甲乙方、标的、交付、质量、争议条款', category: 'word-document', icon: '📄', tags: ['合同', '采购', 'Word'], variables: wordContractVars, themeId: 'official' },
    document: buildFlatDoc('word-purchase-contract', '采购合同', wordContractNodes, wordContractNodes.map(n => n.id)),
    initialValues: Object.fromEntries(wordContractVars.map(v => [v.key, v.default])),
  })
  templateRegistry.register({
    meta: { id: 'word-official-notice', title: '公文通知', description: '企业公文通知模板，含文件编号、主送、事由、正文、签发', category: 'word-document', icon: '📜', tags: ['公文', '通知', 'Word'], variables: wordOfficialVars, themeId: 'official' },
    document: buildFlatDoc('word-official-notice', '公文通知', wordOfficialNodes, wordOfficialNodes.map(n => n.id)),
    initialValues: Object.fromEntries(wordOfficialVars.map(v => [v.key, v.default])),
  })
  templateRegistry.register({
    meta: { id: 'word-certificate', title: '产品合格证', description: '产品合格证/证明书模板，含产品信息、检验信息、有效期', category: 'word-document', icon: '🏅', tags: ['证明', '合格证', 'Word'], variables: wordCertificateVars, themeId: 'official' },
    document: buildFlatDoc('word-certificate', '产品合格证', wordCertificateNodes, wordCertificateNodes.map(n => n.id)),
    initialValues: Object.fromEntries(wordCertificateVars.map(v => [v.key, v.default])),
  })

  // --- 精美电子表格 ---
  templateRegistry.register({
    meta: { id: 'sheet-business-dashboard', title: '经营仪表盘', description: '经营仪表盘表格：关键指标表 + 占比图 + 明细表 + 结论', category: 'spreadsheet', icon: '📊', tags: ['表格', '仪表盘', 'Excel'], variables: spreadsheetDashboardVars, themeId: 'modern' },
    document: buildFlatDoc('sheet-business-dashboard', '经营仪表盘', spreadsheetDashboardNodes, spreadsheetDashboardNodes.map(n => n.id)),
    initialValues: Object.fromEntries(spreadsheetDashboardVars.map(v => [v.key, v.default])),
  })
  templateRegistry.register({
    meta: { id: 'sheet-customer-reconciliation', title: '客户对账单', description: '客户往来对账单，明细表 + 余额汇总 + 客户确认签字', category: 'spreadsheet', icon: '💰', tags: ['表格', '对账', 'Excel'], variables: spreadsheetReconciliationVars, themeId: 'modern' },
    document: buildFlatDoc('sheet-customer-reconciliation', '客户对账单', spreadsheetReconciliationNodes, spreadsheetReconciliationNodes.map(n => n.id)),
    initialValues: Object.fromEntries(spreadsheetReconciliationVars.map(v => [v.key, v.default])),
  })

  // --- Web 3.0 现代 Web ---
  templateRegistry.register({
    meta: { id: 'web3-saas-landing', title: 'SaaS 产品落地页', description: '现代 Web 3.0 风格 SaaS 落地页：英雄区、能力区、数据区、案例区', category: 'web3', icon: '🌐', tags: ['Web3.0', '落地页', '营销'], variables: web3LandingVars, themeId: 'web3' },
    document: buildFlatDoc('web3-saas-landing', 'SaaS 落地页', web3LandingNodes, web3LandingNodes.map(n => n.id)),
    initialValues: Object.fromEntries(web3LandingVars.map(v => [v.key, v.default])),
  })
  templateRegistry.register({
    meta: { id: 'web3-product-intro', title: '产品介绍页', description: '产品介绍页：产品名、标语、介绍、核心模块、客户价值、CTA', category: 'web3', icon: '🚀', tags: ['Web3.0', '产品', '介绍'], variables: web3ProductVars, themeId: 'web3' },
    document: buildFlatDoc('web3-product-intro', '产品介绍', web3ProductNodes, web3ProductNodes.map(n => n.id)),
    initialValues: Object.fromEntries(web3ProductVars.map(v => [v.key, v.default])),
  })

  // --- Web 4.0 AI 增强 ---
  templateRegistry.register({
    meta: { id: 'web4-ai-insight-report', title: 'AI 智能洞察报告', description: 'AI 驱动的洞察报告：执行摘要、关键发现、趋势预测、AI 建议', category: 'web4', icon: '🤖', tags: ['Web4.0', 'AI', '洞察'], variables: web4AIInsightVars, themeId: 'web4' },
    document: buildFlatDoc('web4-ai-insight-report', 'AI 智能洞察', web4AIInsightNodes, web4AIInsightNodes.map(n => n.id)),
    initialValues: Object.fromEntries(web4AIInsightVars.map(v => [v.key, v.default])),
  })
  templateRegistry.register({
    meta: { id: 'web4-realtime-dashboard', title: 'AI 实时仪表盘', description: 'AI 实时仪表盘：实时 KPI、异常检测、24h 趋势', category: 'web4', icon: '📡', tags: ['Web4.0', 'AI', '实时'], variables: web4DashboardVars, themeId: 'web4' },
    document: buildFlatDoc('web4-realtime-dashboard', 'AI 实时仪表盘', web4DashboardNodes, web4DashboardNodes.map(n => n.id)),
    initialValues: Object.fromEntries(web4DashboardVars.map(v => [v.key, v.default])),
  })
}
