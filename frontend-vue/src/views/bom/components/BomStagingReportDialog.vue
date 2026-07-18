<script setup lang="ts">
import { computed } from 'vue'
import {
  NModal, NDataTable, NTag, NSpace, NButton, NEmpty, NDivider, useMessage, type DataTableColumns,
} from 'naive-ui'
import { useBomGuardStore } from '@/stores/bomGuardStore'
import type { StagingTableDiff } from '@/types/bom-guard'

defineProps<{ show: boolean }>()
const emit = defineEmits<{ 'update:show': [boolean] }>()

const store = useBomGuardStore()
const message = useMessage()

const report = computed(() => store.stagingReport)

const columns: DataTableColumns<StagingTableDiff> = [
  { title: '表名', key: 'table', width: 200 },
  {
    title: '新增',
    key: 'inserted',
    width: 80,
    render: (row) => h(NTag, { type: 'success', size: 'small' }, () => row.inserted),
  },
  {
    title: '更新',
    key: 'updated',
    width: 80,
    render: (row) => h(NTag, { type: 'info', size: 'small' }, () => row.updated),
  },
  {
    title: '删除',
    key: 'deleted',
    width: 80,
    render: (row) => h(NTag, { type: 'warning', size: 'small' }, () => row.deleted),
  },
  {
    title: '错误数',
    key: 'errorCount',
    width: 80,
    render: (row) => h(NTag, { type: row.errors.length > 0 ? 'error' : 'default', size: 'small' }, () => row.errors.length),
  },
]

// 必须显式 import h
import { h } from 'vue'

async function handleRefresh() {
  try {
    await store.loadStagingReport()
  } catch (e: unknown) {
    message.error(e instanceof Error ? e.message : '加载报告失败')
  }
}
</script>

<template>
  <NModal :show="show" @update:show="(v) => emit('update:show', v)" preset="card" style="width: 760px">
    <template #header>
      <span class="dialog-title">🧪 测试库校验报告</span>
    </template>
    <NEmpty v-if="!report" description="暂无报告,请先点击'推送到测试库'" />
    <template v-else>
      <NSpace :size="12" style="margin-bottom: 12px">
        <NTag :type="report.overall === 'pass' ? 'success' : 'error'" size="large">
          整体结果: {{ report.overall === 'pass' ? '✅ 通过' : '❌ 失败' }}
        </NTag>
        <NTag :type="report.fk_check.passed ? 'success' : 'error'">
          外键检查: {{ report.fk_check.passed ? '✅ 通过' : '❌ 失败' }}
        </NTag>
        <NTag :type="report.integrity_check.passed ? 'success' : 'error'">
          完整性检查: {{ report.integrity_check.passed ? '✅ 通过' : '❌ 失败' }}
        </NTag>
      </NSpace>
      <NDivider title-placement="left">表差异</NDivider>
      <NDataTable :columns="columns" :data="report.table_diffs" :bordered="false" size="small" />
      <NDivider v-if="!report.fk_check.passed || !report.integrity_check.passed" title-placement="left">问题详情</NDivider>
      <div v-if="!report.fk_check.passed" class="error-block">
        <strong>外键冲突 ({{ report.fk_check.violations.length }}):</strong>
        <ul>
          <li v-for="(v, i) in report.fk_check.violations" :key="`fk-${i}`">{{ v }}</li>
        </ul>
      </div>
      <div v-if="!report.integrity_check.passed" class="error-block">
        <strong>完整性问题 ({{ report.integrity_check.issues.length }}):</strong>
        <ul>
          <li v-for="(v, i) in report.integrity_check.issues" :key="`int-${i}`">{{ v }}</li>
        </ul>
      </div>
    </template>
    <NDivider />
    <NSpace justify="end">
      <NButton @click="handleRefresh" :loading="store.loading">刷新</NButton>
      <NButton @click="emit('update:show', false)">关闭</NButton>
    </NSpace>
  </NModal>
</template>

<style scoped>
.dialog-title { font-size: 16px; font-weight: 600; }
.error-block {
  background: rgba(239, 68, 68, 0.06);
  border-left: 3px solid #ef4444;
  padding: 8px 12px;
  border-radius: 4px;
  font-size: 13px;
  color: #7f1d1d;
  margin-bottom: 8px;
}
.error-block ul { margin: 4px 0 0 16px; padding: 0; }
</style>
