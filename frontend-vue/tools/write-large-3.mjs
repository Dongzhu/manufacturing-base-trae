import fs from 'node:fs'
import path from 'node:path'
import { fileURLToPath } from 'node:url'

const root = path.join(path.dirname(fileURLToPath(import.meta.url)), '..', 'src', 'views')

function w(rel, content) {
  fs.writeFileSync(path.join(root, rel), content, 'utf8')
  if (fs.readFileSync(path.join(root, rel), 'utf8').includes('????')) throw new Error(rel)
  console.log('OK', rel)
}

w('quality/QualityTemplateListView.vue', `<script setup lang="ts">
import { ref, onMounted, h } from 'vue'
import { NDataTable, NButton, NModal, NForm, NFormItem, NInput, NSelect, NTabs, NTabPane, useMessage } from 'naive-ui'
import { listTemplates, createQualityTemplate, updateQualityTemplate, type QualityTemplate, type SchemaField } from '@/api/quality'
import SchemaFieldEditor from '@/components/SchemaFieldEditor.vue'
import DynamicSchemaForm from '@/components/DynamicSchemaForm.vue'
const message = useMessage(); const loading = ref(false); const data = ref<QualityTemplate[]>([]); const showEditor = ref(false); const editingId = ref<string | null>(null); const previewValues = ref<Record<string, unknown>>({})
const form = ref({ template_code: '', template_name: '', template_type: 'IQC', fields: [] as SchemaField[] })
const columns = [
  { title: '编码', key: 'template_code', width: 120 }, { title: '名称', key: 'template_name', minWidth: 160 }, { title: '类型', key: 'template_type', width: 80 },
  { title: '字段数', key: 'fields', width: 80, render: (r: QualityTemplate) => { const def = typeof r.schema_definition === 'object' ? r.schema_definition : null; return def?.fields?.length ?? 0 } },
  { title: '默认', key: 'is_default', width: 70, render: (r: QualityTemplate) => (r.is_default ? '是' : '—') },
  { title: '操作', key: 'actions', width: 80, render: (r: QualityTemplate) => h(NButton, { quaternary: true, type: 'primary', onClick: () => openEdit(r) }, () => '编辑') },
]
function parseFields(tpl?: QualityTemplate): SchemaField[] { if (!tpl?.schema_definition) return []; const def = typeof tpl.schema_definition === 'object' ? tpl.schema_definition : JSON.parse(tpl.schema_definition as string); return def?.fields ?? [] }
async function load() { loading.value = true; try { data.value = (await listTemplates()).data } catch (e) { message.error(e instanceof Error ? e.message : '加载失败') } finally { loading.value = false } }
function openCreate() { editingId.value = null; form.value = { template_code: '', template_name: '', template_type: 'IQC', fields: [{ key: 'dimension', type: 'number', label: '关键尺寸(mm)', required: true, min: 9.8, max: 10.2 }, { key: 'appearance', type: 'select', label: '外观', required: true, options: ['合格', '不合格'] }] }; previewValues.value = {}; showEditor.value = true }
function openEdit(t: QualityTemplate) { editingId.value = t.id; form.value = { template_code: t.template_code, template_name: t.template_name, template_type: t.template_type, fields: parseFields(t) }; previewValues.value = {}; showEditor.value = true }
async function submit() { if (!form.value.template_code || !form.value.template_name) return message.warning('请填写编码和名称'); if (!form.value.fields.length) return message.warning('请至少添加一个字段'); const payload = { template_code: form.value.template_code, template_name: form.value.template_name, template_type: form.value.template_type, is_default: false, schema_definition: { fields: form.value.fields } }; try { if (editingId.value) await updateQualityTemplate(editingId.value, payload); else await createQualityTemplate(payload); message.success('模板已保存'); showEditor.value = false; load() } catch (e) { message.error(e instanceof Error ? e.message : '保存失败') } }
onMounted(load)
</script>
<template>
  <div class="page"><header class="page-header page-header--top"><div><h2>📐 质检模板</h2><p class="subtitle">多字段 Schema 设计 · 驱动动态表单与报告自动生成</p></div><NButton type="primary" @click="openCreate">新建模板</NButton></header>
  <div class="glass-card table-wrap"><NDataTable :columns="columns" :data="data" :loading="loading" striped /></div>
  <NModal v-model:show="showEditor" preset="card" :title="editingId ? '编辑质检模板' : '新建质检模板'" style="max-width: 720px"><NForm label-placement="top"><NFormItem label="模板编码"><NInput v-model:value="form.template_code" /></NFormItem><NFormItem label="模板名称"><NInput v-model:value="form.template_name" /></NFormItem><NFormItem label="检验类型"><NSelect v-model:value="form.template_type" :options="['IQC','IPQC','FQC','OQC'].map(v => ({label:v,value:v}))" /></NFormItem></NForm><NTabs type="line" style="margin-top: 8px"><NTabPane name="fields" tab="字段设计"><SchemaFieldEditor v-model:fields="form.fields" /></NTabPane><NTabPane name="preview" tab="表单预览"><DynamicSchemaForm :schema="{ fields: form.fields }" v-model="previewValues" /></NTabPane></NTabs><template #footer><NButton @click="showEditor = false">取消</NButton><NButton type="primary" @click="submit">保存</NButton></template></NModal></div>
</template>
<style scoped>/* 布局样式见 styles/page.css */</style>`)

w('templates/CustomTemplateListView.vue', `<script setup lang="ts">
import { ref, onMounted, computed, h } from 'vue'
import { NDataTable, NButton, NModal, NForm, NFormItem, NInput, NSelect, NSpace, NTabPane, NTabs, useMessage } from 'naive-ui'
import { listCustomTemplates, createCustomTemplate, updateCustomTemplate, renderTemplate, type CustomTemplate } from '@/api/templates'
const message = useMessage(); const loading = ref(false); const data = ref<CustomTemplate[]>([]); const showEditor = ref(false); const editingId = ref<string | null>(null); const previewHtml = ref(''); const previewLoading = ref(false)
const defaultHtml = '<!DOCTYPE html><html lang="zh-CN"><head><meta charset="utf-8"><title>{{.InspectionNo}} 检验报告</title></head><body><h1>质量检验报告</h1><p>单号：{{.InspectionNo}}</p></body></html>'
const form = ref({ template_code: '', template_name: '', entity_type: 'quality_report', template_type: 'html', content: defaultHtml, is_default: false })
const entityOptions = [{ label: '质检报告', value: 'quality_report' }, { label: '采购单', value: 'purchase_order' }, { label: '发货单', value: 'shipment' }]
const columns = [{ title: '编码', key: 'template_code', width: 120 }, { title: '名称', key: 'template_name', minWidth: 160 }, { title: '实体', key: 'entity_type', width: 120 }, { title: '版本', key: 'version', width: 70 }, { title: '默认', key: 'is_default', width: 70, render: (r: CustomTemplate) => (r.is_default ? '是' : '—') }, { title: '操作', key: 'actions', width: 140, render: (r: CustomTemplate) => h(NButton, { quaternary: true, type: 'primary', onClick: () => openEdit(r) }, () => '编辑') }]
const editorTitle = computed(() => (editingId.value ? '编辑报告模板' : '新建报告模板'))
async function load() { loading.value = true; try { data.value = (await listCustomTemplates()).data } catch (e) { message.error(e instanceof Error ? e.message : '加载失败') } finally { loading.value = false } }
function openCreate() { editingId.value = null; form.value = { template_code: \`RPT-\${Date.now().toString(36).toUpperCase()}\`, template_name: '', entity_type: 'quality_report', template_type: 'html', content: defaultHtml, is_default: false }; previewHtml.value = ''; showEditor.value = true }
function openEdit(t: CustomTemplate) { editingId.value = t.id; form.value = { template_code: t.template_code, template_name: t.template_name, entity_type: t.entity_type, template_type: t.template_type, content: t.content, is_default: t.is_default }; previewHtml.value = ''; showEditor.value = true }
async function onPreview() { previewLoading.value = true; try { previewHtml.value = (await renderTemplate(form.value.entity_type, { InspectionNo: 'QC-2026-001', InspectionType: 'IQC', Result: '合格', ResultCode: 'pass', GeneratedAt: new Date().toLocaleString(), Measurements: { dimension: 10.01, appearance: '合格' } })).data.html } catch (e) { message.error(e instanceof Error ? e.message : '预览失败') } finally { previewLoading.value = false } }
async function submit() { if (!form.value.template_code || !form.value.template_name) return message.warning('请填写编码和名称'); try { if (editingId.value) await updateCustomTemplate(editingId.value, form.value); else await createCustomTemplate(form.value); message.success('模板已保存'); showEditor.value = false; load() } catch (e) { message.error(e instanceof Error ? e.message : '保存失败') } }
onMounted(load)
</script>
<template>
  <div class="page"><header class="page-header page-header--top"><div><h2>📄 报告模板</h2><p class="subtitle">HTML 模板设计 · Go template 语法 · 实时预览与 PDF 导出</p></div><NButton type="primary" @click="openCreate">新建模板</NButton></header>
  <div class="glass-card table-wrap"><NDataTable :columns="columns" :data="data" :loading="loading" striped /></div>
  <NModal v-model:show="showEditor" preset="card" :title="editorTitle" style="max-width: 960px"><NForm label-placement="top"><NSpace :wrap="true"><NFormItem label="模板编码" style="min-width: 180px"><NInput v-model:value="form.template_code" /></NFormItem><NFormItem label="模板名称" style="min-width: 200px"><NInput v-model:value="form.template_name" /></NFormItem><NFormItem label="关联实体" style="min-width: 160px"><NSelect v-model:value="form.entity_type" :options="entityOptions" /></NFormItem></NSpace></NForm><NTabs type="line" style="margin-top: 12px"><NTabPane name="edit" tab="HTML 编辑"><NInput v-model:value="form.content" type="textarea" :rows="16" placeholder="Go HTML 模板内容" /></NTabPane><NTabPane name="preview" tab="实时预览"><NButton :loading="previewLoading" @click="onPreview">刷新预览</NButton><iframe v-if="previewHtml" class="preview-frame" :srcdoc="previewHtml" /><p v-else class="hint text-hint">点击「刷新预览」查看渲染效果</p></NTabPane></NTabs><template #footer><NSpace justify="end"><NButton @click="showEditor = false">取消</NButton><NButton type="primary" @click="submit">保存</NButton></NSpace></template></NModal></div>
</template>
<style scoped>/* 布局样式见 styles/page.css */</style>`)
