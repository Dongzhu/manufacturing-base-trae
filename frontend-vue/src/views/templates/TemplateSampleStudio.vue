<script setup lang="ts">
/**
 * TemplateSampleStudio
 * --------------------------------------------------------
 * 模板样例工作台 - 100% 闭环的"编辑/微调"主控面板
 *
 * 功能:
 *   1. 样例列表 + 筛选(模板/状态/来源/关键字)
 *   2. 编辑: 完整字段 + 绑定 + 模板覆盖
 *   3. 微调: 局部覆盖(content/css/style/variable) 快速保存
 *   4. 自定义字段: 增删改 + 排序 + 公式/聚合
 *   5. 数据源绑定: 选择数据源 + 路径提取 + 转换
 *   6. 实时预览: 数据绑定 → HTML 渲染
 *   7. 修订历史: 查看 diff / 回滚到任意版本
 */
import { ref, computed, onMounted, watch, h } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import {
  NLayout, NLayoutContent, NLayoutSider,
  NSpace, NButton, NInput, NSelect, NTag, NEmpty,
  NDataTable, NForm, NFormItem, NSwitch,
  NDivider, NPopconfirm, useMessage, NSpin, NTabs, NTabPane,
  NText, NDrawer, NDrawerContent, NTimeline, NTimelineItem,
  NCard, NGrid, NGi,
  type DataTableColumns, type SelectOption,
} from 'naive-ui'
import {
  listTemplateSamples, getTemplateSample, createTemplateSample, updateTemplateSample,
  microAdjustTemplateSample, deleteTemplateSample, cloneTemplateSample,
  publishTemplateSample,
  listSampleFields, addSampleField, updateSampleField, deleteSampleField,
  listSampleBindings, resolveSampleBindings, previewSample,
  listSampleRevisions, rollbackSample,
  listTemplateDataSources,
  FIELD_TYPES,
  type TemplateSample, type FieldInput, type FieldType,
  type TemplateField, type TemplateFieldBinding, type BindingInput,
  type SampleInput, type SampleListFilter, type SampleRevision,
} from '@/api/template-samples'
import { useBreakpoints } from '@/composables/useBreakpoints'
import PageHeader from '@/components/PageHeader.vue'

const message = useMessage()
const route = useRoute()
const router = useRouter()
const { isMobile } = useBreakpoints()

const filter = ref<SampleListFilter>({
  template_id: '',
  status: undefined,
  source: undefined,
  search: '',
  page: 1,
  page_size: 20,
})
const statusOptions: SelectOption[] = [
  { label: '草稿', value: 'draft' },
  { label: '已发布', value: 'active' },
  { label: '已归档', value: 'archived' },
]
const sourceOptions: SelectOption[] = [
  { label: '预设', value: 'preset' },
  { label: '自定义', value: 'custom' },
  { label: '导入', value: 'imported' },
]
const loading = ref(false)
const list = ref<TemplateSample[]>([])
const total = ref(0)

const stats = computed(() => {
  const totalCount = total.value
  const draftCount = list.value.filter(s => s.status === 'draft').length
  const activeCount = list.value.filter(s => s.status === 'active').length
  const presetCount = list.value.filter(s => s.source === 'preset').length
  return { totalCount, draftCount, activeCount, presetCount }
})

async function fetchList() {
  loading.value = true
  try {
    const r = await listTemplateSamples(filter.value)
    list.value = r.items
    total.value = r.total
  } catch (e: any) {
    message.error(e?.message || '加载失败')
  } finally {
    loading.value = false
  }
}

onMounted(() => {
  const tid = route.query.template_id as string | undefined
  if (tid) filter.value.template_id = tid
  fetchList()
})

const editorOpen = ref(false)
const editorMode = ref<'create' | 'edit' | 'micro'>('create')
const editorSaving = ref(false)
const current = ref<TemplateSample | null>(null)

const form = ref<SampleInput>({
  template_id: '',
  binding_id: null,
  sample_code: '',
  sample_name: '',
  description: '',
  content_override: '',
  css_override: '',
  style_override: {},
  variable_override: {},
  status: 'draft',
  source: 'custom',
  source_ref: null,
  fields: [],
  bindings: [],
})

const microForm = ref({
  content_override: '',
  css_override: '',
  reason: '',
})

const editorTab = ref<'basic' | 'fields' | 'bindings' | 'preview' | 'revisions'>('basic')
const previewHtml = ref('')
const previewLoading = ref(false)
const previewParamsJson = ref('{}')

function openCreate() {
  form.value = {
    template_id: filter.value.template_id || '',
    binding_id: null,
    sample_code: '',
    sample_name: '',
    description: '',
    content_override: '',
    css_override: '',
    style_override: {},
    variable_override: {},
    status: 'draft',
    source: 'custom',
    source_ref: null,
    fields: [],
    bindings: [],
  }
  editorMode.value = 'create'
  current.value = null
  editorTab.value = 'basic'
  editorOpen.value = true
}

async function openEdit(s: TemplateSample) {
  loading.value = true
  try {
    const detail = await getTemplateSample(s.id)
    current.value = detail
    form.value = {
      template_id: detail.template_id,
      binding_id: detail.binding_id ?? null,
      sample_code: detail.sample_code,
      sample_name: detail.sample_name,
      description: detail.description ?? '',
      content_override: detail.content_override ?? '',
      css_override: detail.css_override ?? '',
      style_override: detail.style_override ?? {},
      variable_override: detail.variable_override ?? {},
      status: detail.status,
      source: detail.source,
      source_ref: detail.source_ref ?? null,
      fields: (detail.fields ?? []).map(toFieldInput),
      bindings: (detail.bindings ?? []).map(toBindingInput),
    }
    editorMode.value = 'edit'
    editorTab.value = 'basic'
    editorOpen.value = true
  } catch (e: any) {
    message.error(e?.message || '打开失败')
  } finally {
    loading.value = false
  }
}

function openMicroAdjust(s: TemplateSample) {
  current.value = s
  microForm.value = {
    content_override: s.content_override ?? '',
    css_override: s.css_override ?? '',
    reason: '',
  }
  editorMode.value = 'micro'
  editorOpen.value = true
}

function toFieldInput(f: TemplateField): FieldInput {
  return {
    field_key: f.field_key,
    field_label: f.field_label,
    field_type: f.field_type,
    field_group: f.field_group,
    required: f.required,
    default_value: f.default_value,
    options: f.options,
    formula: f.formula,
    aggregate_source: f.aggregate_source,
    sort_order: f.sort_order,
    description: f.description,
  }
}

function toBindingInput(b: TemplateFieldBinding): BindingInput {
  return {
    field_key: b.field_key,
    data_source_id: b.data_source_id,
    source_path: b.source_path,
    parameters: b.parameters,
    transform: b.transform,
    fallback_value: b.fallback_value,
    sort_order: b.sort_order,
  }
}

async function saveEditor() {
  if (!form.value.sample_code || !form.value.sample_name || !form.value.template_id) {
    message.error('请填写 模板ID、样例编码、样例名称')
    return
  }
  editorSaving.value = true
  try {
    if (editorMode.value === 'create') {
      await createTemplateSample(form.value)
      message.success('已创建')
    } else if (editorMode.value === 'edit' && current.value) {
      await updateTemplateSample(current.value.id, form.value)
      message.success('已保存')
    }
    editorOpen.value = false
    fetchList()
  } catch (e: any) {
    message.error(e?.message || '保存失败')
  } finally {
    editorSaving.value = false
  }
}

async function saveMicroAdjust() {
  if (!current.value) return
  editorSaving.value = true
  try {
    await microAdjustTemplateSample(current.value.id, {
      content_override: microForm.value.content_override,
      css_override: microForm.value.css_override,
      reason: microForm.value.reason,
    })
    message.success('已微调')
    editorOpen.value = false
    fetchList()
  } catch (e: any) {
    message.error(e?.message || '保存失败')
  } finally {
    editorSaving.value = false
  }
}

async function doClone(s: TemplateSample) {
  const newCode = `${s.sample_code}_copy`
  const newName = `${s.sample_name} (副本)`
  try {
    await cloneTemplateSample(s.id, { sample_code: newCode, sample_name: newName })
    message.success('已克隆')
    fetchList()
  } catch (e: any) {
    message.error(e?.message || '克隆失败')
  }
}

async function doPublish(s: TemplateSample) {
  try {
    await publishTemplateSample(s.id)
    message.success('已发布')
    fetchList()
  } catch (e: any) {
    message.error(e?.message || '发布失败')
  }
}

async function doDelete(s: TemplateSample) {
  try {
    await deleteTemplateSample(s.id)
    message.success('已删除')
    fetchList()
  } catch (e: any) {
    message.error(e?.message || '删除失败')
  }
}

const fieldRows = ref<TemplateField[]>([])

async function loadFields() {
  if (!current.value) return
  try {
    fieldRows.value = await listSampleFields(current.value.id)
  } catch (e: any) {
    message.error(e?.message || '加载字段失败')
  }
}

watch(editorTab, (v) => {
  if (v === 'fields' && current.value) loadFields()
  if (v === 'bindings' && current.value) loadBindings()
  if (v === 'revisions' && current.value) loadRevisions()
})

function addFieldRow() {
  fieldRows.value.push({
    id: '',
    sample_id: current.value?.id ?? '',
    field_key: '',
    field_label: '',
    field_type: 'string' as FieldType,
    field_group: '',
    required: false,
    default_value: undefined,
    sort_order: fieldRows.value.length + 1,
  })
}

async function saveField(row: TemplateField) {
  if (!current.value) return
  if (!row.field_key || !row.field_label) {
    message.error('字段键和标签必填')
    return
  }
  try {
    if (row.id) {
      await updateSampleField(current.value.id, row.id, toFieldInput(row))
      message.success('字段已更新')
    } else {
      await addSampleField(current.value.id, toFieldInput(row))
      message.success('字段已新增')
    }
    await loadFields()
  } catch (e: any) {
    message.error(e?.message || '保存字段失败')
  }
}

async function removeField(row: TemplateField) {
  if (!current.value || !row.id) {
    fieldRows.value = fieldRows.value.filter((r) => r !== row)
    return
  }
  try {
    await deleteSampleField(current.value.id, row.id)
    message.success('字段已删除')
    await loadFields()
  } catch (e: any) {
    message.error(e?.message || '删除字段失败')
  }
}

const fieldColumns = computed<DataTableColumns<TemplateField>>(() => [
  { title: '顺序', key: 'sort_order', width: 64 },
  { title: '字段键', key: 'field_key', width: 140, render: (r) => h(NInput, { value: r.field_key, size: 'small', onUpdateValue: (v) => (r.field_key = v) }) },
  { title: '显示名', key: 'field_label', width: 140, render: (r) => h(NInput, { value: r.field_label, size: 'small', onUpdateValue: (v) => (r.field_label = v) }) },
  {
    title: '类型', key: 'field_type', width: 110,
    render: (r) => h(NSelect, {
      value: r.field_type, size: 'small', options: FIELD_TYPES, clearable: false,
      onUpdateValue: (v: FieldType) => (r.field_type = v),
    }),
  },
  {
    title: '必填', key: 'required', width: 60,
    render: (r) => h(NSwitch, { value: r.required, size: 'small', onUpdateValue: (v) => (r.required = v) }),
  },
  { title: '公式/聚合', key: 'formula', render: (r) => h(NInput, { value: r.formula ?? r.aggregate_source ?? '', size: 'small', placeholder: r.field_type === 'formula' ? '{{.a}}+{{.b}}' : 'data_source_code', onUpdateValue: (v) => (r.formula = v) }) },
  { title: '说明', key: 'description', render: (r) => h(NInput, { value: r.description ?? '', size: 'small', onUpdateValue: (v) => (r.description = v) }) },
  {
    title: '操作', key: 'op', width: 130, fixed: 'right',
    render: (r) => h(NSpace, { size: 4 }, () => [
      h(NButton, { size: 'tiny', type: 'primary', onClick: () => saveField(r) }, () => '保存'),
      h(NPopconfirm, { onPositiveClick: () => removeField(r) }, {
        trigger: () => h(NButton, { size: 'tiny', type: 'error', ghost: true }, () => '删除'),
        default: () => '确认删除？',
      }),
    ]),
  },
])

const bindingRows = ref<TemplateFieldBinding[]>([])
const dataSourceOptions = ref<{ label: string; value: string }[]>([])

async function loadBindings() {
  if (!current.value) return
  try {
    bindingRows.value = await listSampleBindings(current.value.id)
  } catch (e: any) {
    message.error(e?.message || '加载绑定失败')
  }
}

async function loadDataSources() {
  try {
    const list = await listTemplateDataSources({ enabled: true })
    dataSourceOptions.value = list.map((d) => ({ label: `${d.source_name} (${d.source_code})`, value: d.id }))
  } catch {
    // silent
  }
}

function addBindingRow() {
  bindingRows.value.push({
    id: '',
    sample_id: current.value?.id ?? '',
    field_key: '',
    data_source_id: dataSourceOptions.value[0]?.value ?? '',
    source_path: '',
    transform: '',
    sort_order: bindingRows.value.length + 1,
  })
}

async function saveBinding(row: TemplateFieldBinding) {
  if (!current.value) return
  if (!row.field_key || !row.data_source_id) {
    message.error('请填写 字段键 + 数据源')
    return
  }
  try {
    const payload: SampleInput = {
      template_id: current.value.template_id,
      binding_id: current.value.binding_id ?? null,
      sample_code: current.value.sample_code,
      sample_name: current.value.sample_name,
      description: current.value.description ?? '',
      content_override: current.value.content_override ?? '',
      css_override: current.value.css_override ?? '',
      style_override: current.value.style_override ?? {},
      variable_override: current.value.variable_override ?? {},
      status: current.value.status,
      source: current.value.source,
      source_ref: current.value.source_ref ?? null,
      fields: (fieldRows.value.length ? fieldRows.value : (current.value.fields ?? [])).map(toFieldInput),
      bindings: bindingRows.value.map(toBindingInput),
    }
    await updateTemplateSample(current.value.id, payload)
    message.success('绑定已更新')
  } catch (e: any) {
    message.error(e?.message || '保存绑定失败')
  }
}

async function removeBinding(row: TemplateFieldBinding) {
  bindingRows.value = bindingRows.value.filter((r) => r !== row)
  if (current.value) await saveBinding(row)
}

const bindingColumns = computed<DataTableColumns<TemplateFieldBinding>>(() => [
  { title: '顺序', key: 'sort_order', width: 64 },
  {
    title: '字段键', key: 'field_key', width: 140,
    render: (r) => h(NInput, { value: r.field_key, size: 'small', onUpdateValue: (v) => (r.field_key = v) }),
  },
  {
    title: '数据源', key: 'data_source_id', width: 220,
    render: (r) => h(NSelect, {
      value: r.data_source_id, size: 'small', options: dataSourceOptions.value, clearable: false,
      onUpdateValue: (v) => (r.data_source_id = v),
    }),
  },
  { title: '路径', key: 'source_path', width: 160, render: (r) => h(NInput, { value: r.source_path ?? '', size: 'small', placeholder: 'a.b.0', onUpdateValue: (v) => (r.source_path = v) }) },
  { title: '转换', key: 'transform', width: 160, render: (r) => h(NInput, { value: r.transform ?? '', size: 'small', placeholder: 'toUpper()/toFixed()', onUpdateValue: (v) => (r.transform = v) }) },
  {
    title: '操作', key: 'op', width: 130, fixed: 'right',
    render: (r) => h(NSpace, { size: 4 }, () => [
      h(NButton, { size: 'tiny', type: 'primary', onClick: () => saveBinding(r) }, () => '保存'),
      h(NButton, { size: 'tiny', type: 'error', ghost: true, onClick: () => removeBinding(r) }, () => '删除'),
    ]),
  },
])

async function doPreview() {
  if (!current.value) return
  previewLoading.value = true
  try {
    const params = JSON.parse(previewParamsJson.value || '{}')
    const r = await previewSample(current.value.id, params)
    previewHtml.value = r
  } catch (e: any) {
    message.error(e?.message || '预览失败')
  } finally {
    previewLoading.value = false
  }
}

async function doResolve() {
  if (!current.value) return
  try {
    const params = JSON.parse(previewParamsJson.value || '{}')
    const r = await resolveSampleBindings(current.value.id, params)
    message.info('解析结果: ' + JSON.stringify(r.values))
  } catch (e: any) {
    message.error(e?.message || '解析失败')
  }
}

const revisions = ref<SampleRevision[]>([])

async function loadRevisions() {
  if (!current.value) return
  try {
    revisions.value = await listSampleRevisions(current.value.id)
  } catch (e: any) {
    message.error(e?.message || '加载修订失败')
  }
}

async function doRollback(rev: SampleRevision) {
  if (!current.value) return
  try {
    await rollbackSample(current.value.id, rev.revision)
    message.success(`已回滚到版本 ${rev.revision}`)
    await openEdit(current.value)
  } catch (e: any) {
    message.error(e?.message || '回滚失败')
  }
}

const columns = computed<DataTableColumns<TemplateSample>>(() => [
  { title: '编码', key: 'sample_code', width: 160 },
  { title: '名称', key: 'sample_name', width: 200 },
  { title: '模板', key: 'template_id', width: 160, ellipsis: { tooltip: true } },
  {
    title: '状态', key: 'status', width: 100,
    render: (r) => h(NTag, {
      type: r.status === 'active' ? 'success' : r.status === 'archived' ? 'default' : 'info', size: 'small',
    }, () => r.status),
  },
  {
    title: '来源', key: 'source', width: 90,
    render: (r) => h(NTag, { size: 'small', type: r.source === 'preset' ? 'warning' : 'default' }, () => r.source),
  },
  { title: '版本', key: 'version', width: 64 },
  { title: '更新时间', key: 'updated_at', width: 160 },
  {
    title: '操作', key: 'op', width: 280, fixed: 'right',
    render: (r) => h(NSpace, { size: 4 }, () => [
      h(NButton, { size: 'tiny', type: 'primary', onClick: () => openEdit(r) }, () => '编辑'),
      h(NButton, { size: 'tiny', onClick: () => openMicroAdjust(r) }, () => '微调'),
      h(NButton, { size: 'tiny', onClick: () => doClone(r) }, () => '克隆'),
      h(NButton, { size: 'tiny', type: 'info', ghost: true, onClick: () => doPublish(r) }, () => '发布'),
      h(NPopconfirm, { onPositiveClick: () => doDelete(r) }, {
        trigger: () => h(NButton, { size: 'tiny', type: 'error', ghost: true }, () => '删除'),
        default: () => '确认删除该样例？',
      }),
    ]),
  },
])

loadDataSources()
</script>

<template>
  <div class="page">
    <PageHeader
      title="模板样例工作室"
      subtitle="样例编辑、微调、自定义字段、数据源绑定、实时预览、修订历史 - 100% 闭环工作台"
    >
      <template #actions>
        <NButton @click="router.push({ name: 'template-data-sources' })">管理数据源</NButton>
        <NButton @click="router.push({ name: 'custom-templates' })">报告模板</NButton>
        <NButton @click="router.push({ name: 'signature-manage' })">签章管理</NButton>
        <NButton type="primary" @click="openCreate">
          <template #icon>
            <span>+</span>
          </template>
          新建样例
        </NButton>
      </template>
    </PageHeader>

    <NSpin :show="loading">
      <NGrid :cols="4" :x-gap="12" :y-gap="12" class="dashboard-kpi-grid" responsive="screen" item-responsive>
        <NGi span="4 m:2 l:1">
          <NCard class="kpi-card glass-card" :bordered="false">
            <div class="kpi-title">样例总数</div>
            <div class="kpi-value">{{ stats.totalCount }}</div>
            <div class="kpi-trend">全部模板样例</div>
          </NCard>
        </NGi>
        <NGi span="4 m:2 l:1">
          <NCard class="kpi-card glass-card" :bordered="false">
            <div class="kpi-title">草稿</div>
            <div class="kpi-value" style="color: var(--color-info)">{{ stats.draftCount }}</div>
            <div class="kpi-trend">待编辑完善</div>
          </NCard>
        </NGi>
        <NGi span="4 m:2 l:1">
          <NCard class="kpi-card glass-card" :bordered="false">
            <div class="kpi-title">已发布</div>
            <div class="kpi-value" style="color: var(--color-success)">{{ stats.activeCount }}</div>
            <div class="kpi-trend">生产可用</div>
          </NCard>
        </NGi>
        <NGi span="4 m:2 l:1">
          <NCard class="kpi-card glass-card" :bordered="false">
            <div class="kpi-title">预设样例</div>
            <div class="kpi-value" style="color: var(--color-warning)">{{ stats.presetCount }}</div>
            <div class="kpi-trend">系统内置样例</div>
          </NCard>
        </NGi>
      </NGrid>

      <NLayout has-sider class="studio-layout glass-card mt-section" :bordered="false">
        <NLayoutSider
          bordered
          :width="isMobile ? 200 : 240"
          :collapsed-width="isMobile ? 0 : 64"
          show-trigger
          collapse-mode="width"
          content-style="padding: 12px"
          role="navigation"
          aria-label="样例筛选侧栏"
          class="studio-sider"
        >
          <NSpace vertical>
            <NText depth="2" class="sider-title">筛选条件</NText>
            <NInput v-model:value="filter.search" placeholder="搜索 编码/名称/描述" clearable size="small" @keyup.enter="fetchList" />
            <NInput v-model:value="filter.template_id" placeholder="模板ID" clearable size="small" />
            <NSelect v-model:value="filter.status" :options="statusOptions" placeholder="状态" clearable size="small" />
            <NSelect v-model:value="filter.source" :options="sourceOptions" placeholder="来源" clearable size="small" />
            <NButton type="primary" block size="small" @click="fetchList">查询</NButton>
            <NButton block size="small" @click="() => { filter.search = ''; filter.template_id = ''; filter.status = undefined; filter.source = undefined; fetchList() }">重置</NButton>
            <NDivider style="margin: 8px 0" />
            <NText depth="2" class="sider-title">快捷入口</NText>
            <NButton block size="small" @click="router.push({ name: 'template-data-sources' })">数据源管理</NButton>
            <NButton block size="small" @click="router.push({ name: 'custom-templates' })">报告模板</NButton>
            <NButton block size="small" @click="router.push({ name: 'signature-manage' })">签章管理</NButton>
          </NSpace>
        </NLayoutSider>

        <NLayoutContent content-style="padding: 16px" class="studio-content">
          <NDataTable
            :columns="columns"
            :data="list"
            :bordered="false"
            :pagination="{
              page: filter.page ?? 1,
              pageSize: filter.page_size ?? 20,
              itemCount: total,
              showSizePicker: true,
              pageSizes: [10, 20, 50, 100],
              onChange: (p: number) => { filter.page = p; fetchList() },
              onUpdatePageSize: (ps: number) => { filter.page = 1; filter.page_size = ps; fetchList() },
            }"
          />
        </NLayoutContent>
      </NLayout>
    </NSpin>

    <NDrawer v-model:show="editorOpen" :width="isMobile ? '100%' : 960" placement="right" aria-label="样例编辑器">
      <NDrawerContent
        :title="editorMode === 'create' ? '新建样例' : editorMode === 'micro' ? '快速微调' : '编辑样例'"
        closable
      >
        <NForm v-if="editorMode === 'micro'" label-placement="top">
          <NFormItem label="Content 覆盖 (HTML)">
            <NInput v-model:value="microForm.content_override" type="textarea" :rows="10" placeholder="完整 HTML 模板，可使用 {{ .FieldKey }}" />
          </NFormItem>
          <NFormItem label="CSS 覆盖">
            <NInput v-model:value="microForm.css_override" type="textarea" :rows="4" />
          </NFormItem>
          <NFormItem label="变更原因">
            <NInput v-model:value="microForm.reason" placeholder="例如：修正排版 / 调整字段顺序" />
          </NFormItem>
          <div class="modal-footer-actions">
            <NButton type="primary" :loading="editorSaving" @click="saveMicroAdjust">保存微调</NButton>
            <NButton @click="editorOpen = false">取消</NButton>
          </div>
        </NForm>

        <NTabs v-else v-model:value="editorTab" type="line" animated>
          <NTabPane name="basic" tab="基础信息">
            <NForm label-placement="top">
              <NSpace vertical>
                <NFormItem label="模板ID" required>
                  <NInput v-model:value="form.template_id" placeholder="例如: tmpl_quality_report" :disabled="editorMode === 'edit'" />
                </NFormItem>
                <NFormItem label="样例编码" required>
                  <NInput v-model:value="form.sample_code" placeholder="例如: quality_report_sample_v1" />
                </NFormItem>
                <NFormItem label="样例名称" required>
                  <NInput v-model:value="form.sample_name" placeholder="质量检验报告 - 标准样例" />
                </NFormItem>
                <NFormItem label="说明">
                  <NInput v-model:value="form.description" type="textarea" :rows="2" />
                </NFormItem>
                <NSpace :wrap="isMobile">
                  <NFormItem label="状态">
                    <NSelect v-model:value="form.status" :options="statusOptions" style="width: 140px" />
                  </NFormItem>
                  <NFormItem label="来源">
                    <NSelect v-model:value="form.source" :options="sourceOptions" style="width: 140px" />
                  </NFormItem>
                </NSpace>
                <NFormItem label="Content 覆盖 (HTML)">
                  <NInput v-model:value="form.content_override" type="textarea" :rows="8" placeholder="完整 HTML 内容，支持 {{ .FieldKey }} 占位" />
                </NFormItem>
                <NFormItem label="CSS 覆盖">
                  <NInput v-model:value="form.css_override" type="textarea" :rows="3" />
                </NFormItem>
                <div class="modal-footer-actions">
                  <NButton type="primary" :loading="editorSaving" @click="saveEditor">保存</NButton>
                  <NButton @click="editorOpen = false">取消</NButton>
                </div>
              </NSpace>
            </NForm>
          </NTabPane>

          <NTabPane name="fields" tab="自定义字段">
            <NSpace vertical>
              <NSpace :wrap="isMobile">
                <NButton type="primary" size="small" @click="addFieldRow">+ 新增字段</NButton>
                <NText depth="3">支持 8 种类型: {{ FIELD_TYPES.map(f => f.value).join(' / ') }}</NText>
              </NSpace>
              <NDataTable :columns="fieldColumns" :data="fieldRows" :bordered="false" size="small" />
            </NSpace>
          </NTabPane>

          <NTabPane name="bindings" tab="数据源绑定">
            <NSpace vertical>
              <NSpace :wrap="isMobile">
                <NButton type="primary" size="small" @click="addBindingRow">+ 新增绑定</NButton>
                <NText depth="3">路径语法: a.b.0.c | 转换: toUpper/toLower/toString/toNumber/toFixed(n)</NText>
              </NSpace>
              <NDataTable :columns="bindingColumns" :data="bindingRows" :bordered="false" size="small" />
            </NSpace>
          </NTabPane>

          <NTabPane name="preview" tab="实时预览">
            <NSpace vertical>
              <NFormItem label="预览参数 (JSON)">
                <NInput v-model:value="previewParamsJson" type="textarea" :rows="4" />
              </NFormItem>
              <NSpace :wrap="isMobile">
                <NButton type="primary" :loading="previewLoading" @click="doPreview">渲染预览</NButton>
                <NButton @click="doResolve">解析绑定</NButton>
                <NTag v-if="previewHtml" type="success" size="small">预览已生成</NTag>
              </NSpace>
              <NSpin :show="previewLoading">
                <div v-if="previewHtml" class="preview-container">
                  <div class="preview-frame" v-html="previewHtml"></div>
                </div>
                <NEmpty v-else description="点击渲染预览" />
              </NSpin>
            </NSpace>
          </NTabPane>

          <NTabPane name="revisions" tab="修订历史">
            <NTimeline>
              <NTimelineItem v-for="rev in revisions" :key="rev.id"
                :type="rev.change_type === 'rollback' ? 'warning' : 'default'"
                :title="`v${rev.revision} - ${rev.change_type}`"
                :content="rev.change_summary"
                :time="rev.created_at"
              >
                <NSpace :wrap="isMobile">
                  <NText depth="3">by {{ rev.operator }}</NText>
                  <NButton v-if="rev.change_type !== 'rollback'" size="tiny" type="warning" ghost @click="doRollback(rev)">回滚到此版本</NButton>
                </NSpace>
              </NTimelineItem>
            </NTimeline>
          </NTabPane>
        </NTabs>
      </NDrawerContent>
    </NDrawer>
  </div>
</template>

<style scoped>
.kpi-card {
  cursor: default;
  transition: transform 0.2s ease, box-shadow 0.2s ease;
  border-radius: var(--radius-md);
  overflow: hidden;
}

.kpi-card:hover {
  transform: translateY(-2px);
}

.kpi-title {
  font-size: var(--font-size-sm);
  color: var(--text-secondary);
  font-weight: 500;
}

.kpi-value {
  font-size: clamp(24px, 5vw, 32px);
  font-weight: 700;
  margin: 8px 0 4px;
  color: var(--text-primary);
}

.kpi-trend {
  font-size: var(--font-size-sm);
  color: var(--text-tertiary);
}

.studio-layout {
  border-radius: var(--radius-md);
  overflow: hidden;
  min-height: calc(100vh - 320px);
}

.studio-sider {
  background: var(--color-bg-elevated);
}

.sider-title {
  font-size: 12px;
  text-transform: uppercase;
  letter-spacing: 0.5px;
}

.studio-content {
  min-width: 0;
}

.preview-container {
  width: 100%;
  margin-top: var(--space-sm);
  border: 1px solid var(--border-color);
  border-radius: var(--radius-md);
  background: #ffffff;
  overflow: auto;
  max-height: 600px;
}
.preview-frame {
  width: 100%;
  min-height: 480px;
  padding: var(--space-lg);
  background: #ffffff;
  color: #1d2129;
}
.preview-frame :deep(h1),
.preview-frame :deep(h2),
.preview-frame :deep(h3) {
  color: #1d2129;
  margin-top: 0;
}
.preview-frame :deep(table) {
  border-collapse: collapse;
  width: 100%;
}
.preview-frame :deep(td),
.preview-frame :deep(th) {
  border: 1px solid #e5e7eb;
  padding: 8px 12px;
}
</style>
