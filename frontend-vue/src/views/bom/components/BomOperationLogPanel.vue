<script setup lang="ts">
import { ref, onMounted, h } from 'vue'
import {
  NCard, NDataTable, NSpace, NButton, NSelect, NInput, NTag, type DataTableColumns,
} from 'naive-ui'
import { bomGuardAPI } from '@/api/bom-guard'
import type { BOMGuardOperationLog } from '@/types/bom-guard'
import HoverInfoCard from '@/components/HoverInfoCard.vue'
import { useHoverInfo } from '@/composables/useHoverInfo'
import { useScrollX } from '@/composables/useScrollX'

const props = defineProps<{ bomId?: string }>()

const {
  hoveredItem: hoveredLog,
  cardStyle: hoverCardStyle,
  isVisible: hoverCardVisible,
  getRowProps,
  handleCardEnter,
  handleCardLeave,
} = useHoverInfo<BOMGuardOperationLog>({ cardClass: 'bom-operation-hover-info' })

const logs = ref<BOMGuardOperationLog[]>([])
const loading = ref(false)
const filterAction = ref<string | null>(null)
const filterActor = ref<string>('')

const actionOptions = [
  { label: '读取', value: 'read' },
  { label: '沙箱编辑', value: 'sandbox_edit' },
  { label: '校验', value: 'validate' },
  { label: '备份', value: 'backup' },
  { label: '权限检查', value: 'perm_check' },
  { label: '审核请求', value: 'approval_request' },
  { label: '审核批准', value: 'approval_approve' },
  { label: '审核驳回', value: 'approval_reject' },
  { label: '推 staging', value: 'staging' },
  { label: 'staging 验证', value: 'staging_verify' },
  { label: '提交', value: 'commit' },
  { label: '回滚', value: 'rollback' },
  { label: '恢复', value: 'restore' },
  { label: '会话开启', value: 'session_open' },
]

const columns: DataTableColumns<BOMGuardOperationLog> = [
  { title: '时间', key: 'created_at', width: 170, render: (r) => new Date(r.created_at).toLocaleString('zh-CN') },
  { title: '操作人', key: 'actor_id', width: 130 },
  {
    title: '操作',
    key: 'action',
    width: 120,
    render: (r) => h(NTag, { size: 'small', type: 'info' }, () => r.action),
  },
  {
    title: '实体',
    key: 'entity_type',
    width: 120,
    render: (r) => `${r.entity_type}${r.entity_id ? ' / ' + r.entity_id.slice(0, 8) : ''}`,
  },
  { title: 'BOM 范围', key: 'bom_scope', width: 90 },
  {
    title: '结果',
    key: 'result',
    width: 80,
    render: (r) => {
      const type = r.result === 'success' ? 'success' : r.result === 'fail' ? 'error' : 'warning'
      return h(NTag, { size: 'small', type }, () => r.result)
    },
  },
  {
    title: 'IP',
    key: 'ip',
    width: 110,
    render: (r) => r.ip || '-',
  },
  {
    title: '错误',
    key: 'error_msg',
    render: (r) => r.error_msg || '-',
  },
]

const operationScrollX = useScrollX(columns, { minWidth: 1000 })

async function loadLogs() {
  loading.value = true
  try {
    const res = await bomGuardAPI.listLogs({
      bom_id: props.bomId,
      actor_id: filterActor.value || undefined,
      action: filterAction.value || undefined,
      size: 100,
    })
    logs.value = res?.items || []
  } finally {
    loading.value = false
  }
}

onMounted(loadLogs)
</script>

<template>
  <NCard title="📜 BOM 操作日志" size="small" :bordered="true">
    <template #header-extra>
      <NSpace :size="8">
        <NSelect
          v-model:value="filterAction"
          :options="actionOptions"
          placeholder="按操作过滤"
          clearable
          size="small"
          style="width: 160px"
        />
        <NInput v-model:value="filterActor" placeholder="按操作人过滤" size="small" style="width: 160px" clearable />
        <NButton size="small" @click="loadLogs" :loading="loading">查询</NButton>
      </NSpace>
    </template>
    <NDataTable
      :columns="columns"
      :data="logs"
      :loading="loading"
      :bordered="false"
      size="small"
      :max-height="420"
      :row-key="(r) => r.id"
      :row-props="getRowProps"
      :scroll-x="operationScrollX"
    />
  </NCard>

  <HoverInfoCard
    :visible="hoverCardVisible && !!hoveredLog"
    :style="hoverCardStyle"
    class="bom-operation-hover-info"
    @mouseenter="handleCardEnter"
    @mouseleave="handleCardLeave"
  >
    <template #header>
      <span class="hover-info-card__code">{{ hoveredLog?.id }}</span>
      <NTag size="small" :bordered="false" :type="hoveredLog?.result === 'success' ? 'success' : hoveredLog?.result === 'fail' ? 'error' : 'warning'">
        {{ hoveredLog?.result }}
      </NTag>
    </template>
    <div class="hover-info-card__grid" v-if="hoveredLog">
      <div>
        <dt>时间</dt>
        <dd>{{ new Date(hoveredLog.created_at).toLocaleString('zh-CN') }}</dd>
      </div>
      <div>
        <dt>操作人</dt>
        <dd>{{ hoveredLog.actor_id }}</dd>
      </div>
      <div>
        <dt>操作类型</dt>
        <dd>{{ hoveredLog.action }}</dd>
      </div>
      <div>
        <dt>BOM 范围</dt>
        <dd>{{ hoveredLog.bom_scope || '-' }}</dd>
      </div>
      <div>
        <dt>实体类型</dt>
        <dd>{{ hoveredLog.entity_type }}</dd>
      </div>
      <div v-if="hoveredLog.entity_id">
        <dt>实体 ID</dt>
        <dd class="hover-info-card__code">{{ hoveredLog.entity_id }}</dd>
      </div>
      <div>
        <dt>IP 地址</dt>
        <dd>{{ hoveredLog.ip || '-' }}</dd>
      </div>
      <div v-if="hoveredLog.error_msg" class="hover-info-card__full">
        <dt>错误信息</dt>
        <dd>{{ hoveredLog.error_msg }}</dd>
      </div>
    </div>
  </HoverInfoCard>
</template>
