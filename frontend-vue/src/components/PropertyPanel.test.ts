import { describe, it, expect, vi } from 'vitest'
import PropertyPanel from './PropertyPanel.vue'
import { mountWithPlugins } from '@/test-utils'

vi.mock('@/utils/visualEditor/layout/templates', () => ({
  LAYOUT_STYLE_PRESETS: [
    { id: 'preset-1', name: '简约', description: '简约风格', style: { background: '#fff', border: '1px solid #eee' } },
    { id: 'preset-2', name: '卡片', description: '卡片风格', style: { background: '#f5f5f5', border: '1px solid #ddd' } },
  ],
}))

const sampleArea = {
  id: 'area-1',
  width: { strategy: 'fixed', value: 300 },
  height: { strategy: 'fixed', value: 100 },
  background: '#ffffff',
  padding: '16px',
  border: '1px solid #e5e6eb',
  borderRadius: '8px',
  position: 'relative',
  flex: '1',
}

function mountPanel(props: Record<string, unknown> = {}) {
  return mountWithPlugins(PropertyPanel, {
    props: {
      selectedArea: sampleArea,
      direction: 'column',
      ...props,
    },
  })
}

describe('PropertyPanel', () => {
  it('渲染布局方向标题', () => {
    const wrapper = mountPanel()
    expect(wrapper.text()).toContain('布局方向')
  })

  it('无 selectedArea 时不渲染区域尺寸', () => {
    const wrapper = mountPanel({ selectedArea: null })
    expect(wrapper.text()).not.toContain('区域尺寸')
  })

  it('有 selectedArea 时渲染区域尺寸', () => {
    const wrapper = mountPanel()
    expect(wrapper.text()).toContain('区域尺寸')
  })

  it('渲染样式预设按钮', () => {
    const wrapper = mountPanel()
    const text = wrapper.text()
    expect(text).toContain('简约')
    expect(text).toContain('卡片')
  })

  it('updateAreaWidthStrategy emit update:selectedArea 带默认值', async () => {
    const wrapper = mountPanel()
    const comp = wrapper.findComponent(PropertyPanel)
    const vm = comp.vm as any
    vm.updateAreaWidthStrategy('percentage')
    const emitted = comp.emitted('update:selectedArea')
    expect(emitted).toBeTruthy()
    const lastCall = emitted![emitted!.length - 1][0]
    expect(lastCall.width.strategy).toBe('percentage')
    expect(lastCall.width.value).toBe(50)
  })

  it('updateAreaWidthStrategy fixed 策略默认 300', async () => {
    const wrapper = mountPanel()
    const comp = wrapper.findComponent(PropertyPanel)
    const vm = comp.vm as any
    vm.updateAreaWidthStrategy('fixed')
    const lastCall = comp.emitted('update:selectedArea')!.slice(-1)[0][0]
    expect(lastCall.width.value).toBe(300)
  })

  it('updateAreaHeightStrategy emit 带高度默认值', async () => {
    const wrapper = mountPanel()
    const comp = wrapper.findComponent(PropertyPanel)
    const vm = comp.vm as any
    vm.updateAreaHeightStrategy('percentage')
    const lastCall = comp.emitted('update:selectedArea')!.slice(-1)[0][0]
    expect(lastCall.height.strategy).toBe('percentage')
    expect(lastCall.height.value).toBe(50)
  })

  it('updateAreaWidth 修改宽度值', async () => {
    const wrapper = mountPanel()
    const comp = wrapper.findComponent(PropertyPanel)
    const vm = comp.vm as any
    vm.updateAreaWidth(500)
    const lastCall = comp.emitted('update:selectedArea')!.slice(-1)[0][0]
    expect(lastCall.width.value).toBe(500)
  })

  it('updateAreaWidth 无 width 时不 emit', async () => {
    const wrapper = mountPanel({ selectedArea: { ...sampleArea, width: undefined } })
    const comp = wrapper.findComponent(PropertyPanel)
    const vm = comp.vm as any
    vm.updateAreaWidth(500)
    expect(comp.emitted('update:selectedArea')).toBeFalsy()
  })

  it('updatePosition emit position 更新', async () => {
    const wrapper = mountPanel()
    const comp = wrapper.findComponent(PropertyPanel)
    const vm = comp.vm as any
    vm.updatePosition('absolute')
    const lastCall = comp.emitted('update:selectedArea')!.slice(-1)[0][0]
    expect(lastCall.position).toBe('absolute')
  })

  it('updatePosition 无 selectedArea 时不 emit', async () => {
    const wrapper = mountPanel({ selectedArea: null })
    const comp = wrapper.findComponent(PropertyPanel)
    const vm = comp.vm as any
    vm.updatePosition('absolute')
    expect(comp.emitted('update:selectedArea')).toBeFalsy()
  })

  it('patchArea 合并属性到 selectedArea', async () => {
    const wrapper = mountPanel()
    const comp = wrapper.findComponent(PropertyPanel)
    const vm = comp.vm as any
    vm.patchArea({ background: '#ff0000', top: '10px' })
    const lastCall = comp.emitted('update:selectedArea')!.slice(-1)[0][0]
    expect(lastCall.background).toBe('#ff0000')
    expect(lastCall.top).toBe('10px')
    expect(lastCall.id).toBe('area-1')
  })

  it('areaBackground computed setter emit background', async () => {
    const wrapper = mountPanel()
    const comp = wrapper.findComponent(PropertyPanel)
    const vm = comp.vm as any
    vm.areaBackground = '#aabbcc'
    const lastCall = comp.emitted('update:selectedArea')!.slice(-1)[0][0]
    expect(lastCall.background).toBe('#aabbcc')
  })

  it('areaPadding computed setter emit padding', async () => {
    const wrapper = mountPanel()
    const comp = wrapper.findComponent(PropertyPanel)
    const vm = comp.vm as any
    vm.areaPadding = '24px'
    const lastCall = comp.emitted('update:selectedArea')!.slice(-1)[0][0]
    expect(lastCall.padding).toBe('24px')
  })

  it('selectedComponent 有值时渲染组件属性', () => {
    const wrapper = mountPanel({
      selectedComponent: { id: 'comp-1', type: 'text', index: 0, area: 'area-1' } as any,
    })
    const html = wrapper.html()
    expect(html).toContain('组件属性')
    expect(html).toContain('comp-1')
  })

  it('无 selectedComponent 时不渲染组件属性', () => {
    const wrapper = mountPanel()
    expect(wrapper.text()).not.toContain('组件属性')
  })

  it('点击预设按钮 emit applyStylePreset', async () => {
    const wrapper = mountPanel()
    const comp = wrapper.findComponent(PropertyPanel)
    const presetButtons = wrapper.findAll('.preset-chip')
    expect(presetButtons.length).toBeGreaterThanOrEqual(1)
    await presetButtons[0].trigger('click')
    expect(comp.emitted('applyStylePreset')).toBeTruthy()
  })

  it('sizeStrategies 包含 5 种策略', () => {
    const wrapper = mountPanel()
    const vm = wrapper.findComponent(PropertyPanel).vm as any
    expect(vm.sizeStrategies).toHaveLength(5)
    expect(vm.sizeStrategies.map((s: any) => s.value)).toEqual(
      expect.arrayContaining(['fixed', 'percentage', 'fraction', 'auto', 'minmax']),
    )
  })

  it('directionOptions 包含 5 种布局方向', () => {
    const wrapper = mountPanel()
    const vm = wrapper.findComponent(PropertyPanel).vm as any
    expect(vm.directionOptions).toHaveLength(5)
  })
})
