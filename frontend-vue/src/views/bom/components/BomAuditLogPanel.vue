<template>
  <div class="bom-audit-panel">
    <div class="bom-filter-bar">
      <n-select v-model:value="filter.entity_type" :options="entityTypeOptions" placeholder="实体类型" clearable />
      <n-select v-model:value="filter.action" :options="actionOptions" placeholder="操作类型" clearable />
      <n-input v-model:value="filter.changed_by" placeholder="操作人" clearable />
      <n-date-picker v-model:value="filter.dateRange" type="datetimerange" clearable />
      <n-button type="primary" size="small" @click="loadLogs">查询</n-button>
    </div>

    <n-spin :show="loading">
      <div class="table-scroll table-scroll--auto">
        <n-data-table
          v-if="logs.length > 0"
          :columns="columns"
          :data="logs"
          :pagination="pagination"
          :scroll-x="auditScrollX"
          :row-key="(row: any) => row.id"
          :row-props="getRowProps"
          size="small"
        />
      </div>
      <n-empty v-else-if="!loading" description="暂无审计日志" />
    </n-spin>

    <HoverInfoCard
      :visible="hoverCardVisible && !!hoveredLog"
      :style="hoverCardStyle"
      class="bom-audit-hover-info"
      @mouseenter="handleCardEnter"
      @mouseleave="handleCardLeave"
    >
      <template #header>
        <span class="hover-info-card__code">{{ hoveredLog?.entity_id }}</span>
        <NTag size="small" :bordered="false" :type="actionTagType(hoveredLog?.action)">
          {{ actionLabel(hoveredLog?.action) }}
        </NTag>
      </template>
      <div class="hover-info-card__grid" v-if="hoveredLog">
        <div>
          <dt>时间</dt>
          <dd>{{ formatTime(hoveredLog.changed_at) }}</dd>
        </div>
        <div>
          <dt>实体类型</dt>
          <dd>{{ hoveredLog.entity_type }}</dd>
        </div>
        <div>
          <dt>字段</dt>
          <dd>{{ hoveredLog.field_name || '-' }}</dd>
        </div>
        <div>
          <dt>操作人</dt>
          <dd>{{ hoveredLog.changed_by }}</dd>
        </div>
        <div class="hover-info-card__full">
          <dt>旧值</dt>
          <dd>{{ hoveredLog.old_value || '-' }}</dd>
        </div>
        <div class="hover-info-card__full">
          <dt>新值</dt>
          <dd>{{ hoveredLog.new_value || '-' }}</dd>
        </div>
      </div>
    </HoverInfoCard>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, h } from 'vue'
import { NDataTable, NSelect, NInput, NDatePicker, NButton, NSpin, NEmpty, NTag, useMessage, type DataTableColumns } from 'naive-ui'
import { bomScopeAPI } from '@/api/bom-scope'
import { useScrollX } from '@/composables/useScrollX'
import HoverInfoCard from '@/components/HoverInfoCard.vue'
import { useHoverInfo } from '@/composables/useHoverInfo'

const message = useMessage()
const loading = ref(false)
const logs = ref<any[]>([])

const {
  hoveredItem: hoveredLog,
  cardStyle: hoverCardStyle,
  isVisible: hoverCardVisible,
  getRowProps,
  handleCardEnter,
  handleCardLeave,
} = useHoverInfo<any>({ cardClass: 'bom-audit-hover-info' })

const filter = reactive({
  entity_type: null as string | null,
  action: null as string | null,
  changed_by: '',
  dateRange: null as [number, number] | null,
})

const entityTypeOptions = [
  { label: 'BOM', value: 'bom' },
  { label: 'BOM物料项', value: 'bom_item' },
]

const actionOptions = [
  { label: '创建', value: 'create' },
  { label: '更新', value: 'update' },
  { label: '删除', value: 'delete' },
  { label: '恢复', value: 'restore' },
]

const pagination = reactive({
  page: 1,
  pageSize: 20,
  itemCount: 0,
  showSizePicker: true,
  pageSizes: [10, 20, 50],
  onChange: (page: number) => {
    pagination.page = page
    loadLogs()
  },
  onUpdatePageSize: (pageSize: number) => {
    pagination.pageSize = pageSize
    loadLogs()
  },
})

const columns: DataTableColumns<any> = [
  { title: '时间', key: 'changed_at', width: 160, render: (row: any) => formatTime(row.changed_at) },
  { title: '实体类型', key: 'entity_type', width: 100, ellipsis: { tooltip: true } },
  { title: '实体ID', key: 'entity_id', width: 120, ellipsis: { tooltip: true } },
  { title: '操作', key: 'action', width: 80, render: (row: any) => h(NTag, { type: actionTagType(row.action), size: 'small' }, { default: () => actionLabel(row.action) }) },
  { title: '字段', key: 'field_name', width: 100, ellipsis: { tooltip: true } },
  { title: '旧值', key: 'old_value', width: 150, ellipsis: { tooltip: true } },
  { title: '新值', key: 'new_value', width: 150, ellipsis: { tooltip: true } },
  { title: '操作人', key: 'changed_by', width: 100, ellipsis: { tooltip: true } },
  {
    title: '操作', key: 'actions', width: 80, fixed: 'right', render: (row: any) =>
      h(NButton, { size: 'tiny', type: 'warning', onClick: () => handleRestore(row) }, { default: () => '恢复' })
  },
]

const auditScrollX = useScrollX(columns, { fixedRightPadding: 48, minWidth: 1100 })

const formatTime = (t: string) => {
  if (!t) return ''
  return new Date(t).toLocaleString('zh-CN')
}

const actionTagType = (action: string) => {
  switch (action) {
    case 'create': return 'success'
    case 'update': return 'info'
    case 'delete': return 'error'
    case 'restore': return 'warning'
    default: return 'default'
  }
}

const actionLabel = (action: string) => {
  const map: Record<string, string> = { create: '创建', update: '更新', delete: '删除', restore: '恢复' }
  return map[action] || action
}

const loadLogs = async () => {
  loading.value = true
  try {
    const params: any = {
      page: pagination.page,
      page_size: pagination.pageSize,
    }
    if (filter.entity_type) params.entity_type = filter.entity_type
    if (filter.action) params.action = filter.action
    if (filter.changed_by) params.changed_by = filter.changed_by
    if (filter.dateRange) {
      const [start, end] = filter.dateRange
      params.start_time = new Date(start).toISOString()
      params.end_time = new Date(end).toISOString()
    }
    const res = await bomScopeAPI.listAuditLogs(params) as any
    logs.value = res?.items || []
    pagination.itemCount = res?.total || 0
  } catch (err: any) {
    message.error('加载审计日志失败: ' + (err?.message || '未知错误'))
  } finally {
    loading.value = false
  }
}

const handleRestore = async (row: any) => {
  try {
    await bomScopeAPI.restoreFromAudit({
      entity_type: row.entity_type,
      entity_id: row.entity_id,
      target_timestamp: row.changed_at,
    })
    message.success('数据恢复成功')
    loadLogs()
  } catch (err: any) {
    message.error('恢复失败: ' + (err?.message || '未知错误'))
  }
}

loadLogs()
</script>