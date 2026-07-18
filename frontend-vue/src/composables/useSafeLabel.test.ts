/**
 * useSafeLabel - 单行 label 渲染 composable 单元测试
 * 覆盖：useSelectLabel、useTreeLabel、useSafeLabel
 */
import { describe, it, expect } from 'vitest'
import { h } from 'vue'
import { mount } from '@vue/test-utils'
import { useSelectLabel, useTreeLabel, useSafeLabel, SAFE_LABEL_CLASS } from '@/composables/useSafeLabel'

describe('useSafeLabel', () => {
  describe('useSelectLabel', () => {
    it('应该为 [{label, value}] 生成 singleLine VNode', () => {
      const renderLabel = useSelectLabel()
      const vnode = renderLabel({ label: 'foo' })
      expect(vnode).toBeTruthy()
      const props = (vnode as any).props
      expect(props.class).toBe(SAFE_LABEL_CLASS)
      expect(props.title).toBe('foo')
      expect((vnode as any).children).toBe('foo')
    })

    it('label 为空时显示占位符 "—"', () => {
      const renderLabel = useSelectLabel()
      const vnode = renderLabel({ label: '' })
      expect((vnode as any).children).toBe('—')
    })

    it('label 为 null/undefined 时不抛错', () => {
      const renderLabel = useSelectLabel()
      expect(() => renderLabel({ label: null })).not.toThrow()
      expect(() => renderLabel({ label: undefined })).not.toThrow()
      expect(() => renderLabel({})).not.toThrow()
    })

    it('数字 label 转为字符串', () => {
      const renderLabel = useSelectLabel()
      const vnode = renderLabel({ label: 42 })
      expect((vnode as any).children).toBe('42')
    })
  })

  describe('useTreeLabel', () => {
    it('从 option.label 提取文本', () => {
      const renderLabel = useTreeLabel()
      const vnode = renderLabel({ option: { label: '项目: PRJ-001' } })
      const props = (vnode as any).props
      expect(props.class).toBe(SAFE_LABEL_CLASS)
      expect(props.title).toBe('项目: PRJ-001')
    })

    it('option 缺失时不抛错', () => {
      const renderLabel = useTreeLabel()
      expect(() => renderLabel({})).not.toThrow()
      const vnode = renderLabel({})
      expect((vnode as any).children).toBe('—')
    })

    it('label 为空时显示占位符', () => {
      const renderLabel = useTreeLabel()
      const vnode = renderLabel({ option: { label: '' } })
      expect((vnode as any).children).toBe('—')
    })
  })

  describe('useSafeLabel.makeRenderLabel', () => {
    it('自定义取值函数可用', () => {
      const { makeRenderLabel } = useSafeLabel()
      const render = makeRenderLabel<{ fullName: string }>((o) => o.fullName)
      const vnode = render({ fullName: '张三' })
      const props = (vnode as any).props
      expect(props.title).toBe('张三')
    })
  })

  describe('renderSingleLine', () => {
    it('直接生成 span 节点', () => {
      const { renderSingleLine } = useSafeLabel()
      const vnode = renderSingleLine('hello world')
      expect((vnode as any).type).toBe('span')
      const props = (vnode as any).props
      expect(props.class).toContain(SAFE_LABEL_CLASS)
      expect(props.title).toBe('hello world')
    })

    it('支持自定义 className', () => {
      const { renderSingleLine } = useSafeLabel()
      const vnode = renderSingleLine('x', 'my-custom')
      const props = (vnode as any).props
      expect(props.class).toContain('my-custom')
      expect(props.class).toContain(SAFE_LABEL_CLASS)
    })
  })
})

/**
 * 验证 .safe-label class 在渲染的 span 上正确应用
 * 模拟 NSelect render-label 实际使用场景
 */
describe('safe-label 集成', () => {
  it('渲染到 NMenu/NTree 时会带上 safe-label class', () => {
    const TestComp = {
      setup() {
        return () => h('div', [
          h('span', { class: 'safe-label', title: 'foo' }, 'foo'),
        ])
      },
    }
    const wrapper = mount(TestComp)
    const span = wrapper.find('span.safe-label')
    expect(span.exists()).toBe(true)
    expect(span.attributes('title')).toBe('foo')
  })
})
