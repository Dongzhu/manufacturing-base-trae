import { describe, expect, it } from 'vitest'
import {
  isIntegerUnit,
  validateQuantity,
  formatQuantity,
  parseAndValidateQuantity,
} from './quantityValidator'

/**
 * quantityValidator.ts 测试：数量验证与格式化
 *
 * 测试范围：
 * - isIntegerUnit：整数单位识别
 * - validateQuantity：数量验证（整数单位、小数单位、边界值）
 * - formatQuantity：数量格式化
 * - parseAndValidateQuantity：解析并验证输入
 *
 * 业务关键性：
 * - 涉及采购、生产、出库等核心业务流程的数量输入验证
 * - 整数单位（个、件、台等）不允许小数，防止数据错误
 * - 小数单位保留两位小数，确保精度一致性
 */

describe('isIntegerUnit', () => {
  describe('整数单位识别', () => {
    it('识别中文整数单位', () => {
      expect(isIntegerUnit('个')).toBe(true)
      expect(isIntegerUnit('件')).toBe(true)
      expect(isIntegerUnit('台')).toBe(true)
      expect(isIntegerUnit('套')).toBe(true)
    })

    it('识别英文整数单位', () => {
      expect(isIntegerUnit('pcs')).toBe(true)
      expect(isIntegerUnit('set')).toBe(true)
      expect(isIntegerUnit('unit')).toBe(true)
      expect(isIntegerUnit('item')).toBe(true)
    })

    it('大小写不敏感', () => {
      expect(isIntegerUnit('PCS')).toBe(true)
      expect(isIntegerUnit('Pcs')).toBe(true)
      expect(isIntegerUnit('SET')).toBe(true)
    })

    it('非整数单位返回 false', () => {
      expect(isIntegerUnit('kg')).toBe(false)
      expect(isIntegerUnit('米')).toBe(false)
      expect(isIntegerUnit('m')).toBe(false)
      expect(isIntegerUnit('l')).toBe(false)
      expect(isIntegerUnit('吨')).toBe(false)
    })

    it('空字符串返回 false', () => {
      expect(isIntegerUnit('')).toBe(false)
    })

    it('带空格的单位返回 true（trim 后匹配）', () => {
      expect(isIntegerUnit(' pcs')).toBe(true)
      expect(isIntegerUnit('pcs ')).toBe(true)
    })
  })
})

describe('validateQuantity', () => {
  describe('无效输入处理', () => {
    it('非数字字符串返回无效', () => {
      const result = validateQuantity('abc', 'kg')
      expect(result.valid).toBe(false)
      expect(result.message).toBe('请输入有效的数值')
    })

    it('空字符串返回无效', () => {
      const result = validateQuantity('', 'kg')
      expect(result.valid).toBe(false)
      expect(result.message).toBe('请输入有效的数值')
    })

    it('NaN 返回无效', () => {
      const result = validateQuantity(NaN, 'kg')
      expect(result.valid).toBe(false)
      expect(result.message).toBe('请输入有效的数值')
    })
  })

  describe('负数处理', () => {
    it('负数返回无效并提供修正值 0', () => {
      const result = validateQuantity(-5, 'kg')
      expect(result.valid).toBe(false)
      expect(result.message).toBe('数量不能为负数')
      expect(result.correctedValue).toBe(0)
    })

    it('负数整数单位返回修正值 0', () => {
      const result = validateQuantity(-10, 'pcs')
      expect(result.valid).toBe(false)
      expect(result.correctedValue).toBe(0)
    })

    it('负数字符串返回修正值 0', () => {
      const result = validateQuantity('-100', 'kg')
      expect(result.valid).toBe(false)
      expect(result.correctedValue).toBe(0)
    })
  })

  describe('整数单位验证', () => {
    it('整数单位接受整数输入', () => {
      const result = validateQuantity(10, 'pcs')
      expect(result.valid).toBe(true)
      expect(result.correctedValue).toBe(10)
    })

    it('整数单位拒绝小数输入并自动修正', () => {
      const result = validateQuantity(10.5, 'pcs')
      expect(result.valid).toBe(false)
      expect(result.message).toContain('必须为整数')
      expect(result.correctedValue).toBe(11) // Math.round(10.5) = 11
    })

    it('整数单位小数向下修正', () => {
      const result = validateQuantity(10.4, '个')
      expect(result.valid).toBe(false)
      expect(result.correctedValue).toBe(10)
    })

    it('整数单位字符串小数修正', () => {
      const result = validateQuantity('5.7', '件')
      expect(result.valid).toBe(false)
      expect(result.correctedValue).toBe(6)
    })

    it('整数单位零值有效', () => {
      const result = validateQuantity(0, 'pcs')
      expect(result.valid).toBe(true)
      expect(result.correctedValue).toBe(0)
    })

    it('整数单位大数值有效', () => {
      const result = validateQuantity(10000, '台')
      expect(result.valid).toBe(true)
      expect(result.correctedValue).toBe(10000)
    })
  })

  describe('小数单位验证', () => {
    it('小数单位接受两位小数', () => {
      const result = validateQuantity(10.25, 'kg')
      expect(result.valid).toBe(true)
      expect(result.correctedValue).toBe(10.25)
    })

    it('小数单位接受整数', () => {
      const result = validateQuantity(10, 'kg')
      expect(result.valid).toBe(true)
      expect(result.correctedValue).toBe(10)
    })

    it('小数单位超过两位小数自动修正', () => {
      const result = validateQuantity(10.256, 'kg')
      expect(result.valid).toBe(false)
      expect(result.message).toBe('数值已四舍五入保留两位小数')
      expect(result.correctedValue).toBe(10.26)
    })

    it('小数单位三位小数修正', () => {
      const result = validateQuantity(10.123, '米')
      expect(result.valid).toBe(false)
      expect(result.correctedValue).toBe(10.12)
    })

    it('小数单位字符串修正', () => {
      const result = validateQuantity('5.678', 'kg')
      expect(result.valid).toBe(false)
      expect(result.correctedValue).toBe(5.68)
    })

    it('小数单位一位小数有效', () => {
      const result = validateQuantity(10.5, 'kg')
      expect(result.valid).toBe(true)
      expect(result.correctedValue).toBe(10.5)
    })
  })

  describe('边界情况', () => {
    it('极小正数有效', () => {
      const result = validateQuantity(0.01, 'kg')
      expect(result.valid).toBe(true)
      expect(result.correctedValue).toBe(0.01)
    })

    it('极大数值有效', () => {
      const result = validateQuantity(999999, 'pcs')
      expect(result.valid).toBe(true)
      expect(result.correctedValue).toBe(999999)
    })

    it('浮点精度问题处理', () => {
      // JavaScript 浮点精度问题：0.1 + 0.2 = 0.30000000000000004
      const result = validateQuantity(0.1 + 0.2, 'kg')
      expect(result.valid).toBe(false) // 超过两位小数
      expect(result.correctedValue).toBe(0.3)
    })

    it('Infinity 返回有效（实现行为）', () => {
      // 实现中 Infinity 被视为有效数值
      const result = validateQuantity(Infinity, 'kg')
      expect(result.valid).toBe(true)
      expect(result.correctedValue).toBe(Infinity)
    })

    it('-Infinity 返回无效（负数处理）', () => {
      const result = validateQuantity(-Infinity, 'kg')
      expect(result.valid).toBe(false)
      expect(result.correctedValue).toBe(0)
    })
  })

  describe('字符串输入解析', () => {
    it('解析整数字符串', () => {
      const result = validateQuantity('100', 'pcs')
      expect(result.valid).toBe(true)
      expect(result.correctedValue).toBe(100)
    })

    it('解析小数字符串', () => {
      const result = validateQuantity('10.5', 'kg')
      expect(result.valid).toBe(true)
      expect(result.correctedValue).toBe(10.5)
    })

    it('解析带空格的字符串', () => {
      const result = validateQuantity(' 50 ', 'pcs')
      expect(result.valid).toBe(true)
      expect(result.correctedValue).toBe(50)
    })

    it('解析科学计数法', () => {
      const result = validateQuantity('1e3', 'pcs')
      expect(result.valid).toBe(true)
      expect(result.correctedValue).toBe(1000)
    })
  })
})

describe('formatQuantity', () => {
  describe('整数单位格式化', () => {
    it('整数单位返回整数字符串', () => {
      expect(formatQuantity(10, 'pcs')).toBe('10')
      expect(formatQuantity(100, '件')).toBe('100')
    })

    it('整数单位小数自动取整', () => {
      expect(formatQuantity(10.5, 'pcs')).toBe('11')
      expect(formatQuantity(10.4, '个')).toBe('10')
    })

    it('整数单位负数返回 0', () => {
      expect(formatQuantity(-5, 'pcs')).toBe('0')
    })

    it('整数单位零返回 0', () => {
      expect(formatQuantity(0, 'pcs')).toBe('0')
    })
  })

  describe('小数单位格式化', () => {
    it('小数单位保留两位小数', () => {
      expect(formatQuantity(10.5, 'kg')).toBe('10.50')
      expect(formatQuantity(10.25, '米')).toBe('10.25')
    })

    it('小数单位整数补零', () => {
      expect(formatQuantity(10, 'kg')).toBe('10.00')
    })

    it('小数单位超过两位小数修正', () => {
      expect(formatQuantity(10.567, 'kg')).toBe('10.57')
    })

    it('小数单位负数格式化（实现行为）', () => {
      // 实现中负数不修正为 0，而是格式化为负数
      expect(formatQuantity(-5, 'kg')).toBe('-5.00')
    })

    it('小数单位零返回 0.00', () => {
      expect(formatQuantity(0, 'kg')).toBe('0.00')
    })
  })

  describe('无效输入处理', () => {
    it('NaN 返回 0', () => {
      expect(formatQuantity(NaN, 'kg')).toBe('0')
    })

    it('非数字字符串返回 0', () => {
      expect(formatQuantity('abc', 'kg')).toBe('0')
    })

    it('空字符串返回 0', () => {
      expect(formatQuantity('', 'kg')).toBe('0')
    })
  })
})

describe('parseAndValidateQuantity', () => {
  describe('有效输入解析', () => {
    it('解析整数字符串', () => {
      expect(parseAndValidateQuantity('100', 'pcs')).toBe(100)
      expect(parseAndValidateQuantity('50', '件')).toBe(50)
    })

    it('解析小数字符串（整数单位取整）', () => {
      expect(parseAndValidateQuantity('10.5', 'pcs')).toBe(11)
      expect(parseAndValidateQuantity('10.4', '个')).toBe(10)
    })

    it('解析小数字符串（小数单位保留两位）', () => {
      expect(parseAndValidateQuantity('10.567', 'kg')).toBe(10.57)
      expect(parseAndValidateQuantity('5.678', '米')).toBe(5.68)
    })
  })

  describe('无效输入处理', () => {
    it('非数字字符串返回 0', () => {
      expect(parseAndValidateQuantity('abc', 'kg')).toBe(0)
      expect(parseAndValidateQuantity('', 'pcs')).toBe(0)
    })

    it('负数返回 0', () => {
      expect(parseAndValidateQuantity('-10', 'kg')).toBe(0)
      expect(parseAndValidateQuantity('-5', 'pcs')).toBe(0)
    })

    it('NaN 返回 0', () => {
      expect(parseAndValidateQuantity('NaN', 'kg')).toBe(0)
    })
  })

  describe('边界情况', () => {
    it('零值返回 0', () => {
      expect(parseAndValidateQuantity('0', 'pcs')).toBe(0)
      expect(parseAndValidateQuantity('0', 'kg')).toBe(0)
    })

    it('带空格的输入正常解析', () => {
      expect(parseAndValidateQuantity(' 100 ', 'pcs')).toBe(100)
    })

    it('科学计数法解析', () => {
      expect(parseAndValidateQuantity('1e3', 'pcs')).toBe(1000)
    })
  })
})

describe('业务场景验证', () => {
  describe('采购场景', () => {
    it('采购数量整数单位验证', () => {
      // 采购100个零件
      const result = validateQuantity(100, 'pcs')
      expect(result.valid).toBe(true)
    })

    it('采购数量小数修正', () => {
      // 用户输入100.5个，自动修正为101
      const result = validateQuantity(100.5, 'pcs')
      expect(result.valid).toBe(false)
      expect(result.correctedValue).toBe(101)
    })
  })

  describe('生产场景', () => {
    it('生产工单数量验证', () => {
      // 生产50台设备
      const result = validateQuantity(50, '台')
      expect(result.valid).toBe(true)
    })

    it('原材料用量小数单位', () => {
      // 使用10.5kg原材料
      const result = validateQuantity(10.5, 'kg')
      expect(result.valid).toBe(true)
    })
  })

  describe('出库场景', () => {
    it('出库数量验证', () => {
      // 出库100件
      const result = validateQuantity(100, '件')
      expect(result.valid).toBe(true)
    })

    it('出库负数拒绝', () => {
      // 负数出库不允许
      const result = validateQuantity(-10, '件')
      expect(result.valid).toBe(false)
      expect(result.correctedValue).toBe(0)
    })
  })

  describe('质检场景', () => {
    it('检验数量验证', () => {
      // 检验5个样品
      const result = validateQuantity(5, '个')
      expect(result.valid).toBe(true)
    })

    it('测量值小数单位', () => {
      // 测量值10.25mm
      const result = validateQuantity(10.25, 'mm')
      expect(result.valid).toBe(true)
    })
  })
})