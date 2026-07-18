import { describe, expect, it, beforeEach } from 'vitest'
import { copyToClipboard, hasClipboard, pasteFromClipboard, clearClipboard } from './clipboard'
import type { VisualNode } from './types'

function makeNode(id: string, type = 'text'): VisualNode {
  return { id, type, props: { text: `内容-${id}` } } as unknown as VisualNode
}

describe('clipboard', () => {
  beforeEach(() => {
    clearClipboard()
  })

  describe('copyToClipboard', () => {
    it('复制单个节点', () => {
      copyToClipboard([makeNode('n1')])
      expect(hasClipboard()).toBe(true)
    })

    it('复制多个节点', () => {
      copyToClipboard([makeNode('n1'), makeNode('n2')])
      expect(hasClipboard()).toBe(true)
    })

    it('空数组不复制', () => {
      copyToClipboard([])
      expect(hasClipboard()).toBe(false)
    })

    it('深拷贝节点（修改原节点不影响剪贴板）', () => {
      const node = makeNode('n1')
      copyToClipboard([node])
      // 修改原节点
      node.props.text = 'modified'
      // 剪贴板中的副本不受影响
      const pasted = pasteFromClipboard()
      expect(pasted?.[0].props.text).toBe('内容-n1')
    })
  })

  describe('hasClipboard', () => {
    it('初始状态为空', () => {
      expect(hasClipboard()).toBe(false)
    })

    it('复制后非空', () => {
      copyToClipboard([makeNode('n1')])
      expect(hasClipboard()).toBe(true)
    })

    it('清空后为空', () => {
      copyToClipboard([makeNode('n1')])
      clearClipboard()
      expect(hasClipboard()).toBe(false)
    })
  })

  describe('pasteFromClipboard', () => {
    it('返回复制的节点', () => {
      copyToClipboard([makeNode('n1'), makeNode('n2')])
      const pasted = pasteFromClipboard()
      expect(pasted?.length).toBe(2)
      expect(pasted?.[0].id).toBe('n1')
      expect(pasted?.[1].id).toBe('n2')
    })

    it('空剪贴板返回 null', () => {
      expect(pasteFromClipboard()).toBeNull()
    })

    it('返回深拷贝（多次粘贴互不影响）', () => {
      copyToClipboard([makeNode('n1')])
      const first = pasteFromClipboard()
      const second = pasteFromClipboard()
      expect(first?.[0].id).toBe('n1')
      expect(second?.[0].id).toBe('n1')
      // 修改第一次粘贴的副本不影响第二次
      if (first) first[0].props.text = 'modified'
      expect(second?.[0].props.text).toBe('内容-n1')
    })
  })

  describe('clearClipboard', () => {
    it('清空剪贴板', () => {
      copyToClipboard([makeNode('n1')])
      clearClipboard()
      expect(hasClipboard()).toBe(false)
      expect(pasteFromClipboard()).toBeNull()
    })

    it('多次清空不报错', () => {
      clearClipboard()
      clearClipboard()
      expect(hasClipboard()).toBe(false)
    })
  })
})
