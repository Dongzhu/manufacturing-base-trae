import { describe, it, expect, vi, beforeEach } from 'vitest'
import ReferenceListPanel from './ReferenceListPanel.vue'
import { mountWithPlugins } from '@/test-utils'

const mockNavigate = vi.fn()
vi.mock('vue-router', () => ({
  useRouter: () => ({ push: vi.fn() }),
}))

vi.mock('@/config/traceEvents', () => ({
  navigateLinkageHint: (...args: unknown[]) => mockNavigate(...args),
}))

vi.mock('@/config/displayLabels', () => ({
  formatEntityType: (t: string) => `类型:${t}`,
  formatStatus: (s: string) => `状态:${s}`,
}))

beforeEach(() => {
  mockNavigate.mockClear()
})

describe('ReferenceListPanel', () => {
  it('items 为空数组时渲染空状态', () => {
    const wrapper = mountWithPlugins(ReferenceListPanel, {
      props: { title: '关联单据', items: [] },
    })
    expect(wrapper.find('.ref-section--empty').exists()).toBe(true)
    expect(wrapper.text()).toContain('暂无引用记录')
  })

  it('items 为 undefined 时不渲染', () => {
    const wrapper = mountWithPlugins(ReferenceListPanel, {
      props: { title: '关联单据' },
    })
    expect(wrapper.find('.ref-section').exists()).toBe(false)
  })

  it('有 items 时渲染列表', () => {
    const wrapper = mountWithPlugins(ReferenceListPanel, {
      props: {
        title: '关联单据',
        items: [
          { entity_type: 'order', entity_id: '1', doc_no: 'ORD-001', label: '销售单', status: 'approved' },
        ],
      },
    })
    expect(wrapper.find('.ref-list').exists()).toBe(true)
    expect(wrapper.text()).toContain('ORD-001')
    expect(wrapper.text()).toContain('销售单')
  })

  it('标题显示数量', () => {
    const wrapper = mountWithPlugins(ReferenceListPanel, {
      props: {
        title: '关联单据',
        items: [
          { entity_type: 'order', entity_id: '1', doc_no: 'A' },
          { entity_type: 'order', entity_id: '2', doc_no: 'B' },
        ],
      },
    })
    expect(wrapper.find('h3').text()).toContain('关联单据（2）')
  })

  it('点击 item 调用 navigateLinkageHint', async () => {
    const wrapper = mountWithPlugins(ReferenceListPanel, {
      props: {
        title: '关联单据',
        items: [
          { entity_type: 'order', entity_id: 'o1', doc_no: 'ORD-001', route_hint: '/orders/o1' },
        ],
      },
    })
    await wrapper.find('.ref-item').trigger('click')
    expect(mockNavigate).toHaveBeenCalled()
  })

  it('无 status 时不渲染状态标签', () => {
    const wrapper = mountWithPlugins(ReferenceListPanel, {
      props: {
        title: '关联单据',
        items: [
          { entity_type: 'order', entity_id: '1', doc_no: 'A' },
        ],
      },
    })
    const tags = wrapper.findAll('.n-tag')
    expect(tags.length).toBe(1)
  })

  it('无 label 时不渲染 label span', () => {
    const wrapper = mountWithPlugins(ReferenceListPanel, {
      props: {
        title: '关联单据',
        items: [
          { entity_type: 'order', entity_id: '1', doc_no: 'A' },
        ],
      },
    })
    expect(wrapper.find('.ref-label').exists()).toBe(false)
  })

  it('有 label 时渲染 label', () => {
    const wrapper = mountWithPlugins(ReferenceListPanel, {
      props: {
        title: '关联单据',
        items: [
          { entity_type: 'order', entity_id: '1', doc_no: 'A', label: '重要' },
        ],
      },
    })
    expect(wrapper.find('.ref-label').text()).toBe('重要')
  })
})
