import type { ContractTemplateItem } from './contractTemplatesLibrary'

export interface QualityCheckItem {
  id: string
  category: 'legal' | 'completeness' | 'professional' | 'format' | 'compliance'
  name: string
  description: string
  passed: boolean
  severity: 'error' | 'warning' | 'info'
  suggestion?: string
}

export interface TemplateQualityResult {
  templateId: string
  templateName: string
  overallScore: number
  passed: boolean
  checks: QualityCheckItem[]
  summary: {
    errors: number
  warnings: number
  infos: number
  }
}

const qualityCheckRules: Array<{
  id: string
  category: QualityCheckItem['category']
  name: string
  description: string
  severity: QualityCheckItem['severity']
  check: (template: ContractTemplateItem) => boolean
  suggestion?: string
}> = [
  {
    id: 'has_source',
    category: 'legal',
    name: '来源标注',
    description: '模板应标注来源机构或标准版本',
    severity: 'warning',
    check: (t) => Boolean(t.source && t.source.length > 0),
    suggestion: '请标注模板来源机构或标准版本号',
  },
  {
    id: 'has_version',
    category: 'legal',
    name: '版本标注',
    description: '模板应标注版本号',
    severity: 'warning',
    check: (t) => Boolean(t.version && t.version.length > 0),
    suggestion: '请标注模板版本号，如GF-2024-XXX格式',
  },
  {
    id: 'has_publish_date',
    category: 'legal',
    name: '发布日期',
    description: '模板应标注发布日期',
    severity: 'info',
    check: (t) => Boolean(t.publishDate && t.publishDate.length > 0),
    suggestion: '请标注模板发布日期',
  },
  {
    id: 'is_official',
    category: 'legal',
    name: '官方认证',
    description: '模板应来自官方机构或经律师审核',
    severity: 'warning',
    check: (t) => t.isOfficial,
    suggestion: '建议使用官方发布的标准合同模板',
  },
  {
    id: 'has_contract_no',
    category: 'completeness',
    name: '合同编号字段',
    description: '模板应包含合同编号字段',
    severity: 'error',
    check: (t) => {
      const fields = JSON.parse(t.fieldConfig || '[]')
      return fields.some((f: any) => f.key === 'ContractNo' || f.key.toLowerCase().includes('contractno'))
    },
    suggestion: '请添加合同编号字段，这是合同的必备要素',
  },
  {
    id: 'has_party_info',
    category: 'completeness',
    name: '签约方信息',
    description: '模板应包含甲乙双方信息字段',
    severity: 'error',
    check: (t) => {
      const fields = JSON.parse(t.fieldConfig || '[]')
      const hasPartyA = fields.some((f: any) => 
        f.key.toLowerCase().includes('party') && f.key.toLowerCase().includes('a') ||
        f.key.toLowerCase().includes('client') ||
        f.key.toLowerCase().includes('purchaser')
      )
      const hasPartyB = fields.some((f: any) => 
        f.key.toLowerCase().includes('party') && f.key.toLowerCase().includes('b') ||
        f.key.toLowerCase().includes('vendor') ||
        f.key.toLowerCase().includes('supplier') ||
        f.key.toLowerCase().includes('seller')
      )
      return hasPartyA && hasPartyB
    },
    suggestion: '请添加甲乙双方信息字段，这是合同的必备要素',
  },
  {
    id: 'has_amount_field',
    category: 'completeness',
    name: '金额字段',
    description: '模板应包含金额/费用字段',
    severity: 'error',
    check: (t) => {
      const fields = JSON.parse(t.fieldConfig || '[]')
      return fields.some((f: any) => 
        f.key.toLowerCase().includes('amount') ||
        f.key.toLowerCase().includes('fee') ||
        f.key.toLowerCase().includes('price') ||
        f.key.toLowerCase().includes('total')
      )
    },
    suggestion: '请添加金额/费用字段，这是合同的必备要素',
  },
  {
    id: 'has_sign_date',
    category: 'completeness',
    name: '签订日期字段',
    description: '模板应包含签订日期字段',
    severity: 'error',
    check: (t) => {
      const fields = JSON.parse(t.fieldConfig || '[]')
      return fields.some((f: any) => 
        f.key.toLowerCase().includes('signdate') ||
        f.key.toLowerCase().includes('sign_date') ||
        f.key.toLowerCase().includes('date')
      )
    },
    suggestion: '请添加签订日期字段，这是合同的必备要素',
  },
  {
    id: 'has_breach_clause',
    category: 'completeness',
    name: '违约责任条款',
    description: '模板应包含违约责任条款',
    severity: 'warning',
    check: (t) => {
      const fields = JSON.parse(t.fieldConfig || '[]')
      return fields.some((f: any) => 
        f.key.toLowerCase().includes('breach') ||
        f.key.toLowerCase().includes('liability')
      )
    },
    suggestion: '请添加违约责任条款字段',
  },
  {
    id: 'has_dispute_resolution',
    category: 'completeness',
    name: '争议解决条款',
    description: '模板应包含争议解决方式字段',
    severity: 'warning',
    check: (t) => {
      const fields = JSON.parse(t.fieldConfig || '[]')
      return fields.some((f: any) => 
        f.key.toLowerCase().includes('dispute') ||
        f.key.toLowerCase().includes('arbitration')
      )
    },
    suggestion: '请添加争议解决方式字段',
  },
  {
    id: 'has_signature_area',
    category: 'completeness',
    name: '签章区域',
    description: '模板HTML内容应包含签章区域',
    severity: 'error',
    check: (t) => {
      return t.htmlContent.includes('contract-signature') ||
        t.htmlContent.includes('签章') ||
        t.htmlContent.includes('盖章') ||
        t.htmlContent.includes('签字')
    },
    suggestion: '请在模板HTML中添加签章区域',
  },
  {
    id: 'has_party_section',
    category: 'completeness',
    name: '签约方章节',
    description: '模板HTML内容应包含签约方信息章节',
    severity: 'error',
    check: (t) => {
      return t.htmlContent.includes('contract-party') ||
        t.htmlContent.includes('甲方') ||
        t.htmlContent.includes('乙方')
    },
    suggestion: '请在模板HTML中添加签约方信息章节',
  },
  {
    id: 'has_title',
    category: 'format',
    name: '合同标题',
    description: '模板HTML内容应包含标题',
    severity: 'error',
    check: (t) => {
      return t.htmlContent.includes('<h1') ||
        t.htmlContent.includes('<h2') ||
        t.htmlContent.includes('合同')
    },
    suggestion: '请在模板HTML中添加合同标题',
  },
  {
    id: 'valid_html_structure',
    category: 'format',
    name: 'HTML结构规范',
    description: '模板HTML应具有规范的标签结构',
    severity: 'warning',
    check: (t) => {
      const hasH1 = t.htmlContent.includes('<h1')
      const hasH2 = t.htmlContent.includes('<h2')
      const hasDiv = t.htmlContent.includes('<div')
      return hasH1 || hasH2 || hasDiv
    },
    suggestion: '请确保模板HTML使用规范的标签结构',
  },
  {
    id: 'has_required_fields_marked',
    category: 'professional',
    name: '必填字段标记',
    description: '模板应标记必填字段',
    severity: 'info',
    check: (t) => {
      const fields = JSON.parse(t.fieldConfig || '[]')
      const hasRequired = fields.some((f: any) => f.required === true)
      return hasRequired
    },
    suggestion: '请在字段配置中标记必填字段（required: true）',
  },
  {
    id: 'has_field_groups',
    category: 'professional',
    name: '字段分组',
    description: '模板字段应按逻辑分组',
    severity: 'info',
    check: (t) => {
      const fields = JSON.parse(t.fieldConfig || '[]')
      const groups = new Set(fields.map((f: any) => f.group || 'default'))
      return groups.size >= 2
    },
    suggestion: '请将字段按逻辑分组，如"合同信息"、"甲方信息"、"乙方信息"等',
  },
  {
    id: 'has_enum_options',
    category: 'professional',
    name: '枚举字段选项',
    description: '枚举类型字段应提供选项',
    severity: 'info',
    check: (t) => {
      const fields = JSON.parse(t.fieldConfig || '[]')
      const enumFields = fields.filter((f: any) => f.type === 'enum')
      return enumFields.every((f: any) => f.options && f.options.length > 0)
    },
    suggestion: '请为枚举类型字段提供选项列表',
  },
  {
    id: 'compliance_with_m民法典',
    category: 'compliance',
    name: '民法典合规',
    description: '模板应符合《民法典》合同编要求',
    severity: 'warning',
    check: (t) => {
      const content = t.htmlContent + t.fieldConfig
      return content.includes('民法典') ||
        content.includes('中华人民共和国') ||
        content.includes('法律')
    },
    suggestion: '请在模板中注明适用法律，如"中华人民共和国民法典"',
  },
  {
    id: 'force_majeure_clause',
    category: 'compliance',
    name: '不可选力条款',
    description: '模板应包含不可选力条款',
    severity: 'warning',
    check: (t) => {
      const fields = JSON.parse(t.fieldConfig || '[]')
      return fields.some((f: any) => 
        f.key.toLowerCase().includes('force') ||
        f.key.toLowerCase().includes('majeure') ||
        f.key.toLowerCase().includes('不可选力')
      ) || t.htmlContent.includes('不可选力')
    },
    suggestion: '请添加不可选力条款',
  },
]

export function validateTemplateQuality(template: ContractTemplateItem): TemplateQualityResult {
  const checks: QualityCheckItem[] = qualityCheckRules.map((rule) => ({
    id: rule.id,
    category: rule.category,
    name: rule.name,
    description: rule.description,
    passed: rule.check(template),
    severity: rule.severity,
    suggestion: rule.suggestion,
  }))

  const errors = checks.filter((c) => !c.passed && c.severity === 'error').length
  const warnings = checks.filter((c) => !c.passed && c.severity === 'warning').length
  const infos = checks.filter((c) => !c.passed && c.severity === 'info').length

  const passedChecks = checks.filter((c) => c.passed).length
  const totalChecks = checks.length
  const overallScore = Math.round((passedChecks / totalChecks) * 100)

  return {
    templateId: template.id,
    templateName: template.name,
    overallScore,
    passed: errors === 0,
    checks,
    summary: {
      errors,
      warnings,
      infos,
    },
  }
}

export function batchValidateTemplates(templates: ContractTemplateItem[]): TemplateQualityResult[] {
  return templates.map(validateTemplateQuality)
}

export function getQualityReport(results: TemplateQualityResult[]): string {
  const avgScore = Math.round(
    results.reduce((sum, r) => sum + r.overallScore, 0) / results.length
  )
  const passedCount = results.filter((r) => r.passed).length
  const totalErrors = results.reduce((sum, r) => sum + r.summary.errors, 0)
  const totalWarnings = results.reduce((sum, r) => sum + r.summary.warnings, 0)

  return `
模板质量审核报告
================
审核模板总数：${results.length}
平均质量评分：${avgScore}%
通过审核数量：${passedCount}/${results.length}
错误总数：${totalErrors}
警告总数：${totalWarnings}

详细结果：
${results.map((r) => `
- ${r.templateName}（${r.templateId}）
  评分：${r.overallScore}% | 状态：${r.passed ? '通过': '未通过'}
  错误：${r.summary.errors} | 警告：${r.summary.warnings} | 提示：${r.summary.infos}
`).join('')}
`.trim()
}

export function getTopIssues(results: TemplateQualityResult[], limit: number = 10): QualityCheckItem[] {
  const allIssues = results.flatMap((r) => r.checks.filter((c) => !c.passed))
  const sortedIssues = allIssues.sort((a, b) => {
    if (a.severity === 'error' && b.severity !== 'error') return -1
    if (a.severity !== 'error' && b.severity === 'error') return 1
    if (a.severity === 'warning' && b.severity === 'info') return -1
    if (a.severity === 'info' && b.severity === 'warning') return 1
    return 0
  })
  return sortedIssues.slice(0, limit)
}