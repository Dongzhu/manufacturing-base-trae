<script setup lang="ts">
import { ref, h } from 'vue'
import { useRouter } from 'vue-router'
import { NDataTable, NButton, NModal, NForm, NFormItem, NSelect, NTag, NSpace, NPopconfirm, useMessage, type DataTableColumns } from 'naive-ui'
import { listInspections, listTemplates, createInspection, deleteInspection, parseSchema, INSPECTION_RESULT, type QualityInspection } from '@/api/quality'
import ImportExportToolbar from '@/components/ImportExportToolbar.vue'
import EntityCapabilityTags from '@/components/EntityCapabilityTags.vue'
import DynamicSchemaForm from '@/components/DynamicSchemaForm.vue'
import EmptyHint from '@/components/EmptyHint.vue'
import TableActions from '@/components/TableActions.vue'
import HoverInfoCard from '@/components/HoverInfoCard.vue'
import { useBreakpoints } from '@/composables/useBreakpoints'
import { useWorkScope, useScopeReload } from '@/composables/useWorkScope'
import { useScrollX } from '@/composables/useScrollX'
import { useListTable } from '@/composables/useListTable'
import { useHoverInfo } from '@/composables/useHoverInfo'
import { createDataColumn, createActionColumn } from '@/composables/useTableConfig'

const router = useRouter()
const message = useMessage()
const { isMobile } = useBreakpoints()
const { scopeParams, isScoped } = useWorkScope()

const {
  hoveredItem: hoveredRow,
  cardStyle: hoverCardStyle,
  isVisible: hoverCardVisible,
  getRowProps,
  handleCardEnter,
  handleCardLeave,
} = useHoverInfo<QualityInspection>({ cardClass: 'inspection-hover-info' })

const showCreate = ref(false)
const templates = ref<{ label: string; value: string }[]>([])
const selectedTemplate = ref<string | null>(null)
const measurements = ref<Record<string, unknown>>({})
const form = ref({ inspection_type: 'IQC', source_type: 'manual', source_id: '00000000-0000-0000-0000-000000000099' })
const activeSchema = ref<{ fields?: Array<{ key: string; type: string; label?: string; required?: boolean; min?: number; max?: number }> } | null>(null)

const {
  loading, data, total, page, pageSize,
  checkedRowKeys, hasSelection, selectedCount,
  load, handlePageChange, handlePageSizeChange, handleCheck, getRowKey, batchDelete,
} = useListTable<QualityInspection>(
  async (params) => {
    const res = await listInspections({
      page: params.page as number,
      page_size: params.page_size as number,
      ...scopeParams.value,
    })
    return { items: res.items, total: res.total }
  },
)

async function handleDelete(row: QualityInspection) {
  try {
    await deleteInspection(row.id)
    message.success('已删除')
    load()
  } catch (e) {
    message.error(e instanceof Error ? e.message : '删除失败')
  }
}

async function handleBatchDelete() {
  await batchDelete(async (id) => {
    await deleteInspection(id as string)
  })
  load()
}

const columns: DataTableColumns<QualityInspection> = [
  { type: 'selection' },
  createDataColumn<QualityInspection>('inspection_no', '检验单号', { minWidth: 160 }),
  createDataColumn<QualityInspection>('inspection_type', '类型', { width: 100 }),
  {
    title: '结果',
    key: 'result',
    width: 90,
    render: (r) => {
      const s = INSPECTION_RESULT[r.result] ?? { label: r.result, type: 'default' as const }
      return h(NTag, { type: s.type }, () => s.label)
    },
  },
  { title: '缺陷数', key: 'defect_count', width: 80 },
  { title: '报告', key: 'report_generated', width: 70, render: (r) => (r.report_generated ? '已生成' : '—') },
  createDataColumn<QualityInspection>('inspection_date', '检验时间', { width: 170, render: (r) => r.inspection_date?.slice(0, 19) }),
  createActionColumn<QualityInspection>({
    render: (row) =>
      h(TableActions, {
        row,
        actions: [
          {
            key: 'detail',
            label: row.result === 'pending' ? '录入' : '详情',
            type: 'primary',
            handler: (r: QualityInspection) => router.push({ name: 'inspection-detail', params: { id: r.id } }),
          },
          {
            key: 'delete',
            label: '删除',
            danger: true,
            confirmText: '确认删除该检验单？',
            showWhen: (r: QualityInspection) => r.result === 'pending',
            handler: (r: QualityInspection) => handleDelete(r),
          },
        ],
      }),
  }),
]

async function openCreate() {
  const res = await listTemplates('IQC')
  templates.value = res.map((t) => ({ label: t.template_name, value: t.id }))
  if (templates.value.length) {
    selectedTemplate.value = templates.value[0].value
    activeSchema.value = parseSchema(res[0])
  }
  measurements.value = {}
  showCreate.value = true
}

async function onTemplateChange(id: string) {
  const res = await listTemplates('IQC')
  activeSchema.value = parseSchema(res.find((t) => t.id === id))
  measurements.value = {}
}

async function submit() {
  try {
    await createInspection({
      template_id: selectedTemplate.value ?? undefined,
      inspection_type: form.value.inspection_type,
      source_type: form.value.source_type,
      source_id: form.value.source_id,
      measurements: measurements.value,
      ...scopeParams.value,
    })
    message.success('检验单已创建')
    showCreate.value = false
    load()
  } catch (e) {
    message.error(e instanceof Error ? e.message : '创建失败')
  }
}

useScopeReload(() => { load() }, { immediate: true })
const inspectionScrollX = useScrollX(columns as any, { fixedRightPadding: 48 })
</script>

<template>
  <div class="page">
    <header class="page-header page-header--top">
      <div>
        <h2>质量检验</h2>
        <p class="subtitle">{{ isScoped ? '当前工作上下文内的检验记录' : 'IQC/IPQC 来料与过程检验管理' }}</p>
        <div style="margin-top: 8px"><EntityCapabilityTags entity-key="quality_inspections" /></div>
      </div>
      <NSpace class="page-actions">
        <ImportExportToolbar entity="quality_inspections" label="检验" @imported="load" />
        <NButton quaternary @click="router.push({ name: 'quality-templates' })">检验模板</NButton>
        <NButton type="primary" @click="openCreate">新建检验</NButton>
      </NSpace>
    </header>
    <div v-if="hasSelection" class="batch-toolbar glass-card">
      <span class="batch-info">已选 {{ selectedCount }} 项</span>
      <NPopconfirm @positive-click="handleBatchDelete">
        <template #trigger>
          <NButton type="error" ghost>批量删除</NButton>
        </template>
        确认删除选中的检验单？（仅待检状态可删除）
      </NPopconfirm>
    </div>
    <div class="glass-card table-wrap table-wrap--auto">
      <EmptyHint v-if="!loading && !data.length" title="暂无检验记录" description="创建检验单后可录入测量数据并生成报告" />
      <NDataTable
        v-else
        :columns="columns"
        :data="data"
        :loading="loading"
        :scroll-x="inspectionScrollX"
        :checked-row-keys="checkedRowKeys"
        :row-props="getRowProps"
        @update:checked-row-keys="handleCheck"
        :row-key="getRowKey"
        striped
        :pagination="{
          page,
          pageSize,
          itemCount: total,
          onUpdatePage: (p: number) => { handlePageChange(p); load() },
          onUpdatePageSize: (s: number) => { handlePageSizeChange(s); load() },
        }"
      />
    </div>

    <HoverInfoCard
      :visible="hoverCardVisible && !!hoveredRow"
      :style="hoverCardStyle"
      class="inspection-hover-info"
      @mouseenter="handleCardEnter"
      @mouseleave="handleCardLeave"
    >
      <template #header>
        <span class="hover-info-card__code">{{ hoveredRow?.inspection_no }}</span>
        <NTag
          v-if="hoveredRow"
          size="small"
          :bordered="false"
          :type="INSPECTION_RESULT[hoveredRow.result]?.type ?? 'default'"
        >
          {{ INSPECTION_RESULT[hoveredRow.result]?.label ?? hoveredRow.result }}
        </NTag>
      </template>
      <div class="hover-info-card__title">{{ hoveredRow?.template?.template_name ?? hoveredRow?.inspection_type }}</div>
      <div class="hover-info-card__grid" v-if="hoveredRow">
        <div>
          <dt>类型</dt>
          <dd>{{ hoveredRow.inspection_type }}</dd>
        </div>
        <div>
          <dt>缺陷数</dt>
          <dd>{{ hoveredRow.defect_count ?? 0 }}</dd>
        </div>
        <div>
          <dt>报告</dt>
          <dd>{{ hoveredRow.report_generated ? '已生成' : '未生成' }}</dd>
        </div>
        <div>
          <dt>检验时间</dt>
          <dd>{{ hoveredRow.inspection_date?.slice(0, 19) ?? '—' }}</dd>
        </div>
        <div v-if="hoveredRow.remark" class="hover-info-card__full">
          <dt>备注</dt>
          <dd :title="hoveredRow.remark">{{ hoveredRow.remark }}</dd>
        </div>
      </div>
    </HoverInfoCard>

    <NModal v-model:show="showCreate" preset="card" title="新建检验" :style="{ width: isMobile ? '95%' : '520px' }">
      <NForm label-placement="top">
        <NFormItem label="模板"><NSelect v-model:value="selectedTemplate" :options="templates" @update:value="onTemplateChange" /></NFormItem>
        <DynamicSchemaForm v-if="activeSchema" :schema="activeSchema" v-model="measurements" />
        <NButton type="primary" block style="margin-top: 12px" @click="submit">提交</NButton>
      </NForm>
    </NModal>
  </div>
</template>

<style scoped>
.batch-toolbar {
  display: flex;
  align-items: center;
  gap: 12px;
  padding: 8px 16px;
  margin-bottom: 12px;
}
.batch-info {
  color: var(--text-color-2);
  font-size: 14px;
}
</style>
