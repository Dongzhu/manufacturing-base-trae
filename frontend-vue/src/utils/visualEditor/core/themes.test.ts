/**
 * themes.test.ts
 *
 * 测试主题系统：themes 数组、getTheme、themeToCssVars、themeToInlineCss。
 */
import { describe, it, expect } from 'vitest'
import { themes, DEFAULT_THEME_ID, getTheme, themeToCssVars, themeToInlineCss } from './themes'
import type { Theme } from './themes'

describe('themes.ts', () => {
  describe('themes 常量', () => {
    it('是数组', () => {
      expect(Array.isArray(themes)).toBe(true)
    })

    it('包含 8 个预设主题', () => {
      expect(themes).toHaveLength(8)
    })

    it('每个主题都有 id/name/description/category', () => {
      for (const t of themes) {
        expect(typeof t.id).toBe('string')
        expect(t.id.length).toBeGreaterThan(0)
        expect(typeof t.name).toBe('string')
        expect(t.name.length).toBeGreaterThan(0)
        expect(typeof t.description).toBe('string')
        expect(['report', 'web', 'spreadsheet', 'modern']).toContain(t.category)
      }
    })

    it('每个主题的 colors 包含所有必需字段', () => {
      const requiredColors = [
        'primary', 'secondary', 'accent', 'success', 'warning', 'danger',
        'text', 'textSecondary', 'background', 'surface', 'border',
      ]
      for (const t of themes) {
        for (const key of requiredColors) {
          expect(t.colors).toHaveProperty(key)
          expect(typeof t.colors[key as keyof typeof t.colors]).toBe('string')
        }
      }
    })

    it('每个主题的 fonts 包含 heading/body/mono', () => {
      for (const t of themes) {
        expect(typeof t.fonts.heading).toBe('string')
        expect(typeof t.fonts.body).toBe('string')
        expect(typeof t.fonts.mono).toBe('string')
      }
    })

    it('每个主题的 spacing 包含 small/normal/large/xlarge', () => {
      for (const t of themes) {
        expect(typeof t.spacing.small).toBe('string')
        expect(typeof t.spacing.normal).toBe('string')
        expect(typeof t.spacing.large).toBe('string')
        expect(typeof t.spacing.xlarge).toBe('string')
      }
    })

    it('每个主题的 radius 包含 small/normal/large', () => {
      for (const t of themes) {
        expect(typeof t.radius.small).toBe('string')
        expect(typeof t.radius.normal).toBe('string')
        expect(typeof t.radius.large).toBe('string')
      }
    })

    it('每个主题的 shadow 包含 small/normal/large', () => {
      for (const t of themes) {
        expect(typeof t.shadow.small).toBe('string')
        expect(typeof t.shadow.normal).toBe('string')
        expect(typeof t.shadow.large).toBe('string')
      }
    })

    it('id 在所有主题中唯一', () => {
      const ids = themes.map((t) => t.id)
      const unique = new Set(ids)
      expect(unique.size).toBe(ids.length)
    })

    it('包含 classic-blue 主题', () => {
      const t = themes.find((x) => x.id === 'classic-blue')
      expect(t).toBeDefined()
      expect(t!.name).toBe('经典蓝')
      expect(t!.category).toBe('report')
    })

    it('包含 dark-pro 主题', () => {
      const t = themes.find((x) => x.id === 'dark-pro')
      expect(t).toBeDefined()
      expect(t!.name).toBe('深色专业')
      expect(t!.category).toBe('modern')
    })

    it('包含 nature-green 主题', () => {
      const t = themes.find((x) => x.id === 'nature-green')
      expect(t).toBeDefined()
      expect(t!.name).toBe('自然绿')
    })

    it('包含 warm-orange 主题', () => {
      const t = themes.find((x) => x.id === 'warm-orange')
      expect(t).toBeDefined()
      expect(t!.name).toBe('活力橙')
      expect(t!.category).toBe('web')
    })

    it('包含 royal-purple 主题', () => {
      const t = themes.find((x) => x.id === 'royal-purple')
      expect(t).toBeDefined()
      expect(t!.name).toBe('紫金奢华')
    })

    it('包含 web3-glass 主题', () => {
      const t = themes.find((x) => x.id === 'web3-glass')
      expect(t).toBeDefined()
      expect(t!.name).toBe('Web3 玻璃态')
      expect(t!.category).toBe('web')
    })

    it('包含 ai-aurora 主题', () => {
      const t = themes.find((x) => x.id === 'ai-aurora')
      expect(t).toBeDefined()
      expect(t!.name).toBe('AI 极光')
      expect(t!.category).toBe('modern')
    })

    it('包含 spreadsheet-elegant 主题', () => {
      const t = themes.find((x) => x.id === 'spreadsheet-elegant')
      expect(t).toBeDefined()
      expect(t!.name).toBe('电子表格优雅')
      expect(t!.category).toBe('spreadsheet')
    })
  })

  describe('DEFAULT_THEME_ID', () => {
    it('值为 classic-blue', () => {
      expect(DEFAULT_THEME_ID).toBe('classic-blue')
    })
  })

  describe('getTheme()', () => {
    it('返回指定 id 的主题', () => {
      const t = getTheme('classic-blue')
      expect(t.id).toBe('classic-blue')
      expect(t.name).toBe('经典蓝')
    })

    it('未知 id 返回第一个主题（默认）', () => {
      const t = getTheme('non-existent')
      expect(t.id).toBe(themes[0].id)
    })

    it('空字符串返回第一个主题', () => {
      const t = getTheme('')
      expect(t.id).toBe(themes[0].id)
    })

    it('返回 dark-pro 主题', () => {
      const t = getTheme('dark-pro')
      expect(t.id).toBe('dark-pro')
      expect(t.name).toBe('深色专业')
    })

    it('返回的主题对象与 themes 数组中的对象一致', () => {
      const t = getTheme('nature-green')
      const fromArray = themes.find((x) => x.id === 'nature-green')
      expect(t).toBe(fromArray)
    })
  })

  describe('themeToCssVars()', () => {
    it('默认 scope 为 :root', () => {
      const css = themeToCssVars(themes[0])
      expect(css).toContain(':root{')
    })

    it('自定义 scope', () => {
      const css = themeToCssVars(themes[0], '.ve-theme-classic-blue')
      expect(css).toContain('.ve-theme-classic-blue{')
    })

    it('包含所有颜色变量', () => {
      const css = themeToCssVars(themes[0])
      expect(css).toContain('--ve-primary:')
      expect(css).toContain('--ve-secondary:')
      expect(css).toContain('--ve-accent:')
      expect(css).toContain('--ve-success:')
      expect(css).toContain('--ve-warning:')
      expect(css).toContain('--ve-danger:')
      expect(css).toContain('--ve-text:')
      expect(css).toContain('--ve-text-secondary:')
      expect(css).toContain('--ve-background:')
      expect(css).toContain('--ve-surface:')
      expect(css).toContain('--ve-border:')
    })

    it('包含字体变量', () => {
      const css = themeToCssVars(themes[0])
      expect(css).toContain('--ve-font-heading:')
      expect(css).toContain('--ve-font-body:')
      expect(css).toContain('--ve-font-mono:')
    })

    it('包含间距变量', () => {
      const css = themeToCssVars(themes[0])
      expect(css).toContain('--ve-space-s:')
      expect(css).toContain('--ve-space:')
      expect(css).toContain('--ve-space-l:')
      expect(css).toContain('--ve-space-xl:')
    })

    it('包含圆角变量', () => {
      const css = themeToCssVars(themes[0])
      expect(css).toContain('--ve-radius-s:')
      expect(css).toContain('--ve-radius:')
      expect(css).toContain('--ve-radius-l:')
    })

    it('包含阴影变量', () => {
      const css = themeToCssVars(themes[0])
      expect(css).toContain('--ve-shadow-s:')
      expect(css).toContain('--ve-shadow:')
      expect(css).toContain('--ve-shadow-l:')
    })

    it('使用主题的实际颜色值', () => {
      const theme = getTheme('classic-blue')
      const css = themeToCssVars(theme)
      expect(css).toContain(theme.colors.primary)
      expect(css).toContain(theme.colors.secondary)
      expect(css).toContain(theme.colors.background)
    })

    it('以 } 结尾', () => {
      const css = themeToCssVars(themes[0])
      expect(css.trim().endsWith('}')).toBe(true)
    })

    it('不同主题产生不同 CSS 变量值', () => {
      const css1 = themeToCssVars(getTheme('classic-blue'))
      const css2 = themeToCssVars(getTheme('dark-pro'))
      expect(css1).not.toBe(css2)
    })
  })

  describe('themeToInlineCss()', () => {
    it('包含 body 样式', () => {
      const css = themeToInlineCss(themes[0])
      expect(css).toContain('body{')
      expect(css).toContain('font-family:')
      expect(css).toContain('color:')
      expect(css).toContain('background:')
    })

    it('包含标题样式 h1-h6', () => {
      const css = themeToInlineCss(themes[0])
      expect(css).toContain('h1,h2,h3,h4,h5,h6')
      expect(css).toContain('h1{')
      expect(css).toContain('h2{')
      expect(css).toContain('h3{')
    })

    it('包含表格样式', () => {
      const css = themeToInlineCss(themes[0])
      expect(css).toContain('table{')
      expect(css).toContain('th,td{')
      expect(css).toContain('th{')
    })

    it('包含报告头/尾样式', () => {
      const css = themeToInlineCss(themes[0])
      expect(css).toContain('.ve-report-header{')
      expect(css).toContain('.ve-report-footer{')
    })

    it('包含指标卡样式', () => {
      const css = themeToInlineCss(themes[0])
      expect(css).toContain('.ve-metrics-card{')
    })

    it('包含徽章样式', () => {
      const css = themeToInlineCss(themes[0])
      expect(css).toContain('.ve-badge{')
    })

    it('包含提示框样式', () => {
      const css = themeToInlineCss(themes[0])
      expect(css).toContain('.ve-callout{')
    })

    it('包含分割线样式', () => {
      const css = themeToInlineCss(themes[0])
      expect(css).toContain('.ve-divider{')
    })

    it('包含目录样式', () => {
      const css = themeToInlineCss(themes[0])
      expect(css).toContain('.ve-toc a{')
      expect(css).toContain('.ve-toc a:hover{')
    })

    it('包含代码块样式', () => {
      const css = themeToInlineCss(themes[0])
      expect(css).toContain('code,pre{')
    })

    it('使用主题的实际字体值', () => {
      const theme = getTheme('classic-blue')
      const css = themeToInlineCss(theme)
      expect(css).toContain(theme.fonts.body)
      expect(css).toContain(theme.fonts.heading)
      expect(css).toContain(theme.fonts.mono)
    })

    it('使用主题的实际颜色值', () => {
      const theme = getTheme('classic-blue')
      const css = themeToInlineCss(theme)
      expect(css).toContain(theme.colors.text)
      expect(css).toContain(theme.colors.background)
      expect(css).toContain(theme.colors.primary)
      expect(css).toContain(theme.colors.border)
      expect(css).toContain(theme.colors.surface)
    })

    it('不同主题产生不同内联 CSS', () => {
      const css1 = themeToInlineCss(getTheme('classic-blue'))
      const css2 = themeToInlineCss(getTheme('dark-pro'))
      expect(css1).not.toBe(css2)
    })

    it('以换行开头和结尾（模板字符串）', () => {
      const css = themeToInlineCss(themes[0])
      expect(css.startsWith('\n')).toBe(true)
      expect(css.endsWith('\n')).toBe(true)
    })
  })

  describe('Theme 接口完整性验证', () => {
    it('classic-blue 主题结构完整', () => {
      const t = getTheme('classic-blue') as Theme
      expect(t.id).toBe('classic-blue')
      expect(t.name).toBe('经典蓝')
      expect(t.description.length).toBeGreaterThan(0)
      expect(t.category).toBe('report')
      expect(t.colors.primary).toBe('#1e40af')
      expect(t.fonts.heading.length).toBeGreaterThan(0)
      expect(t.spacing.normal).toBe('16px')
      expect(t.radius.normal).toBe('6px')
      expect(t.shadow.normal.length).toBeGreaterThan(0)
    })

    it('dark-pro 主题是深色主题', () => {
      const t = getTheme('dark-pro') as Theme
      expect(t.colors.background).toBe('#0f172a')
      expect(t.colors.text).toBe('#e2e8f0')
    })

    it('web3-glass 主题使用渐变背景', () => {
      const t = getTheme('web3-glass') as Theme
      expect(t.colors.background).toContain('gradient')
    })

    it('ai-aurora 主题使用径向渐变背景', () => {
      const t = getTheme('ai-aurora') as Theme
      expect(t.colors.background).toContain('radial-gradient')
    })

    it('spreadsheet-elegant 主题属于 spreadsheet 类别', () => {
      const t = getTheme('spreadsheet-elegant') as Theme
      expect(t.category).toBe('spreadsheet')
      expect(t.radius.small).toBe('2px')
    })
  })
})
