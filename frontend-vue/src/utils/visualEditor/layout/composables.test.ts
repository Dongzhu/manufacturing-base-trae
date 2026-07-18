// @vitest-environment jsdom
import { describe, it, expect, vi, beforeEach } from 'vitest'
import {
  useLayoutEngine,
  useLayoutTemplates,
  useLayoutStylePresets,
  useResponsivePreview,
  useLayoutExport,
  useLayoutAnalysis,
} from './composables'
import type { LayoutConfigV2 } from './types'

describe('layout/composables.ts', () => {
  describe('useLayoutEngine()', () => {
    it('返回引擎和配置', () => {
      const { engine, config, isDirty } = useLayoutEngine()
      expect(engine.value).toBeDefined()
      expect(config.value).toBeDefined()
      expect(isDirty.value).toBe(false)
    })

    it('初始配置被正确应用', () => {
      const { config } = useLayoutEngine({ background: '#ff0000' })
      expect(config.value.background).toBe('#ff0000')
    })

    it('updateConfig 更新配置并标记 dirty', () => {
      const { config, isDirty, updateConfig } = useLayoutEngine()
      updateConfig({ background: '#00ff00' })
      expect(config.value.background).toBe('#00ff00')
      expect(isDirty.value).toBe(true)
    })

    it('applyTemplate 应用模板并标记 dirty', () => {
      const { config, isDirty, applyTemplate } = useLayoutEngine()
      applyTemplate('header-main-footer')
      expect(config.value.areas.length).toBeGreaterThan(0)
      expect(isDirty.value).toBe(true)
    })

    it('addArea 添加新区域', () => {
      const { config, addArea } = useLayoutEngine()
      const initialCount = config.value.areas.length
      addArea({
        id: 'test-area',
        name: '测试区域',
        flex: '1',
      } as any)
      expect(config.value.areas.length).toBe(initialCount + 1)
    })

    it('removeArea 移除指定区域', () => {
      const { config, addArea, removeArea } = useLayoutEngine()
      addArea({ id: 'to-remove', name: '待删除', flex: '1' } as any)
      const countAfterAdd = config.value.areas.length
      removeArea('to-remove')
      expect(config.value.areas.length).toBe(countAfterAdd - 1)
    })

    it('updateArea 更新指定区域', () => {
      const { config, addArea, updateArea } = useLayoutEngine()
      addArea({ id: 'update-target', name: '原名称', flex: '1' } as any)
      updateArea('update-target', { name: '新名称' })
      const area = config.value.areas.find((a) => a.id === 'update-target')
      expect(area?.name).toBe('新名称')
    })

    it('moveArea up 向上移动区域', () => {
      const { config, addArea, moveArea } = useLayoutEngine()
      addArea({ id: 'area-1', name: '区域1', flex: '1' } as any)
      addArea({ id: 'area-2', name: '区域2', flex: '1' } as any)
      const idx2 = config.value.areas.findIndex((a) => a.id === 'area-2')
      moveArea('area-2', 'up')
      const newIdx2 = config.value.areas.findIndex((a) => a.id === 'area-2')
      expect(newIdx2).toBeLessThan(idx2)
    })

    it('moveArea down 向下移动区域', () => {
      const { config, addArea, moveArea } = useLayoutEngine()
      addArea({ id: 'area-a', name: '区域A', flex: '1' } as any)
      addArea({ id: 'area-b', name: '区域B', flex: '1' } as any)
      const idxA = config.value.areas.findIndex((a) => a.id === 'area-a')
      moveArea('area-a', 'down')
      const newIdxA = config.value.areas.findIndex((a) => a.id === 'area-a')
      expect(newIdxA).toBeGreaterThan(idxA)
    })

    it('moveArea 对不存在的 id 不操作', () => {
      const { config, moveArea } = useLayoutEngine()
      const before = config.value.areas.length
      moveArea('nonexistent', 'up')
      expect(config.value.areas.length).toBe(before)
    })

    it('exportLayout 返回导出数据', () => {
      const { exportLayout } = useLayoutEngine()
      const result = exportLayout()
      expect(result).toBeDefined()
      expect(result.version).toBeDefined()
      expect(result.config).toBeDefined()
    })

    it('importLayout 导入数据并标记 dirty', () => {
      const { isDirty, importLayout, exportLayout } = useLayoutEngine()
      const data = exportLayout()
      importLayout(data)
      expect(isDirty.value).toBe(true)
    })

    it('reset 重置引擎和 dirty 状态', () => {
      const { isDirty, updateConfig, reset } = useLayoutEngine()
      updateConfig({ background: '#000' })
      expect(isDirty.value).toBe(true)
      reset()
      expect(isDirty.value).toBe(false)
    })

    it('canUndo/canRedo 初始为 false', () => {
      const { canUndo, canRedo } = useLayoutEngine()
      expect(canUndo.value).toBe(false)
      expect(canRedo.value).toBe(false)
    })

    it('undo 后 canUndo 变为 false', () => {
      const { updateConfig, undo, canUndo } = useLayoutEngine()
      updateConfig({ background: '#fff' })
      undo()
      expect(canUndo.value).toBe(false)
    })

    it('containerStyle 返回字符串', () => {
      const { containerStyle } = useLayoutEngine()
      expect(typeof containerStyle.value).toBe('string')
    })

    it('responsiveCSS 返回字符串', () => {
      const { responsiveCSS } = useLayoutEngine()
      expect(typeof responsiveCSS.value).toBe('string')
    })
  })

  describe('useLayoutTemplates()', () => {
    it('返回 categories 计算属性', () => {
      const { categories } = useLayoutTemplates()
      expect(categories.value).toBeDefined()
      expect(categories.value.length).toBeGreaterThan(0)
    })

    it('getTemplates 无参数返回 basic 分类模板', () => {
      const { getTemplates } = useLayoutTemplates()
      const result = getTemplates()
      expect(result.length).toBeGreaterThan(0)
    })

    it('getTemplates 指定分类返回对应模板', () => {
      const { getTemplates } = useLayoutTemplates()
      const result = getTemplates('grid')
      expect(result.length).toBeGreaterThan(0)
      result.forEach((t) => {
        expect(t.category).toBe('grid')
      })
    })

    it('getTemplate 按 type 返回模板', () => {
      const { getTemplate } = useLayoutTemplates()
      const result = getTemplate('header-main-footer')
      expect(result).toBeDefined()
      expect(result!.type).toBe('header-main-footer')
    })

    it('getTemplate 不存在的 type 返回 undefined', () => {
      const { getTemplate } = useLayoutTemplates()
      expect(getTemplate('nonexistent')).toBeUndefined()
    })
  })

  describe('useLayoutStylePresets()', () => {
    it('返回 presets', () => {
      const { presets } = useLayoutStylePresets()
      expect(presets.value.length).toBeGreaterThan(0)
    })

    it('containerPresets 过滤 container 分类', () => {
      const { containerPresets } = useLayoutStylePresets()
      containerPresets.value.forEach((p) => {
        expect(p.category).toBe('container')
      })
    })

    it('contentPresets 过滤 content 分类', () => {
      const { contentPresets } = useLayoutStylePresets()
      contentPresets.value.forEach((p) => {
        expect(p.category).toBe('content')
      })
    })

    it('getPresetById 返回指定预设', () => {
      const { getPresetById } = useLayoutStylePresets()
      const result = getPresetById('default')
      expect(result).toBeDefined()
      expect(result!.id).toBe('default')
    })

    it('getPresetById 不存在的 id 返回 undefined', () => {
      const { getPresetById } = useLayoutStylePresets()
      expect(getPresetById('nonexistent')).toBeUndefined()
    })

    it('applyPresetToArea 应用预设样式到区域', () => {
      const { applyPresetToArea } = useLayoutStylePresets()
      const area = {
        id: 'test',
        name: '测试',
        background: '#000',
        border: 'none',
        borderRadius: '0',
        padding: '0',
        margin: '0',
      } as any
      const result = applyPresetToArea(area, 'default')
      expect(result.background).toBe('#ffffff')
    })

    it('applyPresetToArea 不存在的预设返回原区域', () => {
      const { applyPresetToArea } = useLayoutStylePresets()
      const area = { id: 'test', name: '测试', background: '#000' } as any
      const result = applyPresetToArea(area, 'nonexistent')
      expect(result).toBe(area)
    })
  })

  describe('useResponsivePreview()', () => {
    it('返回断点列表', () => {
      const { breakpoints } = useResponsivePreview()
      expect(breakpoints.length).toBe(4)
    })

    it('默认断点为 desktop', () => {
      const { currentBreakpoint } = useResponsivePreview()
      expect(currentBreakpoint.value.name).toBe('desktop')
    })

    it('setBreakpoint 切换断点', () => {
      const { setBreakpoint, currentBreakpoint } = useResponsivePreview()
      setBreakpoint('mobile')
      expect(currentBreakpoint.value.name).toBe('mobile')
    })

    it('setBreakpoint 不存在的名称不切换', () => {
      const { setBreakpoint, currentBreakpoint } = useResponsivePreview()
      const original = currentBreakpoint.value.name
      setBreakpoint('nonexistent')
      expect(currentBreakpoint.value.name).toBe(original)
    })

    it('togglePreview 切换预览模式', () => {
      const { isPreviewMode, togglePreview } = useResponsivePreview()
      expect(isPreviewMode.value).toBe(false)
      togglePreview()
      expect(isPreviewMode.value).toBe(true)
      togglePreview()
      expect(isPreviewMode.value).toBe(false)
    })

    it('包含 mobile/tablet/desktop/wide 四个断点', () => {
      const { breakpoints } = useResponsivePreview()
      const names = breakpoints.map((b) => b.name)
      expect(names).toContain('mobile')
      expect(names).toContain('tablet')
      expect(names).toContain('desktop')
      expect(names).toContain('wide')
    })
  })

  describe('useLayoutExport()', () => {
    it('exportToJSON 返回 JSON 字符串', () => {
      const { exportToJSON } = useLayoutExport()
      const config = { areas: [], background: '#fff' } as any as LayoutConfigV2
      const result = exportToJSON(config)
      expect(typeof result).toBe('string')
      const parsed = JSON.parse(result)
      expect(parsed.version).toBe('2.0')
      expect(parsed.config).toBeDefined()
      expect(parsed.exportedAt).toBeDefined()
    })

    it('exportToHTML 返回 HTML 字符串', () => {
      const { exportToHTML } = useLayoutExport()
      const config = { areas: [], background: '#fff' } as any as LayoutConfigV2
      const result = exportToHTML(config)
      expect(typeof result).toBe('string')
    })

    it('exportToHTML 支持 context 参数', () => {
      const { exportToHTML } = useLayoutExport()
      const config = { areas: [], background: '#fff' } as any as LayoutConfigV2
      const result = exportToHTML(config, { title: '测试报告' })
      expect(typeof result).toBe('string')
    })

    it('importFromJSON 解析 JSON 返回配置', () => {
      const { exportToJSON, importFromJSON } = useLayoutExport()
      const config = { areas: [], background: '#fff' } as any as LayoutConfigV2
      const json = exportToJSON(config)
      const result = importFromJSON(json)
      expect(result).toBeDefined()
      expect(result.areas).toEqual([])
    })

    it('importFromJSON 不支持的版本抛错', () => {
      const { importFromJSON } = useLayoutExport()
      const badJson = JSON.stringify({ version: '1.0', config: {} })
      expect(() => importFromJSON(badJson)).toThrow(/不支持的版本/)
    })

    it('importFromJSON 无效 JSON 抛错', () => {
      const { importFromJSON } = useLayoutExport()
      expect(() => importFromJSON('not json')).toThrow()
    })

    it('downloadFile 创建 Blob 和链接', () => {
      const { downloadFile } = useLayoutExport()
      const createObjectURLSpy = vi.spyOn(URL, 'createObjectURL').mockReturnValue('blob:test')
      const revokeObjectURLSpy = vi.spyOn(URL, 'revokeObjectURL').mockImplementation(() => {})
      const clickSpy = vi.fn()
      const appendChildSpy = vi.spyOn(document.body, 'appendChild').mockImplementation((node) => {
        ;(node as any).click = clickSpy
        return node
      })
      const removeChildSpy = vi.spyOn(document.body, 'removeChild').mockImplementation(() => null as any)

      downloadFile('content', 'test.txt', 'text/plain')

      expect(createObjectURLSpy).toHaveBeenCalled()
      expect(clickSpy).toHaveBeenCalled()
      expect(revokeObjectURLSpy).toHaveBeenCalled()

      createObjectURLSpy.mockRestore()
      revokeObjectURLSpy.mockRestore()
      appendChildSpy.mockRestore()
      removeChildSpy.mockRestore()
    })
  })

  describe('useLayoutAnalysis()', () => {
    it('返回初始分析结果', () => {
      const { engine } = useLayoutEngine()
      const { analysis } = useLayoutAnalysis(engine)
      expect(analysis.value).toBeDefined()
      expect(analysis.value.totalNodes).toBe(0)
      expect(analysis.value.issues).toEqual([])
      expect(analysis.value.suggestions).toEqual([])
    })

    it('hasIssues 初始为 false', () => {
      const { engine } = useLayoutEngine()
      const { hasIssues } = useLayoutAnalysis(engine)
      expect(hasIssues.value).toBe(false)
    })

    it('hasWarnings 初始为 false', () => {
      const { engine } = useLayoutEngine()
      const { hasWarnings } = useLayoutAnalysis(engine)
      expect(hasWarnings.value).toBe(false)
    })

    it('suggestionCount 初始为 0', () => {
      const { engine } = useLayoutEngine()
      const { suggestionCount } = useLayoutAnalysis(engine)
      expect(suggestionCount.value).toBe(0)
    })

    it('runAnalysis 执行分析并更新结果', () => {
      const { engine } = useLayoutEngine()
      const { runAnalysis, analysis } = useLayoutAnalysis(engine)
      runAnalysis()
      expect(analysis.value).toBeDefined()
      expect(typeof analysis.value.totalNodes).toBe('number')
    })

    it('fixIssue 对不存在的 issue 返回 false', () => {
      const { engine } = useLayoutEngine()
      const { fixIssue } = useLayoutAnalysis(engine)
      const result = fixIssue('nonexistent')
      expect(result).toBe(false)
    })
  })
})
