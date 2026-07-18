<script setup lang="ts">
import { ref, onMounted, h } from 'vue'
import { NDataTable, NButton, NModal, NForm, NFormItem, NInput, NSelect, NTabs, NTabPane, NPopconfirm, NSpace, useMessage } from 'naive-ui'
import { listTemplates, createQualityTemplate, updateQualityTemplate, deleteQualityTemplate, type QualityTemplate, type SchemaField } from '@/api/quality'
import SchemaFieldEditor from '@/components/SchemaFieldEditor.vue'
import DynamicSchemaForm from '@/components/DynamicSchemaForm.vue'
import EmptyHint from '@/components/EmptyHint.vue'
import { formatInspectionType } from '@/config/displayLabels'

const message = useMessage()
const loading = ref(false)
const data = ref<QualityTemplate[]>([])
const showEditor = ref(false)
const editingId = ref<string | null>(null)
const previewValues = ref<Record<string, unknown>>({})
const form = ref({ template_code: '', template_name: '', template_type: 'IQC', fields: [] as SchemaField[] })

const columns = [
  { title: '编码', key: 'template_code', width: 120 },
  { title: '名称', key: 'template_name', minWidth: 160 },
  { title: '类型', key: 'template_type', width: 100, render: (r: QualityTemplate) => formatInspectionType(r.template_type) },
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
  {
    title: '操作',
    key: 'actions',
    width: 160,
    render: (r: QualityTemplate) =>
      h(NSpace, { size: 4 }, () => [
        h(NButton, { quaternary: true, type: 'primary', onClick: () => openEdit(r) }, () => '编辑'),
        !r.is_default
          ? h(NPopconfirm, { onPositiveClick: () => handleDelete(r) }, {
              trigger: () => h(NButton, { quaternary: true, type: 'error' }, () => '删除'),
              default: () => '确认删除该检验模板？',
            })
          : null,
      ]),
  },
]

function parseFields(tpl?: QualityTemplate): SchemaField[] {
  if (!tpl?.schema_definition) return []
  const def = typeof tpl.schema_definition === 'object' ? tpl.schema_definition : JSON.parse(tpl.schema_definition as string)
  return def?.fields ?? []
}

async function load() {
  loading.value = true
  try {
    data.value = (await listTemplates()).data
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
    <div class="glass-card table-wrap">
      <EmptyHint v-if="!loading && !data.length" title="暂无检验模板" description="创建 Schema 模板后可用于 IQC/IPQC 等检验" action-label="新建模板" @action="openCreate" />
      <NDataTable v-else :columns="columns" :data="data" :loading="loading" striped />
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
  </div>
</template>

<style scoped>
/* 样式见全局 styles/page.css */
</style>
