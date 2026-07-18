import { h } from 'vue'
import { NButton, NTag, type ButtonProps, type TagProps } from 'naive-ui'

type ActionBtnProps = Partial<ButtonProps> & { onClick?: () => void }

/** 表格操作列按钮（默认 quaternary，中等尺寸） */
export function actionBtn(label: string, props: ActionBtnProps = {}) {
  const { quaternary = true, ...rest } = props
  return h(NButton, { quaternary, ...rest }, () => label)
}

/** 表格状态标签 */
export function statusTag(label: string, props: TagProps = {}) {
  return h(NTag, props, () => label)
}
