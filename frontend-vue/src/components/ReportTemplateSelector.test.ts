import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { NModal, NSpace, NSelect, NButton, NTooltip } from 'naive-ui'
import ReportTemplateSelector from './ReportTemplateSelector.vue'
import { mountWithPlugins } from '@/test-utils'

beforeEach(() => {
  document.body.innerHTML = ''
})

afterEach(() => {
  document.body.innerHTML = ''
})

function makeTemplate(overrides: Record<string, unknown> = {}) {
  return {
    id: 'tpl-1',
    name: '标准报告模板',
    type: 'standard',
    description: '一份标准报告',
    icon: '📄',
    isDefault: false,
    ...overrides,
  }
}

function mountSelector(props: Record<string, unknown> = {}) {
  return mountWithPlugins(ReportTemplateSelector, {
    props: {
      modelValue: null,
      templates: [makeTemplate()],
      disabled: false,
      loading: false,
      ...props,
    },
    global: {
      stubs: {
        [NModal.name]: { template: '<div class="modal-stub" v-if="$attrs.show"><slot /></div>' },
        [NSpace.name]: { template: '<div class="n-space"><slot /></div>' },
        [NSelect.name]: { template: '<div class="n-select-stub"></div>' },
        [NButton.name]: { template: '<button class="n-button"><slot /><slot name="icon" /></button>' },
        [NTooltip.name]: { template: '<div class="n-tooltip-stub"><slot /><slot name="trigger" /></div>' },
      },
    },
  })
}

describe('ReportTemplateSelector', () => {
  it('渲染选择器和「生成报告」按钮', () => {
    const wrapper = mountSelector()
    expect(wrapper.find('.n-select-stub').exists()).toBe(true)
    expect(wrapper.text()).toContain('生成报告')
  })

  it('默认渲染「预览」按钮', () => {
    const wrapper = mountSelector()
    expect(wrapper.text()).toContain('预览')
  })

  it('previewLabel 为空时不渲染预览按钮', () => {
    const wrapper = mountSelector({ previewLabel: '' })
    expect(wrapper.text()).not.toContain('预览')
  })

  it('generateLabel 自定义文本生效', () => {
    const wrapper = mountSelector({ generateLabel: '导出 PDF' })
    expect(wrapper.text()).toContain('导出 PDF')
  })

  it('默认不渲染「自定义模板」按钮', () => {
    const wrapper = mountSelector()
    expect(wrapper.text()).not.toContain('自定义模板')
  })

  it('allowCustom=true 时渲染「自定义模板」按钮', () => {
    const wrapper = mountSelector({ allowCustom: true })
    expect(wrapper.text()).toContain('自定义模板')
  })

  it('selectedTemplate setter 触发 update:modelValue', () => {
    const wrapper = mountSelector({ modelValue: 'tpl-1' })
    const comp = wrapper.findComponent(ReportTemplateSelector)
    const vm = comp.vm as any
    vm.selectedTemplate = 'tpl-2'
    expect(comp.emitted('update:modelValue')).toBeTruthy()
    const last = comp.emitted('update:modelValue')!.slice(-1)[0]
    expect(last[0]).toBe('tpl-2')
  })

  it('handlePreview 无选中模板时 message.warning', () => {
    const wrapper = mountSelector({ modelValue: null })
    const vm = wrapper.findComponent(ReportTemplateSelector).vm as any
    vm.handlePreview()
    expect((wrapper as any).__naive.message.warning).toHaveBeenCalledWith('请先选择报告模板')
    expect(wrapper.findComponent(ReportTemplateSelector).emitted('preview')).toBeFalsy()
  })

  it('handlePreview 有选中模板时 emit preview', () => {
    const wrapper = mountSelector({ modelValue: 'tpl-1' })
    const comp = wrapper.findComponent(ReportTemplateSelector)
    const vm = comp.vm as any
    vm.handlePreview()
    expect(comp.emitted('preview')).toBeTruthy()
    expect(comp.emitted('preview')![0][0]).toBe('tpl-1')
  })

  it('handleGenerate 无选中模板时 message.warning', () => {
    const wrapper = mountSelector({ modelValue: null })
    const vm = wrapper.findComponent(ReportTemplateSelector).vm as any
    vm.handleGenerate()
    expect((wrapper as any).__naive.message.warning).toHaveBeenCalledWith('请先选择报告模板')
    expect(wrapper.findComponent(ReportTemplateSelector).emitted('generate')).toBeFalsy()
  })

  it('handleGenerate 有选中模板时 emit generate', () => {
    const wrapper = mountSelector({ modelValue: 'tpl-1' })
    const comp = wrapper.findComponent(ReportTemplateSelector)
    const vm = comp.vm as any
    vm.handleGenerate()
    expect(comp.emitted('generate')).toBeTruthy()
    expect(comp.emitted('generate')![0][0]).toBe('tpl-1')
  })

  it('showTemplateDetail 无选中模板时 message.warning', () => {
    const wrapper = mountSelector({ modelValue: null })
    const vm = wrapper.findComponent(ReportTemplateSelector).vm as any
    vm.showTemplateDetail()
    expect((wrapper as any).__naive.message.warning).toHaveBeenCalledWith('请先选择模板')
  })

  it('showTemplateDetail 有选中模板时打开 modal', () => {
    const wrapper = mountSelector({ modelValue: 'tpl-1' })
    const vm = wrapper.findComponent(ReportTemplateSelector).vm as any
    vm.showTemplateDetail()
    expect(vm.showInfoModal).toBe(true)
    expect(vm.selectedTemplateInfo).toBeTruthy()
    expect(vm.selectedTemplateInfo.id).toBe('tpl-1')
  })

  it('showTemplateInfo=false 时不渲染详情按钮', () => {
    const wrapper = mountSelector({ modelValue: 'tpl-1', showTemplateInfo: false })
    expect(wrapper.text()).not.toContain('查看模板详情')
  })

  it('showTemplateInfo=true 且有选中模板时渲染详情按钮', () => {
    const wrapper = mountSelector({ modelValue: 'tpl-1', showTemplateInfo: true })
    expect(wrapper.text()).toContain('查看模板详情')
  })

  it('options 计算属性从 templates 派生', () => {
    const wrapper = mountSelector({
      templates: [makeTemplate({ id: 'a', name: 'A' }), makeTemplate({ id: 'b', name: 'B' })],
    })
    const vm = wrapper.findComponent(ReportTemplateSelector).vm as any
    expect(vm.options).toHaveLength(2)
    expect(vm.options[0]).toEqual({ label: 'A', value: 'a', disabled: false })
  })

  it('currentTemplate 返回匹配的模板', () => {
    const wrapper = mountSelector({ modelValue: 'tpl-1' })
    const vm = wrapper.findComponent(ReportTemplateSelector).vm as any
    expect(vm.currentTemplate).toBeTruthy()
    expect(vm.currentTemplate.id).toBe('tpl-1')
  })

  it('currentTemplate 无匹配时为 null', () => {
    const wrapper = mountSelector({ modelValue: 'no-such-id' })
    const vm = wrapper.findComponent(ReportTemplateSelector).vm as any
    expect(vm.currentTemplate).toBeNull()
  })

  it('adaptiveSize 返回响应式尺寸', () => {
    const wrapper = mountSelector()
    const vm = wrapper.findComponent(ReportTemplateSelector).vm as any
    expect(['tiny', 'small', 'medium', 'large']).toContain(vm.adaptiveSize)
  })
})
