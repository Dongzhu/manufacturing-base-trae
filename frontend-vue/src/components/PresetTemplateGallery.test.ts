import { describe, it, expect, vi, beforeEach } from 'vitest'
import PresetTemplateGallery from './PresetTemplateGallery.vue'
import { mountWithPlugins } from '@/test-utils'

const mockParseSchema = vi.fn()
vi.mock('@/api/quality', () => ({
  parseSchema: (...args: unknown[]) => mockParseSchema(...args),
}))

beforeEach(() => {
  mockParseSchema.mockReset()
  mockParseSchema.mockReturnValue({ fields: [{ key: 'f1' }, { key: 'f2' }] })
})

function makeTemplate(overrides: Record<string, unknown> = {}) {
  return {
    id: 'tpl-1',
    template_code: 'IQC-001',
    template_name: '来料检验模板',
    template_type: 'IQC',
    schema_definition: '{}',
    is_default: false,
    description: '基础来料检验',
    tags: '来料,质量,IQC',
    ...overrides,
  }
}

function mountGallery(props: Record<string, unknown> = {}) {
  return mountWithPlugins(PresetTemplateGallery, {
    props: {
      templates: [makeTemplate()],
      loading: false,
      ...props,
    },
  })
}

describe('PresetTemplateGallery', () => {
  it('渲染顶部工具栏和「全部」按钮', () => {
    const wrapper = mountGallery()
    expect(wrapper.find('.gallery-toolbar').exists()).toBe(true)
    expect(wrapper.text()).toContain('全部')
  })

  it('渲染 4 个检验类型筛选按钮', () => {
    const wrapper = mountGallery()
    expect(wrapper.text()).toContain('IQC')
    expect(wrapper.text()).toContain('IPQC')
    expect(wrapper.text()).toContain('FQC')
    expect(wrapper.text()).toContain('OQC')
  })

  it('渲染搜索框 placeholder', () => {
    const wrapper = mountGallery()
    expect(wrapper.html()).toContain('搜索模板名称、编码或描述')
  })

  it('渲染模板计数文本', () => {
    const wrapper = mountGallery({ templates: [makeTemplate(), makeTemplate({ id: 'tpl-2' })] })
    expect(wrapper.find('.gallery-count').text()).toContain('2 个模板')
  })

  it('loading=true 时渲染骨架屏', () => {
    const wrapper = mountGallery({ loading: true })
    expect(wrapper.find('.preset-card--skeleton').exists()).toBe(true)
  })

  it('templates 为空且无筛选时显示空状态默认描述', () => {
    const wrapper = mountGallery({ templates: [] })
    expect(wrapper.text()).toContain('暂无匹配的预置模板')
    expect(wrapper.text()).toContain('系统暂未配置预置检验模板')
  })

  it('有筛选无结果时显示切换提示', async () => {
    const wrapper = mountGallery({ templates: [] })
    const vm = wrapper.findComponent(PresetTemplateGallery).vm as any
    vm.activeType = 'IQC'
    await wrapper.vm.$nextTick()
    expect(wrapper.text()).toContain('尝试切换检验类型或调整搜索关键字')
  })

  it('渲染模板卡片及名称/描述', () => {
    const wrapper = mountGallery()
    expect(wrapper.find('.preset-card').exists()).toBe(true)
    expect(wrapper.text()).toContain('来料检验模板')
    expect(wrapper.text()).toContain('基础来料检验')
  })

  it('渲染默认徽标（is_default=true 时）', () => {
    const wrapper = mountGallery({
      templates: [makeTemplate({ is_default: true })],
    })
    expect(wrapper.find('.default-badge').exists()).toBe(true)
  })

  it('点击卡片 emit select', async () => {
    const wrapper = mountGallery()
    const comp = wrapper.findComponent(PresetTemplateGallery)
    await wrapper.find('.preset-card').trigger('click')
    expect(comp.emitted('select')).toBeTruthy()
  })

  it('点击「选择使用」按钮 emit select', async () => {
    const wrapper = mountGallery()
    const comp = wrapper.findComponent(PresetTemplateGallery)
    const buttons = wrapper.findAll('button')
    const selectBtn = buttons.find(b => b.text().includes('选择使用'))
    expect(selectBtn).toBeTruthy()
    await selectBtn!.trigger('click')
    expect(comp.emitted('select')).toBeTruthy()
  })

  it('点击「克隆」按钮 emit clone', async () => {
    const wrapper = mountGallery()
    const comp = wrapper.findComponent(PresetTemplateGallery)
    const buttons = wrapper.findAll('button')
    const cloneBtn = buttons.find(b => b.text().includes('克隆'))
    await cloneBtn!.trigger('click')
    expect(comp.emitted('clone')).toBeTruthy()
  })

  it('点击「预览」按钮 emit preview', async () => {
    const wrapper = mountGallery()
    const comp = wrapper.findComponent(PresetTemplateGallery)
    const buttons = wrapper.findAll('button')
    const previewBtn = buttons.find(b => b.text().includes('预览'))
    await previewBtn!.trigger('click')
    expect(comp.emitted('preview')).toBeTruthy()
  })

  it('点击类型按钮筛选（activeType 改变）', async () => {
    const wrapper = mountGallery({
      templates: [
        makeTemplate({ id: 'iqc-1', template_type: 'IQC' }),
        makeTemplate({ id: 'fqc-1', template_type: 'FQC', template_name: '成品终检模板' }),
      ],
    })
    const vm = wrapper.findComponent(PresetTemplateGallery).vm as any
    vm.activeType = 'FQC'
    await wrapper.vm.$nextTick()
    expect(wrapper.text()).toContain('成品终检模板')
    expect(wrapper.text()).not.toContain('来料检验模板')
  })

  it('搜索关键字按名称过滤', async () => {
    const wrapper = mountGallery({
      templates: [
        makeTemplate({ id: 'a', template_name: '来料检验A' }),
        makeTemplate({ id: 'b', template_name: '过程检验B' }),
      ],
    })
    const vm = wrapper.findComponent(PresetTemplateGallery).vm as any
    vm.searchKeyword = '过程'
    await wrapper.vm.$nextTick()
    expect(wrapper.text()).toContain('过程检验B')
    expect(wrapper.text()).not.toContain('来料检验A')
  })

  it('getFieldCount 调用 parseSchema 并返回字段数', () => {
    const wrapper = mountGallery()
    const vm = wrapper.findComponent(PresetTemplateGallery).vm as any
    mockParseSchema.mockReturnValue({ fields: [{ k: 1 }, { k: 2 }, { k: 3 }] })
    const count = vm.getFieldCount(makeTemplate())
    expect(mockParseSchema).toHaveBeenCalled()
    expect(count).toBe(3)
  })

  it('getFieldCount parseSchema 返回 null 时为 0', () => {
    const wrapper = mountGallery()
    const vm = wrapper.findComponent(PresetTemplateGallery).vm as any
    mockParseSchema.mockReturnValue(null)
    expect(vm.getFieldCount(makeTemplate())).toBe(0)
  })

  it('getTagList 解析 tags 字符串', () => {
    const wrapper = mountGallery()
    const vm = wrapper.findComponent(PresetTemplateGallery).vm as any
    const tags = vm.getTagList(makeTemplate({ tags: 'a, b , c,' }))
    expect(tags).toEqual(['a', 'b', 'c'])
  })

  it('getTagList 无 tags 时返回空数组', () => {
    const wrapper = mountGallery()
    const vm = wrapper.findComponent(PresetTemplateGallery).vm as any
    expect(vm.getTagList(makeTemplate({ tags: undefined }))).toEqual([])
  })

  it('getTypeMeta 未知类型返回 fallback', () => {
    const wrapper = mountGallery()
    const vm = wrapper.findComponent(PresetTemplateGallery).vm as any
    const meta = vm.getTypeMeta('UNKNOWN')
    expect(meta.label).toBe('其他检验')
    expect(meta.accent).toBe('#86909c')
  })

  it('getTypeMeta 已知类型 IQC 返回正确 label', () => {
    const wrapper = mountGallery()
    const vm = wrapper.findComponent(PresetTemplateGallery).vm as any
    expect(vm.getTypeMeta('IQC').label).toBe('来料检验')
    expect(vm.getTypeMeta('IPQC').label).toBe('过程检验')
    expect(vm.getTypeMeta('FQC').label).toBe('成品终检')
    expect(vm.getTypeMeta('OQC').label).toBe('出货检验')
  })
})
