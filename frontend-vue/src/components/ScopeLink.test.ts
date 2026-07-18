import { describe, it, expect } from 'vitest'
import ScopeLink from './ScopeLink.vue'
import { mountWithPlugins } from '@/test-utils'

const RouterLinkStub = {
  name: 'RouterLink',
  props: ['to'],
  template: '<a class="router-link-stub"><slot /></a>',
}

function mountScopeLink(props: Record<string, unknown> = {}) {
  return mountWithPlugins(ScopeLink, {
    props,
    global: {
      stubs: {
        RouterLink: RouterLinkStub,
      },
    },
  })
}

describe('ScopeLink', () => {
  it('无 projectId 和 batchId 时渲染「—」', () => {
    const wrapper = mountScopeLink()
    expect(wrapper.text()).toBe('—')
  })

  it('只有 projectId 时渲染项目链接', () => {
    const wrapper = mountScopeLink({ projectId: 'p1', projectLabel: '项目A' })
    const links = wrapper.findAll('a.router-link-stub')
    expect(links).toHaveLength(1)
    expect(links[0].text()).toBe('项目A')
  })

  it('只有 batchId 时渲染批次链接', () => {
    const wrapper = mountScopeLink({ batchId: 'b1', batchLabel: '批次B' })
    const links = wrapper.findAll('a.router-link-stub')
    expect(links).toHaveLength(1)
    expect(links[0].text()).toBe('批次B')
  })

  it('同时有 projectId 和 batchId 时渲染两个链接和分隔符', () => {
    const wrapper = mountScopeLink({ projectId: 'p1', batchId: 'b1' })
    const links = wrapper.findAll('a.router-link-stub')
    expect(links).toHaveLength(2)
    expect(wrapper.find('.scope-sep').exists()).toBe(true)
  })

  it('默认标签为「查看项目」和「查看批次」', () => {
    const wrapper = mountScopeLink({ projectId: 'p1', batchId: 'b1' })
    const links = wrapper.findAll('a.router-link-stub')
    expect(links[0].text()).toBe('查看项目')
    expect(links[1].text()).toBe('查看批次')
  })

  it('应用 scope-links 类', () => {
    const wrapper = mountScopeLink({ projectId: 'p1' })
    expect(wrapper.find('.scope-links').exists()).toBe(true)
  })
})
