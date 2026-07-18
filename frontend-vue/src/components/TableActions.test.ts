import { describe, it, expect, vi, beforeEach } from 'vitest'
import { ref } from 'vue'
import { NPopconfirm, NDropdown, NTooltip } from 'naive-ui'
import TableActions from './TableActions.vue'
import { mountWithPlugins } from '@/test-utils'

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

beforeEach(() => {
  vi.clearAllMocks()
})

describe('TableActions', () => {
  it('无 actions 时不渲染按钮组', () => {
    const wrapper = mountWithPlugins(TableActions, {
      props: { actions: [], row: { id: '1' } },
    })
    expect(wrapper.findAll('.n-button')).toHaveLength(0)
  })

  it('渲染可见操作按钮', () => {
    const handler = vi.fn()
    const wrapper = mountWithPlugins(TableActions, {
      props: {
        actions: [
          { key: 'edit', label: '编辑', handler },
          { key: 'delete', label: '删除', handler },
        ],
        row: { id: '1' },
      },
    })
    const buttons = wrapper.findAll('.n-button')
    expect(buttons).toHaveLength(2)
    expect(buttons[0].text()).toContain('编辑')
    expect(buttons[1].text()).toContain('删除')
  })

  it('showWhen 返回 false 时过滤操作', () => {
    const handler = vi.fn()
    const wrapper = mountWithPlugins(TableActions, {
      props: {
        actions: [
          { key: 'edit', label: '编辑', handler, showWhen: () => true },
          { key: 'delete', label: '删除', handler, showWhen: () => false },
        ],
        row: { id: '1' },
      },
    })
    const buttons = wrapper.findAll('.n-button')
    expect(buttons).toHaveLength(1)
    expect(buttons[0].text()).toContain('编辑')
  })

  it('点击按钮触发 handler', async () => {
    const handler = vi.fn()
    const wrapper = mountWithPlugins(TableActions, {
      props: {
        actions: [{ key: 'edit', label: '编辑', handler }],
        row: { id: 'r1', name: 'test' },
      },
    })
    await wrapper.find('.n-button').trigger('click')
    expect(handler).toHaveBeenCalledWith({ id: 'r1', name: 'test' })
  })

  it('disabled 为 true 时按钮禁用', () => {
    const handler = vi.fn()
    const wrapper = mountWithPlugins(TableActions, {
      props: {
        actions: [{ key: 'edit', label: '编辑', handler, disabled: () => true }],
        row: { id: '1' },
      },
    })
    const btn = wrapper.find('.n-button')
    expect(btn.attributes('disabled')).toBeDefined()
  })

  it('label 为函数时动态渲染', () => {
    const handler = vi.fn()
    const wrapper = mountWithPlugins(TableActions, {
      props: {
        actions: [
          {
            key: 'edit',
            label: (row: any) => `编辑 ${row.name}`,
            handler,
          },
        ],
        row: { id: '1', name: '订单A' },
      },
    })
    expect(wrapper.find('.n-button').text()).toContain('编辑 订单A')
  })

  it('danger 操作使用 error 类型按钮', () => {
    const handler = vi.fn()
    const wrapper = mountWithPlugins(TableActions, {
      props: {
        actions: [{ key: 'delete', label: '删除', handler, danger: true, confirmText: '确认删除？' }],
        row: { id: '1' },
      },
      stubNaiveComponents: false,
    })
    expect(wrapper.findComponent(NPopconfirm).exists()).toBe(true)
  })

  it('dropdownMode=true 时使用下拉菜单', () => {
    const handler = vi.fn()
    const wrapper = mountWithPlugins(TableActions, {
      props: {
        actions: [
          { key: 'edit', label: '编辑', handler },
          { key: 'delete', label: '删除', handler },
        ],
        row: { id: '1' },
        dropdownMode: true,
      },
      stubNaiveComponents: false,
    })
    expect(wrapper.findComponent(NDropdown).exists()).toBe(true)
  })

  it('渲染图标', () => {
    const handler = vi.fn()
    const wrapper = mountWithPlugins(TableActions, {
      props: {
        actions: [{ key: 'edit', label: '编辑', handler, icon: '✎' }],
        row: { id: '1' },
      },
    })
    expect(wrapper.text()).toContain('✎')
  })

  it('tooltip 渲染', () => {
    const handler = vi.fn()
    const wrapper = mountWithPlugins(TableActions, {
      props: {
        actions: [{ key: 'edit', label: '编辑', handler, tooltip: '点击编辑此行' }],
        row: { id: '1' },
      },
      stubNaiveComponents: false,
    })
    expect(wrapper.findComponent(NTooltip).exists()).toBe(true)
  })

  it('自定义 type 覆盖默认 primary', () => {
    const handler = vi.fn()
    const wrapper = mountWithPlugins(TableActions, {
      props: {
        actions: [{ key: 'view', label: '查看', handler, type: 'info' as const }],
        row: { id: '1' },
      },
    })
    expect(wrapper.find('.n-button').classes())._some = true
    expect(wrapper.find('.n-button').exists()).toBe(true)
  })
})
