export interface ColorPalette {
  50: string
  100: string
  200: string
  300: string
  400: string
  500: string
  600: string
  700: string
  800: string
  900: string
}

export const PRIMARY_COLORS: ColorPalette = {
  50: '#E8F0FF',
  100: '#C5D7FF',
  200: '#9DBFFF',
  300: '#72A7FF',
  400: '#4780FF',
  500: '#165DFF',
  600: '#0A44CC',
  700: '#062F99',
  800: '#031B66',
  900: '#000833',
}

export const SUCCESS_COLORS: ColorPalette = {
  50: '#E8FFEA',
  100: '#C5FFCC',
  200: '#9DFFAD',
  300: '#72FF89',
  400: '#47FF64',
  500: '#00B42A',
  600: '#009122',
  700: '#006E1A',
  800: '#004B11',
  900: '#002809',
}

export const WARNING_COLORS: ColorPalette = {
  50: '#FFF8E8',
  100: '#FFEDC5',
  200: '#FFDF9D',
  300: '#FFCF72',
  400: '#FFBE47',
  500: '#FF9A00',
  600: '#CC7B00',
  700: '#995C00',
  800: '#663D00',
  900: '#331E00',
}

export const DANGER_COLORS: ColorPalette = {
  50: '#FFE8E8',
  100: '#FFC5C5',
  200: '#FF9D9D',
  300: '#FF7272',
  400: '#FF4747',
  500: '#F53F3F',
  600: '#C43333',
  700: '#932626',
  800: '#621A1A',
  900: '#310D0D',
}

export const INFO_COLORS: ColorPalette = {
  50: '#E8F7FF',
  100: '#C5EBFF',
  200: '#9DDFFF',
  300: '#72D1FF',
  400: '#47C3FF',
  500: '#0FC6FF',
  600: '#0C9ECA',
  700: '#097499',
  800: '#064E66',
  900: '#032833',
}

export const NEUTRAL_COLORS: ColorPalette = {
  50: '#F7F8FA',
  100: '#F0F2F5',
  200: '#E5E6EB',
  300: '#C9CDD4',
  400: '#8F959E',
  500: '#646A73',
  600: '#4E5359',
  700: '#3D4145',
  800: '#1D2129',
  900: '#0F1115',
}

export const BRAND_COLORS = {
  primary: PRIMARY_COLORS,
  success: SUCCESS_COLORS,
  warning: WARNING_COLORS,
  danger: DANGER_COLORS,
  info: INFO_COLORS,
  neutral: NEUTRAL_COLORS,
}

export interface FontConfig {
  family: string
  sizes: {
    xs: number
    sm: number
    base: number
    lg: number
    xl: number
    '2xl': number
    '3xl': number
    '4xl': number
  }
  weights: {
    light: number
    normal: number
    medium: number
    semibold: number
    bold: number
    extrabold: number
  }
  lineHeights: {
    tight: number
    normal: number
    loose: number
  }
}

export const FONT_CONFIG: FontConfig = {
  family: "'PingFang SC', 'Microsoft YaHei', 'Helvetica Neue', Arial, sans-serif",
  sizes: {
    xs: 10,
    sm: 11,
    base: 12,
    lg: 14,
    xl: 16,
    '2xl': 18,
    '3xl': 20,
    '4xl': 24,
  },
  weights: {
    light: 300,
    normal: 400,
    medium: 500,
    semibold: 600,
    bold: 700,
    extrabold: 800,
  },
  lineHeights: {
    tight: 1.25,
    normal: 1.5,
    loose: 1.75,
  },
}

export interface SpacingConfig {
  xs: number
  sm: number
  md: number
  lg: number
  xl: number
  '2xl': number
  '3xl': number
}

export const SPACING_CONFIG: SpacingConfig = {
  xs: 4,
  sm: 8,
  md: 12,
  lg: 16,
  xl: 20,
  '2xl': 24,
  '3xl': 32,
}

export interface ShadowConfig {
  sm: string
  md: string
  lg: string
  xl: string
  glow: string
}

export const SHADOW_CONFIG: ShadowConfig = {
  sm: '0 1px 2px rgba(0, 0, 0, 0.05)',
  md: '0 4px 12px rgba(0, 0, 0, 0.08)',
  lg: '0 8px 24px rgba(0, 0, 0, 0.12)',
  xl: '0 16px 48px rgba(0, 0, 0, 0.16)',
  glow: '0 0 40px rgba(22, 93, 255, 0.15)',
}

export interface BorderConfig {
  radius: {
    xs: number
    sm: number
    md: number
    lg: number
    xl: number
    full: number
  }
  widths: {
    thin: string
    normal: string
    thick: string
  }
}

export const BORDER_CONFIG: BorderConfig = {
  radius: {
    xs: 2,
    sm: 4,
    md: 8,
    lg: 12,
    xl: 16,
    full: 9999,
  },
  widths: {
    thin: '1px',
    normal: '2px',
    thick: '3px',
  },
}

export interface GradientConfig {
  primary: string
  success: string
  warning: string
  danger: string
  info: string
  subtle: string
}

export const GRADIENT_CONFIG: GradientConfig = {
  primary: 'linear-gradient(135deg, #165DFF 0%, #4780FF 100%)',
  success: 'linear-gradient(135deg, #00B42A 0%, #47FF64 100%)',
  warning: 'linear-gradient(135deg, #FF9A00 0%, #FFBE47 100%)',
  danger: 'linear-gradient(135deg, #F53F3F 0%, #FF7272 100%)',
  info: 'linear-gradient(135deg, #0FC6FF 0%, #47C3FF 100%)',
  subtle: 'linear-gradient(180deg, #FFFFFF 0%, #F7F8FA 100%)',
}

export interface DesignTokens {
  colors: typeof BRAND_COLORS
  font: FontConfig
  spacing: SpacingConfig
  shadow: ShadowConfig
  border: BorderConfig
  gradient: GradientConfig
}

export const DESIGN_TOKENS: DesignTokens = {
  colors: BRAND_COLORS,
  font: FONT_CONFIG,
  spacing: SPACING_CONFIG,
  shadow: SHADOW_CONFIG,
  border: BORDER_CONFIG,
  gradient: GRADIENT_CONFIG,
}

export function getColor(color: string, level: number = 500): string {
  const colorMap: Record<string, ColorPalette> = {
    primary: PRIMARY_COLORS,
    success: SUCCESS_COLORS,
    warning: WARNING_COLORS,
    danger: DANGER_COLORS,
    info: INFO_COLORS,
    neutral: NEUTRAL_COLORS,
  }
  const palette = colorMap[color]
  if (!palette) return color
  const levelKey = level.toString() as unknown as keyof ColorPalette
  return palette[levelKey] || palette[500]
}

export function hexToRgb(hex: string): [number, number, number] {
  const result = /^#?([a-f\d]{2})([a-f\d]{2})([a-f\d]{2})$/i.exec(hex)
  return result ? [
    parseInt(result[1], 16),
    parseInt(result[2], 16),
    parseInt(result[3], 16),
  ] : [0, 0, 0]
}

export function hexToRgba(hex: string, alpha: number = 1): string {
  const [r, g, b] = hexToRgb(hex)
  return `rgba(${r}, ${g}, ${b}, ${alpha})`
}

export function hexToARGB(hex: string): string {
  return 'FF' + hex.replace('#', '').toUpperCase()
}

export function rgbToHex(r: number, g: number, b: number): string {
  return '#' + [r, g, b].map(x => {
    const hex = x.toString(16)
    return hex.length === 1 ? '0' + hex : hex
  }).join('')
}

export function lightenColor(hex: string, percent: number): string {
  const [r, g, b] = hexToRgb(hex)
  const amount = Math.round(2.55 * percent)
  return rgbToHex(
    Math.min(255, r + amount),
    Math.min(255, g + amount),
    Math.min(255, b + amount)
  )
}

export function darkenColor(hex: string, percent: number): string {
  const [r, g, b] = hexToRgb(hex)
  const amount = Math.round(2.55 * percent)
  return rgbToHex(
    Math.max(0, r - amount),
    Math.max(0, g - amount),
    Math.max(0, b - amount)
  )
}

export function formatCurrency(value: unknown): string {
  if (value == null || value === '') return '-'
  return '¥' + Number(value).toLocaleString('zh-CN', {
    minimumFractionDigits: 2,
    maximumFractionDigits: 2,
  })
}

export function formatPercent(value: unknown, decimals: number = 1): string {
  if (value == null || value === '') return '-'
  return (Number(value) * 100).toFixed(decimals) + '%'
}

export function formatNumber(value: unknown): string {
  if (value == null || value === '') return '-'
  return Number(value).toLocaleString('zh-CN')
}

export function formatDate(value: unknown): string {
  if (value == null || value === '') return '-'
  try {
    return new Date(value as string).toLocaleDateString('zh-CN', {
      year: 'numeric',
      month: 'long',
      day: 'numeric',
    })
  } catch {
    return String(value)
  }
}

export function formatDateTime(value: unknown): string {
  if (value == null || value === '') return '-'
  try {
    return new Date(value as string).toLocaleString('zh-CN', {
      year: 'numeric',
      month: 'long',
      day: 'numeric',
      hour: '2-digit',
      minute: '2-digit',
    })
  } catch {
    return String(value)
  }
}

export function formatValue(value: unknown, format?: string, decimals?: number): string {
  if (value == null || value === '') return '-'
  switch (format) {
    case 'currency':
      return formatCurrency(value)
    case 'percent':
      return formatPercent(value, decimals)
    case 'number':
      return formatNumber(value)
    case 'date':
      return formatDate(value)
    case 'datetime':
      return formatDateTime(value)
    default:
      return String(value)
  }
}