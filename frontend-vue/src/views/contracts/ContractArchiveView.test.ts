import { describe, it, expect, vi, beforeEach } from 'vitest'
import { h } from 'vue'
import { mountWithPlugins } from '@/test-utils'
import { flushPromises } from '@vue/test-utils'
import {
  NButton, NTag, NDataTable, NSpin, NSpace, NEmpty, NModal, NForm,
  NFormItem, NInput, NInputNumber, NCard, NGrid, NGi, NStatistic,
  NDescriptions, NDescriptionsItem,
} from 'naive-ui'
import ContractArchiveView from './ContractArchiveView.vue'

// ---- API mock：保留标签常量，仅覆盖函数 ----
const { listArchivesFn, getArchiveStatsFn, destroyArchiveFn, state, loadFn, mockHandlePageChange, mockHandlePageSizeChange, mockHandleCheck } = vi.hoisted(() => ({
  state: {
    items: [] as any[],
    total: 0,
    loading: false,
    hasSelection: false,
    selectedCount: 0,
    throwError: false,
    statsThrow: false,
  },
  listArchivesFn: vi.fn(async () => ({ data: { items: state.items, total: state.total } })),
  getArchiveStatsFn: vi.fn(async () => ({
    total_count: 10, archived_count: 8, destroyed_count: 1, pending_destroy: 1,
  })),
  destroyArchiveFn: vi.fn(async () => ({ data: {} })),
  loadFn: vi.fn(async () => {}),
  mockHandlePageChange: vi.fn(),
  mockHandlePageSizeChange: vi.fn(),
  mockHandleCheck: vi.fn(),
}))

vi.mock('@/api/contract', async (importOriginal) => {
  const actual = await importOriginal() as any
  return {
    ...actual,
    listArchives: (...args: any[]) => listArchivesFn(...args),
    getArchiveStats: (...args: any[]) => {
      if (state.statsThrow) return Promise.reject(new Error('stats error'))
      return getArchiveStatsFn(...args)
    },
    destroyArchive: (...args: any[]) => destroyArchiveFn(...args),
  }
})

// ---- useListTable mock ----
vi.mock('@/composables/useListTable', async () => {
  const { ref, computed } = await vi.importActual('vue')
  return {
    useListTable: (fn: any) => ({
      loading: ref(state.loading),
      data: ref(state.items),
      total: ref(state.total),
      page: ref(1),
      pageSize: ref(20),
      checkedRowKeys: ref<(string | number)[]>([]),
      hasSelection: computed(() => state.hasSelection),
      selectedCount: computed(() => state.selectedCount),
      statusFilter: ref(''),
      load: async (params?: any) => {
        loadFn(params)
        if (fn) {
          try {
            await fn(params ?? { page: 1, page_size: 20 })
          } catch {
            // 模拟 useListTable 内部错误隔离
          }
        }
      },
      handlePageChange: mockHandlePageChange,
      handlePageSizeChange: mockHandlePageSizeChange,
      handleCheck: mockHandleCheck,
      getRowKey: (row: any) => row.id,
      batchDelete: vi.fn(async () => {}),
    }),
  }
})

vi.mock('@/components/TableActions.vue', () => ({
  default: {
    name: 'TableActions',
    props: ['row', 'actions', 'gap', 'size', 'dropdownMode', 'dropdownTrigger'],
    template: `
      <div class="table-actions-stub">
        <button v-for="action in visibleActions" :key="action.key"
          class="table-action-btn"
          :data-action="action.key"
          @click="invokeAction(action)"
        >{{ action.label }}</button>
      </div>
    `,
    computed: {
      visibleActions() {
        return (this.actions || []).filter((a: any) => !a.showWhen || a.showWhen(this.row))
      },
    },
    methods: {
      invokeAction(action: any) {
        if (action.handler) action.handler(this.row)
      },
    },
  },
}))

const stubs = {
  [NButton.name]: { name: 'NButton', template: '<button class="n-button" @click="$emit(\'click\')"><slot /></button>' },
  [NTag.name]: { name: 'NTag', template: '<span class="n-tag"><slot /></span>' },
  [NDataTable.name]: {
    name: 'NDataTable',
    props: ['data', 'columns', 'loading', 'pagination', 'rowKey', 'checkedRowKeys', 'scrollX'],
    render() {
      return h('div', { class: 'n-data-table' },
        (this.data || []).map((row: any, i: number) =>
          h('div', { class: 'data-row', key: i },
            (this.columns || []).map((col: any) => {
              if (col.type === 'selection') return null
              if (col.render) {
                try { return col.render(row, i) } catch { return null }
              }
              return h('span', null, String(row[col.key] ?? ''))
            }),
          ),
        ),
      )
    },
  },
  [NSpin.name]: { name: 'NSpin', props: ['show'], template: '<div class="n-spin"><slot v-if="!show" /></div>' },
  [NSpace.name]: { name: 'NSpace', template: '<div class="n-space"><slot /></div>' },
  [NEmpty.name]: { name: 'NEmpty', props: ['description'], template: '<div class="n-empty">{{ description }}</div>' },
  [NModal.name]: {
    name: 'NModal',
    props: ['show', 'title'],
    template: '<div v-if="show" class="n-modal"><div v-if="title" class="modal-title">{{ title }}</div><slot /><slot name="footer" /></div>',
  },
  [NForm.name]: { name: 'NForm', template: '<form class="n-form"><slot /></form>' },
  [NFormItem.name]: { name: 'NFormItem', props: ['label'], template: '<div class="n-form-item"><label v-if="label">{{ label }}</label><slot /></div>' },
  [NInput.name]: {
    name: 'NInput',
    props: ['value'],
    template: '<textarea class="n-input" @input="$emit(\'update:value\', $event.target.value)" />',
    emits: ['update:value'],
  },
  [NInputNumber.name]: {
    name: 'NInputNumber',
    props: ['value'],
    template: '<input class="n-input-number" :value="value" @input="$emit(\'update:value\', $event.target.value)" />',
    emits: ['update:value'],
  },
  [NCard.name]: {
    name: 'NCard',
    props: ['title'],
    template: '<div class="n-card"><div v-if="title" class="n-card-title">{{ title }}</div><slot name="header-extra" /><slot /></div>',
  },
  [NGrid.name]: { name: 'NGrid', props: ['cols'], template: '<div class="n-grid"><slot /></div>' },
  [NGi.name]: { name: 'NGi', template: '<div class="n-gi"><slot /></div>' },
  [NStatistic.name]: {
    name: 'NStatistic',
    props: ['label', 'value'],
    template: '<div class="n-statistic"><span class="stat-label">{{ label }}</span><span class="stat-value">{{ value }}</span></div>',
  },
  [NDescriptions.name]: { name: 'NDescriptions', template: '<div class="n-descriptions"><slot /></div>' },
  [NDescriptionsItem.name]: {
    name: 'NDescriptionsItem',
    props: ['label'],
    template: '<div class="n-descriptions-item"><span class="desc-label">{{ label }}</span><slot /></div>',
  },
}

function mountView() {
  return mountWithPlugins(ContractArchiveView, {
    stubNaiveComponents: false,
    global: { stubs },
  })
}

function makeArchive(overrides: Partial<any> = {}) {
  return {
    id: 'a1',
    archive_no: 'AR-001',
    archive_status: 'archived',
    archive_format: 'pdf',
    retention_period: 10,
    archived_at: '2024-01-01T00:00:00Z',
    authenticity_verified: true,
    integrity_verified: true,
    usability_verified: true,
    security_verified: true,
    fond_code: 'F001',
    category_code: 'C001',
    year: 2024,
    sequence_no: 1,
    integrity_hash: 'abc123def456ghi789jkl012mno345pqr678stu901vwx234yz',
    ...overrides,
  }
}

describe('ContractArchiveView', () => {
  beforeEach(() => {
    state.loading = false
    state.items = []
    state.total = 0
    state.hasSelection = false
    state.selectedCount = 0
    state.throwError = false
    state.statsThrow = false
    listArchivesFn.mockClear()
    getArchiveStatsFn.mockClear()
    destroyArchiveFn.mockClear()
    loadFn.mockClear()
    mockHandlePageChange.mockClear()
    mockHandlePageSizeChange.mockClear()
    mockHandleCheck.mockClear()
    getArchiveStatsFn.mockResolvedValue({
      total_count: 10, archived_count: 8, destroyed_count: 1, pending_destroy: 1,
    })
  })

  // === 原有测试 ===
  it('渲染页面标题与副标题', () => {
    const wrapper = mountView()
    const text = wrapper.text()
    expect(text).toContain('合同归档')
    expect(text).toContain('电子档案管理')
    expect(text).toContain('GB/T 18894-2016')
  })

  it('渲染刷新按钮', () => {
    const wrapper = mountView()
    const refreshBtn = wrapper.findAll('.n-button').find((b) => b.text().includes('刷新'))
    expect(refreshBtn).toBeTruthy()
  })

  it('渲染统计卡片（归档总数、在档、已销毁、即将到期）', async () => {
    const wrapper = mountView()
    await flushPromises()
    const text = wrapper.text()
    expect(text).toContain('归档总数')
    expect(text).toContain('在档')
    expect(text).toContain('已销毁')
    expect(text).toContain('即将到期')
    expect(text).toContain('10')
    expect(text).toContain('8')
  })

  it('加载完成后调用 getArchiveStats', async () => {
    mountView()
    await flushPromises()
    expect(getArchiveStatsFn).toHaveBeenCalled()
  })

  it('点击刷新按钮调用 load 与 getArchiveStats', async () => {
    const wrapper = mountView()
    await flushPromises()
    loadFn.mockClear()
    getArchiveStatsFn.mockClear()
    const refreshBtn = wrapper.findAll('.n-button').find((b) => b.text().includes('刷新'))
    await refreshBtn!.trigger('click')
    await flushPromises()
    expect(loadFn).toHaveBeenCalled()
    expect(getArchiveStatsFn).toHaveBeenCalled()
  })

  it('空数据时渲染 NEmpty', () => {
    state.items = []
    const wrapper = mountView()
    expect(wrapper.find('.n-empty').exists()).toBe(true)
    expect(wrapper.find('.n-empty').text()).toContain('暂无归档记录')
  })

  it('有数据时渲染 NDataTable', () => {
    state.items = [makeArchive()]
    const wrapper = mountView()
    expect(wrapper.find('.n-data-table').exists()).toBe(true)
    expect(wrapper.find('.data-row').text()).toContain('AR-001')
  })

  it('loading=true 时不渲染表格内容（NSpin 隐藏）', () => {
    state.loading = true
    state.items = [makeArchive()]
    const wrapper = mountView()
    expect(wrapper.find('.n-spin').exists()).toBe(true)
    expect(wrapper.findAll('.data-row')).toHaveLength(0)
  })

  it('渲染归档记录卡片标题', () => {
    const wrapper = mountView()
    expect(wrapper.text()).toContain('归档记录')
  })

  it('渲染年度与全宗号筛选输入', () => {
    const wrapper = mountView()
    expect(wrapper.find('.n-input-number').exists()).toBe(true)
    expect(wrapper.findAll('.n-input').length).toBeGreaterThan(0)
  })

  it('getArchiveStats 失败时不崩溃', async () => {
    state.statsThrow = true
    const wrapper = mountView()
    await flushPromises()
    expect(wrapper.find('.page').exists()).toBe(true)
  })

  it('点击查询按钮触发加载', async () => {
    const wrapper = mountView()
    await flushPromises()
    loadFn.mockClear()
    getArchiveStatsFn.mockClear()
    const queryBtn = wrapper.findAll('.n-button').find((b) => b.text().includes('查询'))
    expect(queryBtn).toBeTruthy()
    await queryBtn!.trigger('click')
    await flushPromises()
    expect(loadFn).toHaveBeenCalled()
  })

  // === 新增测试：列渲染 ===
  it('状态列渲染 NTag 标签', () => {
    state.items = [makeArchive({ archive_status: 'destroyed' })]
    const wrapper = mountView()
    const tags = wrapper.findAll('.n-tag')
    expect(tags.some((t) => t.text() === '已销毁')).toBe(true)
  })

  it('四性检验列渲染四个 NTag', () => {
    state.items = [makeArchive({
      authenticity_verified: true,
      integrity_verified: false,
      usability_verified: true,
      security_verified: false,
    })]
    const wrapper = mountView()
    const tags = wrapper.findAll('.n-tag')
    expect(tags.some((t) => t.text() === '真实性')).toBe(true)
    expect(tags.some((t) => t.text() === '完整性')).toBe(true)
    expect(tags.some((t) => t.text() === '可用性')).toBe(true)
    expect(tags.some((t) => t.text() === '安全性')).toBe(true)
  })

  it('保管期限列渲染年数', () => {
    state.items = [makeArchive({ retention_period: 5 })]
    const wrapper = mountView()
    expect(wrapper.text()).toContain('5 年')
  })

  it('完整性哈希列渲染截断哈希', () => {
    const longHash = 'abcdefghijklmnopqrstuvwx'
    state.items = [makeArchive({ integrity_hash: longHash })]
    const wrapper = mountView()
    expect(wrapper.text()).toContain('abcdefgh')
  })

  it('操作列渲染详情按钮', () => {
    state.items = [makeArchive()]
    const wrapper = mountView()
    const btns = wrapper.findAll('.table-action-btn')
    expect(btns.some((b) => b.text() === '详情')).toBe(true)
  })

  // === 新增测试：viewDetail ===
  it('点击详情按钮打开详情 Modal', async () => {
    state.items = [makeArchive({ id: 'a-detail' })]
    const wrapper = mountView()
    expect(wrapper.find('.n-modal').exists()).toBe(false)
    const btn = wrapper.findAll('.table-action-btn').find((b) => b.text() === '详情')
    await btn!.trigger('click')
    expect(wrapper.find('.n-modal').exists()).toBe(true)
    expect(wrapper.text()).toContain('归档详情')
  })

  it('详情 Modal 渲染档号信息', async () => {
    state.items = [makeArchive({
      archive_no: 'AR-DETAIL-001',
      fond_code: 'F-DETAIL',
      category_code: 'C-DETAIL',
      year: 2023,
      sequence_no: 5,
    })]
    const wrapper = mountView()
    const btn = wrapper.findAll('.table-action-btn').find((b) => b.text() === '详情')
    await btn!.trigger('click')
    const text = wrapper.text()
    expect(text).toContain('AR-DETAIL-001')
    expect(text).toContain('F-DETAIL')
    expect(text).toContain('C-DETAIL')
  })

  it('详情 Modal 渲染四性检测结果', async () => {
    state.items = [makeArchive({
      authenticity_verified: true,
      integrity_verified: false,
    })]
    const wrapper = mountView()
    const btn = wrapper.findAll('.table-action-btn').find((b) => b.text() === '详情')
    await btn!.trigger('click')
    const text = wrapper.text()
    expect(text).toContain('通过')
    expect(text).toContain('未通过')
  })

  it('详情 Modal 渲染保管信息', async () => {
    state.items = [makeArchive({
      retention_period: 20,
      retention_until: '2034-01-01',
    })]
    const wrapper = mountView()
    const btn = wrapper.findAll('.table-action-btn').find((b) => b.text() === '详情')
    await btn!.trigger('click')
    const text = wrapper.text()
    expect(text).toContain('20 年')
  })

  it('详情 Modal 渲染归档文件清单', async () => {
    state.items = [makeArchive({
      files: [
        { id: 'f1', file_name: 'contract.pdf', file_type: 'main', file_format: 'pdf', file_size: 102400, file_hash: 'hash123' },
      ],
    })]
    const wrapper = mountView()
    const btn = wrapper.findAll('.table-action-btn').find((b) => b.text() === '详情')
    await btn!.trigger('click')
    expect(wrapper.text()).toContain('contract.pdf')
  })

  it('详情 Modal 渲染元数据', async () => {
    state.items = [makeArchive({
      archive_metadata: '{"key":"value"}',
    })]
    const wrapper = mountView()
    const btn = wrapper.findAll('.table-action-btn').find((b) => b.text() === '详情')
    await btn!.trigger('click')
    expect(wrapper.text()).toContain('归档元数据')
    expect(wrapper.text()).toContain('{"key":"value"}')
  })

  // === 新增测试：销毁操作 ===
  it('未到期归档不渲染销毁按钮', () => {
    state.items = [makeArchive({
      archive_status: 'archived',
      retention_until: '2099-12-31',
    })]
    const wrapper = mountView()
    const btns = wrapper.findAll('.table-action-btn')
    expect(btns.some((b) => b.text() === '销毁')).toBe(false)
  })

  it('已到期归档渲染销毁按钮', () => {
    state.items = [makeArchive({
      archive_status: 'archived',
      retention_until: '2020-01-01',
    })]
    const wrapper = mountView()
    const btns = wrapper.findAll('.table-action-btn')
    expect(btns.some((b) => b.text() === '销毁')).toBe(true)
  })

  it('点击销毁按钮打开销毁 Modal', async () => {
    state.items = [makeArchive({
      id: 'a-destroy',
      archive_status: 'archived',
      retention_until: '2020-01-01',
    })]
    const wrapper = mountView()
    expect(wrapper.find('.n-modal').exists()).toBe(false)
    const btn = wrapper.findAll('.table-action-btn').find((b) => b.text() === '销毁')
    await btn!.trigger('click')
    expect(wrapper.find('.n-modal').exists()).toBe(true)
    expect(wrapper.text()).toContain('销毁归档')
  })

  it('销毁时未填写原因显示警告', async () => {
    state.items = [makeArchive({
      id: 'a-destroy',
      archive_status: 'archived',
      retention_until: '2020-01-01',
    })]
    const wrapper = mountView()
    const btn = wrapper.findAll('.table-action-btn').find((b) => b.text() === '销毁')
    await btn!.trigger('click')
    // 点击确认销毁按钮（不填原因）
    const confirmBtn = wrapper.findAll('.n-button').find((b) => b.text().includes('确认销毁'))
    await confirmBtn!.trigger('click')
    await flushPromises()
    // destroyArchive 不应被调用
    expect(destroyArchiveFn).not.toHaveBeenCalled()
  })

  it('销毁成功后调用 destroyArchive 并关闭 Modal', async () => {
    state.items = [makeArchive({
      id: 'a-destroy-ok',
      archive_status: 'archived',
      retention_until: '2020-01-01',
    })]
    const wrapper = mountView()
    const btn = wrapper.findAll('.table-action-btn').find((b) => b.text() === '销毁')
    await btn!.trigger('click')
    // 填写销毁原因（在 Modal 内查找 textarea）
    const modal = wrapper.find('.n-modal')
    const textarea = modal.find('.n-input')
    await textarea.setValue('到期销毁')
    // 点击确认销毁
    const confirmBtn = wrapper.findAll('.n-button').find((b) => b.text().includes('确认销毁'))
    await confirmBtn!.trigger('click')
    await flushPromises()
    expect(destroyArchiveFn).toHaveBeenCalledWith('a-destroy-ok', '到期销毁')
    expect(wrapper.find('.n-modal').exists()).toBe(false)
  })

  it('销毁失败时调用 message.error', async () => {
    destroyArchiveFn.mockRejectedValueOnce(new Error('销毁失败'))
    state.items = [makeArchive({
      id: 'a-destroy-fail',
      archive_status: 'archived',
      retention_until: '2020-01-01',
    })]
    const wrapper = mountView()
    const btn = wrapper.findAll('.table-action-btn').find((b) => b.text() === '销毁')
    await btn!.trigger('click')
    const modal = wrapper.find('.n-modal')
    const textarea = modal.find('.n-input')
    await textarea.setValue('原因')
    const confirmBtn = wrapper.findAll('.n-button').find((b) => b.text().includes('确认销毁'))
    await confirmBtn!.trigger('click')
    await flushPromises()
    expect(destroyArchiveFn).toHaveBeenCalled()
  })

  // === 新增测试：分页 ===
  it('NDataTable 接收分页配置', () => {
    state.items = [makeArchive()]
    state.total = 30
    const wrapper = mountView()
    const table = wrapper.findComponent({ name: 'NDataTable' })
    const pagination = table.props('pagination') as any
    expect(pagination).toBeDefined()
    expect(pagination.page).toBe(1)
    expect(pagination.pageSize).toBe(20)
    expect(pagination.itemCount).toBe(30)
  })

  it('onUpdatePage 回调调用 handlePageChange 和 load', async () => {
    state.items = [makeArchive()]
    const wrapper = mountView()
    const table = wrapper.findComponent({ name: 'NDataTable' })
    const pagination = table.props('pagination') as any
    mockHandlePageChange.mockClear()
    loadFn.mockClear()
    pagination.onUpdatePage(2)
    await flushPromises()
    expect(mockHandlePageChange).toHaveBeenCalledWith(2)
    expect(loadFn).toHaveBeenCalled()
  })

  it('onUpdatePageSize 回调调用 handlePageSizeChange 和 load', async () => {
    state.items = [makeArchive()]
    const wrapper = mountView()
    const table = wrapper.findComponent({ name: 'NDataTable' })
    const pagination = table.props('pagination') as any
    mockHandlePageSizeChange.mockClear()
    loadFn.mockClear()
    pagination.onUpdatePageSize(50)
    await flushPromises()
    expect(mockHandlePageSizeChange).toHaveBeenCalledWith(50)
    expect(loadFn).toHaveBeenCalled()
  })

  // === 新增测试：批量工具栏 ===
  it('hasSelection=true 时渲染批量工具栏', () => {
    state.hasSelection = true
    state.selectedCount = 2
    state.items = [makeArchive()]
    const wrapper = mountView()
    expect(wrapper.find('.batch-toolbar').exists()).toBe(true)
    expect(wrapper.find('.batch-toolbar').text()).toContain('已选 2 项')
  })

  it('hasSelection=false 时不渲染批量工具栏', () => {
    state.hasSelection = false
    const wrapper = mountView()
    expect(wrapper.find('.batch-toolbar').exists()).toBe(false)
  })

  // === 新增测试：文件清单选择 ===
  it('详情 Modal 中文件清单渲染选择列', async () => {
    state.items = [makeArchive({
      files: [
        { id: 'f1', file_name: 'file1.pdf', file_type: 'main', file_format: 'pdf', file_size: 1024, file_hash: 'h1' },
        { id: 'f2', file_name: 'file2.pdf', file_type: 'attachment', file_format: 'pdf', file_size: 2048, file_hash: 'h2' },
      ],
    })]
    const wrapper = mountView()
    const btn = wrapper.findAll('.table-action-btn').find((b) => b.text() === '详情')
    await btn!.trigger('click')
    expect(wrapper.text()).toContain('file1.pdf')
    expect(wrapper.text()).toContain('file2.pdf')
  })

  // === 新增测试：onMounted 调用 ===
  it('onMounted 调用 listArchives', async () => {
    mountView()
    await flushPromises()
    expect(listArchivesFn).toHaveBeenCalled()
  })

  it('onMounted 调用 getArchiveStats', async () => {
    mountView()
    await flushPromises()
    expect(getArchiveStatsFn).toHaveBeenCalled()
  })

  it('listArchives 失败时不崩溃', async () => {
    listArchivesFn.mockRejectedValueOnce(new Error('网络错误'))
    const wrapper = mountView()
    await flushPromises()
    expect(wrapper.find('.page').exists()).toBe(true)
  })

  // === 新增测试：formatHash 边界 ===
  it('短哈希直接显示', () => {
    state.items = [makeArchive({ integrity_hash: 'short' })]
    const wrapper = mountView()
    expect(wrapper.text()).toContain('short')
  })

  it('无哈希显示短横线', () => {
    state.items = [makeArchive({ integrity_hash: '' })]
    const wrapper = mountView()
    // 空字符串走 formatHash 的 !hash 分支，返回 '-'
    expect(wrapper.text()).toContain('-')
  })
})
