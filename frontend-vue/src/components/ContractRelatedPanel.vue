<script setup lang="ts">
import { ref, watch, computed, h } from 'vue'
import { useRouter } from 'vue-router'
import { NCard, NSpin, NButton, NTag, NEmpty, NSpace, NDataTable, type DataTableColumns } from 'naive-ui'
import {
  listContracts, contractAction, CONTRACT_TYPES, CONTRACT_STATUS, type Contract,
} from '@/api/contract'

const props = defineProps<{
  correlationId?: string
  projectId?: string
  batchId?: string
  referenceType?: string
  referenceId?: string
  stage?: string
  excludeId?: string
  compact?: boolean
  title?: string
}>()

const router = useRouter()
const loading = ref(false)
const items = ref<Contract[]>([])

const panelTitle = computed(() => props.title ?? '关联合同')

const displayItems = computed(() =>
  props.excludeId ? items.value.filter((c) => c.id !== props.excludeId) : items.value,
)

const columns: DataTableColumns<Contract> = [
  {
    title: '编号',
    key: 'contract_no',
    render: (r) =>
      h(NButton, { quaternary: true, type: 'primary', size: 'small', onClick: () => router.push({ name: 'contract-detail', params: { id: r.id } }) }, () => r.contract_no),
  },
  { title: '标题', key: 'title', ellipsis: { tooltip: true } },
  {
    title: '类型',
    key: 'contract_type',
    width: 90,
    render: (r) => CONTRACT_TYPES[r.contract_type] ?? r.contract_type,
  },
  {
    title: '状态',
    key: 'status',
    width: 80,
    render: (r) => {
      const s = CONTRACT_STATUS[r.status] ?? { label: r.status, type: 'default' as const }
      return h(NTag, { type: s.type, size: 'small' }, () => s.label)
    },
  },
  {
    title: '操作',
    key: 'actions',
    width: 140,
    render: (r) =>
      h(NSpace, { size: 4 }, () => [
        r.status === 'draft' ? h(NButton, { size: 'tiny', onClick: () => doAction(r.id, 'submit') }, () => '提交') : null,
        r.status === 'pending' ? h(NButton, { size: 'tiny', type: 'primary', onClick: () => doAction(r.id, 'sign') }, () => '签署') : null,
        h(NButton, { size: 'tiny', quaternary: true, onClick: () => router.push({ name: 'contracts', query: buildQuery() }) }, () => '全部'),
      ]),
  },
]

function buildQuery() {
  const q: Record<string, string> = {}
  if (props.referenceType && props.referenceId) {
    q.reference_type = props.referenceType
    q.reference_id = props.referenceId
  } else if (props.correlationId) {
    q.correlation_id = props.correlationId
  } else if (props.projectId) {
    q.project_id = props.projectId
  } else if (props.batchId) {
    q.batch_id = props.batchId
  }
  if (props.stage) q.stage = props.stage
  return q
}

async function load() {
  const params = buildQuery()
  if (Object.keys(params).length === 0) {
    items.value = []
    return
  }
  loading.value = true
  try {
    const res = await listContracts({ page: 1, page_size: 20, ...params })
    items.value = res.items
  } catch {
    items.value = []
  } finally {
    loading.value = false
  }
}

async function doAction(id: string, action: 'submit' | 'sign') {
  try {
    await contractAction(id, action)
    await load()
  } catch {
    /* ignore in panel */
  }
}

function openHub() {
  void router.push({ name: 'contracts', query: buildQuery() })
}

watch(() => [props.correlationId, props.projectId, props.batchId, props.referenceType, props.referenceId, props.stage], load, { immediate: true })
</script>

<template>
  <NCard v-if="correlationId || projectId || batchId || (referenceType && referenceId)" :bordered="false" class="contract-panel">
    <template #header>
      <NSpace align="center" justify="space-between" style="width: 100%">
        <span>{{ panelTitle }} <NTag v-if="displayItems.length" size="small" round>{{ displayItems.length }}</NTag></span>
        <NButton size="small" quaternary @click="openHub">合同中心</NButton>
      </NSpace>
    </template>
    <NSpin :show="loading">
      <NDataTable v-if="displayItems.length" :columns="columns" :data="displayItems" :size="compact ? 'small' : 'medium'" />
      <NEmpty v-else description="暂无关联合同，业务流转后将自动生成" size="small">
        <template #extra>
          <NButton size="small" @click="openHub">前往合同管理</NButton>
        </template>
      </NEmpty>
    </NSpin>
  </NCard>
</template>

<style scoped>
.contract-panel :deep(.n-card-header) { padding-bottom: 8px; }
</style>
