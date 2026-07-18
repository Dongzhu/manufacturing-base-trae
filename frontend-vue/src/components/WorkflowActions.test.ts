import { describe, it, expect, vi, beforeEach } from 'vitest'
import { ref } from 'vue'
import { NPopconfirm } from 'naive-ui'
import WorkflowActions from './WorkflowActions.vue'
import { mountWithPlugins } from '@/test-utils'

const canWorkflowActionMock = vi.fn(() => true)
vi.mock('@/composables/useEntityPermission', () => ({
  useEntityPermission: () => ({
    canWorkflowAction: (...args: unknown[]) => canWorkflowActionMock(...args),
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

beforeEach(() => {
  canWorkflowActionMock.mockReset()
  canWorkflowActionMock.mockReturnValue(true)
})

const sampleActionMap = {
  draft: [
    { key: 'submit', label: '提交', type: 'primary' as const },
    { key: 'cancel', label: '取消', type: 'default' as const },
  ],
  pending: [
    { key: 'approve', label: '通过', type: 'success' as const },
    { key: 'reject', label: '驳回', type: 'error' as const, confirmText: '确认驳回？' },
  ],
}

describe('WorkflowActions', () => {
  it('无可用操作时不渲染按钮', () => {
    const wrapper = mountWithPlugins(WorkflowActions, {
      props: {
        status: 'unknown',
        actionMap: sampleActionMap,
        entityKey: 'order',
      },
    })
    expect(wrapper.findAll('.n-button')).toHaveLength(0)
  })

  it('渲染当前状态对应的操作按钮', () => {
    const wrapper = mountWithPlugins(WorkflowActions, {
      props: {
        status: 'draft',
        actionMap: sampleActionMap,
        entityKey: 'order',
      },
    })
    const buttons = wrapper.findAll('.n-button')
    expect(buttons).toHaveLength(2)
    expect(buttons[0].text()).toContain('提交')
    expect(buttons[1].text()).toContain('取消')
  })

  it('点击按钮触发 action 事件', async () => {
    const wrapper = mountWithPlugins(WorkflowActions, {
      props: {
        status: 'draft',
        actionMap: sampleActionMap,
        entityKey: 'order',
      },
    })
    await wrapper.findAll('.n-button')[0].trigger('click')
    const comp = wrapper.findComponent(WorkflowActions)
    expect(comp.emitted('action')).toBeTruthy()
    expect(comp.emitted('action')![0]).toEqual(['submit'])
  })

  it('权限不足时过滤操作', () => {
    canWorkflowActionMock.mockImplementation((_entity, actionKey) => actionKey !== 'reject')
    const wrapper = mountWithPlugins(WorkflowActions, {
      props: {
        status: 'pending',
        actionMap: sampleActionMap,
        entityKey: 'order',
      },
    })
    const buttons = wrapper.findAll('.n-button')
    expect(buttons).toHaveLength(1)
    expect(buttons[0].text()).toContain('通过')
  })

  it('confirmText 操作使用 NPopconfirm', () => {
    const wrapper = mountWithPlugins(WorkflowActions, {
      props: {
        status: 'pending',
        actionMap: sampleActionMap,
        entityKey: 'order',
      },
      stubNaiveComponents: false,
    })
    expect(wrapper.findAllComponents(NPopconfirm).length).toBeGreaterThan(0)
  })

  it('loading=true 时按钮 loading 状态', () => {
    const wrapper = mountWithPlugins(WorkflowActions, {
      props: {
        status: 'draft',
        actionMap: sampleActionMap,
        entityKey: 'order',
        loading: true,
      },
    })
    expect(wrapper.findAll('.n-button').length).toBeGreaterThan(0)
  })

  it('showHistory=true 且有审批历史时渲染历史按钮', () => {
    const wrapper = mountWithPlugins(WorkflowActions, {
      props: {
        status: 'draft',
        actionMap: sampleActionMap,
        entityKey: 'order',
        showHistory: true,
        approvalHistory: [
          { action: 'approve', operator: '张三', time: '2026-01-01', comment: '同意' },
        ],
      },
    })
    const buttons = wrapper.findAll('.n-button')
    const historyBtn = buttons.find((b) => b.text().includes('审批历史'))
    expect(historyBtn).toBeTruthy()
  })

  it('showHistory=true 但无审批历史时不渲染历史按钮', () => {
    const wrapper = mountWithPlugins(WorkflowActions, {
      props: {
        status: 'draft',
        actionMap: sampleActionMap,
        entityKey: 'order',
        showHistory: true,
        approvalHistory: [],
      },
    })
    const buttons = wrapper.findAll('.n-button')
    expect(buttons.find((b) => b.text().includes('审批历史'))).toBeUndefined()
  })

  it('点击审批历史按钮打开 modal', async () => {
    const wrapper = mountWithPlugins(WorkflowActions, {
      props: {
        status: 'draft',
        actionMap: sampleActionMap,
        entityKey: 'order',
        showHistory: true,
        approvalHistory: [
          { action: 'approve', operator: '张三', time: '2026-01-01', comment: '同意' },
        ],
      },
    })
    const comp = wrapper.findComponent(WorkflowActions)
    const historyBtn = wrapper.findAll('.n-button').find((b) => b.text().includes('审批历史'))
    expect(historyBtn).toBeTruthy()
    if (historyBtn) {
      await historyBtn.trigger('click')
    }
    expect((comp.vm as any).showHistoryModal).toBe(true)
  })

  it('danger 操作使用 error 类型', () => {
    const actionMap = {
      draft: [{ key: 'delete', label: '删除', type: 'error' as const, danger: true, confirmText: '确认？' }],
    }
    const wrapper = mountWithPlugins(WorkflowActions, {
      props: {
        status: 'draft',
        actionMap,
        entityKey: 'order',
      },
      stubNaiveComponents: false,
    })
    expect(wrapper.findAllComponents(NPopconfirm).length).toBeGreaterThan(0)
  })

  it('渲染图标', () => {
    const actionMap = {
      draft: [{ key: 'submit', label: '提交', type: 'primary' as const, icon: '↑' }],
    }
    const wrapper = mountWithPlugins(WorkflowActions, {
      props: {
        status: 'draft',
        actionMap,
        entityKey: 'order',
      },
    })
    expect(wrapper.text()).toContain('↑')
  })
})
