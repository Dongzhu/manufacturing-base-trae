/**
 * shell/useContextMenu.ts
 *
 * 右键菜单 composable。
 * 提供 show(items, event) 方法，自动管理菜单位置与关闭。
 */

import { ref } from 'vue'
import type { ContextMenuItem } from '../core/types'

export function useContextMenu() {
  const visible = ref(false)
  const x = ref(0)
  const y = ref(0)
  const items = ref<ContextMenuItem[]>([])

  function show(menuItems: ContextMenuItem[], event: MouseEvent) {
    event.preventDefault()
    event.stopPropagation()
    items.value = menuItems
    x.value = event.clientX
    y.value = event.clientY
    visible.value = true
  }

  function close() {
    visible.value = false
  }

  return { visible, x, y, items, show, close }
}
