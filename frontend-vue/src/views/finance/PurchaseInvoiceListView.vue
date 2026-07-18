<script setup lang="ts">
/**
 * 采购发票列表
 */
import { ref, reactive, h, computed } from 'vue'
import { useRouter } from 'vue-router'
import {
  NCard, NDataTable, NButton, NInput, NInputNumber, NTag, NSpace, NModal,
  NForm, NFormItem, NSelect, NDatePicker, NPopconfirm, NEmpty, NGrid, NGridItem,
  useMessage, type DataTableColumns, type FormRules,
} from 'naive-ui'
import {
  listPurchaseInvoices,
  createPurchaseInvoice,
  updatePurchaseInvoice,
  deletePurchaseInvoice,
  certifyPurchaseInvoice,
  revokeCertPurchaseInvoice,
  type PurchaseInvoice,
} from '@/api/finance'
import HoverInfoCard from '@/components/HoverInfoCard.vue'
import { useWorkScope, useScopeReload } from '@/composables/useWorkScope'
import { useHoverInfo } from '@/composables/useHoverInfo'
import { useScrollX } from '@/composables/useScrollX'

const router = useRouter()
const message = useMessage()
const { scopeParams } = useWorkScope()

const {
  hoveredItem: hoveredRow,
  cardStyle: hoverCardStyle,
  isVisible: hoverCardVisible,
  getRowProps,
  handleCardEnter,
  handleCardLeave,
} = useHoverInfo<PurchaseInvoice>({ cardClass: 'purchase-invoice-hover-info' })

const STATUS_OPTIONS = [
  { label: '待认证', value: 'pending' },
  { label: '已认证', value: 'verified' },
]

const STATUS_MAP: Record<string, { label: string; type: 'default' | 'info' | 'success' | 'warning' | 'error' }> = {
  pending: { label: '待认证', type: 'warning' },
  verified: { label: '已认证', type: 'success' },
}

const loading = ref(false)
const data = ref<PurchaseInvoice[]>([])
const total = ref(0)
const page = ref(1)
const pageSize = ref(20)
const keyword = ref('')
const statusFilter = ref<string | null>(null)

const stats = computed(() => {
  const pendingCount = data.value.filter(i => i.status === 'pending').length
  const verifiedCount = data.value.filter(i => i.status === 'verified').length
  const totalAmount = data.value.reduce((sum, i) => sum + (i.amount ?? 0), 0)
  const totalTax = data.value.reduce((sum, i) => sum + (i.tax_amount ?? 0), 0)
  return {
    totalCount: total.value,
    pendingCount,
    verifiedCount,
    totalAmount,
    totalTax,
  }
})

const showModal = ref(false)
const modalTitle = ref('新增采购发票')
const formRef = ref<InstanceType<typeof NForm> | null>(null)
const submitting = ref(false)
const editingId = ref<string | null>(null)

interface FormModel {
  invoice_no: string
  supplier_name: string
  amount: number | null
  tax_amount: number | null
  invoice_date: number | null
}

const formModel = reactive<FormModel>({
  invoice_no: '',
  supplier_name: '',
  amount: null,
  tax_amount: null,
  invoice_date: null,
})

const formRules: FormRules = {
  invoice_no: [{ required: true, message: '请输入发票号', trigger: 'blur' }],
  supplier_name: [{ required: true, message: '请输入供应商', trigger: 'blur' }],
  amount: [
    { required: true, type: 'number', message: '请输入金额', trigger: 'blur' },
    { type: 'number', min: 0, message: '金额必须大于等于 0', trigger: 'blur' },
  ],
  tax_amount: [
    { type: 'number', min: 0, message: '税额必须大于等于 0', trigger: 'blur' },
  ],
}

function resetForm() {
  formModel.invoice_no = ''
  formModel.supplier_name = ''
  formModel.amount = null
  formModel.tax_amount = null
  formModel.invoice_date = null
  editingId.value = null
}

function openCreateModal() {
  resetForm()
  modalTitle.value = '新增采购发票'
  showModal.value = true
}

function openEditModal(row: PurchaseInvoice) {
  resetForm()
  editingId.value = row.id
  modalTitle.value = '编辑采购发票'
  formModel.invoice_no = row.invoice_no
  formModel.supplier_name = row.supplier_name
  formModel.amount = row.amount
  formModel.tax_amount = row.tax_amount ?? null
  formModel.invoice_date = row.invoice_date ? new Date(row.invoice_date).getTime() : null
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
    const payload: Partial<PurchaseInvoice> = {
      invoice_no: formModel.invoice_no.trim(),
      supplier_name: formModel.supplier_name.trim(),
      amount: Number(formModel.amount),
      tax_amount: formModel.tax_amount != null ? Number(formModel.tax_amount) : undefined,
      invoice_date: formModel.invoice_date
        ? new Date(formModel.invoice_date as number).toISOString().slice(0, 10)
        : undefined,
    }
    if (editingId.value) {
      await updatePurchaseInvoice(editingId.value, payload)
      message.success('修改成功')
    } else {
      await createPurchaseInvoice(payload)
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
    const res = await listPurchaseInvoices({
      page: page.value,
      page_size: pageSize.value,
      keyword: keyword.value.trim() || undefined,
      status: statusFilter.value ?? undefined,
      ...scopeParams.value,
    })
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

async function handleCertify(row: PurchaseInvoice) {
  try {
    await certifyPurchaseInvoice(row.id)
    message.success('认证成功')
    await loadList()
  } catch (e: any) {
    message.error(e?.response?.data?.message ?? '认证失败')
  }
}

async function handleRevoke(row: PurchaseInvoice) {
  try {
    await revokeCertPurchaseInvoice(row.id)
    message.success('已撤销认证')
    await loadList()
  } catch (e: any) {
    message.error(e?.response?.data?.message ?? '撤销失败')
  }
}

async function handleDelete(row: PurchaseInvoice) {
  try {
    await deletePurchaseInvoice(row.id)
    message.success('删除成功')
    await loadList()
  } catch (e: any) {
    message.error(e?.response?.data?.message ?? '删除失败')
  }
}

function formatAmount(v: number | undefined | null) {
  if (v == null || Number.isNaN(v)) return '¥0.00'
  return `¥${Number(v).toFixed(2)}`
}

function formatDate(v: string | undefined | null) {
  if (!v) return '-'
  return v.slice(0, 10)
}

function goBack() {
  router.back()
}

const columns: DataTableColumns<PurchaseInvoice> = [
  { title: '发票号', key: 'invoice_no', minWidth: 160, ellipsis: { tooltip: true } },
  { title: '供应商', key: 'supplier_name', minWidth: 180, ellipsis: { tooltip: true } },
  { title: '金额', key: 'amount', width: 140, align: 'right', className: 'col-amount', render: (r) => formatAmount(r.amount) },
  { title: '税额', key: 'tax_amount', width: 140, align: 'right', className: 'col-amount col-amount--subtle', render: (r) => formatAmount(r.tax_amount) },
  { title: '开票日期', key: 'invoice_date', width: 130, render: (r) => formatDate(r.invoice_date) },
  {
    title: '状态',
    key: 'status',
    width: 110,
    render: (r) => {
      const s = STATUS_MAP[r.status] ?? { label: r.status ?? '-', type: 'default' as const }
      return h(NTag, { type: s.type, size: 'small', round: true, bordered: false }, { default: () => s.label })
    },
  },
  {
    title: '操作',
    key: 'actions',
    width: 260,
    fixed: 'right',
    render: (row) => {
      const actionBtns: any[] = []

      actionBtns.push(
        h(NButton, {
          size: 'small',
          onClick: () => openEditModal(row),
        }, { default: () => '编辑' }),
      )

      if (row.status === 'pending') {
        actionBtns.push(
          h(NButton, {
            size: 'small', type: 'primary', ghost: true,
            onClick: () => handleCertify(row),
          }, { default: () => '认证' }),
        )
      }

      if (row.status === 'verified') {
        actionBtns.push(
          h(NButton, {
            size: 'small', type: 'warning', ghost: true,
            onClick: () => handleRevoke(row),
          }, { default: () => '撤销认证' }),
        )
      }

      actionBtns.push(
        h(NPopconfirm, {
          onPositiveClick: () => handleDelete(row),
        }, {
          trigger: () => h(NButton, { size: 'small', type: 'error', ghost: true }, { default: () => '删除' }),
          default: () => `确认删除发票 ${row.invoice_no} 吗？`,
        }),
      )

      return h(NSpace, { size: 6, wrap: false }, { default: () => actionBtns })
    },
  },
]

useScopeReload(() => {
  page.value = 1
  loadList()
}, { immediate: true })

const purchaseInvoiceScrollX = useScrollX(columns, { fixedRightPadding: 48 })
</script>

<template>
  <div class="page purchase-invoice-page">
    <header class="page-header page-header--top">
      <div class="page-header__left">
        <button class="page-back-btn" @click="goBack">← 返回</button>
        <div class="page-title-block">
          <h2>采购进项发票</h2>
        </div>
        <p class="subtitle">管理采购进项增值税专用发票，跟踪发票认证状态</p>
      </div>
      <div class="page-header__right">
        <NSpace class="page-actions">
          <NButton type="primary" @click="openCreateModal">
            <template #icon>+</template>
            新增发票
          </NButton>
        </NSpace>
      </div>
    </header>

    <NGrid :cols="4" :x-gap="16" :y-gap="16" responsive="screen" item-responsive class="kpi-grid">
      <NGridItem span="4 m:2 l:1">
        <NCard class="kpi-card" :bordered="false">
          <div class="kpi-label">总数</div>
          <div class="kpi-value">{{ stats.totalCount }}</div>
          <div class="kpi-trend">条记录</div>
        </NCard>
      </NGridItem>
      <NGridItem span="4 m:2 l:1">
        <NCard class="kpi-card kpi-card--warning" :bordered="false">
          <div class="kpi-label">待认证</div>
          <div class="kpi-value kpi-value--warning">{{ stats.pendingCount }}</div>
          <div class="kpi-trend">需及时认证</div>
        </NCard>
      </NGridItem>
      <NGridItem span="4 m:2 l:1">
        <NCard class="kpi-card kpi-card--success" :bordered="false">
          <div class="kpi-label">已认证</div>
          <div class="kpi-value kpi-value--success">{{ stats.verifiedCount }}</div>
          <div class="kpi-trend">条已完成</div>
        </NCard>
      </NGridItem>
      <NGridItem span="4 m:2 l:1">
        <NCard class="kpi-card kpi-card--accent" :bordered="false">
          <div class="kpi-label">本页金额/税额</div>
          <div class="kpi-value kpi-value--accent" style="font-size: clamp(18px, 3vw, 22px);">
            {{ formatAmount(stats.totalAmount) }}
          </div>
          <div class="kpi-trend">税额：{{ formatAmount(stats.totalTax) }}</div>
        </NCard>
      </NGridItem>
    </NGrid>

    <NCard class="table-card" :bordered="false">
      <template #header>
        <div class="filter-bar">
          <NSpace wrap :size="12">
            <NInput
              v-model:value="keyword"
              placeholder="搜索发票号/供应商"
              clearable
              style="width: 240px"
              @keyup.enter="handleSearch"
            />
            <NSelect
              v-model:value="statusFilter"
              :options="STATUS_OPTIONS"
              placeholder="状态筛选"
              clearable
              style="width: 150px"
              @update:value="handleSearch"
            />
            <NButton type="primary" @click="handleSearch">搜索</NButton>
            <NButton @click="handleReset">重置</NButton>
          </NSpace>
        </div>
      </template>

      <div class="table-wrap">
        <NDataTable
          v-if="data.length > 0 || loading"
          :columns="columns"
          :data="data"
          :loading="loading"
          :row-key="(r: PurchaseInvoice) => r.id"
          :scroll-x="purchaseInvoiceScrollX"
          :row-props="getRowProps"
          striped
          remote
          :pagination="{
            page,
            pageSize,
            itemCount: total,
            showSizePicker: true,
            pageSizes: [10, 20, 50, 100],
            prefix: ({ itemCount }) => `共 ${itemCount} 条`,
            onUpdatePage: handlePageChange,
            onUpdatePageSize: handlePageSizeChange,
          }"
        />
        <div v-else class="empty-hint empty-hint--compact">
          <NEmpty description="暂无采购发票数据">
            <template #extra>
              <p class="desc">点击上方「新增发票」按钮创建第一条记录</p>
              <NButton type="primary" @click="openCreateModal">新增发票</NButton>
            </template>
          </NEmpty>
        </div>
      </div>
    </NCard>

    <HoverInfoCard
      :visible="hoverCardVisible && !!hoveredRow"
      :style="hoverCardStyle"
      class="purchase-invoice-hover-info"
      @mouseenter="handleCardEnter"
      @mouseleave="handleCardLeave"
    >
      <template #header>
        <span class="hover-info-card__code">{{ hoveredRow?.invoice_no }}</span>
        <NTag
          v-if="hoveredRow"
          size="small"
          :bordered="false"
          :type="STATUS_MAP[hoveredRow.status]?.type || 'default'"
        >
          {{ STATUS_MAP[hoveredRow.status]?.label || hoveredRow.status }}
        </NTag>
      </template>
      <div class="hover-info-card__title">{{ hoveredRow?.supplier_name || '—' }}</div>
      <div class="hover-info-card__grid" v-if="hoveredRow">
        <div>
          <dt>发票金额</dt>
          <dd class="amount">{{ formatAmount(hoveredRow.amount) }}</dd>
        </div>
        <div>
          <dt>税额</dt>
          <dd>{{ formatAmount(hoveredRow.tax_amount) }}</dd>
        </div>
        <div>
          <dt>开票日期</dt>
          <dd>{{ formatDate(hoveredRow.invoice_date) }}</dd>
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
        <NFormItem label="发票号" path="invoice_no">
          <NInput v-model:value="formModel.invoice_no" placeholder="请输入发票号" maxlength="64" />
        </NFormItem>
        <NFormItem label="供应商" path="supplier_name">
          <NInput v-model:value="formModel.supplier_name" placeholder="请输入供应商名称" maxlength="128" />
        </NFormItem>
        <NFormItem label="金额" path="amount">
          <NInputNumber
            v-model:value="formModel.amount"
            placeholder="请输入金额"
            :min="0"
            :precision="2"
            :step="0.01"
            style="width: 100%"
          >
            <template #prefix>¥</template>
          </NInputNumber>
        </NFormItem>
        <NFormItem label="税额" path="tax_amount">
          <NInputNumber
            v-model:value="formModel.tax_amount"
            placeholder="请输入税额（可选）"
            :min="0"
            :precision="2"
            :step="0.01"
            style="width: 100%"
          >
            <template #prefix>¥</template>
          </NInputNumber>
        </NFormItem>
        <NFormItem label="开票日期" path="invoice_date">
          <NDatePicker
            v-model:value="formModel.invoice_date"
            type="date"
            value-format="timestamp"
            style="width: 100%"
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
.purchase-invoice-page {
  padding: var(--space-md);
  display: flex;
  flex-direction: column;
  gap: var(--space-md);
}

.page-back-btn {
  background: none;
  border: none;
  color: var(--text-secondary);
  cursor: pointer;
  font-size: var(--font-size-sm);
  margin-bottom: var(--space-xs);
  padding: 4px 8px;
  border-radius: var(--radius-sm);
  transition: background 0.15s, color 0.15s;
}

.page-back-btn:hover {
  background: var(--color-bg-hover);
  color: var(--text-primary);
}

.kpi-grid {
  margin-bottom: 0;
}

.kpi-card {
  border-radius: var(--radius-md);
  transition: transform 0.2s ease, box-shadow 0.2s ease;
}

.kpi-card:hover {
  transform: translateY(-2px);
}

.kpi-label {
  color: var(--text-secondary);
  font-size: var(--font-size-sm);
  margin-bottom: var(--space-xs);
  font-weight: 500;
}

.kpi-value {
  font-size: clamp(22px, 4vw, 28px);
  font-weight: 700;
  color: var(--text-primary);
  line-height: 1.2;
  margin-bottom: 4px;
}

.kpi-trend {
  font-size: var(--font-size-sm);
  color: var(--text-secondary);
}

.kpi-value--warning {
  color: var(--color-warning);
}

.kpi-value--success {
  color: var(--color-success);
}

.kpi-value--accent {
  color: var(--color-primary);
}

.kpi-card--warning {
  border-left: 3px solid var(--color-warning);
}

.kpi-card--success {
  border-left: 3px solid var(--color-success);
}

.kpi-card--accent {
  border-left: 3px solid var(--color-primary);
}

.table-card {
  border-radius: var(--radius-md);
}

.filter-bar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  flex-wrap: wrap;
  gap: var(--space-sm);
  padding: var(--space-sm) 0;
}

:deep(.col-amount) {
  font-family: var(--font-mono, monospace);
  font-weight: 600;
  color: var(--text-primary);
}

:deep(.col-amount--subtle) {
  font-weight: 500;
  color: var(--text-secondary);
}

@media (max-width: 767px) {
  .purchase-invoice-page {
    padding: var(--space-sm);
    gap: var(--space-sm);
  }

  .filter-bar {
    flex-direction: column;
    align-items: stretch;
  }

  .filter-bar .n-input,
  .filter-bar .n-select {
    width: 100% !important;
  }
}
</style>
