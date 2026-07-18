const INTEGER_UNITS = [
  // 常用计数单位
  '个', '件', '台', '套', '组', '对', '双',
  '张', '本', '册', '份', '批', '箱', '袋', '包', '桶', '卷', '盒',
  '辆', '艘', '架', '列', '台', '部', '栋', '幢', '座', '间', '户',
  ' pcs ', ' pcs', 'set', 'set ', 'unit', 'unit ', 'item', 'item ',
  'pc', 'pc ', 'pcs', 'pcs ']

export function isIntegerUnit(unit: string): boolean {
  const normalized = ' ' + unit.toLowerCase().trim() + ' '
  return INTEGER_UNITS.some(u => normalized.includes(u.toLowerCase()))
}

export function validateQuantity(value: number | string, unit: string): {
  valid: boolean
  message?: string
  correctedValue?: number
} {
  const numValue = typeof value === 'string' ? parseFloat(value) : value
  
  if (isNaN(numValue)) {
    return { valid: false, message: '请输入有效的数值'}
  }
  
  if (numValue < 0) {
    return { valid: false, message: '数量不能为负数', correctedValue: 0 }
  }
  
  if (isIntegerUnit(unit)) {
    if (!Number.isInteger(numValue)) {
      const corrected = Math.round(numValue)
      return {
        valid: false,
        message: `${unit}单位的数量必须为整数，已自动修正为${corrected}`,
        correctedValue: corrected < 0 ? 0 : corrected
      }
    }
    return { valid: true, correctedValue: numValue }
  }
  
  const rounded = Math.round(numValue * 100) / 100
  if (rounded !== numValue) {
    return {
      valid: false,
      message: `数值已四舍五入保留两位小数`,
      correctedValue: rounded
    }
  }
  
  return { valid: true, correctedValue: numValue }
}

export function formatQuantity(value: number | string, unit: string): string {
  const numValue = typeof value === 'string' ? parseFloat(value) : value
  
  if (isNaN(numValue)) {
    return '0'
  }
  
  if (isIntegerUnit(unit)) {
    return Math.max(0, Math.round(numValue)).toString()
  }
  
  return (Math.round(numValue * 100) / 100).toFixed(2)
}

export function parseAndValidateQuantity(input: string, unit: string): number {
  const numValue = parseFloat(input)
  
  if (isNaN(numValue)) {
    return 0
  }
  
  if (numValue < 0) {
    return 0
  }
  
  if (isIntegerUnit(unit)) {
    return Math.max(0, Math.round(numValue))
  }
  
  return Math.round(numValue * 100) / 100
}

export function roundAmount(value: number): number {
  return Math.round(value * 100) / 100
}

export function sumAmounts(items: Array<{ amount?: number; total_amount?: number }>, field: 'amount' | 'total_amount' = 'amount'): number {
  return roundAmount(items.reduce((s, x) => s + (x[field] ?? 0), 0))
}