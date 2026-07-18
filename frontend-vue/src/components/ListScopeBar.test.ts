import { describe, it, expect, vi, beforeEach } from 'vitest'
import { nextTick } from 'vue'
import { createPinia, setActivePinia, type Pinia } from 'pinia'
import ListScopeBar from './ListScopeBar.vue'
import { mountWithPlugins } from '@/test-utils'
import { useWorkContextStore } from '@/stores/workContext'

// 用一个简单的占位 stub 替换 ProjectScopeTreeSelect，避免触发其内部复杂依赖
const ProjectScopeTreeSelectStub = {
  name: 'ProjectScopeTreeSelect',
  props: ['variant', 'autoScope', 'width', 'useTreeSelect', 'placeholder'],
  template: '<div class="project-scope-tree-select-stub" data-variant="compact"></div>',
}

describe('ListScopeBar', () => {
  let pinia: Pinia

  beforeEach(() => {
    pinia = createPinia()
    setActivePinia(pinia)
  })

  function mountBar() {
    return mountWithPlugins(ListScopeBar, {
      pinia,
      global: {
        stubs: {
          ProjectScopeTreeSelect: ProjectScopeTreeSelectStub,
        },
      },
    })
  }

  it('渲染 .list-scope-bar 容器', () => {
    const wrapper = mountBar()
    expect(wrapper.find('.list-scope-bar').exists()).toBe(true)
  })

  it('渲染 ProjectScopeTreeSelect 子组件', () => {
    const wrapper = mountBar()
    expect(wrapper.findComponent(ProjectScopeTreeSelectStub).exists()).toBe(true)
    expect(wrapper.find('.project-scope-tree-select-stub').exists()).toBe(true)
  })

  it('向 ProjectScopeTreeSelect 传递 compact variant 与 auto-scope 属性', () => {
    const wrapper = mountBar()
    const stub = wrapper.findComponent(ProjectScopeTreeSelectStub)
    expect(stub.props('variant')).toBe('compact')
    expect(stub.props('autoScope')).toBe(true)
    expect(stub.props('width')).toBe(380)
  })

  it('全局模式下不渲染 scope NTag', () => {
    const wrapper = mountBar()
    expect(wrapper.findAll('.n-tag')).toHaveLength(0)
  })

  it('项目隔离模式下渲染 NTag 显示项目 label', async () => {
    const store = useWorkContextStore()
    store.enterProject({
      id: 'p-1',
      code: 'PRJ001',
      name: '智造项目',
      root_correlation_id: 'c',
      flow_line_id: 'standard',
      current_stage: 'procurement',
    })
    const wrapper = mountBar()
    await nextTick()
    const tags = wrapper.findAll('.n-tag')
    expect(tags).toHaveLength(1)
    expect(tags[0].text()).toContain('PRJ001')
    expect(tags[0].text()).toContain('智造项目')
  })

  it('批次隔离模式下渲染 NTag 显示批次 label', async () => {
    const store = useWorkContextStore()
    store.enterBatch({
      id: 'b-1',
      lot_no: 'LOT2024',
      material_name: '铝合金',
      project_id: 'p-1',
      flow_line_id: 'standard',
      current_stage: 'production',
      correlation_id: 'c-1',
    })
    const wrapper = mountBar()
    await nextTick()
    const tags = wrapper.findAll('.n-tag')
    expect(tags).toHaveLength(1)
    expect(tags[0].text()).toContain('LOT2024')
    expect(tags[0].text()).toContain('铝合金')
  })

  it('从隔离模式切回全局模式时 NTag 消失', async () => {
    const store = useWorkContextStore()
    store.enterProject({
      id: 'p-1',
      code: 'PRJ001',
      name: '项目',
      root_correlation_id: 'c',
      flow_line_id: 'standard',
      current_stage: 'procurement',
    })
    const wrapper = mountBar()
    await nextTick()
    expect(wrapper.findAll('.n-tag')).toHaveLength(1)
    store.enterGlobal()
    await nextTick()
    expect(wrapper.findAll('.n-tag')).toHaveLength(0)
  })

  it('NTag 应用 scope-tag 类', async () => {
    const store = useWorkContextStore()
    store.enterProject({
      id: 'p-1',
      code: 'P',
      name: '项目',
      root_correlation_id: 'c',
      flow_line_id: 'standard',
      current_stage: 'procurement',
    })
    const wrapper = mountBar()
    await nextTick()
    expect(wrapper.find('.scope-tag').exists()).toBe(true)
  })
})
