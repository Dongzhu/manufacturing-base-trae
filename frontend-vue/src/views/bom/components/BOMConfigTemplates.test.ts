/**
 * BOMConfigTemplates.vue 测试套件
 *
 * 覆盖：模板加载、行业筛选、关键字搜索、预览、选择应用
 */
import { describe, it, expect, beforeEach, vi } from 'vitest'
import { nextTick } from 'vue'
import { mountWithPlugins } from '@/test-utils'
import BOMConfigTemplates from './BOMConfigTemplates.vue'

const mockTemplates = [
  {
    id: 'TPL_INDUSTRY_001',
    name: '智能控制器标准BOM',
    code: 'TPL_INDUSTRY_001',
    description: '电子工业 · 智能控制器产品级标准BOM',
    industry_type: 'electronics',
    scope: 'product',
    usage_count: 5,
    tags: '电子,控制器,标准',
    template_data: { items: [{ material_code: 'MAT-MCU-001', name: 'STM32F4主控芯片', quantity: 1, unit: 'pcs' }] },
  },
  {
    id: 'TPL_INDUSTRY_002',
    name: '低压配电柜标准BOM',
    code: 'TPL_INDUSTRY_001A',
    description: '电力装备 · 低压配电柜',
    industry_type: 'power',
    scope: 'product',
    usage_count: 3,
    tags: '电力,配电',
    template_data: { items: [] },
  },
  {
    id: 'TPL_INDUSTRY_003',
    name: '工业PLC控制柜',
    code: 'TPL_INDUSTRY_002A',
    description: '西门子PLC控制柜',
    industry_type: 'industrial_control',
    scope: 'product',
    usage_count: 2,
    tags: 'PLC,西门子',
    template_data: { items: [] },
  },
  {
    id: 'TPL_INDUSTRY_004',
    name: '变频器柜',
    code: 'TPL_INDUSTRY_003A',
    description: 'ABB变频器柜',
    industry_type: 'industrial_control',
    scope: 'product',
    usage_count: 1,
    tags: '变频器',
    template_data: { items: [] },
  },
  {
    id: 'TPL_INDUSTRY_005',
    name: '光伏逆变器',
    code: 'TPL_INDUSTRY_004A',
    description: '50kW逆变器',
    industry_type: 'renewable',
    scope: 'product',
    usage_count: 0,
    tags: '光伏',
    template_data: { items: [] },
  },
  {
    id: 'TPL_INDUSTRY_006',
    name: '动力电池PACK',
    code: 'TPL_INDUSTRY_005A',
    description: '动力电池PACK',
    industry_type: 'renewable',
    scope: 'product',
    usage_count: 0,
    tags: '电池',
    template_data: { items: [] },
  },
  {
    id: 'TPL_INDUSTRY_007',
    name: '立式包装机',
    code: 'TPL_INDUSTRY_006A',
    description: '包装机',
    industry_type: 'food_machinery',
    scope: 'product',
    usage_count: 0,
    tags: '食品',
    template_data: { items: [] },
  },
  {
    id: 'TPL_INDUSTRY_008',
    name: '注塑机',
    code: 'TPL_INDUSTRY_007A',
    description: '200T注塑机',
    industry_type: 'smart_manufacturing',
    scope: 'product',
    usage_count: 0,
    tags: '注塑',
    template_data: { items: [] },
  },
  {
    id: 'TPL_INDUSTRY_009',
    name: '医疗监护仪',
    code: 'TPL_INDUSTRY_008A',
    description: '多参数监护仪',
    industry_type: 'medical',
    scope: 'product',
    usage_count: 0,
    tags: '医疗',
    template_data: { items: [] },
  },
  {
    id: 'TPL_INDUSTRY_010',
    name: '汽车发动机',
    code: 'TPL_INDUSTRY_009A',
    description: '1.5T汽油发动机',
    industry_type: 'automotive',
    scope: 'product',
    usage_count: 0,
    tags: '汽车',
    template_data: { items: [] },
  },
  {
    id: 'TPL_INDUSTRY_011',
    name: '电梯控制柜',
    code: 'TPL_INDUSTRY_010A',
    description: '客梯控制柜',
    industry_type: 'special_equipment',
    scope: 'product',
    usage_count: 0,
    tags: '电梯',
    template_data: { items: [] },
  },
  {
    id: 'TPL_INDUSTRY_012',
    name: '5G基站',
    code: 'TPL_INDUSTRY_011A',
    description: '5G宏基站',
    industry_type: 'telecom',
    scope: 'product',
    usage_count: 0,
    tags: '5G',
    template_data: { items: [] },
  },
]

vi.mock('@/api/bom-scope', () => {
  return {
    bomScopeAPI: {
      listConfigTemplates: vi.fn().mockImplementation(() =>
        Promise.resolve({ data: { list: [
          { id: 'TPL_INDUSTRY_001', name: '智能控制器', code: 'TPL_INDUSTRY_001', industry_type: 'electronics' },
          { id: 'TPL_INDUSTRY_002', name: '配电柜', code: 'TPL_INDUSTRY_001A', industry_type: 'power' },
        ] } })
      ),
    },
  }
})

function mountLib(props: any = {}) {
  return mountWithPlugins(BOMConfigTemplates, {
    props: { show: true, productCode: 'PRD-001', ...props },
  })
}

describe('BOMConfigTemplates', () => {
  beforeEach(() => {
    vi.clearAllMocks()
  })

  it('renders industry templates when loaded', async () => {
    const wrapper = mountLib()
    await nextTick()
    await new Promise((r) => setTimeout(r, 50))
    await nextTick()
    const vm = wrapper.findComponent(BOMConfigTemplates).vm as any
    expect(vm.templates.length).toBeGreaterThan(0)
  })

  it('library header renders correctly', async () => {
    const wrapper = mountLib()
    await new Promise((r) => setTimeout(r, 50))
    await nextTick()
    // n-modal 内容被 teleport 到 document.body，检查 body
    const bodyHtml = document.body.innerHTML
    expect(bodyHtml).toContain('BOM 行业标准模板库')
  })

  it('industry filter narrows down templates', async () => {
    const wrapper = mountLib()
    await new Promise((r) => setTimeout(r, 50))
    await nextTick()
    const vm = wrapper.findComponent(BOMConfigTemplates).vm as any
    vm.templates = mockTemplates
    vm.selectedIndustry = 'industrial_control'
    await nextTick()
    expect(vm.filteredTemplates.length).toBe(2)
    expect(vm.filteredTemplates.every((t: any) => t.industry_type === 'industrial_control')).toBe(true)
  })

  it('search keyword filters by name', async () => {
    const wrapper = mountLib()
    await new Promise((r) => setTimeout(r, 50))
    await nextTick()
    const vm = wrapper.findComponent(BOMConfigTemplates).vm as any
    vm.templates = mockTemplates
    vm.searchKeyword = 'PLC'
    await nextTick()
    expect(vm.filteredTemplates.length).toBe(1)
    expect(vm.filteredTemplates[0].code).toBe('TPL_INDUSTRY_002A')
  })

  it('search by tag matches templates', async () => {
    const wrapper = mountLib()
    await new Promise((r) => setTimeout(r, 50))
    await nextTick()
    const vm = wrapper.findComponent(BOMConfigTemplates).vm as any
    vm.templates = mockTemplates
    vm.searchKeyword = '电力'
    await nextTick()
    expect(vm.filteredTemplates.length).toBe(1)
    expect(vm.filteredTemplates[0].industry_type).toBe('power')
  })

  it('preview modal opens with template data', async () => {
    const wrapper = mountLib()
    await new Promise((r) => setTimeout(r, 50))
    await nextTick()
    const vm = wrapper.findComponent(BOMConfigTemplates).vm as any
    vm.handlePreview(mockTemplates[0])
    await nextTick()
    expect(vm.previewTpl).toBeTruthy()
    expect(vm.previewTpl.id).toBe('TPL_INDUSTRY_001')
  })

  it('select emits event with template', async () => {
    const wrapper = mountLib()
    await new Promise((r) => setTimeout(r, 50))
    await nextTick()
    // handleSelect 关闭 modal 后 emit，需要找到 BOMConfigTemplates 组件实例直接监听
    const tplComp = wrapper.findComponent(BOMConfigTemplates)
    tplComp.vm.handleSelect(mockTemplates[0])
    const events = tplComp.emitted('select')
    expect(events).toBeTruthy()
    expect((events![0][0] as any).id).toBe('TPL_INDUSTRY_001')
  })

  it('industries computed list is unique', async () => {
    const wrapper = mountLib()
    await new Promise((r) => setTimeout(r, 50))
    await nextTick()
    const vm = wrapper.findComponent(BOMConfigTemplates).vm as any
    vm.templates = mockTemplates
    await nextTick()
    expect(vm.industries.length).toBeGreaterThan(0)
    expect(vm.industries[0].label).toBe('全部行业')
    const labels = vm.industries.map((i: any) => i.value)
    expect(new Set(labels).size).toBe(labels.length)
  })

  it('handles empty result gracefully', async () => {
    const wrapper = mountLib()
    await new Promise((r) => setTimeout(r, 50))
    await nextTick()
    const vm = wrapper.findComponent(BOMConfigTemplates).vm as any
    vm.templates = []
    vm.searchKeyword = '不存在的关键字'
    await nextTick()
    expect(vm.filteredTemplates.length).toBe(0)
  })
})
