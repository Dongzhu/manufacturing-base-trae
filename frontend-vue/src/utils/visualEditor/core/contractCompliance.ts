import type { EditorContext } from './types'

export interface ComplianceRule {
  id: string
  name: string
  category: 'required_clause' | 'risk_warning' | 'format_check' | 'legal_constraint'
  severity: 'info' | 'warning' | 'error'
  description: string
  suggestion: string
  check: (ctx: EditorContext) => boolean
  appliesTo?: string[]
}

export const contractComplianceRules: ComplianceRule[] = [
  {
    id: 'party_info_required',
    name: '签约方信息必填',
    category: 'required_clause',
    severity: 'error',
    description: '合同必须包含至少两方签约方信息（甲方、乙方）',
    suggestion: '请添加「签约方信息」组件，填写甲方和乙方的完整信息',
    check: (ctx) => {
      const nodes = Object.values(ctx.document.nodes)
      const partyNodes = nodes.filter(n => n.type === 'contractPartyInfo')
      const roles = new Set(partyNodes.map(n => n.props.partyRole))
      return roles.has('party_a') && roles.has('party_b')
    },
  },
  {
    id: 'contract_no_required',
    name: '合同编号必填',
    category: 'required_clause',
    severity: 'warning',
    description: '合同应包含唯一的合同编号',
    suggestion: '请添加「合同编号」组件',
    check: (ctx) => {
      const nodes = Object.values(ctx.document.nodes)
      return nodes.some(n => n.type === 'contractNumber' && n.props.contractNo)
    },
  },
  {
    id: 'effective_date_required',
    name: '生效日期必填',
    category: 'required_clause',
    severity: 'warning',
    description: '合同应明确约定生效日期',
    suggestion: '请添加「生效日期」组件',
    check: (ctx) => {
      const nodes = Object.values(ctx.document.nodes)
      return nodes.some(n => n.type === 'contractEffectiveDate' && n.props.effectiveDate)
    },
  },
  {
    id: 'subject_clause_required',
    name: '标的条款必备',
    category: 'required_clause',
    severity: 'error',
    description: '合同必须包含标的条款，明确合同标的内容',
    suggestion: '请添加「合同条款」组件，类别选择「标的条款」',
    check: (ctx) => {
      const nodes = Object.values(ctx.document.nodes)
      return nodes.some(n => n.type === 'contractClause' && n.props.category === 'subject')
    },
  },
  {
    id: 'price_clause_required',
    name: '价款条款必备',
    category: 'required_clause',
    severity: 'error',
    description: '合同必须包含价款条款，明确合同金额及支付方式',
    suggestion: '请添加「合同条款」组件，类别选择「价款条款」或「付款条款」',
    check: (ctx) => {
      const nodes = Object.values(ctx.document.nodes)
      return nodes.some(n => n.type === 'contractClause' && 
        (n.props.category === 'price' || n.props.category === 'payment'))
    },
  },
  {
    id: 'sign_block_required',
    name: '签章区必备',
    category: 'required_clause',
    severity: 'warning',
    description: '合同末尾必须包含签章区域',
    suggestion: '请添加「签章区」组件',
    check: (ctx) => {
      const nodes = Object.values(ctx.document.nodes)
      return nodes.some(n => n.type === 'contractSignBlock')
    },
  },
  {
    id: 'dispute_clause_recommended',
    name: '争议解决条款建议',
    category: 'risk_warning',
    severity: 'info',
    description: '建议添加争议解决条款，明确争议解决方式',
    suggestion: '建议添加「合同条款」组件，类别选择「争议解决」',
    check: (ctx) => {
      const nodes = Object.values(ctx.document.nodes)
      return nodes.some(n => n.type === 'contractClause' && n.props.category === 'dispute')
    },
  },
  {
    id: 'liability_clause_recommended',
    name: '违约责任条款建议',
    category: 'risk_warning',
    severity: 'info',
    description: '建议添加违约责任条款，明确违约处理方式',
    suggestion: '建议添加「合同条款」组件，类别选择「违约责任」',
    check: (ctx) => {
      const nodes = Object.values(ctx.document.nodes)
      return nodes.some(n => n.type === 'contractClause' && n.props.category === 'liability')
    },
  },
  {
    id: 'termination_clause_recommended',
    name: '终止条款建议',
    category: 'risk_warning',
    severity: 'info',
    description: '建议添加合同终止条款，明确终止条件和后果',
    suggestion: '建议添加「合同条款」组件，类别选择「终止条款」',
    check: (ctx) => {
      const nodes = Object.values(ctx.document.nodes)
      return nodes.some(n => n.type === 'contractClause' && n.props.category === 'termination')
    },
  },
  {
    id: 'force_majeure_recommended',
    name: '不可选力条款建议',
    category: 'risk_warning',
    severity: 'info',
    description: '建议添加不可选力条款，明确不可选力的范围和处理',
    suggestion: '建议添加「合同条款」组件，类别选择「不可选力」',
    check: (ctx) => {
      const nodes = Object.values(ctx.document.nodes)
      return nodes.some(n => n.type === 'contractClause' && n.props.category === 'force_majeure')
    },
  },
  {
    id: 'confidential_clause_recommended',
    name: '保密条款建议',
    category: 'risk_warning',
    severity: 'info',
    description: '建议添加保密条款，保护商业秘密',
    suggestion: '建议添加「合同条款」组件，类别选择「保密条款」',
    check: (ctx) => {
      const nodes = Object.values(ctx.document.nodes)
      return nodes.some(n => n.type === 'contractClause' && n.props.category === 'confidential')
    },
  },
  {
    id: 'amount_consistency',
    name: '金额一致性校验',
    category: 'format_check',
    severity: 'error',
    description: '合同中的金额数字应与大写金额一致',
    suggestion: '请检查金额汇总组件中的数字金额和大写金额是否一致',
    check: (ctx) => {
      const nodes = Object.values(ctx.document.nodes)
      const amountNodes = nodes.filter(n => n.type === 'contractTotalAmount')
      for (const node of amountNodes) {
        const amount = node.props.amount
        if (amount && node.props.showChineseAmount) {
          const chinese = toChineseAmount(amount)
          if (chinese && node.props.chineseAmount && node.props.chineseAmount !== chinese) {
            return false
          }
        }
      }
      return true
    },
  },
  {
    id: 'tax_no_format',
    name: '税号格式校验',
    category: 'format_check',
    severity: 'warning',
    description: '统一社会信用代码应为18位',
    suggestion: '请检查签约方信息中的统一社会信用代码格式',
    check: (ctx) => {
      const nodes = Object.values(ctx.document.nodes)
      const partyNodes = nodes.filter(n => n.type === 'contractPartyInfo')
      for (const node of partyNodes) {
        const taxNo = node.props.taxNo
        if (taxNo && taxNo.length !== 18) {
          return false
        }
      }
      return true
    },
  },
]

function toChineseAmount(amount: number): string {
  const digits = ['零', '壹', '贰', '叁', '肆', '伍', '陆', '柒', '捌', '玖']
  const units = ['分', '角', '元', '拾', '佰', '仟', '万', '亿']
  const numStr = amount.toFixed(2)
  const [integerPart, decimalPart] = numStr.split('.')
  let result = ''
  for (let i = 0; i < integerPart.length; i++) {
    const digit = parseInt(integerPart[i])
    const unitIndex = integerPart.length - 1 - i + 2
    if (digit !== 0) {
      result += digits[digit] + units[unitIndex]
    } else {
      if (result && !result.endsWith('零')) {
        result += '零'
      }
    }
  }

  if (parseInt(decimalPart[0]) !== 0) {
    result += digits[parseInt(decimalPart[0])] + '角'
  }
  if (parseInt(decimalPart[1]) !== 0) {
    result += digits[parseInt(decimalPart[1])] + '分'
  }

  return result || '零元整'
}

export interface ComplianceResult {
  rule: ComplianceRule
  passed: boolean
  affectedNodes?: string[]
}

export function runComplianceCheck(ctx: EditorContext): ComplianceResult[] {
  return contractComplianceRules.map(rule => {
    try {
      const passed = rule.check(ctx)
      return { rule, passed }
    } catch {
      return { rule, passed: true }
    }
  })
}

export function registerContractCompliance() {
}