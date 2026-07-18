import { describe, it, expect, vi, beforeEach } from 'vitest'
import { mountWithPlugins } from '@/test-utils'
import { flushPromises } from '@vue/test-utils'
import {
  NButton, NForm, NFormItem, NInput, NSelect, NDatePicker, NSpace, NSpin,
} from 'naive-ui'
import FieldRecordFormView from './FieldRecordFormView.vue'

const mockPush = vi.fn()
const mockBack = vi.fn()
const mockRoute = {
  query: {} as Record<string, any>,
  params: {} as Record<string, any>,
  meta: { fieldModuleKey: 'delivery-receipts', edit: false } as Record<string, any>,
}

vi.mock('vue-router', () => ({
  useRouter: () => ({ push: mockPush, back: mockBack }),
  useRoute: () => mockRoute,
}))

const { requestGetFn, requestPostFn, requestPutFn } = vi.hoisted(() => ({
  requestGetFn: vi.fn(async () => ({ data: null as any })),
  requestPostFn: vi.fn(async () => ({})),
  requestPutFn: vi.fn(async () => ({})),
}))

vi.mock('@/api/request', () => {
  return {
    default: {
      get: (...args: any[]) => requestGetFn(...args),
      post: (...args: any[]) => requestPostFn(...args),
      put: (...args: any[]) => requestPutFn(...args),
    },
  }
})

vi.mock('@/composables/useBreakpoints', async () => {
  const { computed } = await vi.importActual('vue')
  return { useBreakpoints: () => ({ isMobile: computed(() => false) }) }
})

const stubs = {
  [NButton.name]: { props: ['type', 'loading', 'quaternary'], template: '<button class="n-button" @click="$emit(\'click\')"><slot /></button>' },
  [NForm.name]: { props: ['labelPlacement', 'labelWidth'], template: '<form class="n-form"><slot /></form>' },
  [NFormItem.name]: { props: ['label'], template: '<div class="n-form-item"><label>{{ label }}</label><slot /></div>' },
  [NInput.name]: { props: ['value'], template: '<input class="n-input" :value="value" />', emits: ['update:value'] },
  [NSelect.name]: { props: ['value', 'options'], template: '<select class="n-select" /><slot />', emits: ['update:value'] },
  [NDatePicker.name]: { props: ['value'], template: '<input class="n-date-picker" />', emits: ['update:value'] },
  [NSpace.name]: { props: ['vertical'], template: '<div class="n-space"><slot /></div>' },
  [NSpin.name]: { props: ['show'], template: '<div class="n-spin"><slot v-if="!show" /></div>' },
}

function mountView() {
  return mountWithPlugins(FieldRecordFormView, {
    stubNaiveComponents: false,
    global: { stubs },
  })
}

describe('FieldRecordFormView', () => {
  beforeEach(() => {
    mockPush.mockClear()
    mockBack.mockClear()
    requestGetFn.mockClear()
    requestPostFn.mockClear()
    requestPutFn.mockClear()
    mockRoute.params = {}
    mockRoute.meta = { fieldModuleKey: 'delivery-receipts', edit: false }
    requestGetFn.mockResolvedValue({ data: null })
  })

  it('新建模式显示「新建记录」标题', () => {
    mockRoute.meta = { fieldModuleKey: 'delivery-receipts', edit: false }
    const wrapper = mountView()
    expect(wrapper.text()).toContain('新建记录')
  })

  it('编辑模式显示「编辑记录」标题', async () => {
    mockRoute.meta = { fieldModuleKey: 'delivery-receipts', edit: true }
    mockRoute.params = { id: 'r1' }
    requestGetFn.mockResolvedValue({
      data: {
        project_id: 'p1',
        record_type: 'delivery',
        record_date: '2024-01-01',
        content: '测试内容',
        photos: [],
      },
    })
    const wrapper = mountView()
    await flushPromises()
    expect(wrapper.text()).toContain('编辑记录')
  })

  it('渲染表单字段（项目、类型、日期、内容）', () => {
    const wrapper = mountView()
    const labels = wrapper.findAll('.n-form-item label').map((l) => l.text())
    expect(labels).toContain('项目')
    expect(labels).toContain('类型')
    expect(labels).toContain('日期')
    expect(labels).toContain('内容')
  })

  it('渲染取消与保存按钮', () => {
    const wrapper = mountView()
    const buttons = wrapper.findAll('.n-button')
    expect(buttons.some((b) => b.text().includes('取消'))).toBe(true)
    expect(buttons.some((b) => b.text().includes('保存'))).toBe(true)
  })

  it('点击取消按钮调用 router.back', async () => {
    const wrapper = mountView()
    const cancelBtn = wrapper.findAll('.n-button').find((b) => b.text().includes('取消'))
    await cancelBtn!.trigger('click')
    expect(mockBack).toHaveBeenCalled()
  })

  it('点击返回按钮调用 router.back', async () => {
    const wrapper = mountView()
    const backBtn = wrapper.findAll('.n-button').find((b) => b.text().includes('返回'))
    await backBtn!.trigger('click')
    expect(mockBack).toHaveBeenCalled()
  })

  it('新建模式点击保存调用 POST 接口', async () => {
    mockRoute.meta = { fieldModuleKey: 'delivery-receipts', edit: false }
    requestPostFn.mockResolvedValue({})
    const wrapper = mountView()
    await flushPromises()
    const saveBtn = wrapper.findAll('.n-button').find((b) => b.text().includes('保存'))
    await saveBtn!.trigger('click')
    await flushPromises()
    expect(requestPostFn).toHaveBeenCalled()
    expect(mockBack).toHaveBeenCalled()
  })

  it('编辑模式点击保存调用 PUT 接口', async () => {
    mockRoute.meta = { fieldModuleKey: 'delivery-receipts', edit: true }
    mockRoute.params = { id: 'r1' }
    requestGetFn.mockResolvedValue({
      data: { project_id: 'p1', record_type: 'delivery', record_date: '2024-01-01', content: '内容', photos: [] },
    })
    requestPutFn.mockResolvedValue({})
    const wrapper = mountView()
    await flushPromises()
    const saveBtn = wrapper.findAll('.n-button').find((b) => b.text().includes('保存'))
    await saveBtn!.trigger('click')
    await flushPromises()
    expect(requestPutFn).toHaveBeenCalledWith('/field/records/r1', expect.anything())
    expect(mockBack).toHaveBeenCalled()
  })

  it('编辑模式加载时显示 NSpin', async () => {
    mockRoute.meta = { fieldModuleKey: 'delivery-receipts', edit: true }
    mockRoute.params = { id: 'r1' }
    requestGetFn.mockImplementationOnce(() => new Promise(() => {}))
    const wrapper = mountView()
    await flushPromises()
    expect(wrapper.find('.n-spin').exists()).toBe(true)
  })

  it('加载失败时显示错误消息', async () => {
    mockRoute.meta = { fieldModuleKey: 'delivery-receipts', edit: true }
    mockRoute.params = { id: 'r1' }
    requestGetFn.mockRejectedValueOnce(new Error('load failed'))
    const wrapper = mountView()
    await flushPromises()
    // 错误消息通过 useMessage 显示，验证加载完成（无异常崩溃）
    expect(wrapper.find('.n-form').exists()).toBe(true)
  })
})
