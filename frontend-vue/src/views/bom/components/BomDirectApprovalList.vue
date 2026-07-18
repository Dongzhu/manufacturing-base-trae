<script setup lang="ts">
import { ref, reactive, onMounted, h } from 'vue'
import {
  NCard, NDataTable, NSpace, NButton, NSelect, NTag, NEmpty,
  type DataTableColumns,
} from 'naive-ui'
import { bomGuardAPI } from '@/api/bom-guard'
import type { RiskLevel } from '@/types/bom-guard'

interface DirectApprovalItem {
  id: string
  session_id: string
  bom_id: string
  bom_scope: string
  action: string
  risk_level: RiskLevel
  status: string
  requester_id: string
  current_level: number
  required_levels: number
  created_at: string
}

const list = ref<DirectApprovalItem[]>([])
const loading = ref(false)
const filterMode = ref<'pending' | 'mine'>('pending')
const filterLevel = ref<number>(0)

const modeOptions = [
  { label: '待我审批', value: 'pending' },
  { label: '我发起的', value: 'mine' },
]

const levelOptions = [
  { label: '全部层级', value: 0 },
  { label: '第 1 级', value: 1 },
  { label: '第 2 级', value: 2 },
  { label: '第 3 级', value: 3 },
]

const riskTagType = (risk: RiskLevel) => {
  switch (risk) {
    case 'low': return 'success'
    case 'mid': return 'warning'
    case 'high': return 'error'
    default: return 'default'
  }
}

const statusTagType = (status: string) => {
  switch (status) {
    case 'approved': return 'success'
    case 'pending':
    case 'reviewing': return 'warning'
    case 'rejected':
    case 'canceled': return 'error'
    default: return 'default'
  }
}

const statusLabel = (status: string) => {
  const map: Record<string, string> = {
    pending: '待审批',
    reviewing: '审批中',
    approved: '已通过',
    rejected: '已驳回',
    canceled: '已取消',
  }
  return map[status] || status
}

const actionLabel = (action: string) => {
  const map: Record<string, string> = {
    create: '创建',
    update: '更新',
    delete: '删除',
    sync: '同步',
    rollback: '回滚',
    batch_update: '批量更新',
    batch_delete: '批量删除',
    decompose: '拆解',
  }
  return map[action] || action
}

const columns: DataTableColumns<DirectApprovalItem> = [
  {
    title: '操作',
    key: 'action',
    width: 100,
    render: (r) => h(NTag, { size: 'small', type: 'info', bordered: false }, () => actionLabel(r.action)),
  },
  { title: '作用域', key: 'bom_scope', width: 80 },
  {
    title: 'BOM ID',
    key: 'bom_id',
    width: 140,
    ellipsis: { tooltip: true },
    render: (r) => h('span', { style: 'font-family: monospace; font-size: 12px' }, r.bom_id.slice(0, 16) + '…'),
  },
  {
    title: '风险',
    key: 'risk_level',
    width: 70,
    render: (r) => h(NTag, { size: 'small', type: riskTagType(r.risk_level), bordered: false }, () => r.risk_level),
  },
  {
    title: '进度',
    key: 'progress',
    width: 90,
    render: (r) => `${r.current_level} / ${r.required_levels} 级`,
  },
  {
    title: '状态',
    key: 'status',
    width: 80,
    render: (r) => h(NTag, { size: 'small', type: statusTagType(r.status), bordered: false }, () => statusLabel(r.status)),
  },
  { title: '发起人', key: 'requester_id', width: 120, ellipsis: { tooltip: true } },
  {
    title: '发起时间',
    key: 'created_at',
    width: 160,
    render: (r) => new Date(r.created_at).toLocaleString('zh-CN'),
  },
]

const pagination = reactive({
  page: 1,
  pageSize: 20,
  itemCount: 0,
  showSizePicker: true,
  pageSizes: [10, 20, 50],
  onChange: (p: number) => {
    pagination.page = p
    loadList()
  },
  onUpdatePageSize: (ps: number) => {
    pagination.pageSize = ps
    pagination.page = 1
    loadList()
  },
})

async function loadList() {
  loading.value = true
  try {
    const res = await bomGuardAPI.listDirectApprovals({
      mode: filterMode.value,
      level: filterLevel.value > 0 ? filterLevel.value : undefined,
      page: pagination.page,
      size: pagination.pageSize,
    })
    list.value = res.items || []
    pagination.itemCount = res.total || 0
  } catch {
    list.value = []
    pagination.itemCount = 0
  } finally {
    loading.value = false
  }
}

onMounted(loadList)
</script>

<template>
  <NCard title="📋 直接审批列表" size="small" :bordered="true">
    <template #header-extra>
      <NSpace :size="8" align="center">
        <NSelect
          v-model:value="filterMode"
          :options="modeOptions"
          size="small"
          style="width: 130px"
          @update:value="() => { pagination.page = 1; loadList() }"
        />
        <NSelect
          v-model:value="filterLevel"
          :options="levelOptions"
          size="small"
          style="width: 120px"
          @update:value="() => { pagination.page = 1; loadList() }"
        />
        <NButton size="small" @click="loadList" :loading="loading">刷新</NButton>
      </NSpace>
    </template>
    <NDataTable
      :columns="columns"
      :data="list"
      :loading="loading"
      :bordered="false"
      size="small"
      :max-height="420"
      :row-key="(r: DirectApprovalItem) => r.id"
      :pagination="pagination"
      remote
    />
    <NEmpty v-if="!loading && list.length === 0" description="暂无审批请求" size="small" style="padding: 24px" />
  </NCard>
</template>
