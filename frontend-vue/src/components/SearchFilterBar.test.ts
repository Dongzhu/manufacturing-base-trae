import { describe, it, expect, vi, beforeEach } from 'vitest'
import { ref, nextTick } from 'vue'
import { NInput } from 'naive-ui'
import { mountWithPlugins } from '@/test-utils'
import SearchFilterBar from '@/components/SearchFilterBar.vue'
import type { FilterFieldConfig } from '@/components/types/componentTypes'

vi.mock('@/composables/useBreakpoints', () => ({
  useBreakpoints: () => ({
    isMobile: ref(false),
    isTablet: ref(false),
    isDesktop: ref(true),
    width: ref(1280),
    is: () => ref(false),
    columns: ref(3),
  }),
}))

const textField: FilterFieldConfig = {
  key: 'keyword',
  label: '关键字',
  type: 'text',
  placeholder: '输入关键字',
}

const selectField: FilterFieldConfig = {
  key: 'status',
  label: '状态',
  type: 'select',
  options: [
    { label: '活跃', value: 'active' },
    { label: '停用', value: 'inactive' },
  ],
}

const dateField: FilterFieldConfig = {
  key: 'date',
  label: '日期',
  type: 'date',
}

const numberField: FilterFieldConfig = {
  key: 'count',
  label: '数量',
  type: 'number',
}

describe('SearchFilterBar', () => {
  beforeEach(() => {
    vi.clearAllMocks()
  })

  it('渲染默认搜索和重置按钮', () => {
    const wrapper = mountWithPlugins(SearchFilterBar, {
      props: { fields: [textField] },
    })
    const buttons = wrapper.findAll('.n-button')
    const texts = buttons.map((b) => b.text().trim())
    expect(texts).toContain('搜索')
    expect(texts).toContain('重置')
  })

  it('自定义搜索和重置按钮文字', () => {
    const wrapper = mountWithPlugins(SearchFilterBar, {
      props: { fields: [textField], searchText: '查询', resetText: '清空' },
    })
    const buttons = wrapper.findAll('.n-button')
    const texts = buttons.map((b) => b.text().trim())
    expect(texts).toContain('查询')
    expect(texts).toContain('清空')
  })

  it('渲染文本搜索输入框', () => {
    const wrapper = mountWithPlugins(SearchFilterBar, {
      props: { fields: [textField] },
    })
    // NInput 真实渲染，渲染为 .n-input
    expect(wrapper.find('.n-input').exists()).toBe(true)
  })

  it('渲染下拉筛选器', () => {
    const wrapper = mountWithPlugins(SearchFilterBar, {
      props: { fields: [selectField] },
    })
    expect(wrapper.find('.n-select').exists()).toBe(true)
  })

  it('渲染日期筛选器', () => {
    const wrapper = mountWithPlugins(SearchFilterBar, {
      props: { fields: [dateField] },
    })
    expect(wrapper.find('.n-date-picker').exists()).toBe(true)
  })

  it('渲染数字筛选器', () => {
    const wrapper = mountWithPlugins(SearchFilterBar, {
      props: { fields: [numberField] },
    })
    expect(wrapper.find('.n-input-number').exists()).toBe(true)
  })

  it('点击搜索按钮触发 search 事件', async () => {
    const wrapper = mountWithPlugins(SearchFilterBar, {
      props: { fields: [textField] },
    })
    const buttons = wrapper.findAll('.n-button')
    const searchBtn = buttons.find((b) => b.text().trim() === '搜索')
    expect(searchBtn).toBeTruthy()
    await searchBtn!.trigger('click')
    const comp = wrapper.findComponent(SearchFilterBar)
    expect(comp.emitted('search')).toBeTruthy()
    expect(comp.emitted('search')![0][0]).toEqual({})
  })

  it('点击重置按钮触发 reset 事件', async () => {
    const wrapper = mountWithPlugins(SearchFilterBar, {
      props: { fields: [textField] },
    })
    const buttons = wrapper.findAll('.n-button')
    const resetBtn = buttons.find((b) => b.text().trim() === '重置')
    expect(resetBtn).toBeTruthy()
    await resetBtn!.trigger('click')
    const comp = wrapper.findComponent(SearchFilterBar)
    expect(comp.emitted('reset')).toBeTruthy()
  })

  it('默认值在挂载时初始化', async () => {
    const wrapper = mountWithPlugins(SearchFilterBar, {
      props: {
        fields: [
          { ...selectField, defaultValue: 'active' },
        ],
      },
    })
    const buttons = wrapper.findAll('.n-button')
    const searchBtn = buttons.find((b) => b.text().trim() === '搜索')
    await searchBtn!.trigger('click')
    const comp = wrapper.findComponent(SearchFilterBar)
    expect(comp.emitted('search')).toBeTruthy()
    expect(comp.emitted('search')![0][0]).toEqual({ status: 'active' })
  })

  it('showButtons=false 时隐藏操作按钮', () => {
    const wrapper = mountWithPlugins(SearchFilterBar, {
      props: { fields: [textField], showButtons: false },
    })
    expect(wrapper.find('.action-buttons').exists()).toBe(false)
  })

  it('collapsible 且普通筛选字段超过 3 个时显示折叠按钮', () => {
    // quickFilter 字段会进入 quickFilters 而非 normalFilters
    // normalFilters = 字段中非 quickFilter 的字段
    const fields: FilterFieldConfig[] = [
      { key: 'f1', label: '字段1', type: 'select', options: [] },
      { key: 'f2', label: '字段2', type: 'select', options: [] },
      { key: 'f3', label: '字段3', type: 'select', options: [] },
      { key: 'f4', label: '字段4', type: 'select', options: [] },
    ]
    const wrapper = mountWithPlugins(SearchFilterBar, {
      props: { fields, collapsible: true },
    })
    const buttons = wrapper.findAll('.n-button')
    const toggleBtn = buttons.find((b) => b.text().includes('更多筛选') || b.text().includes('收起筛选'))
    expect(toggleBtn).toBeTruthy()
  })

  it('collapsible 且字段不超过 3 个时不显示折叠按钮', () => {
    const wrapper = mountWithPlugins(SearchFilterBar, {
      props: { fields: [textField, selectField], collapsible: true },
    })
    const buttons = wrapper.findAll('.n-button')
    const toggleBtn = buttons.find((b) => b.text().includes('更多筛选') || b.text().includes('收起筛选'))
    expect(toggleBtn).toBeFalsy()
  })

  it('showAdvanced=true 且存在多选字段时显示高级搜索按钮', () => {
    const multiSelectField: FilterFieldConfig = {
      key: 'tags',
      label: '标签',
      type: 'multiSelect',
      options: [{ label: 'A', value: 'a' }],
    }
    const wrapper = mountWithPlugins(SearchFilterBar, {
      props: {
        fields: [textField, multiSelectField],
        showAdvanced: true,
      },
    })
    const buttons = wrapper.findAll('.n-button')
    const advancedBtn = buttons.find((b) => b.text().trim() === '高级搜索')
    expect(advancedBtn).toBeTruthy()
  })

  it('点击高级搜索按钮触发 advancedSearch 事件', async () => {
    const multiSelectField: FilterFieldConfig = {
      key: 'tags',
      label: '标签',
      type: 'multiSelect',
      options: [{ label: 'A', value: 'a' }],
    }
    const wrapper = mountWithPlugins(SearchFilterBar, {
      props: {
        fields: [textField, multiSelectField],
        showAdvanced: true,
      },
    })
    const buttons = wrapper.findAll('.n-button')
    const advancedBtn = buttons.find((b) => b.text().trim() === '高级搜索')
    expect(advancedBtn).toBeTruthy()
    await advancedBtn!.trigger('click')
    const comp = wrapper.findComponent(SearchFilterBar)
    expect(comp.emitted('advancedSearch')).toBeTruthy()
  })

  it('autoSearch 模式下值变化后延迟触发搜索', async () => {
    vi.useFakeTimers()
    const wrapper = mountWithPlugins(SearchFilterBar, {
      props: {
        fields: [textField],
        autoSearch: true,
        searchDelay: 300,
      },
    })
    // 找到 NInput 并触发 update:value
    const input = wrapper.findComponent(NInput)
    expect(input.exists()).toBe(true)
    input.vm.$emit('update:value', 'hello')
    // 还没到延迟时间，不应触发搜索
    vi.advanceTimersByTime(100)
    await nextTick()
    let comp = wrapper.findComponent(SearchFilterBar)
    expect(comp.emitted('search')).toBeFalsy()
    // 到达延迟时间，应触发搜索
    vi.advanceTimersByTime(200)
    await nextTick()
    comp = wrapper.findComponent(SearchFilterBar)
    expect(comp.emitted('search')).toBeTruthy()
    expect(comp.emitted('search')![0][0]).toEqual({ keyword: 'hello' })
    vi.useRealTimers()
  })
})
