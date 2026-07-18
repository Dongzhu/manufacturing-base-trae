<template>
  <div class="consistency-panel">
    <n-spin :show="loading">
      <n-space v-if="result" style="margin-bottom: 16px">
        <n-card size="small" :bordered="false" class="summary-card">
          <n-statistic label="总计" :value="result.summary?.total || 0" />
        </n-card>
        <n-card size="small" :bordered="false" class="summary-card summary-card--ok">
          <n-statistic label="正常" :value="result.summary?.ok || 0" />
        </n-card>
        <n-card size="small" :bordered="false" class="summary-card summary-card--warning">
          <n-statistic label="警告" :value="result.summary?.warning || 0" />
        </n-card>
        <n-card size="small" :bordered="false" class="summary-card summary-card--error">
          <n-statistic label="错误" :value="result.summary?.error || 0" />
        </n-card>
      </n-space>

      <n-radio-group v-if="result && result.items?.length > 0" v-model:value="statusFilter" style="margin-bottom: 12px">
        <n-radio-button value="all" label="全部" />
        <n-radio-button value="info" label="正常" />
        <n-radio-button value="warning" label="警告" />
        <n-radio-button value="error" label="错误" />
      </n-radio-group>

      <div class="table-scroll table-scroll--auto">
        <n-data-table
          v-if="result && filteredItems.length > 0"
          :columns="checkColumns"
          :data="filteredItems"
          :bordered="false"
          :scroll-x="checkScrollX"
          :pagination="{ pageSize: 15 }"
        />
      </div>

      <n-empty v-else-if="result && result.items?.length === 0" description="未发现差异，数据一致" />
      <n-empty v-else-if="result && filteredItems.length === 0" description="当前筛选条件下无数据" />
      <n-empty v-else-if="!loading" description="请选择BOM进行校验" />
    </n-spin>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, watch, h } from 'vue'
import { NSpin, NSpace, NCard, NStatistic, NDataTable, NEmpty, NRadioGroup, NRadioButton, NTag, type DataTableColumns } from 'naive-ui'
import { bomScopeAPI } from '@/api/bom-scope'
import { useScrollX } from '@/composables/useScrollX'

const props = defineProps<{ bomId: string }>()

const loading = ref(false)
const result = ref<any>(null)
const statusFilter = ref('all')

const filteredItems = computed(() => {
  if (!result.value?.items) return []
  if (statusFilter.value === 'all') return result.value.items
  return result.value.items.filter((i: any) => i.severity === statusFilter.value)
})

const checkColumns: DataTableColumns<any> = [
  {
    title: '状态', key: 'severity', width: 80,
    render(row: any) {
      const m: Record<string, { label: string; type: string }> = {
        info: { label: '正常', type: 'success' },
        warning: { label: '警告', type: 'warning' },
        error: { label: '错误', type: 'error' },
      }
      const s = m[row.severity] || { label: row.severity, type: 'default' }
      return h(NTag, { type: s.type as any, size: 'small' }, { default: () => s.label })
    },
  },
  { title: '问题代码', key: 'code', width: 100 },
  { title: '问题描述', key: 'message', minWidth: 280 },
  { title: '实体类型', key: 'entity_type', width: 100 },
  { title: '实体ID', key: 'entity_id', minWidth: 160 },
]

const checkScrollX = useScrollX(checkColumns, { minWidth: 820 })

const loadCheck = async () => {
  if (!props.bomId) return
  loading.value = true
  try {
    const res = await bomScopeAPI.crossLevelConsistency(props.bomId)
    result.value = res
  } catch {
    result.value = null
  } finally {
    loading.value = false
  }
}

watch(() => props.bomId, loadCheck, { immediate: true })
</script>

<style scoped>
.consistency-panel { padding: 10px 0; }
.summary-card { min-width: 100px; text-align: center; }
.summary-card--ok { border-left: 3px solid #18a058; }
.summary-card--warning { border-left: 3px solid #f0a020; }
.summary-card--error { border-left: 3px solid #d03050; }
</style>