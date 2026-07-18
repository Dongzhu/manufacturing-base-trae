<script setup lang="ts">
import { ref, onMounted, computed, h, watch } from 'vue'
import { useRouter } from 'vue-router'
import {
  NDataTable, NButton, NModal, NForm, NFormItem, NInput, NSelect, NSpace, NTabPane, NTabs,
  NPopconfirm, NTag, NCard, NGrid, NGi, NIcon, NSwitch, NSpin, useMessage, type DataTableColumns
} from 'naive-ui'
import {
  listCustomTemplates, createCustomTemplate, updateCustomTemplate, deleteCustomTemplate,
  renderTemplate, type CustomTemplate, type TemplateType, type TemplateStatus, type TemplateCategory
} from '@/api/templates'
import { listInspections } from '@/api/quality'
import { listOrders } from '@/api/purchase'
import { listContracts, CONTRACT_TYPES, CONTRACT_STATUS } from '@/api/contract'
import { listShipments } from '@/api/logistics'
import { listFieldRecords } from '@/api/field'
import EmptyHint from '@/components/EmptyHint.vue'
import EntityCapabilityTags from '@/components/EntityCapabilityTags.vue'
import HoverInfoCard from '@/components/HoverInfoCard.vue'
import ReportLayoutEditor from '@/components/ReportLayoutEditor.vue'
import TableActions from '@/components/TableActions.vue'
import { useListTable } from '@/composables/useListTable'
import { useHoverInfo } from '@/composables/useHoverInfo'
import { useScrollX } from '@/composables/useScrollX'
import { useBreakpoints } from '@/composables/useBreakpoints'
import {
  compileContractLayout,
  defaultLayoutIdsForEntity,
  isContractLayoutEntity,
  parseLayoutFromMapping,
} from '@/config/contractLayoutBlocks'

const router = useRouter()
const message = useMessage()
const { isMobile } = useBreakpoints()

const viewMode = ref<'card' | 'table'>('card')
const searchKeyword = ref('')
const filterEntityType = ref<string | null>(null)
const filterStatus = ref<TemplateStatus | null>(null)

const {
  loading, data,
  checkedRowKeys, hasSelection, selectedCount,
  load, handleCheck, getRowKey, batchDelete,
} = useListTable<CustomTemplate>(
  async () => {
    const res = await listCustomTemplates()
    const items = res?.items ?? []
    return { items, total: items.length }
  },
)

const filteredData = computed(() => {
  let items = data.value
  if (searchKeyword.value) {
    const kw = searchKeyword.value.toLowerCase()
    items = items.filter(t =>
      t.template_code.toLowerCase().includes(kw) ||
      t.template_name.toLowerCase().includes(kw)
    )
  }
  if (filterEntityType.value) {
    items = items.filter(t => t.entity_type === filterEntityType.value)
  }
  if (filterStatus.value) {
    items = items.filter(t => t.status === filterStatus.value)
  }
  return items
})

const stats = computed(() => {
  const items = data.value
  const total = items.length
  const active = items.filter(t => t.status === 'active').length
  const defaultCount = items.filter(t => t.is_default).length
  const byCategory = items.reduce((acc, t) => {
    const cat = t.category || 'custom'
    acc[cat] = (acc[cat] || 0) + 1
    return acc
  }, {} as Record<string, number>)
  return { total, active, defaultCount, byCategory }
})

const kpiCols = computed(() => isMobile.value ? 2 : 4)

const {
  hoveredItem: hoveredRow,
  cardStyle: hoverCardStyle,
  isVisible: hoverCardVisible,
  getRowProps,
  handleEnter,
  handleLeave,
  handleCardEnter,
  handleCardLeave,
} = useHoverInfo<CustomTemplate>({ cardClass: 'custom-template-hover-info' })

const showEditor = ref(false)
const editingId = ref<string | null>(null)
const previewHtml = ref('')
const previewLoading = ref(false)
const editorTab = ref<'layout' | 'source' | 'preview'>('layout')
const layoutBlockIds = ref<string[]>([])
const defaultHtml = '<!DOCTYPE html><html lang="zh-CN"><head><meta charset="utf-8"><title>{{.InspectionNo}} 检验报告</title></head><body><h1>质量检验报告</h1><p>单号：{{.InspectionNo}}</p></body></html>'
const form = ref({
  template_code: '',
  template_name: '',
  entity_type: 'quality_report',
  template_type: 'html' as TemplateType,
  content: defaultHtml,
  is_default: false,
  data_mapping: {} as Record<string, unknown>,
  category: 'report' as TemplateCategory,
  status: 'draft' as TemplateStatus,
})
const entityOptions = [
  { label: '质检报告', value: 'quality_report' },
  { label: '采购单', value: 'purchase_order' },
  { label: '发货单', value: 'shipment' },
  { label: '验收报告', value: 'acceptance_report' },
  { label: '合同（通用）', value: 'contract' },
  { label: '采购合同', value: 'contract_purchase' },
  { label: '销售合同', value: 'contract_sales' },
]
const statusOptions = [
  { label: '草稿', value: 'draft' },
  { label: '启用', value: 'active' },
  { label: '已弃用', value: 'deprecated' },
  { label: '已归档', value: 'archived' },
]
const categoryOptions = [
  { label: '报表', value: 'report' },
  { label: '合同', value: 'contract' },
  { label: '标签', value: 'label' },
  { label: '导入', value: 'import' },
  { label: '导出', value: 'export' },
  { label: '自定义', value: 'custom' },
]

const statusMap: Record<TemplateStatus, { label: string; type: 'default' | 'success' | 'warning' | 'error' | 'info' }> = {
  draft: { label: '草稿', type: 'default' },
  active: { label: '启用', type: 'success' },
  deprecated: { label: '已弃用', type: 'warning' },
  archived: { label: '已归档', type: 'info' },
}

const typeIconMap: Record<TemplateType, string> = {
  html: '📄',
  docx: '📝',
  xlsx: '📊',
  pdf: '📕',
}

const categoryLabelMap: Record<TemplateCategory, string> = {
  report: '报表',
  contract: '合同',
  label: '标签',
  import: '导入',
  export: '导出',
  custom: '自定义',
}

function getEntityLabel(value: string): string {
  return entityOptions.find(o => o.value === value)?.label ?? value
}

function getTemplatePreviewColor(template: CustomTemplate): string {
  if (template.theme_color) return template.theme_color
  const colorMap: Record<string, string> = {
    quality_report: 'var(--color-primary)',
    purchase_order: 'var(--color-success)',
    shipment: 'var(--color-warning)',
    acceptance_report: '#722ED1',
    contract: 'var(--color-primary)',
    contract_purchase: 'var(--color-success)',
    contract_sales: '#F77234',
  }
  return colorMap[template.entity_type] || 'var(--color-primary)'
}

async function loadPreviewSampleData(entityType: string): Promise<Record<string, unknown>> {
  const now = new Date().toLocaleString()
  if (entityType === 'quality_report') {
    const res = await listInspections({ page: 1, page_size: 1 })
    const insp = res.items[0]
    if (!insp) throw new Error('暂无检验记录，请先运行数据库种子')
    const measurements = typeof insp.measurements === 'string'
      ? JSON.parse(insp.measurements || '{}')
      : (insp.measurements ?? {})
    return {
      InspectionNo: insp.inspection_no,
      InspectionType: insp.inspection_type,
      Result: insp.result,
      ResultCode: insp.result,
      GeneratedAt: now,
      Measurements: measurements,
    }
  }
  if (entityType === 'purchase_order') {
    const res = await listOrders({ page: 1, page_size: 1 })
    const order = res.items[0]
    if (!order) throw new Error('暂无采购订单，请先运行数据库种子')
    return {
      OrderNo: order.order_no,
      SupplierName: order.supplier?.name ?? '',
      Status: order.status,
      OrderDate: order.order_date,
      Currency: order.currency,
      TotalAmount: order.total_amount,
      GeneratedAt: now,
      Items: (order.items ?? []).map((item) => ({
        MaterialCode: item.material?.code ?? '',
        MaterialName: item.material?.name ?? '',
        Quantity: item.quantity,
        UnitPrice: item.unit_price,
        Amount: item.amount,
        LotNo: item.lot_no ?? '',
      })),
    }
  }
  if (entityType === 'shipment') {
    const res = await listShipments({ page: 1, page_size: 1 })
    const ship = res.items[0]
    if (!ship) throw new Error('暂无发货单，请先运行数据库种子')
    return {
      ShipmentNo: ship.shipment_no,
      Carrier: ship.carrier ?? '',
      TrackingNo: ship.tracking_no ?? '',
      Status: ship.status,
      GeneratedAt: now,
    }
  }
  if (entityType === 'acceptance_report') {
    const res = await listFieldRecords('acceptances', { page: 1, page_size: 1 })
    const rec = res.items[0]
    if (!rec) throw new Error('暂无验收记录，请先运行数据库种子')
    return {
      RecordNo: rec.doc_no,
      Status: rec.status,
      GeneratedAt: now,
      ...(rec.ext_data ?? {}),
    }
  }
  if (entityType === 'contract' || entityType === 'contract_purchase' || entityType === 'contract_sales') {
    const contractType = entityType === 'contract_purchase' ? 'purchase' : entityType === 'contract_sales' ? 'sales' : undefined
    const res = await listContracts({ page: 1, page_size: 1, contract_type: contractType })
    const c = res.items[0]
    if (!c) throw new Error('暂无合同记录，请先运行数据库种子')
    const typeLabel = CONTRACT_TYPES[c.contract_type] ?? c.contract_type
    const statusLabel = CONTRACT_STATUS[c.status]?.label ?? c.status
    return {
      ContractNo: c.contract_no,
      Title: c.title,
      ContractTypeLabel: typeLabel,
      Status: statusLabel,
      Accent: c.contract_type === 'sales' ? '#165DFF' : '#00B42A',
      PartyTypeLabel: c.party_type === 'customer' ? '客户' : '供应商',
      PartyName: c.party_name ?? '',
      StageLabel: c.stage ?? '',
      MaterialName: c.material_name ?? '',
      Currency: c.currency,
      TotalAmount: c.total_amount,
      ReferenceNo: c.reference_id ?? '',
      EffectiveDate: c.effective_date ?? '',
      SignDate: c.sign_date ?? '',
      GeneratedAt: now,
    }
  }
  throw new Error(`未知实体类型: ${entityType}`)
}

const showLayoutEditor = computed(() => isContractLayoutEntity(form.value.entity_type))

const columns: DataTableColumns<CustomTemplate> = [
  { type: 'selection' },
  { title: '编码', key: 'template_code', width: 120 },
  { title: '名称', key: 'template_name', minWidth: 160 },
  {
    title: '类型',
    key: 'template_type',
    width: 80,
    render: (r: CustomTemplate) => h(NTag, { size: 'small', bordered: false }, () => `${typeIconMap[r.template_type]} ${r.template_type?.toUpperCase()}`)
  },
  { title: '实体', key: 'entity_type', width: 120, render: (r: CustomTemplate) => getEntityLabel(r.entity_type) },
  {
    title: '状态',
    key: 'status',
    width: 80,
    render: (r: CustomTemplate) => h(NTag, { type: statusMap[r.status]?.type || 'default', size: 'small', bordered: false }, () => statusMap[r.status]?.label || r.status)
  },
  { title: '版本', key: 'version', width: 60 },
  {
    title: '默认',
    key: 'is_default',
    width: 70,
    render: (r: CustomTemplate) => r.is_default ? h(NTag, { type: 'info', size: 'small', bordered: false }, () => '默认') : '-'
  },
  {
    title: '操作',
    key: 'actions',
    width: 160,
    render: (row: CustomTemplate) =>
      h(TableActions, {
        row,
        actions: [
          {
            key: 'edit',
            label: '编辑',
            type: 'primary',
            handler: (r: CustomTemplate) => openEdit(r),
          },
          {
            key: 'delete',
            label: '删除',
            danger: true,
            confirmText: '确认删除该模板？',
            handler: (r: CustomTemplate) => handleDelete(r.id),
          },
        ],
      }),
  },
]
const editorTitle = computed(() => (editingId.value ? '编辑报告模板' : '新建报告模板'))
const scrollX = useScrollX(columns as any)

function syncLayoutToContent() {
  if (!showLayoutEditor.value) return
  const mapping: Record<string, boolean | string> = Object.fromEntries(layoutBlockIds.value.map(id => [id, true]))
  form.value.content = JSON.stringify(compileContractLayout(mapping))
  form.value.data_mapping = { layout_blocks: [...layoutBlockIds.value] }
}

function onLayoutCompiled(html: string) {
  form.value.content = html
  form.value.data_mapping = { layout_blocks: [...layoutBlockIds.value] }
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
    data_mapping: {},
    category: 'report',
    status: 'draft',
  }
  layoutBlockIds.value = []
  editorTab.value = 'source'
  previewHtml.value = ''
  showEditor.value = true
}

function openEdit(t: CustomTemplate) {
  editingId.value = t.id
  form.value = {
    template_code: t.template_code as string,
    template_name: t.template_name as string,
    entity_type: t.entity_type,
    template_type: (t.template_type as TemplateType) ?? 'html',
    content: (t.content as string) ?? '',
    is_default: (t.is_default as boolean) ?? false,
    data_mapping: (typeof t.data_mapping === 'object' && t.data_mapping ? t.data_mapping : {}) as Record<string, unknown>,
    category: (t.category as TemplateCategory) ?? 'custom',
    status: (t.status as TemplateStatus) ?? 'draft',
  }
  const mappingObj = typeof t.data_mapping === 'string'
    ? parseLayoutFromMapping(t.data_mapping)
    : (t.data_mapping as Record<string, unknown> | null | undefined) ?? {}
  layoutBlockIds.value = (Array.isArray(mappingObj.layout_blocks) ? mappingObj.layout_blocks as string[] : defaultLayoutIdsForEntity(t.entity_type))
  editorTab.value = showLayoutEditor.value ? 'layout' : 'source'
  previewHtml.value = ''
  showEditor.value = true
}

async function onPreview() {
  previewLoading.value = true
  try {
    if (showLayoutEditor.value) syncLayoutToContent()
    const sample = await loadPreviewSampleData(form.value.entity_type)
    previewHtml.value = (await renderTemplate(form.value.entity_type, sample, form.value.content)).html
  } catch (e) {
    message.error(e instanceof Error ? e.message : '预览失败')
  } finally {
    previewLoading.value = false
  }
}

async function submit() {
  if (!form.value.template_code || !form.value.template_name) return message.warning('编码和名称必填')
  if (showLayoutEditor.value) syncLayoutToContent()
  try {
    const payload = { ...form.value, data_mapping: form.value.data_mapping, template_type: form.value.template_type as TemplateType }
    if (editingId.value) await updateCustomTemplate(editingId.value, payload)
    else await createCustomTemplate(payload)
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

async function handleBatchDelete() {
  await batchDelete(async (id) => {
    await deleteCustomTemplate(id as string)
  }, '已删除选中模板')
  load()
}

function resetFilters() {
  searchKeyword.value = ''
  filterEntityType.value = null
  filterStatus.value = null
}

function goBack() {
  router.back()
}

watch(() => form.value.entity_type, (entityType) => {
  if (!showLayoutEditor.value) return
  if (!layoutBlockIds.value.length) {
    layoutBlockIds.value = defaultLayoutIdsForEntity(entityType)
    syncLayoutToContent()
  }
})

onMounted(load)

let previewDebounceTimer: ReturnType<typeof setTimeout> | null = null
const autoPreview = ref(true)

function schedulePreview() {
  if (!autoPreview.value || !showEditor.value) return
  if (editorTab.value !== 'preview') return
  if (previewDebounceTimer) clearTimeout(previewDebounceTimer)
  previewDebounceTimer = setTimeout(() => {
    onPreview()
  }, 800)
}

watch(() => editorTab.value, (tab) => {
  if (tab === 'preview' && !previewHtml.value && !previewLoading.value) {
    onPreview()
  }
})

watch(() => form.value.content, () => {
  if (showEditor.value && editorTab.value === 'preview') {
    schedulePreview()
  }
})

watch(() => form.value.entity_type, () => {
  if (showEditor.value && editorTab.value === 'preview') {
    previewHtml.value = ''
    schedulePreview()
  }
})
</script>

<template>
  <div class="page">
    <div class="page-back">
      <NButton quaternary size="small" @click="goBack">
        <template #icon>
          <NIcon>
            <svg viewBox="0 0 24 24" width="16" height="16" fill="none" stroke="currentColor" stroke-width="2">
              <path d="M19 12H5M12 19l-7-7 7-7"/>
            </svg>
          </NIcon>
        </template>
        返回
      </NButton>
    </div>

    <header class="page-header page-header--top">
      <div class="page-title-block">
        <h2>报告模板</h2>
        <p class="subtitle">网页模板 + 拖放布局 / 源码编辑 → 渲染版式报告</p>
        <EntityCapabilityTags entity-key="custom_templates" />
      </div>
      <NSpace :wrap="true" class="page-actions">
        <NButton @click="router.push({ name: 'template-samples' })" quaternary>
          <template #icon>📋</template>
          模板样例
        </NButton>
        <NButton @click="router.push({ name: 'template-data-sources' })" quaternary>
          <template #icon>📊</template>
          数据源
        </NButton>
        <NButton @click="router.push({ name: 'signature-manage' })" quaternary>
          <template #icon>✍️</template>
          签章管理
        </NButton>
        <NButton @click="viewMode = 'card'" :type="viewMode === 'card' ? 'primary' : 'default'" quaternary>
          <template #icon>
            <NIcon>
              <svg viewBox="0 0 24 24" width="16" height="16" fill="none" stroke="currentColor" stroke-width="2">
                <rect x="3" y="3" width="7" height="7"/><rect x="14" y="3" width="7" height="7"/>
                <rect x="3" y="14" width="7" height="7"/><rect x="14" y="14" width="7" height="7"/>
              </svg>
            </NIcon>
          </template>
          卡片
        </NButton>
        <NButton @click="viewMode = 'table'" :type="viewMode === 'table' ? 'primary' : 'default'" quaternary>
          <template #icon>
            <NIcon>
              <svg viewBox="0 0 24 24" width="16" height="16" fill="none" stroke="currentColor" stroke-width="2">
                <line x1="8" y1="6" x2="21" y2="6"/><line x1="8" y1="12" x2="21" y2="12"/>
                <line x1="8" y1="18" x2="21" y2="18"/><line x1="3" y1="6" x2="3.01" y2="6"/>
                <line x1="3" y1="12" x2="3.01" y2="12"/><line x1="3" y1="18" x2="3.01" y2="18"/>
              </svg>
            </NIcon>
          </template>
          列表
        </NButton>
        <NButton type="primary" @click="openCreate">
          <template #icon>
            <NIcon>
              <svg viewBox="0 0 24 24" width="16" height="16" fill="none" stroke="currentColor" stroke-width="2">
                <line x1="12" y1="5" x2="12" y2="19"/><line x1="5" y1="12" x2="19" y2="12"/>
              </svg>
            </NIcon>
          </template>
          新建模板
        </NButton>
      </NSpace>
    </header>

    <NGrid :cols="kpiCols" :x-gap="12" :y-gap="12" class="dashboard-kpi-grid">
      <NGi>
        <NCard class="kpi-card glass-card" :bordered="false">
          <div class="kpi-title">模板总数</div>
          <div class="kpi-value" style="color: var(--color-primary)">{{ stats.total }}</div>
          <div class="kpi-trend">全部模板</div>
        </NCard>
      </NGi>
      <NGi>
        <NCard class="kpi-card glass-card" :bordered="false">
          <div class="kpi-title">启用中</div>
          <div class="kpi-value" style="color: var(--color-success)">{{ stats.active }}</div>
          <div class="kpi-trend">可直接使用</div>
        </NCard>
      </NGi>
      <NGi>
        <NCard class="kpi-card glass-card" :bordered="false">
          <div class="kpi-title">默认模板</div>
          <div class="kpi-value" style="color: var(--color-info)">{{ stats.defaultCount }}</div>
          <div class="kpi-trend">设为默认</div>
        </NCard>
      </NGi>
      <NGi>
        <NCard class="kpi-card glass-card" :bordered="false">
          <div class="kpi-title">分类数量</div>
          <div class="kpi-value" style="color: var(--color-warning)">{{ Object.keys(stats.byCategory).length }}</div>
          <div class="kpi-trend">个分类</div>
        </NCard>
      </NGi>
    </NGrid>

    <div class="filter-bar glass-card">
      <NInput
        v-model:value="searchKeyword"
        placeholder="搜索编码/名称"
        clearable
        style="flex: 1; min-width: 200px; max-width: 320px"
      >
        <template #prefix>
          <NIcon>
            <svg viewBox="0 0 24 24" width="16" height="16" fill="none" stroke="currentColor" stroke-width="2">
              <circle cx="11" cy="11" r="8"/><line x1="21" y1="21" x2="16.65" y2="16.65"/>
            </svg>
          </NIcon>
        </template>
      </NInput>
      <NSelect
        v-model:value="filterEntityType"
        placeholder="实体类型"
        :options="entityOptions"
        clearable
        style="min-width: 140px"
      />
      <NSelect
        v-model:value="filterStatus"
        placeholder="状态"
        :options="statusOptions"
        clearable
        style="min-width: 120px"
      />
      <NButton @click="resetFilters" quaternary>重置</NButton>
    </div>

    <div v-if="hasSelection" class="batch-toolbar glass-card">
      <span class="batch-info">已选 {{ selectedCount }} 项</span>
      <NPopconfirm @positive-click="handleBatchDelete">
        <template #trigger>
          <NButton type="error" ghost>批量删除</NButton>
        </template>
        确认删除选中的模板？
      </NPopconfirm>
    </div>

    <div v-if="viewMode === 'card'" class="template-grid">
      <EmptyHint
        v-if="!loading && !filteredData.length"
        title="暂无报告模板"
        description="创建网页模板用于质检/采购/发货/验收/合同报告"
        action-label="新建模板"
        @action="openCreate"
      />
      <NGrid v-else :cols="isMobile ? 1 : 3" :x-gap="16" :y-gap="16" responsive="screen">
        <NGi v-for="template in filteredData" :key="template.id">
          <NCard
            class="template-card glass-card"
            :bordered="false"
            hoverable
            @mouseenter="handleEnter(template, $event)"
            @mouseleave="handleLeave"
          >
            <div class="template-preview" :style="{ background: getTemplatePreviewColor(template) }">
              <div class="template-preview__icon">{{ typeIconMap[template.template_type] || '📄' }}</div>
              <div v-if="template.logo_data_url" class="template-preview__logo">
                <img :src="template.logo_data_url" alt="logo" />
              </div>
              <div class="template-preview__type">{{ template.template_type?.toUpperCase() }}</div>
            </div>
            <div class="template-card__body">
              <div class="template-card__header">
                <div class="template-card__title-wrap">
                  <span class="template-card__code">{{ template.template_code }}</span>
                  <h3 class="template-card__title" :title="template.template_name">{{ template.template_name }}</h3>
                </div>
                <div class="template-card__tags">
                  <NTag size="small" :type="statusMap[template.status]?.type || 'default'" :bordered="false">
                    {{ statusMap[template.status]?.label || template.status }}
                  </NTag>
                  <NTag v-if="template.is_default" size="small" type="info" :bordered="false">默认</NTag>
                </div>
              </div>
              <div class="template-card__meta">
                <span class="meta-item">{{ getEntityLabel(template.entity_type) }}</span>
                <span class="meta-divider">·</span>
                <span class="meta-item">{{ categoryLabelMap[template.category] || template.category }}</span>
                <span class="meta-divider">·</span>
                <span class="meta-item">v{{ template.version }}</span>
              </div>
              <p v-if="template.description" class="template-card__desc">{{ template.description }}</p>
              <div class="template-card__footer">
                <span class="template-card__time">{{ template.updated_at?.slice(0, 10) }}</span>
                <NSpace size="small">
                  <NButton size="small" type="primary" quaternary @click="openEdit(template)">编辑</NButton>
                  <NPopconfirm @positive-click="handleDelete(template.id)">
                    <template #trigger>
                      <NButton size="small" type="error" quaternary>删除</NButton>
                    </template>
                    确认删除该模板？
                  </NPopconfirm>
                </NSpace>
              </div>
            </div>
          </NCard>
        </NGi>
      </NGrid>
    </div>

    <div v-else class="glass-card table-wrap table-wrap--auto">
      <EmptyHint v-if="!loading && !filteredData.length" title="暂无报告模板" description="创建网页模板用于质检/采购/发货/验收/合同报告" action-label="新建模板" @action="openCreate" />
      <NDataTable
        v-else
        :columns="columns"
        :data="filteredData"
        :loading="loading"
        :scroll-x="scrollX"
        striped
        :checked-row-keys="checkedRowKeys"
        @update:checked-row-keys="handleCheck"
        :row-key="getRowKey"
        :row-props="getRowProps"
        :pagination="false"
      />
    </div>

    <NModal v-model:show="showEditor" preset="card" :title="editorTitle" style="max-width: 1040px">
      <NForm label-placement="top">
        <NSpace :wrap="true">
          <NFormItem label="模板编码" style="min-width: 180px"><NInput v-model:value="form.template_code" /></NFormItem>
          <NFormItem label="模板名称" style="min-width: 200px"><NInput v-model:value="form.template_name" /></NFormItem>
          <NFormItem label="关联实体" style="min-width: 180px"><NSelect v-model:value="form.entity_type" :options="entityOptions" /></NFormItem>
          <NFormItem label="分类" style="min-width: 140px"><NSelect v-model:value="form.category" :options="categoryOptions" /></NFormItem>
        </NSpace>
      </NForm>
      <NTabs v-model:value="editorTab" type="line" style="margin-top: var(--space-md)">
        <NTabPane v-if="showLayoutEditor" name="layout" tab="拖放布局">
          <ReportLayoutEditor
            v-model="layoutBlockIds"
            :entity-type="form.entity_type"
            @compiled="onLayoutCompiled"
          />
        </NTabPane>
        <NTabPane name="source" tab="源码编辑">
          <NInput v-model:value="form.content" type="textarea" :rows="16" placeholder="网页模板内容（支持 Go text/template 变量）" />
        </NTabPane>
        <NTabPane name="preview" tab="实时预览">
          <div class="preview-toolbar">
            <NButton :loading="previewLoading" type="primary" @click="onPreview">刷新预览</NButton>
            <NSwitch v-model:value="autoPreview" size="small">
              <template #checked>自动</template>
              <template #unchecked>手动</template>
            </NSwitch>
            <span class="toolbar-hint">{{ autoPreview ? '编辑后自动刷新预览' : '手动点击刷新' }}</span>
            <NTag v-if="previewHtml && !previewLoading" type="success" size="small">预览已生成</NTag>
          </div>
          <div v-if="previewHtml" class="preview-container">
            <div class="preview-frame" v-html="previewHtml"></div>
          </div>
          <NSpin v-else-if="previewLoading" :show="true" class="preview-loading">
            <template #description>正在渲染预览...</template>
          </NSpin>
          <p v-else class="hint text-hint">切换到预览标签后将自动渲染模板效果</p>
        </NTabPane>
      </NTabs>
      <template #footer>
        <NSpace justify="end">
          <NButton @click="showEditor = false">取消</NButton>
          <NButton type="primary" @click="submit">保存</NButton>
        </NSpace>
      </template>
    </NModal>

    <HoverInfoCard
      :visible="hoverCardVisible && !!hoveredRow"
      :style="hoverCardStyle"
      class="custom-template-hover-info"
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
          <dt>模板类型</dt>
          <dd>{{ hoveredRow.template_type ?? 'html' }}</dd>
        </div>
        <div>
          <dt>适用实体</dt>
          <dd>{{ getEntityLabel(hoveredRow.entity_type) }}</dd>
        </div>
        <div>
          <dt>状态</dt>
          <dd>
            <NTag size="small" :type="statusMap[hoveredRow.status]?.type || 'default'" :bordered="false">
              {{ statusMap[hoveredRow.status]?.label || hoveredRow.status }}
            </NTag>
          </dd>
        </div>
        <div>
          <dt>版本</dt>
          <dd>{{ hoveredRow.version ?? '-' }}</dd>
        </div>
        <div>
          <dt>是否默认</dt>
          <dd>{{ hoveredRow.is_default ? '是' : '否' }}</dd>
        </div>
        <div v-if="hoveredRow.created_at">
          <dt>创建日期</dt>
          <dd>{{ hoveredRow.created_at?.slice(0, 10) }}</dd>
        </div>
        <div v-if="hoveredRow.updated_at">
          <dt>更新日期</dt>
          <dd>{{ hoveredRow.updated_at?.slice(0, 10) }}</dd>
        </div>
      </div>
    </HoverInfoCard>
  </div>
</template>

<style scoped>
.preview-toolbar {
  display: flex;
  align-items: center;
  gap: var(--space-sm);
  margin-bottom: var(--space-sm);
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
  min-height: 420px;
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
.toolbar-hint {
  font-size: 12px;
  color: var(--text-color-3, #86909c);
}
.preview-loading {
  display: flex;
  align-items: center;
  justify-content: center;
  min-height: 300px;
}
.hint { margin-top: var(--space-sm); }

.batch-toolbar {
  display: flex;
  align-items: center;
  gap: var(--space-sm);
  padding: var(--space-sm) var(--space-md);
  margin-bottom: var(--space-md);
}
.batch-info {
  color: var(--text-color-2);
  font-size: var(--font-size-sm);
}

.kpi-card {
  cursor: default;
  padding: 4px;
}
.kpi-title {
  font-size: var(--font-size-sm);
  color: var(--text-secondary);
}
.kpi-value {
  font-size: clamp(24px, 5vw, 32px);
  font-weight: 700;
  margin: 8px 0;
  color: var(--text-primary);
}
.kpi-trend {
  font-size: var(--font-size-sm);
  color: var(--text-secondary);
}

.template-grid {
  margin-top: var(--space-sm);
}

.template-card {
  overflow: hidden;
  transition: transform 0.2s ease, box-shadow 0.2s ease;
}
.template-card:hover {
  transform: translateY(-2px);
}

.template-preview {
  position: relative;
  height: 140px;
  display: flex;
  align-items: center;
  justify-content: center;
  overflow: hidden;
}
.template-preview__icon {
  font-size: 48px;
  opacity: 0.9;
}
.template-preview__logo {
  position: absolute;
  top: 12px;
  right: 12px;
  width: 32px;
  height: 32px;
}
.template-preview__logo img {
  width: 100%;
  height: 100%;
  object-fit: contain;
}
.template-preview__type {
  position: absolute;
  bottom: 12px;
  left: 12px;
  font-size: var(--font-size-sm);
  font-weight: 600;
  color: var(--color-bg-elevated);
  background: rgba(0, 0, 0, 0.2);
  padding: 2px 8px;
  border-radius: var(--radius-sm);
}

.template-card__body {
  padding: var(--space-md);
}
.template-card__header {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: var(--space-sm);
  margin-bottom: var(--space-sm);
}
.template-card__title-wrap {
  flex: 1;
  min-width: 0;
}
.template-card__code {
  font-size: var(--font-size-xs, 12px);
  color: var(--text-secondary);
  font-family: var(--font-mono, monospace);
}
.template-card__title {
  margin: 2px 0 0;
  font-size: var(--font-size-base);
  font-weight: 600;
  color: var(--text-primary);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.template-card__tags {
  display: flex;
  flex-direction: column;
  gap: 4px;
  flex-shrink: 0;
}
.template-card__meta {
  display: flex;
  align-items: center;
  gap: 6px;
  font-size: var(--font-size-sm);
  color: var(--text-secondary);
  margin-bottom: var(--space-sm);
  flex-wrap: wrap;
}
.meta-item {
  white-space: nowrap;
}
.meta-divider {
  opacity: 0.5;
}
.template-card__desc {
  margin: 0 0 var(--space-sm);
  font-size: var(--font-size-sm);
  color: var(--text-secondary);
  line-height: 1.5;
  display: -webkit-box;
  -webkit-line-clamp: 2;
  -webkit-box-orient: vertical;
  overflow: hidden;
}
.template-card__footer {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding-top: var(--space-sm);
  border-top: 1px solid var(--border-color);
}
.template-card__time {
  font-size: var(--font-size-sm);
  color: var(--text-secondary);
}

@media (max-width: 767px) {
  .template-card__header {
    flex-direction: column;
  }
  .template-card__tags {
    flex-direction: row;
  }
}
</style>
