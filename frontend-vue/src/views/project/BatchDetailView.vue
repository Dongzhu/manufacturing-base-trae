<script setup lang="ts">
import { ref, onMounted, computed, h } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import {
  NButton, NSpace, NTag, NDescriptions, NDescriptionsItem, NModal, NForm, NFormItem, NInput, NInputNumber,
  NSelect, NDynamicInput, NTimeline, NTimelineItem, NDataTable, NPopconfirm, useMessage, type DataTableColumns,
} from 'naive-ui'
import {
  advanceBatchStage, getBatch, listBatches, listProjects, mergeBatches, splitBatch, updateBatch, deleteBatch, type BatchDetail,
} from '@/api/project'
import { getDashboardSummary, type DashboardSummary } from '@/api/dashboard'
import type { GoodsBatch } from '@/domain/project-batch'
import { FLOW_LINE_MAP, STAGE_MAP, STAGES_CHRONOLOGICAL, getFlowProgress, type ProcessStageKey } from '@/config/processFlow'
import { formatLinkCode } from '@/config/displayLabels'
import EntityLinkagePanel from '@/components/EntityLinkagePanel.vue'
import TraceTimelinePanel from '@/components/TraceTimelinePanel.vue'
import EntityCapabilityTags from '@/components/EntityCapabilityTags.vue'
import EmptyHint from '@/components/EmptyHint.vue'
import TableActions from '@/components/TableActions.vue'
import { useWorkContextStore } from '@/stores/workContext'
import { useBreakpoints } from '@/composables/useBreakpoints'
import { useHoverInfo } from '@/composables/useHoverInfo'
import HoverInfoCard from '@/components/HoverInfoCard.vue'

const route = useRoute()
const router = useRouter()
const message = useMessage()
const workCtx = useWorkContextStore()
const { isMobile } = useBreakpoints()
const loading = ref(true)
const batch = ref<BatchDetail | null>(null)
const kpi = ref<DashboardSummary | null>(null)
const showSplit = ref(false)
const showMerge = ref(false)
const showAdvance = ref(false)
const showEdit = ref(false)
const actionLoading = ref(false)
const traceReloadToken = ref(0)
const editForm = ref({ lot_no: '', material_name: '', quantity: 1, unit: 'pcs', remark: '' })
const splitForm = ref([{ quantity: 1, lot_no: '' }])
const mergeForm = ref({ target_project_id: '', lot_no: '', material_name: '', remark: '', source_batch_ids: [] as string[] })
const advanceStage = ref<ProcessStageKey>('procurement')
const projectOptions = ref<{ label: string; value: string }[]>([])
const mergeCandidates = ref<GoodsBatch[]>([])
const stageOptions = STAGES_CHRONOLOGICAL.map((s) => ({ label: s.label, value: s.key }))
const progress = computed(() => (batch.value ? getFlowProgress(batch.value.flow_line_id, batch.value.current_stage) : 0))
const lifecycleLabel: Record<string, string> = { active: '活跃', split: '已拆分', merged: '已合并', closed: '已关闭' }

const {
  hoveredItem: hoveredChildBatch,
  cardStyle: hoverCardStyle,
  isVisible: hoverCardVisible,
  getRowProps,
  handleCardEnter,
  handleCardLeave,
} = useHoverInfo<GoodsBatch>({ cardClass: 'batch-detail-hover-info' })

function formatTime(v?: string) {
  if (!v) return '—'
  const d = new Date(v)
  if (Number.isNaN(d.getTime())) return v
  const pad = (n: number) => String(n).padStart(2, '0')
  return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())} ${pad(d.getHours())}:${pad(d.getMinutes())}`
}

// 子批次表格选择状态
const childCheckedRowKeys = ref<(string | number)[]>([])
const childHasSelection = computed(() => childCheckedRowKeys.value.length > 0)
const childSelectedCount = computed(() => childCheckedRowKeys.value.length)

function getChildRowKey(row: GoodsBatch): string | number {
  return row.id
}

function handleChildCheck(rowKeys: (string | number)[]) {
  childCheckedRowKeys.value = rowKeys
}

const childColumns: DataTableColumns<GoodsBatch> = [
  { type: 'selection' },
  { title: '批次号', key: 'lot_no', width: 160 },
  { title: '数量', key: 'quantity', width: 80 },
  { title: '当前工序', key: 'current_stage', render: (r) => STAGE_MAP[r.current_stage]?.label },
  {
    title: '操作', key: 'actions', width: 120,
    render: (row) =>
      h(TableActions, {
        row,
        actions: [
          {
            key: 'detail',
            label: '详情',
            type: 'primary',
            handler: (r: GoodsBatch) => router.push({ name: 'batch-detail', params: { id: r.id } }),
          },
        ],
      }),
  },
]

async function load() {
  loading.value = true
  try {
    const id = String(route.params.id)
    const [bRes, dashRes, projRes] = await Promise.all([
      getBatch(id),
      getDashboardSummary({ batch_id: id }),
      listProjects({ page_size: 50 }),
    ])
    batch.value = bRes
    kpi.value = dashRes
    editForm.value = {
      lot_no: bRes.lot_no,
      material_name: bRes.material_name,
      quantity: bRes.quantity,
      unit: bRes.unit,
      remark: bRes.remark ?? '',
    }
    projectOptions.value = projRes.items.map((p) => ({ label: `${p.code} · ${p.name}`, value: p.id }))
    mergeForm.value.target_project_id = bRes.project_id
    mergeForm.value.material_name = bRes.material_name
    advanceStage.value = bRes.current_stage
    mergeCandidates.value = (await listBatches({ page_size: 100, lifecycle: 'active' })).items.filter((x) => x.id !== id)
    childCheckedRowKeys.value = []
  } catch (e) {
    message.error(e instanceof Error ? e.message : '加载失败')
  } finally {
    loading.value = false
  }
}

function enterBatchFlow() {
  if (!batch.value) return
  workCtx.enterBatch(batch.value)
  router.push({ name: 'dashboard' })
}

async function doSplit() {
  if (!batch.value) return
  actionLoading.value = true
  try {
    await splitBatch(batch.value.id, splitForm.value)
    message.success('拆分成功')
    showSplit.value = false
    await load()
  } catch (e) {
    message.error(e instanceof Error ? e.message : '拆分失败')
  } finally {
    actionLoading.value = false
  }
}

async function doMerge() {
  const ids = mergeForm.value.source_batch_ids.length ? mergeForm.value.source_batch_ids : batch.value ? [batch.value.id] : []
  if (ids.length < 1) {
    message.warning('请至少选择一个源批次')
    return
  }
  actionLoading.value = true
  try {
    await mergeBatches({
      source_batch_ids: ids,
      target_project_id: mergeForm.value.target_project_id,
      lot_no: mergeForm.value.lot_no,
      material_name: mergeForm.value.material_name,
      remark: mergeForm.value.remark,
    })
    message.success('合并成功')
    showMerge.value = false
    await load()
  } catch (e) {
    message.error(e instanceof Error ? e.message : '合并失败')
  } finally {
    actionLoading.value = false
  }
}

async function doAdvance() {
  if (!batch.value) return
  actionLoading.value = true
  try {
    await advanceBatchStage(batch.value.id, advanceStage.value)
    message.success('工序已推进')
    showAdvance.value = false
    await load()
  } catch (e) {
    message.error(e instanceof Error ? e.message : '推进失败')
  } finally {
    actionLoading.value = false
  }
}

async function doEdit() {
  if (!batch.value) return
  actionLoading.value = true
  try {
    await updateBatch(batch.value.id, editForm.value)
    message.success('已更新')
    showEdit.value = false
    await load()
  } catch (e) {
    message.error(e instanceof Error ? e.message : '更新失败')
  } finally {
    actionLoading.value = false
  }
}

async function handleDelete() {
  if (!batch.value) return
  try {
    await deleteBatch(batch.value.id)
    message.success('批次已删除')
    router.push({ name: 'projects' })
  } catch (e) {
    message.error(e instanceof Error ? e.message : '删除失败')
  }
}

onMounted(load)
</script>

<template>
  <div v-if="batch" class="page">
    <NButton quaternary class="page-back" @click="router.back()">← 返回</NButton>
    <header class="page-header page-header--detail">
      <div class="page-title-block">
        <h2>{{ batch.lot_no }}</h2>
        <p class="subtitle">{{ batch.material_name }} · {{ batch.project?.name }}</p>
        <EntityCapabilityTags entity-key="projects" />
      </div>
      <NSpace wrap class="page-actions">
        <NButton v-if="batch.lifecycle === 'active'" type="primary" @click="enterBatchFlow">进入全链路工作台</NButton>
        <NButton v-if="batch.lifecycle === 'active'" @click="showSplit = true">拆分批次</NButton>
        <NButton v-if="batch.lifecycle === 'active'" @click="showMerge = true">合并批次</NButton>
        <NButton v-if="batch.lifecycle === 'active'" @click="showAdvance = true">推进工序</NButton>
        <NButton v-if="batch.lifecycle === 'active'" @click="showEdit = true">编辑</NButton>
        <NPopconfirm v-if="batch.lifecycle === 'active'" @positive-click="handleDelete">
          <template #trigger><NButton type="error" quaternary>删除</NButton></template>
          确认删除该批次？
        </NPopconfirm>
        <NButton @click="router.push({ name: 'trace-graph', query: { id: batch.correlation_id } })">链路追溯</NButton>
      </NSpace>
    </header>
    <div class="glass-card section">
      <h3>批次详情</h3>
      <NDescriptions :column="2" label-placement="left" bordered>
        <NDescriptionsItem label="生命周期"><NTag :type="batch.lifecycle === 'active' ? 'success' : 'default'">{{ lifecycleLabel[batch.lifecycle] }}</NTag></NDescriptionsItem>
        <NDescriptionsItem label="数量">{{ batch.quantity }} {{ batch.unit }}</NDescriptionsItem>
        <NDescriptionsItem label="默认主线">{{ FLOW_LINE_MAP[batch.flow_line_id]?.name }}</NDescriptionsItem>
        <NDescriptionsItem label="当前工序">{{ STAGE_MAP[batch.current_stage]?.label }}</NDescriptionsItem>
        <NDescriptionsItem label="流程进度">{{ progress }}%</NDescriptionsItem>
        <NDescriptionsItem label="关联采购单数">{{ kpi?.purchase_orders ?? 0 }}</NDescriptionsItem>
        <NDescriptionsItem label="链路标识" :span="2">{{ formatLinkCode(batch.correlation_id) }}</NDescriptionsItem>
        <NDescriptionsItem v-if="batch.parent_batch_id" label="父批次">{{ batch.parent_batch_id }}</NDescriptionsItem>
        <NDescriptionsItem v-if="batch.merged_from?.length" label="合并来源" :span="2">{{ batch.merged_from.join(', ') }}</NDescriptionsItem>
      </NDescriptions>
    </div>
    <div class="glass-card section mt-section">
      <h3>子批次（拆分产物）</h3>
      <div v-if="childHasSelection" class="batch-toolbar-inner">
        <span class="batch-info">已选 {{ childSelectedCount }} 项</span>
      </div>
      <div class="table-scroll-area">
        <div v-if="batch.children?.length" class="table-scroll">
          <NDataTable
            :columns="childColumns"
            :data="batch.children"
            :scroll-x="isMobile ? 480 : 500"
            :checked-row-keys="childCheckedRowKeys"
            @update:checked-row-keys="handleChildCheck"
            :row-key="getChildRowKey"
            :row-props="getRowProps"
          />
        </div>
        <EmptyHint v-else compact title="暂无子批次" description="拆分后产生的子批次将显示在此处" />
      </div>
    </div>
    <div v-if="batch.lineage?.length" class="glass-card section mt-section">
      <h3>谱系时间线</h3>
      <NTimeline>
        <NTimelineItem v-for="ev in batch.lineage" :key="ev.id" :type="ev.event_type === 'split' ? 'warning' : 'info'">
          {{ ev.event_type === 'split' ? '拆分' : '合并' }} · {{ ev.remark }}
          <template #footer>{{ new Date(ev.created_at).toLocaleString('zh-CN') }}</template>
        </NTimelineItem>
      </NTimeline>
    </div>
    <TraceTimelinePanel
      :correlation-id="batch.correlation_id"
      title="业务追溯时间轴"
      :reload-token="traceReloadToken"
      class="mt-section"
    />
    <EntityLinkagePanel :correlation-id="batch.correlation_id" class="mt-section" />
    <NModal v-model:show="showSplit" preset="card" title="拆分批次" style="max-width: 520px">
      <p class="modal-hint">将当前批次（总量 {{ batch.quantity }}）拆分为多个子批次，各子批次获得独立链路标识。</p>
      <NDynamicInput v-model:value="splitForm" :on-create="() => ({ quantity: 1, lot_no: '' })">
        <template #default="{ value }">
          <NSpace>
            <NInputNumber v-model:value="value.quantity" :min="0.001" placeholder="数量" />
            <NInput v-model:value="value.lot_no" placeholder="子批次号（可选）" style="width: 180px" />
          </NSpace>
        </template>
      </NDynamicInput>
      <NSpace justify="end" style="margin-top: 16px">
        <NButton @click="showSplit = false">取消</NButton>
        <NButton type="primary" :loading="actionLoading" @click="doSplit">确认拆分</NButton>
      </NSpace>
    </NModal>
    <NModal v-model:show="showMerge" preset="card" title="合并批次" style="max-width: 520px">
      <p class="modal-hint">将多个活跃批次合并为一个新批次，源批次生命周期变为「已合并」，目标批次承接合并后的链路标识。</p>
      <NForm label-placement="top">
        <NFormItem label="源批次（可多选，默认含当前批次）">
          <NSelect v-model:value="mergeForm.source_batch_ids" :options="mergeCandidates.map((b) => ({ label: `${b.lot_no} · ${b.material_name}`, value: b.id }))" multiple filterable />
        </NFormItem>
        <NFormItem label="目标项目"><NSelect v-model:value="mergeForm.target_project_id" :options="projectOptions" /></NFormItem>
        <NFormItem label="新批次号"><NInput v-model:value="mergeForm.lot_no" placeholder="LOT-MERGE-..." /></NFormItem>
        <NFormItem label="备注"><NInput v-model:value="mergeForm.remark" type="textarea" /></NFormItem>
      </NForm>
      <NSpace justify="end">
        <NButton @click="showMerge = false">取消</NButton>
        <NButton type="primary" :loading="actionLoading" @click="doMerge">确认合并</NButton>
      </NSpace>
    </NModal>
    <NModal v-model:show="showAdvance" preset="card" title="推进工序" style="max-width: 400px">
      <NSelect v-model:value="advanceStage" :options="stageOptions" />
      <NSpace justify="end" style="margin-top: 16px">
        <NButton @click="showAdvance = false">取消</NButton>
        <NButton type="primary" :loading="actionLoading" @click="doAdvance">确认</NButton>
      </NSpace>
    </NModal>
    <NModal v-model:show="showEdit" preset="card" title="编辑批次" style="max-width: 480px">
      <NForm label-placement="top">
        <NFormItem label="批次号"><NInput v-model:value="editForm.lot_no" /></NFormItem>
        <NFormItem label="物料名称"><NInput v-model:value="editForm.material_name" /></NFormItem>
        <NFormItem label="数量"><NInputNumber v-model:value="editForm.quantity" :min="0.001" style="width: 100%" /></NFormItem>
        <NFormItem label="备注"><NInput v-model:value="editForm.remark" type="textarea" /></NFormItem>
      </NForm>
      <NSpace justify="end">
        <NButton @click="showEdit = false">取消</NButton>
        <NButton type="primary" :loading="actionLoading" @click="doEdit">保存</NButton>
      </NSpace>
    </NModal>

    <HoverInfoCard
      :visible="hoverCardVisible && !!hoveredChildBatch"
      :style="hoverCardStyle"
      class="batch-detail-hover-info"
      @mouseenter="handleCardEnter"
      @mouseleave="handleCardLeave"
    >
      <template #header>
        <NTag v-if="hoveredChildBatch" :type="hoveredChildBatch.lifecycle === 'active' ? 'success' : 'default'" size="small" :bordered="false">
          {{ lifecycleLabel[hoveredChildBatch.lifecycle] }}
        </NTag>
        <span class="hover-info-card__code">{{ hoveredChildBatch?.lot_no }}</span>
      </template>
      <template v-if="hoveredChildBatch">
        <div class="hover-info-card__title" :title="hoveredChildBatch.material_name">{{ hoveredChildBatch.material_name }}</div>
        <dl class="hover-info-card__grid">
          <div>
            <dt>数量</dt>
            <dd>{{ hoveredChildBatch.quantity }} {{ hoveredChildBatch.unit }}</dd>
          </div>
          <div>
            <dt>当前工序</dt>
            <dd>{{ STAGE_MAP[hoveredChildBatch.current_stage]?.label || hoveredChildBatch.current_stage }}</dd>
          </div>
          <div>
            <dt>默认主线</dt>
            <dd>{{ FLOW_LINE_MAP[hoveredChildBatch.flow_line_id]?.name || hoveredChildBatch.flow_line_id }}</dd>
          </div>
          <div>
            <dt>创建时间</dt>
            <dd>{{ formatTime(hoveredChildBatch.created_at) }}</dd>
          </div>
        </dl>
        <div v-if="hoveredChildBatch.remark" class="hover-info-card__remark">{{ hoveredChildBatch.remark }}</div>
      </template>
      <template #footer>
        <NButton v-if="hoveredChildBatch" size="small" tertiary @click="router.push({ name: 'batch-detail', params: { id: hoveredChildBatch.id } })">查看详情</NButton>
      </template>
    </HoverInfoCard>
  </div>
</template>

<style scoped>
.batch-toolbar-inner {
  display: flex;
  align-items: center;
  gap: 12px;
  padding: 8px 0;
  margin-bottom: 8px;
}
.batch-info {
  color: var(--text-color-2);
  font-size: 14px;
}
</style>
