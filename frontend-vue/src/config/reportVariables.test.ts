import { describe, it, expect } from 'vitest'
import { REPORT_TEMPLATE_VARIABLES, insertTemplateVariable } from './reportVariables'

describe('config/reportVariables.ts', () => {
  describe('REPORT_TEMPLATE_VARIABLES', () => {
    it('是对象', () => {
      expect(typeof REPORT_TEMPLATE_VARIABLES).toBe('object')
      expect(REPORT_TEMPLATE_VARIABLES).not.toBeNull()
    })

    it('包含 quality_report 变量组', () => {
      expect(REPORT_TEMPLATE_VARIABLES.quality_report).toBeDefined()
      expect(Array.isArray(REPORT_TEMPLATE_VARIABLES.quality_report)).toBe(true)
      expect(REPORT_TEMPLATE_VARIABLES.quality_report.length).toBeGreaterThan(0)
    })

    it('包含 purchase_order 变量组', () => {
      expect(REPORT_TEMPLATE_VARIABLES.purchase_order).toBeDefined()
      expect(REPORT_TEMPLATE_VARIABLES.purchase_order.length).toBeGreaterThan(0)
    })

    it('包含 shipment 变量组', () => {
      expect(REPORT_TEMPLATE_VARIABLES.shipment).toBeDefined()
      expect(REPORT_TEMPLATE_VARIABLES.shipment.length).toBeGreaterThan(0)
    })

    it('包含 acceptance_report 变量组', () => {
      expect(REPORT_TEMPLATE_VARIABLES.acceptance_report).toBeDefined()
      expect(REPORT_TEMPLATE_VARIABLES.acceptance_report.length).toBeGreaterThan(0)
    })

    it('每个变量包含 name 和 desc', () => {
      Object.values(REPORT_TEMPLATE_VARIABLES).forEach((vars) => {
        vars.forEach((v) => {
          expect(v.name).toBeTruthy()
          expect(v.desc).toBeTruthy()
        })
      })
    })

    it('quality_report 包含 InspectionNo 变量', () => {
      const names = REPORT_TEMPLATE_VARIABLES.quality_report.map((v) => v.name)
      expect(names).toContain('InspectionNo')
    })

    it('quality_report 包含 SealsHTML 变量', () => {
      const names = REPORT_TEMPLATE_VARIABLES.quality_report.map((v) => v.name)
      expect(names).toContain('SealsHTML')
    })

    it('purchase_order 包含 Items 变量', () => {
      const names = REPORT_TEMPLATE_VARIABLES.purchase_order.map((v) => v.name)
      expect(names).toContain('Items')
    })

    it('所有变量组都包含 GeneratedAt', () => {
      Object.values(REPORT_TEMPLATE_VARIABLES).forEach((vars) => {
        const names = vars.map((v) => v.name)
        expect(names).toContain('GeneratedAt')
      })
    })
  })

  describe('insertTemplateVariable()', () => {
    it('空字符串时返回单个变量 token', () => {
      const result = insertTemplateVariable('', 'FieldName')
      expect(result).toBe('{{.FieldName}}')
    })

    it('非空字符串时追加变量 token', () => {
      const result = insertTemplateVariable('existing ', 'FieldName')
      expect(result).toBe('existing {{.FieldName}}')
    })

    it('多字节变量名正确处理', () => {
      const result = insertTemplateVariable('', '中文字段')
      expect(result).toBe('{{.中文字段}}')
    })

    it('连续追加多个变量', () => {
      let current = ''
      current = insertTemplateVariable(current, 'Var1')
      current = insertTemplateVariable(current, 'Var2')
      current = insertTemplateVariable(current, 'Var3')
      expect(current).toBe('{{.Var1}}{{.Var2}}{{.Var3}}')
    })
  })
})
