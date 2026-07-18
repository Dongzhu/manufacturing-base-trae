// @vitest-environment jsdom
import { describe, it, expect } from 'vitest'
import { h } from 'vue'
import { actionBtn, statusTag } from './render'

// Vue 3 中 h(Comp, props, () => label) 的 children 会被规范化为 slots 对象 { default: () => label }
// 这个辅助函数从 VNode children 中提取出 label 字符串
function extractLabel(children: any): string {
  if (typeof children === 'function') return children()
  if (children && typeof children === 'object' && typeof children.default === 'function') {
    return children.default()
  }
  return children as string
}

describe('utils/render.ts', () => {
  describe('actionBtn', () => {
    it('返回 VNode', () => {
      const node = actionBtn('删除')
      expect(node).toBeTruthy()
      expect(typeof node).toBe('object')
    })

    it('默认 quaternary=true', () => {
      const node = actionBtn('编辑') as any
      expect(node.props).toBeTruthy()
      expect(node.props.quaternary).toBe(true)
    })

    it('可以覆盖 quaternary=false', () => {
      const node = actionBtn('保存', { quaternary: false }) as any
      expect(node.props.quaternary).toBe(false)
    })

    it('传递其他 props', () => {
      const onClick = () => {}
      const node = actionBtn('点击', { type: 'primary', size: 'small', onClick }) as any
      expect(node.props.type).toBe('primary')
      expect(node.props.size).toBe('small')
      expect(node.props.onClick).toBe(onClick)
    })

    it('label 作为子节点', () => {
      const node = actionBtn('测试标签') as any
      expect(node.children).toBeTruthy()
      expect(extractLabel(node.children)).toBe('测试标签')
    })
  })

  describe('statusTag', () => {
    it('返回 VNode', () => {
      const node = statusTag('启用')
      expect(node).toBeTruthy()
      expect(typeof node).toBe('object')
    })

    it('传递 props', () => {
      const node = statusTag('成功', { type: 'success', size: 'small' }) as any
      expect(node.props.type).toBe('success')
      expect(node.props.size).toBe('small')
    })

    it('label 作为子节点', () => {
      const node = statusTag('已审核') as any
      expect(node.children).toBeTruthy()
      expect(extractLabel(node.children)).toBe('已审核')
    })

    it('空 props 默认创建标签', () => {
      const node = statusTag('默认') as any
      expect(node.props).toEqual({})
      expect(extractLabel(node.children)).toBe('默认')
    })
  })

  describe('渲染产物可被 h 嵌套', () => {
    it('actionBtn 可作为 h 子节点', () => {
      const parent = h('div', [actionBtn('操作1'), actionBtn('操作2')])
      expect(parent).toBeTruthy()
      expect((parent as any).children).toHaveLength(2)
    })

    it('statusTag 可作为 h 子节点', () => {
      const parent = h('div', [statusTag('状态1'), statusTag('状态2')])
      expect(parent).toBeTruthy()
      expect((parent as any).children).toHaveLength(2)
    })
  })
})
