import { describe, it, expect, vi, beforeEach } from 'vitest'
import { ref, computed } from 'vue'
import {
  NButton, NDataTable, NTag, NSpace, NModal, NSelect,
  NCard, NForm, NFormItem, NInput, NSwitch, NSpin, NGrid, NGi,
} from 'naive-ui'
import { mountWithPlugins } from '@/test-utils'
import SystemParamsView from './SystemParamsView.vue'
import { createPinia, setActivePinia } from 'pinia'

const mockPush = vi.fn()
vi.mock('vue-router', () => ({
  useRouter: () => ({ push: mockPush }),
}))

const state = vi.hoisted(() => ({
  settings: [] as any[],
  listFn: vi.fn(),
  updateFn: vi.fn(),
}))

vi.mock('@/api/settings', async (importOriginal) => {
  const actual = await importOriginal() as any
  return {
    ...actual,
    listSettings: (...args: any[]) => state.listFn(...args),
    updateSettings: (...args: any[]) => state.updateFn(...args),
  }
})

vi.mock('@/stores/auth', () => ({
  useAuthStore: () => ({
    user: { id: 'u1', username: 'admin', display_name: '管理员', roles: ['admin'], permissions: ['system:admin'] },
    token: 'fake-token',
    ready: ref(true),
    isLoggedIn: computed(() => true),
    permissions: computed(() => ['system:admin']),
    login: vi.fn(),
    logout: vi.fn(),
    bootstrap: vi.fn(),
    refreshUser: vi.fn(),
  }),
}))

const NoAttrs = (template: string, props: string[] = []) => ({
  inheritAttrs: false,
  props,
  template,
})

function mountView() {
  return mountWithPlugins(SystemParamsView, {
    global: {
      stubs: {
        [NButton.name]: NoAttrs(
          '<button class="n-button" :loading="loading" @click="$emit(\'click\')"><slot /></button>',
          ['loading'],
        ),
        [NCard.name]: NoAttrs(
          '<div class="n-card"><div v-if="title" class="n-card-title">{{ title }}</div><slot /></div>',
          ['title', 'bordered'],
        ),
        [NForm.name]: NoAttrs('<div class="n-form"><slot /></div>'),
        [NFormItem.name]: NoAttrs(
          '<div class="n-form-item"><label v-if="label">{{ label }}</label><slot /></div>',
          ['label', 'feedback'],
        ),
        [NInput.name]: NoAttrs(
          '<input class="n-input" :value="value" :disabled="disabled" />',
          ['value', 'disabled', 'placeholder'],
        ),
        [NSwitch.name]: NoAttrs(
          '<div class="n-switch" :value="value" :disabled="disabled" @update:value="$emit(\'update:value\', $event)"></div>',
          ['value', 'disabled'],
        ),
        [NSpin.name]: NoAttrs('<div class="n-spin"><slot v-if="!show" /></div>', ['show']),
        [NGrid.name]: NoAttrs('<div class="n-grid"><slot /></div>'),
        [NGi.name]: NoAttrs('<div class="n-gi"><slot /></div>'),
        [NTag.name]: NoAttrs('<span class="n-tag"><slot /></span>'),
        [NSpace.name]: NoAttrs('<div class="n-space"><slot /></div>'),
      },
    },
  })
}

describe('SystemParamsView', () => {
  beforeEach(() => {
    setActivePinia(createPinia())
    mockPush.mockClear()
    state.settings = []
    state.listFn.mockReset()
    state.updateFn.mockReset()
    state.listFn.mockResolvedValue({ data: [] })
    state.updateFn.mockResolvedValue({ data: [] })
  })

  it('渲染页面标题', async () => {
    const wrapper = mountView()
    expect(wrapper.find('h2').text()).toContain('系统参数')
  })

  it('渲染返回设置按钮', () => {
    const wrapper = mountView()
    const btn = wrapper.findAll('.n-button').find((b) => b.text().includes('返回设置'))
    expect(btn).toBeTruthy()
  })

  it('渲染保存按钮（admin 可编辑）', () => {
    const wrapper = mountView()
    const btn = wrapper.findAll('.n-button').find((b) => b.text().includes('保存'))
    expect(btn).toBeTruthy()
  })

  it('点击返回设置按钮跳转路由', async () => {
    const wrapper = mountView()
    const btn = wrapper.findAll('.n-button').find((b) => b.text().includes('返回设置'))
    await btn!.trigger('click')
    expect(mockPush).toHaveBeenCalledWith({ name: 'settings' })
  })

  it('onMounted 调用 listSettings', async () => {
    mountView()
    await vi.dynamicImportSettled()
    expect(state.listFn).toHaveBeenCalled()
  })

  it('有分组设置时渲染卡片', async () => {
    state.settings = [
      { key: 'order_prefix', label: '订单前缀', value: 'PO', category: 'order', value_type: 'string', description: '订单编号前缀' },
      { key: 'enable_notify', label: '启用通知', value: 'true', category: 'notify', value_type: 'boolean', description: '是否启用通知' },
    ]
    state.listFn.mockResolvedValue({ data: state.settings })
    const wrapper = mountView()
    await vi.dynamicImportSettled()
    expect(wrapper.findAll('.n-card').length).toBeGreaterThanOrEqual(2)
  })

  it('listSettings 失败时不崩溃', async () => {
    state.listFn.mockRejectedValue(new Error('加载失败'))
    const wrapper = mountView()
    await vi.dynamicImportSettled()
    expect(wrapper.find('h2').text()).toContain('系统参数')
  })

  it('点击保存按钮调用 updateSettings', async () => {
    state.settings = [
      { key: 'order_prefix', label: '订单前缀', value: 'PO', category: 'order', value_type: 'string', description: '订单编号前缀' },
    ]
    state.listFn.mockResolvedValue({ data: state.settings })
    state.updateFn.mockResolvedValue({ data: state.settings })
    const wrapper = mountView()
    await vi.dynamicImportSettled()
    const saveBtn = wrapper.findAll('.n-button').find((b) => b.text().includes('保存'))
    await saveBtn!.trigger('click')
    await vi.dynamicImportSettled()
    expect(state.updateFn).toHaveBeenCalled()
  })

  it('副标题显示可编辑状态', () => {
    const wrapper = mountView()
    expect(wrapper.find('.subtitle').text()).toContain('可编辑')
  })
})
