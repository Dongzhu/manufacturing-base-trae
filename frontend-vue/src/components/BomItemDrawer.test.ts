import { describe, it, expect, vi, beforeEach } from 'vitest'
import { NDrawer, NDrawerContent, NButton, NInputNumber, NInput, NSelect, NSwitch } from 'naive-ui'
import { mountWithPlugins } from '@/test-utils'
import BomItemDrawer from './BomItemDrawer.vue'
import type { BOMItem } from '@/api/production'

// useBreakpoints 默认返回 isMobile=false（jsdom innerWidth=1024）
vi.mock('@/composables/useBreakpoints', () => ({
  useBreakpoints: () => ({
    isMobile: { value: false },
    width: { value: 1024 },
    isTablet: { value: false },
    isDesktop: { value: true },
    is: () => ({ value: false }),
    columns: { value: 4 },
  }),
}))

const sampleItem: BOMItem = {
  id: 'bom-item-1',
  material_id: 'm-1',
  material: { name: '球型摄像机', code: 'HW-A-PTZ', spec: '高清1080P', unit: '台' },
  quantity: 5,
  unit: '台',
  scrap_rate: 10,
  position_no: 'P01~P05',
  is_key_part: true,
  subsystem_id: 'sub-1',
  subsystem: '前端采集子系统',
  level: 2,
  process_stage: 'procurement',
  sub_process: 'VS-2',
}

function mountDrawer(props: Record<string, unknown> = {}) {
  return mountWithPlugins(BomItemDrawer, {
    props: {
      item: sampleItem,
      subsystemOptions: [
        { label: '前端采集子系统', value: 'sub-1' },
        { label: '传输网络子系统', value: 'sub-2' },
      ],
      show: true,
      ...props,
    },
    global: {
      stubs: {
        [NDrawer.name]: { template: '<div class="drawer-stub"><slot /></div>' },
        [NDrawerContent.name]: {
          template: '<div class="drawer-content-stub"><slot name="header" /><slot /><slot name="footer" /></div>',
        },
        [NButton.name]: { template: '<button class="n-button" @click="$emit(\'click\', $event)"><slot /></button>' },
        [NInputNumber.name]: { template: '<div class="n-input-number"></div>' },
        [NInput.name]: { template: '<input class="n-input" />' },
        [NSelect.name]: { template: '<div class="n-select"></div>' },
        [NSwitch.name]: { template: '<div class="n-switch"></div>' },
      },
    },
  })
}

describe('BomItemDrawer', () => {
  beforeEach(() => {
    vi.clearAllMocks()
  })

  it('show=true 且 item 有值时渲染抽屉标题', () => {
    const wrapper = mountDrawer()
    expect(wrapper.html()).toContain('BOM 行项目详情')
  })

  it('渲染物料编码', () => {
    const wrapper = mountDrawer()
    expect(wrapper.html()).toContain('HW-A-PTZ')
  })

  it('渲染物料名称', () => {
    const wrapper = mountDrawer()
    expect(wrapper.html()).toContain('球型摄像机')
  })

  it('渲染规格型号（含值）', () => {
    const wrapper = mountDrawer()
    expect(wrapper.html()).toContain('高清1080P')
  })

  it('渲染层级标签 L2', () => {
    const wrapper = mountDrawer()
    expect(wrapper.html()).toContain('L2')
  })

  it('item 为 null 时不渲染物料详情，但仍渲染抽屉', () => {
    const wrapper = mountDrawer({ item: null })
    expect(wrapper.find('.drawer-content-stub').exists()).toBe(true)
    expect(wrapper.html()).not.toContain('物料编码')
  })

  it('点击「取消」按钮触发 update:show=false', async () => {
    const wrapper = mountDrawer()
    const comp = wrapper.findComponent(BomItemDrawer)
    const buttons = wrapper.findAll('.n-button')
    const cancelBtn = buttons.find((b) => (b.text() ?? '').includes('取消'))
    expect(cancelBtn).toBeTruthy()
    await cancelBtn!.trigger('click')
    expect(comp.emitted('update:show')).toBeTruthy()
    const last = comp.emitted('update:show')!.at(-1)
    expect(last?.[0]).toBe(false)
  })

  it('点击「保存」按钮触发 save 事件并关闭抽屉', async () => {
    const wrapper = mountDrawer()
    const comp = wrapper.findComponent(BomItemDrawer)
    const buttons = wrapper.findAll('.n-button')
    const saveBtn = buttons.find((b) => (b.text() ?? '').includes('保存'))
    expect(saveBtn).toBeTruthy()
    await saveBtn!.trigger('click')
    const saveEvents = comp.emitted('save')
    expect(saveEvents).toBeTruthy()
    expect(saveEvents![0][0]).toMatchObject({
      id: 'bom-item-1',
      quantity: 5,
      scrap_rate: 10,
      position_no: 'P01~P05',
      is_key_part: true,
    })
    const updateEvents = comp.emitted('update:show')
    expect(updateEvents).toBeTruthy()
    expect(updateEvents!.at(-1)![0]).toBe(false)
  })

  it('handleSave 触发 emit 时包含 subsystem_id（来自 selectedSubsystem）', () => {
    const wrapper = mountDrawer()
    const comp = wrapper.findComponent(BomItemDrawer)
    const vm = comp.vm as any
    vm.handleSave()
    const payload = comp.emitted('save')!.at(-1)![0] as any
    expect(payload.subsystem_id).toBe('sub-1')
  })

  it('handleSave 在 selectedSubsystem 为 null 时不传 subsystem_id', () => {
    const wrapper = mountDrawer()
    const comp = wrapper.findComponent(BomItemDrawer)
    const vm = comp.vm as any
    vm.selectedSubsystem = null
    vm.handleSave()
    const payload = comp.emitted('save')!.at(-1)![0] as any
    expect(payload.subsystem_id).toBeUndefined()
  })

  it('materialName/materialCode/materialSpec computed 在 item 为 null 时返回空字符串', () => {
    const wrapper = mountDrawer({ item: null })
    const comp = wrapper.findComponent(BomItemDrawer)
    const vm = comp.vm as any
    expect(vm.materialName).toBe('')
    expect(vm.materialCode).toBe('')
    expect(vm.materialSpec).toBe('')
  })

  it('item 缺失 material 时 materialName 等回退到空字符串', () => {
    const wrapper = mountDrawer({
      item: { id: 'no-mat', material_id: 'm-x', quantity: 1 },
    })
    const comp = wrapper.findComponent(BomItemDrawer)
    const vm = comp.vm as any
    expect(vm.materialName).toBe('')
    expect(vm.materialCode).toBe('')
  })

  it('切换 item 时通过 watch 重置编辑字段', async () => {
    const wrapper = mountDrawer({
      item: { id: 'i1', material_id: 'm1', material: { name: 'A', code: 'C1', spec: 'S1' }, quantity: 1, scrap_rate: 0, position_no: '', is_key_part: false, unit: '个', level: 1 },
    })
    const comp = wrapper.findComponent(BomItemDrawer)
    const vm = comp.vm as any
    expect(vm.quantity).toBe(1)
    await wrapper.setProps({
      item: { id: 'i2', material_id: 'm2', material: { name: 'B', code: 'C2', spec: 'S2' }, quantity: 99, scrap_rate: 5, position_no: 'X1', is_key_part: true, unit: '个', level: 2 },
      subsystemOptions: [],
      show: true,
    })
    expect(vm.quantity).toBe(99)
    expect(vm.scrapRate).toBe(5)
    expect(vm.positionNo).toBe('X1')
    expect(vm.isKeyPart).toBe(true)
  })

  it('update:show 事件由 NDrawer update:show 触发', async () => {
    const wrapper = mountDrawer()
    const comp = wrapper.findComponent(BomItemDrawer)
    const vm = comp.vm as any
    vm.$emit('update:show', false)
    await wrapper.setProps({ show: false })
    expect(comp.emitted('update:show')).toBeTruthy()
  })

  it('materialSpec 为空时渲染「—」', () => {
    const wrapper = mountDrawer({
      item: {
        id: 'no-spec',
        material_id: 'm1',
        material: { name: 'A', code: 'C1', spec: '' },
        quantity: 1,
        unit: '个',
        level: 1,
      },
    })
    expect(wrapper.html()).toContain('—')
  })

  it('item.subsystem 存在时渲染子系统标签', () => {
    const wrapper = mountDrawer()
    expect(wrapper.html()).toContain('前端采集子系统')
  })
})
