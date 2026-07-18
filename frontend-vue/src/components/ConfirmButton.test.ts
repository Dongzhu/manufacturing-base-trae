import { describe, it, expect, vi, beforeEach } from 'vitest'
import { ref } from 'vue'
import { flushPromises } from '@vue/test-utils'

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

import ConfirmButton from './ConfirmButton.vue'
import { mountWithPlugins } from '@/test-utils'

beforeEach(() => {
  canEditCapabilityMock.mockClear()
  canEditCapabilityMock.mockReturnValue(true)
})

describe('ConfirmButton', () => {
  it('默认渲染「确认」按钮', () => {
    const wrapper = mountWithPlugins(ConfirmButton)
    const buttons = wrapper.findAll('.n-button')
    expect(buttons).toHaveLength(1)
    expect(buttons[0].text()).toContain('确认')
  })

  it('自定义 label', () => {
    const wrapper = mountWithPlugins(ConfirmButton, {
      props: { label: '出库确认' },
    })
    const btn = wrapper.find('.n-button')
    expect(btn.text()).toContain('出库确认')
  })

  it('visible=false 时不渲染', () => {
    const wrapper = mountWithPlugins(ConfirmButton, {
      props: { visible: false },
    })
    expect(wrapper.findAll('.n-button')).toHaveLength(0)
  })

  it('disabled 状态下按钮被禁用', () => {
    const wrapper = mountWithPlugins(ConfirmButton, {
      props: { disabled: true },
    })
    const btn = wrapper.find('.n-button')
    expect(btn.attributes('disabled')).toBeDefined()
  })

  it('loading 状态下按钮显示加载样式', () => {
    const wrapper = mountWithPlugins(ConfirmButton, {
      props: { loading: true },
    })
    const btn = wrapper.find('.n-button')
    expect(btn.classes().some((c) => c.includes('loading'))).toBe(true)
  })

  it('status 在 forbiddenStatuses 中时按钮不显示', () => {
    const wrapper = mountWithPlugins(ConfirmButton, {
      props: { status: 'shipped', forbiddenStatuses: ['shipped'] },
    })
    expect(wrapper.findAll('.n-button')).toHaveLength(0)
  })

  it('点击 onConfirm 成功时 emit click 并调用 message.success', async () => {
    const onConfirm = vi.fn().mockResolvedValue(undefined)
    const wrapper = mountWithPlugins(ConfirmButton, {
      props: { onConfirm },
    })
    const comp = wrapper.findComponent(ConfirmButton)
    await wrapper.find('.n-button').trigger('click')
    await flushPromises()
    expect(onConfirm).toHaveBeenCalledTimes(1)
    expect(comp.emitted('click')).toBeTruthy()
    expect(comp.emitted('click')).toHaveLength(1)
    expect(wrapper.__naive?.message.success).toHaveBeenCalledWith('确认成功')
  })

  it('点击 onConfirm 抛错时调用 message.error 和 onCancel', async () => {
    const onConfirm = vi.fn().mockRejectedValue(new Error('库存不足'))
    const onCancel = vi.fn()
    const wrapper = mountWithPlugins(ConfirmButton, {
      props: { onConfirm, onCancel },
    })
    const comp = wrapper.findComponent(ConfirmButton)
    await wrapper.find('.n-button').trigger('click')
    await flushPromises()
    expect(onConfirm).toHaveBeenCalledTimes(1)
    expect(wrapper.__naive?.message.error).toHaveBeenCalledWith('库存不足')
    expect(onCancel).toHaveBeenCalledTimes(1)
    expect(comp.emitted('click')).toBeFalsy()
  })

  it('entityKey 权限校验', () => {
    // 无 entityKey 时按钮正常渲染，canEditCapability 不被调用
    const wrapper1 = mountWithPlugins(ConfirmButton)
    expect(wrapper1.findAll('.n-button')).toHaveLength(1)

    // 有 entityKey 时按钮渲染（canEditCapability 默认返回 true）
    const wrapper2 = mountWithPlugins(ConfirmButton, {
      props: { entityKey: 'order.confirm' } as any,
    })
    expect(wrapper2.findAll('.n-button')).toHaveLength(1)
  })
})
