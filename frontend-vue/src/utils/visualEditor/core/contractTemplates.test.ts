import { describe, it, expect } from 'vitest'
import {
  standardContractTemplates,
  getStandardTemplatesByType,
  getStandardTemplateById,
  getAllStandardTemplates,
  type ContractTemplate,
} from './contractTemplates'

describe('contractTemplates.ts', () => {
  describe('ContractTemplate 接口', () => {
    it('每个模板包含所有必需字段', () => {
      standardContractTemplates.forEach((t) => {
        expect(t.id).toBeTruthy()
        expect(t.type).toBeTruthy()
        expect(t.name).toBeTruthy()
        expect(t.description).toBeTruthy()
        expect(t.category).toBeTruthy()
        expect(t.htmlContent).toBeTruthy()
        expect(t.fieldConfig).toBeTruthy()
        expect(typeof t.isStandard).toBe('boolean')
        expect(t.createdAt).toBeTruthy()
      })
    })

    it('所有模板 id 唯一', () => {
      const ids = standardContractTemplates.map((t) => t.id)
      const unique = new Set(ids)
      expect(unique.size).toBe(ids.length)
    })

    it('所有模板 type 唯一', () => {
      const types = standardContractTemplates.map((t) => t.type)
      const unique = new Set(types)
      expect(unique.size).toBe(types.length)
    })

    it('所有模板 isStandard 为 true（标准模板）', () => {
      standardContractTemplates.forEach((t) => {
        expect(t.isStandard).toBe(true)
      })
    })

    it('所有模板 category 为"合同"', () => {
      standardContractTemplates.forEach((t) => {
        expect(t.category).toBe('合同')
      })
    })

    it('fieldConfig 是合法 JSON 字符串', () => {
      standardContractTemplates.forEach((t) => {
        expect(() => JSON.parse(t.fieldConfig)).not.toThrow()
      })
    })

    it('fieldConfig 解析后为数组', () => {
      standardContractTemplates.forEach((t) => {
        const config = JSON.parse(t.fieldConfig)
        expect(Array.isArray(config)).toBe(true)
        expect(config.length).toBeGreaterThan(0)
      })
    })

    it('htmlContent 包含模板变量占位符 {{...}}', () => {
      standardContractTemplates.forEach((t) => {
        expect(t.htmlContent).toMatch(/\{\{.+\}\}/)
      })
    })
  })

  describe('采购合同模板（contract.purchase）', () => {
    const purchase = standardContractTemplates.find((t) => t.type === 'contract.purchase')!

    it('存在', () => {
      expect(purchase).toBeDefined()
    })

    it('id 为 contract-standard-purchase', () => {
      expect(purchase.id).toBe('contract-standard-purchase')
    })

    it('名称包含"采购"', () => {
      expect(purchase.name).toContain('采购')
    })

    it('fieldConfig 包含必需字段 ContractNo', () => {
      const config = JSON.parse(purchase.fieldConfig)
      const keys = config.map((f: any) => f.key)
      expect(keys).toContain('ContractNo')
    })

    it('fieldConfig 包含甲方和乙方信息字段', () => {
      const config = JSON.parse(purchase.fieldConfig)
      const keys = config.map((f: any) => f.key)
      expect(keys).toContain('PartyAName')
      expect(keys).toContain('PartyBName')
    })

    it('fieldConfig 包含 TotalAmount 字段且 required', () => {
      const config = JSON.parse(purchase.fieldConfig)
      const totalAmount = config.find((f: any) => f.key === 'TotalAmount')
      expect(totalAmount).toBeDefined()
      expect(totalAmount.required).toBe(true)
    })

    it('fieldConfig 字段都有 group 分组', () => {
      const config = JSON.parse(purchase.fieldConfig)
      config.forEach((f: any) => {
        expect(f.group).toBeTruthy()
      })
    })

    it('htmlContent 包含甲方/乙方标识', () => {
      expect(purchase.htmlContent).toContain('甲方')
      expect(purchase.htmlContent).toContain('乙方')
    })

    it('htmlContent 包含 17 条条款（第一条到第十七条）', () => {
      for (let i = 1; i <= 17; i++) {
        const cnNum = ['一', '二', '三', '四', '五', '六', '七', '八', '九', '十',
          '十一', '十二', '十三', '十四', '十五', '十六', '十七'][i - 1]
        expect(purchase.htmlContent).toContain(`第${cnNum}条`)
      }
    })
  })

  describe('销售合同模板（contract.sales）', () => {
    const sales = standardContractTemplates.find((t) => t.type === 'contract.sales')!

    it('存在', () => {
      expect(sales).toBeDefined()
    })

    it('id 为 contract-standard-sales', () => {
      expect(sales.id).toBe('contract-standard-sales')
    })

    it('名称包含"销售"', () => {
      expect(sales.name).toContain('销售')
    })

    it('htmlContent 包含卖方/买方标识', () => {
      expect(sales.htmlContent).toContain('卖方')
      expect(sales.htmlContent).toContain('买方')
    })

    it('fieldConfig 包含 ShippingMethod 字段', () => {
      const config = JSON.parse(sales.fieldConfig)
      const keys = config.map((f: any) => f.key)
      expect(keys).toContain('ShippingMethod')
    })

    it('fieldConfig 包含 PaymentMethod 字段', () => {
      const config = JSON.parse(sales.fieldConfig)
      const keys = config.map((f: any) => f.key)
      expect(keys).toContain('PaymentMethod')
    })
  })

  describe('服务合同模板（contract.service）', () => {
    const service = standardContractTemplates.find((t) => t.type === 'contract.service')!

    it('存在', () => {
      expect(service).toBeDefined()
    })

    it('id 为 contract-standard-service', () => {
      expect(service.id).toBe('contract-standard-service')
    })

    it('名称包含"服务"', () => {
      expect(service.name).toContain('服务')
    })

    it('htmlContent 包含委托方/服务方标识', () => {
      expect(service.htmlContent).toContain('委托方')
      expect(service.htmlContent).toContain('服务方')
    })

    it('fieldConfig 包含 ServiceScope 和 ServiceContent 字段', () => {
      const config = JSON.parse(service.fieldConfig)
      const keys = config.map((f: any) => f.key)
      expect(keys).toContain('ServiceScope')
      expect(keys).toContain('ServiceContent')
    })

    it('fieldConfig 包含 ServiceFee 字段且 required', () => {
      const config = JSON.parse(service.fieldConfig)
      const fee = config.find((f: any) => f.key === 'ServiceFee')
      expect(fee).toBeDefined()
      expect(fee.required).toBe(true)
    })
  })

  describe('getStandardTemplatesByType()', () => {
    it('按 type 过滤返回匹配模板', () => {
      const result = getStandardTemplatesByType('contract.purchase')
      expect(result).toHaveLength(1)
      expect(result[0].type).toBe('contract.purchase')
    })

    it('不存在的 type 返回空数组', () => {
      const result = getStandardTemplatesByType('contract.nonexistent')
      expect(result).toEqual([])
    })

    it('空字符串返回空数组', () => {
      const result = getStandardTemplatesByType('')
      expect(result).toEqual([])
    })

    it('返回数组是新引用（非原数组）', () => {
      const r1 = getStandardTemplatesByType('contract.purchase')
      const r2 = getStandardTemplatesByType('contract.purchase')
      expect(r1).not.toBe(r2)
      expect(r1).toEqual(r2)
    })
  })

  describe('getStandardTemplateById()', () => {
    it('按 id 查找返回模板', () => {
      const result = getStandardTemplateById('contract-standard-purchase')
      expect(result).toBeDefined()
      expect(result!.id).toBe('contract-standard-purchase')
    })

    it('不存在的 id 返回 undefined', () => {
      const result = getStandardTemplateById('nonexistent-id')
      expect(result).toBeUndefined()
    })

    it('空字符串返回 undefined', () => {
      const result = getStandardTemplateById('')
      expect(result).toBeUndefined()
    })

    it('返回所有3个标准模板', () => {
      expect(getStandardTemplateById('contract-standard-purchase')).toBeDefined()
      expect(getStandardTemplateById('contract-standard-sales')).toBeDefined()
      expect(getStandardTemplateById('contract-standard-service')).toBeDefined()
    })
  })

  describe('getAllStandardTemplates()', () => {
    it('返回所有标准模板', () => {
      const result = getAllStandardTemplates()
      expect(result).toHaveLength(3)
    })

    it('返回的数组包含所有3种类型', () => {
      const result = getAllStandardTemplates()
      const types = result.map((t) => t.type)
      expect(types).toContain('contract.purchase')
      expect(types).toContain('contract.sales')
      expect(types).toContain('contract.service')
    })

    it('返回的是原数组引用', () => {
      const r1 = getAllStandardTemplates()
      const r2 = getAllStandardTemplates()
      expect(r1).toBe(r2)
    })
  })
})
