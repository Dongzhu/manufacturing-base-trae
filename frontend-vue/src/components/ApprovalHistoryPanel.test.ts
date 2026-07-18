import { describe, it, expect, vi, beforeEach } from 'vitest'
import { nextTick } from 'vue'
import ApprovalHistoryPanel from './ApprovalHistoryPanel.vue'
import { mountWithPlugins } from '@/test-utils'

const mockListApprovalRecords = vi.fn()
vi.mock('@/api/approval', () => ({
  listApprovalRecords: (...args: unknown[]) => mockListApprovalRecords(...args),
}))

beforeEach(() => {
  mockListApprovalRecords.mockReset()
})

describe('ApprovalHistoryPanel', () => {
  it('无 entityId 时不加载', async () => {
    const wrapper = mountWithPlugins(ApprovalHistoryPanel, {
      props: { entityType: 'order', entityId: '' },
    })
    await nextTick()
    expect(mockListApprovalRecords).not.toHaveBeenCalled()
  })

  it('有 entityId 时调用 listApprovalRecords', async () => {
    mockListApprovalRecords.mockResolvedValue({ data: [] })
    const wrapper = mountWithPlugins(ApprovalHistoryPanel, {
      props: { entityType: 'order', entityId: 'o1' },
    })
    await nextTick()
    await nextTick()
    expect(mockListApprovalRecords).toHaveBeenCalledWith('order', 'o1')
  })

  it('加载失败时 records 为空', async () => {
    mockListApprovalRecords.mockRejectedValue(new Error('network'))
    const wrapper = mountWithPlugins(ApprovalHistoryPanel, {
      props: { entityType: 'order', entityId: 'o1' },
    })
    await nextTick()
    await nextTick()
    expect(wrapper.find('.ref-section').exists()).toBe(false)
  })

  it('加载失败且返回 null data 时 records 为空', async () => {
    mockListApprovalRecords.mockResolvedValue({ data: null })
    const wrapper = mountWithPlugins(ApprovalHistoryPanel, {
      props: { entityType: 'order', entityId: 'o1' },
    })
    await nextTick()
    await nextTick()
    expect(wrapper.find('h3').exists()).toBe(false)
  })

  it('有记录时渲染 timeline', async () => {
    mockListApprovalRecords.mockResolvedValue({
      data: [
        {
          id: 'r1',
          action: 'approve',
          from_status: 'pending',
          to_status: 'approved',
          actor_id: 'u1',
          actor: { display_name: '张三' },
          created_at: '2026-01-01T10:00:00Z',
        },
      ],
    })
    const wrapper = mountWithPlugins(ApprovalHistoryPanel, {
      props: { entityType: 'order', entityId: 'o1' },
    })
    await nextTick()
    await nextTick()
    expect(wrapper.find('h3').text()).toContain('审批历史')
    expect(wrapper.text()).toContain('approve')
    expect(wrapper.text()).toContain('张三')
  })

  it('actor 为 null 时回退显示 actor_id', async () => {
    mockListApprovalRecords.mockResolvedValue({
      data: [
        {
          id: 'r1',
          action: 'submit',
          from_status: 'draft',
          to_status: 'pending',
          actor_id: 'u2',
          actor: null,
          created_at: '2026-01-01T10:00:00Z',
        },
      ],
    })
    const wrapper = mountWithPlugins(ApprovalHistoryPanel, {
      props: { entityType: 'order', entityId: 'o1' },
    })
    await nextTick()
    await nextTick()
    expect(wrapper.text()).toContain('u2')
  })

  it('entityId 变化时重新加载', async () => {
    mockListApprovalRecords.mockResolvedValue({ data: [] })
    const wrapper = mountWithPlugins(ApprovalHistoryPanel, {
      props: { entityType: 'order', entityId: 'o1' },
    })
    await nextTick()
    await nextTick()
    expect(mockListApprovalRecords).toHaveBeenCalledWith('order', 'o1')
    mockListApprovalRecords.mockClear()
    await wrapper.setProps({ entityId: 'o2' })
    await nextTick()
    expect(mockListApprovalRecords).toHaveBeenCalledWith('order', 'o2')
  })

  it('actor 有 username 无 display_name 时显示 username', async () => {
    mockListApprovalRecords.mockResolvedValue({
      data: [
        {
          id: 'r1',
          action: 'reject',
          from_status: 'pending',
          to_status: 'rejected',
          actor_id: 'u3',
          actor: { username: 'lisi' },
          created_at: '2026-01-01T10:00:00Z',
        },
      ],
    })
    const wrapper = mountWithPlugins(ApprovalHistoryPanel, {
      props: { entityType: 'order', entityId: 'o1' },
    })
    await nextTick()
    await nextTick()
    expect(wrapper.text()).toContain('lisi')
  })
})
