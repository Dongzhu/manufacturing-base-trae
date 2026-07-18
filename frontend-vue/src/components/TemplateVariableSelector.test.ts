import { describe, it, expect, vi, beforeEach } from 'vitest'
import { NSelect, NSpace, NButton, NCard, NTag, NTooltip } from 'naive-ui'
import TemplateVariableSelector from './TemplateVariableSelector.vue'
import { mountWithPlugins } from '@/test-utils'

vi.mock('@/config/reportVariables', () => ({
  REPORT_TEMPLATE_VARIABLES: {
    quality_report: [
      { name: 'InspectionNo', desc: '检验单号' },
      { name: 'Result', desc: '结论' },
      { name: 'Measurements', desc: '测量数据' },
    ],
    purchase_order: [
      { name: 'OrderNo', desc: '采购单号' },
    ],
  },
  insertTemplateVariable: (current: string, variable: string) => {
    const token = `{{.${variable}}}`
    return current ? `${current}${token}` : token
  },
}))

beforeEach(() => {
  vi.clearAllMocks()
})

function mountSelector(props: Record<string, unknown> = {}) {
  return mountWithPlugins(TemplateVariableSelector, {
    props: {
      entityType: 'quality_report',
      modelValue: '',
      ...props,
    },
    global: {
      stubs: {
        [NSelect.name]: { template: '<div class="n-select-stub"></div>' },
        [NSpace.name]: { template: '<div class="n-space"><slot /></div>' },
        [NButton.name]: { template: '<button class="n-button"><slot /></button>' },
        [NCard.name]: { template: '<div class="n-card-stub"><slot /><slot name="header" /></div>' },
        [NTag.name]: { template: '<span class="n-tag"><slot /></span>' },
        [NTooltip.name]: { template: '<div class="n-tooltip-stub"><slot /><slot name="trigger" /></div>' },
      },
    },
  })
}

describe('TemplateVariableSelector', () => {
  it('渲染选择器头部', () => {
    const wrapper = mountSelector()
    expect(wrapper.find('.selector-header').exists()).toBe(true)
    expect(wrapper.find('.n-select-stub').exists()).toBe(true)
  })

  it('渲染「插入变量」按钮', () => {
    const wrapper = mountSelector()
    expect(wrapper.text()).toContain('插入变量')
  })

  it('渲染「插入全部变量」按钮', () => {
    const wrapper = mountSelector()
    expect(wrapper.text()).toContain('插入全部变量')
  })

  it('渲染「展开/收起变量列表」按钮', () => {
    const wrapper = mountSelector()
    // 默认 showVariables=true，按钮文本为"收起变量列表"
    const text = wrapper.text()
    expect(text.includes('展开变量列表') || text.includes('收起变量列表')).toBe(true)
  })

  it('quality_report 类型渲染变量列表（3 个）', () => {
    const wrapper = mountSelector({ entityType: 'quality_report' })
    expect(wrapper.findAll('.variable-item').length).toBe(3)
    expect(wrapper.text()).toContain('InspectionNo')
    expect(wrapper.text()).toContain('Result')
    expect(wrapper.text()).toContain('Measurements')
  })

  it('渲染 entityTypeName 中文', () => {
    const wrapper = mountSelector({ entityType: 'quality_report' })
    expect(wrapper.text()).toContain('质检报告')
  })

  it('entityTypeName 已知类型映射正确', () => {
    const cases: Array<[string, string]> = [
      ['quality_report', '质检报告'],
      ['purchase_order', '采购单'],
      ['shipment', '发货单'],
      ['acceptance_report', '验收报告'],
    ]
    for (const [entityType, expected] of cases) {
      const wrapper = mountSelector({ entityType })
      const vm = wrapper.findComponent(TemplateVariableSelector).vm as any
      expect(vm.entityTypeName).toBe(expected)
    }
  })

  it('entityTypeName 未知类型回退到原值', () => {
    const wrapper = mountSelector({ entityType: 'unknown_entity' })
    const vm = wrapper.findComponent(TemplateVariableSelector).vm as any
    expect(vm.entityTypeName).toBe('unknown_entity')
  })

  it('entityType 无对应变量时显示空状态提示', () => {
    const wrapper = mountSelector({ entityType: 'unknown_entity' })
    expect(wrapper.find('.empty-hint').exists()).toBe(true)
    expect(wrapper.text()).toContain('当前实体类型暂无可供使用的变量')
  })

  it('availableVariables 返回 entityType 对应的变量数组', () => {
    const wrapper = mountSelector({ entityType: 'purchase_order' })
    const vm = wrapper.findComponent(TemplateVariableSelector).vm as any
    expect(vm.availableVariables).toHaveLength(1)
    expect(vm.availableVariables[0].name).toBe('OrderNo')
  })

  it('variableOptions 格式为 { value, label }', () => {
    const wrapper = mountSelector({ entityType: 'quality_report' })
    const vm = wrapper.findComponent(TemplateVariableSelector).vm as any
    expect(vm.variableOptions).toHaveLength(3)
    expect(vm.variableOptions[0]).toEqual({
      value: 'InspectionNo',
      label: 'InspectionNo - 检验单号',
    })
  })

  it('insertVariable 无选中时 message.warning', () => {
    const wrapper = mountSelector()
    const vm = wrapper.findComponent(TemplateVariableSelector).vm as any
    vm.selectedVar = ''
    vm.insertVariable()
    expect((wrapper as any).__naive.message.warning).toHaveBeenCalledWith('请先选择一个变量')
  })

  it('insertVariable 有选中时 emit update:modelValue + 清空 selectedVar', () => {
    const wrapper = mountSelector({ modelValue: 'initial ' })
    const comp = wrapper.findComponent(TemplateVariableSelector)
    const vm = comp.vm as any
    vm.selectedVar = 'OrderNo'
    vm.insertVariable()
    expect(comp.emitted('update:modelValue')).toBeTruthy()
    const last = comp.emitted('update:modelValue')!.slice(-1)[0]
    expect(last[0]).toBe('initial {{.OrderNo}}')
    expect(vm.selectedVar).toBe('')
    expect((wrapper as any).__naive.message.success).toHaveBeenCalledWith('变量已插入')
  })

  it('insertAllVariables emit update:modelValue 包含所有变量', () => {
    const wrapper = mountSelector({ entityType: 'quality_report', modelValue: '' })
    const comp = wrapper.findComponent(TemplateVariableSelector)
    const vm = comp.vm as any
    vm.insertAllVariables()
    expect(comp.emitted('update:modelValue')).toBeTruthy()
    const last = comp.emitted('update:modelValue')!.slice(-1)[0]
    expect(last[0]).toContain('{{.InspectionNo}}')
    expect(last[0]).toContain('{{.Result}}')
    expect(last[0]).toContain('{{.Measurements}}')
    expect((wrapper as any).__naive.message.success).toHaveBeenCalledWith(
      expect.stringContaining('3 个变量'),
    )
  })

  it('quickInsert emit update:modelValue', () => {
    const wrapper = mountSelector({ modelValue: 'pre-' })
    const comp = wrapper.findComponent(TemplateVariableSelector)
    const vm = comp.vm as any
    vm.quickInsert('Result')
    expect(comp.emitted('update:modelValue')).toBeTruthy()
    const last = comp.emitted('update:modelValue')!.slice(-1)[0]
    expect(last[0]).toBe('pre-{{.Result}}')
    expect((wrapper as any).__naive.message.success).toHaveBeenCalledWith(
      expect.stringContaining('Result'),
    )
  })

  it('点击变量项触发 quickInsert', async () => {
    const wrapper = mountSelector({ modelValue: '' })
    const comp = wrapper.findComponent(TemplateVariableSelector)
    const items = wrapper.findAll('.variable-item')
    expect(items.length).toBe(3)
    await items[0].trigger('click')
    expect(comp.emitted('update:modelValue')).toBeTruthy()
  })

  it('点击「展开/收起」切换变量列表显示', async () => {
    const wrapper = mountSelector()
    const vm = wrapper.findComponent(TemplateVariableSelector).vm as any
    expect(vm.showVariables).toBe(true)
    const buttons = wrapper.findAll('button')
    const toggleBtn = buttons.find(b => b.text().includes('收起') || b.text().includes('展开'))
    await toggleBtn!.trigger('click')
    expect(vm.showVariables).toBe(false)
  })

  it('showVariables=false 时不渲染变量列表', async () => {
    const wrapper = mountSelector()
    const vm = wrapper.findComponent(TemplateVariableSelector).vm as any
    vm.showVariables = false
    await wrapper.vm.$nextTick()
    expect(wrapper.find('.variables-panel').exists()).toBe(false)
  })

  it('使用说明文本渲染', () => {
    const wrapper = mountSelector()
    expect(wrapper.text()).toContain('使用说明')
    expect(wrapper.text()).toContain('变量格式')
  })
})
