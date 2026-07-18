/**
 * 主题系统类型定义 + 响应式 Composable
 *
 * 支持 14 套主题（4 套基础 + 10 套扩展）：
 *  - dark              经典深色
 *  - light             经典浅色
 *  - power-blue-dark   电力蓝-深（指挥中心风格）
 *  - power-blue-light  电力蓝-浅（日常办公风格）
 *  - cyber-neon        赛博霓虹（紫黑+霓虹粉+霓虹青）
 *  - aurora            极光（深绿+极光绿+极光紫）
 *  - sunset-gold       暮光金（深紫+玫瑰金+琥珀橙）
 *  - crimson           朱红（深红+朱砂+黄金）
 *  - royal-purple      皇家紫（深紫+皇家紫+金）
 *  - cosmic            宇宙（深空蓝+星光紫+星青）
 *  - steel             钢铁（工业灰+冷蓝+钢青）
 *  - jade              翡翠（浅绿+翠绿+青玉）
 *  - sakura            樱花（粉白+樱粉+玫瑰）
 *  - dusk              薄暮（淡紫+薰衣草+粉紫）
 *
 * 主题以 data-theme 属性挂到 <body>，由对应主题文件级联
 * CSS 变量。所有组件必须通过 var(--token-name) 引用颜色。
 */

import { ref, computed, watch } from 'vue'

export type ThemeId =
  | 'dark'
  | 'light'
  | 'power-blue-dark'
  | 'power-blue-light'
  | 'cyber-neon'
  | 'aurora'
  | 'sunset-gold'
  | 'crimson'
  | 'royal-purple'
  | 'cosmic'
  | 'steel'
  | 'jade'
  | 'sakura'
  | 'dusk'

export interface ThemeMeta {
  id: ThemeId
  /** 用户可读名称 */
  label: string
  /** 简短描述（hover 提示） */
  description: string
  /** 缩略色卡：主色 + 背景 + 强调色 */
  preview: {
    primary: string
    bg: string
    accent: string
  }
  /** 主题分组：classic 经典 / power 电力 / luxury 奢华 / tech 科技 / nature 自然 / romantic 浪漫 */
  group: 'classic' | 'power' | 'luxury' | 'tech' | 'nature' | 'romantic'
  /** 主题明暗（影响 Naive UI 主题切换） */
  mode: 'dark' | 'light'
}

export const THEME_LIST: ThemeMeta[] = [
  {
    id: 'dark',
    label: '经典深色',
    description: '默认深色主题，深邃静谧',
    preview: { primary: '#165DFF', bg: '#0c101c', accent: '#4080FF' },
    group: 'classic',
    mode: 'dark',
  },
  {
    id: 'light',
    label: '经典浅色',
    description: '默认浅色主题，简洁明亮',
    preview: { primary: '#2563eb', bg: '#f3f4f6', accent: '#3b82f6' },
    group: 'classic',
    mode: 'light',
  },
  {
    id: 'power-blue-dark',
    label: '电力蓝 · 深',
    description: '电网调度指挥中心风格，深海蓝 + 电光蓝',
    preview: { primary: '#1890ff', bg: '#050b18', accent: '#13c2c2' },
    group: 'power',
    mode: 'dark',
  },
  {
    id: 'power-blue-light',
    label: '电力蓝 · 浅',
    description: '日常办公风格，清澈天蓝 + 深电光蓝',
    preview: { primary: '#096dd9', bg: '#f0f5ff', accent: '#08979c' },
    group: 'power',
    mode: 'light',
  },
  {
    id: 'cyber-neon',
    label: '赛博霓虹',
    description: 'Cyberpunk 风格，紫黑 + 霓虹粉 + 霓虹青',
    preview: { primary: '#ff2a6d', bg: '#0a0118', accent: '#05d9e8' },
    group: 'tech',
    mode: 'dark',
  },
  {
    id: 'aurora',
    label: '极光之夜',
    description: '北欧极光，翠绿 + 极光紫 + 极光青',
    preview: { primary: '#00ff9d', bg: '#001a1f', accent: '#7c3aed' },
    group: 'nature',
    mode: 'dark',
  },
  {
    id: 'sunset-gold',
    label: '暮光金',
    description: '暮色玫瑰金，深紫 + 玫瑰金 + 琥珀橙',
    preview: { primary: '#fbbf24', bg: '#1a0a1f', accent: '#fb923c' },
    group: 'luxury',
    mode: 'dark',
  },
  {
    id: 'crimson',
    label: '朱红帝都',
    description: '故宫朱墙，深红 + 朱砂 + 黄金',
    preview: { primary: '#dc2626', bg: '#1f0a0a', accent: '#fbbf24' },
    group: 'luxury',
    mode: 'dark',
  },
  {
    id: 'royal-purple',
    label: '皇家紫',
    description: '皇家高贵气质，深紫 + 紫水晶 + 鎏金',
    preview: { primary: '#a855f7', bg: '#1a0a2e', accent: '#fbbf24' },
    group: 'luxury',
    mode: 'dark',
  },
  {
    id: 'cosmic',
    label: '宇宙星辰',
    description: '深空蓝 + 星光紫 + 星青，浩瀚星海',
    preview: { primary: '#6366f1', bg: '#050714', accent: '#06b6d4' },
    group: 'tech',
    mode: 'dark',
  },
  {
    id: 'steel',
    label: '工业钢铁',
    description: '工业灰 + 冷蓝 + 钢青，硬朗金属',
    preview: { primary: '#60a5fa', bg: '#18181b', accent: '#3b82f6' },
    group: 'tech',
    mode: 'dark',
  },
  {
    id: 'jade',
    label: '翡翠青玉',
    description: '浅绿 + 翠绿 + 青玉，清新自然',
    preview: { primary: '#059669', bg: '#f0fdf4', accent: '#14b8a6' },
    group: 'nature',
    mode: 'light',
  },
  {
    id: 'sakura',
    label: '樱花物语',
    description: '粉白 + 樱粉 + 玫瑰，浪漫樱花季',
    preview: { primary: '#ec4899', bg: '#fdf2f8', accent: '#f472b6' },
    group: 'romantic',
    mode: 'light',
  },
  {
    id: 'dusk',
    label: '薄暮淡紫',
    description: '淡紫 + 薰衣草 + 粉紫，柔美黄昏',
    preview: { primary: '#a78bfa', bg: '#faf5ff', accent: '#f0abfc' },
    group: 'romantic',
    mode: 'light',
  },
]

/** 全集合（用于 localStorage 校验 / FOUC 脚本等） */
export const ALL_THEME_IDS: ThemeId[] = THEME_LIST.map((t) => t.id)

export const THEME_STORAGE_KEY = 'manufacturing.theme'

/** 安全获取 localStorage 中保存的主题 */
export function readStoredTheme(): ThemeId | null {
  if (typeof window === 'undefined' || !window.localStorage) return null
  try {
    const raw = window.localStorage.getItem(THEME_STORAGE_KEY)
    if (!raw) return null
    if (ALL_THEME_IDS.includes(raw as ThemeId)) {
      return raw as ThemeId
    }
  } catch {
    /* localStorage 不可用（隐私模式） */
  }
  return null
}

/** 持久化主题到 localStorage */
export function writeStoredTheme(theme: ThemeId): void {
  if (typeof window === 'undefined' || !window.localStorage) return
  try {
    window.localStorage.setItem(THEME_STORAGE_KEY, theme)
  } catch {
    /* 写入失败（配额满 / 隐私模式）静默忽略 */
  }
}

/** 将主题 ID 归一化为 Naive UI 期望的 dark/light 二元值 */
export function isLightTheme(theme: ThemeId): boolean {
  const meta = THEME_LIST.find((t) => t.id === theme)
  return meta?.mode === 'light'
}

/** 兼容：解析任意位置上的 data-theme 字符串，提取已知的 ThemeId */
export function resolveThemeId(value: string | null | undefined): ThemeId {
  if (value && ALL_THEME_IDS.includes(value as ThemeId)) {
    return value as ThemeId
  }
  return 'dark'
}

/** 应用 data-theme 到 body，供 CSS 变量级联 */
function applyThemeToDOM(theme: ThemeId): void {
  if (typeof document === 'undefined' || !document.body) return
  document.body.dataset.theme = theme
}

/** 模块级单例：保证整个应用只有一个主题状态源 */
const currentTheme = ref<ThemeId>(readStoredTheme() ?? 'dark')

/** 初始化时把当前主题应用到 body（首屏渲染前 index.html 已内联设置过） */
if (typeof document !== 'undefined' && document.body) {
  applyThemeToDOM(currentTheme.value)
}

/** 跨标签页同步：监听 storage 事件 */
if (typeof window !== 'undefined') {
  window.addEventListener('storage', (e) => {
    if (e.key !== THEME_STORAGE_KEY || !e.newValue) return
    const next = resolveThemeId(e.newValue)
    if (next !== currentTheme.value) {
      currentTheme.value = next
    }
  })
}

/** Vue composable：返回响应式主题状态及操作方法 */
export function useTheme() {
  /** 切换主题（写入 localStorage + DOM + 派发 storage 事件以同步其他标签页） */
  function setTheme(theme: ThemeId): void {
    if (theme === currentTheme.value) return
    currentTheme.value = theme
    writeStoredTheme(theme)
    applyThemeToDOM(theme)
    if (typeof window !== 'undefined') {
      window.dispatchEvent(
        new StorageEvent('storage', {
          key: THEME_STORAGE_KEY,
          newValue: theme,
          oldValue: null,
          storageArea: window.localStorage,
        }),
      )
    }
  }

  /** 监听当前主题变化并同步 DOM（防御：模块级初始化先于 Vue 副作用） */
  watch(
    currentTheme,
    (theme) => {
      applyThemeToDOM(theme)
    },
    { flush: 'post' },
  )

  return {
    /** 当前主题 ID（响应式） */
    theme: computed(() => currentTheme.value),
    /** 是否为浅色模式（用于 Naive UI 主题切换） */
    isLight: computed(() => isLightTheme(currentTheme.value)),
    /** 当前主题的元数据 */
    meta: computed(
      () => THEME_LIST.find((t) => t.id === currentTheme.value) ?? THEME_LIST[0],
    ),
    /** 全部可用主题元数据列表（用于下拉/卡片选择器） */
    themes: THEME_LIST,
    /** 切换主题 */
    setTheme,
  }
}
