<script setup lang="ts">
import { ref, onMounted, h } from 'vue'
import { NDataTable, NButton, NModal, NForm, NFormItem, NInput, NSelect, NTabs, NTabPane, NTag, useMessage, type DataTableColumns } from 'naive-ui'
import { listTemplates, createQualityTemplate, updateQualityTemplate, deleteQualityTemplate, type QualityTemplate, type SchemaField } from '@/api/quality'
import SchemaFieldEditor from '@/components/SchemaFieldEditor.vue'
import DynamicSchemaForm from '@/components/DynamicSchemaForm.vue'
import EmptyHint from '@/components/EmptyHint.vue'
import TableActions from '@/components/TableActions.vue'
import HoverInfoCard from '@/components/HoverInfoCard.vue'
import { formatInspectionType } from '@/config/displayLabels'
import { useScrollX } from '@/composables/useScrollX'
import { useHoverInfo } from '@/composables/useHoverInfo'
import { createDataColumn, createActionColumn } from '@/composables/useTableConfig'

const message = useMessage()
const loading = ref(false)
const data = ref<QualityTemplate[]>([])
const showEditor = ref(false)
const editingId = ref<string | null>(null)
const previewValues = ref<Record<string, unknown>>({})
const form = ref({ template_code: '', template_name: '', template_type: 'IQC', fields: [] as SchemaField[] })

const {
  hoveredItem: hoveredRow,
  cardStyle: hoverCardStyle,
  isVisible: hoverCardVisible,
  getRowProps,
  handleCardEnter,
  handleCardLeave,
} = useHoverInfo<QualityTemplate>({ cardClass: 'quality-template-hover-info' })

// 选择状态
const checkedRowKeys = ref<(string | number)[]>([])
const hasSelection = ref(false)
const selectedCount = ref(0)

function getRowKey(row: QualityTemplate): string | number {
  return row.id
}

function handleCheck(rowKeys: (string | number)[]) {
  checkedRowKeys.value = rowKeys
  hasSelection.value = rowKeys.length > 0
  selectedCount.value = rowKeys.length
}

const columns: DataTableColumns<QualityTemplate> = [
  { type: 'selection' },
  createDataColumn<QualityTemplate>('template_code', '编码', { width: 140 }),
  createDataColumn<QualityTemplate>('template_name', '名称', { minWidth: 180 }),
  createDataColumn<QualityTemplate>('template_type', '类型', { width: 110, render: (r: QualityTemplate) => formatInspectionType(r.template_type) }),
  {
    title: '字段数',
    key: 'fields',
    width: 80,
    render: (r: QualityTemplate) => {
      const def = typeof r.schema_definition === 'object' ? r.schema_definition : null
      return def?.fields?.length ?? 0
    },
  },
  { title: '默认', key: 'is_default', width: 70, render: (r: QualityTemplate) => (r.is_default ? '是' : '否') },
  createActionColumn<QualityTemplate>({
    render: (row) =>
      h(TableActions, {
        row,
        actions: [
          {
            key: 'edit',
            label: '编辑',
            type: 'primary',
            handler: (r: QualityTemplate) => openEdit(r),
          },
          {
            key: 'delete',
            label: '删除',
            danger: true,
            confirmText: '确认删除该检验模板？',
            showWhen: (r: QualityTemplate) => !r.is_default,
            handler: (r: QualityTemplate) => handleDelete(r),
          },
        ],
      }),
  }),
]

function parseFields(tpl?: QualityTemplate): SchemaField[] {
  if (!tpl?.schema_definition) return []
  const def = typeof tpl.schema_definition === 'object' ? tpl.schema_definition : JSON.parse(tpl.schema_definition as string)
  return def?.fields ?? []
}

async function load() {
  loading.value = true
  try {
    data.value = await listTemplates()
    checkedRowKeys.value = []
    hasSelection.value = false
    selectedCount.value = 0
  } catch (e) {
    message.error(e instanceof Error ? e.message : '加载失败')
  } finally {
    loading.value = false
  }
}

function openCreate() {
  editingId.value = null
  form.value = {
    template_code: '',
    template_name: '',
    template_type: 'IQC',
    fields: [
      { key: 'dimension', type: 'number', label: '尺寸公差(mm)', required: true, min: 9.8, max: 10.2 },
      { key: 'appearance', type: 'select', label: '外观', required: true, options: ['良好', '有瑕疵'] },
    ],
  }
  previewValues.value = {}
  showEditor.value = true
}

function openEdit(t: QualityTemplate) {
  editingId.value = t.id
  form.value = {
    template_code: t.template_code,
    template_name: t.template_name,
    template_type: t.template_type,
    fields: parseFields(t),
  }
  previewValues.value = {}
  showEditor.value = true
}

async function handleDelete(t: QualityTemplate) {
  try {
    await deleteQualityTemplate(t.id)
    message.success('已删除')
    load()
  } catch (e) {
    message.error(e instanceof Error ? e.message : '删除失败')
  }
}

async function submit() {
  if (!form.value.template_code || !form.value.template_name) return message.warning('编码和名称必填')
  if (!form.value.fields.length) return message.warning('请至少添加一个检验字段')
  const payload = {
    template_code: form.value.template_code,
    template_name: form.value.template_name,
    template_type: form.value.template_type,
    is_default: false,
    schema_definition: { fields: form.value.fields },
  }
  try {
    if (editingId.value) await updateQualityTemplate(editingId.value, payload)
    else await createQualityTemplate(payload)
    message.success('已保存')
    showEditor.value = false
    load()
  } catch (e) {
    message.error(e instanceof Error ? e.message : '保存失败')
  }
}

onMounted(load)
const scrollX = useScrollX(columns as any)
</script>

<template>
  <div class="page">
    <header class="page-header page-header--top">
      <div>
        <h2>检验模板</h2>
        <p class="subtitle">字段定义 → 字段编辑 → 驱动动态检验表单</p>
      </div>
      <NButton type="primary" @click="openCreate">新建模板</NButton>
    </header>
    <div v-if="hasSelection" class="batch-toolbar glass-card">
      <span class="batch-info">已选 {{ selectedCount }} 项</span>
    </div>
    <div class="glass-card table-wrap table-wrap--auto">
      <EmptyHint v-if="!loading && !data.length" title="暂无检验模板" description="创建 Schema 模板后可用于 IQC/IPQC 等检验" action-label="新建模板" @action="openCreate" />
      <NDataTable
        v-else
        :columns="columns"
        :data="data"
        :loading="loading"
        :scroll-x="scrollX"
        striped
        :checked-row-keys="checkedRowKeys"
        @update:checked-row-keys="handleCheck"
        :row-key="getRowKey"
        :row-props="getRowProps"
      />
    </div>
    <NModal v-model:show="showEditor" preset="card" :title="editingId ? '编辑检验模板' : '新建检验模板'" style="max-width: 720px">
      <NForm label-placement="top">
        <NFormItem label="模板编码"><NInput v-model:value="form.template_code" /></NFormItem>
        <NFormItem label="模板名称"><NInput v-model:value="form.template_name" /></NFormItem>
        <NFormItem label="检验类型"><NSelect v-model:value="form.template_type" :options="['IQC','IPQC','FQC','OQC'].map(v => ({ label: v, value: v }))" /></NFormItem>
      </NForm>
      <NTabs type="line" style="margin-top: 8px">
        <NTabPane name="fields" tab="字段定义"><SchemaFieldEditor v-model:fields="form.fields" /></NTabPane>
        <NTabPane name="preview" tab="表单预览"><DynamicSchemaForm :schema="{ fields: form.fields }" v-model="previewValues" /></NTabPane>
      </NTabs>
      <template #footer>
        <NButton @click="showEditor = false">取消</NButton>
        <NButton type="primary" @click="submit">保存</NButton>
      </template>
    </NModal>

    <HoverInfoCard
      :visible="hoverCardVisible && !!hoveredRow"
      :style="hoverCardStyle"
      class="quality-template-hover-info"
      @mouseenter="handleCardEnter"
      @mouseleave="handleCardLeave"
    >
      <template #header>
        <span class="hover-info-card__code">{{ hoveredRow?.template_code }}</span>
        <NTag size="small" :bordered="false" :type="hoveredRow?.is_default ? 'success' : 'default'">
          {{ hoveredRow?.is_default ? '默认' : '普通' }}
        </NTag>
      </template>
      <div class="hover-info-card__title">{{ hoveredRow?.template_name }}</div>
      <div class="hover-info-card__grid" v-if="hoveredRow">
        <div>
          <dt>检验类型</dt>
          <dd>{{ formatInspectionType(hoveredRow.template_type) }}</dd>
        </div>
        <div>
          <dt>字段数</dt>
          <dd>{{ parseFields(hoveredRow).length }}</dd>
        </div>
        <div>
          <dt>是否默认</dt>
          <dd>{{ hoveredRow.is_default ? '是' : '否' }}</dd>
        </div>
      </div>
    </HoverInfoCard>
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
