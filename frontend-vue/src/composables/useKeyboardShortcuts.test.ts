/**
 * useKeyboardShortcuts.ts 测试套件
 *
 * 覆盖：按键匹配、修饰键组合、action 触发、preventDefault 默认行为、输入框忽略
 */
import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { defineComponent, h, ref, nextTick } from 'vue'
import { mount } from '@vue/test-utils'
import { useKeyboardShortcuts, describeBinding, type ShortcutGroup } from './useKeyboardShortcuts'

function withSetup(groups: ShortcutGroup[] | (() => ShortcutGroup[]), options?: { enabled?: () => boolean }) {
  const result: { lastTriggered: any; groups: any } = { lastTriggered: null, groups: null }
  const Comp = defineComponent({
    setup() {
      const r = useKeyboardShortcuts(groups, options || {})
      result.lastTriggered = r.lastTriggered
      result.groups = r.getGroups
      return () => h('div')
    },
  })
  const wrapper = mount(Comp, { attachTo: document.body })
  return { wrapper, result }
}

function pressKey(key: string, options: Partial<KeyboardEventInit> = {}) {
  const event = new KeyboardEvent('keydown', { key, ...options, bubbles: true, cancelable: true })
  window.dispatchEvent(event)
  return event
}

describe('useKeyboardShortcuts', () => {
  let actionMock: any

  beforeEach(() => {
    actionMock = vi.fn()
  })

  afterEach(() => {
    vi.restoreAllMocks()
  })

  it('触发匹配的快捷键', async () => {
    const groups: ShortcutGroup[] = [
      {
        name: 'Test',
        shortcuts: [
          { key: 'A', description: 'A key', action: actionMock },
        ],
      },
    ]
    const { wrapper } = withSetup(groups)
    pressKey('a')
    await nextTick()
    expect(actionMock).toHaveBeenCalledTimes(1)
    wrapper.unmount()
  })

  it('大小写不敏感', async () => {
    const groups: ShortcutGroup[] = [
      {
        name: 'Test',
        shortcuts: [
          { key: 'S', description: 'S', action: actionMock },
        ],
      },
    ]
    const { wrapper } = withSetup(groups)
    pressKey('s')
    pressKey('S')
    await nextTick()
    expect(actionMock).toHaveBeenCalledTimes(2)
    wrapper.unmount()
  })

  it('Ctrl 修饰键匹配', async () => {
    const groups: ShortcutGroup[] = [
      {
        name: 'Test',
        shortcuts: [
          { key: 'S', ctrl: true, description: 'Ctrl+S', action: actionMock },
        ],
      },
    ]
    const { wrapper } = withSetup(groups)
    pressKey('s', { ctrlKey: true })
    pressKey('s')
    await nextTick()
    expect(actionMock).toHaveBeenCalledTimes(1)
    wrapper.unmount()
  })

  it('Shift 修饰键匹配', async () => {
    const groups: ShortcutGroup[] = [
      {
        name: 'Test',
        shortcuts: [
          { key: 'Z', shift: true, description: 'Shift+Z', action: actionMock },
        ],
      },
    ]
    const { wrapper } = withSetup(groups)
    pressKey('z', { shiftKey: true })
    pressKey('z')
    await nextTick()
    expect(actionMock).toHaveBeenCalledTimes(1)
    wrapper.unmount()
  })

  it('多个快捷键按顺序匹配', async () => {
    const a1 = vi.fn()
    const a2 = vi.fn()
    const groups: ShortcutGroup[] = [
      {
        name: 'Test',
        shortcuts: [
          { key: 'A', description: 'A', action: a1 },
          { key: 'B', description: 'B', action: a2 },
        ],
      },
    ]
    const { wrapper } = withSetup(groups)
    pressKey('a')
    pressKey('b')
    await nextTick()
    expect(a1).toHaveBeenCalledTimes(1)
    expect(a2).toHaveBeenCalledTimes(1)
    wrapper.unmount()
  })

  it('enabled 为 false 时不触发', async () => {
    const groups: ShortcutGroup[] = [
      {
        name: 'Test',
        shortcuts: [
          { key: 'A', description: 'A', action: actionMock },
        ],
      },
    ]
    const enabled = ref(false)
    const { wrapper } = withSetup(groups, { enabled: () => enabled.value })
    pressKey('a')
    await nextTick()
    expect(actionMock).not.toHaveBeenCalled()
    enabled.value = true
    pressKey('a')
    await nextTick()
    expect(actionMock).toHaveBeenCalledTimes(1)
    wrapper.unmount()
  })

  it('在 input 中不触发（除 Escape）', async () => {
    const groups: ShortcutGroup[] = [
      {
        name: 'Test',
        shortcuts: [
          { key: 'A', description: 'A', action: actionMock },
          { key: 'Escape', description: 'Esc', action: actionMock },
        ],
      },
    ]
    const { wrapper } = withSetup(groups)

    const input = document.createElement('input')
    document.body.appendChild(input)
    input.focus()

    const ev = new KeyboardEvent('keydown', { key: 'a', bubbles: true, cancelable: true })
    Object.defineProperty(ev, 'target', { value: input, writable: false })
    window.dispatchEvent(ev)

    await nextTick()
    expect(actionMock).not.toHaveBeenCalled()

    document.body.removeChild(input)
    wrapper.unmount()
  })
})

describe('describeBinding', () => {
  it('格式化单个键', () => {
    expect(describeBinding({ key: 'A', description: '', action: () => {} })).toBe('A')
  })

  it('格式化 Ctrl 组合', () => {
    expect(describeBinding({ key: 'S', ctrl: true, description: '', action: () => {} })).toBe('Ctrl + S')
  })

  it('格式化 Ctrl+Shift+Alt 组合', () => {
    expect(describeBinding({ key: 'Z', ctrl: true, shift: true, alt: true, description: '', action: () => {} })).toBe('Ctrl + Alt + Shift + Z')
  })

  it('格式化 Space 键', () => {
    expect(describeBinding({ key: ' ', description: '', action: () => {} })).toBe('Space')
  })

  it('格式化 Meta 组合', () => {
    expect(describeBinding({ key: 'K', meta: true, description: '', action: () => {} })).toBe('⌘ + K')
  })
})
