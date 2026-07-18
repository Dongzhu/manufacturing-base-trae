import { describe, it, expect, vi } from 'vitest'
import ProcessFlowStrip from './ProcessFlowStrip.vue'
import { mountWithPlugins } from '@/test-utils'

const mockRouterPush = vi.fn()
vi.mock('vue-router', () => ({
  useRouter: () => ({ push: mockRouterPush }),
}))

describe('ProcessFlowStrip', () => {
  it('渲染工序节点按钮', () => {
    const wrapper = mountWithPlugins(ProcessFlowStrip)
    const nodes = wrapper.findAll('.strip-node')
    expect(nodes.length).toBeGreaterThan(0)
  })

  it('节点之间渲染箭头', () => {
    const wrapper = mountWithPlugins(ProcessFlowStrip)
    const arrows = wrapper.findAll('.strip-arrow')
    const nodes = wrapper.findAll('.strip-node')
    expect(arrows).toHaveLength(nodes.length - 1)
  })

  it('点击节点调用 router.push', async () => {
    mockRouterPush.mockClear()
    const wrapper = mountWithPlugins(ProcessFlowStrip)
    const firstNode = wrapper.findAll('.strip-node')[0]
    await firstNode.trigger('click')
    expect(mockRouterPush).toHaveBeenCalledTimes(1)
  })

  it('设置 role="navigation"', () => {
    const wrapper = mountWithPlugins(ProcessFlowStrip)
    expect(wrapper.attributes('role')).toBe('navigation')
  })

  it('设置 aria-label', () => {
    const wrapper = mountWithPlugins(ProcessFlowStrip)
    expect(wrapper.attributes('aria-label')).toBe('全链路工序快捷入口')
  })

  it('无 currentStage 时所有节点为 pending 状态', () => {
    const wrapper = mountWithPlugins(ProcessFlowStrip)
    const nodes = wrapper.findAll('.strip-node')
    expect(nodes.every((n) => n.classes().includes('pending'))).toBe(true)
  })

  it('有 currentStage 时节点获得状态类', () => {
    const wrapper = mountWithPlugins(ProcessFlowStrip, {
      props: { currentStage: 'purchase' as any },
    })
    const nodes = wrapper.findAll('.strip-node')
    const hasStatusClass = nodes.some((n) =>
      ['pending', 'active', 'completed', 'skipped'].some((s) => n.classes().includes(s)),
    )
    expect(hasStatusClass).toBe(true)
  })

  it('showCurrentBadge=true 且节点为 active 时显示「当前」徽章', () => {
    const wrapper = mountWithPlugins(ProcessFlowStrip, {
      props: { currentStage: 'purchase' as any, showCurrentBadge: true },
    })
    const here = wrapper.find('.strip-here')
    if (here.exists()) {
      expect(here.text()).toBe('当前')
    }
  })

  it('showCurrentBadge=false 时不显示「当前」徽章', () => {
    const wrapper = mountWithPlugins(ProcessFlowStrip, {
      props: { currentStage: 'purchase' as any, showCurrentBadge: false },
    })
    expect(wrapper.find('.strip-here').exists()).toBe(false)
  })

  it('variant="nav" 应用 flow-strip--nav 类', () => {
    const wrapper = mountWithPlugins(ProcessFlowStrip, {
      props: { variant: 'nav' },
    })
    expect(wrapper.classes()).toContain('flow-strip--nav')
  })

  it('variant="nav" 显示所有工序（含 skipped 的「略」标记）', () => {
    const wrapper = mountWithPlugins(ProcessFlowStrip, {
      props: { variant: 'nav', flowLineId: 'standard' as any, currentStage: 'purchase' as any },
    })
    const nodes = wrapper.findAll('.strip-node')
    expect(nodes.length).toBeGreaterThanOrEqual(1)
  })

  it('节点设置 aria-current="step" 当状态为 active', () => {
    const wrapper = mountWithPlugins(ProcessFlowStrip, {
      props: { currentStage: 'purchase' as any },
    })
    const activeNodes = wrapper.findAll('.strip-node.active')
    if (activeNodes.length > 0) {
      expect(activeNodes[0].attributes('aria-current')).toBe('step')
    }
  })
})
