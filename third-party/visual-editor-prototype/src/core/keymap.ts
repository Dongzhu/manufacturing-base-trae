/**
 * core/keymap.ts
 *
 * 快捷键处理。
 * 参考 ProseMirror keymap / TipTap addKeyboardShortcuts。
 *
 * 格式：'mod+b'（mod = Ctrl/Cmd）、'shift+arrowup'、'alt+1'
 */

import type { EditorContext } from './types'
import { registry } from './registry'

const MOD = typeof navigator !== 'undefined' && /Mac/.test(navigator.platform) ? 'metaKey' : 'ctrlKey'

/** 解析快捷键事件 */
export function matchShortcut(event: KeyboardEvent, shortcut: string): boolean {
  const parts = shortcut.toLowerCase().split('+')
  const key = parts[parts.length - 1]
  const needMod = parts.includes('mod')
  const needShift = parts.includes('shift')
  const needAlt = parts.includes('alt')

  const eventKey = event.key.toLowerCase()
  // 处理特殊键
  const keyMap: Record<string, string> = {
    arrowup: 'arrowup',
    arrowdown: 'arrowdown',
    arrowleft: 'arrowleft',
    arrowright: 'arrowright',
    enter: 'enter',
    escape: 'escape',
    delete: 'delete',
    backspace: 'backspace',
    space: ' ',
  }
  const expectedKey = keyMap[key] || key

  if (eventKey !== expectedKey && eventKey !== key) return false
  if (needMod && !event[MOD]) return false
  if (needShift && !event.shiftKey) return false
  if (needAlt && !event.altKey) return false
  if (!needMod && !needShift && !needAlt) {
    // 单键快捷键（如方向键）需要无修饰符
    if (event[MOD] || event.shiftKey || event.altKey) return false
  }
  return true
}

/** 全局快捷键处理 */
export function handleKeydown(event: KeyboardEvent, ctx: EditorContext) {
  const keymap = registry.getKeymap()
  for (const [shortcut, command] of Object.entries(keymap)) {
    if (matchShortcut(event, shortcut)) {
      event.preventDefault()
      ctx.exec(command)
      return true
    }
  }
  return false
}
