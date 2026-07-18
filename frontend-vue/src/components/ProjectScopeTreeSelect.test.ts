import { describe, it, expect, vi, beforeEach } from 'vitest'
import { nextTick, ref } from 'vue'
import { createPinia, setActivePinia } from 'pinia'
import {
  NInput, NTree, NTreeSelect, NPopover, NButton, NSpin, NEmpty, NTag, NSpace,
} from 'naive-ui'
import { mountWithPlugins } from '@/test-utils'
import ProjectScopeTreeSelect from './ProjectScopeTreeSelect.vue'
import { useWorkContextStore } from '@/stores/workContext'

const mockPush = vi.fn()
vi.mock('vue-router', () => ({
  useRouter: () => ({ push: mockPush }),
}))

// mock useProjectTree — 使用真正的 ref 才能触发响应式更新
const treeNodesRef = ref<any[]>([])
const searchHitsRef = ref<any[]>([])
const loadingRef = ref(false)
const searchQueryRef = ref('')
const treeSelectOptionsRef = ref<any[]>([])
const selectedKeyRef = ref<string | null>(null)
const previewKeyRef = ref<string | null>(null)
const mockLoadTree = vi.fn()
const mockSearch = vi.fn()
const mockFindNode = vi.fn()
const mockSelectKey = vi.fn()
const mockEnterScopeFromHit = vi.fn()

vi.mock('@/composables/useProjectTree', () => ({
  useProjectTree: () => ({
    treeNodes: treeNodesRef,
    searchHits: searchHitsRef,
    loading: loadingRef,
    searchQuery: searchQueryRef,
    treeSelectOptions: treeSelectOptionsRef,
    selectedKey: selectedKeyRef,
    previewKey: previewKeyRef,
    loadTree: mockLoadTree,
    search: mockSearch,
    findNode: mockFindNode,
    selectKey: mockSelectKey,
    enterScopeFromHit: mockEnterScopeFromHit,
  }),
}))

const NoAttrs = (template: string, props: string[] = []) => ({
  inheritAttrs: false,
  props,
  template,
})

function mountSelect(props: Record<string, unknown> = {}, slots: Record<string, string> = {}) {
  return mountWithPlugins(ProjectScopeTreeSelect, {
    props: {
      variant: 'panel',
      ...props,
    },
    slots,
    global: {
      stubs: {
        [NInput.name]: NoAttrs('<div class="n-input"><slot name="prefix" /><slot /></div>'),
        [NTree.name]: NoAttrs('<div class="n-tree"><slot /></div>'),
        [NTreeSelect.name]: NoAttrs('<div class="n-tree-select"></div>'),
        [NPopover.name]: NoAttrs('<div class="n-popover"><slot /><slot name="trigger" /></div>'),
        [NButton.name]: NoAttrs('<button class="n-button" @click="$emit(\'click\', $event)"><slot /></button>'),
        [NSpin.name]: NoAttrs('<div class="n-spin"><slot /></div>'),
        [NEmpty.name]: NoAttrs('<div class="n-empty">{{ description }}<slot /></div>', ['description']),
        [NTag.name]: NoAttrs('<span class="n-tag"><slot /></span>'),
        [NSpace.name]: NoAttrs('<div class="n-space"><slot /></div>'),
      },
    },
  })
}

describe('ProjectScopeTreeSelect', () => {
  beforeEach(() => {
    setActivePinia(createPinia())
    mockPush.mockReset()
    mockLoadTree.mockReset()
    mockSearch.mockReset()
    mockFindNode.mockReset()
    mockSelectKey.mockReset()
    mockEnterScopeFromHit.mockReset()
    treeNodesRef.value = []
    searchHitsRef.value = []
    loadingRef.value = false
    searchQueryRef.value = ''
    treeSelectOptionsRef.value = []
    selectedKeyRef.value = null
    previewKeyRef.value = null
  })

  it('默认 variant=compact', () => {
    const wrapper = mountSelect({ variant: undefined })
    const comp = wrapper.findComponent(ProjectScopeTreeSelect)
    const vm = comp.vm as any
    expect(vm.variant).toBe('compact')
  })

  it('默认 autoScope=true', () => {
    const wrapper = mountSelect()
    const comp = wrapper.findComponent(ProjectScopeTreeSelect)
    const vm = comp.vm as any
    expect(vm.autoScope).toBe(true)
  })

  it('默认 placeholder="搜索项目 / 批次 / 单号…"', () => {
    const wrapper = mountSelect()
    const comp = wrapper.findComponent(ProjectScopeTreeSelect)
    const vm = comp.vm as any
    expect(vm.placeholder).toBe('搜索项目 / 批次 / 单号…')
  })

  it('自定义 placeholder', () => {
    const wrapper = mountSelect({ placeholder: '请选择' })
    const comp = wrapper.findComponent(ProjectScopeTreeSelect)
    const vm = comp.vm as any
    expect(vm.placeholder).toBe('请选择')
  })

  it('默认 width=480', () => {
    const wrapper = mountSelect()
    const comp = wrapper.findComponent(ProjectScopeTreeSelect)
    const vm = comp.vm as any
    expect(vm.width).toBe(480)
  })

  it('panel 模式渲染搜索框', () => {
    const wrapper = mountSelect({ variant: 'panel' })
    expect(wrapper.find('.n-input').exists()).toBe(true)
  })

  it('panel 模式 treeOptions 为空时渲染 NEmpty', () => {
    const wrapper = mountSelect({ variant: 'panel' })
    expect(wrapper.find('.n-empty').exists()).toBe(true)
    expect(wrapper.html()).toContain('无匹配项目')
  })

  it('panel 模式 treeOptions 有数据时渲染 NTree', async () => {
    treeNodesRef.value = [
      { key: 'p1', label: '项目1', type: 'project', children: [] },
    ]
    const wrapper = mountSelect({ variant: 'panel' })
    await nextTick()
    expect(wrapper.find('.n-tree').exists()).toBe(true)
    expect(wrapper.find('.n-empty').exists()).toBe(false)
  })

  it('panel 模式有 searchHits 时渲染 hits 区域', async () => {
    searchHitsRef.value = [
      { kind: 'project', id: 'p1', label: '项目A' },
    ]
    const wrapper = mountSelect({ variant: 'panel' })
    await nextTick()
    expect(wrapper.find('.search-hits').exists()).toBe(true)
    expect(wrapper.html()).toContain('项目A')
  })

  it('onSearchInput 触发 search（带防抖）', async () => {
    const wrapper = mountSelect({ variant: 'panel' })
    const comp = wrapper.findComponent(ProjectScopeTreeSelect)
    const vm = comp.vm as any
    vm.onSearchInput('关键字')
    expect(searchQueryRef.value).toBe('关键字')
    // 防抖等待
    await new Promise((r) => setTimeout(r, 350))
    expect(mockSearch).toHaveBeenCalledWith('关键字')
  })

  it('onSearchInput 多次输入只触发一次 search（防抖）', async () => {
    const wrapper = mountSelect({ variant: 'panel' })
    const comp = wrapper.findComponent(ProjectScopeTreeSelect)
    const vm = comp.vm as any
    vm.onSearchInput('a')
    vm.onSearchInput('ab')
    vm.onSearchInput('abc')
    await new Promise((r) => setTimeout(r, 350))
    expect(mockSearch).toHaveBeenCalledTimes(1)
    expect(mockSearch).toHaveBeenCalledWith('abc')
  })

  it('handleTreeSelect 选中节点调用 selectKey 并 emit select', () => {
    mockFindNode.mockReturnValue({ key: 'p1', label: '项目1', type: 'project' })
    const wrapper = mountSelect()
    const comp = wrapper.findComponent(ProjectScopeTreeSelect)
    const vm = comp.vm as any
    vm.handleTreeSelect(['p1'])
    expect(mockFindNode).toHaveBeenCalledWith('p1')
    expect(mockSelectKey).toHaveBeenCalledWith('p1', true)
    expect(comp.emitted('select')).toBeTruthy()
    expect(comp.emitted('select')![0][0]).toMatchObject({ key: 'p1' })
  })

  it('handleTreeSelect 选中 group 节点不触发 emit', () => {
    mockFindNode.mockReturnValue({ key: 'g1', label: '分组', type: 'group' })
    const wrapper = mountSelect()
    const comp = wrapper.findComponent(ProjectScopeTreeSelect)
    const vm = comp.vm as any
    vm.handleTreeSelect(['g1'])
    expect(mockSelectKey).not.toHaveBeenCalled()
    expect(comp.emitted('select')).toBeFalsy()
  })

  it('handleTreeSelect 空数组直接返回', () => {
    const wrapper = mountSelect()
    const comp = wrapper.findComponent(ProjectScopeTreeSelect)
    const vm = comp.vm as any
    vm.handleTreeSelect([])
    expect(mockFindNode).not.toHaveBeenCalled()
    expect(comp.emitted('select')).toBeFalsy()
  })

  it('handleTreeSelect 未找到节点时不 emit', () => {
    mockFindNode.mockReturnValue(undefined)
    const wrapper = mountSelect()
    const comp = wrapper.findComponent(ProjectScopeTreeSelect)
    const vm = comp.vm as any
    vm.handleTreeSelect(['unknown'])
    expect(comp.emitted('select')).toBeFalsy()
  })

  it('handleTreeSelectValue 传 null 在 autoScope 下 enterGlobal', () => {
    // 使用真实 Pinia + useWorkContextStore 验证 enterGlobal 调用
    // 源码：if (!key) { if (props.autoScope) workCtx.enterGlobal(); emit('select', null); return }
    // 注意：mountWithPlugins 会创建新的 Pinia 并 setActivePinia，
    // 必须在 mount 之后获取 store，才能拿到与组件相同的实例
    const wrapper = mountSelect({ autoScope: true })
    const comp = wrapper.findComponent(ProjectScopeTreeSelect)
    const vm = comp.vm as any
    const workCtx = useWorkContextStore()
    workCtx.enterProject({
      id: 'p1',
      code: 'PRJ001',
      name: '项目A',
      flow_line_id: 'standard',
      current_stage: 'procurement',
      root_correlation_id: 'c1',
    })
    expect(workCtx.isScoped).toBe(true)
    expect(workCtx.mode).toBe('project')

    vm.handleTreeSelectValue(null)

    expect(workCtx.mode).toBe('global')
    expect(workCtx.isScoped).toBe(false)
    expect(mockSelectKey).not.toHaveBeenCalled()
    expect(comp.emitted('select')).toBeTruthy()
    expect(comp.emitted('select')![0][0]).toBeNull()
  })

  it('handleTreeSelectValue 传 null 在 autoScope=false 时不 enterGlobal', () => {
    const wrapper = mountSelect({ autoScope: false })
    const comp = wrapper.findComponent(ProjectScopeTreeSelect)
    const vm = comp.vm as any
    const workCtx = useWorkContextStore()
    workCtx.enterProject({
      id: 'p1',
      code: 'PRJ001',
      name: '项目A',
      flow_line_id: 'standard',
      current_stage: 'procurement',
      root_correlation_id: 'c1',
    })
    expect(workCtx.isScoped).toBe(true)

    vm.handleTreeSelectValue(null)

    // autoScope=false 时不调用 enterGlobal，仍保持隔离状态
    expect(workCtx.mode).toBe('project')
    expect(workCtx.isScoped).toBe(true)
    expect(comp.emitted('select')).toBeTruthy()
    expect(comp.emitted('select')![0][0]).toBeNull()
  })

  it('handleTreeSelectValue 传有效 key 走 handleTreeSelect 分支', () => {
    mockFindNode.mockReturnValue({ key: 'p1', label: '项目1', type: 'project' })
    const wrapper = mountSelect()
    const comp = wrapper.findComponent(ProjectScopeTreeSelect)
    const vm = comp.vm as any
    vm.handleTreeSelectValue('p1')
    expect(mockFindNode).toHaveBeenCalledWith('p1')
    expect(mockSelectKey).toHaveBeenCalledWith('p1', true)
    expect(comp.emitted('select')).toBeTruthy()
    expect(comp.emitted('select')![0][0]).toMatchObject({ key: 'p1' })
  })

  it('handleHitClick 调用 enterScopeFromHit 并 emit hit', () => {
    const hit = { kind: 'purchase_order', id: 'po-1', label: 'PO-001' }
    const wrapper = mountSelect()
    const comp = wrapper.findComponent(ProjectScopeTreeSelect)
    const vm = comp.vm as any
    vm.handleHitClick(hit)
    expect(mockEnterScopeFromHit).toHaveBeenCalledWith(hit)
    expect(comp.emitted('hit')).toBeTruthy()
    expect(comp.emitted('hit')![0][0]).toBe(hit)
  })

  it('handleHitClick purchase_order 跳转 purchase-order-detail', () => {
    const hit = { kind: 'purchase_order', id: 'po-1', label: 'PO-001' }
    const wrapper = mountSelect()
    const comp = wrapper.findComponent(ProjectScopeTreeSelect)
    const vm = comp.vm as any
    vm.handleHitClick(hit)
    expect(mockPush).toHaveBeenCalledWith({
      name: 'purchase-order-detail',
      params: { id: 'po-1' },
    })
  })

  it('handleHitClick production_order 跳转 production-order-detail', () => {
    const hit = { kind: 'production_order', id: 'wo-1', label: 'WO-001' }
    const wrapper = mountSelect()
    const comp = wrapper.findComponent(ProjectScopeTreeSelect)
    const vm = comp.vm as any
    vm.handleHitClick(hit)
    expect(mockPush).toHaveBeenCalledWith({
      name: 'production-order-detail',
      params: { id: 'wo-1' },
    })
  })

  it('handleHitClick shipment 跳转 shipment-detail', () => {
    const hit = { kind: 'shipment', id: 'sh-1', label: 'SH-001' }
    const wrapper = mountSelect()
    const comp = wrapper.findComponent(ProjectScopeTreeSelect)
    const vm = comp.vm as any
    vm.handleHitClick(hit)
    expect(mockPush).toHaveBeenCalledWith({
      name: 'shipment-detail',
      params: { id: 'sh-1' },
    })
  })

  it('handleHitClick invoice 跳转 invoice-detail', () => {
    const hit = { kind: 'invoice', id: 'inv-1', label: 'INV-001' }
    const wrapper = mountSelect()
    const comp = wrapper.findComponent(ProjectScopeTreeSelect)
    const vm = comp.vm as any
    vm.handleHitClick(hit)
    expect(mockPush).toHaveBeenCalledWith({
      name: 'invoice-detail',
      params: { id: 'inv-1' },
    })
  })

  it('stageTagType assets 返回 success', () => {
    const wrapper = mountSelect()
    const comp = wrapper.findComponent(ProjectScopeTreeSelect)
    const vm = comp.vm as any
    expect(vm.stageTagType('assets')).toBe('success')
  })

  it('stageTagType installation 返回 info', () => {
    const wrapper = mountSelect()
    const comp = wrapper.findComponent(ProjectScopeTreeSelect)
    const vm = comp.vm as any
    expect(vm.stageTagType('installation')).toBe('info')
  })

  it('stageTagType production 返回 warning', () => {
    const wrapper = mountSelect()
    const comp = wrapper.findComponent(ProjectScopeTreeSelect)
    const vm = comp.vm as any
    expect(vm.stageTagType('production')).toBe('warning')
  })

  it('stageTagType undefined 返回 default', () => {
    const wrapper = mountSelect()
    const comp = wrapper.findComponent(ProjectScopeTreeSelect)
    const vm = comp.vm as any
    expect(vm.stageTagType(undefined)).toBe('default')
  })

  it('useTreeSelect=true 渲染 NTreeSelect', () => {
    const wrapper = mountSelect({ useTreeSelect: true })
    expect(wrapper.find('.n-tree-select').exists()).toBe(true)
    // 不渲染 panel 内容
    expect(wrapper.find('.scope-panel--inline').exists()).toBe(false)
  })

  it('useTreeSelect=true 时 treeValue 跟随 previewKey（autoScope=false）', () => {
    previewKeyRef.value = 'project:p1'
    const wrapper = mountSelect({ useTreeSelect: true, autoScope: false })
    const comp = wrapper.findComponent(ProjectScopeTreeSelect)
    const vm = comp.vm as any
    expect(vm.treeValue).toBe('project:p1')
  })

  it('useTreeSelect=true 时 treeValue 跟随 selectedKey（autoScope=true）', () => {
    selectedKeyRef.value = 'batch:b1'
    const wrapper = mountSelect({ useTreeSelect: true, autoScope: true })
    const comp = wrapper.findComponent(ProjectScopeTreeSelect)
    const vm = comp.vm as any
    expect(vm.treeValue).toBe('batch:b1')
  })
})
