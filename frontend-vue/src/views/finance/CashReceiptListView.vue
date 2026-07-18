<script setup lang="ts">
/**
 * 收付款单列表
 */
import { ref, reactive, h, computed } from 'vue'
import { useRouter } from 'vue-router'
import {
  NCard, NDataTable, NButton, NInput, NInputNumber, NTag, NSpace, NModal,
  NForm, NFormItem, NSelect, NDatePicker, NPopconfirm, NTabs, NTabPane,
  useMessage, useDialog, type DataTableColumns, type FormRules,
} from 'naive-ui'
import {
  listCashReceipts,
  createCashReceipt,
  updateCashReceipt,
  deleteCashReceipt,
  submitCashReceipt,
  approveCashReceipt,
  rejectCashReceipt,
  postCashReceipt,
  cancelCashReceipt,
  CASH_RECEIPT_FUND_LABELS,
  CASH_RECEIPT_STATUS_LABELS,
  type CashReceipt,
  type CashReceiptDirection,
  type CashReceiptFundType,
  type CashReceiptStatus,
} from '@/api/finance'
import { useWorkScope, useScopeReload } from '@/composables/useWorkScope'
import { useScrollX } from '@/composables/useScrollX'
import { useHoverInfo } from '@/composables/useHoverInfo'
import { useBreakpoints } from '@/composables/useBreakpoints'
import CollapsibleTreeSidebar from '@/components/CollapsibleTreeSidebar.vue'
import ProjectScopeTreeSelect from '@/components/ProjectScopeTreeSelect.vue'
import HoverInfoCard from '@/components/HoverInfoCard.vue'

const router = useRouter()
const message = useMessage()
const dialog = useDialog()
const { isMobile } = useBreakpoints()
const { scopeParams } = useWorkScope()

const {
  hoveredItem: hoveredRow,
  cardStyle: hoverCardStyle,
  isVisible: hoverCardVisible,
  getRowProps,
  handleCardEnter,
  handleCardLeave,
} = useHoverInfo<CashReceipt>({ cardClass: 'cash-receipt-hover-info' })

// ========== 常量定义 ==========

const DIRECTION_OPTIONS = [
  { label: '收款', value: 'receivable' },
  { label: '付款', value: 'payable' },
]

const DIRECTION_LABELS: Record<CashReceiptDirection, { label: string; type: 'default' | 'info' | 'success' | 'warning' | 'error' }> = {
  receivable: { label: '收款', type: 'success' },
  payable: { label: '付款', type: 'warning' },
}

const FUND_TYPE_OPTIONS = computed(() =>
  (Object.keys(CASH_RECEIPT_FUND_LABELS) as CashReceiptFundType[]).map((k) => ({
    label: CASH_RECEIPT_FUND_LABELS[k],
    value: k,
  })),
)

const STATUS_OPTIONS = computed(() =>
  (Object.keys(CASH_RECEIPT_STATUS_LABELS) as CashReceiptStatus[]).map((k) => ({
    label: CASH_RECEIPT_STATUS_LABELS[k].label,
    value: k,
  })),
)

const PAYMENT_METHOD_OPTIONS = [
  { label: '银行转账', value: 'bank_transfer' },
  { label: '现金', value: 'cash' },
  { label: '支票', value: 'check' },
]

// ========== KPI统计 ==========
const kpiLoading = ref(false)
const kpiData = ref<CashReceipt[]>([])

const kpiStats = computed(() => {
  const total = kpiData.value.reduce((s, x) => s + (x.amount ?? 0), 0)
  const received = kpiData.value
    .filter(x => ['approved', 'posted', 'reconciled'].includes(x.status))
    .reduce((s, x) => s + (x.amount ?? 0), 0)
  const pending = kpiData.value
    .filter(x => x.status === 'submitted')
    .reduce((s, x) => s + (x.amount ?? 0), 0)
  const count = kpiData.value.length
  return { total, received, pending, count }
})

async function loadKpi() {
  kpiLoading.value = true
  try {
    const res = await listCashReceipts({
      page: 1,
      page_size: 1000,
      ...(directionTab.value !== 'all' ? { direction: directionTab.value } : {}),
      ...(fundTypeFilter.value ? { fund_type: fundTypeFilter.value } : {}),
      ...scopeParams.value,
    })
    kpiData.value = res.items ?? []
  } catch (e) {
    // silent fail for KPI
  } finally {
    kpiLoading.value = false
  }
}

function formatAmount(v: number | undefined | null): string {
  if (v == null || Number.isNaN(v)) return '¥0.00'
  return `¥${Number(v).toFixed(2).replace(/\B(?=(\d{3})+(?!\d))/g, ',')}`
}

function formatNumber(v: number | undefined | null): string {
  if (v == null || Number.isNaN(v)) return '0.00'
  return Number(v).toFixed(2).replace(/\B(?=(\d{3})+(?!\d))/g, ',')
}

// ========== 列表状态 ==========

const loading = ref(false)
const data = ref<CashReceipt[]>([])
const total = ref(0)
const page = ref(1)
const pageSize = ref(20)
const keyword = ref('')
const directionTab = ref<CashReceiptDirection | 'all'>('all')
const fundTypeFilter = ref<CashReceiptFundType | null>(null)
const statusFilter = ref<CashReceiptStatus | string | null>(null)

// ========== 弹窗表单 ==========

const showModal = ref(false)
const showDirSelect = ref(false)
const modalTitle = ref('新增收付款单')
const formRef = ref<InstanceType<typeof NForm> | null>(null)
const submitting = ref(false)
const editingId = ref<string | null>(null)

interface FormModel {
  direction: CashReceiptDirection | null
  fund_type: CashReceiptFundType | null
  counterparty_name: string
  amount: number | null
  payment_method: string | null
  receipt_date: number | null
  remark: string
}

const formModel = reactive<FormModel>({
  direction: null,
  fund_type: null,
  counterparty_name: '',
  amount: null,
  payment_method: null,
  receipt_date: null,
  remark: '',
})

const formRules: FormRules = {
  direction: [{ required: true, message: '请选择方向', trigger: 'change' }],
  fund_type: [{ required: true, message: '请选择资金类型', trigger: 'change' }],
  counterparty_name: [{ required: true, message: '请输入往来单位', trigger: 'blur' }],
  amount: [
    { required: true, type: 'number', message: '请输入金额', trigger: 'blur' },
    { type: 'number', min: 0, message: '金额必须大于等于 0', trigger: 'blur' },
  ],
  receipt_date: [{ required: true, type: 'number', message: '请选择收付款日期', trigger: 'change' }],
}

function resetForm() {
  formModel.direction = null
  formModel.fund_type = null
  formModel.counterparty_name = ''
  formModel.amount = null
  formModel.payment_method = null
  formModel.receipt_date = null
  formModel.remark = ''
  editingId.value = null
}

function openDirSelect() {
  resetForm()
  showDirSelect.value = true
}

function chooseDirection(dir: CashReceiptDirection) {
  formModel.direction = dir
  showDirSelect.value = false
  modalTitle.value = dir === 'receivable' ? '新增收款单' : '新增付款单'
  showModal.value = true
}

function openEditModal(row: CashReceipt) {
  resetForm()
  editingId.value = row.id
  modalTitle.value = '编辑收付款单'
  formModel.direction = row.direction
  formModel.fund_type = row.fund_type
  formModel.counterparty_name = row.counterparty_name ?? ''
  formModel.amount = row.amount
  formModel.payment_method = row.payment_method ?? null
  formModel.receipt_date = row.receipt_date ? new Date(row.receipt_date).getTime() : null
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
    const payload: Partial<CashReceipt> = {
      direction: formModel.direction ?? undefined,
      fund_type: formModel.fund_type ?? undefined,
      counterparty_name: formModel.counterparty_name.trim(),
      amount: Number(formModel.amount),
      payment_method: formModel.payment_method ?? undefined,
      receipt_date: formModel.receipt_date
        ? new Date(formModel.receipt_date as number).toISOString().slice(0, 10)
        : undefined,
      remark: formModel.remark?.trim() || undefined,
    }
    if (editingId.value) {
      await updateCashReceipt(editingId.value, payload)
      message.success('修改成功')
    } else {
      await createCashReceipt(payload)
      message.success('新增成功')
    }
    showModal.value = false
    await loadList()
    await loadKpi()
  } catch (e: any) {
    message.error(e?.response?.data?.message ?? e?.message ?? '操作失败')
  } finally {
    submitting.value = false
  }
}

// ========== 数据加载 ==========

async function loadList() {
  loading.value = true
  try {
    const res = await listCashReceipts({
      page: page.value,
      page_size: pageSize.value,
      keyword: keyword.value.trim() || undefined,
      direction: directionTab.value === 'all' ? undefined : directionTab.value,
      fund_type: fundTypeFilter.value ?? undefined,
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
  loadKpi()
}

function handleReset() {
  keyword.value = ''
  directionTab.value = 'all'
  fundTypeFilter.value = null
  statusFilter.value = null
  page.value = 1
  loadList()
  loadKpi()
}

function handleDirectionTabChange(name: CashReceiptDirection | 'all') {
  directionTab.value = name
  page.value = 1
  loadList()
  loadKpi()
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

// ========== 审批流操作 ==========

async function handleSubmitForApproval(row: CashReceipt) {
  try {
    await submitCashReceipt(row.id)
    message.success('提交成功，等待审核')
    await loadList()
    await loadKpi()
  } catch (e: any) {
    message.error(e?.response?.data?.message ?? '提交失败')
  }
}

async function handleApprove(row: CashReceipt) {
  try {
    await approveCashReceipt(row.id)
    message.success('审核通过')
    await loadList()
    await loadKpi()
  } catch (e: any) {
    message.error(e?.response?.data?.message ?? '审核失败')
  }
}

function handleReject(row: CashReceipt) {
  dialog.warning({
    title: '退回确认',
    content: `确认退回 ${row.receipt_no} 吗？退回后单据将变为"已退回"状态，可重新编辑。`,
    positiveText: '确认退回',
    negativeText: '取消',
    onPositiveClick: async () => {
      try {
        await rejectCashReceipt(row.id)
        message.success('已退回')
        await loadList()
        await loadKpi()
      } catch (e: any) {
        message.error(e?.response?.data?.message ?? '退回失败')
      }
    },
  })
}

async function handlePost(row: CashReceipt) {
  try {
    await postCashReceipt(row.id)
    message.success('记账成功')
    await loadList()
    await loadKpi()
  } catch (e: any) {
    message.error(e?.response?.data?.message ?? '记账失败')
  }
}

function handleCancel(row: CashReceipt) {
  dialog.error({
    title: '作废确认',
    content: `确认作废 ${row.receipt_no} 吗？作废后单据不可恢复。`,
    positiveText: '确认作废',
    negativeText: '取消',
    onPositiveClick: async () => {
      try {
        await cancelCashReceipt(row.id)
        message.success('已作废')
        await loadList()
        await loadKpi()
      } catch (e: any) {
        message.error(e?.response?.data?.message ?? '作废失败')
      }
    },
  })
}

async function handleDelete(row: CashReceipt) {
  try {
    await deleteCashReceipt(row.id)
    message.success('删除成功')
    await loadList()
    await loadKpi()
  } catch (e: any) {
    message.error(e?.response?.data?.message ?? '删除失败')
  }
}

function formatDate(v: string | undefined | null) {
  if (!v) return '-'
  return v.slice(0, 10)
}

// ========== 表格列定义 ==========

const columns: DataTableColumns<CashReceipt> = [
  { title: '单号', key: 'receipt_no', minWidth: 160, ellipsis: { tooltip: true }, fixed: 'left' },
  {
    title: '方向',
    key: 'direction',
    width: 80,
    render: (r) => {
      const d = DIRECTION_LABELS[r.direction]
      return h(NTag, { type: d.type, size: 'small', round: true }, { default: () => d.label })
    },
  },
  {
    title: '资金类型',
    key: 'fund_type',
    width: 100,
    render: (r) => CASH_RECEIPT_FUND_LABELS[r.fund_type] ?? r.fund_type,
  },
  { title: '往来单位', key: 'counterparty_name', minWidth: 180, ellipsis: { tooltip: true }, render: (r) => r.counterparty_name ?? '-' },
  { title: '金额', key: 'amount', width: 140, align: 'right', render: (r) => h('span', { class: 'amount-cell' }, formatAmount(r.amount)) },
  { title: '收付款日期', key: 'receipt_date', width: 120, render: (r) => formatDate(r.receipt_date) },
  {
    title: '状态',
    key: 'status',
    width: 100,
    render: (r) => {
      const s = CASH_RECEIPT_STATUS_LABELS[r.status] ?? { label: r.status ?? '-', type: 'default' as const }
      return h(NTag, { type: s.type, size: 'small', round: true }, { default: () => s.label })
    },
  },
  {
    title: '操作',
    key: 'actions',
    width: 320,
    fixed: 'right',
    render: (row) => {
      const actionBtns: any[] = []

      if (row.status === 'draft') {
        actionBtns.push(
          h(NButton, {
            size: 'small', type: 'primary', ghost: true,
            onClick: () => openEditModal(row),
          }, { default: () => '编辑' }),
          h(NButton, {
            size: 'small', type: 'success',
            onClick: () => handleSubmitForApproval(row),
          }, { default: () => '提交' }),
          h(NPopconfirm, {
            onPositiveClick: () => handleDelete(row),
          }, {
            trigger: () => h(NButton, { size: 'small', type: 'error', ghost: true }, { default: () => '删除' }),
            default: () => `确认删除 ${row.receipt_no} 吗？`,
          }),
        )
      }

      if (row.status === 'submitted') {
        actionBtns.push(
          h(NButton, {
            size: 'small', type: 'success',
            onClick: () => {
              dialog.info({
                title: '审核通过',
                content: `确认审核通过 ${row.receipt_no} 吗？金额：${formatAmount(row.amount)}`,
                positiveText: '确认通过',
                negativeText: '取消',
                onPositiveClick: () => handleApprove(row),
              })
            },
          }, { default: () => '审核通过' }),
          h(NButton, {
            size: 'small', type: 'warning', ghost: true,
            onClick: () => handleReject(row),
          }, { default: () => '退回' }),
        )
      }

      if (row.status === 'approved') {
        actionBtns.push(
          h(NButton, {
            size: 'small', type: 'primary',
            onClick: () => {
              dialog.info({
                title: '确认记账',
                content: `确认对 ${row.receipt_no} 进行记账操作吗？金额：${formatAmount(row.amount)}`,
                positiveText: '确认记账',
                negativeText: '取消',
                onPositiveClick: () => handlePost(row),
              })
            },
          }, { default: () => '记账' }),
          h(NButton, {
            size: 'small', type: 'error', ghost: true,
            onClick: () => handleCancel(row),
          }, { default: () => '作废' }),
        )
      }

      if (row.status === 'posted') {
        actionBtns.push(
          h(NButton, {
            size: 'small', type: 'default', disabled: true,
          }, { default: () => '已记账' }),
          h(NButton, {
            size: 'small', type: 'error', ghost: true,
            onClick: () => handleCancel(row),
          }, { default: () => '作废' }),
        )
      }

      if (row.status === 'rejected') {
        actionBtns.push(
          h(NButton, {
            size: 'small', type: 'primary', ghost: true,
            onClick: () => openEditModal(row),
          }, { default: () => '编辑' }),
          h(NPopconfirm, {
            onPositiveClick: () => handleDelete(row),
          }, {
            trigger: () => h(NButton, { size: 'small', type: 'error', ghost: true }, { default: () => '删除' }),
            default: () => `确认删除 ${row.receipt_no} 吗？`,
          }),
        )
      }

      if (row.status === 'cancelled') {
        actionBtns.push(
          h(NPopconfirm, {
            onPositiveClick: () => handleDelete(row),
          }, {
            trigger: () => h(NButton, { size: 'small', type: 'error', ghost: true }, { default: () => '删除' }),
            default: () => `确认删除已作废单据 ${row.receipt_no} 吗？`,
          }),
        )
      }

      if (row.status === 'reconciled') {
        actionBtns.push(
          h(NTag, { type: 'success', size: 'small', bordered: false, round: true }, { default: () => '已核销' }),
        )
      }

      return h(NSpace, { size: 6, wrap: false }, { default: () => actionBtns })
    },
  },
]

const tableScrollX = useScrollX(columns as any, { fixedRightPadding: 48 })

useScopeReload(() => { page.value = 1; loadList(); loadKpi() }, { immediate: true })
</script>

<template>
  <div class="page cash-receipt-page">
    <header class="page-header">
      <div class="page-title-block">
        <NButton quaternary class="page-back" @click="router.back()">← 返回</NButton>
        <h2>收付款单</h2>
      </div>
    </header>

    <!-- KPI统计卡片 -->
    <NGrid :cols="isMobile ? 1 : 4" :x-gap="16" :y-gap="16" responsive="screen" item-responsive class="kpi-grid">
      <NGi :span="isMobile ? 1 : 1">
        <NCard class="kpi-card kpi-card--primary" :loading="kpiLoading" :bordered="false">
          <div class="kpi-label">总金额</div>
          <div class="kpi-value">{{ formatAmount(kpiStats.total) }}</div>
          <div class="kpi-desc">累计收付款总额</div>
        </NCard>
      </NGi>
      <NGi :span="isMobile ? 1 : 1">
        <NCard class="kpi-card kpi-card--success" :loading="kpiLoading" :bordered="false">
          <div class="kpi-label">已完成</div>
          <div class="kpi-value">{{ formatAmount(kpiStats.received) }}</div>
          <div class="kpi-desc">已审核/已记账</div>
        </NCard>
      </NGi>
      <NGi :span="isMobile ? 1 : 1">
        <NCard class="kpi-card kpi-card--warning" :loading="kpiLoading" :bordered="false">
          <div class="kpi-label">待审核</div>
          <div class="kpi-value">{{ formatAmount(kpiStats.pending) }}</div>
          <div class="kpi-desc">等待审核处理</div>
        </NCard>
      </NGi>
      <NGi :span="isMobile ? 1 : 1">
        <NCard class="kpi-card kpi-card--info" :loading="kpiLoading" :bordered="false">
          <div class="kpi-label">单据数</div>
          <div class="kpi-value kpi-value--count">{{ kpiStats.count }}</div>
          <div class="kpi-desc">总单据数量</div>
        </NCard>
      </NGi>
    </NGrid>

    <!-- 审批流程说明条 -->
    <NCard class="flow-card" size="small" :bordered="false">
      <div class="flow-bar">
        <span class="flow-label">审批流程：</span>
        <span class="flow-step">
          <NTag size="small" type="default" round>草稿</NTag>
        </span>
        <span class="flow-arrow">→</span>
        <span class="flow-step">
          <NTag size="small" type="warning" round>待审核</NTag>
        </span>
        <span class="flow-arrow">→</span>
        <span class="flow-step">
          <NTag size="small" type="info" round>已审核</NTag>
        </span>
        <span class="flow-arrow">→</span>
        <span class="flow-step">
          <NTag size="small" type="success" round>已记账</NTag>
        </span>
        <span class="flow-desc">（提交后进入审核，审核通过后方可记账）</span>
      </div>
    </NCard>

    <!-- 左树 + 右表格 横向布局 -->
    <div class="content-row" :class="{ 'content-row--mobile': isMobile }">
      <CollapsibleTreeSidebar
        v-if="!isMobile"
        title="项目导航"
        hint="选择项目 / 批次隔离数据；可收起让右侧获得更大空间"
        storage-key="cash-receipt-tree-collapsed"
        :expanded-width="300"
      >
        <ProjectScopeTreeSelect variant="panel" :auto-scope="true" width="100%" />
      </CollapsibleTreeSidebar>

      <div class="table-area">
        <!-- 主表格卡片 -->
        <NCard class="table-card table-wrap table-wrap--auto" :bordered="false">
          <!-- 方向Tab -->
          <NTabs
            :value="directionTab"
            type="segment"
            class="direction-tabs"
            @update:value="handleDirectionTabChange"
          >
            <NTabPane name="all" tab="全部" />
            <NTabPane name="receivable" tab="收款" />
            <NTabPane name="payable" tab="付款" />
          </NTabs>

          <!-- 顶部操作栏 -->
          <template #header>
            <div class="toolbar">
              <div class="toolbar-title">
                <h3>收付款单列表</h3>
              </div>
              <NSpace wrap :size="isMobile ? 8 : 12">
                <NInput
                  v-model:value="keyword"
                  placeholder="搜索单号/往来单位"
                  clearable
                  :style="{ width: isMobile ? '100%' : '220px' }"
                  @keyup.enter="handleSearch"
                />
                <NSelect
                  v-model:value="fundTypeFilter"
                  :options="FUND_TYPE_OPTIONS"
                  placeholder="资金类型"
                  clearable
                  style="width: 130px"
                  @update:value="handleSearch"
                />
                <NSelect
                  v-model:value="statusFilter"
                  :options="STATUS_OPTIONS"
                  placeholder="状态筛选"
                  clearable
                  style="width: 130px"
                  @update:value="handleSearch"
                />
                <NButton @click="handleSearch">搜索</NButton>
                <NButton @click="handleReset">重置</NButton>
                <NButton type="primary" @click="openDirSelect">新增</NButton>
              </NSpace>
            </div>
          </template>

          <NDataTable
            :columns="columns"
            :data="data"
            :loading="loading"
            :row-key="(r: CashReceipt) => r.id"
            :row-props="getRowProps"
            :scroll-x="tableScrollX"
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
        </NCard>
      </div>
    </div>

    <HoverInfoCard
      :visible="hoverCardVisible && !!hoveredRow"
      :style="hoverCardStyle"
      class="cash-receipt-hover-info"
      @mouseenter="handleCardEnter"
      @mouseleave="handleCardLeave"
    >
      <template #header>
        <span class="hover-info-card__code">{{ hoveredRow?.receipt_no }}</span>
        <NTag
          v-if="hoveredRow"
          size="small"
          :bordered="false"
          round
          :type="CASH_RECEIPT_STATUS_LABELS[hoveredRow.status]?.type ?? 'default'"
        >
          {{ CASH_RECEIPT_STATUS_LABELS[hoveredRow.status]?.label ?? hoveredRow.status }}
        </NTag>
      </template>
      <div class="hover-info-card__title">
        {{ formatAmount(hoveredRow?.amount) }}
        <NTag
          v-if="hoveredRow"
          size="small"
          :bordered="false"
          round
          :type="hoveredRow.direction === 'receivable' ? 'success' : 'warning'"
          style="margin-left: 8px"
        >
          {{ hoveredRow.direction === 'receivable' ? '收款' : '付款' }}
        </NTag>
      </div>
      <div class="hover-info-card__grid" v-if="hoveredRow">
        <div v-if="hoveredRow.counterparty_name">
          <dt>往来单位</dt>
          <dd>{{ hoveredRow.counterparty_name }}</dd>
        </div>
        <div>
          <dt>资金类型</dt>
          <dd>{{ CASH_RECEIPT_FUND_LABELS[hoveredRow.fund_type] ?? hoveredRow.fund_type }}</dd>
        </div>
        <div v-if="hoveredRow.payment_method">
          <dt>收付款方式</dt>
          <dd>{{ hoveredRow.payment_method }}</dd>
        </div>
        <div>
          <dt>日期</dt>
          <dd>{{ formatDate(hoveredRow.receipt_date) }}</dd>
        </div>
        <div v-if="hoveredRow.remark" class="hover-info-card__full">
          <dt>备注</dt>
          <dd :title="hoveredRow.remark">{{ hoveredRow.remark }}</dd>
        </div>
      </div>
    </HoverInfoCard>

    <!-- 方向选择弹窗 -->
    <NModal
      v-model:show="showDirSelect"
      preset="card"
      title="新增收付款单"
      style="width: 380px; max-width: 92vw"
      :mask-closable="true"
      :show-icon="false"
    >
      <div class="dir-select-hint">请选择单据方向</div>
      <NSpace justify="center" :size="16" style="margin-top: 16px">
        <NButton size="large" type="success" @click="chooseDirection('receivable')">
          新增收款单
        </NButton>
        <NButton size="large" type="warning" @click="chooseDirection('payable')">
          新增付款单
        </NButton>
      </NSpace>
    </NModal>

    <!-- 新增/编辑弹窗 -->
    <NModal
      v-model:show="showModal"
      preset="card"
      :title="modalTitle"
      style="width: 560px; max-width: 92vw"
      :mask-closable="false"
    >
      <NForm
        ref="formRef"
        :model="formModel"
        :rules="formRules"
        label-placement="left"
        label-width="100px"
        require-mark-placement="right-hanging"
      >
        <NFormItem label="方向" path="direction">
          <NSelect
            v-model:value="formModel.direction"
            :options="DIRECTION_OPTIONS"
            placeholder="请选择方向"
            :disabled="!!editingId"
          />
        </NFormItem>
        <NFormItem label="资金类型" path="fund_type">
          <NSelect
            v-model:value="formModel.fund_type"
            :options="FUND_TYPE_OPTIONS"
            placeholder="请选择资金类型"
          />
        </NFormItem>
        <NFormItem label="往来单位" path="counterparty_name">
          <NInput
            v-model:value="formModel.counterparty_name"
            placeholder="请输入往来单位名称"
            maxlength="128"
          />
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
        <NFormItem label="收付款方式" path="payment_method">
          <NSelect
            v-model:value="formModel.payment_method"
            :options="PAYMENT_METHOD_OPTIONS"
            placeholder="请选择收付款方式（可选）"
            clearable
          />
        </NFormItem>
        <NFormItem label="收付款日期" path="receipt_date">
          <NDatePicker
            v-model:value="formModel.receipt_date"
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
.cash-receipt-page {
  padding: var(--space-md);
  display: flex;
  flex-direction: column;
  gap: var(--space-md);
}

.kpi-grid {
  margin-bottom: var(--space-xs);
}

.kpi-card {
  border-radius: var(--radius-md);
  transition: transform 0.2s ease, box-shadow 0.2s ease;
  overflow: hidden;
}

.kpi-card:hover {
  transform: translateY(-2px);
  box-shadow: 0 4px 12px rgba(0, 0, 0, 0.08);
}

.kpi-card--primary {
  border-left: 4px solid var(--color-primary, #165DFF);
  background: linear-gradient(135deg, var(--color-primary-light, rgba(22, 93, 255, 0.05)) 0%, transparent 100%);
}

.kpi-card--success {
  border-left: 4px solid var(--color-success, #00B42A);
  background: linear-gradient(135deg, var(--color-success-light, rgba(0, 180, 42, 0.05)) 0%, transparent 100%);
}

.kpi-card--warning {
  border-left: 4px solid var(--color-warning, #F77234);
  background: linear-gradient(135deg, var(--color-warning-light, rgba(247, 114, 52, 0.05)) 0%, transparent 100%);
}

.kpi-card--info {
  border-left: 4px solid var(--color-info, #722ED1);
  background: linear-gradient(135deg, var(--color-info-light, rgba(114, 46, 209, 0.05)) 0%, transparent 100%);
}

.kpi-label {
  font-size: 14px;
  color: var(--text-secondary);
  margin-bottom: 8px;
  font-weight: 500;
}

.kpi-value {
  font-size: clamp(20px, 4vw, 28px);
  font-weight: 700;
  color: var(--text-primary);
  margin: 8px 0;
  font-feature-settings: 'tnum';
}

.kpi-value--count {
  color: var(--color-info, #722ED1);
}

.kpi-desc {
  font-size: 12px;
  color: var(--text-tertiary);
  margin-top: 8px;
}

.flow-card {
  border-radius: var(--radius-md);
}

.flow-bar {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 8px;
  font-size: 13px;
}

.flow-label {
  color: var(--text-secondary);
  font-weight: 500;
}

.flow-arrow {
  color: var(--text-tertiary);
  font-size: 14px;
}

.flow-desc {
  color: var(--text-tertiary);
  margin-left: 8px;
  font-size: 12px;
}

.content-row {
  display: flex;
  align-items: stretch;
  gap: var(--space-md);
  min-height: 0;
}

.content-row--mobile {
  flex-direction: column;
}

.table-area {
  flex: 1 1 0;
  min-width: 0;
  display: flex;
}

.table-card {
  flex: 1 1 0;
  min-width: 0;
  border-radius: var(--radius-md);
}

.direction-tabs {
  margin-bottom: 12px;
}

.toolbar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  flex-wrap: wrap;
  gap: var(--space-sm);
}

.toolbar-title h3 {
  margin: 0;
  font-size: 16px;
  font-weight: 600;
  color: var(--text-primary);
}

.dir-select-hint {
  text-align: center;
  color: var(--text-secondary);
  font-size: 14px;
}

.amount-cell {
  font-weight: 600;
  font-feature-settings: 'tnum';
  color: var(--text-primary);
}

@media (max-width: 900px) {
  .cash-receipt-page {
    padding: var(--space-sm);
  }

  .flow-bar {
    gap: 6px;
  }
}
</style>
