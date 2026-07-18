import { describe, it, expect } from 'vitest'
import {
  LAYOUT_TEMPLATES,
  getTemplateByType,
  getTemplatesByCategory,
  getAllTemplateCategories,
  applyTemplate,
  DEFAULT_BREAKPOINTS,
  LAYOUT_STYLE_PRESETS,
} from './templates'

describe('layout/templates.ts', () => {
  describe('LAYOUT_TEMPLATES 常量', () => {
    it('是数组且非空', () => {
      expect(Array.isArray(LAYOUT_TEMPLATES)).toBe(true)
      expect(LAYOUT_TEMPLATES.length).toBeGreaterThan(0)
    })

    it('包含至少 27 个模板', () => {
      expect(LAYOUT_TEMPLATES.length).toBeGreaterThanOrEqual(27)
    })

    it('每个模板包含所有必需字段', () => {
      LAYOUT_TEMPLATES.forEach((t) => {
        expect(t.type).toBeTruthy()
        expect(t.name).toBeTruthy()
        expect(t.description).toBeTruthy()
        expect(t.icon).toBeTruthy()
        expect(t.category).toBeTruthy()
        expect(t.direction).toBeTruthy()
        expect(Array.isArray(t.areas)).toBe(true)
        expect(t.areas.length).toBeGreaterThan(0)
      })
    })

    it('所有模板 type 唯一', () => {
      const types = LAYOUT_TEMPLATES.map((t) => t.type)
      const unique = new Set(types)
      expect(unique.size).toBe(types.length)
    })

    it('每个模板的 areas 都有 id 和 name', () => {
      LAYOUT_TEMPLATES.forEach((t) => {
        t.areas.forEach((area) => {
          expect(area.id).toBeTruthy()
          expect(area.name).toBeTruthy()
        })
      })
    })

    it('每个模板的 areas id 唯一', () => {
      LAYOUT_TEMPLATES.forEach((t) => {
        const ids = t.areas.map((a) => a.id)
        const unique = new Set(ids)
        expect(unique.size).toBe(ids.length)
      })
    })
  })

  describe('基础布局模板（basic）', () => {
    it('包含 header-main-footer 模板', () => {
      const t = getTemplateByType('header-main-footer')
      expect(t).toBeDefined()
      expect(t!.category).toBe('basic')
      expect(t!.direction).toBe('column')
    })

    it('包含 sidebar-main 模板', () => {
      expect(getTemplateByType('sidebar-main')).toBeDefined()
    })

    it('包含 main-sidebar 模板', () => {
      expect(getTemplateByType('main-sidebar')).toBeDefined()
    })

    it('包含 holy-grail 模板', () => {
      expect(getTemplateByType('holy-grail')).toBeDefined()
    })

    it('基础分类至少有 7 个模板', () => {
      const basic = getTemplatesByCategory('basic')
      expect(basic.length).toBeGreaterThanOrEqual(7)
    })
  })

  describe('比例拆分模板（split）', () => {
    it('包含 split-1-2 模板', () => {
      expect(getTemplateByType('split-1-2')).toBeDefined()
    })

    it('包含 split-golden 模板', () => {
      expect(getTemplateByType('split-golden')).toBeDefined()
    })

    it('包含 split-equal-4 模板', () => {
      expect(getTemplateByType('split-equal-4')).toBeDefined()
    })

    it('split 分类至少有 7 个模板', () => {
      const split = getTemplatesByCategory('split')
      expect(split.length).toBeGreaterThanOrEqual(7)
    })
  })

  describe('网格布局模板（grid）', () => {
    it('包含 grid-2x2 模板', () => {
      expect(getTemplateByType('grid-2x2')).toBeDefined()
    })

    it('包含 card-grid 模板', () => {
      expect(getTemplateByType('card-grid')).toBeDefined()
    })

    it('grid 分类至少有 4 个模板', () => {
      const grid = getTemplatesByCategory('grid')
      expect(grid.length).toBeGreaterThanOrEqual(4)
    })
  })

  describe('标签页模板（tabs）', () => {
    it('包含 tabs-horizontal 模板', () => {
      expect(getTemplateByType('tabs-horizontal')).toBeDefined()
    })

    it('包含 tabs-vertical 模板', () => {
      expect(getTemplateByType('tabs-vertical')).toBeDefined()
    })

    it('tabs 分类有 2 个模板', () => {
      const tabs = getTemplatesByCategory('tabs')
      expect(tabs.length).toBeGreaterThanOrEqual(2)
    })
  })

  describe('自由布局模板（free）', () => {
    it('包含 absolute-free 模板', () => {
      expect(getTemplateByType('absolute-free')).toBeDefined()
    })

    it('free 分类至少有 1 个模板', () => {
      const free = getTemplatesByCategory('free')
      expect(free.length).toBeGreaterThanOrEqual(1)
    })
  })

  describe('报告模板（report）', () => {
    it('包含 report-standard 模板', () => {
      expect(getTemplateByType('report-standard')).toBeDefined()
    })

    it('包含 report-compact 模板', () => {
      expect(getTemplateByType('report-compact')).toBeDefined()
    })

    it('包含 report-detailed 模板', () => {
      expect(getTemplateByType('report-detailed')).toBeDefined()
    })

    it('report 分类至少有 3 个模板', () => {
      const report = getTemplatesByCategory('report')
      expect(report.length).toBeGreaterThanOrEqual(3)
    })
  })

  describe('仪表盘模板（dashboard）', () => {
    it('包含 dashboard 模板', () => {
      expect(getTemplateByType('dashboard')).toBeDefined()
    })

    it('dashboard 分类至少有 1 个模板', () => {
      const dashboard = getTemplatesByCategory('dashboard')
      expect(dashboard.length).toBeGreaterThanOrEqual(1)
    })
  })

  describe('getTemplateByType()', () => {
    it('按 type 查找返回模板', () => {
      const result = getTemplateByType('header-main-footer')
      expect(result).toBeDefined()
      expect(result!.type).toBe('header-main-footer')
    })

    it('不存在的 type 返回 undefined', () => {
      expect(getTemplateByType('nonexistent')).toBeUndefined()
    })

    it('空字符串返回 undefined', () => {
      expect(getTemplateByType('')).toBeUndefined()
    })
  })

  describe('getTemplatesByCategory()', () => {
    it('返回指定分类的模板', () => {
      const result = getTemplatesByCategory('basic')
      expect(result.length).toBeGreaterThan(0)
      result.forEach((t) => {
        expect(t.category).toBe('basic')
      })
    })

    it('不存在的分类返回空数组', () => {
      expect(getTemplatesByCategory('nonexistent')).toEqual([])
    })

    it('返回新数组引用（非原数组）', () => {
      const r1 = getTemplatesByCategory('basic')
      const r2 = getTemplatesByCategory('basic')
      expect(r1).not.toBe(r2)
      expect(r1).toEqual(r2)
    })
  })

  describe('getAllTemplateCategories()', () => {
    it('返回所有分类列表', () => {
      const result = getAllTemplateCategories()
      expect(result.length).toBe(7)
    })

    it('每个分类包含 key/name/icon', () => {
      const result = getAllTemplateCategories()
      result.forEach((c) => {
        expect(c.key).toBeTruthy()
        expect(c.name).toBeTruthy()
        expect(c.icon).toBeTruthy()
      })
    })

    it('包含所有 7 个分类 key', () => {
      const result = getAllTemplateCategories()
      const keys = result.map((c) => c.key)
      expect(keys).toContain('basic')
      expect(keys).toContain('split')
      expect(keys).toContain('grid')
      expect(keys).toContain('tabs')
      expect(keys).toContain('free')
      expect(keys).toContain('report')
      expect(keys).toContain('dashboard')
    })

    it('所有分类 key 唯一', () => {
      const result = getAllTemplateCategories()
      const keys = result.map((c) => c.key)
      const unique = new Set(keys)
      expect(unique.size).toBe(keys.length)
    })
  })

  describe('applyTemplate()', () => {
    it('返回指定模板的深拷贝', () => {
      const result = applyTemplate('header-main-footer')
      const original = getTemplateByType('header-main-footer')!
      expect(result).toEqual(original)
      expect(result).not.toBe(original)
    })

    it('返回的 areas 是新数组', () => {
      const result = applyTemplate('header-main-footer')
      const original = getTemplateByType('header-main-footer')!
      expect(result.areas).not.toBe(original.areas)
    })

    it('修改返回值不影响原模板', () => {
      const result = applyTemplate('header-main-footer')
      result.name = 'modified'
      const original = getTemplateByType('header-main-footer')!
      expect(original.name).not.toBe('modified')
    })

    it('未知模板 type 抛错', () => {
      expect(() => applyTemplate('nonexistent' as any)).toThrow(/未知布局模板/)
    })
  })

  describe('DEFAULT_BREAKPOINTS', () => {
    it('是数组', () => {
      expect(Array.isArray(DEFAULT_BREAKPOINTS)).toBe(true)
    })

    it('包含 3 个断点', () => {
      expect(DEFAULT_BREAKPOINTS).toHaveLength(3)
    })

    it('包含 mobile 断点', () => {
      const mobile = DEFAULT_BREAKPOINTS.find((b) => b.name === 'mobile')
      expect(mobile).toBeDefined()
      expect(mobile!.maxWidth).toBe(576)
      expect(mobile!.columns).toBe(1)
    })

    it('包含 tablet 断点', () => {
      const tablet = DEFAULT_BREAKPOINTS.find((b) => b.name === 'tablet')
      expect(tablet).toBeDefined()
      expect(tablet!.minWidth).toBe(577)
      expect(tablet!.maxWidth).toBe(1024)
      expect(tablet!.columns).toBe(2)
    })

    it('包含 desktop 断点', () => {
      const desktop = DEFAULT_BREAKPOINTS.find((b) => b.name === 'desktop')
      expect(desktop).toBeDefined()
      expect(desktop!.minWidth).toBe(1025)
      expect(desktop!.columns).toBe(4)
    })

    it('每个断点包含 name/maxWidth 或 minWidth/columns/gap/padding/fontSize', () => {
      DEFAULT_BREAKPOINTS.forEach((b) => {
        expect(b.name).toBeTruthy()
        expect(b.columns).toBeGreaterThan(0)
        expect(b.gap).toBeTruthy()
        expect(b.padding).toBeTruthy()
        expect(b.fontSize).toBeTruthy()
      })
    })
  })

  describe('LAYOUT_STYLE_PRESETS', () => {
    it('是数组且非空', () => {
      expect(Array.isArray(LAYOUT_STYLE_PRESETS)).toBe(true)
      expect(LAYOUT_STYLE_PRESETS.length).toBeGreaterThan(0)
    })

    it('包含至少 8 个预设', () => {
      expect(LAYOUT_STYLE_PRESETS.length).toBeGreaterThanOrEqual(8)
    })

    it('每个预设包含所有必需字段', () => {
      LAYOUT_STYLE_PRESETS.forEach((p) => {
        expect(p.id).toBeTruthy()
        expect(p.name).toBeTruthy()
        expect(p.description).toBeTruthy()
        expect(p.category).toBeTruthy()
        expect(p.preview).toBeTruthy()
        expect(p.style).toBeDefined()
      })
    })

    it('所有预设 id 唯一', () => {
      const ids = LAYOUT_STYLE_PRESETS.map((p) => p.id)
      const unique = new Set(ids)
      expect(unique.size).toBe(ids.length)
    })

    it('包含 default 预设', () => {
      const preset = LAYOUT_STYLE_PRESETS.find((p) => p.id === 'default')
      expect(preset).toBeDefined()
      expect(preset!.style.background).toBe('#ffffff')
    })

    it('包含 card 预设（带阴影）', () => {
      const preset = LAYOUT_STYLE_PRESETS.find((p) => p.id === 'card')
      expect(preset).toBeDefined()
      expect(preset!.style.boxShadow).toBeTruthy()
    })

    it('包含 accent 预设', () => {
      expect(LAYOUT_STYLE_PRESETS.find((p) => p.id === 'accent')).toBeDefined()
    })

    it('包含 warning 预设', () => {
      expect(LAYOUT_STYLE_PRESETS.find((p) => p.id === 'warning')).toBeDefined()
    })

    it('包含 success 预设', () => {
      expect(LAYOUT_STYLE_PRESETS.find((p) => p.id === 'success')).toBeDefined()
    })

    it('包含 danger 预设', () => {
      expect(LAYOUT_STYLE_PRESETS.find((p) => p.id === 'danger')).toBeDefined()
    })

    it('包含 minimal 预设', () => {
      expect(LAYOUT_STYLE_PRESETS.find((p) => p.id === 'minimal')).toBeDefined()
    })

    it('包含 highlight 预设', () => {
      expect(LAYOUT_STYLE_PRESETS.find((p) => p.id === 'highlight')).toBeDefined()
    })
  })
})
