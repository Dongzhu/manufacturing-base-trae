import { describe, it, expect, vi } from 'vitest'
import PageHeader from './PageHeader.vue'
import { mountWithPlugins } from '@/test-utils'

vi.mock('@/stores/capabilities', () => ({
  useCapabilitiesStore: vi.fn(() => ({
    bootstrap: vi.fn().mockResolvedValue(undefined),
    resolve: vi.fn().mockReturnValue(null),
  })),
}))

vi.mock('@/config/entityCapabilities', () => ({
  capabilityTags: vi.fn(() => []),
}))

describe('PageHeader', () => {
  it('渲染标题', () => {
    const wrapper = mountWithPlugins(PageHeader, {
      props: { title: '项目管理' },
    })
    expect(wrapper.find('h2').text()).toBe('项目管理')
  })

  it('渲染副标题', () => {
    const wrapper = mountWithPlugins(PageHeader, {
      props: { title: '项目', subtitle: '管理所有制造项目' },
    })
    expect(wrapper.find('.subtitle').text()).toBe('管理所有制造项目')
  })

  it('无副标题时不渲染 .subtitle', () => {
    const wrapper = mountWithPlugins(PageHeader, {
      props: { title: '项目' },
    })
    expect(wrapper.find('.subtitle').exists()).toBe(false)
  })

  it('详情页模式渲染返回按钮', () => {
    const wrapper = mountWithPlugins(PageHeader, {
      props: { title: '详情', isDetail: true, backLabel: '返回列表' },
    })
    const btn = wrapper.find('.page-back-btn')
    expect(btn.exists()).toBe(true)
    expect(btn.text()).toContain('返回列表')
  })

  it('非详情页模式不渲染返回按钮', () => {
    const wrapper = mountWithPlugins(PageHeader, {
      props: { title: '列表', backLabel: '返回' },
    })
    expect(wrapper.find('.page-back-btn').exists()).toBe(false)
  })

  it('点击返回按钮触发 back 事件', async () => {
    const wrapper = mountWithPlugins(PageHeader, {
      props: { title: '详情', isDetail: true, backLabel: '返回' },
    })
    await wrapper.find('.page-back-btn').trigger('click')
    expect(wrapper.findComponent(PageHeader).emitted('back')).toHaveLength(1)
  })

  it('详情页模式应用 page-header--detail 类', () => {
    const wrapper = mountWithPlugins(PageHeader, {
      props: { title: '详情', isDetail: true },
    })
    expect(wrapper.classes()).toContain('page-header--detail')
  })

  it('非详情页模式应用 page-header--top 类', () => {
    const wrapper = mountWithPlugins(PageHeader, {
      props: { title: '列表' },
    })
    expect(wrapper.classes()).toContain('page-header--top')
  })

  it('渲染 actions slot', () => {
    const wrapper = mountWithPlugins(PageHeader, {
      props: { title: '项目' },
      slots: {
        actions: '<button data-testid="action-btn">操作</button>',
      },
    })
    expect(wrapper.find('[data-testid="action-btn"]').exists()).toBe(true)
  })
})
