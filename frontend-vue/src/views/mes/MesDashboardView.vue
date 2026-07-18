<template>
  <div class="mes-dashboard">
    <n-grid :cols="24" :x-gap="16" :y-gap="16" responsive="screen" item-responsive>
      <n-gi :span="24" :ss="24" :xs="24" :sm="24" :md="24" :lg="6" :xl="6">
        <n-card title="今日投入" :bordered="false" class="stat-card">
          <div class="stat-value">{{ formatNumber(stats?.today_input ?? 0) }}</div>
          <n-tag type="info" size="small">台</n-tag>
        </n-card>
      </n-gi>
      <n-gi :span="24" :ss="24" :xs="24" :sm="24" :md="24" :lg="6" :xl="6">
        <n-card title="今日产出" :bordered="false" class="stat-card">
          <div class="stat-value text-success">{{ formatNumber(stats?.today_output ?? 0) }}</div>
          <n-tag type="success" size="small">台</n-tag>
        </n-card>
      </n-gi>
      <n-gi :span="24" :ss="24" :xs="24" :sm="24" :md="24" :lg="6" :xl="6">
        <n-card title="直通率" :bordered="false" class="stat-card">
          <div class="stat-value" :class="fpyClass">{{ (stats?.first_pass_yield ?? 0).toFixed(2) }}%</div>
          <n-tag :type="fpyType" size="small">FPY</n-tag>
        </n-card>
      </n-gi>
      <n-gi :span="24" :ss="24" :xs="24" :sm="24" :md="24" :lg="6" :xl="6">
        <n-card title="在制数量" :bordered="false" class="stat-card">
          <div class="stat-value text-warning">{{ formatNumber(stats?.in_progress_sns ?? 0) }}</div>
          <n-tag type="warning" size="small">台</n-tag>
        </n-card>
      </n-gi>

      <n-gi :span="24" :ss="24" :xs="24" :sm="24" :md="12" :lg="12" :xl="12">
        <n-card title="SN状态分布" :bordered="false">
          <div v-if="loading" class="loading-placeholder">
            <n-spin />
          </div>
          <div v-else class="status-distribution">
            <div v-for="(count, status) in stats?.status_breakdown ?? {}" :key="status" class="status-item">
              <n-tag :type="SN_STATUS_LABELS[status]?.type ?? 'default'" size="small">
                {{ SN_STATUS_LABELS[status]?.label ?? status }}
              </n-tag>
              <span class="status-count">{{ formatNumber(count) }}</span>
              <n-progress
                :percentage="totalSNs > 0 ? (count / totalSNs) * 100 : 0"
                :show-indicator="false"
                :stroke-width="8"
                :color="statusColor(status)"
              />
            </div>
          </div>
        </n-card>
      </n-gi>

      <n-gi :span="24" :ss="24" :xs="24" :sm="24" :md="12" :lg="12" :xl="12">
        <n-card title="产线选择" :bordered="false">
          <n-space vertical>
            <n-select
              v-model:value="selectedLine"
              :options="lineOptions"
              placeholder="选择产线"
              clearable
              @update:value="refresh"
            />
            <n-grid :cols="2" :x-gap="12" :y-gap="12">
              <n-gi v-for="line in productionLines" :key="line.id" :span="1">
                <div
                  class="line-card"
                  :class="{ active: selectedLine === line.line_code }"
                  @click="selectedLine = line.line_code; refresh()"
                >
                  <div class="line-name">{{ line.line_name }}</div>
                  <div class="line-code">{{ line.line_code }}</div>
                  <div class="line-meta">
                    <n-tag size="tiny" :type="line.status === 'active' ? 'success' : 'default'">
                      {{ line.status === 'active' ? '运行中' : '停机' }}
                    </n-tag>
                    <span class="capacity">{{ line.capacity_per_hour }}台/时</span>
                  </div>
                </div>
              </n-gi>
            </n-grid>
          </n-space>
        </n-card>
      </n-gi>

      <n-gi :span="24">
        <n-card title="各工位产出" :bordered="false">
          <div v-if="loading" class="loading-placeholder"><n-spin /></div>
          <div v-else class="station-output">
            <div v-for="(count, station) in stats?.station_output ?? {}" :key="station" class="station-item">
              <div class="station-name">{{ station }}</div>
              <n-progress
                :percentage="maxStationOutput > 0 ? (count / maxStationOutput) * 100 : 0"
                :show-indicator="false"
                :stroke-width="20"
                type="line"
              />
              <div class="station-count">{{ count }}</div>
            </div>
          </div>
        </n-card>
      </n-gi>

      <n-gi :span="24">
        <n-card title="近期生产统计" :bordered="false">
          <n-data-table
            :columns="statsColumns"
            :data="dailyStats"
            :loading="statsLoading"
            :pagination="false"
            size="small"
          />
        </n-card>
      </n-gi>
    </n-grid>
  </div>
</template>

<script setup lang="ts">
import { computed, h, onMounted, ref } from 'vue'
import { NCard, NGrid, NGi, NTag, NSpin, NSpace, NSelect, NProgress, NDataTable, useMessage } from 'naive-ui'
import type { DataTableColumns } from 'naive-ui'
import { mesApi, SN_STATUS_LABELS, type DashboardStats, type ProductionLine, type ProductionDailyStats } from '@/api/wmsmes'

const message = useMessage()
const loading = ref(false)
const statsLoading = ref(false)
const stats = ref<DashboardStats | null>(null)
const dailyStats = ref<ProductionDailyStats[]>([])
const productionLines = ref<ProductionLine[]>([])
const selectedLine = ref<string | undefined>(undefined)

const lineOptions = computed(() =>
  productionLines.value.map(l => ({ label: `${l.line_name} (${l.line_code})`, value: l.line_code }))
)

const totalSNs = computed(() => {
  if (!stats.value?.status_breakdown) return 0
  return Object.values(stats.value.status_breakdown).reduce((a, b) => a + b, 0)
})

const maxStationOutput = computed(() => {
  if (!stats.value?.station_output) return 0
  return Math.max(...Object.values(stats.value.station_output), 1)
})

const fpyValue = computed(() => stats.value?.first_pass_yield ?? 0)
const fpyClass = computed(() => {
  if (fpyValue.value >= 98) return 'text-success'
  if (fpyValue.value >= 95) return 'text-warning'
  return 'text-error'
})
const fpyType = computed<'success' | 'warning' | 'error'>(() => {
  if (fpyValue.value >= 98) return 'success'
  if (fpyValue.value >= 95) return 'warning'
  return 'error'
})

const statsColumns: DataTableColumns<ProductionDailyStats> = [
  { title: '日期', key: 'date' },
  { title: '投入', key: 'input_count' },
  { title: '产出', key: 'output_count', render: (row) => h('span', { style: 'color: #18a058; font-weight: 600' }, { default: () => row.output_count }) },
  { title: '不良', key: 'defect_count', render: (row) => h('span', { style: 'color: #d03050' }, { default: () => row.defect_count }) },
  { title: '返修', key: 'rework_count' },
  { title: '报废', key: 'scrap_count' },
  {
    title: '直通率',
    key: 'first_pass_yield',
    render: (row) =>
      h('span', { style: `color: ${row.first_pass_yield >= 98 ? '#18a058' : row.first_pass_yield >= 95 ? '#f0a020' : '#d03050'}; font-weight: 600` },
        { default: () => `${row.first_pass_yield.toFixed(2)}%` }),
  },
  { title: '设备报警', key: 'equipment_alarm_count', render: (row) => h('span', { style: 'color: #d03050' }, { default: () => row.equipment_alarm_count }) },
]

function statusColor(status: string): string {
  const map: Record<string, string> = {
    created: '#909399',
    in_production: '#2080f0',
    testing: '#f0a020',
    rework: '#d03050',
    packaged: '#18a058',
    warehoused: '#18a058',
    shipped: '#18a058',
    delivered: '#18a058',
    scrapped: '#909399',
  }
  return map[status] ?? '#909399'
}

function formatNumber(n: number): string {
  return n.toLocaleString('zh-CN')
}

async function refresh() {
  loading.value = true
  try {
    const [s, ls] = await Promise.all([
      mesApi.getDashboardStats({ line_code: selectedLine.value }),
      mesApi.getProductionLines(),
    ])
    stats.value = s
    productionLines.value = ls
  } catch (e) {
    message.error('加载看板数据失败')
    console.error(e)
  } finally {
    loading.value = false
  }
}

async function loadDailyStats() {
  statsLoading.value = true
  try {
    dailyStats.value = await mesApi.getProductionStats({ line_code: selectedLine.value, days: 7 })
  } catch (e) {
    console.error(e)
  } finally {
    statsLoading.value = false
  }
}

onMounted(async () => {
  await refresh()
  await loadDailyStats()
})
</script>

<style scoped>
.mes-dashboard {
  padding: 16px;
}

.stat-card {
  text-align: center;
}

.stat-value {
  font-size: 32px;
  font-weight: 700;
  margin: 8px 0;
  color: var(--n-text-color);
}

.text-success {
  color: #18a058;
}

.text-warning {
  color: #f0a020;
}

.text-error {
  color: #d03050;
}

.loading-placeholder {
  display: flex;
  justify-content: center;
  padding: 40px;
}

.status-distribution {
  display: flex;
  flex-direction: column;
  gap: 12px;
}

.status-item {
  display: grid;
  grid-template-columns: 100px 80px 1fr;
  gap: 12px;
  align-items: center;
}

.status-count {
  font-weight: 600;
  text-align: right;
}

.line-card {
  padding: 12px;
  border: 2px solid var(--n-border-color);
  border-radius: 8px;
  cursor: pointer;
  transition: all 0.2s;
}

.line-card:hover {
  border-color: var(--n-color-hover-border);
}

.line-card.active {
  border-color: #2080f0;
  background: rgba(32, 128, 240, 0.05);
}

.line-name {
  font-weight: 600;
  font-size: 14px;
}

.line-code {
  color: var(--n-text-color-3);
  font-size: 12px;
  margin-top: 4px;
}

.line-meta {
  display: flex;
  align-items: center;
  gap: 8px;
  margin-top: 8px;
}

.capacity {
  font-size: 12px;
  color: var(--n-text-color-3);
}

.station-output {
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.station-item {
  display: grid;
  grid-template-columns: 140px 1fr 60px;
  gap: 12px;
  align-items: center;
}

.station-name {
  font-size: 13px;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.station-count {
  font-weight: 600;
  text-align: right;
}

@media (max-width: 768px) {
  .mes-dashboard {
    padding: 8px;
  }

  .stat-value {
    font-size: 24px;
  }
}
</style>
