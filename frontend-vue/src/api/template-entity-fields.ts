/**
 * api/template-entity-fields.ts
 *
 * 统一管理"模板可视化编辑器"中可用的实体字段定义。
 * 解决：原 entityFields 在 TemplateEditorBridge.vue 与 CustomTemplateListView.vue 重复硬编码。
 * 升级：覆盖 12+ 实体，结构化字段类型 + 标签 + 默认值，支持嵌套（path）。
 *
 * 用法：
 *   import { getEntityFields, getAllEntityTypes } from '@/api/template-entity-fields'
 *   const fields = getEntityFields('quality.iqc')   // 返回该实体下所有可用字段
 */

export type FieldType = 'string' | 'number' | 'date' | 'boolean' | 'currency' | 'enum' | 'text'

export interface EntityFieldDef {
  /** 字段路径（模板中用 {{.key}} 引用） */
  key: string
  /** 显示标签 */
  label: string
  /** 字段类型（影响渲染和验证） */
  type: FieldType
  /** 是否必填 */
  required?: boolean
  /** 默认值 */
  default?: any
  /** 字段分组（用于左侧面板分组展示） */
  group?: string
  /** 占位提示 */
  placeholder?: string
  /** 枚举值（type='enum' 时） */
  options?: Array<{ label: string; value: string }>
  /** 字段说明（鼠标悬停显示） */
  description?: string
}

export interface EntityDefinition {
  /** 实体标识（与数据库 entity_type 对齐） */
  type: string
  /** 实体显示名 */
  label: string
  /** 实体分类（影响模板分类展示） */
  category: 'quality' | 'contract' | 'invoice' | 'purchase' | 'sales' | 'inventory' | 'production' | 'shipment' | 'finance' | 'hr' | 'report' | 'general'
  /** 实体描述 */
  description?: string
  /** 字段列表 */
  fields: EntityFieldDef[]
}

/**
 * 通用系统字段（每个实体都自动包含）
 *  - id, code, no, created_at, updated_at
 */
const COMMON_SYSTEM_FIELDS: EntityFieldDef[] = [
  { key: 'ID', label: '记录ID', type: 'string', group: '系统', description: '数据库主键'},
  { key: 'CreatedAt', label: '创建时间', type: 'date', group: '系统'},
  { key: 'UpdatedAt', label: '更新时间', type: 'date', group: '系统'},
]

/**
 * 12+ 实体定义。
 * 注意：key 字段使用 PascalCase（与 Go template 风格一致 {{.FieldName}}）。
 */
const ENTITIES: EntityDefinition[] = [
  // ============ 质量管理 ============
  {
    type: 'quality.iqc',
    label: 'IQC 来料检验',
    category: 'quality',
    description: 'Incoming Quality Control — 来料检验记录',
    fields: [
      { key: 'InspectionNo', label: '检验编号', type: 'string', required: true, group: '基本信息'},
      { key: 'MaterialCode', label: '物料编码', type: 'string', required: true, group: '基本信息'},
      { key: 'MaterialName', label: '物料名称', type: 'string', group: '基本信息'},
      { key: 'SupplierName', label: '供应商', type: 'string', group: '基本信息'},
      { key: 'BatchNo', label: '批次号', type: 'string', group: '基本信息'},
      { key: 'Quantity', label: '送检数量', type: 'number', group: '基本信息'},
      { key: 'SampleSize', label: '抽样数量', type: 'number', group: '基本信息'},
      { key: 'InspectionDate', label: '检验日期', type: 'date', group: '基本信息'},
      { key: 'Inspector', label: '检验员', type: 'string', group: '人员'},
      { key: 'Result', label: '检验结论', type: 'enum', group: '结果', options: [
        { label: '合格', value: 'pass' },
        { label: '不合格', value: 'fail' },
        { label: '让步接收', value: 'concession' },
        { label: '待定', value: 'pending' }
      ] },
      { key: 'DefectQty', label: '不良数量', type: 'number', group: '结果'},
      { key: 'DefectRate', label: '不良率(%)', type: 'number', group: '结果'},
      { key: 'Remarks', label: '备注', type: 'text', group: '其他'},
    ],
  },
  {
    type: 'quality.ipqc',
    label: 'IPQC 过程检验',
    category: 'quality',
    description: 'In-Process Quality Control — 过程检验',
    fields: [
      { key: 'InspectionNo', label: '检验编号', type: 'string', required: true, group: '基本信息'},
      { key: 'OrderNo', label: '工单号', type: 'string', group: '基本信息'},
      { key: 'ProductName', label: '产品名称', type: 'string', group: '基本信息'},
      { key: 'Process', label: '工序', type: 'string', group: '基本信息'},
      { key: 'Workshop', label: '车间', type: 'string', group: '基本信息'},
      { key: 'Operator', label: '操作员', type: 'string', group: '人员'},
      { key: 'Inspector', label: '巡检员', type: 'string', group: '人员'},
      { key: 'InspectionTime', label: '检验时间', type: 'date', group: '基本信息'},
      { key: 'SPCData', label: 'SPC 数据', type: 'text', group: '数据', description: 'JSON 格式'},
      { key: 'Result', label: '检验结论', type: 'enum', group: '结果', options: [
        { label: '合格', value: 'pass' },
        { label: '不合格', value: 'fail' },
        { label: '让步接收', value: 'concession' }
      ] },
    ],
  },
  {
    type: 'quality.fqc',
    label: 'FQC 成品检验',
    category: 'quality',
    description: 'Final Quality Control — 成品出厂检验',
    fields: [
      { key: 'InspectionNo', label: '检验编号', type: 'string', required: true, group: '基本信息'},
      { key: 'ProductCode', label: '成品编码', type: 'string', group: '基本信息'},
      { key: 'ProductName', label: '成品名称', type: 'string', group: '基本信息'},
      { key: 'ProductionBatch', label: '生产批次', type: 'string', group: '基本信息'},
      { key: 'Quantity', label: '数量', type: 'number', group: '基本信息'},
      { key: 'InspectionDate', label: '检验日期', type: 'date', group: '基本信息'},
      { key: 'Inspector', label: '检验员', type: 'string', group: '人员'},
      { key: 'Reviewer', label: '审核员', type: 'string', group: '人员'},
      { key: 'Result', label: '检验结论', type: 'enum', group: '结果', options: [
        { label: '合格', value: 'pass' },
        { label: '不合格', value: 'fail' }
      ] },
      { key: 'PassQty', label: '合格数量', type: 'number', group: '结果'},
      { key: 'FailQty', label: '不合格数量', type: 'number', group: '结果'},
      { key: 'PassRate', label: '合格率(%)', type: 'number', group: '结果'},
    ],
  },
  {
    type: 'quality.oqc',
    label: 'OQC 出货检验',
    category: 'quality',
    description: 'Out-going Quality Control — 出货前最终检验',
    fields: [
      { key: 'InspectionNo', label: '检验编号', type: 'string', required: true, group: '基本信息'},
      { key: 'ShipmentNo', label: '发货单号', type: 'string', group: '基本信息'},
      { key: 'CustomerName', label: '客户', type: 'string', group: '基本信息'},
      { key: 'Quantity', label: '数量', type: 'number', group: '基本信息'},
      { key: 'Inspector', label: '检验员', type: 'string', group: '人员'},
      { key: 'Result', label: '检验结论', type: 'enum', group: '结果', options: [
        { label: '合格', value: 'pass' },
        { label: '不合格', value: 'fail' }
      ] },
    ],
  },

  // ============ 合同 ============
  {
    type: 'contract.purchase',
    label: '采购合同',
    category: 'contract',
    description: '采购合同模板（甲乙方、金额、付款、交付）',
    fields: [
      { key: 'ContractNo', label: '合同编号', type: 'string', required: true, group: '合同信息'},
      { key: 'Title', label: '合同名称', type: 'string', required: true, group: '合同信息'},
      { key: 'SignLocation', label: '签订地点', type: 'string', group: '合同信息'},
      { key: 'PartyAName', label: '甲方名称', type: 'string', required: true, group: '甲方信息'},
      { key: 'PartyATaxNo', label: '甲方税号', type: 'string', group: '甲方信息'},
      { key: 'PartyALegalRep', label: '甲方法定代表人', type: 'string', group: '甲方信息'},
      { key: 'PartyAAgent', label: '甲方授权代表', type: 'string', group: '甲方信息'},
      { key: 'PartyABankName', label: '甲方开户银行', type: 'string', group: '甲方信息'},
      { key: 'PartyABankAccount', label: '甲方银行账号', type: 'string', group: '甲方信息'},
      { key: 'PartyAAddress', label: '甲方地址', type: 'string', group: '甲方信息'},
      { key: 'PartyAPhone', label: '甲方电话', type: 'string', group: '甲方信息'},
      { key: 'PartyBName', label: '乙方名称', type: 'string', required: true, group: '乙方信息'},
      { key: 'PartyBTaxNo', label: '乙方税号', type: 'string', group: '乙方信息'},
      { key: 'PartyBLegalRep', label: '乙方法定代表人', type: 'string', group: '乙方信息'},
      { key: 'PartyBAgent', label: '乙方授权代表', type: 'string', group: '乙方信息'},
      { key: 'PartyBBankName', label: '乙方开户银行', type: 'string', group: '乙方信息'},
      { key: 'PartyBBankAccount', label: '乙方银行账号', type: 'string', group: '乙方信息'},
      { key: 'PartyBAddress', label: '乙方地址', type: 'string', group: '乙方信息'},
      { key: 'PartyBPhone', label: '乙方电话', type: 'string', group: '乙方信息'},
      { key: 'TotalAmount', label: '合同总金额', type: 'currency', required: true, group: '金额信息'},
      { key: 'Currency', label: '货币类型', type: 'enum', group: '金额信息', options: [
        { label: '人民币', value: 'CNY' },
        { label: '美元', value: 'USD' },
      ]},
      { key: 'TaxRate', label: '税率(%)', type: 'number', group: '金额信息', default: 13 },
      { key: 'TaxAmount', label: '税额', type: 'currency', group: '金额信息'},
      { key: 'NetAmount', label: '不含税金额', type: 'currency', group: '金额信息'},
      { key: 'SignDate', label: '签订日期', type: 'date', required: true, group: '日期信息'},
      { key: 'EffectiveDate', label: '生效日期', type: 'date', required: true, group: '日期信息'},
      { key: 'ExpiryDate', label: '终止日期', type: 'date', group: '日期信息'},
      { key: 'ContractTerm', label: '合同期限(月)', type: 'number', group: '日期信息'},
      { key: 'DeliveryAddress', label: '交付地址', type: 'string', required: true, group: '交付条款'},
      { key: 'DeliveryDate', label: '交付日期', type: 'date', required: true, group: '交付条款'},
      { key: 'DeliveryMethod', label: '交付方式', type: 'enum', group: '交付条款', options: [
        { label: '送货上门', value: 'delivery' },
        { label: '自提', value: 'self_pickup' },
        { label: '物流配送', value: 'logistics' },
      ]},
      { key: 'ShippingFee', label: '运费承担方', type: 'enum', group: '交付条款', options: [
        { label: '甲方承担', value: 'party_a' },
        { label: '乙方承担', value: 'party_b' },
        { label: '双方各半', value: 'both' },
      ]},
      { key: 'PaymentTerm', label: '付款条件', type: 'text', required: true, group: '付款条款'},
      { key: 'PaymentMethod', label: '付款方式', type: 'enum', group: '付款条款', options: [
        { label: '银行转账', value: 'bank_transfer' },
        { label: '承兑汇票', value: 'acceptance' },
        { label: '现金', value: 'cash' },
      ]},
      { key: 'DepositRatio', label: '预付款比例(%)', type: 'number', group: '付款条款'},
      { key: 'QualityStandard', label: '质量标准', type: 'text', group: '质量条款'},
      { key: 'InspectionMethod', label: '检验方式', type: 'text', group: '质量条款'},
      { key: 'WarrantyPeriod', label: '质保期(月)', type: 'number', group: '质量条款'},
      { key: 'LiabilityClause', label: '违约责任', type: 'text', group: '违约条款'},
      { key: 'DisputeResolution', label: '争议解决方式', type: 'enum', group: '争议条款', options: [
        { label: '协商解决', value: 'negotiation' },
        { label: '仲裁', value: 'arbitration' },
        { label: '诉讼', value: 'lawsuit' },
      ]},
      { key: 'ArbitrationInstitution', label: '仲裁机构', type: 'string', group: '争议条款'},
      { key: 'GoverningLaw', label: '适用法律', type: 'string', group: '争议条款', default: '中华人民共和国法律'},
    ],
  },
  {
    type: 'contract.sales',
    label: '销售合同',
    category: 'contract',
    description: '销售合同模板',
    fields: [
      { key: 'ContractNo', label: '合同编号', type: 'string', required: true, group: '合同信息'},
      { key: 'Title', label: '合同名称', type: 'string', required: true, group: '合同信息'},
      { key: 'SignLocation', label: '签订地点', type: 'string', group: '合同信息'},
      { key: 'PartyAName', label: '甲方名称', type: 'string', required: true, group: '甲方信息'},
      { key: 'PartyATaxNo', label: '甲方税号', type: 'string', group: '甲方信息'},
      { key: 'PartyALegalRep', label: '甲方法定代表人', type: 'string', group: '甲方信息'},
      { key: 'PartyAAgent', label: '甲方授权代表', type: 'string', group: '甲方信息'},
      { key: 'PartyABankName', label: '甲方开户银行', type: 'string', group: '甲方信息'},
      { key: 'PartyABankAccount', label: '甲方银行账号', type: 'string', group: '甲方信息'},
      { key: 'PartyBName', label: '乙方名称', type: 'string', required: true, group: '乙方信息'},
      { key: 'PartyBTaxNo', label: '乙方税号', type: 'string', group: '乙方信息'},
      { key: 'PartyBLegalRep', label: '乙方法定代表人', type: 'string', group: '乙方信息'},
      { key: 'PartyBAgent', label: '乙方授权代表', type: 'string', group: '乙方信息'},
      { key: 'PartyBBankName', label: '乙方开户银行', type: 'string', group: '乙方信息'},
      { key: 'PartyBBankAccount', label: '乙方银行账号', type: 'string', group: '乙方信息'},
      { key: 'TotalAmount', label: '合同总金额', type: 'currency', required: true, group: '金额信息'},
      { key: 'Currency', label: '货币类型', type: 'enum', group: '金额信息', options: [
        { label: '人民币', value: 'CNY' },
        { label: '美元', value: 'USD' },
      ]},
      { key: 'TaxRate', label: '税率(%)', type: 'number', group: '金额信息', default: 13 },
      { key: 'SignDate', label: '签订日期', type: 'date', required: true, group: '日期信息'},
      { key: 'EffectiveDate', label: '生效日期', type: 'date', required: true, group: '日期信息'},
      { key: 'DeliveryDate', label: '交付日期', type: 'date', required: true, group: '交付条款'},
      { key: 'DeliveryAddress', label: '交付地址', type: 'string', required: true, group: '交付条款'},
      { key: 'ShippingMethod', label: '运输方式', type: 'enum', group: '交付条款', options: [
        { label: '快递', value: 'express' },
        { label: '物流', value: 'logistics' },
        { label: '自提', value: 'self_pickup' },
      ]},
      { key: 'PaymentTerm', label: '付款条件', type: 'text', required: true, group: '付款条款'},
      { key: 'PaymentMethod', label: '付款方式', type: 'enum', group: '付款条款', options: [
        { label: '银行转账', value: 'bank_transfer' },
        { label: '承兑汇票', value: 'acceptance' },
        { label: '电汇', value: 'wire_transfer' },
      ]},
      { key: 'DepositAmount', label: '预付款金额', type: 'currency', group: '付款条款'},
      { key: 'DepositRatio', label: '预付款比例(%)', type: 'number', group: '付款条款'},
      { key: 'WarrantyPeriod', label: '质保期(月)', type: 'number', group: '售后条款', default: 12 },
      { key: 'AfterSalesService', label: '售后服务内容', type: 'text', group: '售后条款'},
      { key: 'ServiceResponseTime', label: '服务响应时间', type: 'string', group: '售后条款'},
      { key: 'QualityStandard', label: '质量标准', type: 'text', group: '质量条款'},
      { key: 'LiabilityClause', label: '违约责任', type: 'text', group: '违约条款'},
      { key: 'DisputeResolution', label: '争议解决方式', type: 'enum', group: '争议条款', options: [
        { label: '协商解决', value: 'negotiation' },
        { label: '仲裁', value: 'arbitration' },
        { label: '诉讼', value: 'lawsuit' },
      ]},
      { key: 'ConfidentialityTerm', label: '保密期限(年)', type: 'number', group: '保密条款'},
      { key: 'IntellectualProperty', label: '知识产权归属', type: 'enum', group: '知识产权', options: [
        { label: '甲方所有', value: 'party_a' },
        { label: '乙方所有', value: 'party_b' },
        { label: '双方共有', value: 'both' },
      ]},
    ],
  },
  {
    type: 'contract.service',
    label: '服务合同',
    category: 'contract',
    description: '服务合同模板',
    fields: [
      { key: 'ContractNo', label: '合同编号', type: 'string', required: true, group: '合同信息'},
      { key: 'Title', label: '合同名称', type: 'string', required: true, group: '合同信息'},
      { key: 'SignLocation', label: '签订地点', type: 'string', group: '合同信息'},
      { key: 'PartyAName', label: '甲方名称', type: 'string', required: true, group: '甲方信息'},
      { key: 'PartyATaxNo', label: '甲方税号', type: 'string', group: '甲方信息'},
      { key: 'PartyALegalRep', label: '甲方法定代表人', type: 'string', group: '甲方信息'},
      { key: 'PartyAAgent', label: '甲方授权代表', type: 'string', group: '甲方信息'},
      { key: 'PartyBName', label: '乙方名称', type: 'string', required: true, group: '乙方信息'},
      { key: 'PartyBTaxNo', label: '乙方税号', type: 'string', group: '乙方信息'},
      { key: 'PartyBLegalRep', label: '乙方法定代表人', type: 'string', group: '乙方信息'},
      { key: 'PartyBAgent', label: '乙方授权代表', type: 'string', group: '乙方信息'},
      { key: 'ServiceScope', label: '服务范围', type: 'text', required: true, group: '服务条款'},
      { key: 'ServiceContent', label: '服务内容', type: 'text', required: true, group: '服务条款'},
      { key: 'ServiceStandard', label: '服务标准', type: 'text', required: true, group: '服务条款'},
      { key: 'ServiceMethod', label: '服务方式', type: 'enum', group: '服务条款', options: [
        { label: '现场服务', value: 'on_site' },
        { label: '远程服务', value: 'remote' },
        { label: '混合服务', value: 'hybrid' },
      ]},
      { key: 'ServiceLocation', label: '服务地点', type: 'string', group: '服务条款'},
      { key: 'ServicePersonnel', label: '服务人员', type: 'string', group: '服务条款'},
      { key: 'ServiceFee', label: '服务费用', type: 'currency', required: true, group: '金额信息'},
      { key: 'Currency', label: '货币类型', type: 'enum', group: '金额信息', options: [
        { label: '人民币', value: 'CNY' },
        { label: '美元', value: 'USD' },
      ]},
      { key: 'TaxRate', label: '税率(%)', type: 'number', group: '金额信息', default: 6 },
      { key: 'PaymentTerm', label: '付款条件', type: 'text', required: true, group: '付款条款'},
      { key: 'PaymentMethod', label: '付款方式', type: 'enum', group: '付款条款', options: [
        { label: '银行转账', value: 'bank_transfer' },
        { label: '电汇', value: 'wire_transfer' },
      ]},
      { key: 'SignDate', label: '签订日期', type: 'date', required: true, group: '日期信息'},
      { key: 'EffectiveDate', label: '生效日期', type: 'date', required: true, group: '日期信息'},
      { key: 'ExpiryDate', label: '终止日期', type: 'date', required: true, group: '日期信息'},
      { key: 'ServiceStartDate', label: '服务开始日期', type: 'date', group: '日期信息'},
      { key: 'ServiceEndDate', label: '服务结束日期', type: 'date', group: '日期信息'},
      { key: 'ContractTerm', label: '合同期限(月)', type: 'number', group: '日期信息'},
      { key: 'AcceptanceStandard', label: '验收标准', type: 'text', required: true, group: '验收条款'},
      { key: 'AcceptanceMethod', label: '验收方式', type: 'text', group: '验收条款'},
      { key: 'AcceptanceDeadline', label: '验收期限(天)', type: 'number', group: '验收条款'},
      { key: 'LiabilityClause', label: '违约责任', type: 'text', group: '违约条款'},
      { key: 'DisputeResolution', label: '争议解决方式', type: 'enum', group: '争议条款', options: [
        { label: '协商解决', value: 'negotiation' },
        { label: '仲裁', value: 'arbitration' },
        { label: '诉讼', value: 'lawsuit' },
      ]},
      { key: 'ConfidentialityTerm', label: '保密期限(年)', type: 'number', group: '保密条款', default: 3 },
      { key: 'ConfidentialScope', label: '保密范围', type: 'text', group: '保密条款'},
      { key: 'IntellectualProperty', label: '知识产权归属', type: 'enum', group: '知识产权', options: [
        { label: '甲方所有', value: 'party_a' },
        { label: '乙方所有', value: 'party_b' },
        { label: '双方共有', value: 'both' },
      ]},
      { key: 'ForceMajeure', label: '不可选力条款', type: 'text', group: '其他条款'},
      { key: 'TerminationClause', label: '合同终止条款', type: 'text', group: '其他条款'},
    ],
  },
  {
    type: 'contract.employment',
    label: '劳动合同',
    category: 'contract',
    description: '劳动合同模板',
    fields: [
      { key: 'ContractNo', label: '合同编号', type: 'string', required: true, group: '合同信息'},
      { key: 'CompanyName', label: '用人单位名称', type: 'string', required: true, group: '用人单位'},
      { key: 'CompanyAddress', label: '用人单位地址', type: 'string', group: '用人单位'},
      { key: 'CompanyLegalRep', label: '法定代表人', type: 'string', group: '用人单位'},
      { key: 'EmployeeName', label: '劳动者姓名', type: 'string', required: true, group: '劳动者'},
      { key: 'EmployeeIdCard', label: '身份证号码', type: 'string', required: true, group: '劳动者'},
      { key: 'EmployeeAddress', label: '住址', type: 'string', group: '劳动者'},
      { key: 'EmployeePhone', label: '联系电话', type: 'string', group: '劳动者'},
      { key: 'ContractType', label: '合同类型', type: 'enum', required: true, group: '合同信息', options: [
        { label: '固定期限', value: 'fixed_term' },
        { label: '无固定期限', value: 'open_term' },
        { label: '以完成一定工作为期限', value: 'task_based' },
      ]},
      { key: 'SignDate', label: '签订日期', type: 'date', required: true, group: '日期信息'},
      { key: 'EffectiveDate', label: '生效日期', type: 'date', required: true, group: '日期信息'},
      { key: 'ExpiryDate', label: '终止日期', type: 'date', group: '日期信息'},
      { key: 'ContractTerm', label: '合同期限(月)', type: 'number', group: '日期信息'},
      { key: 'WorkPlace', label: '工作地点', type: 'string', required: true, group: '工作条款'},
      { key: 'Department', label: '部门', type: 'string', group: '工作条款'},
      { key: 'Position', label: '岗位', type: 'string', required: true, group: '工作条款'},
      { key: 'JobContent', label: '工作内容', type: 'text', required: true, group: '工作条款'},
      { key: 'WorkHours', label: '工作时间', type: 'enum', group: '工作条款', options: [
        { label: '标准工时', value: 'standard' },
        { label: '综合计算工时', value: 'comprehensive' },
        { label: '不定时工时', value: 'flexible' },
      ]},
      { key: 'Salary', label: '劳动报酬', type: 'currency', required: true, group: '薪酬福利'},
      { key: 'SalaryType', label: '薪酬结构', type: 'enum', group: '薪酬福利', options: [
        { label: '月薪', value: 'monthly' },
        { label: '年薪', value: 'yearly' },
        { label: '计件', value: 'piece_rate' },
      ]},
      { key: 'PaymentDate', label: '发薪日期', type: 'string', group: '薪酬福利', default: '每月15日'},
      { key: 'SocialInsurance', label: '社会保险', type: 'text', group: '薪酬福利'},
      { key: 'HousingFund', label: '住房公积金', type: 'text', group: '薪酬福利'},
      { key: 'AnnualLeave', label: '年假天数', type: 'number', group: '休假条款'},
      { key: 'ProbationPeriod', label: '试用期(月)', type: 'number', group: '试用条款', default: 3 },
      { key: 'ProbationSalary', label: '试用期工资', type: 'currency', group: '试用条款'},
      { key: 'TrainingClause', label: '培训条款', type: 'text', group: '其他条款'},
      { key: 'NonCompeteClause', label: '竞业限制条款', type: 'text', group: '其他条款'},
      { key: 'DisputeResolution', label: '争议解决方式', type: 'enum', group: '争议条款', options: [
        { label: '劳动仲裁', value: 'labor_arbitration' },
        { label: '诉讼', value: 'lawsuit' },
      ]},
    ],
  },
  {
    type: 'contract.framework',
    label: '框架合同',
    category: 'contract',
    description: '框架协议/战略合作协议模板',
    fields: [
      { key: 'ContractNo', label: '合同编号', type: 'string', required: true, group: '合同信息'},
      { key: 'Title', label: '合同名称', type: 'string', required: true, group: '合同信息'},
      { key: 'SignLocation', label: '签订地点', type: 'string', group: '合同信息'},
      { key: 'PartyAName', label: '甲方名称', type: 'string', required: true, group: '甲方信息'},
      { key: 'PartyATaxNo', label: '甲方税号', type: 'string', group: '甲方信息'},
      { key: 'PartyALegalRep', label: '甲方法定代表人', type: 'string', group: '甲方信息'},
      { key: 'PartyBName', label: '乙方名称', type: 'string', required: true, group: '乙方信息'},
      { key: 'PartyBTaxNo', label: '乙方税号', type: 'string', group: '乙方信息'},
      { key: 'PartyBLegalRep', label: '乙方法定代表人', type: 'string', group: '乙方信息'},
      { key: 'CooperationScope', label: '合作范围', type: 'text', required: true, group: '合作条款'},
      { key: 'CooperationObjectives', label: '合作目标', type: 'text', group: '合作条款'},
      { key: 'CooperationMode', label: '合作模式', type: 'enum', group: '合作条款', options: [
        { label: '独家合作', value: 'exclusive' },
        { label: '非独家合作', value: 'non_exclusive' },
        { label: '战略联盟', value: 'strategic' },
      ]},
      { key: 'SignDate', label: '签订日期', type: 'date', required: true, group: '日期信息'},
      { key: 'EffectiveDate', label: '生效日期', type: 'date', required: true, group: '日期信息'},
      { key: 'ExpiryDate', label: '终止日期', type: 'date', required: true, group: '日期信息'},
      { key: 'ContractTerm', label: '合同期限(年)', type: 'number', group: '日期信息', default: 3 },
      { key: 'RenewalClause', label: '续签条款', type: 'text', group: '其他条款'},
      { key: 'OrderProcess', label: '订单流程', type: 'text', group: '业务条款'},
      { key: 'PricePolicy', label: '价格政策', type: 'text', group: '业务条款'},
      { key: 'QualityStandard', label: '质量标准', type: 'text', group: '业务条款'},
      { key: 'DeliveryTerms', label: '交付条款', type: 'text', group: '业务条款'},
      { key: 'PaymentTerms', label: '付款条款', type: 'text', group: '业务条款'},
      { key: 'PerformanceReview', label: '业绩考核', type: 'text', group: '考核条款'},
      { key: 'ConfidentialityTerm', label: '保密期限(年)', type: 'number', group: '保密条款', default: 5 },
      { key: 'IntellectualProperty', label: '知识产权归属', type: 'enum', group: '知识产权', options: [
        { label: '甲方所有', value: 'party_a' },
        { label: '乙方所有', value: 'party_b' },
        { label: '双方共有', value: 'both' },
        { label: '按约定', value: 'agreed' },
      ]},
      { key: 'LiabilityClause', label: '违约责任', type: 'text', group: '违约条款'},
      { key: 'TerminationClause', label: '合同终止条款', type: 'text', group: '终止条款'},
      { key: 'DisputeResolution', label: '争议解决方式', type: 'enum', group: '争议条款', options: [
        { label: '协商解决', value: 'negotiation' },
        { label: '仲裁', value: 'arbitration' },
        { label: '诉讼', value: 'lawsuit' },
      ]},
      { key: 'ForceMajeure', label: '不可选力条款', type: 'text', group: '其他条款'},
      { key: 'GoverningLaw', label: '适用法律', type: 'string', group: '其他条款', default: '中华人民共和国法律'},
    ],
  },
  {
    type: 'contract.installation',
    label: '安装合同',
    category: 'contract',
    description: '设备安装调试合同模板',
    fields: [
      { key: 'ContractNo', label: '合同编号', type: 'string', required: true, group: '合同信息'},
      { key: 'Title', label: '合同名称', type: 'string', required: true, group: '合同信息'},
      { key: 'SignLocation', label: '签订地点', type: 'string', group: '合同信息'},
      { key: 'PartyAName', label: '甲方名称', type: 'string', required: true, group: '甲方信息'},
      { key: 'PartyATaxNo', label: '甲方税号', type: 'string', group: '甲方信息'},
      { key: 'PartyALegalRep', label: '甲方法定代表人', type: 'string', group: '甲方信息'},
      { key: 'PartyBName', label: '乙方名称', type: 'string', required: true, group: '乙方信息'},
      { key: 'PartyBTaxNo', label: '乙方税号', type: 'string', group: '乙方信息'},
      { key: 'PartyBLegalRep', label: '乙方法定代表人', type: 'string', group: '乙方信息'},
      { key: 'EquipmentName', label: '设备名称', type: 'string', required: true, group: '设备信息'},
      { key: 'EquipmentModel', label: '设备型号', type: 'string', required: true, group: '设备信息'},
      { key: 'EquipmentQuantity', label: '设备数量', type: 'number', required: true, group: '设备信息'},
      { key: 'EquipmentSpec', label: '设备规格', type: 'text', group: '设备信息'},
      { key: 'InstallLocation', label: '安装地点', type: 'string', required: true, group: '安装条款'},
      { key: 'InstallScope', label: '安装范围', type: 'text', required: true, group: '安装条款'},
      { key: 'InstallStandard', label: '安装标准', type: 'text', required: true, group: '安装条款'},
      { key: 'InstallMethod', label: '安装方式', type: 'text', group: '安装条款'},
      { key: 'InstallStartDate', label: '安装开始日期', type: 'date', required: true, group: '日期信息'},
      { key: 'InstallEndDate', label: '安装完成日期', type: 'date', required: true, group: '日期信息'},
      { key: 'TestMethod', label: '调试方法', type: 'text', group: '调试条款'},
      { key: 'TestStandard', label: '调试标准', type: 'text', required: true, group: '调试条款'},
      { key: 'TestAcceptance', label: '验收标准', type: 'text', required: true, group: '验收条款'},
      { key: 'AcceptanceMethod', label: '验收方式', type: 'text', group: '验收条款'},
      { key: 'TotalAmount', label: '合同总金额', type: 'currency', required: true, group: '金额信息'},
      { key: 'Currency', label: '货币类型', type: 'enum', group: '金额信息', options: [
        { label: '人民币', value: 'CNY' },
        { label: '美元', value: 'USD' },
      ]},
      { key: 'TaxRate', label: '税率(%)', type: 'number', group: '金额信息', default: 9 },
      { key: 'PaymentTerm', label: '付款条件', type: 'text', required: true, group: '付款条款'},
      { key: 'PaymentMethod', label: '付款方式', type: 'enum', group: '付款条款', options: [
        { label: '银行转账', value: 'bank_transfer' },
        { label: '承兑汇票', value: 'acceptance' },
      ]},
      { key: 'SignDate', label: '签订日期', type: 'date', required: true, group: '日期信息'},
      { key: 'EffectiveDate', label: '生效日期', type: 'date', required: true, group: '日期信息'},
      { key: 'WarrantyPeriod', label: '质保期(月)', type: 'number', group: '质保条款', default: 12 },
      { key: 'WarrantyScope', label: '质保范围', type: 'text', group: '质保条款'},
      { key: 'ServiceResponseTime', label: '服务响应时间', type: 'string', group: '质保条款'},
      { key: 'SafetyClause', label: '安全条款', type: 'text', required: true, group: '安全条款'},
      { key: 'LiabilityClause', label: '违约责任', type: 'text', group: '违约条款'},
      { key: 'DisputeResolution', label: '争议解决方式', type: 'enum', group: '争议条款', options: [
        { label: '协商解决', value: 'negotiation' },
        { label: '仲裁', value: 'arbitration' },
        { label: '诉讼', value: 'lawsuit' },
      ]},
    ],
  },

  // ============ 发票 ============
  {
    type: 'invoice.vat_normal',
    label: '增值税普通发票',
    category: 'invoice',
    description: '中国增值税普通发票',
    fields: [
      { key: 'InvoiceNo', label: '发票号码', type: 'string', required: true, group: '基本信息'},
      { key: 'InvoiceCode', label: '发票代码', type: 'string', group: '基本信息'},
      { key: 'IssueDate', label: '开票日期', type: 'date', group: '日期'},
      { key: 'BuyerName', label: '购买方名称', type: 'string', group: '购买方'},
      { key: 'BuyerTaxNo', label: '购买方税号', type: 'string', group: '购买方'},
      { key: 'BuyerAddress', label: '购买方地址电话', type: 'string', group: '购买方'},
      { key: 'BuyerBank', label: '购买方开户行', type: 'string', group: '购买方'},
      { key: 'SellerName', label: '销售方名称', type: 'string', group: '销售方'},
      { key: 'SellerTaxNo', label: '销售方税号', type: 'string', group: '销售方'},
      { key: 'TotalAmount', label: '价税合计', type: 'currency', group: '金额'},
      { key: 'TaxAmount', label: '税额', type: 'currency', group: '金额'},
      { key: 'NetAmount', label: '不含税金额', type: 'currency', group: '金额'},
      { key: 'Remark', label: '备注', type: 'text', group: '其他'},
    ],
  },
  {
    type: 'invoice.vat_special',
    label: '增值税专用发票',
    category: 'invoice',
    description: '中国增值税专用发票',
    fields: [
      { key: 'InvoiceNo', label: '发票号码', type: 'string', required: true, group: '基本信息'},
      { key: 'InvoiceCode', label: '发票代码', type: 'string', group: '基本信息'},
      { key: 'IssueDate', label: '开票日期', type: 'date', group: '日期'},
      { key: 'BuyerName', label: '购买方名称', type: 'string', group: '购买方'},
      { key: 'BuyerTaxNo', label: '购买方税号', type: 'string', required: true, group: '购买方'},
      { key: 'BuyerAddress', label: '购买方地址电话', type: 'string', group: '购买方'},
      { key: 'BuyerBank', label: '购买方开户行', type: 'string', group: '购买方'},
      { key: 'SellerName', label: '销售方名称', type: 'string', group: '销售方'},
      { key: 'SellerTaxNo', label: '销售方税号', type: 'string', group: '销售方'},
      { key: 'TotalAmount', label: '价税合计', type: 'currency', group: '金额'},
      { key: 'TaxAmount', label: '税额', type: 'currency', group: '金额'},
      { key: 'NetAmount', label: '不含税金额', type: 'currency', group: '金额'},
    ],
  },

  // ============ 采购 ============
  {
    type: 'purchase.order',
    label: '采购订单',
    category: 'purchase',
    description: '采购订单（PO）模板',
    fields: [
      { key: 'PONo', label: '采购单号', type: 'string', required: true, group: '基本信息'},
      { key: 'SupplierName', label: '供应商', type: 'string', group: '基本信息'},
      { key: 'BuyerName', label: '采购员', type: 'string', group: '人员'},
      { key: 'OrderDate', label: '下单日期', type: 'date', group: '日期'},
      { key: 'DeliveryDate', label: '要求交期', type: 'date', group: '日期'},
      { key: 'TotalAmount', label: '订单金额', type: 'currency', group: '金额'},
      { key: 'PaymentTerm', label: '付款条件', type: 'text', group: '条款'},
    ],
  },

  // ============ 销售 ============
  {
    type: 'sales.order',
    label: '销售订单',
    category: 'sales',
    description: '销售订单（SO）模板',
    fields: [
      { key: 'SONo', label: '销售单号', type: 'string', required: true, group: '基本信息'},
      { key: 'CustomerName', label: '客户名称', type: 'string', group: '基本信息'},
      { key: 'SalesName', label: '销售员', type: 'string', group: '人员'},
      { key: 'OrderDate', label: '下单日期', type: 'date', group: '日期'},
      { key: 'DeliveryDate', label: '要求交期', type: 'date', group: '日期'},
      { key: 'TotalAmount', label: '订单金额', type: 'currency', group: '金额'},
    ],
  },

  // ============ 发货 ============
  {
    type: 'shipment',
    label: '发货单',
    category: 'shipment',
    description: '发货单 / 物流单',
    fields: [
      { key: 'ShipmentNo', label: '发货单号', type: 'string', required: true, group: '基本信息'},
      { key: 'SONo', label: '销售单号', type: 'string', group: '基本信息'},
      { key: 'CustomerName', label: '客户', type: 'string', group: '基本信息'},
      { key: 'Carrier', label: '承运商', type: 'string', group: '物流'},
      { key: 'TrackingNo', label: '运单号', type: 'string', group: '物流'},
      { key: 'ShipDate', label: '发货日期', type: 'date', group: '日期'},
      { key: 'EstimatedArrival', label: '预计到达', type: 'date', group: '日期'},
      { key: 'Warehouse', label: '出库仓库', type: 'string', group: '仓库'},
    ],
  },

  // ============ 生产 ============
  {
    type: 'production.order',
    label: '生产工单',
    category: 'production',
    description: '生产工单 / 制造单',
    fields: [
      { key: 'OrderNo', label: '工单号', type: 'string', required: true, group: '基本信息'},
      { key: 'ProductName', label: '产品名称', type: 'string', group: '基本信息'},
      { key: 'Quantity', label: '生产数量', type: 'number', group: '基本信息'},
      { key: 'Workshop', label: '车间', type: 'string', group: '生产'},
      { key: 'StartDate', label: '计划开始', type: 'date', group: '日期'},
      { key: 'EndDate', label: '计划完成', type: 'date', group: '日期'},
      { key: 'Operator', label: '主操作员', type: 'string', group: '人员'},
      { key: 'Status', label: '工单状态', type: 'enum', group: '状态', options: [
        { label: '待开始', value: 'pending' },
        { label: '进行中', value: 'in_progress' },
        { label: '已完成', value: 'completed' },
        { label: '已暂停', value: 'paused' },
        { label: '已取消', value: 'cancelled' }
      ] },
    ],
  },

  // ============ 通用 ============
  {
    type: 'general',
    label: '通用模板',
    category: 'general',
    description: '通用模板（无特定实体）',
    fields: [
      { key: 'Title', label: '标题', type: 'string', group: '基础'},
      { key: 'Subtitle', label: '副标题', type: 'string', group: '基础'},
      { key: 'Author', label: '作者', type: 'string', group: '基础'},
      { key: 'Date', label: '日期', type: 'date', group: '基础'},
      { key: 'Content', label: '正文', type: 'text', group: '基础'},
    ],
  },
]

/**
 * 通过 entityType 获取字段定义
 * 找不到精确匹配时，尝试前缀匹配（quality.*）
 */
export function getEntityFields(entityType: string): EntityFieldDef[] {
  const exact = ENTITIES.find(e => e.type === entityType)
  if (exact) return [...COMMON_SYSTEM_FIELDS, ...exact.fields]
  // 前缀匹配
  const prefix = entityType.split('.')[0]
  const candidate = ENTITIES.find(e => e.type.startsWith(prefix + '.'))
  if (candidate) return [...COMMON_SYSTEM_FIELDS, ...candidate.fields]
  return COMMON_SYSTEM_FIELDS
}

/** 获取实体元信息 */
export function getEntityDefinition(entityType: string): EntityDefinition | null {
  return ENTITIES.find(e => e.type === entityType) || null
}

/** 获取所有实体类型（用于下拉选择） */
export function getAllEntityTypes(): EntityDefinition[] {
  return [...ENTITIES]
}

/** 按 category 过滤 */
export function getEntityTypesByCategory(category: EntityDefinition['category']): EntityDefinition[] {
  return ENTITIES.filter(e => e.category === category)
}

/** 将字段定义转为 { label, value } 数组（用于 NSelect） */
export function toSelectOptions(fields: EntityFieldDef[]): Array<{ label: string; value: string }> {
  return fields.map(f => ({ label: `${f.label} ({{.${f.key}}})`, value: f.key }))
}

/** 按 group 分组（用于左侧"字段库"面板） */
export function groupFieldsByCategory(fields: EntityFieldDef[]): Record<string, EntityFieldDef[]> {
  const groups: Record<string, EntityFieldDef[]> = {}
  fields.forEach(f => {
    const g = f.group || '其他'
    if (!groups[g]) groups[g] = []
    groups[g].push(f)
  })
  return groups
}
