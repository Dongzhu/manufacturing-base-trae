import { describe, it, expect, vi, beforeEach } from 'vitest'
import { mountWithPlugins } from '@/test-utils'
import TraceTimeline from '@/components/TraceTimeline.vue'
import type { TraceTimelineEntry } from '@/config/traceEvents'

const { mockPush } = vi.hoisted(() => ({ mockPush: vi.fn() }))

vi.mock('vue-router', () => ({
  useRouter: () => ({ push: mockPush }),
}))

const sampleItems: TraceTimelineEntry[] = [
  {
    id: '1',
    eventType: 'PURCHASE_ORDER_shipped',
    aggregateType: 'purchase_order',
    aggregateId: 'po-1',
    eventData: { order_no: 'PO-001' },
    occurredAt: '2024-01-01T10:00:00',
  },
  {
    id: '2',
    eventType: 'PRODUCTION_ORDER_completed',
    aggregateType: 'production_order',
    aggregateId: 'po-2',
    eventData: { order_no: 'WO-001' },
    occurredAt: '2024-01-02T10:00:00',
  },
]

const correlationItem: TraceTimelineEntry = {
  id: '0',
  eventType: 'correlation',
  aggregateType: 'correlation',
  label: 'TraceID',
  correlationId: 'corr-1',
  occurredAt: '2024-01-01T00:00:00',
}

describe('TraceTimeline', () => {
  beforeEach(() => {
    mockPush.mockReset()
  })

  it('items 为空时渲染默认空状态文本', () => {
    const wrapper = mountWithPlugins(TraceTimeline, {
      props: { items: [] },
    })
    expect(wrapper.find('.trace-empty').exists()).toBe(true)
    expect(wrapper.text()).toContain('暂无追溯记录')
  })

  it('自定义 emptyText 文本', () => {
    const wrapper = mountWithPlugins(TraceTimeline, {
      props: { items: [], emptyText: '暂无数据' },
    })
    expect(wrapper.text()).toContain('暂无数据')
  })

  it('有条目时不渲染空状态', () => {
    const wrapper = mountWithPlugins(TraceTimeline, {
      props: { items: sampleItems },
    })
    expect(wrapper.find('.trace-empty').exists()).toBe(false)
    expect(wrapper.findAll('.trace-item-body')).toHaveLength(2)
  })

  it('渲染条目描述文本', () => {
    const wrapper = mountWithPlugins(TraceTimeline, {
      props: { items: sampleItems },
    })
    // PURCHASE_ORDER_shipped 对应描述
    expect(wrapper.text()).toContain('供应商已发货，等待仓库收货确认')
    // PRODUCTION_ORDER_completed 对应描述
    expect(wrapper.text()).toContain('生产任务完成，等待成品入库与成品检验')
  })

  it('渲染单号信息', () => {
    const wrapper = mountWithPlugins(TraceTimeline, {
      props: { items: sampleItems },
    })
    expect(wrapper.text()).toContain('PO-001')
    expect(wrapper.text()).toContain('WO-001')
  })

  it('渲染关联链接按钮', () => {
    const wrapper = mountWithPlugins(TraceTimeline, {
      props: { items: sampleItems },
    })
    const linkButtons = wrapper.findAll('.trace-links .n-button')
    expect(linkButtons.length).toBeGreaterThan(0)
  })

  it('点击链接按钮触发路由跳转', async () => {
    const wrapper = mountWithPlugins(TraceTimeline, {
      props: { items: sampleItems },
    })
    const linkButton = wrapper.find('.trace-links .n-button')
    await linkButton.trigger('click')
    expect(mockPush).toHaveBeenCalledTimes(1)
  })

  it('highlightEntityId 匹配时给对应节点加高亮类', () => {
    const wrapper = mountWithPlugins(TraceTimeline, {
      props: { items: sampleItems, highlightEntityId: 'po-1' },
    })
    const bodies = wrapper.findAll('.trace-item-body')
    // 至少有一个高亮
    const highlighted = bodies.filter((b) =>
      b.classes().includes('trace-item-body--highlight'),
    )
    expect(highlighted).toHaveLength(1)
    expect(highlighted[0].text()).toContain('PO-001')
  })

  it('correlation 条目标题为"链路起点"并显示全链路链接', () => {
    const wrapper = mountWithPlugins(TraceTimeline, {
      props: { items: [correlationItem, ...sampleItems] },
    })
    expect(wrapper.text()).toContain('链路起点')
    expect(wrapper.text()).toContain('打开全链路追溯图谱')
  })

  it('sortMode=time_desc 时按时间倒序排列', () => {
    const wrapper = mountWithPlugins(TraceTimeline, {
      props: { items: sampleItems, sortMode: 'time_desc' },
    })
    const bodies = wrapper.findAll('.trace-item-body')
    expect(bodies).toHaveLength(2)
    // 倒序：WO-001 (2024-01-02) 在前，PO-001 (2024-01-01) 在后
    expect(bodies[0].text()).toContain('WO-001')
    expect(bodies[1].text()).toContain('PO-001')
  })

  it('sortMode=stage_asc 时显示工序标签', () => {
    const wrapper = mountWithPlugins(TraceTimeline, {
      props: { items: sampleItems, sortMode: 'stage_asc' },
    })
    // showStageTag 在 sortMode 以 'stage_' 开头时为 true
    // 工序标签会显示在 header 插槽中
    const tags = wrapper.findAll('.n-tag')
    expect(tags.length).toBeGreaterThan(0)
  })
})
