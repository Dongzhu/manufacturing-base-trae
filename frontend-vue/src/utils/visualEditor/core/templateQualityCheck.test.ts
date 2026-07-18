import { describe, it, expect } from 'vitest'
import {
  validateTemplateQuality,
  batchValidateTemplates,
  getQualityReport,
  getTopIssues,
} from './templateQualityCheck'
import type { ContractTemplateItem } from './contractTemplatesLibrary'

/**
 * core/templateQualityCheck.ts 测试：合同模板质量检查
 *
 * 测试范围：
 * - validateTemplateQuality：19 条规则的判定与评分
 *   - 完整模板应通过（passed=true, score=100）
 *   - 各分类规则的触发与未触发
 *   - 评分计算（passedChecks / totalChecks * 100）
 *   - severity 统计（errors/warnings/infos）
 * - batchValidateTemplates：批量校验
 * - getQualityReport：报告生成
 * - getTopIssues：top N 问题排序
 * - 边界：空字段配置 / 无效 JSON / 空模板
 */

function makeTemplate(overrides: Partial<ContractTemplateItem> = {}): ContractTemplateItem {
  return {
    id: 'tpl-1',
    type: 'contract.test',
    name: '测试合同模板',
    description: '测试用',
    source: '测试来源',
    version: '1.0.0',
    publishDate: '2024-01-01',
    htmlContent: '<h1>合同</h1><div>甲方</div><div>乙方</div><div class="contract-signature">签章</div><div>不可选力条款，适用中华人民共和国民法典</div>',
    fieldConfig: JSON.stringify([
      { key: 'ContractNo', label: '合同编号', type: 'string', required: true, group: '合同信息' },
      { key: 'PartyA', label: '甲方', type: 'string', required: true, group: '甲方信息' },
      { key: 'PartyB', label: '乙方', type: 'string', required: true, group: '乙方信息' },
      { key: 'TotalAmount', label: '合同金额', type: 'currency', required: true, group: '金额信息' },
      { key: 'SignDate', label: '签订日期', type: 'date', required: true, group: '合同信息' },
      { key: 'BreachLiability', label: '违约责任', type: 'text', group: '违约条款' },
      { key: 'DisputeResolution', label: '争议解决', type: 'enum', group: '争议条款', options: [{ label: '仲裁', value: 'arbitration' }] },
      { key: 'ForceMajeure', label: '不可选力', type: 'text', group: '其他条款' },
    ]),
    isOfficial: true,
    ...overrides,
  }
}

describe('validateTemplateQuality - 完整模板', () => {
  it('完整模板应通过审核（passed=true）', () => {
    const result = validateTemplateQuality(makeTemplate())
    expect(result.passed).toBe(true)
    expect(result.summary.errors).toBe(0)
  })

  it('完整模板评分应为 100', () => {
    const result = validateTemplateQuality(makeTemplate())
    expect(result.overallScore).toBe(100)
  })

  it('返回结果包含模板基本信息', () => {
    const tpl = makeTemplate()
    const result = validateTemplateQuality(tpl)
    expect(result.templateId).toBe(tpl.id)
    expect(result.templateName).toBe(tpl.name)
  })

  it('返回的 checks 数量等于规则数（19 条）', () => {
    const result = validateTemplateQuality(makeTemplate())
    expect(result.checks).toHaveLength(19)
  })

  it('每条 check 包含必要字段', () => {
    const result = validateTemplateQuality(makeTemplate())
    for (const c of result.checks) {
      expect(typeof c.id).toBe('string')
      expect(['legal', 'completeness', 'professional', 'format', 'compliance']).toContain(c.category)
      expect(typeof c.name).toBe('string')
      expect(typeof c.description).toBe('string')
      expect(typeof c.passed).toBe('boolean')
      expect(['error', 'warning', 'info']).toContain(c.severity)
    }
  })
})

describe('validateTemplateQuality - legal 规则', () => {
  it('has_source - 无来源时失败', () => {
    const result = validateTemplateQuality(makeTemplate({ source: '' }))
    const c = result.checks.find(c => c.id === 'has_source')!
    expect(c.passed).toBe(false)
    expect(c.severity).toBe('warning')
  })

  it('has_version - 无版本号时失败', () => {
    const result = validateTemplateQuality(makeTemplate({ version: '' }))
    const c = result.checks.find(c => c.id === 'has_version')!
    expect(c.passed).toBe(false)
  })

  it('has_publish_date - 无发布日期时失败', () => {
    const result = validateTemplateQuality(makeTemplate({ publishDate: '' }))
    const c = result.checks.find(c => c.id === 'has_publish_date')!
    expect(c.passed).toBe(false)
    expect(c.severity).toBe('info')
  })

  it('is_official - 非官方时失败', () => {
    const result = validateTemplateQuality(makeTemplate({ isOfficial: false }))
    const c = result.checks.find(c => c.id === 'is_official')!
    expect(c.passed).toBe(false)
    expect(c.severity).toBe('warning')
  })
})

describe('validateTemplateQuality - completeness 规则', () => {
  it('has_contract_no - 包含 ContractNo 字段时通过', () => {
    const result = validateTemplateQuality(makeTemplate())
    const c = result.checks.find(c => c.id === 'has_contract_no')!
    expect(c.passed).toBe(true)
  })

  it('has_contract_no - 字段名小写 contractno 也通过', () => {
    const tpl = makeTemplate({
      fieldConfig: JSON.stringify([{ key: 'contractno', type: 'string' }]),
    })
    const result = validateTemplateQuality(tpl)
    const c = result.checks.find(c => c.id === 'has_contract_no')!
    expect(c.passed).toBe(true)
  })

  it('has_contract_no - 无合同编号字段时失败且 severity=error', () => {
    const tpl = makeTemplate({
      fieldConfig: JSON.stringify([{ key: 'Other', type: 'string' }]),
    })
    const result = validateTemplateQuality(tpl)
    const c = result.checks.find(c => c.id === 'has_contract_no')!
    expect(c.passed).toBe(false)
    expect(c.severity).toBe('error')
    // error 检查失败 -> passed=false
    expect(result.passed).toBe(false)
  })

  it('has_party_info - 同时有甲方和乙方字段时通过', () => {
    const result = validateTemplateQuality(makeTemplate())
    const c = result.checks.find(c => c.id === 'has_party_info')!
    expect(c.passed).toBe(true)
  })

  it('has_party_info - client/vendor 也算甲乙方', () => {
    const tpl = makeTemplate({
      fieldConfig: JSON.stringify([
        { key: 'ClientName', type: 'string' },
        { key: 'VendorName', type: 'string' },
      ]),
    })
    const result = validateTemplateQuality(tpl)
    const c = result.checks.find(c => c.id === 'has_party_info')!
    expect(c.passed).toBe(true)
  })

  it('has_party_info - 仅甲方时失败', () => {
    const tpl = makeTemplate({
      fieldConfig: JSON.stringify([{ key: 'PartyA', type: 'string' }]),
    })
    const result = validateTemplateQuality(tpl)
    const c = result.checks.find(c => c.id === 'has_party_info')!
    expect(c.passed).toBe(false)
  })

  it('has_amount_field - amount/price/total/fee 关键字都触发通过', () => {
    for (const key of ['TotalAmount', 'Price', 'Fee', 'Amount']) {
      const tpl = makeTemplate({
        fieldConfig: JSON.stringify([{ key, type: 'string' }]),
      })
      const result = validateTemplateQuality(tpl)
      const c = result.checks.find(c => c.id === 'has_amount_field')!
      expect(c.passed).toBe(true)
    }
  })

  it('has_amount_field - 无金额字段时失败', () => {
    const tpl = makeTemplate({
      fieldConfig: JSON.stringify([{ key: 'Other', type: 'string' }]),
    })
    const result = validateTemplateQuality(tpl)
    const c = result.checks.find(c => c.id === 'has_amount_field')!
    expect(c.passed).toBe(false)
  })

  it('has_sign_date - SignDate/date/signdate 都触发通过', () => {
    for (const key of ['SignDate', 'sign_date', 'Date']) {
      const tpl = makeTemplate({
        fieldConfig: JSON.stringify([{ key, type: 'string' }]),
      })
      const result = validateTemplateQuality(tpl)
      const c = result.checks.find(c => c.id === 'has_sign_date')!
      expect(c.passed).toBe(true)
    }
  })

  it('has_breach_clause - breach/liability 关键字触发通过', () => {
    const tpl = makeTemplate({
      fieldConfig: JSON.stringify([{ key: 'BreachClause', type: 'string' }]),
    })
    const result = validateTemplateQuality(tpl)
    const c = result.checks.find(c => c.id === 'has_breach_clause')!
    expect(c.passed).toBe(true)
  })

  it('has_dispute_resolution - dispute/arbitration 关键字触发通过', () => {
    const tpl = makeTemplate({
      fieldConfig: JSON.stringify([{ key: 'Arbitration', type: 'string' }]),
    })
    const result = validateTemplateQuality(tpl)
    const c = result.checks.find(c => c.id === 'has_dispute_resolution')!
    expect(c.passed).toBe(true)
  })

  it('has_signature_area - html 含 contract-signature 时通过', () => {
    const tpl = makeTemplate({
      htmlContent: '<div class="contract-signature"></div>',
      fieldConfig: '[]',
    })
    const result = validateTemplateQuality(tpl)
    const c = result.checks.find(c => c.id === 'has_signature_area')!
    expect(c.passed).toBe(true)
  })

  it('has_signature_area - html 含"签章"时通过', () => {
    const tpl = makeTemplate({
      htmlContent: '<div>签章区</div>',
      fieldConfig: '[]',
    })
    const result = validateTemplateQuality(tpl)
    const c = result.checks.find(c => c.id === 'has_signature_area')!
    expect(c.passed).toBe(true)
  })

  it('has_signature_area - 无签章相关字样时失败', () => {
    // 注意：'无签章' 也包含 '签章' 子串，所以用其他文字
    const tpl = makeTemplate({
      htmlContent: '<div>仅说明文字</div>',
      fieldConfig: '[]',
    })
    const result = validateTemplateQuality(tpl)
    const c = result.checks.find(c => c.id === 'has_signature_area')!
    expect(c.passed).toBe(false)
  })

  it('has_party_section - html 含"甲方"时通过', () => {
    const tpl = makeTemplate({
      htmlContent: '<div>甲方信息</div>',
      fieldConfig: '[]',
    })
    const result = validateTemplateQuality(tpl)
    const c = result.checks.find(c => c.id === 'has_party_section')!
    expect(c.passed).toBe(true)
  })

  it('has_party_section - 无签约方信息时失败', () => {
    const tpl = makeTemplate({
      htmlContent: '<div>其他内容</div>',
      fieldConfig: '[]',
    })
    const result = validateTemplateQuality(tpl)
    const c = result.checks.find(c => c.id === 'has_party_section')!
    expect(c.passed).toBe(false)
  })
})

describe('validateTemplateQuality - format 规则', () => {
  it('has_title - html 含 h1 时通过', () => {
    const tpl = makeTemplate({
      htmlContent: '<h1>标题</h1>',
      fieldConfig: '[]',
    })
    const result = validateTemplateQuality(tpl)
    const c = result.checks.find(c => c.id === 'has_title')!
    expect(c.passed).toBe(true)
  })

  it('has_title - html 含"合同"二字时通过', () => {
    const tpl = makeTemplate({
      htmlContent: '<div>这是合同</div>',
      fieldConfig: '[]',
    })
    const result = validateTemplateQuality(tpl)
    const c = result.checks.find(c => c.id === 'has_title')!
    expect(c.passed).toBe(true)
  })

  it('has_title - 无标题时失败', () => {
    const tpl = makeTemplate({
      htmlContent: '<div>无标题</div>',
      fieldConfig: '[]',
    })
    const result = validateTemplateQuality(tpl)
    const c = result.checks.find(c => c.id === 'has_title')!
    expect(c.passed).toBe(false)
  })

  it('valid_html_structure - 含 div 时通过', () => {
    const tpl = makeTemplate({
      htmlContent: '<div></div>',
      fieldConfig: '[]',
    })
    const result = validateTemplateQuality(tpl)
    const c = result.checks.find(c => c.id === 'valid_html_structure')!
    expect(c.passed).toBe(true)
  })

  it('valid_html_structure - 无任何标签时失败', () => {
    const tpl = makeTemplate({
      htmlContent: '纯文本内容',
      fieldConfig: '[]',
    })
    const result = validateTemplateQuality(tpl)
    const c = result.checks.find(c => c.id === 'valid_html_structure')!
    expect(c.passed).toBe(false)
  })
})

describe('validateTemplateQuality - professional 规则', () => {
  it('has_required_fields_marked - 字段标记 required=true 时通过', () => {
    const tpl = makeTemplate({
      fieldConfig: JSON.stringify([{ key: 'X', type: 'string', required: true }]),
    })
    const result = validateTemplateQuality(tpl)
    const c = result.checks.find(c => c.id === 'has_required_fields_marked')!
    expect(c.passed).toBe(true)
  })

  it('has_required_fields_marked - 无 required 字段时失败', () => {
    const tpl = makeTemplate({
      fieldConfig: JSON.stringify([{ key: 'X', type: 'string' }]),
    })
    const result = validateTemplateQuality(tpl)
    const c = result.checks.find(c => c.id === 'has_required_fields_marked')!
    expect(c.passed).toBe(false)
  })

  it('has_field_groups - 至少 2 个 group 时通过', () => {
    const tpl = makeTemplate({
      fieldConfig: JSON.stringify([
        { key: 'A', type: 'string', group: 'g1' },
        { key: 'B', type: 'string', group: 'g2' },
      ]),
    })
    const result = validateTemplateQuality(tpl)
    const c = result.checks.find(c => c.id === 'has_field_groups')!
    expect(c.passed).toBe(true)
  })

  it('has_field_groups - 仅 1 个 group 时失败', () => {
    const tpl = makeTemplate({
      fieldConfig: JSON.stringify([
        { key: 'A', type: 'string', group: 'g1' },
        { key: 'B', type: 'string', group: 'g1' },
      ]),
    })
    const result = validateTemplateQuality(tpl)
    const c = result.checks.find(c => c.id === 'has_field_groups')!
    expect(c.passed).toBe(false)
  })

  it('has_enum_options - 枚举字段有 options 时通过', () => {
    const tpl = makeTemplate({
      fieldConfig: JSON.stringify([
        { key: 'A', type: 'enum', options: [{ label: 'X', value: 'x' }] },
      ]),
    })
    const result = validateTemplateQuality(tpl)
    const c = result.checks.find(c => c.id === 'has_enum_options')!
    expect(c.passed).toBe(true)
  })

  it('has_enum_options - 枚举字段无 options 时失败', () => {
    const tpl = makeTemplate({
      fieldConfig: JSON.stringify([{ key: 'A', type: 'enum' }]),
    })
    const result = validateTemplateQuality(tpl)
    const c = result.checks.find(c => c.id === 'has_enum_options')!
    expect(c.passed).toBe(false)
  })

  it('has_enum_options - 无枚举字段时通过（every 对空数组返回 true）', () => {
    const tpl = makeTemplate({
      fieldConfig: JSON.stringify([{ key: 'A', type: 'string' }]),
    })
    const result = validateTemplateQuality(tpl)
    const c = result.checks.find(c => c.id === 'has_enum_options')!
    expect(c.passed).toBe(true)
  })
})

describe('validateTemplateQuality - compliance 规则', () => {
  it('compliance_with_民法典 - html 含"民法典"时通过', () => {
    const tpl = makeTemplate({
      htmlContent: '<div>适用中华人民共和国民法典</div>',
      fieldConfig: '[]',
    })
    const result = validateTemplateQuality(tpl)
    const c = result.checks.find(c => c.id === 'compliance_with_m民法典')!
    expect(c.passed).toBe(true)
  })

  it('compliance_with_民法典 - 含"法律"时通过', () => {
    const tpl = makeTemplate({
      htmlContent: '<div>依据相关法律</div>',
      fieldConfig: '[]',
    })
    const result = validateTemplateQuality(tpl)
    const c = result.checks.find(c => c.id === 'compliance_with_m民法典')!
    expect(c.passed).toBe(true)
  })

  it('compliance_with_民法典 - 无相关字样时失败', () => {
    const tpl = makeTemplate({
      htmlContent: '<div>普通内容</div>',
      fieldConfig: '[]',
    })
    const result = validateTemplateQuality(tpl)
    const c = result.checks.find(c => c.id === 'compliance_with_m民法典')!
    expect(c.passed).toBe(false)
  })

  it('force_majeure_clause - fieldConfig 含 force 时通过', () => {
    const tpl = makeTemplate({
      fieldConfig: JSON.stringify([{ key: 'ForceMajeure', type: 'text' }]),
    })
    const result = validateTemplateQuality(tpl)
    const c = result.checks.find(c => c.id === 'force_majeure_clause')!
    expect(c.passed).toBe(true)
  })

  it('force_majeure_clause - html 含"不可选力"时通过', () => {
    const tpl = makeTemplate({
      htmlContent: '<div>不可选力条款</div>',
      fieldConfig: '[]',
    })
    const result = validateTemplateQuality(tpl)
    const c = result.checks.find(c => c.id === 'force_majeure_clause')!
    expect(c.passed).toBe(true)
  })

  it('force_majeure_clause - 完全没有时失败', () => {
    const tpl = makeTemplate({
      htmlContent: '<div>其他</div>',
      fieldConfig: '[]',
    })
    const result = validateTemplateQuality(tpl)
    const c = result.checks.find(c => c.id === 'force_majeure_clause')!
    expect(c.passed).toBe(false)
  })
})

describe('validateTemplateQuality - 边界与评分', () => {
  it('空 fieldConfig 字符串也能正常解析（不抛错）', () => {
    const tpl = makeTemplate({ fieldConfig: '' })
    expect(() => validateTemplateQuality(tpl)).not.toThrow()
  })

  it('评分 = 通过检查数 / 总检查数 * 100（取整）', () => {
    // 完整模板所有规则都通过 -> 100
    expect(validateTemplateQuality(makeTemplate()).overallScore).toBe(100)
    // 仅空模板，计算通过数
    const emptyTpl = makeTemplate({
      htmlContent: '',
      fieldConfig: '[]',
      source: '',
      version: '',
      publishDate: '',
      isOfficial: false,
    })
    const result = validateTemplateQuality(emptyTpl)
    const passedCount = result.checks.filter(c => c.passed).length
    expect(result.overallScore).toBe(Math.round((passedCount / 19) * 100))
  })

  it('passed 仅在 errors=0 时为 true', () => {
    const ok = validateTemplateQuality(makeTemplate())
    expect(ok.passed).toBe(ok.summary.errors === 0)

    const bad = validateTemplateQuality(makeTemplate({
      fieldConfig: '[]', // 移除所有字段，触发多个 error
      htmlContent: '',
    }))
    expect(bad.passed).toBe(false)
    expect(bad.summary.errors).toBeGreaterThan(0)
  })

  it('summary 各项计数正确', () => {
    const result = validateTemplateQuality(makeTemplate({
      source: '', // 触发 1 个 warning
      publishDate: '', // 触发 1 个 info
      fieldConfig: '[]', // 触发多个 error
    }))
    const errors = result.checks.filter(c => !c.passed && c.severity === 'error').length
    const warnings = result.checks.filter(c => !c.passed && c.severity === 'warning').length
    const infos = result.checks.filter(c => !c.passed && c.severity === 'info').length
    expect(result.summary.errors).toBe(errors)
    expect(result.summary.warnings).toBe(warnings)
    expect(result.summary.infos).toBe(infos)
  })
})

describe('batchValidateTemplates', () => {
  it('批量校验返回每个模板的结果', () => {
    const templates = [
      makeTemplate({ id: 't1' }),
      makeTemplate({ id: 't2' }),
      makeTemplate({ id: 't3', isOfficial: false }),
    ]
    const results = batchValidateTemplates(templates)
    expect(results).toHaveLength(3)
    expect(results[0].templateId).toBe('t1')
    expect(results[1].templateId).toBe('t2')
    expect(results[2].templateId).toBe('t3')
  })

  it('空数组返回空数组', () => {
    expect(batchValidateTemplates([])).toEqual([])
  })
})

describe('getQualityReport', () => {
  it('生成包含统计信息的报告文本', () => {
    const results = batchValidateTemplates([
      makeTemplate({ id: 't1', name: '模板1' }),
      makeTemplate({ id: 't2', name: '模板2', isOfficial: false }),
    ])
    const report = getQualityReport(results)
    expect(typeof report).toBe('string')
    expect(report).toContain('模板质量审核报告')
    expect(report).toContain('审核模板总数：2')
    expect(report).toContain('平均质量评分')
    expect(report).toContain('通过审核数量')
    expect(report).toContain('模板1')
    expect(report).toContain('模板2')
  })

  it('报告包含每个模板的详细评分行', () => {
    const results = batchValidateTemplates([
      makeTemplate({ id: 't1', name: '模板1' }),
    ])
    const report = getQualityReport(results)
    expect(report).toContain('评分：')
    expect(report).toContain('状态：')
  })
})

describe('getTopIssues', () => {
  it('返回未通过的问题列表（按 severity 排序）', () => {
    const results = batchValidateTemplates([
      makeTemplate({
        source: '', // warning
        publishDate: '', // info
        fieldConfig: '[]', // 多个 error
        htmlContent: '',
      }),
    ])
    const issues = getTopIssues(results, 5)
    expect(issues.length).toBeGreaterThan(0)
    // 第一个应该是 error 级别
    expect(issues[0].severity).toBe('error')
  })

  it('limit 参数控制返回数量', () => {
    const results = batchValidateTemplates([
      makeTemplate({
        source: '',
        publishDate: '',
        version: '',
        isOfficial: false,
        fieldConfig: '[]',
        htmlContent: '',
      }),
    ])
    const allIssues = getTopIssues(results, 100)
    const limited = getTopIssues(results, 3)
    expect(limited.length).toBeLessThanOrEqual(3)
    expect(limited.length).toBe(Math.min(3, allIssues.length))
  })

  it('默认 limit=10', () => {
    const results = batchValidateTemplates([
      makeTemplate({ fieldConfig: '[]', htmlContent: '' }),
    ])
    const issues = getTopIssues(results)
    expect(issues.length).toBeLessThanOrEqual(10)
  })

  it('全部通过时返回空数组', () => {
    const results = batchValidateTemplates([makeTemplate()])
    const issues = getTopIssues(results)
    expect(issues).toEqual([])
  })

  it('severity 排序：error 在 warning 前，warning 在 info 前', () => {
    const results = batchValidateTemplates([
      makeTemplate({
        source: '', // warning
        publishDate: '', // info
        fieldConfig: '[]', // 多个 error
        htmlContent: '',
      }),
    ])
    const issues = getTopIssues(results, 100)
    // 找到 error 段、warning 段、info 段的边界
    let firstWarningIdx = -1
    let firstInfoIdx = -1
    let lastErrorIdx = -1
    for (let i = 0; i < issues.length; i++) {
      if (issues[i].severity === 'error') lastErrorIdx = i
      if (issues[i].severity === 'warning' && firstWarningIdx === -1) firstWarningIdx = i
      if (issues[i].severity === 'info' && firstInfoIdx === -1) firstInfoIdx = i
    }
    if (lastErrorIdx >= 0 && firstWarningIdx >= 0) {
      expect(lastErrorIdx).toBeLessThan(firstWarningIdx)
    }
    if (firstWarningIdx >= 0 && firstInfoIdx >= 0) {
      expect(firstWarningIdx).toBeLessThan(firstInfoIdx)
    }
  })
})
