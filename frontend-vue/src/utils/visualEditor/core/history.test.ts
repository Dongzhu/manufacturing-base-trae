import { describe, expect, it } from 'vitest'
import { History } from './history'
import type { Command, Patch } from './types'

describe('History', () => {
  it('初始状态为空', () => {
    const history = new History()
    expect(history.canUndo()).toBe(false)
    expect(history.canRedo()).toBe(false)
    expect(history.currentLabel()).toBeNull()
  })

  describe('push', () => {
    it('入栈命令后可以撤销', () => {
      const history = new History()
      const cmd: Command = {
        id: 'cmd1',
        label: '测试命令',
        patches: [{ op: 'add', path: '/nodes/test', value: { id: 'test' } }],
      }
      history.push(cmd)
      expect(history.canUndo()).toBe(true)
      expect(history.canRedo()).toBe(false)
      expect(history.currentLabel()).toBe('测试命令')
    })

    it('连续入栈多个命令', () => {
      const history = new History()
      history.push({ id: 'c1', label: 'cmd1', patches: [] })
      history.push({ id: 'c2', label: 'cmd2', patches: [] })
      history.push({ id: 'c3', label: 'cmd3', patches: [] })
      expect(history.canUndo()).toBe(true)
      expect(history.currentLabel()).toBe('cmd3')
    })

    it('入栈后丢弃 redo 链', () => {
      const history = new History()
      history.push({ id: 'c1', label: 'cmd1', patches: [] })
      history.push({ id: 'c2', label: 'cmd2', patches: [] })
      history.undo()
      expect(history.currentLabel()).toBe('cmd1')
      expect(history.canRedo()).toBe(true)
      history.push({ id: 'c3', label: 'cmd3', patches: [] })
      expect(history.canRedo()).toBe(false)
      expect(history.currentLabel()).toBe('cmd3')
    })
  })

  describe('undo', () => {
    it('撤销返回 patches', () => {
      const history = new History()
      const patches: Patch[] = [
        { op: 'add', path: '/nodes/test', value: { id: 'test' } },
      ]
      history.push({ id: 'c1', label: 'add', patches })
      const undone = history.undo()
      expect(undone).toEqual(patches)
    })

    it('空栈撤销返回 null', () => {
      const history = new History()
      expect(history.undo()).toBeNull()
    })

    it('连续撤销', () => {
      const history = new History()
      history.push({ id: 'c1', label: 'cmd1', patches: [{ op: 'add', path: '/1', value: 1 }] })
      history.push({ id: 'c2', label: 'cmd2', patches: [{ op: 'add', path: '/2', value: 2 }] })
      history.push({ id: 'c3', label: 'cmd3', patches: [{ op: 'add', path: '/3', value: 3 }] })
      
      expect(history.currentLabel()).toBe('cmd3')
      history.undo()
      expect(history.currentLabel()).toBe('cmd2')
      history.undo()
      expect(history.currentLabel()).toBe('cmd1')
      history.undo()
      expect(history.currentLabel()).toBeNull()
      expect(history.canUndo()).toBe(false)
    })
  })

  describe('redo', () => {
    it('重做返回 patches', () => {
      const history = new History()
      const patches: Patch[] = [
        { op: 'add', path: '/nodes/test', value: { id: 'test' } },
      ]
      history.push({ id: 'c1', label: 'add', patches })
      history.undo()
      const redone = history.redo()
      expect(redone).toEqual(patches)
    })

    it('无 redo 链时返回 null', () => {
      const history = new History()
      expect(history.redo()).toBeNull()
      
      history.push({ id: 'c1', label: 'cmd1', patches: [] })
      expect(history.redo()).toBeNull()
    })

    it('连续重做', () => {
      const history = new History()
      history.push({ id: 'c1', label: 'cmd1', patches: [] })
      history.push({ id: 'c2', label: 'cmd2', patches: [] })
      history.push({ id: 'c3', label: 'cmd3', patches: [] })
      
      history.undo()
      history.undo()
      history.undo()
      
      expect(history.canRedo()).toBe(true)
      history.redo()
      expect(history.currentLabel()).toBe('cmd1')
      history.redo()
      expect(history.currentLabel()).toBe('cmd2')
      history.redo()
      expect(history.currentLabel()).toBe('cmd3')
      expect(history.canRedo()).toBe(false)
    })
  })

  describe('canUndo', () => {
    it('有命令时返回 true', () => {
      const history = new History()
      history.push({ id: 'c1', label: 'cmd1', patches: [] })
      expect(history.canUndo()).toBe(true)
    })

    it('无命令时返回 false', () => {
      const history = new History()
      expect(history.canUndo()).toBe(false)
    })

    it('撤销完所有命令后返回 false', () => {
      const history = new History()
      history.push({ id: 'c1', label: 'cmd1', patches: [] })
      history.undo()
      expect(history.canUndo()).toBe(false)
    })
  })

  describe('canRedo', () => {
    it('有 redo 链时返回 true', () => {
      const history = new History()
      history.push({ id: 'c1', label: 'cmd1', patches: [] })
      history.undo()
      expect(history.canRedo()).toBe(true)
    })

    it('无 redo 链时返回 false', () => {
      const history = new History()
      expect(history.canRedo()).toBe(false)
    })

    it('重做完所有命令后返回 false', () => {
      const history = new History()
      history.push({ id: 'c1', label: 'cmd1', patches: [] })
      history.undo()
      history.redo()
      expect(history.canRedo()).toBe(false)
    })
  })

  describe('currentLabel', () => {
    it('返回当前命令标签', () => {
      const history = new History()
      history.push({ id: 'c1', label: '添加节点', patches: [] })
      expect(history.currentLabel()).toBe('添加节点')
    })

    it('空栈返回 null', () => {
      const history = new History()
      expect(history.currentLabel()).toBeNull()
    })

    it('撤销后返回上一个命令标签', () => {
      const history = new History()
      history.push({ id: 'c1', label: 'cmd1', patches: [] })
      history.push({ id: 'c2', label: 'cmd2', patches: [] })
      history.undo()
      expect(history.currentLabel()).toBe('cmd1')
    })
  })

  describe('clear', () => {
    it('清空历史记录', () => {
      const history = new History()
      history.push({ id: 'c1', label: 'cmd1', patches: [] })
      history.push({ id: 'c2', label: 'cmd2', patches: [] })
      history.clear()
      expect(history.canUndo()).toBe(false)
      expect(history.canRedo()).toBe(false)
      expect(history.currentLabel()).toBeNull()
    })
  })

  describe('getHistory', () => {
    it('返回历史快照', () => {
      const history = new History()
      history.push({ id: 'c1', label: 'cmd1', patches: [] })
      history.push({ id: 'c2', label: 'cmd2', patches: [] })
      
      const snapshot = history.getHistory()
      expect(snapshot.commands).toHaveLength(2)
      expect(snapshot.commands[0].label).toBe('cmd1')
      expect(snapshot.commands[1].label).toBe('cmd2')
      expect(snapshot.index).toBe(1)
    })

    it('返回的是副本', () => {
      const history = new History()
      history.push({ id: 'c1', label: 'cmd1', patches: [] })
      
      const snapshot = history.getHistory()
      snapshot.commands.push({ id: 'fake', label: 'fake', patches: [] })
      
      const newSnapshot = history.getHistory()
      expect(newSnapshot.commands).toHaveLength(1)
    })
  })

  describe('最大长度限制', () => {
    it('超过最大长度时移除最早的命令', () => {
      const history = new History()
      for (let i = 0; i < 105; i++) {
        history.push({ id: `c${i}`, label: `cmd${i}`, patches: [] })
      }
      const snapshot = history.getHistory()
      expect(snapshot.commands).toHaveLength(100)
    })
  })
})