import { describe, it, expect } from 'vitest'
import EmptyHint from './EmptyHint.vue'
import { mountWithPlugins } from '@/test-utils'

describe('EmptyHint', () => {
  it('渲染默认 title「暂无数据」', () => {
    const wrapper = mountWithPlugins(EmptyHint)
    expect(wrapper.text()).toContain('暂无数据')
  })

  it('渲染自定义 title', () => {
    const wrapper = mountWithPlugins(EmptyHint, {
      props: { title: '暂无项目' },
    })
    expect(wrapper.text()).toContain('暂无项目')
  })

  it('渲染 description 段落', () => {
    const wrapper = mountWithPlugins(EmptyHint, {
      props: { title: '空', description: '请先创建项目' },
    })
    expect(wrapper.text()).toContain('请先创建项目')
  })

  it('actionLabel 渲染按钮并触发 action 事件', async () => {
    const wrapper = mountWithPlugins(EmptyHint, {
      props: { actionLabel: '新建' },
    })
    const btn = wrapper.find('button')
    expect(btn.exists()).toBe(true)
    await btn.trigger('click')
    expect(wrapper.findComponent(EmptyHint).emitted('action')).toHaveLength(1)
  })

  it('compact 模式应用 empty-hint--compact 类', () => {
    const wrapper = mountWithPlugins(EmptyHint, {
      props: { compact: true },
    })
    expect(wrapper.classes()).toContain('empty-hint--compact')
  })

  it('非 compact 模式应用 glass-card 类', () => {
    const wrapper = mountWithPlugins(EmptyHint, {
      props: { compact: false },
    })
    expect(wrapper.classes()).toContain('glass-card')
  })

  it('无 actionLabel 时不渲染按钮', () => {
    const wrapper = mountWithPlugins(EmptyHint, {
      props: { title: '空' },
    })
    expect(wrapper.find('button').exists()).toBe(false)
  })
})
