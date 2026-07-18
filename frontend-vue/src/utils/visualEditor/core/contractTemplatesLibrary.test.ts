import { describe, it, expect } from 'vitest'
import {
  contractTemplateLibraries,
  getLibraries,
  getLibraryByCategory,
  getLibraryById,
  getTemplateById,
  getTemplatesByCategory,
  getAllTemplates,
  getOfficialTemplates,
  type ContractTemplateLibrary,
  type ContractTemplateItem,
} from './contractTemplatesLibrary'

describe('contractTemplatesLibrary.ts', () => {
  describe('数据结构完整性', () => {
    it('contractTemplateLibraries 是数组', () => {
      expect(Array.isArray(contractTemplateLibraries)).toBe(true)
      expect(contractTemplateLibraries.length).toBeGreaterThan(0)
    })

    it('每个库包含所有必需字段', () => {
      contractTemplateLibraries.forEach((lib) => {
        expect(lib.id).toBeTruthy()
        expect(lib.category).toBeTruthy()
        expect(lib.categoryName).toBeTruthy()
        expect(Array.isArray(lib.templates)).toBe(true)
        expect(lib.templates.length).toBeGreaterThan(0)
      })
    })

    it('所有库 id 唯一', () => {
      const ids = contractTemplateLibraries.map((l) => l.id)
      const unique = new Set(ids)
      expect(unique.size).toBe(ids.length)
    })

    it('所有库 category 唯一', () => {
      const cats = contractTemplateLibraries.map((l) => l.category)
      const unique = new Set(cats)
      expect(unique.size).toBe(cats.length)
    })

    it('所有模板 id 唯一（跨库）', () => {
      const allIds = contractTemplateLibraries.flatMap((l) => l.templates.map((t) => t.id))
      const unique = new Set(allIds)
      expect(unique.size).toBe(allIds.length)
    })

    it('每个模板包含所有必需字段', () => {
      contractTemplateLibraries.forEach((lib) => {
        lib.templates.forEach((t) => {
          expect(t.id).toBeTruthy()
          expect(t.type).toBeTruthy()
          expect(t.name).toBeTruthy()
          expect(t.description).toBeTruthy()
          expect(t.source).toBeTruthy()
          expect(t.version).toBeTruthy()
          expect(t.publishDate).toBeTruthy()
          expect(t.htmlContent).toBeTruthy()
          expect(t.fieldConfig).toBeTruthy()
          expect(typeof t.isOfficial).toBe('boolean')
        })
      })
    })

    it('fieldConfig 是合法 JSON 字符串', () => {
      contractTemplateLibraries.forEach((lib) => {
        lib.templates.forEach((t) => {
          expect(() => JSON.parse(t.fieldConfig)).not.toThrow()
        })
      })
    })

    it('htmlContent 包含模板变量占位符', () => {
      contractTemplateLibraries.forEach((lib) => {
        lib.templates.forEach((t) => {
          expect(t.htmlContent).toMatch(/\{\{.+\}\}/)
        })
      })
    })
  })

  describe('电力电网合同模板库（electric_power）', () => {
    const lib = contractTemplateLibraries.find((l) => l.category === 'electric_power')!

    it('存在', () => {
      expect(lib).toBeDefined()
    })

    it('id 为 lib-electric-power', () => {
      expect(lib.id).toBe('lib-electric-power')
    })

    it('categoryName 包含"电力"', () => {
      expect(lib.categoryName).toContain('电力')
    })

    it('包含至少 3 个模板', () => {
      expect(lib.templates.length).toBeGreaterThanOrEqual(3)
    })

    it('包含电力设备采购合同模板', () => {
      const ids = lib.templates.map((t) => t.id)
      expect(ids).toContain('template-power-equipment-purchase')
    })

    it('包含电网销售合同模板', () => {
      const ids = lib.templates.map((t) => t.id)
      expect(ids).toContain('template-power-grid-sale')
    })

    it('包含电力施工合同模板', () => {
      const ids = lib.templates.map((t) => t.id)
      expect(ids).toContain('template-power-construction')
    })
  })

  describe('智能化信息化合同模板库（it_smart）', () => {
    const lib = contractTemplateLibraries.find((l) => l.category === 'it_smart')!

    it('存在', () => {
      expect(lib).toBeDefined()
    })

    it('id 为 lib-it-smart', () => {
      expect(lib.id).toBe('lib-it-smart')
    })

    it('包含至少 4 个模板', () => {
      expect(lib.templates.length).toBeGreaterThanOrEqual(4)
    })

    it('包含智能化工程合同模板', () => {
      const ids = lib.templates.map((t) => t.id)
      expect(ids).toContain('template-smart-engineering')
    })

    it('包含系统集成合同模板', () => {
      const ids = lib.templates.map((t) => t.id)
      expect(ids).toContain('template-system-integration')
    })

    it('包含软件开发合同模板', () => {
      const ids = lib.templates.map((t) => t.id)
      expect(ids).toContain('template-software-development')
    })

    it('包含视频监控服务合同模板', () => {
      const ids = lib.templates.map((t) => t.id)
      expect(ids).toContain('template-video-monitoring-service')
    })
  })

  describe('工程建设合同模板库（engineering）', () => {
    const lib = contractTemplateLibraries.find((l) => l.category === 'engineering')!

    it('存在', () => {
      expect(lib).toBeDefined()
    })

    it('id 为 lib-engineering', () => {
      expect(lib.id).toBe('lib-engineering')
    })

    it('包含至少 1 个模板', () => {
      expect(lib.templates.length).toBeGreaterThanOrEqual(1)
    })

    it('包含工程咨询合同模板', () => {
      const ids = lib.templates.map((t) => t.id)
      expect(ids).toContain('template-engineering-consulting')
    })
  })

  describe('getLibraries()', () => {
    it('返回所有库', () => {
      const result = getLibraries()
      expect(result).toHaveLength(contractTemplateLibraries.length)
    })

    it('返回的是原数组引用', () => {
      expect(getLibraries()).toBe(contractTemplateLibraries)
    })
  })

  describe('getLibraryByCategory()', () => {
    it('按 category 查找返回库', () => {
      const result = getLibraryByCategory('electric_power')
      expect(result).toBeDefined()
      expect(result!.category).toBe('electric_power')
    })

    it('不存在的 category 返回 undefined', () => {
      expect(getLibraryByCategory('nonexistent')).toBeUndefined()
    })

    it('空字符串返回 undefined', () => {
      expect(getLibraryByCategory('')).toBeUndefined()
    })

    it('返回所有3个库分类', () => {
      expect(getLibraryByCategory('electric_power')).toBeDefined()
      expect(getLibraryByCategory('it_smart')).toBeDefined()
      expect(getLibraryByCategory('engineering')).toBeDefined()
    })
  })

  describe('getLibraryById()', () => {
    it('按 id 查找返回库', () => {
      const result = getLibraryById('lib-electric-power')
      expect(result).toBeDefined()
      expect(result!.id).toBe('lib-electric-power')
    })

    it('不存在的 id 返回 undefined', () => {
      expect(getLibraryById('nonexistent')).toBeUndefined()
    })
  })

  describe('getTemplateById()', () => {
    it('按 templateId 跨库查找返回模板', () => {
      const result = getTemplateById('template-power-equipment-purchase')
      expect(result).toBeDefined()
      expect(result!.id).toBe('template-power-equipment-purchase')
    })

    it('查找 it_smart 库中的模板', () => {
      const result = getTemplateById('template-software-development')
      expect(result).toBeDefined()
      expect(result!.id).toBe('template-software-development')
    })

    it('查找 engineering 库中的模板', () => {
      const result = getTemplateById('template-engineering-consulting')
      expect(result).toBeDefined()
      expect(result!.id).toBe('template-engineering-consulting')
    })

    it('不存在的模板 id 返回 undefined', () => {
      expect(getTemplateById('nonexistent-template')).toBeUndefined()
    })

    it('空字符串返回 undefined', () => {
      expect(getTemplateById('')).toBeUndefined()
    })
  })

  describe('getTemplatesByCategory()', () => {
    it('返回指定分类的所有模板', () => {
      const result = getTemplatesByCategory('electric_power')
      expect(result.length).toBeGreaterThan(0)
      result.forEach((t) => {
        expect(t).toBeDefined()
      })
    })

    it('不存在的分类返回空数组', () => {
      expect(getTemplatesByCategory('nonexistent')).toEqual([])
    })

    it('空字符串返回空数组', () => {
      expect(getTemplatesByCategory('')).toEqual([])
    })

    it('electric_power 分类至少有 3 个模板', () => {
      const result = getTemplatesByCategory('electric_power')
      expect(result.length).toBeGreaterThanOrEqual(3)
    })
  })

  describe('getAllTemplates()', () => {
    it('返回所有库的所有模板（扁平化）', () => {
      const result = getAllTemplates()
      const expectedCount = contractTemplateLibraries.reduce((sum, lib) => sum + lib.templates.length, 0)
      expect(result).toHaveLength(expectedCount)
    })

    it('返回的模板 id 唯一', () => {
      const result = getAllTemplates()
      const ids = result.map((t) => t.id)
      const unique = new Set(ids)
      expect(unique.size).toBe(ids.length)
    })

    it('包含所有 8 个已知模板 id', () => {
      const result = getAllTemplates()
      const ids = result.map((t) => t.id)
      const expectedIds = [
        'template-power-equipment-purchase',
        'template-power-grid-sale',
        'template-power-construction',
        'template-smart-engineering',
        'template-system-integration',
        'template-software-development',
        'template-video-monitoring-service',
        'template-engineering-consulting',
      ]
      expectedIds.forEach((id) => {
        expect(ids).toContain(id)
      })
    })
  })

  describe('getOfficialTemplates()', () => {
    it('返回 isOfficial=true 的模板', () => {
      const result = getOfficialTemplates()
      result.forEach((t) => {
        expect(t.isOfficial).toBe(true)
      })
    })

    it('结果是 getAllTemplates 的子集', () => {
      const all = getAllTemplates()
      const official = getOfficialTemplates()
      expect(official.length).toBeLessThanOrEqual(all.length)
    })

    it('非官方模板数量 + 官方模板数量 = 总模板数量', () => {
      const all = getAllTemplates()
      const official = getOfficialTemplates()
      const unofficial = all.filter((t) => !t.isOfficial)
      expect(official.length + unofficial.length).toBe(all.length)
    })
  })
})
