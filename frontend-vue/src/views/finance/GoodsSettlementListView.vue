<script setup lang="ts">
/**
 * 货品结算列表
 */
import { ref, reactive, h, computed } from 'vue'
import { useRouter } from 'vue-router'
import {
  NCard, NDataTable, NButton, NInput, NInputNumber, NTag, NSpace, NModal,
  NForm, NFormItem, NDatePicker, NPopconfirm, NEmpty, NGrid, NGridItem,
  useMessage, type DataTableColumns, type FormRules,
} from 'naive-ui'
import {
  listGoodsSettlements,
  createGoodsSettlement,
  updateGoodsSettlement,
  deleteGoodsSettlement,
  settleGoodsSettlement,
  type GoodsSettlement,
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
} = useHoverInfo<GoodsSettlement>({ cardClass: 'goods-settlement-hover-info' })

const STATUS_MAP: Record<string, { label: string; type: 'default' | 'info' | 'success' | 'warning' | 'error' }> = {
  draft: { label: '草稿', type: 'warning' },
  settled: { label: '已结算', type: 'success' },
}

const loading = ref(false)
const data = ref<GoodsSettlement[]>([])
const total = ref(0)
const page = ref(1)
const pageSize = ref(20)
const keyword = ref('')

const stats = computed(() => {
  const draftCount = data.value.filter(i => i.status === 'draft').length
  const settledCount = data.value.filter(i => i.status === 'settled').length
  const totalAmount = data.value.reduce((sum, i) => sum + (i.amount ?? 0), 0)
  return {
    totalCount: total.value,
    draftCount,
    settledCount,
    totalAmount,
  }
})

const showModal = ref(false)
const modalTitle = ref('新增货品结算')
const formRef = ref<InstanceType<typeof NForm> | null>(null)
const submitting = ref(false)
const editingId = ref<string | null>(null)

interface FormModel {
  goods_name: string
  amount: number | null
  settlement_date: number | null
  remark: string
}

const formModel = reactive<FormModel>({
  goods_name: '',
  amount: null,
  settlement_date: null,
  remark: '',
})

const formRules: FormRules = {
  goods_name: [{ required: true, message: '请输入货品名称', trigger: 'blur' }],
  amount: [
    { required: true, type: 'number', message: '请输入金额', trigger: 'blur' },
    { type: 'number', min: 0, message: '金额必须大于等于 0', trigger: 'blur' },
  ],
}

function resetForm() {
  formModel.goods_name = ''
  formModel.amount = null
  formModel.settlement_date = null
  formModel.remark = ''
  editingId.value = null
}

function openCreateModal() {
  resetForm()
  modalTitle.value = '新增货品结算'
  showModal.value = true
}

function openEditModal(row: GoodsSettlement) {
  resetForm()
  editingId.value = row.id
  modalTitle.value = '编辑货品结算'
  formModel.goods_name = row.goods_name
  formModel.amount = row.amount
  formModel.settlement_date = row.settlement_date ? new Date(row.settlement_date).getTime() : null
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
    const payload: Partial<GoodsSettlement> = {
      goods_name: formModel.goods_name.trim(),
      amount: Number(formModel.amount),
      settlement_date: formModel.settlement_date
        ? new Date(formModel.settlement_date as number).toISOString().slice(0, 10)
        : undefined,
      remark: formModel.remark?.trim() || undefined,
    }
    if (editingId.value) {
      await updateGoodsSettlement(editingId.value, payload)
      message.success('修改成功')
    } else {
      await createGoodsSettlement(payload)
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
    const res = await listGoodsSettlements({
      page: page.value,
      page_size: pageSize.value,
      keyword: keyword.value.trim() || undefined,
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

async function handleSettle(row: GoodsSettlement) {
  try {
    await settleGoodsSettlement(row.id)
    message.success('结算成功')
    await loadList()
  } catch (e: any) {
    message.error(e?.response?.data?.message ?? '结算失败')
  }
}

async function handleDelete(row: GoodsSettlement) {
  try {
    await deleteGoodsSettlement(row.id)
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

const columns: DataTableColumns<GoodsSettlement> = [
  { title: '结算单号', key: 'settlement_no', minWidth: 180, ellipsis: { tooltip: true } },
  { title: '货品名称', key: 'goods_name', minWidth: 160, ellipsis: { tooltip: true } },
  { title: '金额', key: 'amount', width: 140, align: 'right', className: 'col-amount', render: (r) => formatAmount(r.amount) },
  { title: '结算日期', key: 'settlement_date', width: 130, render: (r) => formatDate(r.settlement_date) },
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
            onPositiveClick: () => handleSettle(row),
          }, {
            trigger: () => h(NButton, { size: 'small', type: 'success' }, { default: () => '结算' }),
            default: () => `确认对结算单 ${row.settlement_no} 进行结算吗？金额：${formatAmount(row.amount)}`,
          }),
        )
      }

      actionBtns.push(
        h(NPopconfirm, {
          onPositiveClick: () => handleDelete(row),
        }, {
          trigger: () => h(NButton, { size: 'small', type: 'error', ghost: true }, { default: () => '删除' }),
          default: () => `确认删除结算单 ${row.settlement_no} 吗？`,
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

const goodsSettlementScrollX = useScrollX(columns, { fixedRightPadding: 48 })
</script>

<template>
  <div class="page goods-settlement-page">
    <header class="page-header page-header--top">
      <div class="page-header__left">
        <button class="page-back-btn" @click="goBack">← 返回</button>
        <div class="page-title-block">
          <h2>货品结算</h2>
        </div>
        <p class="subtitle">管理货品采购结算单，跟踪货品款项结算状态</p>
      </div>
      <div class="page-header__right">
        <NSpace class="page-actions">
          <NButton type="primary" @click="openCreateModal">
            <template #icon>+</template>
            新增结算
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
          <div class="kpi-label">草稿</div>
          <div class="kpi-value kpi-value--warning">{{ stats.draftCount }}</div>
          <div class="kpi-trend">待结算</div>
        </NCard>
      </NGridItem>
      <NGridItem span="4 m:2 l:1">
        <NCard class="kpi-card kpi-card--success" :bordered="false">
          <div class="kpi-label">已结算</div>
          <div class="kpi-value kpi-value--success">{{ stats.settledCount }}</div>
          <div class="kpi-trend">条已完成</div>
        </NCard>
      </NGridItem>
      <NGridItem span="4 m:2 l:1">
        <NCard class="kpi-card kpi-card--accent" :bordered="false">
          <div class="kpi-label">本页金额</div>
          <div class="kpi-value kpi-value--accent">{{ formatAmount(stats.totalAmount) }}</div>
          <div class="kpi-trend">当前页合计</div>
        </NCard>
      </NGridItem>
    </NGrid>

    <NCard class="table-card" :bordered="false">
      <template #header>
        <div class="filter-bar">
          <NSpace wrap :size="12">
            <NInput
              v-model:value="keyword"
              placeholder="搜索货品名称/结算单号"
              clearable
              style="width: 260px"
              @keyup.enter="handleSearch"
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
          :row-key="(r: GoodsSettlement) => r.id"
          :scroll-x="goodsSettlementScrollX"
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
          <NEmpty description="暂无货品结算数据">
            <template #extra>
              <p class="desc">点击上方「新增结算」按钮创建第一条记录</p>
              <NButton type="primary" @click="openCreateModal">新增结算</NButton>
            </template>
          </NEmpty>
        </div>
      </div>
    </NCard>

    <HoverInfoCard
      :visible="hoverCardVisible && !!hoveredRow"
      :style="hoverCardStyle"
      class="goods-settlement-hover-info"
      @mouseenter="handleCardEnter"
      @mouseleave="handleCardLeave"
    >
      <template #header>
        <span class="hover-info-card__code">{{ hoveredRow?.settlement_no }}</span>
        <NTag
          v-if="hoveredRow"
          size="small"
          :bordered="false"
          :type="STATUS_MAP[hoveredRow.status]?.type || 'default'"
        >
          {{ STATUS_MAP[hoveredRow.status]?.label || hoveredRow.status }}
        </NTag>
      </template>
      <div class="hover-info-card__title">{{ hoveredRow?.goods_name || '—' }}</div>
      <div class="hover-info-card__grid" v-if="hoveredRow">
        <div>
          <dt>金额</dt>
          <dd class="amount">{{ formatAmount(hoveredRow.amount) }}</dd>
        </div>
        <div>
          <dt>结算日期</dt>
          <dd>{{ formatDate(hoveredRow.settlement_date) }}</dd>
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
        <NFormItem label="货品名称" path="goods_name">
          <NInput v-model:value="formModel.goods_name" placeholder="请输入货品名称" maxlength="128" />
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
        <NFormItem label="结算日期" path="settlement_date">
          <NDatePicker
            v-model:value="formModel.settlement_date"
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
.goods-settlement-page {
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
  .goods-settlement-page {
    padding: var(--space-sm);
    gap: var(--space-sm);
  }

  .filter-bar {
    flex-direction: column;
    align-items: stretch;
  }

  .filter-bar .n-input {
    width: 100% !important;
  }
}
</style>
