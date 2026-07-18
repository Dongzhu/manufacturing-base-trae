<script setup lang="ts">
import { computed, h, onMounted, reactive, ref } from 'vue'
import { useRouter } from 'vue-router'
import {
  NButton,
  NCard,
  NDataTable,
  NDatePicker,
  NDescriptions,
  NDescriptionsItem,
  NDivider,
  NDrawer,
  NDrawerContent,
  NEmpty,
  NForm,
  NFormItem,
  NInput,
  NProgress,
  NSelect,
  NSpace,
  NTag,
  useMessage,
  type DataTableColumns,
  type DataTablePaginationProps,
  type SelectOption,
} from 'naive-ui'
import { request as http } from '@/api/request'

interface AuditLog {
  id: string
  user_id?: string
  action: string
  resource_type: string
  resource_id?: string
  before_data?: any
  after_data?: any
  ip?: string
  user_agent?: string
  method?: string
  path?: string
  http_status?: number
  result?: string
  project_id?: string
  request_id?: string
  created_at: string
}

interface AuditListResponse {
  items: AuditLog[]
  total: number
  page: number
  size: number
  has_more: boolean
}

interface AuditStats {
  resource_type: string
  count: number
}

const router = useRouter()
const message = useMessage()

const filter = reactive({
  resource_type: '',
  action: '',
  resource_id: '',
  project_id: '',
  keyword: '',
})
const filterStartMs = ref<number | null>(null)
const filterEndMs = ref<number | null>(null)
const list = ref<AuditLog[]>([])
const total = ref(0)
const loading = ref(false)
const page = ref(1)
const pageSize = ref(20)

const stats = ref<AuditStats[]>([])
const statsLoading = ref(false)
const statsVisible = ref(false)

const detailVisible = ref(false)
const current = ref<AuditLog | null>(null)
const detailTitle = computed(() => (current.value ? `审计日志详情 - ${current.value.id.slice(0, 8)}...` : '审计日志详情'))

const resourceTypeOptions: SelectOption[] = [
  { label: '项目', value: 'project' },
  { label: '批次', value: 'batch' },
  { label: '产品', value: 'product' },
  { label: '物料', value: 'material' },
  { label: '合同', value: 'contract' },
  { label: '采购订单', value: 'purchase_order' },
  { label: '销售订单', value: 'sales_order' },
  { label: '生产工单', value: 'production_order' },
  { label: 'BOM', value: 'bom' },
  { label: 'BOM 物料项', value: 'bom_item' },
  { label: '发票', value: 'invoice' },
  { label: '付款', value: 'payment' },
  { label: '发货', value: 'shipment' },
  { label: '库存', value: 'inventory' },
  { label: '质量检验', value: 'quality_inspection' },
  { label: '客户', value: 'customer' },
  { label: '供应商', value: 'supplier' },
  { label: '用户', value: 'user' },
  { label: '角色', value: 'role' },
  { label: '模板', value: 'template' },
  { label: '印章', value: 'signature' },
  { label: '模型资产', value: 'model_asset' },
  { label: '审计日志', value: 'audit_log' },
]

const actionOptions: SelectOption[] = [
  { label: '创建', value: 'create' },
  { label: '更新', value: 'update' },
  { label: '删除', value: 'delete' },
  { label: '导入', value: 'import' },
  { label: '导出', value: 'export' },
  { label: '提交', value: 'commit' },
  { label: '回滚', value: 'rollback' },
  { label: '恢复', value: 'restore' },
  { label: '清理', value: 'cleanup' },
]

const actionLabelMap: Record<string, string> = {
  create: '创建',
  update: '更新',
  delete: '删除',
  import: '导入',
  export: '导出',
  commit: '提交',
  rollback: '回滚',
  restore: '恢复',
  cleanup: '清理',
}

const columns = computed<DataTableColumns<AuditLog>>(() => [
  {
    title: '时间',
    key: 'created_at',
    width: 160,
    render: (row) => formatTime(row.created_at),
  },
  {
    title: '操作',
    key: 'action',
    width: 80,
    render: (row) =>
      h(
        NTag,
        { size: 'small', type: actionTagType(row.action), bordered: false },
        { default: () => actionLabelMap[row.action] || row.action },
      ),
  },
  {
    title: '资源类型',
    key: 'resource_type',
    width: 110,
    render: (row) =>
      h(NTag, { size: 'small', type: 'info', bordered: false }, { default: () => row.resource_type }),
  },
  {
    title: '资源ID',
    key: 'resource_id',
    width: 130,
    ellipsis: { tooltip: true },
    render: (row) => row.resource_id ? row.resource_id.slice(0, 8) + '...' : '-',
  },
  {
    title: 'HTTP',
    key: 'http_status',
    width: 80,
    render: (row) =>
      h(
        NTag,
        {
          size: 'small',
          type: row.http_status && row.http_status >= 400 ? 'error' : 'success',
          bordered: false,
        },
        { default: () => String(row.http_status ?? '-') },
      ),
  },
  {
    title: '方法',
    key: 'method',
    width: 70,
  },
  {
    title: '路径',
    key: 'path',
    minWidth: 200,
    ellipsis: { tooltip: true },
    render: (row) => row.path || '-',
  },
  {
    title: 'IP',
    key: 'ip',
    width: 130,
    ellipsis: { tooltip: true },
  },
  {
    title: '用户',
    key: 'user_id',
    width: 120,
    ellipsis: { tooltip: true },
    render: (row) => (row.user_id ? row.user_id.slice(0, 8) + '...' : '匿名'),
  },
  {
    title: '操作',
    key: 'op',
    width: 80,
    fixed: 'right',
    render: (row) =>
      h(
        NButton,
        { size: 'tiny', type: 'primary', ghost: true, onClick: () => onView(row) },
        { default: () => '详情' },
      ),
  },
])

const pagination = computed<DataTablePaginationProps>(() => ({
  page: page.value,
  pageSize: pageSize.value,
  itemCount: total.value,
  showSizePicker: true,
  pageSizes: [10, 20, 50, 100],
  prefix: ({ itemCount }) => `共 ${itemCount} 条`,
}))

function onTimeChange() {
  onSearch()
}

async function loadList(resetPage = false) {
  if (resetPage) {
    page.value = 1
  }
  loading.value = true
  try {
    const params: Record<string, any> = {
      page: page.value,
      page_size: pageSize.value,
    }
    if (filter.resource_type) params.resource_type = filter.resource_type
    if (filter.action) params.action = filter.action
    if (filter.resource_id) params.resource_id = filter.resource_id
    if (filter.project_id) params.project_id = filter.project_id
    if (filter.keyword) params.keyword = filter.keyword
    if (filterStartMs.value) {
      params.start_time = new Date(filterStartMs.value).toISOString()
    }
    if (filterEndMs.value) {
      params.end_time = new Date(filterEndMs.value).toISOString()
    }
    const res = (await http.get('/api/v1/audit-logs', { params })) as AuditListResponse
    list.value = res.items || []
    total.value = res.total || 0
  } catch (e: any) {
    message.error('加载审计日志失败: ' + (e?.message || e))
  } finally {
    loading.value = false
  }
}

async function loadStats() {
  statsLoading.value = true
  try {
    const params: Record<string, any> = {}
    if (filterStartMs.value) params.start_time = new Date(filterStartMs.value).toISOString()
    if (filterEndMs.value) params.end_time = new Date(filterEndMs.value).toISOString()
    const res = (await http.get('/api/v1/audit-logs/stats', { params })) as { items: AuditStats[]; total: number }
    stats.value = res.items || []
    statsVisible.value = true
  } catch (e: any) {
    message.error('加载统计失败: ' + (e?.message || e))
  } finally {
    statsLoading.value = false
  }
}

function onSearch() {
  loadList(true)
}

function onReset() {
  filter.resource_type = ''
  filter.action = ''
  filter.resource_id = ''
  filter.project_id = ''
  filter.keyword = ''
  filterStartMs.value = null
  filterEndMs.value = null
  onSearch()
}

function onPageChange(p: number) {
  page.value = p
  loadList()
}

function onPageSizeChange(s: number) {
  pageSize.value = s
  page.value = 1
  loadList()
}

function onView(row: AuditLog) {
  current.value = row
  detailVisible.value = true
}

function formatTime(iso?: string) {
  if (!iso) return '-'
  try {
    const d = new Date(iso)
    if (Number.isNaN(d.getTime())) return iso
    return d.toLocaleString('zh-CN', { hour12: false })
  } catch {
    return iso
  }
}

function formatJson(data: any) {
  if (!data) return '(无)'
  if (typeof data === 'string') {
    try {
      return JSON.stringify(JSON.parse(data), null, 2)
    } catch {
      return data
    }
  }
  return JSON.stringify(data, null, 2)
}

function actionTagType(action: string) {
  switch (action) {
    case 'create':
      return 'success'
    case 'update':
      return 'info'
    case 'delete':
      return 'error'
    case 'import':
      return 'warning'
    case 'export':
      return 'info'
    case 'commit':
      return 'success'
    case 'rollback':
      return 'warning'
    case 'restore':
      return 'success'
    case 'cleanup':
      return 'error'
    default:
      return 'default'
  }
}

function percentageOf(count: number) {
  if (!stats.value.length) return 0
  const max = Math.max(...stats.value.map((s) => s.count))
  if (max === 0) return 0
  return Math.round((count / max) * 100)
}

onMounted(() => {
  loadList(true)
})
</script>

<template>
  <div class="page audit-log-page">
    <header class="page-header page-header--top">
      <div>
        <NButton quaternary class="page-back" @click="router.push({ name: 'settings' })">← 返回设置</NButton>
        <h2>📋 审计日志</h2>
        <p class="subtitle">记录所有系统操作，支持按资源类型、操作类型、时间范围等条件筛选查询</p>
      </div>
      <NSpace class="page-actions">
        <NButton @click="loadList(true)" :loading="loading">🔄 刷新</NButton>
        <NButton type="primary" @click="loadStats" :loading="statsLoading">📊 统计</NButton>
      </NSpace>
    </header>

    <NCard class="glass-card" :bordered="false">
      <NForm inline :model="filter" label-placement="left" label-width="80" class="filter-form">
        <NFormItem label="资源类型">
          <NSelect
            v-model:value="filter.resource_type"
            :options="resourceTypeOptions"
            placeholder="全部"
            clearable
            style="width: 150px"
          />
        </NFormItem>
        <NFormItem label="操作">
          <NSelect
            v-model:value="filter.action"
            :options="actionOptions"
            placeholder="全部"
            clearable
            style="width: 120px"
          />
        </NFormItem>
        <NFormItem label="关键字">
          <NInput
            v-model:value="filter.keyword"
            placeholder="IP/路径/用户"
            clearable
            style="width: 180px"
          />
        </NFormItem>
        <NFormItem label="起始时间">
          <NDatePicker
            v-model:value="filterStartMs"
            type="datetime"
            clearable
            style="width: 180px"
            @update:value="onTimeChange"
          />
        </NFormItem>
        <NFormItem label="结束时间">
          <NDatePicker
            v-model:value="filterEndMs"
            type="datetime"
            clearable
            style="width: 180px"
            @update:value="onTimeChange"
          />
        </NFormItem>
        <NFormItem>
          <NSpace>
            <NButton type="primary" @click="onSearch">查询</NButton>
            <NButton @click="onReset">重置</NButton>
          </NSpace>
        </NFormItem>
      </NForm>
    </NCard>

    <div class="glass-card table-wrap table-wrap--auto" style="margin-top: 12px">
      <NDataTable
        :columns="columns"
        :data="list"
        :loading="loading"
        :pagination="pagination"
        :row-key="(row) => row.id"
        size="small"
        striped
        :bordered="false"
        @update:page="onPageChange"
        @update:page-size="onPageSizeChange"
      />
    </div>

    <NDrawer v-model:show="detailVisible" :width="640" placement="right">
      <NDrawerContent :title="detailTitle" closable>
        <div v-if="current" class="detail-pane">
          <NDescriptions :column="1" label-placement="left" bordered size="small">
            <NDescriptionsItem label="日志ID">{{ current.id }}</NDescriptionsItem>
            <NDescriptionsItem label="用户ID">{{ current.user_id || '匿名' }}</NDescriptionsItem>
            <NDescriptionsItem label="操作">
              <NTag :type="actionTagType(current.action)" size="small" :bordered="false">
                {{ actionLabelMap[current.action] || current.action }}
              </NTag>
            </NDescriptionsItem>
            <NDescriptionsItem label="资源类型">{{ current.resource_type }}</NDescriptionsItem>
            <NDescriptionsItem label="资源ID">{{ current.resource_id || '-' }}</NDescriptionsItem>
            <NDescriptionsItem label="项目ID">{{ current.project_id || '-' }}</NDescriptionsItem>
            <NDescriptionsItem label="请求ID">{{ current.request_id || '-' }}</NDescriptionsItem>
            <NDescriptionsItem label="请求方法">{{ current.method || '-' }}</NDescriptionsItem>
            <NDescriptionsItem label="请求路径">{{ current.path || '-' }}</NDescriptionsItem>
            <NDescriptionsItem label="HTTP状态">
              <NTag v-if="current.http_status" :type="current.http_status >= 400 ? 'error' : 'success'" size="small" :bordered="false">
                {{ current.http_status }}
              </NTag>
              <span v-else>-</span>
            </NDescriptionsItem>
            <NDescriptionsItem label="结果">{{ current.result || '-' }}</NDescriptionsItem>
            <NDescriptionsItem label="客户端IP">{{ current.ip || '-' }}</NDescriptionsItem>
            <NDescriptionsItem label="User-Agent">{{ current.user_agent || '-' }}</NDescriptionsItem>
            <NDescriptionsItem label="创建时间">{{ formatTime(current.created_at) }}</NDescriptionsItem>
          </NDescriptions>

          <NDivider title-placement="left">变更前数据</NDivider>
          <pre class="json-pane">{{ formatJson(current.before_data) }}</pre>

          <NDivider title-placement="left">变更后数据</NDivider>
          <pre class="json-pane">{{ formatJson(current.after_data) }}</pre>
        </div>
      </NDrawerContent>
    </NDrawer>

    <NDrawer v-model:show="statsVisible" :width="520" placement="right">
      <NDrawerContent title="审计日志统计（按资源类型）" closable>
        <div v-if="stats.length" class="stats-container">
          <div v-for="item in stats" :key="item.resource_type" class="stat-row">
            <div class="stat-name">{{ item.resource_type }}</div>
            <NProgress
              type="line"
              :percentage="percentageOf(item.count)"
              :show-indicator="false"
              :height="12"
            />
            <div class="stat-count">{{ item.count }}</div>
          </div>
        </div>
        <NEmpty v-else description="暂无数据" />
      </NDrawerContent>
    </NDrawer>
  </div>
</template>

<style scoped>
.audit-log-page {
  max-width: 1600px;
}

.filter-form {
  display: flex;
  flex-wrap: wrap;
  gap: 4px 12px;
  align-items: flex-end;
}

.detail-pane {
  padding: 0 4px;
}

.json-pane {
  background: var(--color-bg-soft, var(--color-bg-elevated));
  color: var(--text-primary);
  padding: 12px;
  border-radius: var(--radius-sm);
  font-size: 12px;
  white-space: pre-wrap;
  word-break: break-all;
  max-height: 400px;
  overflow: auto;
  font-family: 'Consolas', 'Monaco', 'Courier New', monospace;
  border: 1px solid var(--border-color-light);
}

.stats-container {
  display: flex;
  flex-direction: column;
  gap: 12px;
}

.stat-row {
  display: flex;
  align-items: center;
  gap: 12px;
  padding: 8px 0;
  border-bottom: 1px dashed var(--border-color);
}

.stat-name {
  width: 130px;
  font-weight: 500;
  font-size: 13px;
  color: var(--text-primary);
  flex-shrink: 0;
}

.stat-count {
  width: 60px;
  text-align: right;
  font-variant-numeric: tabular-nums;
  font-weight: 600;
  color: var(--color-primary);
  flex-shrink: 0;
}

@media (max-width: 768px) {
  .filter-form {
    flex-direction: column;
    align-items: stretch;
  }

  .filter-form :deep(.n-form-item) {
    margin-bottom: 8px;
  }

  .filter-form :deep(.n-select),
  .filter-form :deep(.n-input),
  .filter-form :deep(.n-date-picker) {
    width: 100% !important;
  }
}
</style>
