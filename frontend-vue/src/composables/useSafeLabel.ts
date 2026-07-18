/**
 * useSafeLabel - 单行 label 渲染 composable
 *
 * 背景（来自 project_memory 硬约束）：
 *  - 所有树选择器、下拉、弹窗等 UI 元素必须在单行内完整展示核心数据
 *  - 长文本应 ellipsis 截断，title 兜底显示完整内容
 *
 * 用法：
 *  - NSelect  :const opts = useSelectLabels(items, (x) => x.name)
 *  - NTree    :const render = useTreeLabelRenderer()
 *  - NPopover :同上
 *  - NTag 标题:用 renderSingleLine(text, className) 返回 h('span',...)
 */
import { h, type VNode } from 'vue'

/** 单行 label 类名（CSS 注入到全局） */
export const SAFE_LABEL_CLASS = 'safe-label'

/** ellipsis+title 渲染器的 props 类型 */
export interface SafeLabelProps {
  text?: string | number | null | undefined
  className?: string
  /** 是否为树/下拉 label 场景（默认 true，应用单行样式） */
  singleLine?: boolean
}

/**
 * 通用单行 label 渲染工厂
 * 返回一个 (option) => VNode 风格的渲染函数，传入任意对象，自动取 text 字段并以 ellipsis 形式渲染
 */
export function useSafeLabel() {
  /** 创建一个 NSelect/NTree/NPopover 的 render-label 函数 */
  function makeRenderLabel<T>(
    getText: (option: T) => string | number | null | undefined,
    extraClass?: string,
  ): (option: T) => VNode {
    return (option: T) => {
      const raw = getText(option)
      const text = raw == null ? '' : String(raw)
      return h(
        'span',
        {
          class: [SAFE_LABEL_CLASS, extraClass].filter(Boolean).join(' '),
          title: text,
        },
        text || '—',
      )
    }
  }

  /** 直接传入 text 字符串，渲染为单行 ellipsis span */
  function renderSingleLine(text: unknown, className = SAFE_LABEL_CLASS): VNode {
    const safe = text == null ? '' : String(text)
    return h(
      'span',
      {
        class: [className, SAFE_LABEL_CLASS].filter(Boolean).join(' '),
        title: safe,
      },
      safe || '—',
    )
  }

  return {
    /** 用于 NSelect / NTree / NPopover 内部 label 渲染 */
    makeRenderLabel,
    /** 用于表格列 render 函数返回 span */
    renderSingleLine,
  }
}

/**
 * NSelect 通用 render-label 工厂（从 option.label 提取）
 * - 适用于 [{ label, value }] 结构的 options
 */
export function useSelectLabel() {
  return useSafeLabel().makeRenderLabel<{ label?: string | number | null }>(
    (o) => o.label,
  )
}

/**
 * NTree 通用 render-label 工厂（从 option.label 提取）
 * - 接收 NTree 的 RenderTreePart props 风格，自动取 option.label
 */
export function useTreeLabel() {
  return (props: { option?: { label?: string | number | null } }) => {
    const raw = props.option?.label
    const text = raw == null ? '' : String(raw)
    return h(
      'span',
      {
        class: SAFE_LABEL_CLASS,
        title: text,
      },
      text || '—',
    )
  }
}

/** 默认 class 名（方便复用） */
export { SAFE_LABEL_CLASS as default }
