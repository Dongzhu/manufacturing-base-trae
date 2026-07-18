import { describe, it, expect, vi, beforeEach } from 'vitest'
import { mountWithPlugins } from '@/test-utils'
import ProcessFlowChain from '@/components/ProcessFlowChain.vue'

const { mockPush } = vi.hoisted(() => ({ mockPush: vi.fn() }))

vi.mock('vue-router', () => ({
  useRouter: () => ({ push: mockPush }),
}))

describe('ProcessFlowChain', () => {
  beforeEach(() => {
    mockPush.mockReset()
  })

  it('默认渲染标准流的 10 个工序节点', () => {
    const wrapper = mountWithPlugins(ProcessFlowChain)
    const nodes = wrapper.findAll('.chain-node')
    expect(nodes).toHaveLength(10)
  })

  it('渲染阶段图例文字', () => {
    const wrapper = mountWithPlugins(ProcessFlowChain)
    expect(wrapper.find('.phase-legend').exists()).toBe(true)
    expect(wrapper.text()).toContain('供方制造')
    expect(wrapper.text()).toContain('现场交付')
    expect(wrapper.text()).toContain('闭环收尾')
  })

  it('渲染底部脚注说明', () => {
    const wrapper = mountWithPlugins(ProcessFlowChain)
    expect(wrapper.find('.chain-footnote').exists()).toBe(true)
    expect(wrapper.text()).toContain('自下而上为时间顺序')
  })

  it('compact 模式隐藏图例和脚注且节点带 compact 类', () => {
    const wrapper = mountWithPlugins(ProcessFlowChain, {
      props: { compact: true },
    })
    expect(wrapper.find('.phase-legend').exists()).toBe(false)
    expect(wrapper.find('.chain-footnote').exists()).toBe(false)
    const nodes = wrapper.findAll('.chain-node')
    expect(nodes.length).toBeGreaterThan(0)
    expect(nodes[0].classes()).toContain('compact')
  })

  it('showPhaseLabels=false 隐藏图例', () => {
    const wrapper = mountWithPlugins(ProcessFlowChain, {
      props: { showPhaseLabels: false },
    })
    expect(wrapper.find('.phase-legend').exists()).toBe(false)
  })

  it('direct-ship 流线渲染 8 个节点', () => {
    const wrapper = mountWithPlugins(ProcessFlowChain, {
      props: { flowLineId: 'direct-ship' },
    })
    expect(wrapper.findAll('.chain-node')).toHaveLength(8)
  })

  it('service-only 流线渲染 4 个节点', () => {
    const wrapper = mountWithPlugins(ProcessFlowChain, {
      props: { flowLineId: 'service-only' },
    })
    expect(wrapper.findAll('.chain-node')).toHaveLength(4)
  })

  it('节点之间渲染箭头（节点数 - 1）', () => {
    const wrapper = mountWithPlugins(ProcessFlowChain)
    const nodes = wrapper.findAll('.chain-node')
    const arrows = wrapper.findAll('.chain-arrow')
    expect(arrows).toHaveLength(nodes.length - 1)
  })

  it('点击节点触发路由跳转', async () => {
    const wrapper = mountWithPlugins(ProcessFlowChain)
    const nodes = wrapper.findAll('.chain-node')
    await nodes[0].trigger('click')
    expect(mockPush).toHaveBeenCalledTimes(1)
    expect(mockPush).toHaveBeenCalledWith(
      expect.objectContaining({ name: expect.any(String) }),
    )
  })

  it('currentStage 让对应节点变为 active 且之前的节点为 completed', () => {
    const wrapper = mountWithPlugins(ProcessFlowChain, {
      props: { currentStage: 'production' },
    })
    const nodes = wrapper.findAll('.chain-node')
    // 反序排列：nodes[last] = procurement(completed), nodes[last-1] = quality_incoming(completed), nodes[last-2] = production(active)
    expect(nodes[nodes.length - 1].classes()).toContain('completed')
    expect(nodes[nodes.length - 2].classes()).toContain('completed')
    expect(nodes[nodes.length - 3].classes()).toContain('active')
    // active 节点显示"进行中"标记
    expect(nodes[nodes.length - 3].find('.node-badge').text()).toContain('进行中')
    // completed 节点显示"已完成"标记
    expect(nodes[nodes.length - 1].find('.node-badge.done').exists()).toBe(true)
  })

  it('未提供 currentStage 时所有节点为 pending', () => {
    const wrapper = mountWithPlugins(ProcessFlowChain)
    const nodes = wrapper.findAll('.chain-node')
    for (const node of nodes) {
      expect(node.classes()).toContain('pending')
    }
    // 不应出现 badge
    expect(wrapper.find('.node-badge').exists()).toBe(false)
  })
})
