import { describe, it, expect, vi, beforeEach } from 'vitest'
import { mountWithPlugins } from '@/test-utils'
import { flushPromises } from '@vue/test-utils'
import {
  NButton, NCard, NDataTable, NGrid, NGi, NList, NListItem, NProgress, NSpace, NStatistic, NTag,
} from 'naive-ui'
import FieldDeliveryDashboardView from './FieldDeliveryDashboardView.vue'

const mockPush = vi.fn()

vi.mock('vue-router', () => ({
  useRouter: () => ({ push: mockPush, back: vi.fn() }),
}))

const { getFieldDashboardStatsFn, scopeState } = vi.hoisted(() => ({
  getFieldDashboardStatsFn: vi.fn(async () => ({ data: null as any })),
  scopeState: { scopeParams: {} },
}))

vi.mock('@/api/finance', () => ({
  getFieldDashboardStats: (...args: any[]) => getFieldDashboardStatsFn(...args),
}))

vi.mock('@/composables/useWorkScope', async () => {
  const { computed } = await vi.importActual('vue')
  return {
    useWorkScope: () => ({
      ctx: { correlation_id: '', project_id: '', batch_id: '' },
      scopeParams: computed(() => scopeState.scopeParams),
      isScoped: computed(() => false),
      label: computed(() => ''),
    }),
    useScopeReload: (cb: any, opts?: any) => {
      if (opts?.immediate) cb()
    },
  }
})

vi.mock('@/components/PageHeader.vue', () => ({
  default: {
    name: 'PageHeader',
    props: ['title', 'subtitle'],
    template: '<div class="page-header-stub"><h2>{{ title }}</h2><p>{{ subtitle }}</p><slot name="actions" /></div>',
  },
}))

const stubs = {
  [NButton.name]: { template: '<button class="n-button" @click="$emit(\'click\')"><slot /></button>' },
  [NCard.name]: { props: ['title', 'hoverable', 'bordered'], template: '<div class="n-card"><h3 v-if="title">{{ title }}</h3><slot /></div>' },
  [NDataTable.name]: {
    props: ['columns', 'data', 'loading'],
    template: '<div class="n-data-table"><div v-for="(row, i) in data" :key="i" class="data-row">{{ row.title }}</div></div>',
  },
  [NGrid.name]: { props: ['cols'], template: '<div class="n-grid"><slot /></div>' },
  [NGi.name]: { props: ['span'], template: '<div class="n-gi"><slot /></div>' },
  [NList.name]: { props: ['hoverable'], template: '<div class="n-list"><slot /></div>' },
  [NListItem.name]: { template: '<div class="n-list-item"><slot /></div>' },
  [NProgress.name]: { props: ['percentage', 'color'], template: '<div class="n-progress" :data-percentage="percentage" />' },
  [NSpace.name]: { props: ['vertical', 'align'], template: '<div class="n-space"><slot /></div>' },
  [NStatistic.name]: { props: ['value'], template: '<div class="n-statistic">{{ value }}</div>' },
  [NTag.name]: { props: ['type', 'size', 'round'], template: '<span class="n-tag"><slot /></span>' },
}

function mountView() {
  return mountWithPlugins(FieldDeliveryDashboardView, {
    stubNaiveComponents: false,
    global: { stubs },
  })
}

describe('FieldDeliveryDashboardView', () => {
  beforeEach(() => {
    mockPush.mockClear()
    getFieldDashboardStatsFn.mockClear()
    scopeState.scopeParams = {}
    // 默认返回空数据，触发 mock 兜底逻辑
    getFieldDashboardStatsFn.mockResolvedValue({ data: null })
  })

  it('渲染页面标题', async () => {
    const wrapper = mountView()
    await flushPromises()
    expect(wrapper.find('.page-header-stub').exists()).toBe(true)
    expect(wrapper.text()).toContain('现场交付工作台')
  })

  it('渲染副标题', async () => {
    const wrapper = mountView()
    await flushPromises()
    expect(wrapper.text()).toContain('安装调试、验收交付与资产确认')
  })

  it('渲染刷新数据按钮', async () => {
    const wrapper = mountView()
    await flushPromises()
    const btn = wrapper.findAll('.n-button').find((b) => b.text().includes('刷新数据'))
    expect(btn).toBeTruthy()
  })

  it('API 返回数据时渲染统计卡片', async () => {
    getFieldDashboardStatsFn.mockResolvedValue({
      data: {
        installation_count: 12,
        acceptance_count: 8,
        delivery_count: 15,
        asset_count: 43,
        stage_progress: [],
        recent_deliveries: [],
        todo_tasks: [],
      },
    })
    const wrapper = mountView()
    await flushPromises()
    const stats = wrapper.findAll('.n-statistic')
    expect(stats.length).toBeGreaterThanOrEqual(4)
    expect(stats[0].text()).toContain('12')
    expect(stats[1].text()).toContain('8')
    expect(stats[2].text()).toContain('15')
    expect(stats[3].text()).toContain('43')
  })

  it('API 失败时使用 mock 兜底数据', async () => {
    getFieldDashboardStatsFn.mockRejectedValueOnce(new Error('network error'))
    const wrapper = mountView()
    await flushPromises()
    // mock 兜底数据 installation_count=12
    const stats = wrapper.findAll('.n-statistic')
    expect(stats.length).toBeGreaterThanOrEqual(4)
    expect(stats[0].text()).toContain('12')
  })

  it('渲染统计标签文字（安装任务数等）', async () => {
    const wrapper = mountView()
    await flushPromises()
    const text = wrapper.text()
    expect(text).toContain('安装任务数')
    expect(text).toContain('验收单数')
    expect(text).toContain('交付单数')
    expect(text).toContain('资产登记数')
  })

  it('渲染阶段进度区块', async () => {
    const wrapper = mountView()
    await flushPromises()
    expect(wrapper.text()).toContain('阶段进度')
  })

  it('渲染待办任务区块', async () => {
    const wrapper = mountView()
    await flushPromises()
    expect(wrapper.text()).toContain('待办任务')
  })

  it('渲染最近交付记录表格', async () => {
    const wrapper = mountView()
    await flushPromises()
    expect(wrapper.text()).toContain('最近交付记录')
    expect(wrapper.find('.n-data-table').exists()).toBe(true)
  })

  it('渲染快捷操作区块', async () => {
    const wrapper = mountView()
    await flushPromises()
    expect(wrapper.text()).toContain('快捷操作')
  })

  it('点击快捷操作卡片调用 router.push', async () => {
    const wrapper = mountView()
    await flushPromises()
    const actionCards = wrapper.findAll('.action-card')
    expect(actionCards.length).toBe(4)
    await actionCards[0].trigger('click')
    expect(mockPush).toHaveBeenCalledWith('/field/installations/create')
  })
})
