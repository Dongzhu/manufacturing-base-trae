import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { nextTick } from 'vue'
import { mountWithPlugins } from '@/test-utils'
import CollapsibleTreeSidebar from './CollapsibleTreeSidebar.vue'

// 默认 isMobile=false，避免 onMounted 自动折叠
vi.mock('@/composables/useBreakpoints', () => ({
  useBreakpoints: () => ({
    isMobile: { value: false },
    width: { value: 1280 },
    isTablet: { value: false },
    isDesktop: { value: true },
    is: () => ({ value: false }),
    columns: { value: 4 },
  }),
}))

function mountSidebar(props: Record<string, unknown> = {}, slots: Record<string, string> = {}) {
  return mountWithPlugins(CollapsibleTreeSidebar, {
    props: {
      title: '项目树',
      ...props,
    },
    slots: {
      default: '<div class="slot-body">树内容</div>',
      ...slots,
    },
  })
}

describe('CollapsibleTreeSidebar', () => {
  beforeEach(() => {
    localStorage.clear()
  })

  afterEach(() => {
    vi.clearAllMocks()
  })

  it('默认展开，aside 宽度为 expandedWidth（默认 320px）', () => {
    const wrapper = mountSidebar()
    const aside = wrapper.find('.collapsible-tree-sidebar')
    expect(aside.classes()).not.toContain('collapsed')
    expect(aside.attributes('style')).toContain('--aside-w: 320px')
    expect(aside.attributes('style')).toContain('--expanded-w: 320px')
  })

  it('渲染标题与提示文案', () => {
    const wrapper = mountSidebar({ hint: '点击节点进入隔离' })
    expect(wrapper.find('.cts-title').text()).toBe('项目树')
    expect(wrapper.find('.cts-hint').text()).toContain('隔离')
  })

  it('渲染默认插槽内容', () => {
    const wrapper = mountSidebar()
    expect(wrapper.find('.slot-body').exists()).toBe(true)
    expect(wrapper.html()).toContain('树内容')
  })

  it('点击挂耳按钮切换 collapsed 状态', async () => {
    const wrapper = mountSidebar()
    const ear = wrapper.find('.cts-ear')
    expect(wrapper.find('.collapsible-tree-sidebar').classes()).not.toContain('collapsed')
    await ear.trigger('click')
    expect(wrapper.find('.collapsible-tree-sidebar').classes()).toContain('collapsed')
    await ear.trigger('click')
    expect(wrapper.find('.collapsible-tree-sidebar').classes()).not.toContain('collapsed')
  })

  it('toggle 触发 collapse 事件，参数为切换后的状态', async () => {
    const wrapper = mountSidebar()
    const comp = wrapper.findComponent(CollapsibleTreeSidebar)
    const ear = wrapper.find('.cts-ear')
    await ear.trigger('click')
    expect(comp.emitted('collapse')).toBeTruthy()
    expect(comp.emitted('collapse')!.at(-1)![0]).toBe(true)
    await ear.trigger('click')
    expect(comp.emitted('collapse')!.at(-1)![0]).toBe(false)
  })

  it('storageKey 存在时持久化 collapsed 状态', async () => {
    const wrapper = mountSidebar({ storageKey: 'cts-test' })
    const ear = wrapper.find('.cts-ear')
    await ear.trigger('click')
    expect(localStorage.getItem('cts-test')).toBe('1')
    await ear.trigger('click')
    expect(localStorage.getItem('cts-test')).toBe('0')
  })

  it('storageKey 存在且 localStorage 已存「1」时初始为收起态', async () => {
    localStorage.setItem('cts-persisted', '1')
    const wrapper = mountSidebar({ storageKey: 'cts-persisted' })
    await nextTick()
    expect(wrapper.find('.collapsible-tree-sidebar').classes()).toContain('collapsed')
  })

  it('收起态挂耳按钮 aria-expanded=false 与 aria-label', async () => {
    localStorage.setItem('cts-persisted', '1')
    const wrapper = mountSidebar({ storageKey: 'cts-persisted' })
    await nextTick()
    const ear = wrapper.find('.cts-ear')
    expect(ear.attributes('aria-expanded')).toBe('false')
    expect(ear.attributes('aria-label')).toBe('展开项目树')
  })

  it('展开态挂耳按钮 aria-expanded=true 与 aria-label', () => {
    const wrapper = mountSidebar()
    const ear = wrapper.find('.cts-ear')
    expect(ear.attributes('aria-expanded')).toBe('true')
    expect(ear.attributes('aria-label')).toBe('收起项目树')
  })

  it('收起态显示 pin 提示', async () => {
    const wrapper = mountSidebar()
    expect(wrapper.find('.cts-pin-hint').exists()).toBe(false)
    const ear = wrapper.find('.cts-ear')
    await ear.trigger('click')
    expect(wrapper.find('.cts-pin-hint').exists()).toBe(true)
    expect(wrapper.find('.cts-pin-hint').text()).toContain('悬停预览')
  })

  it('collapsed=true 时 aside 宽度为 0', async () => {
    const wrapper = mountSidebar()
    const ear = wrapper.find('.cts-ear')
    await ear.trigger('click')
    const aside = wrapper.find('.collapsible-tree-sidebar')
    expect(aside.attributes('style')).toContain('--aside-w: 0px')
    // expanded-w 保持原值
    expect(aside.attributes('style')).toContain('--expanded-w: 320px')
  })

  it('自定义 expandedWidth 反映在 CSS 变量中', () => {
    const wrapper = mountSidebar({ expandedWidth: 480 })
    const aside = wrapper.find('.collapsible-tree-sidebar')
    expect(aside.attributes('style')).toContain('--aside-w: 480px')
    expect(aside.attributes('style')).toContain('--expanded-w: 480px')
  })

  it('hoverPeek=false 时挂耳鼠标进入不触发 peeking', async () => {
    const wrapper = mountSidebar({ hoverPeek: false })
    const ear = wrapper.find('.cts-ear')
    // 先收起
    await ear.trigger('click')
    const comp = wrapper.findComponent(CollapsibleTreeSidebar)
    const vm = comp.vm as any
    vm.onEarEnter()
    expect(vm.peeking).toBe(false)
  })

  it('hoverPeek=true 且 collapsed=true 时 onEarEnter 启动 peek 浮层', async () => {
    vi.useFakeTimers()
    try {
      const wrapper = mountSidebar()
      const ear = wrapper.find('.cts-ear')
      await ear.trigger('click')
      const comp = wrapper.findComponent(CollapsibleTreeSidebar)
      const vm = comp.vm as any
      vm.onEarEnter()
      vi.advanceTimersByTime(200)
      expect(vm.peeking).toBe(true)
      await nextTick()
      expect(wrapper.find('.collapsible-tree-sidebar').classes()).toContain('peek')
    } finally {
      vi.useRealTimers()
    }
  })

  it('onPanelLeave 重置 peeking', async () => {
    const wrapper = mountSidebar()
    const ear = wrapper.find('.cts-ear')
    await ear.trigger('click')
    const comp = wrapper.findComponent(CollapsibleTreeSidebar)
    const vm = comp.vm as any
    vm.peeking = true
    vm.onPanelLeave()
    expect(vm.peeking).toBe(false)
  })

  it('onEarLeave 清除 peekTimer 不触发 peeking', async () => {
    vi.useFakeTimers()
    try {
      const wrapper = mountSidebar()
      const ear = wrapper.find('.cts-ear')
      await ear.trigger('click')
      const comp = wrapper.findComponent(CollapsibleTreeSidebar)
      const vm = comp.vm as any
      vm.onEarEnter()
      vm.onEarLeave()
      vi.advanceTimersByTime(500)
      expect(vm.peeking).toBe(false)
    } finally {
      vi.useRealTimers()
    }
  })

  it('使用 header 插槽覆盖默认标题区', () => {
    const wrapper = mountSidebar(
      {},
      { header: '<div class="custom-header">自定义头部</div>' },
    )
    expect(wrapper.find('.custom-header').exists()).toBe(true)
    // 默认的 cts-title 不渲染（因为 header slot 已覆盖）
    expect(wrapper.find('.cts-title').exists()).toBe(false)
  })

  it('未提供 title/hint/header 时不渲染 header 区', () => {
    const wrapper = mountWithPlugins(CollapsibleTreeSidebar, {
      props: {},
      slots: { default: '<div>x</div>' },
    })
    expect(wrapper.find('.cts-header').exists()).toBe(false)
  })
})
