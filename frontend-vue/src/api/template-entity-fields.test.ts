import { describe, it, expect } from 'vitest'
import {
  getEntityFields,
  getEntityDefinition,
  getAllEntityTypes,
  getEntityTypesByCategory,
  toSelectOptions,
  groupFieldsByCategory,
} from './template-entity-fields'

describe('api/template-entity-fields', () => {
  describe('getEntityFields', () => {
    it('精确匹配返回实体业务字段 + 通用系统字段', () => {
      const fields = getEntityFields('quality.iqc')
      // 通用系统字段 3 个 + IQC 业务字段
      expect(fields.length).toBeGreaterThan(3)
      // 系统字段在前
      expect(fields.find((f) => f.key === 'ID')).toBeDefined()
      expect(fields.find((f) => f.key === 'CreatedAt')).toBeDefined()
      expect(fields.find((f) => f.key === 'UpdatedAt')).toBeDefined()
      // 业务字段
      expect(fields.find((f) => f.key === 'InspectionNo')).toBeDefined()
    })

    it('前缀匹配未精确命中时回退到同类实体', () => {
      const fields = getEntityFields('quality.unknown')
      // 应回退到 quality.* 中的某个实体
      expect(fields.find((f) => f.key === 'ID')).toBeDefined()
      expect(fields.length).toBeGreaterThan(3)
    })

    it('完全未知类型只返回通用系统字段', () => {
      const fields = getEntityFields('totally.unknown.xxx')
      expect(fields).toHaveLength(3)
      expect(fields.every((f) => f.group === '系统')).toBe(true)
    })
  })

  describe('getEntityDefinition', () => {
    it('精确匹配返回 EntityDefinition', () => {
      const def = getEntityDefinition('quality.iqc')
      expect(def).not.toBeNull()
      expect(def?.type).toBe('quality.iqc')
      expect(def?.label).toBe('IQC 来料检验')
      expect(def?.category).toBe('quality')
      expect(Array.isArray(def?.fields)).toBe(true)
      expect(def?.fields.length).toBeGreaterThan(0)
    })

    it('未匹配返回 null', () => {
      expect(getEntityDefinition('unknown.type')).toBeNull()
    })
  })

  describe('getAllEntityTypes', () => {
    it('返回所有实体定义数组', () => {
      const all = getAllEntityTypes()
      expect(Array.isArray(all)).toBe(true)
      // 至少包含 12+ 实体
      expect(all.length).toBeGreaterThanOrEqual(12)
      // 包含各分类
      const categories = new Set(all.map((e) => e.category))
      expect(categories.has('quality')).toBe(true)
      expect(categories.has('contract')).toBe(true)
      expect(categories.has('invoice')).toBe(true)
    })

    it('返回新数组实例（不影响内部数据）', () => {
      const a = getAllEntityTypes()
      const b = getAllEntityTypes()
      expect(a).not.toBe(b) // 不同引用
      expect(a).toEqual(b) // 内容相同
    })
  })

  describe('getEntityTypesByCategory', () => {
    it('按 category 过滤返回对应实体', () => {
      const qualityEntities = getEntityTypesByCategory('quality')
      expect(qualityEntities.length).toBeGreaterThan(0)
      expect(qualityEntities.every((e) => e.category === 'quality')).toBe(true)
    })

    it('contract 分类下有多个子实体', () => {
      const contractEntities = getEntityTypesByCategory('contract')
      expect(contractEntities.length).toBeGreaterThanOrEqual(2)
      expect(contractEntities.every((e) => e.category === 'contract')).toBe(true)
    })

    it('未知 category 返回空数组', () => {
      const result = getEntityTypesByCategory('nonexistent' as never)
      expect(result).toEqual([])
    })
  })

  describe('toSelectOptions', () => {
    it('字段定义转为 { label, value } 数组', () => {
      const fields = getEntityFields('quality.iqc')
      const options = toSelectOptions(fields)
      expect(Array.isArray(options)).toBe(true)
      expect(options.length).toBe(fields.length)
      const first = options[0]
      expect(first).toHaveProperty('label')
      expect(first).toHaveProperty('value')
    })

    it('label 包含 {{.key}} 模板占位符', () => {
      const fields = getEntityFields('quality.iqc')
      const options = toSelectOptions(fields)
      const first = options[0]
      expect(first.label).toContain('{{.' + fields[0].key + '}}')
      expect(first.value).toBe(fields[0].key)
    })
  })

  describe('groupFieldsByCategory', () => {
    it('按 group 字段分组', () => {
      const fields = getEntityFields('quality.iqc')
      const groups = groupFieldsByCategory(fields)
      expect(Object.keys(groups)).toContain('系统')
      expect(Object.keys(groups)).toContain('基本信息')
      // 系统分组下的字段都是系统字段
      expect(groups['系统'].every((f) => f.group === '系统')).toBe(true)
    })

    it('无 group 字段归入 "其他" 分组', () => {
      const fields = [{ key: 'K', label: 'L', type: 'string' as const }]
      const groups = groupFieldsByCategory(fields)
      expect(groups['其他']).toHaveLength(1)
      expect(groups['其他'][0].key).toBe('K')
    })

    it('空数组返回空对象', () => {
      const groups = groupFieldsByCategory([])
      expect(groups).toEqual({})
    })
  })
})
