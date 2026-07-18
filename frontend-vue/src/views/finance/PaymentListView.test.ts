import { describe, it, expect, vi, beforeEach } from 'vitest'
import { mountWithPlugins } from '@/test-utils'
import { flushPromises } from '@vue/test-utils'
import { NDataTable, NButton, NSpace } from 'naive-ui'
import { computed, ref } from 'vue'
import PaymentListView from './PaymentListView.vue'

const mockPush = vi.fn()
vi.mock('vue-router', () => ({
  useRouter: () => ({ push: mockPush }),
  useRoute: () => ({ query: {}, params: {} }),
}))

const { listFn } = vi.hoisted(() => ({
  listFn: vi.fn(async () => ({ data: { items: [], total: 0 } })),
}))

vi.mock('@/api/finance', () => ({
  listPayments: (...args: any[]) => listFn(...args),
}))

vi.mock('@/composables/useWorkScope', async () => {
  const { computed } = await vi.importActual('vue')
  return {
    useWorkScope: () => ({
      scopeParams: computed(() => ({})),
      isScoped: computed(() => false),
      label: computed(() => ''),
    }),
    useScopeReload: (cb: any, opts?: any) => {
      if (opts?.immediate) cb()
    },
  }
})

vi.mock('@/composables/useBreakpoints', () => ({
  useBreakpoints: () => ({
    isMobile: computed(() => false),
    isDesktop: computed(() => true),
  }),
}))

vi.mock('@/composables/useListTable', async () => {
  const { ref, computed } = await vi.importActual('vue')
  return {
    useListTable: () => ({
      loading: ref(false),
      data: ref([]),
      total: ref(0),
      page: ref(1),
      pageSize: ref(10),
      checkedRowKeys: ref([]),
      hasSelection: computed(() => false),
      selectedCount: computed(() => 0),
      load: vi.fn(async () => {}),
      handlePageChange: vi.fn(),
      handlePageSizeChange: vi.fn(),
      handleCheck: vi.fn(),
      getRowKey: (row: any) => row.id,
    }),
  }
})

vi.mock('@/components/EntityCapabilityTags.vue', () => ({
  default: { name: 'EntityCapabilityTags', template: '<div class="entity-capability-tags-stub" />' },
}))
vi.mock('@/components/ImportExportToolbar.vue', () => ({
  default: { name: 'ImportExportToolbar', props: ['entity', 'label', 'importable', 'exportParams'],
    template: '<div class="import-export-toolbar-stub" />' },
}))
vi.mock('@/components/LinkageSummaryChip.vue', () => ({
  default: { name: 'LinkageSummaryChip', props: ['correlationId'],
    template: '<div class="linkage-summary-chip-stub" />' },
}))
vi.mock('@/components/EmptyHint.vue', () => ({
  default: { name: 'EmptyHint', props: ['title', 'description'],
    template: '<div class="empty-hint-stub">{{ title }}</div>' },
}))
vi.mock('@/components/TableActions.vue', () => ({
  default: { name: 'TableActions', props: ['row', 'actions'],
    template: '<div class="table-actions-stub" />' },
}))

const stubs = {
  [NDataTable.name]: {
    props: ['columns', 'data', 'loading'],
    template: '<div class="n-data-table" />',
  },
  [NButton.name]: { template: '<button class="n-button" @click="$emit(\'click\')"><slot /></button>' },
  [NSpace.name]: { props: ['wrap'], template: '<div class="n-space"><slot /></div>' },
}

function mountView() {
  return mountWithPlugins(PaymentListView, {
    stubNaiveComponents: false,
    global: { stubs },
  })
}

describe('PaymentListView', () => {
  beforeEach(() => {
    mockPush.mockClear()
    listFn.mockClear()
  })

  it('渲染页面标题"收款记录"', () => {
    const wrapper = mountView()
    expect(wrapper.text()).toContain('收款记录')
  })

  it('渲染 page-header', () => {
    const wrapper = mountView()
    expect(wrapper.find('.page-header--top').exists()).toBe(true)
  })

  it('渲染 EntityCapabilityTags', () => {
    const wrapper = mountView()
    expect(wrapper.find('.entity-capability-tags-stub').exists()).toBe(true)
  })

  it('渲染 ImportExportToolbar', () => {
    const wrapper = mountView()
    expect(wrapper.find('.import-export-toolbar-stub').exists()).toBe(true)
  })

  it('渲染"发票列表"按钮', () => {
    const wrapper = mountView()
    const btns = wrapper.findAll('.n-button')
    expect(btns.some((b) => b.text().includes('发票列表'))).toBe(true)
  })

  it('点击"发票列表"按钮调用 router.push', async () => {
    const wrapper = mountView()
    const btn = wrapper.findAll('.n-button').find((b) => b.text().includes('发票列表'))!
    await btn.trigger('click')
    expect(mockPush).toHaveBeenCalled()
  })

  it('空数据时渲染 EmptyHint（暂无收款记录）', () => {
    const wrapper = mountView()
    expect(wrapper.find('.empty-hint-stub').exists()).toBe(true)
    expect(wrapper.find('.empty-hint-stub').text()).toContain('暂无收款记录')
  })

  it('挂载后渲染 EmptyHint（验证 useScopeReload immediate 触发后正常渲染）', async () => {
    const wrapper = mountView()
    await flushPromises()
    expect(wrapper.find('.empty-hint-stub').exists()).toBe(true)
    expect(wrapper.find('.page').exists()).toBe(true)
  })

  it('isScoped=false 时副标题为"发票收款流水与关联追溯"', () => {
    const wrapper = mountView()
    expect(wrapper.text()).toContain('发票收款流水与关联追溯')
  })

  it('渲染 page 容器与 table-wrap', () => {
    const wrapper = mountView()
    expect(wrapper.find('.page').exists()).toBe(true)
    expect(wrapper.find('.table-wrap').exists()).toBe(true)
  })
})
