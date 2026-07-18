<script setup lang="ts">
import { ref, h } from 'vue'
import { useRouter } from 'vue-router'
import { NDataTable, NButton, NModal, NForm, NFormItem, NSelect, NTag, NSpace, NPopconfirm, useMessage, type DataTableColumns } from 'naive-ui'
import { listInspections, listTemplates, createInspection, deleteInspection, parseSchema, INSPECTION_RESULT, type QualityInspection } from '@/api/quality'
import ImportExportToolbar from '@/components/ImportExportToolbar.vue'
import EntityCapabilityTags from '@/components/EntityCapabilityTags.vue'
import DynamicSchemaForm from '@/components/DynamicSchemaForm.vue'
import EmptyHint from '@/components/EmptyHint.vue'
import { useBreakpoints } from '@/composables/useBreakpoints'
import { useWorkScope, useScopeReload } from '@/composables/useWorkScope'

const router = useRouter()
const message = useMessage()
const { isMobile } = useBreakpoints()
const { scopeParams, isScoped } = useWorkScope()

const loading = ref(false)
const data = ref<QualityInspection[]>([])
const total = ref(0)
const page = ref(1)
const showCreate = ref(false)
const templates = ref<{ label: string; value: string }[]>([])
const selectedTemplate = ref<string | null>(null)
const measurements = ref<Record<string, unknown>>({})
const form = ref({ inspection_type: 'IQC', source_type: 'manual', source_id: '00000000-0000-0000-0000-000000000099' })
const activeSchema = ref<{ fields?: Array<{ key: string; type: string; label?: string; required?: boolean; min?: number; max?: number }> } | null>(null)

async function handleDelete(row: QualityInspection) {
  try {
    await deleteInspection(row.id)
    message.success('已删除')
    load()
  } catch (e) {
    message.error(e instanceof Error ? e.message : '删除失败')
  }
}

const columns: DataTableColumns<QualityInspection> = [
  { title: '检验单号', key: 'inspection_no', minWidth: 140 },
  { title: '类型', key: 'inspection_type', width: 80 },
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
  { title: '检验时间', key: 'inspection_date', width: 160, render: (r) => r.inspection_date?.slice(0, 19) },
  {
    title: '操作',
    key: 'actions',
    width: 160,
    render: (r) =>
      h(NSpace, { size: 4 }, () => [
        h(NButton, { quaternary: true, type: 'primary', onClick: () => router.push({ name: 'inspection-detail', params: { id: r.id } }) }, () => (r.result === 'pending' ? '录入' : '详情')),
        r.result === 'pending'
          ? h(NPopconfirm, { onPositiveClick: () => handleDelete(r) }, {
              trigger: () => h(NButton, { quaternary: true, type: 'error' }, () => '删除'),
              default: () => '确认删除该检验单？',
            })
          : null,
      ]),
  },
]

async function load() {
  loading.value = true
  try {
    const res = await listInspections({ page: page.value, ...scopeParams.value })
    data.value = res.data.items
    total.value = res.data.total
  } catch (e) {
    message.error(e instanceof Error ? e.message : '加载失败')
  } finally {
    loading.value = false
  }
}

async function openCreate() {
  const res = await listTemplates('IQC')
  templates.value = res.data.map((t) => ({ label: t.template_name, value: t.id }))
  if (templates.value.length) {
    selectedTemplate.value = templates.value[0].value
    activeSchema.value = parseSchema(res.data[0])
  }
  measurements.value = {}
  showCreate.value = true
}

async function onTemplateChange(id: string) {
  const res = await listTemplates('IQC')
  activeSchema.value = parseSchema(res.data.find((t) => t.id === id))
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

useScopeReload(load, { immediate: true })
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
    <div class="glass-card table-wrap">
      <EmptyHint v-if="!loading && !data.length" title="暂无检验记录" description="创建检验单后可录入测量数据并生成报告" />
      <NDataTable v-else :columns="columns" :data="data" :loading="loading" :scroll-x="680" striped :pagination="{ page, itemCount: total, onUpdatePage: (p: number) => { page = p; load() } }" />
    </div>
    <NModal v-model:show="showCreate" preset="card" title="新建检验" :style="{ width: isMobile ? '95%' : '520px' }">
      <NForm label-placement="top">
        <NFormItem label="模板"><NSelect v-model:value="selectedTemplate" :options="templates" @update:value="onTemplateChange" /></NFormItem>
        <DynamicSchemaForm v-if="activeSchema" :schema="activeSchema" v-model="measurements" />
        <NButton type="primary" block style="margin-top: 12px" @click="submit">提交</NButton>
      </NForm>
    </NModal>
  </div>
</template>
