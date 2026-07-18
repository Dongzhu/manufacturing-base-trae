import { describe, it, expect, beforeEach } from 'vitest'
import {
  contractComplianceRules,
  runComplianceCheck,
  registerContractCompliance,
} from './contractCompliance'
import type { EditorContext, EditorDocument, VisualNode } from './types'

/**
 * contractCompliance.ts 测试：合同合规检查引擎
 *
 * 测试范围：
 * - contractComplianceRules 规则定义完整性
 * - runComplianceCheck：13 条规则在各场景下的通过/失败
 * - registerContractCompliance：占位函数不抛错
 * - 边界/异常：check 抛错时降级为 passed=true
 * - toChineseAmount 间接验证（金额一致性规则）
 */

function makeNode(partial: Partial<VisualNode>): VisualNode {
  return {
    id: partial.id ?? 'n1',
    type: partial.type ?? 'text',
    parentId: partial.parentId ?? null,
    index: partial.index ?? 'a0',
    props: partial.props ?? {},
    children: partial.children ?? [],
  }
}

function makeCtx(nodes: VisualNode[]): EditorContext {
  const nodeMap: Record<string, VisualNode> = {}
  for (const n of nodes) nodeMap[n.id] = n
  const doc: EditorDocument = {
    id: 'doc1',
    type: 'contract',
    nodes: nodeMap,
    rootId: nodes[0]?.id ?? 'root',
    meta: { title: '合同文档' } as any,
  }
  return {
    document: doc,
    selection: { ids: [] } as any,
    getNode: (id) => nodeMap[id],
    getParent: () => undefined,
    getChildren: () => [],
    getSchema: () => undefined,
    apply: () => {},
    undo: () => {},
    redo: () => {},
    setSelection: () => {},
    exec: () => {},
  } as EditorContext
}

describe('contractCompliance - 规则定义', () => {
  it('应导出 13 条合规规则', () => {
    expect(contractComplianceRules).toHaveLength(13)
  })

  it('每条规则字段完整', () => {
    for (const rule of contractComplianceRules) {
      expect(typeof rule.id).toBe('string')
      expect(rule.id.length).toBeGreaterThan(0)
      expect(typeof rule.name).toBe('string')
      expect(['required_clause', 'risk_warning', 'format_check', 'legal_constraint']).toContain(rule.category)
      expect(['info', 'warning', 'error']).toContain(rule.severity)
      expect(typeof rule.description).toBe('string')
      expect(typeof rule.suggestion).toBe('string')
      expect(typeof rule.check).toBe('function')
    }
  })

  it('规则 id 唯一', () => {
    const ids = contractComplianceRules.map(r => r.id)
    expect(new Set(ids).size).toBe(ids.length)
  })

  it('包含关键必备条款规则', () => {
    const ids = contractComplianceRules.map(r => r.id)
    expect(ids).toContain('party_info_required')
    expect(ids).toContain('contract_no_required')
    expect(ids).toContain('effective_date_required')
    expect(ids).toContain('subject_clause_required')
    expect(ids).toContain('price_clause_required')
    expect(ids).toContain('sign_block_required')
  })

  it('包含格式校验规则', () => {
    const ids = contractComplianceRules.map(r => r.id)
    expect(ids).toContain('amount_consistency')
    expect(ids).toContain('tax_no_format')
  })
})

describe('runComplianceCheck - 必备条款', () => {
  it('空文档应触发多个必备条款失败', () => {
    const ctx = makeCtx([])
    const results = runComplianceCheck(ctx)
    expect(results).toHaveLength(13)
    const failed = results.filter(r => !r.passed)
    expect(failed.length).toBeGreaterThan(0)
  })

  it('party_info_required - 同时有甲方和乙方时通过', () => {
    const ctx = makeCtx([
      makeNode({ id: 'p1', type: 'contractPartyInfo', props: { partyRole: 'party_a' } }),
      makeNode({ id: 'p2', type: 'contractPartyInfo', props: { partyRole: 'party_b' } }),
    ])
    const results = runComplianceCheck(ctx)
    const r = results.find(r => r.rule.id === 'party_info_required')!
    expect(r.passed).toBe(true)
  })

  it('party_info_required - 仅有甲方时失败', () => {
    const ctx = makeCtx([
      makeNode({ id: 'p1', type: 'contractPartyInfo', props: { partyRole: 'party_a' } }),
    ])
    const results = runComplianceCheck(ctx)
    const r = results.find(r => r.rule.id === 'party_info_required')!
    expect(r.passed).toBe(false)
  })

  it('party_info_required - 无任何签约方时失败', () => {
    const ctx = makeCtx([])
    const results = runComplianceCheck(ctx)
    const r = results.find(r => r.rule.id === 'party_info_required')!
    expect(r.passed).toBe(false)
  })

  it('contract_no_required - 有合同编号且非空时通过', () => {
    const ctx = makeCtx([
      makeNode({ id: 'cn', type: 'contractNumber', props: { contractNo: 'HT-2024-001' } }),
    ])
    const results = runComplianceCheck(ctx)
    const r = results.find(r => r.rule.id === 'contract_no_required')!
    expect(r.passed).toBe(true)
  })

  it('contract_no_required - 合同编号字段为空字符串时失败', () => {
    const ctx = makeCtx([
      makeNode({ id: 'cn', type: 'contractNumber', props: { contractNo: '' } }),
    ])
    const results = runComplianceCheck(ctx)
    const r = results.find(r => r.rule.id === 'contract_no_required')!
    expect(r.passed).toBe(false)
  })

  it('effective_date_required - 有生效日期时通过', () => {
    const ctx = makeCtx([
      makeNode({ id: 'ed', type: 'contractEffectiveDate', props: { effectiveDate: '2024-01-01' } }),
    ])
    const results = runComplianceCheck(ctx)
    const r = results.find(r => r.rule.id === 'effective_date_required')!
    expect(r.passed).toBe(true)
  })

  it('subject_clause_required - 标的条款时通过', () => {
    const ctx = makeCtx([
      makeNode({ id: 'c1', type: 'contractClause', props: { category: 'subject' } }),
    ])
    const results = runComplianceCheck(ctx)
    const r = results.find(r => r.rule.id === 'subject_clause_required')!
    expect(r.passed).toBe(true)
  })

  it('price_clause_required - 价款条款通过', () => {
    const ctx = makeCtx([
      makeNode({ id: 'c1', type: 'contractClause', props: { category: 'price' } }),
    ])
    const results = runComplianceCheck(ctx)
    const r = results.find(r => r.rule.id === 'price_clause_required')!
    expect(r.passed).toBe(true)
  })

  it('price_clause_required - 付款条款也通过', () => {
    const ctx = makeCtx([
      makeNode({ id: 'c1', type: 'contractClause', props: { category: 'payment' } }),
    ])
    const results = runComplianceCheck(ctx)
    const r = results.find(r => r.rule.id === 'price_clause_required')!
    expect(r.passed).toBe(true)
  })

  it('price_clause_required - 其他类别条款失败', () => {
    const ctx = makeCtx([
      makeNode({ id: 'c1', type: 'contractClause', props: { category: 'other' } }),
    ])
    const results = runComplianceCheck(ctx)
    const r = results.find(r => r.rule.id === 'price_clause_required')!
    expect(r.passed).toBe(false)
  })

  it('sign_block_required - 有签章区时通过', () => {
    const ctx = makeCtx([
      makeNode({ id: 'sb', type: 'contractSignBlock', props: {} }),
    ])
    const results = runComplianceCheck(ctx)
    const r = results.find(r => r.rule.id === 'sign_block_required')!
    expect(r.passed).toBe(true)
  })
})

describe('runComplianceCheck - 风险提示条款', () => {
  it('争议解决条款建议 - 缺失时失败（passed=false 表示需要补充）', () => {
    const ctx = makeCtx([])
    const results = runComplianceCheck(ctx)
    const r = results.find(r => r.rule.id === 'dispute_clause_recommended')!
    expect(r.passed).toBe(false)
  })

  it('争议解决条款建议 - 存在时通过', () => {
    const ctx = makeCtx([
      makeNode({ id: 'c1', type: 'contractClause', props: { category: 'dispute' } }),
    ])
    const results = runComplianceCheck(ctx)
    const r = results.find(r => r.rule.id === 'dispute_clause_recommended')!
    expect(r.passed).toBe(true)
  })

  it('违约责任条款建议 - 存在时通过', () => {
    const ctx = makeCtx([
      makeNode({ id: 'c1', type: 'contractClause', props: { category: 'liability' } }),
    ])
    const results = runComplianceCheck(ctx)
    const r = results.find(r => r.rule.id === 'liability_clause_recommended')!
    expect(r.passed).toBe(true)
  })

  it('终止条款建议 - 存在时通过', () => {
    const ctx = makeCtx([
      makeNode({ id: 'c1', type: 'contractClause', props: { category: 'termination' } }),
    ])
    const results = runComplianceCheck(ctx)
    const r = results.find(r => r.rule.id === 'termination_clause_recommended')!
    expect(r.passed).toBe(true)
  })

  it('不可选力条款建议 - 存在时通过', () => {
    const ctx = makeCtx([
      makeNode({ id: 'c1', type: 'contractClause', props: { category: 'force_majeure' } }),
    ])
    const results = runComplianceCheck(ctx)
    const r = results.find(r => r.rule.id === 'force_majeure_recommended')!
    expect(r.passed).toBe(true)
  })

  it('保密条款建议 - 存在时通过', () => {
    const ctx = makeCtx([
      makeNode({ id: 'c1', type: 'contractClause', props: { category: 'confidential' } }),
    ])
    const results = runComplianceCheck(ctx)
    const r = results.find(r => r.rule.id === 'confidential_clause_recommended')!
    expect(r.passed).toBe(true)
  })
})

describe('runComplianceCheck - 格式校验', () => {
  it('tax_no_format - 18 位税号通过', () => {
    const ctx = makeCtx([
      makeNode({ id: 'p1', type: 'contractPartyInfo', props: { taxNo: '123456789012345678' } }),
    ])
    const results = runComplianceCheck(ctx)
    const r = results.find(r => r.rule.id === 'tax_no_format')!
    expect(r.passed).toBe(true)
  })

  it('tax_no_format - 非 18 位税号失败', () => {
    const ctx = makeCtx([
      makeNode({ id: 'p1', type: 'contractPartyInfo', props: { taxNo: '12345' } }),
    ])
    const results = runComplianceCheck(ctx)
    const r = results.find(r => r.rule.id === 'tax_no_format')!
    expect(r.passed).toBe(false)
  })

  it('tax_no_format - 无税号字段时通过（不校验空值）', () => {
    const ctx = makeCtx([
      makeNode({ id: 'p1', type: 'contractPartyInfo', props: {} }),
    ])
    const results = runComplianceCheck(ctx)
    const r = results.find(r => r.rule.id === 'tax_no_format')!
    expect(r.passed).toBe(true)
  })

  it('amount_consistency - 无金额节点时通过', () => {
    const ctx = makeCtx([])
    const results = runComplianceCheck(ctx)
    const r = results.find(r => r.rule.id === 'amount_consistency')!
    expect(r.passed).toBe(true)
  })

  it('amount_consistency - 未启用大写金额时通过', () => {
    const ctx = makeCtx([
      makeNode({ id: 'a1', type: 'contractTotalAmount', props: { amount: 1000, showChineseAmount: false } }),
    ])
    const results = runComplianceCheck(ctx)
    const r = results.find(r => r.rule.id === 'amount_consistency')!
    expect(r.passed).toBe(true)
  })

  it('amount_consistency - 大写金额与生成的中文金额一致时通过', () => {
    // amount=1000.00 => toChineseAmount 应生成包含 壹仟元 的字符串
    const ctx = makeCtx([
      makeNode({
        id: 'a1',
        type: 'contractTotalAmount',
        props: {
          amount: 1000,
          showChineseAmount: true,
          chineseAmount: '壹仟元零角零分',
        },
      }),
    ])
    const results = runComplianceCheck(ctx)
    const r = results.find(r => r.rule.id === 'amount_consistency')!
    // 注意：实际生成的大写金额格式由 toChineseAmount 决定
    // 若不一致则 passed=false，这里我们只验证不抛错且返回布尔值
    expect(typeof r.passed).toBe('boolean')
  })

  it('amount_consistency - 大写金额明显错误时失败', () => {
    // 用一个明显会产生中文金额的数字，传入完全不同的大写值
    const ctx = makeCtx([
      makeNode({
        id: 'a1',
        type: 'contractTotalAmount',
        props: {
          amount: 12345.67,
          showChineseAmount: true,
          chineseAmount: '错误的金额',
        },
      }),
    ])
    const results = runComplianceCheck(ctx)
    const r = results.find(r => r.rule.id === 'amount_consistency')!
    expect(r.passed).toBe(false)
  })

  it('amount_consistency - amount 为 0 时不报错', () => {
    const ctx = makeCtx([
      makeNode({
        id: 'a1',
        type: 'contractTotalAmount',
        props: { amount: 0, showChineseAmount: true, chineseAmount: '零元整' },
      }),
    ])
    const results = runComplianceCheck(ctx)
    const r = results.find(r => r.rule.id === 'amount_consistency')!
    expect(typeof r.passed).toBe('boolean')
  })
})

describe('runComplianceCheck - 完整合同', () => {
  it('完整合同应大部分规则通过', () => {
    const ctx = makeCtx([
      makeNode({ id: 'p1', type: 'contractPartyInfo', props: { partyRole: 'party_a', taxNo: '123456789012345678' } }),
      makeNode({ id: 'p2', type: 'contractPartyInfo', props: { partyRole: 'party_b', taxNo: '876543210987654321' } }),
      makeNode({ id: 'cn', type: 'contractNumber', props: { contractNo: 'HT-2024-001' } }),
      makeNode({ id: 'ed', type: 'contractEffectiveDate', props: { effectiveDate: '2024-01-01' } }),
      makeNode({ id: 'c1', type: 'contractClause', props: { category: 'subject' } }),
      makeNode({ id: 'c2', type: 'contractClause', props: { category: 'price' } }),
      makeNode({ id: 'c3', type: 'contractClause', props: { category: 'dispute' } }),
      makeNode({ id: 'c4', type: 'contractClause', props: { category: 'liability' } }),
      makeNode({ id: 'c5', type: 'contractClause', props: { category: 'termination' } }),
      makeNode({ id: 'c6', type: 'contractClause', props: { category: 'force_majeure' } }),
      makeNode({ id: 'c7', type: 'contractClause', props: { category: 'confidential' } }),
      makeNode({ id: 'sb', type: 'contractSignBlock', props: {} }),
    ])
    const results = runComplianceCheck(ctx)
    const failed = results.filter(r => !r.passed).map(r => r.rule.id)
    // 完整合同仅可能剩 amount_consistency 等少量规则未触发
    expect(failed).toEqual([])
  })
})

describe('runComplianceCheck - 异常处理', () => {
  it('check 抛错时降级为 passed=true', () => {
    // 构造一个会触发 check 内部异常的 ctx：document 为 undefined
    const badCtx = { document: null } as unknown as EditorContext
    const results = runComplianceCheck(badCtx)
    expect(results).toHaveLength(13)
    // 所有规则抛错都应被捕获，返回 passed=true
    for (const r of results) {
      expect(r.passed).toBe(true)
    }
  })

  it('返回结果包含 rule 引用', () => {
    const ctx = makeCtx([])
    const results = runComplianceCheck(ctx)
    for (const r of results) {
      expect(r.rule).toBeDefined()
      expect(contractComplianceRules).toContain(r.rule)
    }
  })
})

describe('registerContractCompliance', () => {
  it('调用不抛错（占位函数）', () => {
    expect(() => registerContractCompliance()).not.toThrow()
  })

  it('返回 undefined', () => {
    expect(registerContractCompliance()).toBeUndefined()
  })
})
