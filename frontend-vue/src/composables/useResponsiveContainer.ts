/**
 * useResponsiveContainer - 响应式容器 composable
 *
 * 背景（来自 project_memory 硬约束）：
 *  - 严格避免 iframe 布局，使用响应式设计
 *  - 所有容器（Modal/Drawer/Form）需在单行内显示核心数据
 *  - 重要字段宽度优先展示，避免内容重叠
 *
 * 用途：
 *  - Modal/Drawer 宽度根据屏幕尺寸自动选择合适宽度
 *  - 容器内关键信息容器：narrow/standard/wide 三档
 *  - 防止容器在大屏过小、小屏溢出
 */
import { computed, type ComputedRef } from 'vue'
import { useBreakpoints } from '@/composables/useBreakpoints'

/** 容器尺寸档位 */
export type ContainerSize = 'narrow' | 'standard' | 'wide' | 'full'

export interface ContainerWidthMap {
  /** 窄屏（手机） */
  narrow: number
  /** 标准（平板/笔记本） */
  standard: number
  /** 宽屏（桌面） */
  wide: number
  /** 全屏（< 600px 时取此值） */
  full: number
}

const DEFAULT_WIDTH_MAP: ContainerWidthMap = {
  narrow: 320,
  standard: 520,
  wide: 720,
  full: 96, // 百分比形式
}

export interface UseResponsiveContainerOptions {
  /** 自定义各档宽度 */
  widths?: Partial<ContainerWidthMap>
  /** 强制使用 full 模式（覆盖断点） */
  forceFull?: boolean
}

export function useResponsiveContainer(options: UseResponsiveContainerOptions = {}) {
  const { isMobile, isTablet, isDesktop } = useBreakpoints()
  const widths: ContainerWidthMap = { ...DEFAULT_WIDTH_MAP, ...(options.widths ?? {}) }

  /**
   * 解析容器尺寸 → 像素或百分比值
   * @param size 容器档位
   */
  function resolveWidth(size: ContainerSize = 'standard'): string {
    if (options.forceFull) return `${widths.full}%`
    // 注意：useBreakpoints 中 mobile 包含 tablet 区间（≤1023px）
    // 因此先检查 tablet（更窄的窗口），再降级到 mobile
    if (isTablet.value) {
      // 平板：narrow→narrow / standard→narrow / wide→standard / full→full
      if (size === 'wide') return `${widths.standard}px`
      if (size === 'standard') return `${widths.narrow}px`
      return `${widths.narrow}px`
    }
    if (isMobile.value) {
      return `${widths.full}%`
    }
    // 桌面
    return `${widths[size]}px`
  }

  /**
   * 给 Naive UI NModal preset="card" 用的 style.width 字符串
   * @example :style="{ width: modalWidth('wide') }"
   */
  const modalWidth = (size: ContainerSize = 'standard'): string => resolveWidth(size)

  /**
   * 给 NDrawer 用的 width 数字（像素）
   * 移动端 drawer 通常 100% 宽
   */
  const drawerWidth = (size: ContainerSize = 'wide'): number | string => {
    if (isMobile.value) return '100%'
    return resolveWidth(size)
  }

  /**
   * Form 容器最大宽度：防止在宽屏上拉得过宽难以阅读
   */
  const formMaxWidth: ComputedRef<string> = computed(() => {
    if (isMobile.value) return '100%'
    if (isTablet.value) return `${widths.standard}px`
    return `${widths.wide}px`
  })

  return {
    isMobile,
    isTablet,
    isDesktop,
    resolveWidth,
    modalWidth,
    drawerWidth,
    formMaxWidth,
  }
}

/** 预置常用尺寸 */
export const COMMON_WIDTHS = {
  /** 单列表单/简单确认 */
  FORM_NARROW: 'narrow' as const,
  /** 标准表单 */
  FORM_STANDARD: 'standard' as const,
  /** 复杂表单/详情 */
  FORM_WIDE: 'wide' as const,
}
