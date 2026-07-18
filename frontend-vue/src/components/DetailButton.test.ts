import { describe, it, expect, vi, beforeEach } from 'vitest'
import { ref } from 'vue'

const mockPush = vi.fn()
vi.mock('vue-router', () => ({
  useRouter: () => ({ push: mockPush }),
}))

vi.mock('@/composables/useBreakpoints', () => ({
  useBreakpoints: () => ({
    isMobile: ref(false),
    isTablet: ref(false),
    isDesktop: ref(true),
    width: ref(1280),
    is: () => ref(false),
    columns: ref(3),
  }),
}))

import DetailButton from './DetailButton.vue'
import { mountWithPlugins } from '@/test-utils'

beforeEach(() => {
  mockPush.mockClear()
})

describe('DetailButton', () => {
  it('默认渲染「详情」按钮', () => {
    const wrapper = mountWithPlugins(DetailButton)
    const buttons = wrapper.findAll('.n-button')
    expect(buttons).toHaveLength(1)
    expect(buttons[0].text()).toContain('详情')
  })

  it('自定义 label', () => {
    const wrapper = mountWithPlugins(DetailButton, {
      props: { label: '查看' },
    })
    const btn = wrapper.find('.n-button')
    expect(btn.text()).toContain('查看')
  })

  it('visible=false 时不渲染', () => {
    const wrapper = mountWithPlugins(DetailButton, {
      props: { visible: false },
    })
    expect(wrapper.findAll('.n-button')).toHaveLength(0)
  })

  it('disabled 状态下按钮被禁用', () => {
    const wrapper = mountWithPlugins(DetailButton, {
      props: { disabled: true },
    })
    const btn = wrapper.find('.n-button')
    expect(btn.attributes('disabled')).toBeDefined()
  })

  it('loading 状态下按钮显示加载样式', () => {
    const wrapper = mountWithPlugins(DetailButton, {
      props: { loading: true },
    })
    const btn = wrapper.find('.n-button')
    expect(btn.classes().some((c) => c.includes('loading'))).toBe(true)
  })

  it('点击触发 onClick prop', async () => {
    const onClick = vi.fn()
    const wrapper = mountWithPlugins(DetailButton, {
      props: { onClick },
    })
    await wrapper.find('.n-button').trigger('click')
    expect(onClick).toHaveBeenCalledTimes(1)
  })

  it('点击 routeName + recordId 触发带 params 的路由跳转', async () => {
    const wrapper = mountWithPlugins(DetailButton, {
      props: { routeName: 'OrderDetail', recordId: 42 },
    })
    await wrapper.find('.n-button').trigger('click')
    expect(mockPush).toHaveBeenCalledWith({
      name: 'OrderDetail',
      params: { id: 42 },
    })
  })

  it('点击 routePath 触发路由跳转', async () => {
    const wrapper = mountWithPlugins(DetailButton, {
      props: { routePath: '/orders/42' },
    })
    await wrapper.find('.n-button').trigger('click')
    expect(mockPush).toHaveBeenCalledWith('/orders/42')
  })

  it('无 onClick/routeName/routePath 时 emit click 事件', async () => {
    const wrapper = mountWithPlugins(DetailButton)
    const comp = wrapper.findComponent(DetailButton)
    await wrapper.find('.n-button').trigger('click')
    expect(comp.emitted('click')).toBeTruthy()
    expect(comp.emitted('click')).toHaveLength(1)
  })
})
