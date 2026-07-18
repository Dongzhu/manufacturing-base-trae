<script setup lang="ts">
import { ref, computed, onMounted, h } from 'vue'
import { useRouter } from 'vue-router'
import {
  NSpace, NCard, NDescriptions, NDescriptionsItem, NButton, NTag, NAlert,
  NDataTable, NSpin, NPopconfirm, NGrid, NGi, NStatistic, NThing, useMessage, type DataTableColumns,
} from 'naive-ui'
import { bomGuardAPI } from '@/api/bom-guard'
import { useAuthStore } from '@/stores/auth'
import HoverInfoCard from '@/components/HoverInfoCard.vue'
import { useScrollX } from '@/composables/useScrollX'
import { useHoverInfo } from '@/composables/useHoverInfo'

interface GuardTable {
  name: string
  rows: number
  description: string
}

const router = useRouter()
const message = useMessage()
const auth = useAuthStore()

const {
  hoveredItem: hoveredTable,
  cardStyle: tableHoverCardStyle,
  isVisible: tableHoverCardVisible,
  getRowProps: getTableRowProps,
  handleCardEnter: handleTableCardEnter,
  handleCardLeave: handleTableCardLeave,
} = useHoverInfo<GuardTable>({ cardClass: 'bom-sandbox-hover-info' })

const loading = ref(false)
const rebuilding = ref(false)
const stats = ref<{ tables: Record<string, number>; healthy: boolean; dsn_masked: string; sandbox_set: boolean } | null>(null)

const isAdmin = computed(() => {
  const perms = auth.permissions ?? []
  return auth.user?.roles?.includes('admin') || perms.includes('system:admin') || perms.includes('*')
})

async function loadStats() {
  loading.value = true
  try {
    const res: any = await bomGuardAPI.sandboxStats()
    stats.value = res
  } catch (e: unknown) {
    message.warning('沙箱未初始化或权限不足: ' + (e instanceof Error ? e.message : ''))
    stats.value = null
  } finally {
    loading.value = false
  }
}

async function handleRebuild() {
  rebuilding.value = true
  try {
    await bomGuardAPI.sandboxRebuild()
    message.success('沙箱已重建')
    await loadStats()
  } catch (e: unknown) {
    message.error('重建失败: ' + (e instanceof Error ? e.message : ''))
  } finally {
    rebuilding.value = false
  }
}

const tableDescriptions: Record<string, string> = {
  bom_guard_pre_snapshots: '操作前全表JSON快照，用于数据回滚',
  bom_guard_operation_logs: '所有操作的审计日志（读/编辑/审核/写回/回滚）',
  bom_guard_approval_requests: '多级审批请求记录（支持1-3级审批流程）',
  bom_guard_approval_steps: '每级审批步骤详情（密码验证/角色权限/状态追踪）',
  bom_guard_sandbox_sessions: '沙箱编辑会话（editing/committed/rolled_back状态）',
  bom_guard_risk_rules: '风险等级规则配置（操作类型×BOM范围 → low/mid/high）',
}

const tableColumns: DataTableColumns<GuardTable> = [
  {
    title: '表名',
    key: 'name',
    minWidth: 260,
    render: (row) => h('code', { class: 'table-name-code' }, row.name),
  },
  {
    title: '用途说明',
    key: 'description',
    minWidth: 320,
    ellipsis: { tooltip: true },
  },
  {
    title: '记录数',
    key: 'rows',
    width: 120,
    align: 'right' as const,
    render: (row) => h(NTag, {
      type: row.rows < 0 ? 'error' : row.rows > 1000 ? 'warning' : 'success',
      size: 'small',
      bordered: false,
      round: true,
    }, { default: () => (row.rows < 0 ? '查询失败' : row.rows.toLocaleString()) }),
  },
]

const tableScrollX = useScrollX(tableColumns as any, { minWidth: 700 })

const tableRows = computed<GuardTable[]>(() => {
  if (!stats.value?.tables) return []
  return Object.entries(stats.value.tables).map(([name, rows]) => ({
    name,
    rows: Number(rows),
    description: tableDescriptions[name] || 'Guard系统表',
  }))
})

const totalRows = computed(() => tableRows.value.reduce((sum, r) => sum + (r.rows > 0 ? r.rows : 0), 0))
const healthyTables = computed(() => tableRows.value.filter(r => r.rows >= 0).length)
const totalTables = computed(() => tableRows.value.length)

onMounted(() => { void loadStats() })
</script>

<template>
  <div class="page page--centered">
    <header class="page-header page-header--top">
      <div>
        <NButton quaternary class="page-back" @click="router.push({ name: 'settings' })">← 返回系统设置</NButton>
        <h2>🛡️ BOM沙箱设置</h2>
        <p class="subtitle">查看与维护BOM安全编辑沙箱库状态，保障数据操作安全</p>
      </div>
      <NSpace class="page-actions">
        <NButton @click="loadStats" :loading="loading">🔄 刷新状态</NButton>
        <NPopconfirm
          v-if="isAdmin"
          @positive-click="handleRebuild"
          :disabled="!isAdmin"
        >
          <template #trigger>
            <NButton type="warning" :loading="rebuilding">🔧 重建沙箱</NButton>
          </template>
          <div style="max-width: 280px">
            <strong>确认重建沙箱？</strong>
            <p style="margin: 8px 0 0; font-size: 13px; color: var(--text-secondary)">
              此操作将关闭并重新初始化沙箱连接，所有现有数据将保留。仅在沙箱异常时使用。
            </p>
          </div>
        </NPopconfirm>
      </NSpace>
    </header>

    <NAlert v-if="!stats && !loading" type="warning" :show-icon="true" style="margin-bottom: 16px">
      <template #header>沙箱未初始化</template>
      BOM沙箱数据库连接未配置或权限不足。请检查系统环境变量 <code>BOM_SANDBOX_DSN</code> 配置。
    </NAlert>

    <NSpin :show="loading">
      <NGrid v-if="stats" :cols="4" :x-gap="12" :y-gap="12" responsive="screen" style="margin-bottom: 16px">
        <NGi>
          <NCard class="glass-card kpi-stat" :bordered="false" size="small">
            <NStatistic label="沙箱状态">
              <template #default>
                <NTag :type="stats.healthy ? 'success' : 'error'" :bordered="false" size="large" round>
                  ● {{ stats.healthy ? '运行正常' : '不可用' }}
                </NTag>
              </template>
            </NStatistic>
          </NCard>
        </NGi>
        <NGi>
          <NCard class="glass-card kpi-stat" :bordered="false" size="small">
            <NStatistic label="初始化状态" :value="stats.sandbox_set ? '已初始化' : '未初始化'" />
          </NCard>
        </NGi>
        <NGi>
          <NCard class="glass-card kpi-stat" :bordered="false" size="small">
            <NStatistic label="Guard表" :value="`${healthyTables}/${totalTables}`">
              <template #suffix>张表正常</template>
            </NStatistic>
          </NCard>
        </NGi>
        <NGi>
          <NCard class="glass-card kpi-stat" :bordered="false" size="small">
            <NStatistic label="总记录数" :value="totalRows" />
          </NCard>
        </NGi>
      </NGrid>

      <NGrid v-if="stats" :cols="1" :y-gap="12">
        <NGi>
          <NCard class="glass-card" :bordered="false" title="🔌 连接信息">
            <NDescriptions :column="2" size="small" label-placement="left">
              <NDescriptionsItem label="DSN连接串（脱敏）">
                <code class="dsn-code">{{ stats.dsn_masked || '(未配置)' }}</code>
              </NDescriptionsItem>
              <NDescriptionsItem label="沙箱库状态">
                <NTag :type="stats.healthy ? 'success' : 'error'" :bordered="false" round>
                  {{ stats.healthy ? '健康' : '异常' }}
                </NTag>
              </NDescriptionsItem>
              <NDescriptionsItem label="初始化状态">
                <NTag :type="stats.sandbox_set ? 'success' : 'warning'" :bordered="false" round>
                  {{ stats.sandbox_set ? '已完成初始化' : '等待初始化' }}
                </NTag>
              </NDescriptionsItem>
              <NDescriptionsItem label="管理员权限">
                <NTag :type="isAdmin ? 'success' : 'default'" :bordered="false" round>
                  {{ isAdmin ? '可用（可重建）' : '只读' }}
                </NTag>
              </NDescriptionsItem>
            </NDescriptions>
          </NCard>
        </NGi>

        <NGi>
          <NCard class="glass-card" :bordered="false" title="📊 Guard数据表统计">
            <template #header-extra>
              <NText depth="3" size="small">共 {{ totalTables }} 张系统表</NText>
            </template>
            <div v-if="tableRows.length > 0" class="table-wrap table-wrap--auto">
              <NDataTable
                :columns="tableColumns"
                :data="tableRows"
                :bordered="false"
                :row-key="(r) => r.name"
                :row-props="getTableRowProps"
                :scroll-x="tableScrollX"
                size="small"
                striped
              />
            </div>
            <NEmpty v-else description="无表数据" style="padding: 32px 0" />
          </NCard>
        </NGi>

        <NGi>
          <NCard class="glass-card" :bordered="false" title="📚 Guard表功能说明">
            <NGrid :cols="1" :x-gap="12" :y-gap="8">
              <NGi v-for="(desc, tableName) in tableDescriptions" :key="tableName">
                <NThing>
                  <template #header>
                    <code class="table-name-code">{{ tableName }}</code>
                  </template>
                  <NText depth="2" size="small">{{ desc }}</NText>
                </NThing>
              </NGi>
            </NGrid>
          </NCard>
        </NGi>
      </NGrid>
    </NSpin>

    <HoverInfoCard
      :visible="tableHoverCardVisible && !!hoveredTable"
      :style="tableHoverCardStyle"
      class="bom-sandbox-hover-info"
      @mouseenter="handleTableCardEnter"
      @mouseleave="handleTableCardLeave"
    >
      <template #header>
        <span class="hover-info-card__code">{{ hoveredTable?.name }}</span>
      </template>
      <div class="hover-info-card__title">Guard表详情</div>
      <div class="hover-info-card__grid" v-if="hoveredTable">
        <div>
          <dt>记录数</dt>
          <dd>
            <NTag :type="hoveredTable.rows < 0 ? 'error' : 'info'" size="small" :bordered="false" round>
              {{ hoveredTable.rows < 0 ? '查询失败' : hoveredTable.rows.toLocaleString() }}
            </NTag>
          </dd>
        </div>
        <div v-if="hoveredTable.description" class="hover-info-card__full">
          <dt>用途说明</dt>
          <dd>{{ hoveredTable.description }}</dd>
        </div>
      </div>
    </HoverInfoCard>
  </div>
</template>

<style scoped>
.page {
  padding: 12px;
}

.kpi-stat :deep(.n-statistic-label) {
  font-size: 13px;
  color: var(--text-secondary);
}

.kpi-stat :deep(.n-statistic-value) {
  font-size: 20px;
  font-weight: 700;
  color: var(--text-primary);
}

.dsn-code {
  font-family: 'Consolas', 'Monaco', monospace;
  font-size: 12px;
  background: var(--color-bg-hover);
  color: var(--text-primary);
  padding: 4px 10px;
  border-radius: var(--radius-sm);
  word-break: break-all;
  display: inline-block;
  max-width: 100%;
}

.table-name-code {
  font-family: 'Consolas', 'Monaco', monospace;
  font-size: 13px;
  color: var(--color-primary);
  background: var(--color-primary-light);
  padding: 2px 8px;
  border-radius: 4px;
}

@media (max-width: 1024px) {
  .page {
    padding: 8px;
  }
}
</style>
