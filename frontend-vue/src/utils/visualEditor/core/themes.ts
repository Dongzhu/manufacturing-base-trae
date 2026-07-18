/**
 * core/themes.ts
 *
 * 主题/样式引擎：
 *  - 预设主题（经典蓝 / 商务黑 / 自然绿 / 暖橙 / 紫金）
 *  - 生成 CSS 变量字符串
 *  - 主题预览色板
 *  - 全局字体堆栈、间距预设
 */

export interface Theme {
  id: string
  name: string
  description: string
  category: 'report' | 'web' | 'spreadsheet' | 'modern'
  /** 颜色 */
  colors: {
    primary: string
  secondary: string
  accent: string
  success: string
  warning: string
  danger: string
  text: string
  textSecondary: string
  background: string
  surface: string
  border: string
  }
  /** 字体 */
  fonts: {
    heading: string
  body: string
  mono: string
  }
  /** 间距 */
  spacing: {
    small: string
  normal: string
  large: string
  xlarge: string
  }
  /** 圆角 */
  radius: {
    small: string
  normal: string
  large: string
  }
  /** 阴影 */
  shadow: {
    small: string
  normal: string
  large: string
  }
}

export const themes: Theme[] = [
  {
    id: 'classic-blue',
    name: '经典蓝',
    description: '企业级经典蓝黑配色，稳重、专业。',
    category: 'report',
    colors: {
      primary: '#1e40af',
      secondary: '#0ea5e9',
      accent: '#0284c7',
      success: '#16a34a',
      warning: '#f59e0b',
      danger: '#dc2626',
      text: '#0f172a',
      textSecondary: '#475569',
      background: '#ffffff',
      surface: '#f8fafc',
      border: '#e2e8f0',
    },
    fonts: {
      heading: '"PingFang SC", "Microsoft YaHei", "Noto Sans SC", system-ui, sans-serif',
      body: '"PingFang SC", "Microsoft YaHei", "Noto Sans SC", system-ui, sans-serif',
      mono: '"SF Mono", "JetBrains Mono", Menlo, Consolas, monospace',
    },
    spacing: { small: '8px', normal: '16px', large: '24px', xlarge: '40px' },
    radius: { small: '3px', normal: '6px', large: '12px' },
    shadow: {
      small: '0 1px 2px rgba(0,0,0,0.06)',
      normal: '0 4px 12px rgba(15,23,42,0.08)',
      large: '0 12px 32px rgba(15,23,42,0.12)',
    },
  },
  {
    id: 'dark-pro',
    name: '深色专业',
    description: '深色主题，适合科技、数据、大屏类报告。',
    category: 'modern',
    colors: {
      primary: '#38bdf8',
      secondary: '#a78bfa',
      accent: '#22d3ee',
      success: '#4ade80',
      warning: '#fbbf24',
      danger: '#f87171',
      text: '#e2e8f0',
      textSecondary: '#94a3b8',
      background: '#0f172a',
      surface: '#1e293b',
      border: '#334155',
    },
    fonts: {
      heading: '"Inter", "PingFang SC", system-ui, sans-serif',
      body: '"Inter", "PingFang SC", system-ui, sans-serif',
      mono: '"JetBrains Mono", Menlo, Consolas, monospace',
    },
    spacing: { small: '8px', normal: '16px', large: '24px', xlarge: '40px' },
    radius: { small: '4px', normal: '8px', large: '16px' },
    shadow: {
      small: '0 1px 2px rgba(0,0,0,0.3)',
      normal: '0 8px 24px rgba(0,0,0,0.4)',
      large: '0 24px 64px rgba(0,0,0,0.5)',
    },
  },
  {
    id: 'nature-green',
    name: '自然绿',
    description: '清新自然绿色系，适合环境、健康、可持续报告。',
    category: 'report',
    colors: {
      primary: '#15803d',
      secondary: '#65a30d',
      accent: '#14b8a6',
      success: '#22c55e',
      warning: '#f59e0b',
      danger: '#ef4444',
      text: '#1c1917',
      textSecondary: '#57534e',
      background: '#fefdfb',
      surface: '#f0fdf4',
      border: '#d6d3d1',
    },
    fonts: {
      heading: '"PingFang SC", "Noto Serif SC", serif',
      body: '"PingFang SC", "Noto Sans SC", system-ui, sans-serif',
      mono: 'Menlo, Consolas, monospace',
    },
    spacing: { small: '8px', normal: '16px', large: '24px', xlarge: '40px' },
    radius: { small: '4px', normal: '8px', large: '14px' },
    shadow: {
      small: '0 1px 2px rgba(21,128,61,0.08)',
      normal: '0 4px 12px rgba(21,128,61,0.1)',
      large: '0 12px 32px rgba(21,128,61,0.15)',
    },
  },
  {
    id: 'warm-orange',
    name: '活力橙',
    description: '温暖活力橙配色，适合营销、运营、销售类报告。',
    category: 'web',
    colors: {
      primary: '#ea580c',
      secondary: '#f97316',
      accent: '#eab308',
      success: '#16a34a',
      warning: '#f59e0b',
      danger: '#dc2626',
      text: '#1c1917',
      textSecondary: '#57534e',
      background: '#fffbf5',
      surface: '#fff7ed',
      border: '#fed7aa',
    },
    fonts: {
      heading: '"PingFang SC", "Microsoft YaHei", system-ui, sans-serif',
      body: '"PingFang SC", "Microsoft YaHei", system-ui, sans-serif',
      mono: 'Menlo, Consolas, monospace',
    },
    spacing: { small: '8px', normal: '16px', large: '24px', xlarge: '40px' },
    radius: { small: '4px', normal: '10px', large: '20px' },
    shadow: {
      small: '0 2px 4px rgba(234,88,12,0.1)',
      normal: '0 8px 20px rgba(234,88,12,0.14)',
      large: '0 24px 48px rgba(234,88,12,0.18)',
    },
  },
  {
    id: 'royal-purple',
    name: '紫金奢华',
    description: '紫金配色，适合金融、高端品牌、纪念报告。',
    category: 'report',
    colors: {
      primary: '#7c3aed',
      secondary: '#a855f7',
      accent: '#d4af37',
      success: '#16a34a',
      warning: '#f59e0b',
      danger: '#dc2626',
      text: '#1e1b4b',
      textSecondary: '#6b7280',
      background: '#ffffff',
      surface: '#faf5ff',
      border: '#e9d5ff',
    },
    fonts: {
      heading: '"Noto Serif SC", "Times New Roman", serif',
      body: '"PingFang SC", "Noto Sans SC", system-ui, sans-serif',
      mono: 'Menlo, Consolas, monospace',
    },
    spacing: { small: '8px', normal: '16px', large: '28px', xlarge: '44px' },
    radius: { small: '4px', normal: '8px', large: '16px' },
    shadow: {
      small: '0 2px 4px rgba(124,58,237,0.08)',
      normal: '0 8px 20px rgba(124,58,237,0.14)',
      large: '0 24px 48px rgba(124,58,237,0.2)',
    },
  },
  {
    id: 'web3-glass',
    name: 'Web3 玻璃态',
    description: '毛玻璃拟态、渐变与霓虹色，适合现代 Web 与 Web3 报告。',
    category: 'web',
    colors: {
      primary: '#6366f1',
      secondary: '#ec4899',
      accent: '#22d3ee',
      success: '#10b981',
      warning: '#f59e0b',
      danger: '#ef4444',
      text: '#f8fafc',
      textSecondary: '#cbd5e1',
      background: 'linear-gradient(135deg,#0f172a 0%,#1e293b 50%,#312e81 100%)',
      surface: 'rgba(255,255,255,0.06)',
      border: 'rgba(255,255,255,0.12)',
    },
    fonts: {
      heading: '"Inter", "PingFang SC", system-ui, sans-serif',
      body: '"Inter", "PingFang SC", system-ui, sans-serif',
      mono: '"JetBrains Mono", Menlo, Consolas, monospace',
    },
    spacing: { small: '8px', normal: '16px', large: '28px', xlarge: '48px' },
    radius: { small: '6px', normal: '14px', large: '24px' },
    shadow: {
      small: '0 4px 12px rgba(99,102,241,0.2)',
      normal: '0 12px 32px rgba(99,102,241,0.3)',
      large: '0 32px 64px rgba(99,102,241,0.4)',
    },
  },
  {
    id: 'ai-aurora',
    name: 'AI 极光',
    description: 'Web4/AI 风格极光渐变，科技感十足，适合 AI 产品报告。',
    category: 'modern',
    colors: {
      primary: '#06b6d4',
      secondary: '#8b5cf6',
      accent: '#f43f5e',
      success: '#22c55e',
      warning: '#f59e0b',
      danger: '#ef4444',
      text: '#ecfeff',
      textSecondary: '#a5f3fc',
      background: 'radial-gradient(circle at 20% 20%,#0f172a 0%,#1e1b4b 40%,#0f172a 100%)',
      surface: 'rgba(14,165,233,0.08)',
      border: 'rgba(139,92,246,0.3)',
    },
    fonts: {
      heading: '"Inter", "SF Pro Display", system-ui, sans-serif',
      body: '"Inter", "PingFang SC", system-ui, sans-serif',
      mono: '"JetBrains Mono", "SF Mono", Menlo, monospace',
    },
    spacing: { small: '10px', normal: '18px', large: '32px', xlarge: '56px' },
    radius: { small: '8px', normal: '18px', large: '32px' },
    shadow: {
      small: '0 4px 16px rgba(6,182,212,0.2)',
      normal: '0 16px 40px rgba(139,92,246,0.3)',
      large: '0 40px 80px rgba(244,63,94,0.3)',
    },
  },
  {
    id: 'spreadsheet-elegant',
    name: '电子表格优雅',
    description: '专业财务电子表格风格，强调数据可读性与对齐。',
    category: 'spreadsheet',
    colors: {
      primary: '#0369a1',
      secondary: '#0891b2',
      accent: '#155e75',
      success: '#15803d',
      warning: '#b45309',
      danger: '#b91c1c',
      text: '#0f172a',
      textSecondary: '#475569',
      background: '#ffffff',
      surface: '#f1f5f9',
      border: '#cbd5e1',
    },
    fonts: {
      heading: '"Helvetica Neue", "PingFang SC", system-ui, sans-serif',
      body: '"Helvetica Neue", "PingFang SC", Arial, sans-serif',
      mono: '"SF Mono", Menlo, Consolas, monospace',
    },
    spacing: { small: '6px', normal: '12px', large: '20px', xlarge: '36px' },
    radius: { small: '2px', normal: '4px', large: '8px' },
    shadow: {
      small: '0 1px 2px rgba(0,0,0,0.04)',
      normal: '0 2px 8px rgba(3,105,161,0.1)',
      large: '0 8px 24px rgba(3,105,161,0.15)',
    },
  },
]

/** 默认主题 ID */
export const DEFAULT_THEME_ID = 'classic-blue'
export function getTheme(id: string): Theme {
  return themes.find((t) => t.id === id) || themes[0]
}

/**
 * 将主题转为 CSS 变量字符串。可用于 <style> 中。
 * scope=body / :root / .ve-theme-xxx
 */
export function themeToCssVars(theme: Theme, scope = ':root'): string {
  return `${scope}{
    --ve-primary:${theme.colors.primary};
    --ve-secondary:${theme.colors.secondary};
    --ve-accent:${theme.colors.accent};
    --ve-success:${theme.colors.success};
    --ve-warning:${theme.colors.warning};
    --ve-danger:${theme.colors.danger};
    --ve-text:${theme.colors.text};
    --ve-text-secondary:${theme.colors.textSecondary};
    --ve-background:${theme.colors.background};
    --ve-surface:${theme.colors.surface};
    --ve-border:${theme.colors.border};
    --ve-font-heading:${theme.fonts.heading};
    --ve-font-body:${theme.fonts.body};
    --ve-font-mono:${theme.fonts.mono};
    --ve-space-s:${theme.spacing.small};
    --ve-space:${theme.spacing.normal};
    --ve-space-l:${theme.spacing.large};
    --ve-space-xl:${theme.spacing.xlarge};
    --ve-radius-s:${theme.radius.small};
    --ve-radius:${theme.radius.normal};
    --ve-radius-l:${theme.radius.large};
    --ve-shadow-s:${theme.shadow.small};
    --ve-shadow:${theme.shadow.normal};
    --ve-shadow-l:${theme.shadow.large};
  }`
}

/** 内联 CSS 样式块（不使用变量，直接展开，适合导出 Word/PDF） */
export function themeToInlineCss(theme: Theme): string {
  return `
body{
  font-family:${theme.fonts.body};
  color:${theme.colors.text};
  background:${theme.colors.background};
  line-height:1.7;
}
h1,h2,h3,h4,h5,h6{font-family:${theme.fonts.heading};color:${theme.colors.primary};}
h1{font-size:28px;}h2{font-size:22px;}h3{font-size:18px;}
table{border-collapse:collapse;width:100%;}
th,td{border:1px solid ${theme.colors.border};padding:8px 12px;}
th{background:${theme.colors.surface};color:${theme.colors.primary};font-weight:600;}
.ve-report-header{padding:24px 32px;border-bottom:3px solid ${theme.colors.primary};background:${theme.colors.surface};}
.ve-report-footer{padding:16px 32px;border-top:1px solid ${theme.colors.border};color:${theme.colors.textSecondary};font-size:12px;text-align:center;}
.ve-metrics-card{padding:16px;background:${theme.colors.surface};border:1px solid ${theme.colors.border};border-radius:${theme.radius.normal};box-shadow:${theme.shadow.small};}
.ve-badge{display:inline-block;padding:2px 10px;border-radius:${theme.radius.small};font-size:12px;background:${theme.colors.primary};color:#fff;}
.ve-callout{padding:14px 18px;border-left:4px solid ${theme.colors.accent};background:${theme.colors.surface};border-radius:${theme.radius.small};}
.ve-divider{border:none;border-top:1px solid ${theme.colors.border};margin:20px 0;}
.ve-toc a{color:${theme.colors.primary};text-decoration:none;display:block;padding:4px 0;}
.ve-toc a:hover{text-decoration:underline;}
code,pre{font-family:${theme.fonts.mono};}
`
}
