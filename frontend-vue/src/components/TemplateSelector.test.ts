import { describe, it, expect, vi } from 'vitest'
import { NModal } from 'naive-ui'
import TemplateSelector from './TemplateSelector.vue'
import { mountWithPlugins } from '@/test-utils'

vi.mock('@/utils/visualEditor/layout', () => {
  const makeTemplate = (type: string, name: string, category: string, direction: string, extra: Record<string, unknown> = {}) => ({
    type,
    name,
    description: `${name} 描述`,
    icon: '⬜',
    category,
    direction,
    areas: [{ id: 'a1', name: '区域1' }, { id: 'a2', name: '区域2' }],
    ...extra,
  })

  const LAYOUT_TEMPLATES = [
    makeTemplate('header-main-footer', '上中下布局', 'basic', 'column', { gridTemplateAreas: '"header" "main" "footer"' }),
    makeTemplate('sidebar-main', '左中右布局', 'basic', 'row'),
    makeTemplate('split-1-2', '1:2 拆分', 'split', 'row', { gridTemplateColumns: '1fr 2fr' }),
    makeTemplate('grid-2x2', '2x2 网格', 'grid', 'grid'),
    makeTemplate('tabs-horizontal', '水平标签页', 'tabs', 'tabs'),
    makeTemplate('absolute-free', '自由布局', 'free', 'absolute'),
    makeTemplate('report-standard', '标准报告', 'report', 'column'),
    makeTemplate('dashboard', '仪表盘', 'dashboard', 'grid'),
  ]

  return {
    LAYOUT_TEMPLATES,
    getTemplateByType: (type: string) => LAYOUT_TEMPLATES.find(t => t.type === type),
    getTemplatesByCategory: (cat: string) => LAYOUT_TEMPLATES.filter(t => t.category === cat),
    getAllTemplateCategories: () => [
      { key: 'basic', name: '基础布局', icon: '⬜' },
      { key: 'split', name: '比例拆分', icon: '◫' },
      { key: 'grid', name: '网格布局', icon: '⊞' },
      { key: 'tabs', name: '标签页', icon: '▤' },
      { key: 'free', name: '自由布局', icon: '◈' },
      { key: 'report', name: '报告模板', icon: '📄' },
      { key: 'dashboard', name: '仪表盘', icon: '📊' },
    ],
  }
})

function mountSelector(props: Record<string, unknown> = {}) {
  return mountWithPlugins(TemplateSelector, {
    props: { activeTemplate: null, modal: false, ...props },
    global: {
      stubs: {
        [NModal.name]: { template: '<div class="modal-stub"><slot /></div>' },
      },
    },
  })
}

describe('TemplateSelector', () => {
  it('内嵌模式渲染分类按钮（7 类）', () => {
    const wrapper = mountSelector()
    const buttons = wrapper.findAll('.category-btn')
    expect(buttons.length).toBe(7)
    expect(wrapper.text()).toContain('基础布局')
    expect(wrapper.text()).toContain('仪表盘')
  })

  it('内嵌模式渲染搜索框', () => {
    const wrapper = mountSelector()
    const input = wrapper.find('.search-input')
    expect(input.exists()).toBe(true)
    expect(wrapper.html()).toContain('搜索模板...')
  })

  it('内嵌模式默认渲染基础布局模板', () => {
    const wrapper = mountSelector()
    expect(wrapper.text()).toContain('上中下布局')
    expect(wrapper.text()).toContain('左中右布局')
  })

  it('点击模板卡片 emit select', async () => {
    const wrapper = mountSelector()
    const comp = wrapper.findComponent(TemplateSelector)
    const cards = wrapper.findAll('.template-card')
    expect(cards.length).toBeGreaterThan(0)
    await cards[0].trigger('click')
    expect(comp.emitted('select')).toBeTruthy()
    const last = comp.emitted('select')!.slice(-1)[0]
    expect(last[0]).toHaveProperty('type')
  })

  it('切换分类过滤模板', async () => {
    const wrapper = mountSelector()
    const vm = wrapper.findComponent(TemplateSelector).vm as any
    vm.activeCategory = 'split'
    await wrapper.vm.$nextTick()
    expect(wrapper.text()).toContain('1:2 拆分')
    expect(wrapper.text()).not.toContain('上中下布局')
  })

  it('搜索关键字按 name 过滤', async () => {
    const wrapper = mountSelector()
    const vm = wrapper.findComponent(TemplateSelector).vm as any
    // 清空分类筛选，使搜索覆盖所有模板
    vm.activeCategory = ''
    vm.searchText = '网格'
    await wrapper.vm.$nextTick()
    expect(wrapper.text()).toContain('2x2 网格')
    expect(wrapper.text()).not.toContain('上中下布局')
  })

  it('搜索关键字按 description 过滤', async () => {
    const wrapper = mountSelector()
    const vm = wrapper.findComponent(TemplateSelector).vm as any
    vm.searchText = '描述'
    await wrapper.vm.$nextTick()
    // 所有模板描述都包含「描述」，所以全部都应渲染
    expect(wrapper.findAll('.template-card').length).toBeGreaterThan(0)
  })

  it('搜索无结果时显示空状态', async () => {
    const wrapper = mountSelector()
    const vm = wrapper.findComponent(TemplateSelector).vm as any
    vm.searchText = '不存在的关键字zzz'
    await wrapper.vm.$nextTick()
    expect(wrapper.find('.empty-state').exists()).toBe(true)
  })

  it('activeTemplate 高亮当前模板卡片', () => {
    const wrapper = mountSelector({ activeTemplate: 'header-main-footer' })
    const cards = wrapper.findAll('.template-card')
    const activeCard = cards.find(c => c.classes().includes('active'))
    expect(activeCard).toBeTruthy()
  })

  it('selectTemplate 在 modal 模式下关闭弹窗', async () => {
    const wrapper = mountSelector({ modal: true })
    const vm = wrapper.findComponent(TemplateSelector).vm as any
    vm.selectTemplate({ type: 'header-main-footer', name: 'test' })
    expect(vm.showModal).toBe(false)
  })

  it('selectTemplate 在内嵌模式下不关闭弹窗', () => {
    const wrapper = mountSelector({ modal: false })
    const comp = wrapper.findComponent(TemplateSelector)
    const vm = comp.vm as any
    vm.selectTemplate({ type: 'header-main-footer', name: 'test' })
    expect(comp.emitted('select')).toBeTruthy()
  })

  it('close 方法 emit close 并关闭弹窗', () => {
    const wrapper = mountSelector({ modal: true })
    const comp = wrapper.findComponent(TemplateSelector)
    const vm = comp.vm as any
    vm.close()
    expect(vm.showModal).toBe(false)
    expect(comp.emitted('close')).toBeTruthy()
  })

  it('modal=true 时渲染 NModal', () => {
    const wrapper = mountSelector({ modal: true })
    expect(wrapper.find('.modal-stub').exists()).toBe(true)
  })

  it('modal=false 时不渲染 NModal', () => {
    const wrapper = mountSelector({ modal: false })
    expect(wrapper.find('.modal-stub').exists()).toBe(false)
  })

  it('getTemplatePreviewStyle 处理 gridTemplateAreas', () => {
    const wrapper = mountSelector()
    const vm = wrapper.findComponent(TemplateSelector).vm as any
    const result = vm.getTemplatePreviewStyle({
      gridTemplateAreas: '"a" "b" "c"',
    })
    expect(result).toContain('a')
    expect(result).toContain('|')
  })

  it('getTemplatePreviewStyle 处理 gridTemplateColumns', () => {
    const wrapper = mountSelector()
    const vm = wrapper.findComponent(TemplateSelector).vm as any
    const result = vm.getTemplatePreviewStyle({ gridTemplateColumns: '1fr 2fr' })
    expect(result).toContain('cols:')
    expect(result).toContain('1fr 2fr')
  })

  it('getTemplatePreviewStyle 处理 direction row/column/grid/absolute/tabs', () => {
    const wrapper = mountSelector()
    const vm = wrapper.findComponent(TemplateSelector).vm as any
    expect(vm.getTemplatePreviewStyle({ direction: 'row' })).toBe('→ row')
    expect(vm.getTemplatePreviewStyle({ direction: 'column' })).toBe('↓ col')
    expect(vm.getTemplatePreviewStyle({ direction: 'grid' })).toBe('⊞ grid')
    expect(vm.getTemplatePreviewStyle({ direction: 'absolute' })).toBe('◈ free')
    expect(vm.getTemplatePreviewStyle({ direction: 'tabs' })).toBe('▤ tabs')
  })

  it('getTemplatePreviewStyle 无可识别字段时返回空字符串', () => {
    const wrapper = mountSelector()
    const vm = wrapper.findComponent(TemplateSelector).vm as any
    expect(vm.getTemplatePreviewStyle({})).toBe('')
  })

  it('categories 计算属性返回所有分类', () => {
    const wrapper = mountSelector()
    const vm = wrapper.findComponent(TemplateSelector).vm as any
    expect(vm.categories).toHaveLength(7)
  })
})
