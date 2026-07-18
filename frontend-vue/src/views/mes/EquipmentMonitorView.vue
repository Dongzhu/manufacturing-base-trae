<template>
  <div class="mes-equipment">
    <n-grid :cols="24" :x-gap="16" :y-gap="16">
      <n-gi :span="24">
        <n-card :bordered="false" title="设备状态总览">
          <n-grid :cols="24" :x-gap="12">
            <n-gi :span="6" v-for="s in statusSummary" :key="s.status">
              <div class="status-card" :class="s.status">
                <div class="status-icon">{{ s.icon }}</div>
                <div class="status-info">
                  <div class="status-label">{{ s.label }}</div>
                  <div class="status-count">{{ s.count }}</div>
                </div>
              </div>
            </n-gi>
          </n-grid>
        </n-card>
      </n-gi>

      <n-gi :span="24">
        <n-card :bordered="false">
          <template #header>
            <n-space align="center" justify="space-between">
              <span>设备状态列表</span>
              <n-button size="small" @click="loadData">
                <template #icon><span>🔄</span></template>
                刷新
              </n-button>
            </n-space>
          </template>

          <n-space style="margin-bottom: 12px" wrap>
            <n-select v-model:value="filterStatus" :options="statusFilterOptions" placeholder="按状态筛选" clearable style="width: 140px" @update:value="loadRecords" />
            <n-input v-model:value="filterWorkstation" placeholder="工位" clearable style="width: 120px" @keyup.enter="loadRecords" />
          </n-space>

          <n-data-table
            :columns="columns"
            :data="filteredRecords"
            :loading="loading"
            :pagination="pagination"
            size="small"
            @update:page="handlePageChange"
            @update:page-size="handlePageSizeChange"
          />
        </n-card>
      </n-gi>
    </n-grid>
  </div>
</template>

<script setup lang="ts">
import { computed, h, onMounted, ref } from 'vue'
import {
  NCard, NGrid, NGi, NSpace, NSelect, NInput, NButton, NDataTable, NTag, useMessage, type DataTableColumns,
} from 'naive-ui'
import { mesApi, EQUIPMENT_STATUS_LABELS, type EquipmentRecord } from '@/api/wmsmes'

const message = useMessage()
const loading = ref(false)
const records = ref<EquipmentRecord[]>([])
const total = ref(0)
const page = ref(1)
const pageSize = ref(20)
const filterStatus = ref<string | undefined>(undefined)
const filterWorkstation = ref('')

const statusFilterOptions = Object.entries(EQUIPMENT_STATUS_LABELS).map(([v, { label }]) => ({ label, value: v }))

const filteredRecords = computed(() => {
  let list = records.value
  if (filterStatus.value) {
    list = list.filter(r => r.status === filterStatus.value)
  }
  if (filterWorkstation.value) {
    const kw = filterWorkstation.value.toLowerCase()
    list = list.filter(r => r.workstation?.toLowerCase().includes(kw))
  }
  return list
})

const statusSummary = computed(() => {
  const counts: Record<string, number> = {}
  for (const r of records.value) {
    counts[r.status] = (counts[r.status] || 0) + 1
  }
  const meta: Record<string, { label: string; icon: string }> = {
    idle: { label: '空闲', icon: '⏸️' },
    running: { label: '运行中', icon: '▶️' },
    waiting: { label: '等待中', icon: '⏳' },
    alarm: { label: '报警', icon: '🚨' },
    maintenance: { label: '维护中', icon: '🔧' },
    setup: { label: '换型中', icon: '⚙️' },
  }
  return Object.keys(meta).map(status => ({
    status,
    label: meta[status].label,
    icon: meta[status].icon,
    count: counts[status] || 0,
  }))
})

const pagination = computed(() => ({
  page: page.value,
  pageSize: pageSize.value,
  itemCount: total.value,
  showSizePicker: true,
  pageSizes: [10, 20, 50],
}))

const columns: DataTableColumns<EquipmentRecord> = [
  { title: '设备ID', key: 'equipment_id', width: 140 },
  { title: '设备名称', key: 'equipment_name', width: 140 },
  { title: '设备类型', key: 'equipment_type', width: 100 },
  { title: '工位', key: 'workstation', width: 100 },
  {
    title: '状态', key: 'status', width: 90,
    render: (row) => h(NTag, { type: EQUIPMENT_STATUS_LABELS[row.status]?.type ?? 'default', size: 'small' },
      { default: () => EQUIPMENT_STATUS_LABELS[row.status]?.label ?? row.status }),
  },
  { title: '报警码', key: 'alarm_code', width: 100, render: (row) => row.alarm_code || '-' },
  { title: '报警信息', key: 'alarm_message', width: 200, ellipsis: true, render: (row) => row.alarm_message || '-' },
  { title: '运行时长(秒)', key: 'running_duration_seconds', width: 110 },
  { title: '采集时间', key: 'collected_at', width: 170 },
]

async function loadRecords() {
  loading.value = true
  try {
    const res = await mesApi.listEquipmentRecords({
      page: page.value,
      page_size: pageSize.value,
      status: filterStatus.value,
      workstation: filterWorkstation.value || undefined,
    })
    records.value = res.items
    total.value = res.total
  } catch (e) {
    message.error('加载设备数据失败')
    console.error(e)
  } finally {
    loading.value = false
  }
}

async function loadData() {
  page.value = 1
  await loadRecords()
}

function handlePageChange(p: number) { page.value = p; loadRecords() }
function handlePageSizeChange(ps: number) { pageSize.value = ps; page.value = 1; loadRecords() }

onMounted(() => loadData())
</script>

<style scoped>
.mes-equipment { padding: 16px; }

.status-card {
  display: flex;
  align-items: center;
  gap: 12px;
  padding: 16px;
  border-radius: 8px;
  border: 1px solid var(--n-border-color);
  transition: all 0.2s;
}

.status-card.running {
  border-color: rgba(24, 160, 88, 0.4);
  background: rgba(24, 160, 88, 0.05);
}

.status-card.alarm {
  border-color: rgba(208, 48, 80, 0.4);
  background: rgba(208, 48, 80, 0.05);
}

.status-card.maintenance {
  border-color: rgba(240, 160, 32, 0.4);
  background: rgba(240, 160, 32, 0.05);
}

.status-icon {
  font-size: 32px;
}

.status-label {
  font-size: 13px;
  color: var(--n-text-color-3);
}

.status-count {
  font-size: 28px;
  font-weight: 700;
}
</style>
