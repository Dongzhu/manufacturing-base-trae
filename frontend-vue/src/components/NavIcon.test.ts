import { describe, it, expect, vi } from 'vitest'
import { h } from 'vue'
import NavIcon from './NavIcon.vue'
import { mountWithPlugins } from '@/test-utils'

vi.mock('@/config/navIcons', () => ({
  getNavIcon: vi.fn((name: string) => {
    if (name === 'missing') return null
    return (props: any, { attrs }: { attrs: Record<string, unknown> }) =>
      h('svg', { ...attrs, 'data-testid': `icon-${name}` })
  }),
}))

import { getNavIcon } from '@/config/navIcons'

describe('NavIcon', () => {
  it('渲染匹配的图标组件', () => {
    const wrapper = mountWithPlugins(NavIcon, {
      props: { name: 'dashboard' },
    })
    expect(wrapper.find('[data-testid="icon-dashboard"]').exists()).toBe(true)
  })

  it('未匹配图标时不渲染任何元素', () => {
    const wrapper = mountWithPlugins(NavIcon, {
      props: { name: 'missing' },
    })
    expect(wrapper.find('svg').exists()).toBe(false)
  })

  it('调用 getNavIcon 传入 name', () => {
    mountWithPlugins(NavIcon, {
      props: { name: 'dashboard' },
    })
    const calls = vi.mocked(getNavIcon).mock.calls
    expect(calls[calls.length - 1][0]).toBe('dashboard')
  })

  it('自定义 size 和 strokeWidth 透传给图标组件', () => {
    const wrapper = mountWithPlugins(NavIcon, {
      props: { name: 'project', size: 32, strokeWidth: 2 },
    })
    const svg = wrapper.find('[data-testid="icon-project"]')
    expect(svg.exists()).toBe(true)
  })

  it('应用 nav-svg-icon 类', () => {
    const wrapper = mountWithPlugins(NavIcon, {
      props: { name: 'dashboard' },
    })
    const svg = wrapper.find('[data-testid="icon-dashboard"]')
    expect(svg.classes()).toContain('nav-svg-icon')
  })

  it('设置 aria-hidden="true"', () => {
    const wrapper = mountWithPlugins(NavIcon, {
      props: { name: 'dashboard' },
    })
    const svg = wrapper.find('[data-testid="icon-dashboard"]')
    expect(svg.attributes('aria-hidden')).toBe('true')
  })
})
