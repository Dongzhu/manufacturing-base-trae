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

import EditButton from './EditButton.vue'
import { mountWithPlugins } from '@/test-utils'

beforeEach(() => {
  mockPush.mockClear()
  canEditCapabilityMock.mockClear()
  canEditCapabilityMock.mockReturnValue(true)
})

describe('EditButton', () => {
  it('默认渲染「编辑」按钮', () => {
    const wrapper = mountWithPlugins(EditButton)
    const buttons = wrapper.findAll('.n-button')
    expect(buttons).toHaveLength(1)
    expect(buttons[0].text()).toContain('编辑')
  })

  it('自定义 label', () => {
    const wrapper = mountWithPlugins(EditButton, {
      props: { label: '修改' },
    })
    const btn = wrapper.find('.n-button')
    expect(btn.text()).toContain('修改')
  })

  it('visible=false 时不渲染', () => {
    const wrapper = mountWithPlugins(EditButton, {
      props: { visible: false },
    })
    expect(wrapper.findAll('.n-button')).toHaveLength(0)
  })

  it('disabled 状态下按钮被禁用', () => {
    const wrapper = mountWithPlugins(EditButton, {
      props: { disabled: true },
    })
    const btn = wrapper.find('.n-button')
    expect(btn.attributes('disabled')).toBeDefined()
  })

  it('loading 状态下按钮显示加载样式', () => {
    const wrapper = mountWithPlugins(EditButton, {
      props: { loading: true },
    })
    const btn = wrapper.find('.n-button')
    expect(btn.classes().some((c) => c.includes('loading'))).toBe(true)
  })

  it('status 在 forbiddenStatuses 中时按钮不显示', () => {
    const wrapper = mountWithPlugins(EditButton, {
      props: { status: 'shipped', forbiddenStatuses: ['shipped'] },
    })
    expect(wrapper.findAll('.n-button')).toHaveLength(0)
  })

  it('status 在 allowedStatuses 中时按钮显示', () => {
    const wrapper = mountWithPlugins(EditButton, {
      props: { status: 'pending', allowedStatuses: ['pending', 'approved'] },
    })
    expect(wrapper.findAll('.n-button')).toHaveLength(1)
  })

  it('点击触发 onClick prop', async () => {
    const onClick = vi.fn()
    const wrapper = mountWithPlugins(EditButton, {
      props: { onClick },
    })
    await wrapper.find('.n-button').trigger('click')
    expect(onClick).toHaveBeenCalledTimes(1)
  })

  it('点击 routeName + recordId 触发带 params 的路由跳转', async () => {
    const wrapper = mountWithPlugins(EditButton, {
      props: { routeName: 'OrderEdit', recordId: 'o-123' },
    })
    await wrapper.find('.n-button').trigger('click')
    expect(mockPush).toHaveBeenCalledWith({
      name: 'OrderEdit',
      params: { id: 'o-123' },
    })
  })

  it('点击 routePath 触发路由跳转', async () => {
    const wrapper = mountWithPlugins(EditButton, {
      props: { routePath: '/orders/123/edit' },
    })
    await wrapper.find('.n-button').trigger('click')
    expect(mockPush).toHaveBeenCalledWith('/orders/123/edit')
  })

  it('无 onClick/routeName/routePath 时 emit click 事件', async () => {
    const wrapper = mountWithPlugins(EditButton)
    const comp = wrapper.findComponent(EditButton)
    await wrapper.find('.n-button').trigger('click')
    expect(comp.emitted('click')).toBeTruthy()
    expect(comp.emitted('click')).toHaveLength(1)
  })
})
