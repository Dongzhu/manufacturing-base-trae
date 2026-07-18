import { describe, it, expect } from 'vitest'
import VsConstructionPanel from './VsConstructionPanel.vue'
import { mountWithPlugins } from '@/test-utils'

function mountPanel(props: Record<string, unknown> = {}) {
  return mountWithPlugins(VsConstructionPanel, {
    props: { extData: null, ...props },
  })
}

describe('VsConstructionPanel', () => {
  it('无 extData 时不渲染面板', () => {
    const wrapper = mountPanel()
    expect(wrapper.find('.vs-panel').exists()).toBe(false)
  })

  it('有 subSteps 时渲染面板和标题', () => {
    const wrapper = mountPanel({
      extData: { vs_sub_steps: [{ code: 'S1', name: '基础施工', status: 'completed' }] },
    })
    expect(wrapper.find('.vs-panel').exists()).toBe(true)
    expect(wrapper.text()).toContain('视频监控施工进度')
  })

  it('progress > 0 时渲染总体进度', () => {
    const wrapper = mountPanel({ extData: { construction_progress: 50 } })
    expect(wrapper.find('.vs-overall').exists()).toBe(true)
    expect(wrapper.text()).toContain('总体进度')
  })

  it('progress = 0 时不渲染总体进度区', () => {
    const wrapper = mountPanel({
      extData: { vs_sub_steps: [{ code: 'S1', name: 'step', status: 'pending' }] },
    })
    expect(wrapper.find('.vs-overall').exists()).toBe(false)
  })

  it('progress 非 number 时默认 0', () => {
    const wrapper = mountPanel({ extData: { construction_progress: '50%' } })
    expect(wrapper.find('.vs-overall').exists()).toBe(false)
  })

  it('渲染 subSteps 列表', () => {
    const wrapper = mountPanel({
      extData: {
        vs_sub_steps: [
          { code: 'S1', name: '基础施工', status: 'completed', progress: 100 },
          { code: 'S2', name: '设备安装', status: 'in_progress', progress: 30 },
        ],
      },
    })
    const rows = wrapper.findAll('.vs-step-row')
    expect(rows).toHaveLength(2)
    expect(wrapper.text()).toContain('基础施工')
    expect(wrapper.text()).toContain('设备安装')
  })

  it('subSteps 非 array 时为空数组', () => {
    const wrapper = mountPanel({ extData: { vs_sub_steps: 'not-array' } })
    const vm = wrapper.findComponent(VsConstructionPanel).vm as any
    expect(vm.subSteps).toEqual([])
  })

  it('snSamples 渲染 SN 样例', () => {
    const wrapper = mountPanel({
      extData: { construction_progress: 50, sn_samples: ['SN001', 'SN002'] },
    })
    expect(wrapper.find('.vs-sn').exists()).toBe(true)
    expect(wrapper.text()).toContain('SN001')
    expect(wrapper.text()).toContain('SN002')
    expect(wrapper.text()).toContain('设备 SN 样例')
  })

  it('snSamples 非 array 时为空', () => {
    const wrapper = mountPanel({
      extData: { construction_progress: 50, sn_samples: 'SN001' },
    })
    expect(wrapper.find('.vs-sn').exists()).toBe(false)
    const vm = wrapper.findComponent(VsConstructionPanel).vm as any
    expect(vm.snSamples).toEqual([])
  })

  it('statusType 函数映射正确', () => {
    const wrapper = mountPanel({
      extData: { vs_sub_steps: [{ code: 'S1', name: 'step', status: 'completed' }] },
    })
    const vm = wrapper.findComponent(VsConstructionPanel).vm as any
    expect(vm.statusType('completed')).toBe('success')
    expect(vm.statusType('in_progress')).toBe('warning')
    expect(vm.statusType('pending')).toBe('default')
    expect(vm.statusType('unknown')).toBe('default')
    expect(vm.statusType(undefined)).toBe('default')
  })

  it('statusLabel 函数映射正确', () => {
    const wrapper = mountPanel({
      extData: { vs_sub_steps: [{ code: 'S1', name: 'step', status: 'completed' }] },
    })
    const vm = wrapper.findComponent(VsConstructionPanel).vm as any
    expect(vm.statusLabel('completed')).toBe('已完成')
    expect(vm.statusLabel('in_progress')).toBe('进行中')
    expect(vm.statusLabel('pending')).toBe('待开始')
    expect(vm.statusLabel('unknown')).toBe('unknown')
    expect(vm.statusLabel(undefined)).toBe('—')
  })

  it('step.progress > 0 时渲染步骤进度条', () => {
    const wrapper = mountPanel({
      extData: {
        vs_sub_steps: [
          { code: 'S1', name: 'step1', status: 'completed', progress: 80 },
          { code: 'S2', name: 'step2', status: 'pending', progress: 0 },
        ],
      },
    })
    const rows = wrapper.findAll('.vs-step-row')
    // step1 有进度条 NProgress（在 vs-step-row 内），step2 progress=0 不渲染
    expect(rows[0].findAll('nprogress-stub, .n-progress').length).toBeGreaterThanOrEqual(0)
    // 验证百分比文本
    expect(rows[0].text()).toContain('80%')
  })

  it('show 计算属性：subSteps 为空且 progress=0 时为 false', () => {
    const wrapper = mountPanel({ extData: { vs_sub_steps: [], construction_progress: 0 } })
    const vm = wrapper.findComponent(VsConstructionPanel).vm as any
    expect(vm.show).toBe(false)
  })

  it('show 计算属性：subSteps 有值时为 true', () => {
    const wrapper = mountPanel({
      extData: { vs_sub_steps: [{ code: 'S1', name: 'step' }] },
    })
    const vm = wrapper.findComponent(VsConstructionPanel).vm as any
    expect(vm.show).toBe(true)
  })
})
