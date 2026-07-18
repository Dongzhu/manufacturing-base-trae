import { describe, it, expect, vi } from 'vitest'
import SchemaFieldEditor from './SchemaFieldEditor.vue'
import { mountWithPlugins } from '@/test-utils'
import type { SchemaField } from '@/api/quality'

const baseFields: SchemaField[] = [
  { key: 'thickness', type: 'number', label: '厚度', min: 0, max: 100, required: true },
  { key: 'color', type: 'text', label: '颜色', required: false },
  { key: 'result', type: 'select', label: '结果', options: ['合格', '不合格'], required: true },
]

function mountEditor(fields: SchemaField[] = baseFields) {
  return mountWithPlugins(SchemaFieldEditor, { props: { fields } })
}

describe('SchemaFieldEditor', () => {
  it('渲染所有字段行', () => {
    const wrapper = mountEditor()
    const html = wrapper.html()
    expect(html).toContain('thickness')
    expect(html).toContain('color')
    expect(html).toContain('result')
  })

  it('number 类型字段渲染最小值/最大值输入', () => {
    const wrapper = mountEditor([baseFields[0]])
    const text = wrapper.text()
    expect(text).toContain('最小值')
    expect(text).toContain('最大值')
  })

  it('select 类型字段渲染选项输入', () => {
    const wrapper = mountEditor([baseFields[2]])
    const text = wrapper.text()
    expect(text).toContain('选项')
  })

  it('点击添加字段按钮 emit update:fields 追加新字段', async () => {
    const wrapper = mountEditor([baseFields[0]])
    const comp = wrapper.findComponent(SchemaFieldEditor)
    const vm = comp.vm as any
    vm.addField()
    const emitted = comp.emitted('update:fields')
    expect(emitted).toBeTruthy()
    const lastCall = emitted![emitted!.length - 1][0] as SchemaField[]
    expect(lastCall).toHaveLength(2)
    expect(lastCall[1].key).toBe('field_2')
    expect(lastCall[1].type).toBe('text')
  })

  it('addField 在空列表时生成 field_1', async () => {
    const wrapper = mountEditor([])
    const comp = wrapper.findComponent(SchemaFieldEditor)
    const vm = comp.vm as any
    vm.addField()
    const emitted = comp.emitted('update:fields')
    expect(emitted).toBeTruthy()
    const lastCall = emitted![0][0] as SchemaField[]
    expect(lastCall).toHaveLength(1)
    expect(lastCall[0].key).toBe('field_1')
  })

  it('update 更新指定索引字段属性', async () => {
    const wrapper = mountEditor()
    const comp = wrapper.findComponent(SchemaFieldEditor)
    const vm = comp.vm as any
    vm.update(1, { label: '新颜色' })
    const emitted = comp.emitted('update:fields')
    expect(emitted).toBeTruthy()
    const lastCall = emitted![emitted!.length - 1][0] as SchemaField[]
    expect(lastCall[1].label).toBe('新颜色')
    expect(lastCall[0].label).toBe('厚度')
  })

  it('removeField 删除指定索引字段', async () => {
    const wrapper = mountEditor()
    const comp = wrapper.findComponent(SchemaFieldEditor)
    const vm = comp.vm as any
    vm.removeField(1)
    const emitted = comp.emitted('update:fields')
    expect(emitted).toBeTruthy()
    const lastCall = emitted![emitted!.length - 1][0] as SchemaField[]
    expect(lastCall).toHaveLength(2)
    expect(lastCall.find((f) => f.key === 'color')).toBeUndefined()
  })

  it('moveField 上移字段', async () => {
    const wrapper = mountEditor()
    const comp = wrapper.findComponent(SchemaFieldEditor)
    const vm = comp.vm as any
    vm.moveField(1, -1)
    const emitted = comp.emitted('update:fields')
    expect(emitted).toBeTruthy()
    const lastCall = emitted![emitted!.length - 1][0] as SchemaField[]
    expect(lastCall[0].key).toBe('color')
    expect(lastCall[1].key).toBe('thickness')
  })

  it('moveField 下移字段', async () => {
    const wrapper = mountEditor()
    const comp = wrapper.findComponent(SchemaFieldEditor)
    const vm = comp.vm as any
    vm.moveField(0, 1)
    const emitted = comp.emitted('update:fields')
    expect(emitted).toBeTruthy()
    const lastCall = emitted![emitted!.length - 1][0] as SchemaField[]
    expect(lastCall[0].key).toBe('color')
    expect(lastCall[1].key).toBe('thickness')
  })

  it('moveField 边界检查（首字段不能上移）', async () => {
    const wrapper = mountEditor()
    const comp = wrapper.findComponent(SchemaFieldEditor)
    const vm = comp.vm as any
    vm.moveField(0, -1)
    expect(comp.emitted('update:fields')).toBeFalsy()
  })

  it('moveField 边界检查（末字段不能下移）', async () => {
    const wrapper = mountEditor()
    const comp = wrapper.findComponent(SchemaFieldEditor)
    const vm = comp.vm as any
    vm.moveField(2, 1)
    expect(comp.emitted('update:fields')).toBeFalsy()
  })

  it('渲染添加字段按钮', () => {
    const wrapper = mountEditor([])
    const text = wrapper.text()
    expect(text).toContain('添加字段')
  })
})
