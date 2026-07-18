import { describe, expect, it, vi } from 'vitest'
import { matchShortcut, handleKeydown } from './keymap'

// Mock registry
vi.mock('./registry', () => ({
  registry: {
    getKeymap: vi.fn(() => ({
      'mod+b': 'bold',
      'mod+i': 'italic',
      'mod+s': 'save',
      'shift+arrowup': 'select-up',
      'escape': 'cancel',
    })),
  },
}))

function makeEvent(overrides: Partial<KeyboardEvent> = {}): KeyboardEvent {
  return {
    key: 'b',
    ctrlKey: false,
    metaKey: false,
    shiftKey: false,
    altKey: false,
    preventDefault: vi.fn(),
    ...overrides,
  } as unknown as KeyboardEvent
}

describe('keymap', () => {
  describe('matchShortcut', () => {
    it('匹配 mod+b（Ctrl+B）', () => {
      const event = makeEvent({ key: 'b', ctrlKey: true })
      expect(matchShortcut(event, 'mod+b')).toBe(true)
    })

    it('不匹配缺少 mod 的快捷键', () => {
      const event = makeEvent({ key: 'b', ctrlKey: false })
      expect(matchShortcut(event, 'mod+b')).toBe(false)
    })

    it('匹配 shift+arrowup', () => {
      const event = makeEvent({ key: 'ArrowUp', shiftKey: true })
      expect(matchShortcut(event, 'shift+arrowup')).toBe(true)
    })

    it('不匹配缺少 shift 的快捷键', () => {
      const event = makeEvent({ key: 'ArrowUp', shiftKey: false })
      expect(matchShortcut(event, 'shift+arrowup')).toBe(false)
    })

    it('匹配 escape（单键无修饰符）', () => {
      const event = makeEvent({ key: 'Escape' })
      expect(matchShortcut(event, 'escape')).toBe(true)
    })

    it('单键快捷键有修饰符时不匹配', () => {
      const event = makeEvent({ key: 'Escape', ctrlKey: true })
      expect(matchShortcut(event, 'escape')).toBe(false)
    })

    it('匹配 alt+1', () => {
      const event = makeEvent({ key: '1', altKey: true })
      expect(matchShortcut(event, 'alt+1')).toBe(true)
    })

    it('不匹配错误的键', () => {
      const event = makeEvent({ key: 'c', ctrlKey: true })
      expect(matchShortcut(event, 'mod+b')).toBe(false)
    })

    it('匹配 mod+shift+b（组合快捷键）', () => {
      const event = makeEvent({ key: 'b', ctrlKey: true, shiftKey: true })
      expect(matchShortcut(event, 'mod+shift+b')).toBe(true)
    })

    it('匹配 enter 键', () => {
      const event = makeEvent({ key: 'Enter' })
      expect(matchShortcut(event, 'enter')).toBe(true)
    })

    it('匹配 delete 键', () => {
      const event = makeEvent({ key: 'Delete' })
      expect(matchShortcut(event, 'delete')).toBe(true)
    })

    it('匹配 backspace 键', () => {
      const event = makeEvent({ key: 'Backspace' })
      expect(matchShortcut(event, 'backspace')).toBe(true)
    })

    it('匹配方向键', () => {
      expect(matchShortcut(makeEvent({ key: 'ArrowDown' }), 'arrowdown')).toBe(true)
      expect(matchShortcut(makeEvent({ key: 'ArrowLeft' }), 'arrowleft')).toBe(true)
      expect(matchShortcut(makeEvent({ key: 'ArrowRight' }), 'arrowright')).toBe(true)
    })
  })

  describe('handleKeydown', () => {
    function makeCtx() {
      return {
        exec: vi.fn(),
      }
    }

    it('匹配快捷键时执行命令', () => {
      const ctx = makeCtx()
      const event = makeEvent({ key: 'b', ctrlKey: true })
      const result = handleKeydown(event, ctx as any)
      expect(result).toBe(true)
      expect(ctx.exec).toHaveBeenCalledWith('bold')
      expect(event.preventDefault).toHaveBeenCalled()
    })

    it('匹配 italic 命令', () => {
      const ctx = makeCtx()
      const event = makeEvent({ key: 'i', ctrlKey: true })
      handleKeydown(event, ctx as any)
      expect(ctx.exec).toHaveBeenCalledWith('italic')
    })

    it('匹配 save 命令', () => {
      const ctx = makeCtx()
      const event = makeEvent({ key: 's', ctrlKey: true })
      handleKeydown(event, ctx as any)
      expect(ctx.exec).toHaveBeenCalledWith('save')
    })

    it('匹配 escape 命令', () => {
      const ctx = makeCtx()
      const event = makeEvent({ key: 'Escape' })
      handleKeydown(event, ctx as any)
      expect(ctx.exec).toHaveBeenCalledWith('cancel')
    })

    it('无匹配快捷键时返回 false', () => {
      const ctx = makeCtx()
      const event = makeEvent({ key: 'x', ctrlKey: true })
      const result = handleKeydown(event, ctx as any)
      expect(result).toBe(false)
      expect(ctx.exec).not.toHaveBeenCalled()
    })

    it('无匹配时不调用 preventDefault', () => {
      const ctx = makeCtx()
      const event = makeEvent({ key: 'x', ctrlKey: true })
      handleKeydown(event, ctx as any)
      expect(event.preventDefault).not.toHaveBeenCalled()
    })
  })
})
