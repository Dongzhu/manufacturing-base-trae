import { describe, it, expect, vi, beforeEach } from 'vitest'
import { ref, computed } from 'vue'
import {
  NButton, NDataTable, NTag, NSpace, NModal, NSelect,
} from 'naive-ui'
import { mountWithPlugins } from '@/test-utils'
import UserListView from './UserListView.vue'
import { createPinia, setActivePinia } from 'pinia'

const mockPush = vi.fn()
vi.mock('vue-router', () => ({
  useRouter: () => ({ push: mockPush }),
}))

const state = vi.hoisted(() => ({
  items: [] as any[],
  listFn: vi.fn(),
  listRolesFn: vi.fn(),
  updateRolesFn: vi.fn(),
}))

vi.mock('@/api/auth', async (importOriginal) => {
  const actual = await importOriginal() as any
  return {
    ...actual,
    listUsers: (...args: any[]) => state.listFn(...args),
  }
})

vi.mock('@/api/rbac', async (importOriginal) => {
  const actual = await importOriginal() as any
  return {
    ...actual,
    listRoles: (...args: any[]) => state.listRolesFn(...args),
    updateUserRoles: (...args: any[]) => state.updateRolesFn(...args),
  }
})

vi.mock('@/composables/useEntityPermission', () => ({
  useEntityPermission: () => ({
    permissions: ref(['system:admin']),
    canEditCapability: (cap: string) => ref(true),
    canView: (entity: string) => true,
    canEdit: (entity: string) => true,
  }),
}))

vi.mock('@/composables/useListTable', async () => {
  const { ref, computed } = await vi.importActual('vue')
  return {
    useListTable: (fn: any) => ({
      loading: ref(false),
      data: ref(state.items),
      total: ref(state.items.length),
      page: ref(1),
      pageSize: ref(20),
      checkedRowKeys: ref<(string | number)[]>([]),
      hasSelection: computed(() => false),
      selectedCount: computed(() => 0),
      load: vi.fn(async () => {
        if (fn) await fn()
      }),
      handlePageChange: vi.fn(),
      handlePageSizeChange: vi.fn(),
      handleCheck: vi.fn(),
      getRowKey: (row: any) => row.id,
      batchDelete: vi.fn(async () => {}),
    }),
  }
})

vi.mock('@/components/EmptyHint.vue', () => ({
  default: { name: 'EmptyHint', props: ['title', 'description'], template: '<div class="empty-hint-stub">{{ title }}</div>' },
}))
vi.mock('@/components/TableActions.vue', () => ({
  default: { name: 'TableActions', props: ['row', 'actions'], template: '<div class="table-actions-stub"></div>' },
}))

const NoAttrs = (template: string, props: string[] = []) => ({
  inheritAttrs: false,
  props,
  template,
})

function mountView() {
  return mountWithPlugins(UserListView, {
    global: {
      stubs: {
        [NButton.name]: NoAttrs(
          '<button class="n-button" @click="$emit(\'click\')"><slot /></button>',
        ),
        [NDataTable.name]: NoAttrs(
          '<div class="n-data-table"><div v-for="(r,i) in data" :key="i" class="data-row">{{ r.username }}</div></div>',
          ['data', 'columns'],
        ),
        [NTag.name]: NoAttrs('<span class="n-tag"><slot /></span>'),
        [NSpace.name]: NoAttrs('<div class="n-space"><slot /></div>'),
        [NModal.name]: NoAttrs(
          '<div v-if="show" class="n-modal"><div v-if="title" class="modal-title">{{ title }}</div><slot /></div>',
          ['show', 'title'],
        ),
        [NSelect.name]: NoAttrs(
          '<div class="n-select" :value="value" @update:value="$emit(\'update:value\', $event)"></div>',
          ['value', 'options', 'multiple'],
        ),
      },
    },
  })
}

describe('UserListView', () => {
  beforeEach(() => {
    setActivePinia(createPinia())
    mockPush.mockClear()
    state.items = []
    state.listFn.mockReset()
    state.listRolesFn.mockReset()
    state.updateRolesFn.mockReset()
    state.listFn.mockResolvedValue({ data: [] })
    state.listRolesFn.mockResolvedValue({ data: [] })
    state.updateRolesFn.mockResolvedValue({ data: { user: { id: 'u1' }, session_refresh_needed: false } })
  })

  it('渲染页面标题', () => {
    const wrapper = mountView()
    expect(wrapper.find('h2').text()).toContain('用户列表')
  })

  it('渲染副标题', () => {
    const wrapper = mountView()
    expect(wrapper.find('.subtitle').text()).toContain('管理员可分配角色')
  })

  it('渲染返回设置按钮', () => {
    const wrapper = mountView()
    const btn = wrapper.findAll('.n-button').find((b) => b.text().includes('返回设置'))
    expect(btn).toBeTruthy()
  })

  it('点击返回设置按钮跳转路由', async () => {
    const wrapper = mountView()
    const btn = wrapper.findAll('.n-button').find((b) => b.text().includes('返回设置'))
    await btn!.trigger('click')
    expect(mockPush).toHaveBeenCalledWith({ name: 'settings' })
  })

  it('渲染刷新按钮', () => {
    const wrapper = mountView()
    const btn = wrapper.findAll('.n-button').find((b) => b.text().includes('刷新'))
    expect(btn).toBeTruthy()
  })

  it('空数据时渲染 EmptyHint', () => {
    state.items = []
    const wrapper = mountView()
    expect(wrapper.find('.empty-hint-stub').exists()).toBe(true)
  })

  it('有数据时渲染 NDataTable 与数据行', () => {
    state.items = [
      { id: 'u1', username: 'admin', display_name: '管理员', email: 'admin@test.com', roles: ['admin'], is_active: true },
      { id: 'u2', username: 'user1', display_name: '用户一', email: 'user1@test.com', roles: ['viewer'], is_active: false },
    ]
    const wrapper = mountView()
    expect(wrapper.find('.n-data-table').exists()).toBe(true)
    const rows = wrapper.findAll('.data-row')
    expect(rows.length).toBe(2)
    expect(rows[0].text()).toContain('admin')
  })

  it('onMounted 调用 listUsers 和 listRoles', async () => {
    mountView()
    await vi.dynamicImportSettled()
    expect(state.listFn).toHaveBeenCalled()
    expect(state.listRolesFn).toHaveBeenCalled()
  })
})
