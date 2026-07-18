import { describe, it, expect, vi, beforeEach } from 'vitest'
import { ref, computed } from 'vue'
import {
  NButton, NDataTable, NTag, NSpace, NSpin, NPopconfirm,
  NDescriptions, NDescriptionsItem,
} from 'naive-ui'
import { mountWithPlugins } from '@/test-utils'
import RolePermissionView from './RolePermissionView.vue'
import { createPinia, setActivePinia } from 'pinia'

const mockPush = vi.fn()
const mockBack = vi.fn()
const mockRoute = { params: { id: 'r-1' } }

vi.mock('vue-router', () => ({
  useRoute: () => mockRoute,
  useRouter: () => ({ push: mockPush, back: mockBack }),
}))

vi.mock('@/composables/useWorkScope', () => ({
  useWorkScope: () => ({
    scopeParams: ref({}),
    isScoped: computed(() => false),
    label: computed(() => '全局'),
  }),
}))

const NoAttrs = (template: string, props: string[] = []) => ({
  inheritAttrs: false,
  props,
  template,
})

function mountView() {
  return mountWithPlugins(RolePermissionView, {
    global: {
      stubs: {
        [NButton.name]: NoAttrs(
          '<button class="n-button" @click="$emit(\'click\')"><slot /></button>',
        ),
        [NDataTable.name]: NoAttrs(
          '<div class="n-data-table"><div v-for="(r,i) in data" :key="i" class="data-row">{{ r.name }}</div></div>',
          ['data', 'columns'],
        ),
        [NTag.name]: NoAttrs('<span class="n-tag"><slot /></span>'),
        [NSpace.name]: NoAttrs('<div class="n-space"><slot /></div>'),
        [NSpin.name]: NoAttrs('<div class="n-spin"><slot v-if="!show" /></div>', ['show']),
        [NPopconfirm.name]: NoAttrs(
          '<div class="n-popconfirm"><slot /><slot name="trigger" /></div>',
        ),
        [NDescriptions.name]: NoAttrs('<div class="n-descriptions"><slot /></div>'),
        [NDescriptionsItem.name]: NoAttrs(
          '<div class="n-descriptions-item"><label v-if="label">{{ label }}</label><slot /></div>',
          ['label'],
        ),
      },
    },
  })
}

describe('RolePermissionView', () => {
  beforeEach(() => {
    setActivePinia(createPinia())
    mockPush.mockClear()
    mockBack.mockClear()
    mockRoute.params = { id: 'r-1' }
  })

  it('渲染返回按钮', async () => {
    const wrapper = mountView()
    await vi.dynamicImportSettled()
    const btn = wrapper.findAll('.n-button').find((b) => b.text().includes('返回'))
    expect(btn).toBeTruthy()
  })

  it('点击返回按钮调用 router.back', async () => {
    const wrapper = mountView()
    await vi.dynamicImportSettled()
    const btn = wrapper.findAll('.n-button').find((b) => b.text().includes('返回'))
    await btn!.trigger('click')
    expect(mockBack).toHaveBeenCalled()
  })

  it('渲染编辑按钮', async () => {
    const wrapper = mountView()
    await vi.dynamicImportSettled()
    const btn = wrapper.findAll('.n-button').find((b) => b.text() === '编辑')
    expect(btn).toBeTruthy()
  })

  it('渲染角色信息描述区域', async () => {
    const wrapper = mountView()
    await vi.dynamicImportSettled()
    expect(wrapper.find('.n-descriptions').exists()).toBe(true)
  })

  it('渲染角色ID/名称/编码描述项', async () => {
    const wrapper = mountView()
    await vi.dynamicImportSettled()
    const labels = wrapper.findAll('.n-descriptions-item label').map((l) => l.text())
    expect(labels).toContain('角色ID')
    expect(labels).toContain('角色名称')
    expect(labels).toContain('角色编码')
  })

  it('渲染权限列表区域', async () => {
    const wrapper = mountView()
    await vi.dynamicImportSettled()
    expect(wrapper.findAll('.glass-card.section').length).toBeGreaterThanOrEqual(2)
  })

  it('无权限时渲染 placeholder', async () => {
    const wrapper = mountView()
    await vi.dynamicImportSettled()
    expect(wrapper.find('.placeholder-body').exists()).toBe(true)
  })

  it('渲染页面标题为角色名称', async () => {
    const wrapper = mountView()
    await vi.dynamicImportSettled()
    // load() 设置 role.name = '加载中...'
    expect(wrapper.find('h2').text()).toContain('加载中')
  })

  it('渲染系统角色标签', async () => {
    const wrapper = mountView()
    await vi.dynamicImportSettled()
    // 角色信息中渲染"系统角色"标签项
    const labels = wrapper.findAll('.n-descriptions-item label').map((l) => l.text())
    expect(labels).toContain('系统角色')
  })
})
