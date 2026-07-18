<script setup lang="ts">
/**
 * 发票样式列表
 */
import { ref, reactive, h, computed } from 'vue'
import {
  NDataTable, NButton, NInput, NTag, NSpace, NModal,
  NForm, NFormItem, NSelect, NPopconfirm, NStatistic, NGrid, NGi,
  useMessage, type DataTableColumns, type FormRules,
} from 'naive-ui'
import { useRouter } from 'vue-router'
import {
  listInvoiceDesigns,
  createInvoiceDesign,
  updateInvoiceDesign,
  deleteInvoiceDesign,
  approveInvoiceDesign,
  archiveInvoiceDesign,
  type InvoiceDesign,
} from '@/api/finance'
import EmptyHint from '@/components/EmptyHint.vue'
import HoverInfoCard from '@/components/HoverInfoCard.vue'
import EntityCapabilityTags from '@/components/EntityCapabilityTags.vue'
import { useWorkScope, useScopeReload } from '@/composables/useWorkScope'
import { useHoverInfo } from '@/composables/useHoverInfo'
import { useScrollX } from '@/composables/useScrollX'
import { useBreakpoints } from '@/composables/useBreakpoints'

const message = useMessage()
const router = useRouter()
const { isMobile } = useBreakpoints()
const { scopeParams, isScoped } = useWorkScope()

const TEMPLATE_TYPE_OPTIONS = [
  { label: '普通发票', value: 'normal' },
  { label: '增值税发票', value: 'vat' },
  { label: '专用发票', value: 'special' },
]

const TEMPLATE_TYPE_MAP: Record<string, { label: string; type: 'default' | 'info' | 'success' | 'warning' | 'error' }> = {
  normal: { label: '普通发票', type: 'info' },
  vat: { label: '增值税发票', type: 'primary' as any },
  special: { label: '专用发票', type: 'warning' },
}

const STATUS_MAP: Record<string, { label: string; type: 'default' | 'success' | 'warning' | 'error' | 'info' }> = {
  draft: { label: '草稿', type: 'warning' },
  active: { label: '已启用', type: 'success' },
  archived: { label: '已归档', type: 'default' },
}

const loading = ref(false)
const data = ref<InvoiceDesign[]>([])
const total = ref(0)
const page = ref(1)
const pageSize = ref(isMobile.value ? 10 : 20)
const keyword = ref('')
const statusFilter = ref<string | null>(null)
const typeFilter = ref<string | null>(null)

const {
  hoveredItem: hoveredRow,
  cardStyle: hoverCardStyle,
  isVisible: hoverCardVisible,
  getRowProps,
  handleCardEnter,
  handleCardLeave,
} = useHoverInfo<InvoiceDesign>({ cardClass: 'invoice-design-hover-info' })

const kpiStats = computed(() => {
  const items = data.value
  const byType: Record<string, number> = {}
  let draftCount = 0
  let activeCount = 0
  let archivedCount = 0

  items.forEach((design) => {
    byType[design.template_type] = (byType[design.template_type] ?? 0) + 1
    if (design.status === 'draft') draftCount++
    if (design.status === 'active') activeCount++
    if (design.status === 'archived') archivedCount++
  })

  return {
    total: total.value,
    draft: draftCount,
    active: activeCount,
    archived: archivedCount,
  }
})

const kpiCards = computed(() => [
  {
    key: 'total',
    label: '样式总数',
    value: kpiStats.value.total,
    color: 'var(--color-primary)',
  },
  {
    key: 'draft',
    label: '草稿',
    value: kpiStats.value.draft,
    color: 'var(--color-warning)',
  },
  {
    key: 'active',
    label: '已启用',
    value: kpiStats.value.active,
    color: 'var(--color-success)',
  },
  {
    key: 'archived',
    label: '已归档',
    value: kpiStats.value.archived,
    color: 'var(--text-secondary)',
  },
])

const showModal = ref(false)
const modalTitle = ref('新增发票样式')
const formRef = ref<InstanceType<typeof NForm> | null>(null)
const submitting = ref(false)
const editingId = ref<string | null>(null)

interface FormModel {
  name: string
  template_type: 'normal' | 'vat' | 'special' | null
  remark: string
}

const formModel = reactive<FormModel>({
  name: '',
  template_type: null,
  remark: '',
})

const formRules: FormRules = {
  name: [{ required: true, message: '请输入样式名称', trigger: 'blur' }],
  template_type: [{ required: true, message: '请选择模板类型', trigger: 'change' }],
}

function resetForm() {
  formModel.name = ''
  formModel.template_type = null
  formModel.remark = ''
  editingId.value = null
}

function openCreateModal() {
  resetForm()
  modalTitle.value = '新增发票样式'
  showModal.value = true
}

function openEditModal(row: InvoiceDesign) {
  resetForm()
  editingId.value = row.id
  modalTitle.value = '编辑发票样式'
  formModel.name = row.name
  formModel.template_type = (row.template_type as FormModel['template_type']) ?? null
  formModel.remark = row.remark ?? ''
  showModal.value = true
}

async function handleSubmit() {
  if (!formRef.value) return
  try {
    await formRef.value.validate()
  } catch {
    return
  }
  submitting.value = true
  try {
    const payload: Partial<InvoiceDesign> = {
      name: formModel.name.trim(),
      template_type: formModel.template_type ?? undefined,
      remark: formModel.remark?.trim() || undefined,
    }
    if (editingId.value) {
      await updateInvoiceDesign(editingId.value, payload)
      message.success('修改成功')
    } else {
      await createInvoiceDesign(payload)
      message.success('新增成功')
    }
    showModal.value = false
    await loadList()
  } catch (e: any) {
    message.error(e?.response?.data?.message ?? e?.message ?? '操作失败')
  } finally {
    submitting.value = false
  }
}

async function loadList() {
  loading.value = true
  try {
    const res = await listInvoiceDesigns({
      page: page.value,
      page_size: pageSize.value,
      keyword: keyword.value.trim() || undefined,
      status: statusFilter.value ?? undefined,
      template_type: typeFilter.value ?? undefined,
      ...scopeParams.value,
    } as any)
    data.value = res.items ?? []
    total.value = res.total ?? 0
  } catch (e: any) {
    message.error(e?.response?.data?.message ?? '加载列表失败')
  } finally {
    loading.value = false
  }
}

function handleSearch() {
  page.value = 1
  loadList()
}

function handleReset() {
  keyword.value = ''
  statusFilter.value = null
  typeFilter.value = null
  page.value = 1
  loadList()
}

function handlePageChange(p: number) {
  page.value = p
  loadList()
}

function handlePageSizeChange(s: number) {
  pageSize.value = s
  page.value = 1
  loadList()
}

async function handleApprove(row: InvoiceDesign) {
  try {
    await approveInvoiceDesign(row.id)
    message.success('审核通过成功')
    await loadList()
  } catch (e: any) {
    message.error(e?.response?.data?.message ?? '审核失败')
  }
}

async function handleArchive(row: InvoiceDesign) {
  try {
    await archiveInvoiceDesign(row.id)
    message.success('归档成功')
    await loadList()
  } catch (e: any) {
    message.error(e?.response?.data?.message ?? '归档失败')
  }
}

async function handleDelete(row: InvoiceDesign) {
  try {
    await deleteInvoiceDesign(row.id)
    message.success('删除成功')
    await loadList()
  } catch (e: any) {
    message.error(e?.response?.data?.message ?? '删除失败')
  }
}

function formatDateTime(v: string | undefined | null) {
  if (!v) return '-'
  return v.replace('T', ' ').slice(0, 19)
}

const statusOptions = [
  { label: '草稿', value: 'draft' },
  { label: '已启用', value: 'active' },
  { label: '已归档', value: 'archived' },
]

const columns: DataTableColumns<InvoiceDesign> = [
  { title: '样式名称', key: 'name', minWidth: 180, ellipsis: { tooltip: true } },
  {
    title: '模板类型',
    key: 'template_type',
    width: 130,
    render: (r) => {
      const t = TEMPLATE_TYPE_MAP[r.template_type ?? ''] ?? { label: r.template_type ?? '-', type: 'default' as const }
      return h(NTag, { type: t.type, size: 'small', bordered: false }, { default: () => t.label })
    },
  },
  {
    title: '状态',
    key: 'status',
    width: 100,
    render: (r) => {
      const s = STATUS_MAP[r.status ?? ''] ?? { label: r.status ?? '-', type: 'default' as const }
      return h(NTag, { type: s.type, size: 'small', bordered: false }, { default: () => s.label })
    },
  },
  { title: '更新时间', key: 'updated_at', width: 170, render: (r) => formatDateTime(r.updated_at) },
  { title: '备注', key: 'remark', minWidth: 180, ellipsis: { tooltip: true }, render: (r) => r.remark ?? '-' },
  {
    title: '操作',
    key: 'actions',
    width: 240,
    fixed: 'right',
    render: (row) => {
      const actionBtns: any[] = []

      if (row.status === 'draft') {
        actionBtns.push(
          h(NButton, {
            size: 'small',
            onClick: () => openEditModal(row),
          }, { default: () => '编辑' }),
          h(NPopconfirm, {
            onPositiveClick: () => handleApprove(row),
          }, {
            trigger: () => h(NButton, { size: 'small', type: 'success', ghost: true }, { default: () => '审核通过' }),
            default: () => `确认审核通过样式「${row.name}」吗？`,
          }),
          h(NPopconfirm, {
            onPositiveClick: () => handleDelete(row),
          }, {
            trigger: () => h(NButton, { size: 'small', type: 'error', ghost: true }, { default: () => '删除' }),
            default: () => `确认删除样式「${row.name}」吗？`,
          }),
        )
      }

      if (row.status === 'active') {
        actionBtns.push(
          h(NButton, {
            size: 'small', type: 'warning', ghost: true,
            onClick: () => handleArchive(row),
          }, { default: () => '归档' }),
        )
      }

      if (row.status === 'archived') {
        actionBtns.push(
          h(NPopconfirm, {
            onPositiveClick: () => handleDelete(row),
          }, {
            trigger: () => h(NButton, { size: 'small', type: 'error', ghost: true }, { default: () => '删除' }),
            default: () => `确认删除样式「${row.name}」吗？删除后不可恢复。`,
          }),
        )
      }

      return h(NSpace, { size: 6, wrap: false }, { default: () => actionBtns })
    },
  },
]

const scrollX = useScrollX(columns as any, { fixedRightPadding: 48 })

useScopeReload(() => { page.value = 1; loadList() }, { immediate: true })
</script>

<template>
  <div class="page invoice-design-list">
    <div class="page-back">
      <NButton quaternary size="small" @click="router.back()">
        <template #icon>
          <svg viewBox="0 0 24 24" width="16" height="16" fill="none" stroke="currentColor" stroke-width="2">
            <path d="M19 12H5M12 19l-7-7 7-7"/>
          </svg>
        </template>
        返回
      </NButton>
    </div>
    <header class="page-header page-header--top">
      <div>
        <h2>发票样式</h2>
        <p class="subtitle">{{ isScoped ? '当前工作上下文内的发票样式' : '发票样式设计管理，支持草稿、审核、归档全流程' }}</p>
        <div class="capability-tags" style="margin-top: 8px"><EntityCapabilityTags entity-key="invoice-designs" /></div>
      </div>
      <NSpace :vertical="isMobile" :size="8" class="page-actions">
        <NButton @click="router.push({ name: 'finance-invoice-templates' })" quaternary>
          <template #icon>📄</template>
          发票模板
        </NButton>
        <NButton @click="router.push({ name: 'signature-manage' })" quaternary>
          <template #icon>✍️</template>
          签章管理
        </NButton>
        <NButton @click="router.push({ name: 'custom-templates' })" quaternary>
          <template #icon>📊</template>
          报告模板
        </NButton>
        <NButton type="primary" @click="openCreateModal">新增样式</NButton>
      </NSpace>
    </header>

    <NGrid
      :cols="isMobile ? 2 : 4"
      :x-gap="12"
      :y-gap="12"
      responsive="screen"
      class="dashboard-kpi-grid"
    >
      <NGi v-for="kpi in kpiCards" :key="kpi.key" :span="isMobile ? (kpi.key === 'total' ? 2 : 1) : 1">
        <div class="glass-card kpi-card" :style="{ '--kpi-color': kpi.color }">
          <NStatistic :label="kpi.label" :value="kpi.value" />
        </div>
      </NGi>
    </NGrid>

    <div class="filter-bar glass-card">
      <NInput
        v-model:value="keyword"
        placeholder="搜索样式名称"
        clearable
        style="flex: 1; max-width: 240px"
        @keyup.enter="handleSearch"
      />
      <NSelect
        v-model:value="typeFilter"
        :options="TEMPLATE_TYPE_OPTIONS"
        placeholder="模板类型"
        clearable
        style="width: 140px"
      />
      <NSelect
        v-model:value="statusFilter"
        :options="statusOptions"
        placeholder="状态筛选"
        clearable
        style="width: 130px"
      />
      <NButton type="primary" @click="handleSearch">搜索</NButton>
      <NButton @click="handleReset">重置</NButton>
    </div>

    <div class="glass-card table-wrap table-wrap--auto">
      <EmptyHint
        v-if="!loading && !data.length"
        title="暂无发票样式"
        description="创建发票样式后可在此管理，审核通过后可用于发票打印"
        action-label="新增样式"
        @action="openCreateModal"
      />
      <NDataTable
        v-else
        :columns="columns"
        :data="data"
        :loading="loading"
        :row-key="(r: InvoiceDesign) => r.id"
        :scroll-x="scrollX"
        :row-props="getRowProps"
        striped
        remote
        :pagination="{
          page,
          pageSize,
          itemCount: total,
          showSizePicker: !isMobile,
          pageSizes: [10, 20, 50, 100],
          prefix: ({ itemCount }) => `共 ${itemCount} 条`,
          onUpdatePage: handlePageChange,
          onUpdatePageSize: handlePageSizeChange,
        }"
      />
    </div>

    <HoverInfoCard
      :visible="hoverCardVisible && !!hoveredRow"
      :style="hoverCardStyle"
      class="invoice-design-hover-info"
      @mouseenter="handleCardEnter"
      @mouseleave="handleCardLeave"
    >
      <template #header>
        <span class="hover-info-card__code">{{ hoveredRow?.name }}</span>
        <NTag size="small" :bordered="false" :type="STATUS_MAP[hoveredRow?.status ?? '']?.type ?? 'default'">
          {{ STATUS_MAP[hoveredRow?.status ?? '']?.label ?? hoveredRow?.status }}
        </NTag>
      </template>
      <div class="hover-info-card__title">
        <NTag size="small" :bordered="false" :type="TEMPLATE_TYPE_MAP[hoveredRow?.template_type ?? '']?.type ?? 'default'">
          {{ TEMPLATE_TYPE_MAP[hoveredRow?.template_type ?? '']?.label ?? hoveredRow?.template_type }}
        </NTag>
      </div>
      <div class="hover-info-card__grid" v-if="hoveredRow">
        <div>
          <dt>模板类型</dt>
          <dd>{{ TEMPLATE_TYPE_MAP[hoveredRow.template_type ?? '']?.label ?? hoveredRow.template_type ?? '-' }}</dd>
        </div>
        <div>
          <dt>状态</dt>
          <dd>
            <NTag size="small" :bordered="false" :type="STATUS_MAP[hoveredRow.status ?? '']?.type ?? 'default'">
              {{ STATUS_MAP[hoveredRow.status ?? '']?.label ?? hoveredRow.status ?? '-' }}
            </NTag>
          </dd>
        </div>
        <div>
          <dt>更新时间</dt>
          <dd>{{ formatDateTime(hoveredRow.updated_at) }}</dd>
        </div>
        <div v-if="hoveredRow.remark">
          <dt>备注</dt>
          <dd>{{ hoveredRow.remark }}</dd>
        </div>
      </div>
    </HoverInfoCard>

    <NModal
      v-model:show="showModal"
      preset="card"
      :title="modalTitle"
      style="width: 520px; max-width: 92vw"
      :mask-closable="false"
    >
      <NForm
        ref="formRef"
        :model="formModel"
        :rules="formRules"
        label-placement="left"
        label-width="90px"
        require-mark-placement="right-hanging"
      >
        <NFormItem label="样式名称" path="name">
          <NInput v-model:value="formModel.name" placeholder="请输入样式名称" maxlength="128" />
        </NFormItem>
        <NFormItem label="模板类型" path="template_type">
          <NSelect
            v-model:value="formModel.template_type"
            :options="TEMPLATE_TYPE_OPTIONS"
            placeholder="请选择模板类型"
            style="width: 100%"
          />
        </NFormItem>
        <NFormItem label="备注" path="remark">
          <NInput
            v-model:value="formModel.remark"
            type="textarea"
            placeholder="请输入备注（可选）"
            :autosize="{ minRows: 3, maxRows: 6 }"
            maxlength="500"
            show-count
          />
        </NFormItem>
      </NForm>
      <template #footer>
        <NSpace justify="end">
          <NButton @click="showModal = false" :disabled="submitting">取消</NButton>
          <NButton type="primary" :loading="submitting" @click="handleSubmit">
            {{ editingId ? '保存' : '确认新增' }}
          </NButton>
        </NSpace>
      </template>
    </NModal>
  </div>
</template>

<style scoped>
.invoice-design-list {
  display: flex;
  flex-direction: column;
  gap: 12px;
}

.kpi-card {
  padding: 16px;
  position: relative;
  overflow: hidden;
}

.kpi-card::before {
  content: '';
  position: absolute;
  left: 0;
  top: 0;
  bottom: 0;
  width: 3px;
  background: var(--kpi-color);
  border-radius: 0 2px 2px 0;
}

.kpi-card :deep(.n-statistic) {
  padding-left: 8px;
}

.kpi-card :deep(.n-statistic__label) {
  font-size: 13px;
  color: var(--text-color-2, var(--text-secondary));
  margin-bottom: 4px;
}

.kpi-card :deep(.n-statistic__value) {
  font-size: 24px;
  font-weight: 600;
  color: var(--kpi-color);
}

.filter-bar {
  display: flex;
  flex-wrap: wrap;
  gap: var(--space-sm, 8px);
  align-items: center;
  padding: var(--space-sm, 8px) var(--space-md, 16px);
  margin-bottom: 0;
}

@media (max-width: 768px) {
  .page-header--top {
    flex-direction: column;
    align-items: flex-start;
    gap: 12px;
  }

  .page-actions {
    width: 100%;
  }

  .filter-bar {
    flex-wrap: wrap;
  }

  .filter-bar > * {
    flex-shrink: 0;
  }
}
</style>
