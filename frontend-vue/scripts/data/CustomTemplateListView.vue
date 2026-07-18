<script setup lang="ts">
import { ref, onMounted, computed, h } from 'vue'
import { NDataTable, NButton, NModal, NForm, NFormItem, NInput, NSelect, NSpace, NTabPane, NTabs, NPopconfirm, useMessage } from 'naive-ui'
import { listCustomTemplates, createCustomTemplate, updateCustomTemplate, deleteCustomTemplate, renderTemplate, type CustomTemplate } from '@/api/templates'
import EmptyHint from '@/components/EmptyHint.vue'
import EntityCapabilityTags from '@/components/EntityCapabilityTags.vue'

const message = useMessage()
const loading = ref(false)
const data = ref<CustomTemplate[]>([])
const showEditor = ref(false)
const editingId = ref<string | null>(null)
const previewHtml = ref('')
const previewLoading = ref(false)
const defaultHtml = '<!DOCTYPE html><html lang="zh-CN"><head><meta charset="utf-8"><title>{{.InspectionNo}} 检验报告</title></head><body><h1>质量检验报告</h1><p>单号：{{.InspectionNo}}</p></body></html>'
const form = ref({ template_code: '', template_name: '', entity_type: 'quality_report', template_type: 'html', content: defaultHtml, is_default: false })
const entityOptions = [
  { label: '质检报告', value: 'quality_report' },
  { label: '采购单', value: 'purchase_order' },
  { label: '发货单', value: 'shipment' },
  { label: '验收报告', value: 'acceptance_report' },
]
const columns = [
  { title: '编码', key: 'template_code', width: 120 },
  { title: '名称', key: 'template_name', minWidth: 160 },
  { title: '实体', key: 'entity_type', width: 120 },
  { title: '版本', key: 'version', width: 70 },
  { title: '默认', key: 'is_default', width: 70, render: (r: CustomTemplate) => (r.is_default ? '是' : '否') },
  { title: '操作', key: 'actions', width: 180, render: (r: CustomTemplate) => h(NSpace, { size: 'small' }, () => [
    h(NButton, { quaternary: true, type: 'primary', onClick: () => openEdit(r) }, () => '编辑'),
    h(NPopconfirm, { onPositiveClick: () => handleDelete(r.id) }, {
      trigger: () => h(NButton, { quaternary: true, type: 'error' }, () => '删除'),
      default: () => '确认删除该模板？',
    }),
  ]) },
]
const editorTitle = computed(() => (editingId.value ? '编辑报告模板' : '新建报告模板'))

async function load() {
  loading.value = true
  try {
    data.value = (await listCustomTemplates()).data
  } catch (e) {
    message.error(e instanceof Error ? e.message : '加载失败')
  } finally {
    loading.value = false
  }
}

function openCreate() {
  editingId.value = null
  form.value = {
    template_code: `RPT-${Date.now().toString(36).toUpperCase()}`,
    template_name: '',
    entity_type: 'quality_report',
    template_type: 'html',
    content: defaultHtml,
    is_default: false,
  }
  previewHtml.value = ''
  showEditor.value = true
}

function openEdit(t: CustomTemplate) {
  editingId.value = t.id
  form.value = {
    template_code: t.template_code,
    template_name: t.template_name,
    entity_type: t.entity_type,
    template_type: t.template_type,
    content: t.content,
    is_default: t.is_default,
  }
  previewHtml.value = ''
  showEditor.value = true
}

async function onPreview() {
  previewLoading.value = true
  try {
    previewHtml.value = (await renderTemplate(form.value.entity_type, {
      InspectionNo: 'QC-2026-001',
      InspectionType: 'IQC',
      Result: '合格',
      ResultCode: 'pass',
      GeneratedAt: new Date().toLocaleString(),
      Measurements: { dimension: 10.01, appearance: '良好' },
    })).data.html
  } catch (e) {
    message.error(e instanceof Error ? e.message : '预览失败')
  } finally {
    previewLoading.value = false
  }
}

async function submit() {
  if (!form.value.template_code || !form.value.template_name) return message.warning('编码和名称必填')
  try {
    if (editingId.value) await updateCustomTemplate(editingId.value, form.value)
    else await createCustomTemplate(form.value)
    message.success('已保存')
    showEditor.value = false
    load()
  } catch (e) {
    message.error(e instanceof Error ? e.message : '保存失败')
  }
}

async function handleDelete(id: string) {
  try {
    await deleteCustomTemplate(id)
    message.success('已删除')
    load()
  } catch (e) {
    message.error(e instanceof Error ? e.message : '删除失败')
  }
}

onMounted(load)
</script>

<template>
  <div class="page">
    <header class="page-header page-header--top">
      <div>
        <h2>报告模板</h2>
        <p class="subtitle">网页模板 + 服务端模板语法 → 渲染版式报告</p>
        <div style="margin-top: 8px"><EntityCapabilityTags entity-key="quality_templates" /></div>
      </div>
      <NButton type="primary" @click="openCreate">新建模板</NButton>
    </header>
    <div class="glass-card table-wrap">
      <EmptyHint v-if="!loading && !data.length" title="暂无报告模板" description="创建网页模板用于质检/采购/发货/验收报告" action-label="新建模板" @action="openCreate" />
      <NDataTable v-else :columns="columns" :data="data" :loading="loading" striped />
    </div>
    <NModal v-model:show="showEditor" preset="card" :title="editorTitle" style="max-width: 960px">
      <NForm label-placement="top">
        <NSpace :wrap="true">
          <NFormItem label="模板编码" style="min-width: 180px"><NInput v-model:value="form.template_code" /></NFormItem>
          <NFormItem label="模板名称" style="min-width: 200px"><NInput v-model:value="form.template_name" /></NFormItem>
          <NFormItem label="关联实体" style="min-width: 160px"><NSelect v-model:value="form.entity_type" :options="entityOptions" /></NFormItem>
        </NSpace>
      </NForm>
      <NTabs type="line" style="margin-top: 12px">
        <NTabPane name="edit" tab="模板编辑">
          <NInput v-model:value="form.content" type="textarea" :rows="16" placeholder="网页模板内容（支持模板变量）" />
        </NTabPane>
        <NTabPane name="preview" tab="实时预览">
          <NButton :loading="previewLoading" @click="onPreview">渲染预览</NButton>
          <iframe v-if="previewHtml" class="preview-frame" :srcdoc="previewHtml" />
          <p v-else class="hint text-hint">点击「渲染预览」查看模板效果</p>
        </NTabPane>
      </NTabs>
      <template #footer>
        <NSpace justify="end">
          <NButton @click="showEditor = false">取消</NButton>
          <NButton type="primary" @click="submit">保存</NButton>
        </NSpace>
      </template>
    </NModal>
  </div>
</template>

<style scoped>
/* 样式见全局 styles/page.css */
</style>
