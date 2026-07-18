/**
 * contractSchemas.test.ts
 *
 * 测试合同节点 Schema 定义和 registerContractSchemas 注册逻辑。
 * 通过 mock registry 验证注册调用，并验证每个 schema 的结构完整性。
 */
import { describe, it, expect, vi, beforeEach } from 'vitest'

const { registerSchemasMock, registerEditorSchemasMock } = vi.hoisted(() => ({
  registerSchemasMock: vi.fn(),
  registerEditorSchemasMock: vi.fn(),
}))

vi.mock('./registry', () => ({
  registry: {
    registerSchemas: registerSchemasMock,
    registerEditorSchemas: registerEditorSchemasMock,
  },
}))

import { contractSchemas, registerContractSchemas } from './contractSchemas'

describe('contractSchemas.ts', () => {
  beforeEach(() => {
    registerSchemasMock.mockClear()
    registerEditorSchemasMock.mockClear()
  })

  describe('contractSchemas 常量', () => {
    it('是数组', () => {
      expect(Array.isArray(contractSchemas)).toBe(true)
    })

    it('包含 11 个 schema', () => {
      expect(contractSchemas).toHaveLength(11)
    })

    it('所有 schema 都有 type 字段（非空字符串）', () => {
      for (const s of contractSchemas) {
        expect(typeof s.type).toBe('string')
        expect(s.type.length).toBeGreaterThan(0)
      }
    })

    it('所有 schema 都有 group=block', () => {
      for (const s of contractSchemas) {
        expect(s.group).toBe('block')
      }
    })

    it('所有 schema 都有 title 字段', () => {
      for (const s of contractSchemas) {
        expect(typeof s.title).toBe('string')
        expect(s.title.length).toBeGreaterThan(0)
      }
    })

    it('所有 schema 都有 category=合同', () => {
      for (const s of contractSchemas) {
        expect(s.category).toBe('合同')
      }
    })

    it('所有 schema 都有 isContainer 布尔值', () => {
      for (const s of contractSchemas) {
        expect(typeof s.isContainer).toBe('boolean')
      }
    })

    it('所有 schema 都有 props 数组', () => {
      for (const s of contractSchemas) {
        expect(Array.isArray(s.props)).toBe(true)
      }
    })

    it('type 在所有 schema 中唯一', () => {
      const types = contractSchemas.map((s) => s.type)
      const unique = new Set(types)
      expect(unique.size).toBe(types.length)
    })
  })

  describe('contractClause', () => {
    const clause = contractSchemas.find((s) => s.type === 'contractClause')!

    it('是容器节点', () => {
      expect(clause.isContainer).toBe(true)
    })

    it('allowedChildren 包含 paragraph/list/table/templateVar/callout', () => {
      expect(clause.allowedChildren).toEqual(['paragraph', 'list', 'table', 'templateVar', 'callout'])
    })

    it('allowedParents 包含 doc/contractSection', () => {
      expect(clause.allowedParents).toEqual(['doc', 'contractSection'])
    })

    it('props 包含 clauseCode/clauseTitle/category/isMandatory/riskLevel/riskDescription/complianceRules', () => {
      const propNames = clause.props.map((p) => p.name)
      expect(propNames).toContain('clauseCode')
      expect(propNames).toContain('clauseTitle')
      expect(propNames).toContain('category')
      expect(propNames).toContain('isMandatory')
      expect(propNames).toContain('riskLevel')
      expect(propNames).toContain('riskDescription')
      expect(propNames).toContain('complianceRules')
    })

    it('clauseCode validator 拒绝空字符串', () => {
      const prop = clause.props.find((p) => p.name === 'clauseCode')!
      expect(prop.validator!('')).toBe('条款编号不能为空')
      expect(prop.validator!('A001')).toBeNull()
    })

    it('clauseTitle validator 拒绝空字符串', () => {
      const prop = clause.props.find((p) => p.name === 'clauseTitle')!
      expect(prop.validator!('')).toBe('条款标题不能为空')
      expect(prop.validator!('总则')).toBeNull()
    })

    it('category 选项包含 13 种条款类别', () => {
      const prop = clause.props.find((p) => p.name === 'category')!
      const values = prop.options!.map((o) => o.value)
      expect(values).toEqual([
        'general', 'subject', 'price', 'delivery', 'quality', 'payment',
        'liability', 'confidential', 'ip', 'dispute', 'force_majeure',
        'termination', 'other',
      ])
      expect(prop.default).toBe('general')
    })

    it('riskLevel 选项包含 low/medium/high', () => {
      const prop = clause.props.find((p) => p.name === 'riskLevel')!
      const values = prop.options!.map((o) => o.value)
      expect(values).toEqual(['low', 'medium', 'high'])
      expect(prop.default).toBe('low')
    })

    it('defaultProps 包含默认值', () => {
      expect(clause.defaultProps).toMatchObject({
        clauseCode: '',
        clauseTitle: '',
        category: 'general',
        isMandatory: false,
        riskLevel: 'low',
      })
    })
  })

  describe('contractSection', () => {
    const section = contractSchemas.find((s) => s.type === 'contractSection')!

    it('是容器节点', () => {
      expect(section.isContainer).toBe(true)
    })

    it('allowedChildren 包含 contractClause/heading/paragraph/divider', () => {
      expect(section.allowedChildren).toEqual(['contractClause', 'heading', 'paragraph', 'divider'])
    })

    it('allowedParents 只有 doc', () => {
      expect(section.allowedParents).toEqual(['doc'])
    })

    it('sectionTitle validator 拒绝空字符串', () => {
      const prop = section.props.find((p) => p.name === 'sectionTitle')!
      expect(prop.validator!('')).toBe('章节标题不能为空')
      expect(prop.validator!('第一章 总则')).toBeNull()
    })

    it('defaultProps 包含 sectionNumber=第一章', () => {
      expect(section.defaultProps).toMatchObject({ sectionNumber: '第一章', sectionTitle: '' })
    })
  })

  describe('contractPartyInfo', () => {
    const party = contractSchemas.find((s) => s.type === 'contractPartyInfo')!

    it('不是容器节点', () => {
      expect(party.isContainer).toBe(false)
    })

    it('partyRole 选项包含 4 种角色', () => {
      const prop = party.props.find((p) => p.name === 'partyRole')!
      const values = prop.options!.map((o) => o.value)
      expect(values).toEqual(['party_a', 'party_b', 'party_c', 'party_d'])
      expect(prop.default).toBe('party_a')
    })

    it('format 选项包含 table/paragraph', () => {
      const prop = party.props.find((p) => p.name === 'format')!
      const values = prop.options!.map((o) => o.value)
      expect(values).toEqual(['table', 'paragraph'])
      expect(prop.default).toBe('table')
    })

    it('props 包含所有签约方字段', () => {
      const propNames = party.props.map((p) => p.name)
      expect(propNames).toContain('partyName')
      expect(propNames).toContain('taxNo')
      expect(propNames).toContain('legalRep')
      expect(propNames).toContain('agent')
      expect(propNames).toContain('address')
      expect(propNames).toContain('phone')
      expect(propNames).toContain('bankName')
      expect(propNames).toContain('bankAccount')
    })
  })

  describe('contractSignBlock', () => {
    const sign = contractSchemas.find((s) => s.type === 'contractSignBlock')!

    it('不是容器节点', () => {
      expect(sign.isContainer).toBe(false)
    })

    it('partyRole 选项包含 5 种角色（包括 both）', () => {
      const prop = sign.props.find((p) => p.name === 'partyRole')!
      const values = prop.options!.map((o) => o.value)
      expect(values).toEqual(['party_a', 'party_b', 'party_c', 'party_d', 'both'])
      expect(prop.default).toBe('party_a')
    })

    it('layout 选项包含 vertical/horizontal', () => {
      const prop = sign.props.find((p) => p.name === 'layout')!
      const values = prop.options!.map((o) => o.value)
      expect(values).toEqual(['vertical', 'horizontal'])
      expect(prop.default).toBe('vertical')
    })

    it('defaultProps 包含所有显示控制字段', () => {
      expect(sign.defaultProps).toMatchObject({
        partyRole: 'party_a',
        showSealArea: true,
        showSignatureLine: true,
        showDate: true,
        showTitle: true,
        layout: 'vertical',
        sealLabel: '公章',
      })
    })
  })

  describe('contractSchedule', () => {
    const schedule = contractSchemas.find((s) => s.type === 'contractSchedule')!

    it('是容器节点', () => {
      expect(schedule.isContainer).toBe(true)
    })

    it('allowedChildren 只有 scheduleItem', () => {
      expect(schedule.allowedChildren).toEqual(['scheduleItem'])
    })

    it('defaultProps 包含 title=附件清单', () => {
      expect(schedule.defaultProps).toMatchObject({ title: '附件清单' })
    })
  })

  describe('scheduleItem', () => {
    const item = contractSchemas.find((s) => s.type === 'scheduleItem')!

    it('不是容器节点', () => {
      expect(item.isContainer).toBe(false)
    })

    it('是 hidden', () => {
      expect(item.hidden).toBe(true)
    })

    it('allowedParents 只有 contractSchedule', () => {
      expect(item.allowedParents).toEqual(['contractSchedule'])
    })

    it('props 包含 number/name/description', () => {
      const propNames = item.props.map((p) => p.name)
      expect(propNames).toContain('number')
      expect(propNames).toContain('name')
      expect(propNames).toContain('description')
    })
  })

  describe('contractTableOfContents', () => {
    const toc = contractSchemas.find((s) => s.type === 'contractTableOfContents')!

    it('不是容器节点', () => {
      expect(toc.isContainer).toBe(false)
    })

    it('defaultProps 包含 autoGenerate=true 和 level=3', () => {
      expect(toc.defaultProps).toMatchObject({
        title: '目录',
        autoGenerate: true,
        level: 3,
        showPageNumber: true,
      })
    })
  })

  describe('contractTotalAmount', () => {
    const amount = contractSchemas.find((s) => s.type === 'contractTotalAmount')!

    it('不是容器节点', () => {
      expect(amount.isContainer).toBe(false)
    })

    it('currency 选项包含 CNY/USD/EUR/JPY', () => {
      const prop = amount.props.find((p) => p.name === 'currency')!
      const values = prop.options!.map((o) => o.value)
      expect(values).toEqual(['CNY', 'USD', 'EUR', 'JPY'])
      expect(prop.default).toBe('CNY')
    })

    it('defaultProps 包含 showChineseAmount=true 和 taxRate=13', () => {
      expect(amount.defaultProps).toMatchObject({
        currency: 'CNY',
        showChineseAmount: true,
        showTaxBreakdown: false,
        taxRate: 13,
      })
    })
  })

  describe('contractRiskAlert', () => {
    const alert = contractSchemas.find((s) => s.type === 'contractRiskAlert')!

    it('不是容器节点', () => {
      expect(alert.isContainer).toBe(false)
    })

    it('allowedParents 包含 doc 和 contractClause', () => {
      expect(alert.allowedParents).toEqual(['doc', 'contractClause'])
    })

    it('level 选项包含 info/warning/error', () => {
      const prop = alert.props.find((p) => p.name === 'level')!
      const values = prop.options!.map((o) => o.value)
      expect(values).toEqual(['info', 'warning', 'error'])
      expect(prop.default).toBe('warning')
    })

    it('defaultProps 包含 level=warning', () => {
      expect(alert.defaultProps).toMatchObject({
        level: 'warning',
        title: '',
        message: '',
        suggestion: '',
      })
    })
  })

  describe('contractEffectiveDate', () => {
    const date = contractSchemas.find((s) => s.type === 'contractEffectiveDate')!

    it('不是容器节点', () => {
      expect(date.isContainer).toBe(false)
    })

    it('defaultProps 包含 autoCalculate=true', () => {
      expect(date.defaultProps).toMatchObject({ autoCalculate: true })
    })

    it('props 包含 effectiveDate/expiryDate/term/autoCalculate', () => {
      const propNames = date.props.map((p) => p.name)
      expect(propNames).toContain('effectiveDate')
      expect(propNames).toContain('expiryDate')
      expect(propNames).toContain('term')
      expect(propNames).toContain('autoCalculate')
    })
  })

  describe('contractNumber', () => {
    const num = contractSchemas.find((s) => s.type === 'contractNumber')!

    it('不是容器节点', () => {
      expect(num.isContainer).toBe(false)
    })

    it('format 选项包含 compact/full', () => {
      const prop = num.props.find((p) => p.name === 'format')!
      const values = prop.options!.map((o) => o.value)
      expect(values).toEqual(['compact', 'full'])
      expect(prop.default).toBe('full')
    })

    it('props 包含 contractNo/signDate/signLocation', () => {
      const propNames = num.props.map((p) => p.name)
      expect(propNames).toContain('contractNo')
      expect(propNames).toContain('signDate')
      expect(propNames).toContain('signLocation')
    })
  })

  describe('registerContractSchemas()', () => {
    it('调用 registry.registerSchemas 一次', () => {
      registerContractSchemas()
      expect(registerSchemasMock).toHaveBeenCalledTimes(1)
      const passed = registerSchemasMock.mock.calls[0][0]
      expect(passed).toBe(contractSchemas)
    })

    it('调用 registry.registerEditorSchemas 注册 document 编辑器', () => {
      registerContractSchemas()
      expect(registerEditorSchemasMock).toHaveBeenCalledTimes(1)
      const call = registerEditorSchemasMock.mock.calls[0]
      expect(call[0]).toBe('document')
      expect(call[1]).toEqual(contractSchemas.map((s) => s.type))
    })

    it('多次调用幂等（每次都重新注册）', () => {
      registerContractSchemas()
      registerContractSchemas()
      expect(registerSchemasMock).toHaveBeenCalledTimes(2)
      expect(registerEditorSchemasMock).toHaveBeenCalledTimes(2)
    })
  })
})
