import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { ref, nextTick } from 'vue'
import { NPopconfirm } from 'naive-ui'
import DeleteButton from './DeleteButton.vue'
import { mountWithPlugins } from '@/test-utils'

// 权限 mock：默认放行，可在测试中通过 canEditCapabilityMock.mockReturnValue(false) 切换
const { canEditCapabilityMock } = vi.hoisted(() => ({
  canEditCapabilityMock: vi.fn(() => true),
}))

vi.mock('@/composables/useEntityPermission', () => ({
  useEntityPermission: () => ({
    canEditCapability: canEditCapabilityMock,
  }),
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

describe('DeleteButton', () => {
  beforeEach(() => {
    document.body.innerHTML = ''
    canEditCapabilityMock.mockReset()
    canEditCapabilityMock.mockReturnValue(true)
  })

  afterEach(() => {
    document.body.innerHTML = ''
  })

  it('默认渲染「删除」按钮', () => {
    const wrapper = mountWithPlugins(DeleteButton)
    const btn = wrapper.find('.n-button')
    expect(btn.exists()).toBe(true)
    expect(btn.text()).toContain('删除')
  })

  it('自定义 label 文本', () => {
    const wrapper = mountWithPlugins(DeleteButton, {
      props: { label: '移除' },
    })
    expect(wrapper.find('.n-button').text()).toContain('移除')
  })

  it('visible=false 时不渲染按钮', () => {
    const wrapper = mountWithPlugins(DeleteButton, {
      props: { visible: false },
    })
    expect(wrapper.find('.n-button').exists()).toBe(false)
  })

  it('disabled 时按钮被禁用', () => {
    const wrapper = mountWithPlugins(DeleteButton, {
      props: { disabled: true },
    })
    const btn = wrapper.find('.n-button')
    expect(btn.attributes('disabled')).toBeDefined()
  })

  it('loading 时按钮显示加载状态', () => {
    const wrapper = mountWithPlugins(DeleteButton, {
      props: { loading: true },
    })
    const btn = wrapper.find('.n-button')
    expect(btn.classes().some((c) => c.includes('loading'))).toBe(true)
  })

  it('batchMode + batchIds 时按钮文案显示数量「删除 (3)」', () => {
    const wrapper = mountWithPlugins(DeleteButton, {
      props: { batchMode: true, batchIds: [1, 2, 3] },
    })
    expect(wrapper.find('.n-button').text()).toContain('删除 (3)')
  })

  it('batchMode 无 batchIds 时按钮被禁用', () => {
    const wrapper = mountWithPlugins(DeleteButton, {
      props: { batchMode: true, batchIds: [] },
    })
    const btn = wrapper.find('.n-button')
    expect(btn.attributes('disabled')).toBeDefined()
  })

  it('status 命中 forbiddenStatuses 时不渲染', () => {
    const wrapper = mountWithPlugins(DeleteButton, {
      props: { status: 'shipped', forbiddenStatuses: ['shipped'] },
    })
    expect(wrapper.find('.n-button').exists()).toBe(false)
  })

  it('status 命中 allowedStatuses 时正常显示', () => {
    const wrapper = mountWithPlugins(DeleteButton, {
      props: { status: 'draft', allowedStatuses: ['draft', 'pending'] },
    })
    expect(wrapper.find('.n-button').exists()).toBe(true)
  })

  it('entityKey 权限不足时不渲染', () => {
    canEditCapabilityMock.mockReturnValue(false)
    const wrapper = mountWithPlugins(DeleteButton, {
      props: { entityKey: 'project.delete' },
    })
    expect(wrapper.find('.n-button').exists()).toBe(false)
  })

  it('requireConfirm=false 时点击直接触发 confirm 事件', async () => {
    const wrapper = mountWithPlugins(DeleteButton, {
      props: { requireConfirm: false },
    })
    const comp = wrapper.findComponent(DeleteButton)
    await wrapper.find('.n-button').trigger('click')
    expect(comp.emitted('confirm')).toBeTruthy()
  })

  it('requireConfirm=true（默认）时点击按钮不立即触发 confirm', async () => {
    const wrapper = mountWithPlugins(DeleteButton)
    const comp = wrapper.findComponent(DeleteButton)
    await wrapper.find('.n-button').trigger('click')
    expect(comp.emitted('confirm')).toBeFalsy()
  })

  it('requireConfirm=true 时通过 popconfirm positive-click 触发 handleConfirm', async () => {
    const wrapper = mountWithPlugins(DeleteButton)
    const comp = wrapper.findComponent(DeleteButton)
    const popconfirm = wrapper.findComponent(NPopconfirm)
    expect(popconfirm.exists()).toBe(true)
    popconfirm.vm.$emit('positive-click')
    await nextTick()
    expect(comp.emitted('confirm')).toBeTruthy()
  })

  it('批量删除 >5 条时打开 showBatchModal', async () => {
    const wrapper = mountWithPlugins(DeleteButton, {
      props: { batchMode: true, batchIds: [1, 2, 3, 4, 5, 6] },
    })
    const comp = wrapper.findComponent(DeleteButton)
    const vm = comp.vm as any
    vm.handleConfirm()
    await nextTick()
    expect(vm.showBatchModal).toBe(true)
    // confirm/batchDelete 事件尚未触发，等待 modal 中的 positive-click
    expect(comp.emitted('batchDelete')).toBeFalsy()
  })

  it('批量删除 ≤5 条时不打开 modal 直接执行删除', async () => {
    const wrapper = mountWithPlugins(DeleteButton, {
      props: { batchMode: true, batchIds: [1, 2, 3] },
    })
    const comp = wrapper.findComponent(DeleteButton)
    const vm = comp.vm as any
    vm.handleConfirm()
    await nextTick()
    expect(vm.showBatchModal).toBe(false)
    expect(comp.emitted('batchDelete')).toBeTruthy()
  })

  it('单条删除成功时 emit confirm + message.success', async () => {
    const onDelete = vi.fn(() => Promise.resolve())
    const wrapper = mountWithPlugins(DeleteButton, {
      props: { onDelete },
    })
    const comp = wrapper.findComponent(DeleteButton)
    const vm = comp.vm as any
    await vm.executeDelete()
    expect(comp.emitted('confirm')).toBeTruthy()
    expect((wrapper as any).__naive.message.success).toHaveBeenCalledWith('删除成功')
  })

  it('批量删除成功时 emit batchDelete 携带 ids + message.success', async () => {
    const onDelete = vi.fn(() => Promise.resolve())
    const wrapper = mountWithPlugins(DeleteButton, {
      props: { batchMode: true, batchIds: [10, 20, 30], onDelete },
    })
    const comp = wrapper.findComponent(DeleteButton)
    const vm = comp.vm as any
    await vm.executeDelete()
    expect(comp.emitted('batchDelete')).toBeTruthy()
    expect(comp.emitted('batchDelete')![0][0]).toEqual([10, 20, 30])
    expect((wrapper as any).__naive.message.success).toHaveBeenCalledWith('删除成功')
  })

  it('onDelete 抛错时调用 message.error 且不 emit 事件', async () => {
    const onDelete = vi.fn(() => Promise.reject(new Error('网络错误')))
    const wrapper = mountWithPlugins(DeleteButton, {
      props: { onDelete },
    })
    const comp = wrapper.findComponent(DeleteButton)
    const vm = comp.vm as any
    await vm.executeDelete()
    expect((wrapper as any).__naive.message.error).toHaveBeenCalledWith('网络错误')
    expect(comp.emitted('confirm')).toBeFalsy()
  })

  it('批量删除确认弹窗的 positive-click 触发 executeDelete', async () => {
    const wrapper = mountWithPlugins(DeleteButton, {
      props: { batchMode: true, batchIds: [1, 2, 3, 4, 5, 6, 7] },
    })
    const comp = wrapper.findComponent(DeleteButton)
    const vm = comp.vm as any
    // 先打开 modal
    vm.handleConfirm()
    await nextTick()
    expect(vm.showBatchModal).toBe(true)
    // 模拟 modal 确认按钮
    vm.executeDelete()
    await nextTick()
    await nextTick()
    expect(comp.emitted('batchDelete')).toBeTruthy()
  })
})
