import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { NForm, NFormItem, NInput, NInputNumber, NSelect } from 'naive-ui'
import DynamicSchemaForm from './DynamicSchemaForm.vue'
import { mountWithPlugins } from '@/test-utils'

beforeEach(() => {
  document.body.innerHTML = ''
})

afterEach(() => {
  document.body.innerHTML = ''
  vi.restoreAllMocks()
})

function mountForm(props: Record<string, unknown> = {}) {
  return mountWithPlugins(DynamicSchemaForm, {
    props: {
      schema: { fields: [] },
      modelValue: {},
      ...props,
    },
    global: {
      stubs: {
        [NForm.name]: { template: '<form class="n-form"><slot /></form>' },
        [NFormItem.name]: {
          props: ['label', 'required'],
          template: '<div class="n-form-item"><label v-if="label">{{ label }}</label><slot /></div>',
        },
        [NInput.name]: {
          props: ['value'],
          emits: ['update:value'],
          template: '<input class="n-input" :value="value" @input="$emit(\'update:value\', $event.target.value)" />',
        },
        [NInputNumber.name]: {
          props: ['value', 'min', 'max', 'step'],
          emits: ['update:value'],
          template: '<input class="n-input-number" type="number" :value="value" :min="min" :max="max" :step="step" @input="$emit(\'update:value\', Number($event.target.value))" />',
        },
        [NSelect.name]: {
          props: ['value', 'options'],
          emits: ['update:value'],
          template: '<select class="n-select" :value="value" @change="$emit(\'update:value\', $event.target.value)"><option v-for="o in options" :key="o.value" :value="o.value">{{ o.label }}</option></select>',
        },
      },
    },
  })
}

describe('DynamicSchemaForm', () => {
  it('schema 为 null 时不渲染表单项', () => {
    const wrapper = mountForm({ schema: null })
    expect(wrapper.findAll('.n-form-item')).toHaveLength(0)
  })

  it('schema.fields 为空数组时不渲染表单项', () => {
    const wrapper = mountForm({ schema: { fields: [] } })
    expect(wrapper.findAll('.n-form-item')).toHaveLength(0)
  })

  it('渲染字段使用 field.label 作为标签', () => {
    const wrapper = mountForm({
      schema: { fields: [{ key: 'name', type: 'text', label: '名称' }] },
      modelValue: { name: 'hello' },
    })
    expect(wrapper.text()).toContain('名称')
  })

  it('字段无 label 时使用 key 作为标签', () => {
    const wrapper = mountForm({
      schema: { fields: [{ key: 'thickness', type: 'number' }] },
    })
    expect(wrapper.text()).toContain('thickness')
  })

  it('type=number 渲染 NInputNumber', () => {
    const wrapper = mountForm({
      schema: { fields: [{ key: 'count', type: 'number', min: 0, max: 100 }] },
      modelValue: { count: 5 },
    })
    expect(wrapper.findComponent(NInputNumber).exists()).toBe(true)
    const input = wrapper.find('.n-input-number')
    expect(input.attributes('min')).toBe('0')
    expect(input.attributes('max')).toBe('100')
  })

  it('字段带 options 渲染 NSelect', () => {
    const wrapper = mountForm({
      schema: { fields: [{ key: 'color', type: 'text', options: ['red', 'green'] }] },
      modelValue: { color: 'red' },
    })
    expect(wrapper.findComponent(NSelect).exists()).toBe(true)
    const select = wrapper.find('.n-select')
    expect(select.findAll('option')).toHaveLength(2)
  })

  it('普通 text 字段渲染 NInput', () => {
    const wrapper = mountForm({
      schema: { fields: [{ key: 'name', type: 'text' }] },
      modelValue: { name: 'abc' },
    })
    expect(wrapper.findComponent(NInput).exists()).toBe(true)
  })

  it('input 更新触发 update:modelValue 事件', async () => {
    const wrapper = mountForm({
      schema: { fields: [{ key: 'name', type: 'text' }] },
      modelValue: { name: '' },
    })
    const comp = wrapper.findComponent(DynamicSchemaForm)
    const input = wrapper.find('.n-input')
    await input.setValue('张三')
    const emitted = comp.emitted('update:modelValue')
    expect(emitted).toBeTruthy()
    const last = emitted![emitted!.length - 1][0] as Record<string, unknown>
    expect(last.name).toBe('张三')
  })

  it('number input 更新触发 update:modelValue 携带数值', async () => {
    const wrapper = mountForm({
      schema: { fields: [{ key: 'count', type: 'number' }] },
      modelValue: { count: 0 },
    })
    const comp = wrapper.findComponent(DynamicSchemaForm)
    const input = wrapper.find('.n-input-number')
    await input.setValue('42')
    const last = comp.emitted('update:modelValue')!.slice(-1)[0][0] as Record<string, unknown>
    expect(last.count).toBe(42)
  })

  it('select 更新触发 update:modelValue', async () => {
    const wrapper = mountForm({
      schema: { fields: [{ key: 'color', type: 'text', options: ['red', 'green'] }] },
      modelValue: { color: 'red' },
    })
    const comp = wrapper.findComponent(DynamicSchemaForm)
    const select = wrapper.find('.n-select')
    await select.setValue('green')
    const last = comp.emitted('update:modelValue')!.slice(-1)[0][0] as Record<string, unknown>
    expect(last.color).toBe('green')
  })

  it('update:modelValue 保留未修改的其它字段', async () => {
    const wrapper = mountForm({
      schema: { fields: [{ key: 'a', type: 'text' }, { key: 'b', type: 'text' }] },
      modelValue: { a: 'aaa', b: 'bbb' },
    })
    const comp = wrapper.findComponent(DynamicSchemaForm)
    const inputs = wrapper.findAll('.n-input')
    await inputs[0].setValue('newA')
    const last = comp.emitted('update:modelValue')!.slice(-1)[0][0] as Record<string, unknown>
    expect(last.a).toBe('newA')
    expect(last.b).toBe('bbb')
  })

  it('number 字段 value 为 undefined 时传 null', () => {
    const wrapper = mountForm({
      schema: { fields: [{ key: 'count', type: 'number' }] },
      modelValue: {},
    })
    const comp = wrapper.findComponent(NInputNumber)
    expect(comp.props('value')).toBe(null)
  })

  it('select 字段 options 为空时回退渲染 NInput', () => {
    const wrapper = mountForm({
      schema: { fields: [{ key: 'name', type: 'text', options: [] }] },
      modelValue: { name: 'x' },
    })
    expect(wrapper.findComponent(NInput).exists()).toBe(true)
    expect(wrapper.findComponent(NSelect).exists()).toBe(false)
  })

  it('同时渲染多个字段', () => {
    const wrapper = mountForm({
      schema: {
        fields: [
          { key: 'a', type: 'text', label: 'A' },
          { key: 'b', type: 'number', label: 'B' },
          { key: 'c', type: 'text', options: ['x', 'y'], label: 'C' },
        ],
      },
      modelValue: { a: '1', b: 2, c: 'x' },
    })
    expect(wrapper.findAll('.n-form-item')).toHaveLength(3)
    expect(wrapper.findComponent(NInput).exists()).toBe(true)
    expect(wrapper.findComponent(NInputNumber).exists()).toBe(true)
    expect(wrapper.findComponent(NSelect).exists()).toBe(true)
  })

  it('required 字段透传给 NFormItem', () => {
    const wrapper = mountForm({
      schema: { fields: [{ key: 'name', type: 'text', label: '名称', required: true }] },
    })
    const item = wrapper.findComponent(NFormItem)
    expect(item.props('required')).toBe(true)
  })
})
