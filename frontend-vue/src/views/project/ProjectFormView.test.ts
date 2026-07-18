import { describe, it, expect, vi, beforeEach } from 'vitest'
import { mountWithPlugins } from '@/test-utils'
import { flushPromises } from '@vue/test-utils'
import {
  NForm, NFormItem, NInput, NSelect, NButton, NSpace, NDataTable, NPopconfirm,
} from 'naive-ui'
import ProjectFormView from './ProjectFormView.vue'

const { state, listProjectsFn, getFn, createFn, updateFn, addRelFn, deleteRelFn, pushFn, backFn, routeParams } = vi.hoisted(() => ({
  state: {
    projects: [{ id: 'p2', code: 'PRJ-002', name: '项目B' }],
    project: null as any,
    throwError: false,
  },
  listProjectsFn: vi.fn(async () => ({ data: { items: state.projects, total: state.projects.length } })),
  getFn: vi.fn(async () => ({ data: state.project })),
  createFn: vi.fn(async () => ({ data: { id: 'p-new' } })),
  updateFn: vi.fn(async () => ({ data: {} })),
  addRelFn: vi.fn(async () => ({ data: { id: 'rel-1', target_project_id: 'p2', relation_type: 'related', remark: '' } })),
  deleteRelFn: vi.fn(async () => ({ data: {} })),
  pushFn: vi.fn(),
  backFn: vi.fn(),
  routeParams: { id: '' },
}))

vi.mock('vue-router', () => ({
  useRouter: () => ({ push: pushFn, back: backFn }),
  useRoute: () => ({ params: routeParams, query: {} }),
}))

vi.mock('@/api/project', () => ({
  createProject: (...args: any[]) => createFn(...args),
  getProject: (...args: any[]) => getFn(...args),
  updateProject: (...args: any[]) => updateFn(...args),
  listProjects: (...args: any[]) => listProjectsFn(...args),
  addProjectRelation: (...args: any[]) => addRelFn(...args),
  deleteProjectRelation: (...args: any[]) => deleteRelFn(...args),
}))

vi.mock('@/config/processFlow', () => ({
  FLOW_LINES: [{ id: 'standard', name: '标准主线' }],
}))

const stubs = {
  [NForm.name]: { props: ['disabled'], template: '<form class="n-form"><slot /></form>' },
  [NFormItem.name]: { props: ['label', 'required'], template: '<div class="n-form-item"><label>{{ label }}</label><slot /></div>' },
  [NInput.name]: { props: ['value', 'disabled'], template: '<input class="n-input" />' },
  [NSelect.name]: { props: ['value', 'options'], template: '<select class="n-select" />' },
  [NButton.name]: { props: ['loading', 'type'], template: '<button class="n-button" @click="$emit(\'click\')"><slot /></button>' },
  [NSpace.name]: { template: '<div class="n-space"><slot /></div>' },
  [NDataTable.name]: { props: ['data', 'columns'], template: '<div class="n-data-table"><slot /></div>' },
  [NPopconfirm.name]: { template: '<div class="n-popconfirm"><slot /><slot name="trigger" /></div>' },
}

function mountView() {
  return mountWithPlugins(ProjectFormView, {
    stubNaiveComponents: false,
    global: { stubs },
  })
}

describe('ProjectFormView', () => {
  beforeEach(() => {
    state.projects = [{ id: 'p2', code: 'PRJ-002', name: '项目B' }]
    state.project = null
    state.throwError = false
    routeParams.id = ''
    listProjectsFn.mockClear()
    getFn.mockClear()
    createFn.mockClear()
    updateFn.mockClear()
    addRelFn.mockClear()
    deleteRelFn.mockClear()
    pushFn.mockClear()
    backFn.mockClear()
  })

  it('新建模式渲染新建项目标题', async () => {
    const wrapper = mountView()
    await flushPromises()
    expect(wrapper.text()).toContain('新建项目')
  })

  it('编辑模式渲染编辑项目标题', async () => {
    routeParams.id = 'p1'
    state.project = { id: 'p1', code: 'PRJ-001', name: '项目A', customer: '客户A', flow_line_id: 'standard', remark: '', relations: [] }
    const wrapper = mountView()
    await flushPromises()
    expect(wrapper.text()).toContain('编辑项目')
  })

  it('渲染返回按钮', async () => {
    const wrapper = mountView()
    await flushPromises()
    expect(wrapper.text()).toContain('返回')
  })

  it('点击返回按钮调用 router.back', async () => {
    const wrapper = mountView()
    await flushPromises()
    const backBtn = wrapper.findAll('.n-button').find((b) => b.text().includes('返回'))!
    await backBtn.trigger('click')
    expect(backFn).toHaveBeenCalled()
  })

  it('渲染必填表单项', async () => {
    const wrapper = mountView()
    await flushPromises()
    const text = wrapper.text()
    expect(text).toContain('项目编号')
    expect(text).toContain('项目名称')
    expect(text).toContain('客户')
  })

  it('渲染项目关联区域', async () => {
    const wrapper = mountView()
    await flushPromises()
    expect(wrapper.text()).toContain('项目关联')
    expect(wrapper.text()).toContain('添加关联')
  })

  it('挂载时调用 listProjects 加载项目选项', async () => {
    mountView()
    await flushPromises()
    expect(listProjectsFn).toHaveBeenCalled()
  })

  it('编辑模式挂载时调用 getProject 加载详情', async () => {
    routeParams.id = 'p1'
    state.project = { id: 'p1', code: 'PRJ-001', name: '项目A', customer: '客户A', flow_line_id: 'standard', remark: '', relations: [] }
    mountView()
    await flushPromises()
    expect(getFn).toHaveBeenCalledWith('p1')
  })

  it('新建模式提交成功后跳转详情页', async () => {
    const wrapper = mountView()
    await flushPromises()
    const comp = wrapper.findComponent(ProjectFormView)
    ;(comp.vm as any).form.code = 'PRJ-001'
    ;(comp.vm as any).form.name = '项目A'
    ;(comp.vm as any).form.customer = '客户A'
    await (comp.vm as any).submit()
    await flushPromises()
    expect(createFn).toHaveBeenCalled()
    expect((wrapper as any).__naive.message.success).toHaveBeenCalledWith('项目已创建')
    expect(pushFn).toHaveBeenCalledWith({ name: 'project-detail', params: { id: 'p-new' } })
  })

  it('未填必填项时 submit 提示警告', async () => {
    const wrapper = mountView()
    await flushPromises()
    const comp = wrapper.findComponent(ProjectFormView)
    ;(comp.vm as any).form.code = ''
    ;(comp.vm as any).form.name = ''
    ;(comp.vm as any).form.customer = ''
    await (comp.vm as any).submit()
    expect((wrapper as any).__naive.message.warning).toHaveBeenCalledWith('请填写必填项')
    expect(createFn).not.toHaveBeenCalled()
  })
})
