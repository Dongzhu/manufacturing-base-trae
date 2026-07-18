import { describe, it, expect, vi, beforeEach } from 'vitest'
import { ref } from 'vue'

const mockPush = vi.fn()
vi.mock('vue-router', () => ({
  useRouter: () => ({ push: mockPush }),
}))

const { canEditCapabilityMock } = vi.hoisted(() => ({
  canEditCapabilityMock: vi.fn(() => true),
}))

vi.mock('@/composables/useEntityPermission', () => ({
  useEntityPermission: () => ({ canEditCapability: canEditCapabilityMock }),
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

import CreateButton from './CreateButton.vue'
import { mountWithPlugins } from '@/test-utils'

beforeEach(() => {
  mockPush.mockClear()
  canEditCapabilityMock.mockClear()
  canEditCapabilityMock.mockReturnValue(true)
})

describe('CreateButton', () => {
  it('默认渲染「新建」按钮', () => {
    const wrapper = mountWithPlugins(CreateButton)
    const buttons = wrapper.findAll('.n-button')
    expect(buttons).toHaveLength(1)
    expect(buttons[0].text()).toContain('新建')
  })

  it('自定义 label', () => {
    const wrapper = mountWithPlugins(CreateButton, {
      props: { label: '新增订单' },
    })
    const btn = wrapper.find('.n-button')
    expect(btn.text()).toContain('新增订单')
  })

  it('visible=false 时不渲染', () => {
    const wrapper = mountWithPlugins(CreateButton, {
      props: { visible: false },
    })
    expect(wrapper.findAll('.n-button')).toHaveLength(0)
  })

  it('disabled 状态下按钮被禁用', () => {
    const wrapper = mountWithPlugins(CreateButton, {
      props: { disabled: true },
    })
    const btn = wrapper.find('.n-button')
    expect(btn.attributes('disabled')).toBeDefined()
  })

  it('loading 状态下按钮显示加载样式', () => {
    const wrapper = mountWithPlugins(CreateButton, {
      props: { loading: true },
    })
    const btn = wrapper.find('.n-button')
    expect(btn.classes().some((c) => c.includes('loading'))).toBe(true)
  })

  it('点击触发 onClick prop', async () => {
    const onClick = vi.fn()
    const wrapper = mountWithPlugins(CreateButton, {
      props: { onClick },
    })
    await wrapper.find('.n-button').trigger('click')
    expect(onClick).toHaveBeenCalledTimes(1)
  })

  it('点击触发 routeName 路由跳转', async () => {
    const wrapper = mountWithPlugins(CreateButton, {
      props: { routeName: 'OrderCreate' },
    })
    await wrapper.find('.n-button').trigger('click')
    expect(mockPush).toHaveBeenCalledWith({ name: 'OrderCreate' })
  })

  it('点击触发 routePath 路由跳转', async () => {
    const wrapper = mountWithPlugins(CreateButton, {
      props: { routePath: '/orders/create' },
    })
    await wrapper.find('.n-button').trigger('click')
    expect(mockPush).toHaveBeenCalledWith('/orders/create')
  })

  it('无 onClick/routeName/routePath 时 emit click 事件', async () => {
    const wrapper = mountWithPlugins(CreateButton)
    const comp = wrapper.findComponent(CreateButton)
    await wrapper.find('.n-button').trigger('click')
    expect(comp.emitted('click')).toBeTruthy()
    expect(comp.emitted('click')).toHaveLength(1)
  })

  it('entityKey 传入时调用 canEditCapability', () => {
    mountWithPlugins(CreateButton, {
      props: { entityKey: 'order.create' },
    })
    expect(canEditCapabilityMock).toHaveBeenCalledWith('order.create')
  })

  it('entityKey 权限不足时不渲染按钮', () => {
    canEditCapabilityMock.mockReturnValue(false)
    const wrapper = mountWithPlugins(CreateButton, {
      props: { entityKey: 'order.create' },
    })
    expect(wrapper.findAll('.n-button')).toHaveLength(0)
  })
})
