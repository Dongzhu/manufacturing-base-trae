<script setup lang="ts">
/**
 * 海关缴款书列表
 */
import { ref, reactive, h } from 'vue'
import { useRouter } from 'vue-router'
import {
  NCard, NDataTable, NButton, NInput, NInputNumber, NTag, NSpace, NModal,
  NForm, NFormItem, NSelect, NDatePicker, NPopconfirm, NEmpty, NGrid, NGridItem,
  useMessage, useDialog, type DataTableColumns, type FormRules,
} from 'naive-ui'
import {
  listCustomsPayments,
  createCustomsPayment,
  updateCustomsPayment,
  deleteCustomsPayment,
  certifyCustomsPayment,
  revokeCustomsPayment,
  payCustomsPayment,
  getCustomsPaymentStats,
  type CustomsPayment,
  type CustomsPaymentStats,
} from '@/api/finance'
import HoverInfoCard from '@/components/HoverInfoCard.vue'
import { useWorkScope, useScopeReload } from '@/composables/useWorkScope'
import { useHoverInfo } from '@/composables/useHoverInfo'
import { useScrollX } from '@/composables/useScrollX'

const router = useRouter()
const message = useMessage()
const dialog = useDialog()
const { scopeParams } = useWorkScope()

const {
  hoveredItem: hoveredRow,
  cardStyle: hoverCardStyle,
  isVisible: hoverCardVisible,
  getRowProps,
  handleCardEnter,
  handleCardLeave,
} = useHoverInfo<CustomsPayment>({ cardClass: 'customs-payment-hover-info' })

const STATUS_OPTIONS = [
  { label: '待认证', value: 'pending' },
  { label: '已认证', value: 'certified' },
  { label: '已缴纳', value: 'paid' },
]

const STATUS_MAP: Record<string, { label: string; type: 'default' | 'info' | 'success' | 'warning' | 'error' }> = {
  pending: { label: '待认证', type: 'warning' },
  certified: { label: '已认证', type: 'info' },
  paid: { label: '已缴纳', type: 'success' },
}

const loading = ref(false)
const data = ref<CustomsPayment[]>([])
const total = ref(0)
const page = ref(1)
const pageSize = ref(20)
const keyword = ref('')
const statusFilter = ref<string | null>(null)

const stats = reactive<CustomsPaymentStats>({
  total_count: 0,
  pending_count: 0,
  paid_count: 0,
  total_amount: 0,
  pending_amount: 0,
})

const showModal = ref(false)
const modalTitle = ref('新增海关缴款书')
const formRef = ref<InstanceType<typeof NForm> | null>(null)
const submitting = ref(false)
const editingId = ref<string | null>(null)

interface FormModel {
  declaration_no: string
  amount: number | null
  payment_date: number | null
  remark: string
}

const formModel = reactive<FormModel>({
  declaration_no: '',
  amount: null,
  payment_date: null,
  remark: '',
})

const formRules: FormRules = {
  declaration_no: [{ required: true, message: '请输入报关单号', trigger: 'blur' }],
  amount: [
    { required: true, type: 'number', message: '请输入金额', trigger: 'blur' },
    { type: 'number', min: 0, message: '金额必须大于等于 0', trigger: 'blur' },
  ],
  payment_date: [{ required: true, type: 'number', message: '请选择缴纳日期', trigger: 'change' }],
}

function resetForm() {
  formModel.declaration_no = ''
  formModel.amount = null
  formModel.payment_date = null
  formModel.remark = ''
  editingId.value = null
}

function openCreateModal() {
  resetForm()
  modalTitle.value = '新增海关缴款书'
  showModal.value = true
}

function openEditModal(row: CustomsPayment) {
  resetForm()
  editingId.value = row.id
  modalTitle.value = '编辑海关缴款书'
  formModel.declaration_no = row.declaration_no
  formModel.amount = row.amount
  formModel.payment_date = row.payment_date ? new Date(row.payment_date).getTime() : null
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
    const payload: Partial<CustomsPayment> = {
      declaration_no: formModel.declaration_no.trim(),
      amount: Number(formModel.amount),
      payment_date: formModel.payment_date
        ? new Date(formModel.payment_date as number).toISOString().slice(0, 10)
        : undefined,
      remark: formModel.remark?.trim() || undefined,
    }
    if (editingId.value) {
      await updateCustomsPayment(editingId.value, payload)
      message.success('修改成功')
    } else {
      await createCustomsPayment(payload)
      message.success('新增成功')
    }
    showModal.value = false
    await refresh()
  } catch (e: any) {
    message.error(e?.response?.data?.message ?? e?.message ?? '操作失败')
  } finally {
    submitting.value = false
  }
}

async function loadList() {
  loading.value = true
  try {
    const res = await listCustomsPayments({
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

async function loadStats() {
  try {
    const res = await getCustomsPaymentStats()
    const s = res
    stats.total_count = s.total_count ?? 0
    stats.pending_count = s.pending_count ?? 0
    stats.paid_count = s.paid_count ?? 0
    stats.total_amount = s.total_amount ?? 0
    stats.pending_amount = s.pending_amount ?? 0
  } catch {
  }
}

async function refresh() {
  await Promise.all([loadList(), loadStats()])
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

async function handleCertify(row: CustomsPayment) {
  try {
    await certifyCustomsPayment(row.id)
    message.success('认证成功')
    await refresh()
  } catch (e: any) {
    message.error(e?.response?.data?.message ?? '认证失败')
  }
}

async function handleRevoke(row: CustomsPayment) {
  try {
    await revokeCustomsPayment(row.id)
    message.success('已撤销认证')
    await refresh()
  } catch (e: any) {
    message.error(e?.response?.data?.message ?? '撤销失败')
  }
}

async function handlePay(row: CustomsPayment) {
  try {
    await payCustomsPayment(row.id)
    message.success('缴纳成功')
    await refresh()
  } catch (e: any) {
    message.error(e?.response?.data?.message ?? '缴纳失败')
  }
}

async function handleDelete(row: CustomsPayment) {
  try {
    await deleteCustomsPayment(row.id)
    message.success('删除成功')
    await refresh()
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

const columns: DataTableColumns<CustomsPayment> = [
  { title: '报关单号', key: 'declaration_no', minWidth: 180, ellipsis: { tooltip: true } },
  { title: '缴纳日期', key: 'payment_date', width: 130, render: (r) => formatDate(r.payment_date) },
  { title: '金额', key: 'amount', width: 140, align: 'right', className: 'col-amount', render: (r) => formatAmount(r.amount) },
  {
    title: '状态',
    key: 'status',
    width: 110,
    render: (r) => {
      const s = STATUS_MAP[r.status] ?? { label: r.status ?? '-', type: 'default' as const }
      return h(NTag, { type: s.type, size: 'small', round: true, bordered: false }, { default: () => s.label })
    },
  },
  { title: '备注', key: 'remark', minWidth: 180, ellipsis: { tooltip: true }, render: (r) => r.remark ?? '-' },
  {
    title: '操作',
    key: 'actions',
    width: 280,
    fixed: 'right',
    render: (row) => {
      const actionBtns: any[] = []

      if (row.status === 'pending') {
        actionBtns.push(
          h(NButton, {
            size: 'small', type: 'primary', ghost: true,
            onClick: () => handleCertify(row),
          }, { default: () => '认证' }),
        )
      }

      if (row.status === 'certified') {
        actionBtns.push(
          h(NButton, {
            size: 'small', type: 'warning', ghost: true,
            onClick: () => handleRevoke(row),
          }, { default: () => '撤销认证' }),
          h(NButton, {
            size: 'small', type: 'success',
            onClick: () => {
              dialog.warning({
                title: '确认缴纳',
                content: `确认对报关单 ${row.declaration_no} 进行缴纳操作吗？金额：${formatAmount(row.amount)}`,
                positiveText: '确认缴纳',
                negativeText: '取消',
                onPositiveClick: () => handlePay(row),
              })
            },
          }, { default: () => '缴纳' }),
        )
      }

      if (row.status === 'paid') {
        actionBtns.push(
          h(NPopconfirm, {
            onPositiveClick: () => handleDelete(row),
          }, {
            trigger: () => h(NButton, { size: 'small', type: 'error', ghost: true }, { default: () => '删除' }),
            default: () => `确认删除报关单 ${row.declaration_no} 吗？`,
          }),
        )
      }

      if (row.status !== 'paid') {
        actionBtns.unshift(
          h(NButton, {
            size: 'small',
            onClick: () => openEditModal(row),
          }, { default: () => '编辑' }),
        )
      }

      return h(NSpace, { size: 6, wrap: false }, { default: () => actionBtns })
    },
  },
]

useScopeReload(() => {
  page.value = 1
  refresh()
}, { immediate: true })

const customsPaymentScrollX = useScrollX(columns, { fixedRightPadding: 48 })
</script>

<template>
  <div class="page customs-payment-page">
    <header class="page-header page-header--top">
      <div class="page-header__left">
        <button class="page-back-btn" @click="goBack">← 返回</button>
        <div class="page-title-block">
          <h2>海关缴款书</h2>
        </div>
        <p class="subtitle">管理海关进口增值税专用缴款书的认证与缴纳流程</p>
      </div>
      <div class="page-header__right">
        <NSpace class="page-actions">
          <NButton type="primary" @click="openCreateModal">
            <template #icon>+</template>
            新增缴款书
          </NButton>
        </NSpace>
      </div>
    </header>

    <NGrid :cols="4" :x-gap="16" :y-gap="16" responsive="screen" item-responsive class="kpi-grid">
      <NGridItem span="4 m:2 l:1">
        <NCard class="kpi-card" :bordered="false">
          <div class="kpi-label">总数</div>
          <div class="kpi-value">{{ stats.total_count }}</div>
          <div class="kpi-trend">条记录</div>
        </NCard>
      </NGridItem>
      <NGridItem span="4 m:2 l:1">
        <NCard class="kpi-card kpi-card--warning" :bordered="false">
          <div class="kpi-label">待认证</div>
          <div class="kpi-value kpi-value--warning">{{ stats.pending_count }}</div>
          <div class="kpi-trend">需及时处理</div>
        </NCard>
      </NGridItem>
      <NGridItem span="4 m:2 l:1">
        <NCard class="kpi-card kpi-card--success" :bordered="false">
          <div class="kpi-label">已缴纳</div>
          <div class="kpi-value kpi-value--success">{{ stats.paid_count }}</div>
          <div class="kpi-trend">条已完成</div>
        </NCard>
      </NGridItem>
      <NGridItem span="4 m:2 l:1">
        <NCard class="kpi-card kpi-card--accent" :bordered="false">
          <div class="kpi-label">待缴金额</div>
          <div class="kpi-value kpi-value--accent">{{ formatAmount(stats.pending_amount) }}</div>
          <div class="kpi-trend">待处理金额</div>
        </NCard>
      </NGridItem>
    </NGrid>

    <NCard class="table-card" :bordered="false">
      <template #header>
        <div class="filter-bar">
          <NSpace wrap :size="12">
            <NInput
              v-model:value="keyword"
              placeholder="搜索报关单号/备注"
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
          :row-key="(r: CustomsPayment) => r.id"
          :scroll-x="customsPaymentScrollX"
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
          <NEmpty description="暂无海关缴款书数据">
            <template #extra>
              <p class="desc">点击上方「新增缴款书」按钮创建第一条记录</p>
              <NButton type="primary" @click="openCreateModal">新增缴款书</NButton>
            </template>
          </NEmpty>
        </div>
      </div>
    </NCard>

    <HoverInfoCard
      :visible="hoverCardVisible && !!hoveredRow"
      :style="hoverCardStyle"
      class="customs-payment-hover-info"
      @mouseenter="handleCardEnter"
      @mouseleave="handleCardLeave"
    >
      <template #header>
        <span class="hover-info-card__code">{{ hoveredRow?.declaration_no }}</span>
        <NTag
          v-if="hoveredRow"
          size="small"
          :bordered="false"
          :type="STATUS_MAP[hoveredRow.status]?.type || 'default'"
        >
          {{ STATUS_MAP[hoveredRow.status]?.label || hoveredRow.status }}
        </NTag>
      </template>
      <div class="hover-info-card__grid" v-if="hoveredRow">
        <div>
          <dt>金额</dt>
          <dd class="amount">{{ formatAmount(hoveredRow.amount) }}</dd>
        </div>
        <div>
          <dt>缴纳日期</dt>
          <dd>{{ formatDate(hoveredRow.payment_date) }}</dd>
        </div>
        <div v-if="hoveredRow.remark" class="hover-info-card__full">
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
        <NFormItem label="报关单号" path="declaration_no">
          <NInput v-model:value="formModel.declaration_no" placeholder="请输入报关单号" maxlength="64" />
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
        <NFormItem label="缴纳日期" path="payment_date">
          <NDatePicker
            v-model:value="formModel.payment_date"
            type="date"
            value-format="timestamp"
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
.customs-payment-page {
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

@media (max-width: 767px) {
  .customs-payment-page {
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
