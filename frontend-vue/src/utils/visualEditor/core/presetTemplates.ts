/**
 * core/presetTemplates.ts
 *
 * 预置模板库：
 *  - PDF 报告模板（商业分析、年度总结、项目验收）
 *  - Word 文档模板（会议纪要、合同草稿、通知）
 *  - 精美电子表格模板（销售月报、财务预算、KPI 看板）
 *  - Web 3.0 / Web 4.0（AI）现代 HTML 模板
 *
 * 使用：本模块在被 import 时自动将模板注册到 templates.ts 的 registry。
 */

import type { EditorDocument, VisualNode } from './types'
import { templateRegistry, type Template } from './templates'

let nodeIdCounter = 0
function nid(prefix = 'n'): string {
  nodeIdCounter++
  return `${prefix}-${Date.now().toString(36)}-${nodeIdCounter}`
}

function makeDoc(title: string, children: VisualNode[], rootParentId = null): EditorDocument {
  const rootId = nid('root')
  const root: VisualNode = {
    id: rootId, type: 'doc', parentId: rootParentId,
    index: 'n0', props: {}, children: children.map((c) => c.id),
  }
  // 修正 parentId
  children.forEach((c) => (c.parentId = rootId))
  const nodes: Record<string, VisualNode> = { [rootId]: root }
  children.forEach((c) => (nodes[c.id] = c))
  return {
    id: nid('doc'),
    type: 'document',
    nodes,
    rootId,
    meta: { title, background: '#ffffff', zoom: 1, scrollX: 0, scrollY: 0 },
  }
}

function node(type: string, props: Record<string, any>, extra: Partial<VisualNode> = {}): VisualNode {
  return {
    id: nid(type),
    type,
    parentId: null,
    index: 'n0',
    props,
    children: [],
    ...extra,
  }
}

// ============ PDF 报告模板 ============

const pdfBusinessReview: Template = {
  meta: {
    id: 'pdf-business-review',
    title: '商业分析报告',
    description: '含封面、目录、关键指标、数据表、图表、引用与签名页的标准商业分析报告。',
    category: 'pdf-report',
    icon: '📊',
    tags: ['PDF', '商业', '分析', 'KPI', '图表'],
    themeId: 'classic-blue',
    variables: [
      { key: 'company', label: '公司名称', type: 'string', default: '示例科技有限公司'},
      { key: 'reportTitle', label: '报告标题', type: 'string', default: '2025 年度商业分析报告'},
      { key: 'author', label: '作者', type: 'string', default: '战略分析部'},
      { key: 'today', label: '日期', type: 'string', default: new Date().toISOString().slice(0, 10) },
    ],
  },
  initialValues: {
    company: '示例科技有限公司',
    reportTitle: '2025 年度商业分析报告',
    author: '战略分析部',
    today: new Date().toISOString().slice(0, 10),
  },
  document: makeDoc('商业分析报告', [
    node('reportHeader', {
      title: '{{reportTitle}}',
      subtitle: 'Business Review · {{company}}',
      company: '{{company}}',
      date: '{{today}}',
      showPage: true,
      bgColor: '',
    }),
    node('toc', { title: '目录', auto: true, level: 3, showPage: true }),
    node('sectionHeader', { number: '01', title: '执行摘要', subtitle: 'Executive Summary', accent: '#1e40af' }),
    node('paragraph', { text: '本报告总结了 {{company}} 在本年度的整体业务表现、关键数据洞察与下一年度战略建议。基于四个季度的汇总数据，本报告旨在为董事会与管理层提供决策参考。', align: 'left' }),
    node('quoteBlock', { text: '以数据驱动决策，以节奏成就增长。', author: '— 战略分析部', accent: '#1e40af', size: 'large' }),
    node('sectionHeader', { number: '02', title: '关键指标', subtitle: 'Key Metrics', accent: '#1e40af' }),
    node('metricsCard', { label: '总营收', value: '¥ 56,320,000', delta: '+18.6%', unit: '同比', icon: '💰', accent: '#1e40af', layout: 'standard' }),
    node('metricsCard', { label: '新客户数', value: '3,482', delta: '+22.1%', unit: '同比', icon: '👥', accent: '#0891b2', layout: 'standard' }),
    node('metricsCard', { label: '毛利率', value: '38.4%', delta: '+1.2pp', unit: '', icon: '📈', accent: '#16a34a', layout: 'standard' }),
    node('metricsCard', { label: 'NPS', value: '68', delta: '+4', unit: '分', icon: '⭐', accent: '#f59e0b', layout: 'standard' }),
    node('sectionHeader', { number: '03', title: '季度销售数据表', subtitle: 'Sales by Quarter', accent: '#1e40af' }),
    node('dataTable', {
      caption: '表 3-1 季度销售明细（单位：元）',
      columns: '[\n ? {"label" : "产品线","key":"name","width":"30%"},\n ? {"label" : "Q1","key":"q1","align":"right","format":"number"},\n ? {"label" : "Q2","key":"q2","align":"right","format":"number"},\n ? {"label" : "Q3","key":"q3","align":"right","format":"number"},\n ? {"label" : "Q4","key":"q4","align":"right","format":"number"},\n ? {"label" : "合计","key":"total","align":"right","format":"currency"}\n]',
      rows: '[\n ? {"name" : "产品 A","q1":3200000,"q2":3500000,"q3":4200000,"q4":4800000,"total":15700000},\n ? {"name" : "产品 B","q1":2400000,"q2":2700000,"q3":2900000,"q4":3200000,"total":11200000},\n ? {"name" : "产品 C","q1":1800000,"q2":1900000,"q3":2100000,"q4":2300000,"total":8100000},\n ? {"name" : "服务 D","q1":1500000,"q2":1800000,"q3":2200000,"q4":2600000,"total":8100000},\n ? {"name" : "合计","q1":8900000,"q2":9900000,"q3":11400000,"q4":12900000,"total":43100000}\n]',
      striped: true, bordered: true, compact: false, highlightColumn: 'total',
    }),
    node('sectionHeader', { number: '04', title: '季度趋势图表', subtitle: 'Trend Chart', accent: '#1e40af' }),
    node('chart', {
      title: '图 4-1 季度营收趋势（万元）',
      kind: 'column',
      labels: '["Q1","Q2","Q3","Q4"]',
      series: '[\n ? {"name" : "营收","data":[890,990,1140,1290],"color":"#1e40af"},\n ? {"name" : "目标","data":[900,1000,1100,1250],"color":"#ea580c"}\n]',
      height: 320, showLegend: true, showValue: true,
    }),
    node('sectionHeader', { number: '05', title: '核心发现', subtitle: 'Key Findings', accent: '#1e40af' }),
    node('dataBlock', {
      title: '年度关键发现',
      icon: '💡',
      items: '[\n ? {"label" : "活跃客户总数","value":"12,345"},\n ? {"label" : "平均客单价","value":"¥ 4,560"},\n ? {"label" : "复购率","value":"42.6%"},\n ? {"label" : "客户满意度","value":"92 分"}\n]',
      layout: 'grid', accent: '#1e40af',
    }),
    node('callout', { text: '提示：所有数据均已脱敏，仅用于报告演示。', variant: 'info', icon: 'ℹ️'}),
    node('sectionHeader', { number: '06', title: '签署页', subtitle: 'Signatures', accent: '#1e40af' }),
    node('signature', { role: '撰写人', name: '{{author}}', date: '{{today}}', showLine: true }),
    node('signature', { role: '审核人', name: '', date: '', showLine: true }),
    node('signature', { role: '审批人', name: '', date: '', showLine: true }),
    node('pageBreak', {}),
    node('reportFooter', { text: '{{company}} · {{reportTitle}} · 机密文件', showPageNumber: true, pageFormat: 'chinese' }),
  ]),
}

const pdfAnnualReport: Template = {
  meta: {
    id: 'pdf-annual-report',
    title: '年度总结报告',
    description: '带水印的年度总结报告，适合总结与对外发布。',
    category: 'pdf-report',
    icon: '📅',
    tags: ['PDF', '年度', '总结'],
    themeId: 'royal-purple',
    variables: [
      { key: 'company', label: '公司名称', type: 'string', default: '紫金集团'},
      { key: 'year', label: '年份', type: 'string', default: '2025' },
      { key: 'author', label: '作者', type: 'string', default: '总裁办'},
      { key: 'today', label: '发布日期', type: 'string', default: new Date().toISOString().slice(0, 10) },
    ],
  },
  initialValues: { company: '紫金集团', year: '2025', author: '总裁办', today: new Date().toISOString().slice(0, 10) },
  document: makeDoc('年度总结报告', [
    node('watermark', { text: '{{company}} 内部使用', opacity: 0.07, rotate: -30, color: '#7c3aed', fontSize: 48 }),
    node('reportHeader', {
      title: '{{year}} 年度总结报告',
      subtitle: '{{company}} Annual Report {{year}}',
      company: '{{company}}',
      date: '{{today}}',
      showPage: false,
    }),
    node('toc', { title: '目录', auto: true, level: 3, showPage: true }),
    node('sectionHeader', { number: '一', title: '整体业绩回顾', subtitle: 'Overall Performance', accent: '#7c3aed' }),
    node('paragraph', { text: '{{year}} 年，{{company}} 在全体员工的共同努力下，取得了稳步增长。全年营收与利润均创下历史新高，客户满意度持续提升。', align: 'left' }),
    node('metricsCard', { label: '全年营收', value: '¥ 5.63 亿', delta: '+18.6%', unit: 'YoY', icon: '💰', accent: '#7c3aed', layout: 'hero' }),
    node('metricsCard', { label: '净利润', value: '¥ 9,420 万', delta: '+24.1%', unit: 'YoY', icon: '📈', accent: '#a855f7', layout: 'hero' }),
    node('sectionHeader', { number: '二', title: '业务板块表现', subtitle: 'Segment Review', accent: '#7c3aed' }),
    node('dataTable', {
      caption: '各业务板块表现',
      columns: '[\n ? {"label" : "板块","key":"name"},\n ? {"label" : "营收（万）","key":"rev","align":"right"},\n ? {"label" : "同比","key":"yoy","align":"center"},\n ? {"label" : "利润（万）","key":"profit","align":"right"}\n]',
      rows: '[\n ? {"name" : "主业 A","rev":24500,"yoy":"+16.2%","profit":5200},\n ? {"name" : "主业 B","rev":18300,"yoy":"+22.1%","profit":3800},\n ? {"name" : "主业 C","rev":13500,"yoy":"+14.8%","profit":2420}\n]',
      striped: true, bordered: true, compact: false, highlightColumn: '',
    }),
    node('chart', {
      title: '业务板块营收结构',
      kind: 'pie',
      labels: '["主业 A","主业 B","主业 C","其他"]',
      series: '[\n ? {"name" : "营收占比","data":[24500,18300,13500,8900],"color":"#7c3aed"}\n]',
      height: 320, showLegend: true, showValue: true,
    }),
    node('reportFooter', { text: '{{company}} · {{year}} 年度总结报告', showPageNumber: true, pageFormat: 'chinese' }),
  ]),
}

const pdfProjectAcceptance: Template = {
  meta: {
    id: 'pdf-project-acceptance',
    title: '项目验收报告',
    description: '标准 IT 项目验收模板，含项目信息、验收内容、问题清单与签署。',
    category: 'pdf-report',
    icon: '✅',
    tags: ['PDF', '项目', '验收'],
    themeId: 'nature-green',
    variables: [
      { key: 'project', label: '项目名称', type: 'string', default: '智能数据平台项目'},
      { key: 'projectCode', label: '项目编号', type: 'string', default: 'PRJ-2025-018' },
      { key: 'vendor', label: '供应商', type: 'string', default: '示例供应商有限公司'},
      { key: 'today', label: '验收日期', type: 'string', default: new Date().toISOString().slice(0, 10) },
    ],
  },
  initialValues: { project: '智能数据平台项目', projectCode: 'PRJ-2025-018', vendor: '示例供应商有限公司', today: new Date().toISOString().slice(0, 10) },
  document: makeDoc('项目验收报告', [
    node('reportHeader', {
      title: '{{project}} 验收报告',
      subtitle: 'Project Acceptance Report',
      company: '项目编号：{{projectCode}}',
      date: '{{today}}',
      showPage: false,
    }),
    node('sectionHeader', { number: '1', title: '项目概况', subtitle: 'Overview', accent: '#15803d' }),
    node('dataBlock', {
      title: '项目基本信息',
      icon: '📑',
      items: '[\n ? {"label" : "项目名称","value":"{{project}}"},\n ? {"label" : "项目编号","value":"{{projectCode}}"},\n ? {"label" : "供应商","value":"{{vendor}}"},\n ? {"label" : "验收日期","value":"{{today}}"}\n]',
      layout: 'grid', accent: '#15803d',
    }),
    node('sectionHeader', { number: '2', title: '验收内容', subtitle: 'Deliverables', accent: '#15803d' }),
    node('dataTable', {
      caption: '验收项清单',
      columns: '[\n ? {"label" : "编号","key":"no","width":"80px","align":"center"},\n ? {"label" : "交付项","key":"item"},\n ? {"label" : "计划完成","key":"plan","align":"center"},\n ? {"label" : "实际完成","key":"actual","align":"center"},\n ? {"label" : "状态","key":"status","align":"center"}\n]',
      rows: '[\n ? {"no" : "1.1","item":"需求规格说明书","plan":"2025-01-15","actual":"2025-01-14","status":"✅ 通过"},\n ? {"no" : "1.2","item":"系统设计文档","plan":"2025-02-20","actual":"2025-02-18","status":"✅ 通过"},\n ? {"no" : "2.1","item":"核心系统上线","plan":"2025-06-30","actual":"2025-06-28","status":"✅ 通过"},\n ? {"no" : "3.1","item":"用户培训","plan":"2025-07-15","actual":"2025-07-15","status":"✅ 通过"}\n]',
      striped: true, bordered: true, compact: true, highlightColumn: 'status',
    }),
    node('sectionHeader', { number: '3', title: '遗留问题与建议', subtitle: 'Issues & Recommendations', accent: '#15803d' }),
    node('callout', { text: '共 0 项重大遗留问题。建议在上线后一个月内完成系统优化与性能调优。', variant: 'success', icon: '✅'}),
    node('reportFooter', { text: '{{project}} 验收报告 · 第 页 / 共 页', showPageNumber: true, pageFormat: 'chinese' }),
  ]),
}

// ============ Word 文档模板 ============

const wordMeetingMinutes: Template = {
  meta: {
    id: 'word-meeting-minutes',
    title: '会议纪要',
    description: '标准会议纪要模板：含参会人员、议题、决议事项、待办事项与下次安排。',
    category: 'word-document',
    icon: '🗒️',
    tags: ['Word', '会议', '纪要'],
    themeId: 'classic-blue',
    variables: [
      { key: 'meeting', label: '会议主题', type: 'string', default: 'Q3 业务回顾会'},
      { key: 'attendees', label: '参会人员', type: 'string', default: '张三、李四、王五'},
      { key: 'chair', label: '主持人', type: 'string', default: '张三'},
      { key: 'today', label: '会议日期', type: 'string', default: new Date().toISOString().slice(0, 10) },
    ],
  },
  initialValues: { meeting: 'Q3 业务回顾会', attendees: '张三、李四、王五', chair: '张三', today: new Date().toISOString().slice(0, 10) },
  document: makeDoc('会议纪要', [
    node('heading', { text: '{{meeting}} 会议纪要', level: 1, align: 'left' }),
    node('paragraph', { text: '时间：{{today}}   主持人：{{chair}}   参会：{{attendees}}'}),
    node('divider', {}),
    node('heading', { text: '一、议题回顾', level: 2, align: 'left' }),
    node('list', { ordered: true }),
    node('heading', { text: '二、决议事项', level: 2, align: 'left' }),
    node('dataTable', {
      caption: '决议事项清单',
      columns: '[\n ? {"label" : "编号","key":"no","align":"center","width":"60px"},\n ? {"label" : "决议内容","key":"content"},\n ? {"label" : "负责人","key":"owner","align":"center"},\n ? {"label" : "截止日期","key":"due","align":"center"},\n ? {"label" : "状态","key":"status","align":"center"}\n]',
      rows: '[\n ? {"no" : "1","content":"完成 Q3 数据复盘并输出报告","owner":"李四","due":"下周五","status":"进行中"},\n ? {"no" : "2","content":"与客户对齐 Q4 销售目标","owner":"王五","due":"本月底","status":"待开始"}\n]',
      striped: false, bordered: true, compact: true, highlightColumn: '',
    }),
    node('heading', { text: '三、下次会议安排', level: 2, align: 'left' }),
    node('paragraph', { text: '下次会议预计于下月初举行，具体时间由 {{chair}} 协调确认。'}),
    node('signature', { role: '记录人', name: '{{chair}}', date: '{{today}}', showLine: true }),
  ]),
}

const wordContractDraft: Template = {
  meta: {
    id: 'word-contract-draft',
    title: '合同草稿',
    description: '标准合同草稿：合同信息、双方义务、付款条款、违约条款、签署。',
    category: 'word-document',
    icon: '📜',
    tags: ['Word', '合同', '法务'],
    themeId: 'classic-blue',
    variables: [
      { key: 'partyA', label: '甲方', type: 'string', default: '示例甲方有限公司'},
      { key: 'partyB', label: '乙方', type: 'string', default: '示例乙方有限公司'},
      { key: 'amount', label: '合同金额', type: 'string', default: '¥ 500,000' },
      { key: 'today', label: '签署日期', type: 'string', default: new Date().toISOString().slice(0, 10) },
    ],
  },
  initialValues: { partyA: '示例甲方有限公司', partyB: '示例乙方有限公司', amount: '¥ 500,000', today: new Date().toISOString().slice(0, 10) },
  document: makeDoc('合同草稿', [
    node('heading', { text: '服务合作协议', level: 1, align: 'left' }),
    node('paragraph', { text: '合同编号：SVC-{{today}}-001' }),
    node('paragraph', { text: '甲方：{{partyA}}'}),
    node('paragraph', { text: '乙方：{{partyB}}'}),
    node('divider', {}),
    node('heading', { text: '第一条 合作内容', level: 2, align: 'left' }),
    node('paragraph', { text: '根据双方友好协商，甲方委托乙方提供以下服务：（具体内容由双方确认）'}),
    node('heading', { text: '第二条 合同金额', level: 2, align: 'left' }),
    node('paragraph', { text: '本合同总金额为 {{amount}}，含税。'}),
    node('heading', { text: '第三条 付款方式', level: 2, align: 'left' }),
    node('list', { ordered: true }),
    node('heading', { text: '第四条 双方义务', level: 2, align: 'left' }),
    node('list', { ordered: true }),
    node('heading', { text: '第五条 争议解决', level: 2, align: 'left' }),
    node('paragraph', { text: '因本合同引起的任何争议，双方应通过友好协商解决；协商不成时，提交甲方所在地人民法院管辖。'}),
    node('pageBreak', {}),
    node('heading', { text: '签署页', level: 2, align: 'left' }),
    node('signature', { role: '甲方（盖章）', name: '{{partyA}}', date: '{{today}}', showLine: true }),
    node('signature', { role: '乙方（盖章）', name: '{{partyB}}', date: '{{today}}', showLine: true }),
  ]),
}

const wordNotice: Template = {
  meta: {
    id: 'word-notice',
    title: '通知/公告',
    description: '公司内部通用通知模板，含标题、正文、发布单位与日期。',
    category: 'word-document',
    icon: '📣',
    tags: ['Word', '通知', '公告'],
    themeId: 'classic-blue',
    variables: [
      { key: 'company', label: '公司名称', type: 'string', default: '示例科技有限公司'},
      { key: 'dept', label: '发布部门', type: 'string', default: '人力资源部'},
      { key: 'today', label: '发布日期', type: 'string', default: new Date().toISOString().slice(0, 10) },
    ],
  },
  initialValues: { company: '示例科技有限公司', dept: '人力资源部', today: new Date().toISOString().slice(0, 10) },
  document: makeDoc('通知', [
    node('heading', { text: '通 ? 知', level : 1, align: 'center' }),
    node('paragraph', { text: '发布单位：{{company}} / {{dept}}   日期：{{today}}', align: 'right' }),
    node('divider', {}),
    node('paragraph', { text: '全体员工：'}),
    node('paragraph', { text: '正文内容（根据实际事项调整）。'}),
    node('paragraph', { text: '特此通知。'}),
    node('signature', { role: '{{dept}}', name: '', date: '{{today}}', showLine: false }),
  ]),
}

// ============ 电子表格模板 ============

const sheetSalesMonthly: Template = {
  meta: {
    id: 'sheet-sales-monthly',
    title: '销售月报（电子表格）',
    description: '销售月报模板：关键指标、明细数据表、趋势图表、品类占比饼图。',
    category: 'spreadsheet',
    icon: '📊',
    tags: ['Excel', '销售', '月报'],
    themeId: 'spreadsheet-elegant',
    variables: [
      { key: 'month', label: '报告月份', type: 'string', default: '2025 年 10 月'},
      { key: 'dept', label: '部门', type: 'string', default: '销售部'},
    ],
  },
  initialValues: { month: '2025 年 10 月', dept: '销售部'},
  document: makeDoc('销售月报', [
    node('heading', { text: '{{month}} 销售月报', level: 1, align: 'left' }),
    node('paragraph', { text: '部门：{{dept}} · 生成时间：' + new Date().toISOString().slice(0, 10) }),
    node('metricsCard', { label: '本月销售额', value: '¥ 12.86 万', delta: '+12.4%', unit: '环比', icon: '💰', accent: '#0369a1', layout: 'standard' }),
    node('metricsCard', { label: '订单数', value: '482', delta: '+6.2%', unit: '环比', icon: '🧾', accent: '#0891b2', layout: 'standard' }),
    node('metricsCard', { label: '客单价', value: '¥ 2,668', delta: '+5.8%', unit: '环比', icon: '💳', accent: '#155e75', layout: 'standard' }),
    node('metricsCard', { label: '退货率', value: '1.8%', delta: '-0.3pp', unit: '环比', icon: '📉', accent: '#b91c1c', layout: 'standard' }),
    node('divider', {}),
    node('dataTable', {
      caption: '表 1 销售明细（按产品线）',
      columns: '[\n ? {"label" : "产品线","key":"name"},\n ? {"label" : "订单数","key":"orders","align":"right","format":"number"},\n ? {"label" : "销售额（元）","key":"amount","align":"right","format":"currency"},\n ? {"label" : "占比","key":"share","align":"right"},\n ? {"label" : "同比","key":"yoy","align":"center"}\n]',
      rows: '[\n ? {"name" : "产品 A","orders":210,"amount":520000,"share":"40.4%","yoy":"+16%"},\n ? {"name" : "产品 B","orders":148,"amount":380000,"share":"29.5%","yoy":"+12%"},\n ? {"name" : "产品 C","orders":92,"amount":240000,"share":"18.7%","yoy":"+8%"},\n ? {"name" : "其他","orders":32,"amount":146000,"share":"11.4%","yoy":"-2%"}\n]',
      striped: true, bordered: true, compact: true, highlightColumn: '',
    }),
    node('chart', {
      title: '图 1 近 6 月销售趋势（万元）',
      kind: 'line',
      labels: '["5月","6月","7月","8月","9月","10月"]',
      series: '[\n ? {"name" : "销售额","data":[98,106,112,115,114,129],"color":"#0369a1"}\n]',
      height: 300, showLegend: true, showValue: true,
    }),
    node('chart', {
      title: '图 2 品类占比',
      kind: 'pie',
      labels: '["产品 A","产品 B","产品 C","其他"]',
      series: '[\n ? {"name" : "占比","data":[40.4,29.5,18.7,11.4],"color":"#0891b2"}\n]',
      height: 280, showLegend: true, showValue: true,
    }),
    node('reportFooter', { text: '{{dept}} · {{month}} 销售月报', showPageNumber: true, pageFormat: 'simple' }),
  ]),
}

const sheetBudget: Template = {
  meta: {
    id: 'sheet-budget',
    title: '财务预算模板',
    description: '标准财务预算模板：收入、成本、费用、利润与月度拆解。',
    category: 'spreadsheet',
    icon: '💰',
    tags: ['Excel', '财务', '预算'],
    themeId: 'spreadsheet-elegant',
    variables: [
      { key: 'year', label: '年度', type: 'string', default: '2026' },
      { key: 'dept', label: '部门', type: 'string', default: '财务部'},
    ],
  },
  initialValues: { year: '2026', dept: '财务部'},
  document: makeDoc('财务预算', [
    node('heading', { text: '{{year}} 年度财务预算', level: 1, align: 'left' }),
    node('paragraph', { text: '编制部门：{{dept}}'}),
    node('dataTable', {
      caption: '表 1-1 损益预算（单位：万元）',
      columns: '[\n ? {"label" : "项目","key":"name"},\n ? {"label" : "Q1","key":"q1","align":"right"},\n ? {"label" : "Q2","key":"q2","align":"right"},\n ? {"label" : "Q3","key":"q3","align":"right"},\n ? {"label" : "Q4","key":"q4","align":"right"},\n ? {"label" : "合计","key":"total","align":"right"}\n]',
      rows: '[\n ? {"name" : "营业收入","q1":2400,"q2":2600,"q3":2700,"q4":2900,"total":10600},\n ? {"name" : "营业成本","q1":-1400,"q2":-1520,"q3":-1580,"q4":-1700,"total":-6200},\n ? {"name" : "毛利","q1":1000,"q2":1080,"q3":1120,"q4":1200,"total":4400},\n ? {"name" : "销售费用","q1":-320,"q2":-340,"q3":-360,"q4":-400,"total":-1420},\n ? {"name" : "管理费用","q1":-220,"q2":-230,"q3":-240,"q4":-250,"total":-940},\n ? {"name" : "研发费用","q1":-280,"q2":-290,"q3":-300,"q4":-320,"total":-1190},\n ? {"name" : "税前利润","q1":180,"q2":220,"q3":220,"q4":230,"total":850}\n]',
      striped: true, bordered: true, compact: true, highlightColumn: 'total',
    }),
    node('chart', {
      title: '图 1-1 季度营收与成本',
      kind: 'column',
      labels: '["Q1","Q2","Q3","Q4"]',
      series: '[\n ? {"name" : "营收","data":[2400,2600,2700,2900],"color":"#0369a1"},\n ? {"name" : "成本","data":[-1400,-1520,-1580,-1700],"color":"#b91c1c"}\n]',
      height: 300, showLegend: true, showValue: false,
    }),
    node('reportFooter', { text: '{{year}} 年度财务预算 · 机密', showPageNumber: true, pageFormat: 'simple' }),
  ]),
}

const sheetKPIBoard: Template = {
  meta: {
    id: 'sheet-kpi',
    title: 'KPI 看板',
    description: '团队 KPI 监控：关键指标卡 + 成员排名表 + 趋势线。',
    category: 'spreadsheet',
    icon: '🏅',
    tags: ['Excel', 'KPI', '团队'],
    themeId: 'warm-orange',
    variables: [
      { key: 'team', label: '团队', type: 'string', default: '产品研发中心'},
      { key: 'period', label: '期间', type: 'string', default: '2025 年 Q3' },
    ],
  },
  initialValues: { team: '产品研发中心', period: '2025 年 Q3' },
  document: makeDoc('KPI 看板', [
    node('heading', { text: '{{team}} · {{period}} KPI 看板', level: 1, align: 'left' }),
    node('metricsCard', { label: '整体达成率', value: '108%', delta: '+8pp', unit: 'vs 目标', icon: '🎯', accent: '#ea580c', layout: 'hero' }),
    node('metricsCard', { label: '项目数', value: '14', delta: '+2', unit: '个', icon: '📂', accent: '#f59e0b', layout: 'standard' }),
    node('metricsCard', { label: '按期交付率', value: '96%', delta: '+3pp', unit: '', icon: '⏱️', accent: '#16a34a', layout: 'standard' }),
    node('metricsCard', { label: '缺陷数', value: '42', delta: '-18', unit: '个', icon: '🐞', accent: '#b91c1c', layout: 'standard' }),
    node('dataTable', {
      caption: '成员排名（Top 10）',
      columns: '[\n ? {"label" : "排名","key":"rank","align":"center","width":"60px"},\n ? {"label" : "成员","key":"name"},\n ? {"label" : "任务数","key":"tasks","align":"right"},\n ? {"label" : "按期率","key":"ontime","align":"center"},\n ? {"label" : "评分","key":"score","align":"right"}\n]',
      rows: '[\n ? {"rank" : 1,"name":"赵一鸣","tasks":48,"ontime":"100%","score":9.8},\n ? {"rank" : 2,"name":"李华","tasks":44,"ontime":"98%","score":9.6},\n ? {"rank" : 3,"name":"王晓敏","tasks":42,"ontime":"96%","score":9.4},\n ? {"rank" : 4,"name":"陈泽","tasks":40,"ontime":"95%","score":9.1},\n ? {"rank" : 5,"name":"刘敏","tasks":38,"ontime":"92%","score":8.9}\n]',
      striped: true, bordered: true, compact: true, highlightColumn: 'score',
    }),
    node('chart', {
      title: '团队季度趋势',
      kind: 'area',
      labels: '["7月","8月","9月"]',
      series: '[\n ? {"name" : "任务数","data":[132,148,156],"color":"#ea580c"},\n ? {"name" : "缺陷数","data":[22,18,14],"color":"#b91c1c"}\n]',
      height: 280, showLegend: true, showValue: true,
    }),
  ]),
}

// ============ Web 3.0 现代 HTML 模板 ============

const web3GlassLanding: Template = {
  meta: {
    id: 'web3-glass-landing',
    title: 'Web3 玻璃态首页',
    description: '毛玻璃、渐变与霓虹配色的现代单页模板，用于产品介绍与发布。',
    category: 'web3',
    icon: '🌐',
    tags: ['Web', 'HTML', 'Glassmorphism'],
    themeId: 'web3-glass',
    variables: [
      { key: 'product', label: '产品名', type: 'string', default: 'Nebula Suite' },
      { key: 'slogan', label: '标语', type: 'string', default: '下一代数据协作平台'},
    ],
  },
  initialValues: { product: 'Nebula Suite', slogan: '下一代数据协作平台'},
  document: makeDoc('Web3 模板', [
    node('reportHeader', { title: '{{product}}', subtitle: '{{slogan}}', company: '', date: '', showPage: false, bgColor: ''}),
    node('sectionHeader', { number: '', title: '核心能力', subtitle: 'Core Features', accent: '#6366f1', layout: 'sidebar' }),
    node('metricsCard', { label: '实时协作', value: '100K+', delta: 'DAU', unit: '', icon: '✨', accent: '#6366f1', layout: 'hero' }),
    node('metricsCard', { label: '数据模型', value: '32', delta: '类型', unit: '', icon: '🧬', accent: '#ec4899', layout: 'hero' }),
    node('metricsCard', { label: '集成能力', value: '120+', delta: '连接器', unit: '', icon: '🔗', accent: '#22d3ee', layout: 'hero' }),
    node('sectionHeader', { number: '', title: '优势对比', subtitle: 'Why {{product}}', accent: '#6366f1', layout: 'underline' }),
    node('dataTable', {
      caption: '与传统方案对比',
      columns: '[\n ? {"label" : "维度","key":"dim"},\n ? {"label" : "传统方案","key":"legacy","align":"center"},\n ? {"label" : "{{product}}","key":"self","align":"center"}\n]',
      rows: '[\n ? {"dim" : "响应速度","legacy":"< 5s","self":"< 200ms"},\n ? {"dim" : "可扩展性","legacy":"单节点","self":"分布式"},\n ? {"dim" : "数据安全","legacy":"传统 ACL","self":"零信任 + 细粒度"},\n ? {"dim" : "协作方式","legacy":"异步同步","self":"实时协作"}\n]',
      striped: true, bordered: true, compact: false, highlightColumn: 'self',
    }),
    node('chart', {
      title: '平台活跃用户趋势（千人）',
      kind: 'area',
      labels: '["Jan","Feb","Mar","Apr","May","Jun","Jul","Aug","Sep","Oct"]',
      series: '[\n ? {"name" : "活跃用户","data":[12,18,24,32,48,62,78,88,96,105],"color":"#6366f1"}\n]',
      height: 320, showLegend: true, showValue: true,
    }),
    node('callout', { text: '{{product}} · 让每一次协作变得更透明、更流畅、更可信任。', variant: 'info', icon: '🌐'}),
    node('reportFooter', { text: '{{product}} · © {{year}}', showPageNumber: false, pageFormat: 'simple' }),
  ]),
}

// ============ Web 4.0（AI）现代 HTML 模板 ============

const web4AIDashboard: Template = {
  meta: {
    id: 'web4-ai-dashboard',
    title: 'AI 产品简报',
    description: '面向 AI 产品的极光渐变简报模板：模型性能、能力矩阵、上线建议。',
    category: 'web4',
    icon: '🤖',
    tags: ['Web', 'AI', 'Dashboard'],
    themeId: 'ai-aurora',
    variables: [
      { key: 'model', label: '模型名', type: 'string', default: 'NebulaGPT-4' },
      { key: 'version', label: '版本', type: 'string', default: 'v 4.2' },
    ],
  },
  initialValues: { model: 'NebulaGPT-4', version: 'v 4.2' },
  document: makeDoc('AI 产品简报', [
    node('reportHeader', { title: '{{model}} {{version}} 产品简报', subtitle: 'AI Product Brief', company: 'AI 产品团队', date: new Date().toISOString().slice(0, 10), showPage: false, bgColor: ''}),
    node('sectionHeader', { number: 'A', title: '模型性能概览', subtitle: 'Performance Overview', accent: '#06b6d4', layout: 'sidebar' }),
    node('metricsCard', { label: '推理吞吐', value: '24.8k tok/s', delta: '+32%', unit: 'v4.1', icon: '⚡', accent: '#06b6d4', layout: 'standard' }),
    node('metricsCard', { label: '平均延迟', value: '186 ms', delta: '-12%', unit: 'p50', icon: '⏱️', accent: '#8b5cf6', layout: 'standard' }),
    node('metricsCard', { label: '准确率', value: '94.6%', delta: '+1.2pp', unit: '', icon: '🎯', accent: '#f43f5e', layout: 'standard' }),
    node('metricsCard', { label: '训练成本', value: '¥ 82k', delta: '-8%', unit: '每轮', icon: '💸', accent: '#a855f7', layout: 'standard' }),
    node('sectionHeader', { number: 'B', title: '能力矩阵', subtitle: 'Capability Matrix', accent: '#06b6d4' }),
    node('dataTable', {
      caption: '能力基准（0-100）',
      columns: '[\n ? {"label" : "能力","key":"cap"},\n ? {"label" : "本版本","key":"self","align":"right"},\n ? {"label" : "基线","key":"baseline","align":"right"},\n ? {"label" : "提升","key":"lift","align":"center"}\n]',
      rows: '[\n ? {"cap" : "中文理解","self":94,"baseline":88,"lift":"+6"},\n ? {"cap" : "代码生成","self":92,"baseline":84,"lift":"+8"},\n ? {"cap" : "数学推理","self":86,"baseline":76,"lift":"+10"},\n ? {"cap" : "多模态","self":88,"baseline":72,"lift":"+16"}\n]',
      striped: true, bordered: true, compact: true, highlightColumn: 'self',
    }),
    node('chart', {
      title: '近 6 个月版本性能演化',
      kind: 'line',
      labels: '["v3.7","v3.8","v3.9","v4.0","v4.1","v4.2"]',
      series: '[\n ? {"name" : "综合得分","data":[78,80,83,86,89,94],"color":"#06b6d4"},\n ? {"name" : "代码得分","data":[72,75,78,80,84,92],"color":"#8b5cf6"}\n]',
      height: 300, showLegend: true, showValue: true,
    }),
    node('callout', { text: '综合评估：本版本在核心能力、延迟与成本方面均达到上线标准，建议立即灰度发布。', variant: 'success', icon: '🤖'}),
    node('sectionHeader', { number: 'C', title: '上线建议', subtitle: 'Go / No-Go', accent: '#06b6d4' }),
    node('variableLoop', {
      title: '上线行动项',
      variable: 'todo',
      itemTemplate: '{{idx}}. {{label}} — {{owner}}（{{due}}）',
      sampleItems: '[\n ? {"idx" : "1","label":"发布 v4.2 至 10% 流量","owner":"算法组","due":"本周"},\n ? {"idx" : "2","label":"完成安全与合规评审","owner":"平台组","due":"下周一"},\n ? {"idx" : "3","label":"对外发布说明文档","owner":"文档组","due":"下周三"}\n]',
    }),
    node('signature', { role: '产品负责人', name: '', date: '', showLine: true }),
    node('signature', { role: '技术负责人', name: '', date: '', showLine: true }),
    node('reportFooter', { text: '{{model}} {{version}} 产品简报', showPageNumber: true, pageFormat: 'simple' }),
  ]),
}

// ============ 注册全部模板 ============
const ALL: Template[] = [
  pdfBusinessReview,
  pdfAnnualReport,
  pdfProjectAcceptance,
  wordMeetingMinutes,
  wordContractDraft,
  wordNotice,
  sheetSalesMonthly,
  sheetBudget,
  sheetKPIBoard,
  web3GlassLanding,
  web4AIDashboard,
]

ALL.forEach((t) => templateRegistry.register(t))

export const presetTemplates = ALL
