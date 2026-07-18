import { onMounted, onUnmounted, ref } from 'vue'

export interface ShortcutBinding {
  key: string
  ctrl?: boolean
  shift?: boolean
  alt?: boolean
  meta?: boolean
  description: string
  action: (e: KeyboardEvent) => void
  preventDefault?: boolean
  scope?: string
}

export interface ShortcutGroup {
  name: string
  shortcuts: ShortcutBinding[]
}

function normalizeKey(e: KeyboardEvent): string {
  const key = e.key
  if (key === ' ') return 'Space'
  return key.length === 1 ? key.toUpperCase() : key
}

function matchesBinding(e: KeyboardEvent, binding: ShortcutBinding): boolean {
  if (normalizeKey(e) !== binding.key) return false
  if (!!binding.ctrl !== e.ctrlKey) return false
  if (!!binding.shift !== e.shiftKey) return false
  if (!!binding.alt !== e.altKey) return false
  if (binding.meta !== undefined && !!binding.meta !== e.metaKey) return false
  return true
}

export function useKeyboardShortcuts(groups: ShortcutGroup[] | (() => ShortcutGroup[]), options: { enabled?: () => boolean } = {}) {
  const lastTriggered = ref<{ key: string; ts: number } | null>(null)

  function getGroups(): ShortcutGroup[] {
    return typeof groups === 'function' ? groups() : groups
  }

  function handleKeydown(e: KeyboardEvent) {
    if (options.enabled && !options.enabled()) return
    const target = e.target as HTMLElement | null
    if (target) {
      const tag = target.tagName
      if (tag === 'INPUT' || tag === 'TEXTAREA' || target.isContentEditable) {
        if (e.key === 'Escape') {
          target.blur()
        }
        return
      }
    }
    const list = getGroups()
    for (const group of list) {
      for (const sc of group.shortcuts) {
        if (matchesBinding(e, sc)) {
          if (sc.preventDefault !== false) {
            e.preventDefault()
            e.stopPropagation()
          }
          sc.action(e)
          lastTriggered.value = { key: sc.key, ts: Date.now() }
          return
        }
      }
    }
  }

  onMounted(() => {
    if (typeof window === 'undefined') return
    window.addEventListener('keydown', handleKeydown)
  })

  onUnmounted(() => {
    if (typeof window === 'undefined') return
    window.removeEventListener('keydown', handleKeydown)
  })

  function getGroupsList(): ShortcutGroup[] {
    return getGroups()
  }

  return {
    lastTriggered,
    getGroups: getGroupsList,
  }
}

export function describeBinding(binding: ShortcutBinding): string {
  const parts: string[] = []
  if (binding.ctrl) parts.push('Ctrl')
  if (binding.meta) parts.push('⌘')
  if (binding.alt) parts.push('Alt')
  if (binding.shift) parts.push('Shift')
  const k = binding.key
  parts.push(k === ' ' ? 'Space' : k)
  return parts.join(' + ')
}
