import { describe, it, expect } from 'vitest'
import {
  PRIMARY_COLORS,
  SUCCESS_COLORS,
  WARNING_COLORS,
  DANGER_COLORS,
  INFO_COLORS,
  NEUTRAL_COLORS,
  BRAND_COLORS,
  FONT_CONFIG,
  SPACING_CONFIG,
  SHADOW_CONFIG,
  BORDER_CONFIG,
  GRADIENT_CONFIG,
  DESIGN_TOKENS,
  getColor,
  hexToRgb,
  hexToRgba,
  hexToARGB,
  rgbToHex,
  lightenColor,
  darkenColor,
  formatCurrency,
  formatPercent,
  formatNumber,
  formatDate,
  formatDateTime,
  formatValue,
} from './designSystem'

describe('utils/reportEngine/designSystem.ts', () => {
  describe('颜色调色板', () => {
    it('PRIMARY_COLORS 包含 10 个层级', () => {
      const keys = Object.keys(PRIMARY_COLORS)
      expect(keys).toEqual(['50', '100', '200', '300', '400', '500', '600', '700', '800', '900'])
      expect(PRIMARY_COLORS[500]).toBe('#165DFF')
    })

    it('SUCCESS_COLORS 500 是绿色', () => {
      expect(SUCCESS_COLORS[500]).toBe('#00B42A')
    })

    it('WARNING_COLORS 500 是橙色', () => {
      expect(WARNING_COLORS[500]).toBe('#FF9A00')
    })

    it('DANGER_COLORS 500 是红色', () => {
      expect(DANGER_COLORS[500]).toBe('#F53F3F')
    })

    it('INFO_COLORS 500 是青色', () => {
      expect(INFO_COLORS[500]).toBe('#0FC6FF')
    })

    it('NEUTRAL_COLORS 包含 10 个层级', () => {
      expect(Object.keys(NEUTRAL_COLORS)).toHaveLength(10)
      expect(NEUTRAL_COLORS[500]).toBe('#646A73')
    })

    it('所有颜色值是合法 hex', () => {
      const all = [PRIMARY_COLORS, SUCCESS_COLORS, WARNING_COLORS, DANGER_COLORS, INFO_COLORS, NEUTRAL_COLORS]
      for (const palette of all) {
        for (const color of Object.values(palette)) {
          expect(color).toMatch(/^#[0-9A-Fa-f]{6}$/)
        }
      }
    })
  })

  describe('BRAND_COLORS', () => {
    it('包含 6 个品牌色组', () => {
      expect(Object.keys(BRAND_COLORS).sort()).toEqual(
        ['danger', 'info', 'neutral', 'primary', 'success', 'warning'].sort(),
      )
    })

    it('每个色组都是 ColorPalette', () => {
      expect(BRAND_COLORS.primary).toBe(PRIMARY_COLORS)
      expect(BRAND_COLORS.success).toBe(SUCCESS_COLORS)
    })
  })

  describe('FONT_CONFIG', () => {
    it('包含 family 字符串', () => {
      expect(typeof FONT_CONFIG.family).toBe('string')
      expect(FONT_CONFIG.family).toContain('PingFang')
    })

    it('sizes 包含 8 个尺寸', () => {
      expect(Object.keys(FONT_CONFIG.sizes)).toHaveLength(8)
      expect(FONT_CONFIG.sizes.base).toBe(12)
      expect(FONT_CONFIG.sizes.lg).toBe(14)
    })

    it('weights 包含 6 个字重', () => {
      expect(Object.keys(FONT_CONFIG.weights)).toHaveLength(6)
      expect(FONT_CONFIG.weights.normal).toBe(400)
      expect(FONT_CONFIG.weights.bold).toBe(700)
    })

    it('lineHeights 包含 3 个行高', () => {
      expect(Object.keys(FONT_CONFIG.lineHeights)).toHaveLength(3)
      expect(FONT_CONFIG.lineHeights.normal).toBe(1.5)
    })
  })

  describe('SPACING_CONFIG', () => {
    it('包含 7 个间距', () => {
      expect(Object.keys(SPACING_CONFIG)).toHaveLength(7)
      expect(SPACING_CONFIG.xs).toBe(4)
      expect(SPACING_CONFIG.sm).toBe(8)
      expect(SPACING_CONFIG.md).toBe(12)
    })
  })

  describe('SHADOW_CONFIG', () => {
    it('包含 5 个阴影', () => {
      expect(Object.keys(SHADOW_CONFIG)).toHaveLength(5)
      expect(SHADOW_CONFIG.sm).toContain('rgba')
      // glow 用 rgba 形式表达主色（22,93,255 = #165DFF）
      expect(SHADOW_CONFIG.glow).toContain('rgba(22, 93, 255')
    })
  })

  describe('BORDER_CONFIG', () => {
    it('radius 包含 6 个圆角', () => {
      expect(Object.keys(BORDER_CONFIG.radius)).toHaveLength(6)
      expect(BORDER_CONFIG.radius.full).toBe(9999)
    })

    it('widths 包含 3 个宽度', () => {
      expect(BORDER_CONFIG.widths.thin).toBe('1px')
      expect(BORDER_CONFIG.widths.normal).toBe('2px')
      expect(BORDER_CONFIG.widths.thick).toBe('3px')
    })
  })

  describe('GRADIENT_CONFIG', () => {
    it('包含 6 个渐变', () => {
      expect(Object.keys(GRADIENT_CONFIG)).toHaveLength(6)
      expect(GRADIENT_CONFIG.primary).toContain('linear-gradient')
      expect(GRADIENT_CONFIG.primary).toContain('165DFF')
    })
  })

  describe('DESIGN_TOKENS', () => {
    it('包含所有配置', () => {
      expect(DESIGN_TOKENS.colors).toBe(BRAND_COLORS)
      expect(DESIGN_TOKENS.font).toBe(FONT_CONFIG)
      expect(DESIGN_TOKENS.spacing).toBe(SPACING_CONFIG)
      expect(DESIGN_TOKENS.shadow).toBe(SHADOW_CONFIG)
      expect(DESIGN_TOKENS.border).toBe(BORDER_CONFIG)
      expect(DESIGN_TOKENS.gradient).toBe(GRADIENT_CONFIG)
    })
  })

  describe('getColor', () => {
    it('按名称和层级获取颜色', () => {
      expect(getColor('primary', 500)).toBe('#165DFF')
      expect(getColor('success', 500)).toBe('#00B42A')
      expect(getColor('danger', 500)).toBe('#F53F3F')
    })

    it('默认层级 500', () => {
      expect(getColor('primary')).toBe('#165DFF')
    })

    it('未知颜色名返回输入', () => {
      expect(getColor('unknown')).toBe('unknown')
    })

    it('未知层级返回 500', () => {
      expect(getColor('primary', 999 as any)).toBe('#165DFF')
    })
  })

  describe('hexToRgb', () => {
    it('解析 6 位 hex', () => {
      expect(hexToRgb('#165DFF')).toEqual([22, 93, 255])
      expect(hexToRgb('165DFF')).toEqual([22, 93, 255])
    })

    it('解析黑色和白色', () => {
      expect(hexToRgb('#000000')).toEqual([0, 0, 0])
      expect(hexToRgb('#FFFFFF')).toEqual([255, 255, 255])
    })

    it('非法 hex 返回 [0,0,0]', () => {
      expect(hexToRgb('invalid')).toEqual([0, 0, 0])
      expect(hexToRgb('#XYZ')).toEqual([0, 0, 0])
    })
  })

  describe('hexToRgba', () => {
    it('默认 alpha=1', () => {
      expect(hexToRgba('#165DFF')).toBe('rgba(22, 93, 255, 1)')
    })

    it('指定 alpha', () => {
      expect(hexToRgba('#165DFF', 0.5)).toBe('rgba(22, 93, 255, 0.5)')
    })
  })

  describe('hexToARGB', () => {
    it('转换 hex 为 ARGB（FF 前缀）', () => {
      expect(hexToARGB('#165DFF')).toBe('FF165DFF')
      expect(hexToARGB('165DFF')).toBe('FF165DFF')
    })

    it('大写输出', () => {
      expect(hexToARGB('#abcdef')).toBe('FFABCDEF')
    })
  })

  describe('rgbToHex', () => {
    it('转换 RGB 为 hex', () => {
      expect(rgbToHex(22, 93, 255)).toBe('#165dff')
      expect(rgbToHex(0, 0, 0)).toBe('#000000')
      expect(rgbToHex(255, 255, 255)).toBe('#ffffff')
    })

    it('个位数补零', () => {
      expect(rgbToHex(1, 2, 3)).toBe('#010203')
    })
  })

  describe('lightenColor', () => {
    it('提亮颜色', () => {
      const light = lightenColor('#000000', 50)
      // 50% 提亮 = 2.55*50 = 127.5，浮点精度导致 Math.round(127.499..) = 127
      expect(light).toBe('#7f7f7f')
    })

    it('不超过 255', () => {
      const light = lightenColor('#FFFFFF', 50)
      expect(light).toBe('#ffffff')
    })

    it('0% 不变', () => {
      expect(lightenColor('#165DFF', 0)).toBe('#165dff')
    })
  })

  describe('darkenColor', () => {
    it('变暗颜色', () => {
      const dark = darkenColor('#FFFFFF', 50)
      // 255 - 127 = 128 = 0x80
      expect(dark).toBe('#808080')
    })

    it('不低于 0', () => {
      const dark = darkenColor('#000000', 50)
      expect(dark).toBe('#000000')
    })

    it('0% 不变', () => {
      expect(darkenColor('#165DFF', 0)).toBe('#165dff')
    })
  })

  describe('formatCurrency', () => {
    it('格式化货币', () => {
      expect(formatCurrency(1234.5)).toBe('¥1,234.50')
    })

    it('null/undefined/空字符串返回 -', () => {
      expect(formatCurrency(null)).toBe('-')
      expect(formatCurrency(undefined)).toBe('-')
      expect(formatCurrency('')).toBe('-')
    })

    it('字符串数字也能格式化', () => {
      expect(formatCurrency('1000')).toBe('¥1,000.00')
    })
  })

  describe('formatPercent', () => {
    it('格式化百分比（默认 1 位小数）', () => {
      expect(formatPercent(0.1234)).toBe('12.3%')
    })

    it('指定小数位数', () => {
      expect(formatPercent(0.1234, 2)).toBe('12.34%')
    })

    it('null/undefined/空字符串返回 -', () => {
      expect(formatPercent(null)).toBe('-')
      expect(formatPercent(undefined)).toBe('-')
      expect(formatPercent('')).toBe('-')
    })
  })

  describe('formatNumber', () => {
    it('格式化数字', () => {
      expect(formatNumber(1234567)).toBe('1,234,567')
    })

    it('null/undefined/空字符串返回 -', () => {
      expect(formatNumber(null)).toBe('-')
      expect(formatNumber(undefined)).toBe('-')
      expect(formatNumber('')).toBe('-')
    })
  })

  describe('formatDate', () => {
    it('格式化日期', () => {
      const result = formatDate('2024-01-15')
      expect(result).toContain('2024')
      expect(result).toContain('1')
      expect(result).toContain('15')
    })

    it('null/undefined/空字符串返回 -', () => {
      expect(formatDate(null)).toBe('-')
      expect(formatDate(undefined)).toBe('-')
      expect(formatDate('')).toBe('-')
    })
  })

  describe('formatDateTime', () => {
    it('格式化日期时间', () => {
      const result = formatDateTime('2024-01-15T10:30:00')
      expect(result).toContain('2024')
    })

    it('null/undefined/空字符串返回 -', () => {
      expect(formatDateTime(null)).toBe('-')
      expect(formatDateTime('')).toBe('-')
    })
  })

  describe('formatValue', () => {
    it('null/undefined/空字符串返回 -', () => {
      expect(formatValue(null)).toBe('-')
      expect(formatValue(undefined)).toBe('-')
      expect(formatValue('')).toBe('-')
    })

    it('currency 格式', () => {
      expect(formatValue(1234.5, 'currency')).toBe('¥1,234.50')
    })

    it('percent 格式', () => {
      expect(formatValue(0.12, 'percent')).toBe('12.0%')
    })

    it('number 格式', () => {
      expect(formatValue(1234567, 'number')).toBe('1,234,567')
    })

    it('date 格式', () => {
      const result = formatValue('2024-01-15', 'date')
      expect(result).toContain('2024')
    })

    it('datetime 格式', () => {
      const result = formatValue('2024-01-15T10:30:00', 'datetime')
      expect(result).toContain('2024')
    })

    it('无格式返回字符串', () => {
      expect(formatValue(123)).toBe('123')
      expect(formatValue('hello')).toBe('hello')
    })
  })
})
