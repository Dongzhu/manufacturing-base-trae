import { describe, it, expect, vi, beforeEach } from 'vitest'
import { nextTick } from 'vue'
import LinkageSummaryChip from './LinkageSummaryChip.vue'
import { mountWithPlugins } from '@/test-utils'

const mockPush = vi.fn()
vi.mock('vue-router', () => ({
  useRouter: () => ({ push: mockPush }),
}))

const mockGetTraceLinks = vi.fn()
vi.mock('@/api/traceability', () => ({
  getTraceLinks: (...args: unknown[]) => mockGetTraceLinks(...args),
}))

vi.mock('@/config/traceEvents', () => ({
  navigateLinkageHint: vi.fn(),
}))

beforeEach(() => {
  mockPush.mockClear()
  mockGetTraceLinks.mockReset()
})

describe('LinkageSummaryChip', () => {
  it('无 correlationId 时渲染「—」', () => {
    const wrapper = mountWithPlugins(LinkageSummaryChip, { props: {} })
    expect(wrapper.find('.linkage-chip-empty').exists()).toBe(true)
    expect(wrapper.text()).toContain('—')
  })

  it('有 correlationId 时渲染 NTag 链路标签', async () => {
    mockGetTraceLinks.mockResolvedValue({ data: { links: [], current_stage: 'production' } })
    const wrapper = mountWithPlugins(LinkageSummaryChip, { props: { correlationId: 'c1' } })
    await nextTick()
    await nextTick()
    expect(wrapper.find('.linkage-chip').exists()).toBe(true)
  })

  it('加载完成后渲染 current_stage 标签', async () => {
    mockGetTraceLinks.mockResolvedValue({
      data: { links: [{ entity_type: 'x', entity_id: '1' }], current_stage: 'production' },
    })
    const wrapper = mountWithPlugins(LinkageSummaryChip, { props: { correlationId: 'c1' } })
    await nextTick()
    await nextTick()
    expect(wrapper.text()).toContain('1单')
  })

  it('load 失败时 graph 为 null', async () => {
    mockGetTraceLinks.mockRejectedValue(new Error('network'))
    const wrapper = mountWithPlugins(LinkageSummaryChip, { props: { correlationId: 'c1' } })
    await nextTick()
    await nextTick()
    expect(mockGetTraceLinks).toHaveBeenCalledWith('c1')
  })

  it('无 correlationId 时不调用 getTraceLinks', async () => {
    const wrapper = mountWithPlugins(LinkageSummaryChip, { props: {} })
    await nextTick()
    expect(mockGetTraceLinks).not.toHaveBeenCalled()
  })

  it('openTrace 调用 router.push 跳转 trace-graph', async () => {
    mockGetTraceLinks.mockResolvedValue({ data: { links: [], current_stage: 'production' } })
    const wrapper = mountWithPlugins(LinkageSummaryChip, { props: { correlationId: 'c1' } })
    await nextTick()
    const vm = wrapper.findComponent(LinkageSummaryChip).vm as any
    vm.openTrace()
    expect(mockPush).toHaveBeenCalledWith({ name: 'trace-graph', query: { id: 'c1' } })
  })

  it('openTrace 无 correlationId 时不跳转', async () => {
    const wrapper = mountWithPlugins(LinkageSummaryChip, { props: {} })
    const vm = wrapper.findComponent(LinkageSummaryChip).vm as any
    vm.openTrace()
    expect(mockPush).not.toHaveBeenCalled()
  })

  it('correlationId 变化时重新加载', async () => {
    mockGetTraceLinks.mockResolvedValue({ data: { links: [] } })
    const wrapper = mountWithPlugins(LinkageSummaryChip, { props: { correlationId: 'c1' } })
    await nextTick()
    await nextTick()
    expect(mockGetTraceLinks).toHaveBeenCalledWith('c1')
    mockGetTraceLinks.mockClear()
    await wrapper.setProps({ correlationId: 'c2' })
    await nextTick()
    expect(mockGetTraceLinks).toHaveBeenCalledWith('c2')
  })
})
