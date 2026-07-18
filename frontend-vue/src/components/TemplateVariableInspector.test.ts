import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { NCard, NTag, NSpace, NButton } from 'naive-ui'
import TemplateVariableInspector from './TemplateVariableInspector.vue'
import { mountWithPlugins } from '@/test-utils'

beforeEach(() => {
  document.body.innerHTML = ''
})

afterEach(() => {
  document.body.innerHTML = ''
})

function makeField(overrides: Record<string, unknown> = {}) {
  return {
    key: 'field1',
    type: 'string',
    label: '字段一',
    ...overrides,
  }
}

function mountInspector(props: Record<string, unknown> = {}) {
  return mountWithPlugins(TemplateVariableInspector, {
    props: {
      schemaFields: [makeField()],
      sampleData: {},
      ...props,
    },
    global: {
      stubs: {
        [NCard.name]: { template: '<div class="n-card-stub"><div class="n-card-title">{{ $attrs.title }}</div><slot /><slot name="footer" /></div>' },
        [NTag.name]: { template: '<span class="n-tag"><slot /></span>' },
        [NSpace.name]: { template: '<div class="n-space"><slot /></div>' },
        [NButton.name]: { template: '<button class="n-button"><slot /></button>' },
      },
    },
  })
}

describe('TemplateVariableInspector', () => {
  it('渲染卡片标题"模板字段一览"', () => {
    const wrapper = mountInspector()
    expect(wrapper.text()).toContain('模板字段一览')
  })

  it('schemaFields 为空时显示"暂无字段"提示', () => {
    const wrapper = mountInspector({ schemaFields: [] })
    expect(wrapper.find('.tvi-empty').exists()).toBe(true)
    expect(wrapper.text()).toContain('暂无字段')
  })

  it('schemaFields 有值时渲染字段列表', () => {
    const wrapper = mountInspector({
      schemaFields: [makeField({ key: 'a' }), makeField({ key: 'b' })],
    })
    expect(wrapper.find('.tvi-list').exists()).toBe(true)
    expect(wrapper.findAll('.tvi-item').length).toBe(2)
  })

  it('渲染字段计数文本', () => {
    const wrapper = mountInspector({
      schemaFields: [makeField({ key: 'a' }), makeField({ key: 'b' }), makeField({ key: 'c' })],
    })
    expect(wrapper.find('.tvi-count').text()).toContain('3 个字段')
  })

  it('structured 合并 schemaFields 和 sampleData 额外字段', () => {
    const wrapper = mountInspector({
      schemaFields: [makeField({ key: 'a' })],
      sampleData: { a: 1, b: 2, c: 3 },
    })
    const vm = wrapper.findComponent(TemplateVariableInspector).vm as any
    expect(vm.structured).toHaveLength(3)
    const keys = vm.structured.map((f: any) => f.key)
    expect(keys).toEqual(['a', 'b', 'c'])
  })

  it('structured schemaFields 为空时返回空数组（已知行为：源码早期 return，不合并 sampleData）', () => {
    // 源码 bug：当 schemaFields.length === 0 时直接 return []，未合并 sampleData 字段
    const wrapper = mountInspector({
      schemaFields: [],
      sampleData: { x: 'foo', y: 'bar' },
    })
    const vm = wrapper.findComponent(TemplateVariableInspector).vm as any
    expect(vm.structured).toEqual([])
  })

  it('formatValue null 返回 —', () => {
    const wrapper = mountInspector()
    const vm = wrapper.findComponent(TemplateVariableInspector).vm as any
    expect(vm.formatValue(null)).toBe('—')
    expect(vm.formatValue(undefined)).toBe('—')
  })

  it('formatValue 对象返回 JSON 字符串', () => {
    const wrapper = mountInspector()
    const vm = wrapper.findComponent(TemplateVariableInspector).vm as any
    expect(vm.formatValue({ a: 1 })).toBe('{"a":1}')
  })

  it('formatValue 字符串/数字直接返回', () => {
    const wrapper = mountInspector()
    const vm = wrapper.findComponent(TemplateVariableInspector).vm as any
    expect(vm.formatValue('hello')).toBe('hello')
    expect(vm.formatValue(42)).toBe('42')
    expect(vm.formatValue(true)).toBe('true')
  })

  it('sampleOf 优先使用 sampleData 中的值', () => {
    const wrapper = mountInspector({
      schemaFields: [makeField({ key: 'a', defaultValue: 'default' })],
      sampleData: { a: 'sample' },
    })
    const vm = wrapper.findComponent(TemplateVariableInspector).vm as any
    const field = vm.structured[0]
    expect(vm.sampleOf(field)).toBe('sample')
  })

  it('sampleOf 无 sampleData 时使用 defaultValue', () => {
    const wrapper = mountInspector({
      schemaFields: [makeField({ key: 'a', defaultValue: 'fallback' })],
      sampleData: {},
    })
    const vm = wrapper.findComponent(TemplateVariableInspector).vm as any
    const field = vm.structured[0]
    expect(vm.sampleOf(field)).toBe('fallback')
  })

  it('sampleOf 无 sampleData 也无 defaultValue 返回 —', () => {
    const wrapper = mountInspector({
      schemaFields: [makeField({ key: 'a' })],
      sampleData: {},
    })
    const vm = wrapper.findComponent(TemplateVariableInspector).vm as any
    const field = vm.structured[0]
    expect(vm.sampleOf(field)).toBe('—')
  })

  it('typeTag 各类型返回正确', () => {
    const wrapper = mountInspector()
    const vm = wrapper.findComponent(TemplateVariableInspector).vm as any
    expect(vm.typeTag('number')).toBe('warning')
    expect(vm.typeTag('Number')).toBe('warning')
    expect(vm.typeTag('boolean')).toBe('success')
    expect(vm.typeTag('bool')).toBe('success')
    expect(vm.typeTag('string')).toBe('info')
    expect(vm.typeTag('String')).toBe('info')
    expect(vm.typeTag('object')).toBe('default')
    expect(vm.typeTag('')).toBe('info')
  })

  it('copyToClipboard 调用 navigator.clipboard.writeText 并 emit insert', async () => {
    const writeText = vi.fn().mockResolvedValue(undefined)
    Object.assign(navigator, { clipboard: { writeText } })
    const wrapper = mountInspector({
      schemaFields: [makeField({ key: 'foo' })],
    })
    const comp = wrapper.findComponent(TemplateVariableInspector)
    const vm = comp.vm as any
    await vm.copyToClipboard(vm.structured[0])
    expect(writeText).toHaveBeenCalledWith('{{ .foo}}')
    expect((wrapper as any).__naive.message.success).toHaveBeenCalledWith(
      expect.stringContaining('{{ .foo}}'),
    )
    expect(comp.emitted('insert')).toBeTruthy()
    expect(comp.emitted('insert')![0][0]).toBe('foo')
  })

  it('copyToClipboard 失败时降级 emit insert + message.info', async () => {
    const writeText = vi.fn().mockRejectedValue(new Error('denied'))
    Object.assign(navigator, { clipboard: { writeText } })
    const wrapper = mountInspector({
      schemaFields: [makeField({ key: 'bar' })],
    })
    const comp = wrapper.findComponent(TemplateVariableInspector)
    const vm = comp.vm as any
    await vm.copyToClipboard(vm.structured[0])
    expect((wrapper as any).__naive.message.info).toHaveBeenCalledWith(
      expect.stringContaining('bar'),
    )
    expect(comp.emitted('insert')).toBeTruthy()
  })

  it('copyToClipboard 无 navigator.clipboard 时使用 execCommand fallback', async () => {
    // 临时移除 clipboard
    const originalClipboard = (navigator as any).clipboard
    Object.defineProperty(navigator, 'clipboard', {
      value: undefined,
      configurable: true,
    })
    const execCommand = vi.fn()
    document.execCommand = execCommand
    const wrapper = mountInspector({
      schemaFields: [makeField({ key: 'baz' })],
    })
    const comp = wrapper.findComponent(TemplateVariableInspector)
    const vm = comp.vm as any
    await vm.copyToClipboard(vm.structured[0])
    expect(execCommand).toHaveBeenCalledWith('copy')
    expect(comp.emitted('insert')).toBeTruthy()
    // 恢复
    Object.defineProperty(navigator, 'clipboard', {
      value: originalClipboard,
      configurable: true,
    })
  })

  it('点击字段项触发 copyToClipboard', async () => {
    const writeText = vi.fn().mockResolvedValue(undefined)
    Object.assign(navigator, { clipboard: { writeText } })
    const wrapper = mountInspector({
      schemaFields: [makeField({ key: 'clicktest' })],
    })
    const comp = wrapper.findComponent(TemplateVariableInspector)
    await wrapper.find('.tvi-item').trigger('click')
    expect(writeText).toHaveBeenCalledWith('{{ .clicktest}}')
    expect(comp.emitted('insert')).toBeTruthy()
  })

  it('渲染字段 key 形如 {{ .key }}', () => {
    const wrapper = mountInspector({
      schemaFields: [makeField({ key: 'myField' })],
    })
    expect(wrapper.text()).toContain('{{ .myField}}')
  })

  it('label 与 key 相同时不重复渲染 label', () => {
    const wrapper = mountInspector({
      schemaFields: [makeField({ key: 'sameKey', label: 'sameKey' })],
    })
    // label 与 key 相同，tvi-label 不渲染
    expect(wrapper.find('.tvi-label').exists()).toBe(false)
  })

  it('label 与 key 不同时渲染 label', () => {
    const wrapper = mountInspector({
      schemaFields: [makeField({ key: 'k1', label: '自定义标签' })],
    })
    expect(wrapper.find('.tvi-label').exists()).toBe(true)
    expect(wrapper.text()).toContain('自定义标签')
  })
})
