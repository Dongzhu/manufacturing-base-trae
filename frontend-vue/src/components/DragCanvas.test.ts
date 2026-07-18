import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { NEmpty, NTag } from 'naive-ui'
import DragCanvas from './DragCanvas.vue'
import { mountWithPlugins } from '@/test-utils'
import type { LayoutConfig, LayoutComponent } from '@/api/quality'

beforeEach(() => {
  document.body.innerHTML = ''
})

afterEach(() => {
  document.body.innerHTML = ''
  vi.restoreAllMocks()
})

function makeComponent(overrides: Partial<LayoutComponent> = {}): LayoutComponent {
  return {
    id: 'comp-' + Math.random().toString(36).slice(2, 8),
    type: 'text',
    props: { title: '默认组件' },
    ...overrides,
  }
}

function makeConfig(components: LayoutComponent[] = [], style = ''): LayoutConfig {
  return { components, style }
}

function mountCanvas(props: Record<string, unknown> = {}) {
  return mountWithPlugins(DragCanvas, {
    props: {
      config: makeConfig(),
      selectedId: null,
      hiddenIds: [],
      lockedIds: [],
      areaStyle: '',
      ...props,
    },
    global: {
      stubs: {
        [NEmpty.name]: {
          props: ['description'],
          template: '<div class="n-empty">{{ description }}</div>',
        },
        [NTag.name]: {
          props: ['size'],
          template: '<span class="n-tag"><slot /></span>',
        },
      },
    },
  })
}

function makeDragEvent(overrides: Partial<DragEvent> = {}): DragEvent {
  const dt = {
    getData: vi.fn((type: string) => (type === 'application/x-component-type' ? 'header' : type === 'application/x-component-id' ? 'comp-1' : '')),
    setData: vi.fn(),
    dropEffect: 'copy',
    effectAllowed: 'move',
  } as any
  return {
    preventDefault: vi.fn(),
    stopPropagation: vi.fn(),
    dataTransfer: dt,
    clientX: 100,
    clientY: 100,
    currentTarget: {
      getBoundingClientRect: () => ({ top: 0, left: 0, width: 200, height: 50, right: 200, bottom: 50, x: 0, y: 0, toJSON: () => ({}) }),
    } as any,
    ...overrides,
  } as DragEvent
}

describe('DragCanvas', () => {
  it('config 为 null 时显示空状态', () => {
    const wrapper = mountCanvas({ config: null })
    expect(wrapper.find('.canvas-empty').exists()).toBe(true)
    expect(wrapper.text()).toContain('从组件面板拖拽组件到此处')
  })

  it('config.components 为空数组时显示空状态', () => {
    const wrapper = mountCanvas({ config: makeConfig([]) })
    expect(wrapper.find('.canvas-empty').exists()).toBe(true)
  })

  it('有组件时渲染组件列表', () => {
    const comp = makeComponent({ id: 'c1', type: 'text', props: { title: '标题' } })
    const wrapper = mountCanvas({ config: makeConfig([comp]) })
    expect(wrapper.find('.canvas-components').exists()).toBe(true)
    expect(wrapper.find('.canvas-item').exists()).toBe(true)
  })

  it('组件 data-component-id 属性正确', () => {
    const comp = makeComponent({ id: 'c-special' })
    const wrapper = mountCanvas({ config: makeConfig([comp]) })
    expect(wrapper.find('[data-component-id="c-special"]').exists()).toBe(true)
  })

  it('选中组件添加 selected class', () => {
    const comp = makeComponent({ id: 'c-selected' })
    const wrapper = mountCanvas({ config: makeConfig([comp]), selectedId: 'c-selected' })
    expect(wrapper.find('.canvas-item.selected').exists()).toBe(true)
  })

  it('隐藏的组件添加 hidden class', () => {
    const comp = makeComponent({ id: 'c-hidden' })
    const wrapper = mountCanvas({ config: makeConfig([comp]), hiddenIds: ['c-hidden'] })
    expect(wrapper.find('.canvas-item.hidden').exists()).toBe(true)
  })

  it('锁定的组件添加 locked class', () => {
    const comp = makeComponent({ id: 'c-locked' })
    const wrapper = mountCanvas({ config: makeConfig([comp]), lockedIds: ['c-locked'] })
    expect(wrapper.find('.canvas-item.locked').exists()).toBe(true)
  })

  it('点击组件触发 select 事件', async () => {
    const comp = makeComponent({ id: 'c-click' })
    const wrapper = mountCanvas({ config: makeConfig([comp]) })
    const cv = wrapper.findComponent(DragCanvas)
    await wrapper.find('.canvas-item').trigger('click')
    expect(cv.emitted('select')).toBeTruthy()
    expect(cv.emitted('select')![0]).toEqual(['c-click'])
  })

  it('点击上移按钮触发 moveUp 事件', async () => {
    const comp = makeComponent({ id: 'c-up' })
    const wrapper = mountCanvas({ config: makeConfig([comp]) })
    const cv = wrapper.findComponent(DragCanvas)
    const btn = wrapper.find('button[title="上移"]')
    await btn.trigger('click')
    expect(cv.emitted('moveUp')).toBeTruthy()
    expect(cv.emitted('moveUp')![0]).toEqual(['c-up'])
  })

  it('点击下移按钮触发 moveDown 事件', async () => {
    const comp = makeComponent({ id: 'c-down' })
    const wrapper = mountCanvas({ config: makeConfig([comp]) })
    const cv = wrapper.findComponent(DragCanvas)
    const btn = wrapper.find('button[title="下移"]')
    await btn.trigger('click')
    expect(cv.emitted('moveDown')).toBeTruthy()
    expect(cv.emitted('moveDown')![0]).toEqual(['c-down'])
  })

  it('点击复制按钮触发 duplicate 事件', async () => {
    const comp = makeComponent({ id: 'c-dup' })
    const wrapper = mountCanvas({ config: makeConfig([comp]) })
    const cv = wrapper.findComponent(DragCanvas)
    const btn = wrapper.find('button[title="复制"]')
    await btn.trigger('click')
    expect(cv.emitted('duplicate')).toBeTruthy()
    expect(cv.emitted('duplicate')![0]).toEqual(['c-dup'])
  })

  it('点击删除按钮触发 delete 事件', async () => {
    const comp = makeComponent({ id: 'c-del' })
    const wrapper = mountCanvas({ config: makeConfig([comp]) })
    const cv = wrapper.findComponent(DragCanvas)
    const btn = wrapper.find('button[title="删除"]')
    await btn.trigger('click')
    expect(cv.emitted('delete')).toBeTruthy()
    expect(cv.emitted('delete')![0]).toEqual(['c-del'])
  })

  it('调用 onCanvasDrop 触发 paletteDrop 事件', () => {
    const wrapper = mountCanvas()
    const cv = wrapper.findComponent(DragCanvas)
    const vm = cv.vm as any
    const evt = makeDragEvent()
    vm.onCanvasDrop(evt)
    expect(cv.emitted('paletteDrop')).toBeTruthy()
    const payload = cv.emitted('paletteDrop')![0][0] as any
    expect(payload.type).toBe('header')
  })

  it('调用 onDropOnItem 触发 drop 事件', () => {
    const comp = makeComponent({ id: 'c-target' })
    const wrapper = mountCanvas({ config: makeConfig([comp]) })
    const cv = wrapper.findComponent(DragCanvas)
    const vm = cv.vm as any
    const evt = makeDragEvent()
    vm.onDropOnItem(evt, comp)
    expect(cv.emitted('drop')).toBeTruthy()
    const payload = cv.emitted('drop')![0][0] as any
    expect(payload.sourceId).toBe('comp-1')
    expect(payload.targetId).toBe('c-target')
  })

  it('调用 onDropOnItem 触发 paletteDrop 事件（无 componentId 时）', () => {
    const comp = makeComponent({ id: 'c-target2' })
    const wrapper = mountCanvas({ config: makeConfig([comp]) })
    const cv = wrapper.findComponent(DragCanvas)
    const vm = cv.vm as any
    const evt = makeDragEvent({
      dataTransfer: {
        getData: vi.fn((type: string) => (type === 'application/x-component-type' ? 'header' : '')),
        setData: vi.fn(),
        dropEffect: 'copy',
        effectAllowed: 'move',
      } as any,
    } as any)
    vm.onDropOnItem(evt, comp)
    expect(cv.emitted('paletteDrop')).toBeTruthy()
  })

  it('componentList computed 扁平化嵌套组件', () => {
    const child = makeComponent({ id: 'c-child', type: 'text' })
    const parent = makeComponent({ id: 'c-parent', type: 'section', children: [child] })
    const wrapper = mountCanvas({ config: makeConfig([parent]) })
    const vm = wrapper.findComponent(DragCanvas).vm as any
    expect(vm.componentList).toHaveLength(2)
    expect(vm.componentList[0].comp.id).toBe('c-parent')
    expect(vm.componentList[0].level).toBe(0)
    expect(vm.componentList[1].comp.id).toBe('c-child')
    expect(vm.componentList[1].level).toBe(1)
  })

  it('componentList 处理 null config', () => {
    const wrapper = mountCanvas({ config: null })
    const vm = wrapper.findComponent(DragCanvas).vm as any
    expect(vm.componentList).toHaveLength(0)
  })

  it('getComponentLabel 返回组件 type', () => {
    const wrapper = mountCanvas()
    const vm = wrapper.findComponent(DragCanvas).vm as any
    const label = vm.getComponentLabel({ id: 'x', type: 'heading', props: {} })
    expect(label).toBe('heading')
  })

  it('getComponentLabel 处理空 type', () => {
    const wrapper = mountCanvas()
    const vm = wrapper.findComponent(DragCanvas).vm as any
    const label = vm.getComponentLabel({ id: 'x', type: '', props: {} })
    expect(label).toBe('未知')
  })

  it('getPositionStyle 返回不同位置的样式对象', () => {
    const wrapper = mountCanvas()
    const vm = wrapper.findComponent(DragCanvas).vm as any
    expect(vm.getPositionStyle({ type: 'before', targetId: 'x' })).toHaveProperty('borderTop')
    expect(vm.getPositionStyle({ type: 'after', targetId: 'x' })).toHaveProperty('borderBottom')
    const insideStyle = vm.getPositionStyle({ type: 'inside', targetId: 'x' })
    expect(insideStyle).toHaveProperty('outline')
    expect(insideStyle).toHaveProperty('background')
    expect(vm.getPositionStyle(null)).toEqual({})
  })

  it('调用 onCanvasDragOver 设置 isDragOver 状态', () => {
    const wrapper = mountCanvas()
    const vm = wrapper.findComponent(DragCanvas).vm as any
    const evt = makeDragEvent()
    vm.onCanvasDragOver(evt)
    expect(vm.isDragOver).toBe(true)
    expect(evt.preventDefault).toHaveBeenCalled()
  })

  it('调用 onCanvasDragLeave 清除 isDragOver 状态', () => {
    const wrapper = mountCanvas()
    const vm = wrapper.findComponent(DragCanvas).vm as any
    vm.isDragOver = true
    vm.onCanvasDragLeave()
    expect(vm.isDragOver).toBe(false)
  })

  it('锁定组件 onDragStart 调用 preventDefault', () => {
    const comp = makeComponent({ id: 'c-locked' })
    const wrapper = mountCanvas({ config: makeConfig([comp]), lockedIds: ['c-locked'] })
    const vm = wrapper.findComponent(DragCanvas).vm as any
    const evt = makeDragEvent()
    vm.onDragStart(evt, comp)
    expect(evt.preventDefault).toHaveBeenCalled()
  })

  it('未锁定组件 onDragStart 设置 dataTransfer', () => {
    const comp = makeComponent({ id: 'c-unlocked' })
    const wrapper = mountCanvas({ config: makeConfig([comp]) })
    const vm = wrapper.findComponent(DragCanvas).vm as any
    const evt = makeDragEvent()
    vm.onDragStart(evt, comp)
    expect(evt.preventDefault).not.toHaveBeenCalled()
    expect(evt.dataTransfer?.setData).toHaveBeenCalledWith('application/x-component-id', 'c-unlocked')
  })
})
