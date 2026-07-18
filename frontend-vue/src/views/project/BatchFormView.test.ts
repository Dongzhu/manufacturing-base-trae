import { describe, it, expect, vi, beforeEach } from 'vitest'
import { mountWithPlugins } from '@/test-utils'
import { flushPromises } from '@vue/test-utils'
import {
  NForm, NFormItem, NInput, NInputNumber, NSelect, NButton, NSpace,
} from 'naive-ui'
import BatchFormView from './BatchFormView.vue'

const { state, listProjectsFn, createFn, pushFn, backFn, routeQuery } = vi.hoisted(() => ({
  state: {
    projects: [{ id: 'p1', code: 'PRJ-001', name: '项目A' }],
  },
  listProjectsFn: vi.fn(async () => ({ data: { items: state.projects, total: state.projects.length } })),
  createFn: vi.fn(async () => ({ data: { id: 'b-new' } })),
  pushFn: vi.fn(),
  backFn: vi.fn(),
  routeQuery: { project_id: '' },
}))

vi.mock('vue-router', () => ({
  useRouter: () => ({ push: pushFn, back: backFn }),
  useRoute: () => ({ params: {}, query: routeQuery }),
}))

vi.mock('@/api/project', () => ({
  createBatch: (...args: any[]) => createFn(...args),
  listProjects: (...args: any[]) => listProjectsFn(...args),
}))

vi.mock('@/config/processFlow', () => ({
  FLOW_LINES: [{ id: 'standard', name: '标准主线' }],
  STAGES_CHRONOLOGICAL: [{ key: 'procurement', label: '采购' }, { key: 'production', label: '生产' }],
}))

const stubs = {
  [NForm.name]: { props: ['disabled'], template: '<form class="n-form"><slot /></form>' },
  [NFormItem.name]: { props: ['label', 'required'], template: '<div class="n-form-item"><label>{{ label }}</label><slot /></div>' },
  [NInput.name]: { props: ['value'], template: '<input class="n-input" />' },
  [NInputNumber.name]: { props: ['value', 'min'], template: '<input class="n-input-number" type="number" />' },
  [NSelect.name]: { props: ['value', 'options'], template: '<select class="n-select" />' },
  [NButton.name]: { props: ['loading', 'type'], template: '<button class="n-button" @click="$emit(\'click\')"><slot /></button>' },
  [NSpace.name]: { template: '<div class="n-space"><slot /></div>' },
}

function mountView() {
  return mountWithPlugins(BatchFormView, {
    stubNaiveComponents: false,
    global: { stubs },
  })
}

describe('BatchFormView', () => {
  beforeEach(() => {
    state.projects = [{ id: 'p1', code: 'PRJ-001', name: '项目A' }]
    routeQuery.project_id = ''
    listProjectsFn.mockClear()
    createFn.mockClear()
    pushFn.mockClear()
    backFn.mockClear()
  })

  it('渲染页面标题与副标题', async () => {
    const wrapper = mountView()
    await flushPromises()
    expect(wrapper.text()).toContain('新建货物批次')
    expect(wrapper.text()).toContain('批次创建时自动生成链路标识')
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
    expect(text).toContain('所属项目')
    expect(text).toContain('批次号')
    expect(text).toContain('物料/成品名称')
  })

  it('渲染创建与取消按钮', async () => {
    const wrapper = mountView()
    await flushPromises()
    const text = wrapper.text()
    expect(text).toContain('创建')
    expect(text).toContain('取消')
  })

  it('挂载时调用 listProjects 加载项目选项', async () => {
    mountView()
    await flushPromises()
    expect(listProjectsFn).toHaveBeenCalled()
  })

  it('route.query.project_id 存在时作为初始值', async () => {
    routeQuery.project_id = 'p1'
    const wrapper = mountView()
    await flushPromises()
    const comp = wrapper.findComponent(BatchFormView)
    expect((comp.vm as any).form.project_id).toBe('p1')
  })

  it('未填必填项时 submit 提示警告', async () => {
    const wrapper = mountView()
    await flushPromises()
    const comp = wrapper.findComponent(BatchFormView)
    ;(comp.vm as any).form.project_id = ''
    ;(comp.vm as any).form.lot_no = ''
    ;(comp.vm as any).form.material_name = ''
    await (comp.vm as any).submit()
    expect((wrapper as any).__naive.message.warning).toHaveBeenCalledWith('请填写必填项')
    expect(createFn).not.toHaveBeenCalled()
  })

  it('提交成功后跳转批次详情页', async () => {
    const wrapper = mountView()
    await flushPromises()
    const comp = wrapper.findComponent(BatchFormView)
    ;(comp.vm as any).form.project_id = 'p1'
    ;(comp.vm as any).form.lot_no = 'LOT-001'
    ;(comp.vm as any).form.material_name = '物料A'
    await (comp.vm as any).submit()
    await flushPromises()
    expect(createFn).toHaveBeenCalled()
    expect((wrapper as any).__naive.message.success).toHaveBeenCalledWith('批次已创建')
    expect(pushFn).toHaveBeenCalledWith({ name: 'batch-detail', params: { id: 'b-new' } })
  })

  it('创建失败时显示错误消息', async () => {
    createFn.mockRejectedValueOnce(new Error('创建失败'))
    const wrapper = mountView()
    await flushPromises()
    const comp = wrapper.findComponent(BatchFormView)
    ;(comp.vm as any).form.project_id = 'p1'
    ;(comp.vm as any).form.lot_no = 'LOT-001'
    ;(comp.vm as any).form.material_name = '物料A'
    await (comp.vm as any).submit()
    await flushPromises()
    expect((wrapper as any).__naive.message.error).toHaveBeenCalledWith('创建失败')
  })
})
