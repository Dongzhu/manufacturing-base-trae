<script setup lang="ts">
import { ref, computed, onMounted, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { NDescriptions, NDescriptionsItem, NTag, NButton, NSpace, NPopconfirm, NGrid, NGi, useMessage } from 'naive-ui'
import {
  confirmFieldRecord,
  deleteFieldRecord,
  getFieldRecord,
  reviseFieldRecord,
  previewAcceptanceReport,
  generateAcceptanceReport,
  FIELD_STATUS,
  type FieldRecord,
} from '@/api/field'
import { getFieldModule } from '@/config/fieldModules'
import { getFieldModuleCapability } from '@/config/entityCapabilities'
import { formatLinkCode } from '@/config/displayLabels'
import ScopeLink from '@/components/ScopeLink.vue'
import EntityLinkagePanel from '@/components/EntityLinkagePanel.vue'
import ContractRelatedPanel from '@/components/ContractRelatedPanel.vue'
import EntityCapabilityTags from '@/components/EntityCapabilityTags.vue'
import ReviseAction from '@/components/ReviseAction.vue'
import TraceTimelinePanel from '@/components/TraceTimelinePanel.vue'
import { useBreakpoints } from '@/composables/useBreakpoints'
import { useEntityReport } from '@/composables/useEntityReport'
import ReportActions from '@/components/ReportActions.vue'
import ReportPreviewModal from '@/components/ReportPreviewModal.vue'

const route = useRoute()
const router = useRouter()
const message = useMessage()
const { isMobile } = useBreakpoints()

const {
  showPreview, previewHtml, previewTitle, previewFilename,
  reportUrl, pdfReportUrl, generating,
  onPreview, onGenerate,
} = useEntityReport({
  mode: 'legacy',
  entityType: 'field-record',
  entityId: () => recordId.value,
  preview: () => previewAcceptanceReport(recordId.value),
  generate: () => generateAcceptanceReport(recordId.value),
  previewTitle: () => `验收报告 · ${record.value?.doc_no ?? ''}`,
  previewFilename: () => `${record.value?.doc_no ?? 'acceptance'}-report.html`,
  generateSuccessMessage: (hasPdf) => (hasPdf ? '验收版式报告已生成' : '验收报告已生成'),
})

const moduleKey = computed(() => String(route.meta.fieldModuleKey ?? ''))
const mod = computed(() => getFieldModule(moduleKey.value))
const cap = computed(() => getFieldModuleCapability(moduleKey.value))
const recordId = computed(() => route.params.id as string)

const loading = ref(false)
const record = ref<FieldRecord | null>(null)
const traceReloadToken = ref(0)

const statusType: Record<string, 'default' | 'info' | 'warning' | 'success' | 'error'> = {
  draft: 'default',
  planned: 'default',
  pending: 'warning',
  in_progress: 'info',
  confirmed: 'success',
  received: 'success',
  completed: 'success',
  passed: 'success',
  accepted: 'success',
  active: 'success',
  cancelled: 'error',
}

const detailFields = computed(() => {
  switch (moduleKey.value) {
    case 'delivery-receipts':
      return [
        { key: 'shipment_no', label: '发货单号' },
        { key: 'signer_name', label: '签收人' },
        { key: 'received_qty', label: '实收数量' },
        { key: 'discrepancy', label: '差异说明' },
      ]
    case 'installations':
      return [
        { key: 'technician', label: '安装工程师' },
        { key: 'location', label: '安装位置' },
        { key: 'debug_result', label: '调试结果' },
      ]
    case 'acceptances':
      return [
        { key: 'signoff_by', label: '验收签字人' },
        { key: 'acceptance_score', label: '验收得分' },
        { key: 'go_live_date', label: '上线日期' },
      ]
    case 'assets':
      return [
        { key: 'asset_name', label: '资产名称' },
        { key: 'asset_value', label: '资产原值' },
        { key: 'depreciation_years', label: '折旧年限' },
      ]
    default:
      return []
  }
})

const canEdit = computed(() => record.value && ['draft', 'planned', 'pending'].includes(record.value.status))
const canDelete = computed(() => record.value && ['draft', 'planned', 'pending', 'cancelled'].includes(record.value.status))
const canConfirm = computed(() => {
  if (!record.value) return false
  if (moduleKey.value === 'assets') return record.value.status === 'draft'
  return ['draft', 'planned', 'pending', 'in_progress'].includes(record.value.status)
})

const canRevise = computed(() => {
  if (!record.value || !cap.value?.correct) return false
  return ['received', 'completed', 'accepted', 'active', 'confirmed'].includes(record.value.status)
})

const confirmLabel = computed(() => {
  switch (moduleKey.value) {
    case 'delivery-receipts':
      return '确认签收'
    case 'installations':
      return '完成安装'
    case 'acceptances':
      return '验收通过'
    case 'assets':
      return '激活资产'
    default:
      return '确认'
  }
})

async function load() {
  loading.value = true
  try {
    const res = await getFieldRecord(moduleKey.value, recordId.value)
    record.value = res
    traceReloadToken.value += 1
  } catch (e) {
    message.error(e instanceof Error ? e.message : '加载失败')
  } finally {
    loading.value = false
  }
}

async function handleConfirm() {
  try {
    const res = await confirmFieldRecord(moduleKey.value, recordId.value)
    record.value = res
    traceReloadToken.value += 1
    message.success('已确认，下游环节已自动同步')
  } catch (e) {
    message.error(e instanceof Error ? e.message : '确认失败')
  }
}

async function handleRevise(reason: string) {
  try {
    const res = await reviseFieldRecord(moduleKey.value, recordId.value, reason)
    record.value = res
    traceReloadToken.value += 1
    message.success('已退回草稿，可重新编辑后再次确认')
  } catch (e) {
    message.error(e instanceof Error ? e.message : '修正失败')
  }
}

async function handleDelete() {
  try {
    await deleteFieldRecord(moduleKey.value, recordId.value)
    message.success('已删除')
    router.push({ name: mod.value.listRoute })
  } catch (e) {
    message.error(e instanceof Error ? e.message : '删除失败')
  }
}

onMounted(load)

watch([moduleKey, recordId], () => {
  load()
})
</script>

<template>
  <div class="page field-record-detail">
    <header class="page-header page-header--detail">
      <div class="page-title-block">
        <NButton quaternary class="page-back" @click="router.push({ name: mod.listRoute })">← 返回</NButton>
        <h2>
          {{ mod.title }} · {{ record?.doc_no ?? '…' }}
          <NTag v-if="record" :type="statusType[record.status] ?? 'default'" :bordered="false" size="small">
            {{ FIELD_STATUS[record.status] ?? record.status }}
          </NTag>
        </h2>
        <EntityCapabilityTags v-if="cap" :entity-key="cap.key" />
      </div>
      <NSpace :vertical="isMobile" class="page-actions">
        <NButton v-if="canEdit" @click="router.push({ name: mod.editRoute, params: { id: recordId } })">编辑</NButton>
        <NPopconfirm v-if="canDelete" @positive-click="handleDelete">
          <template #trigger>
            <NButton type="error" quaternary>删除</NButton>
          </template>
          确认删除该记录？
        </NPopconfirm>
        <ReviseAction v-if="canRevise" @revise="handleRevise" />
        <ReportActions
          v-if="moduleKey === 'acceptances' && record"
          :generating="generating"
          :report-url="reportUrl"
          :pdf-report-url="pdfReportUrl"
          preview-label="预览验收报告"
          generate-label="生成验收报告"
          @preview="onPreview"
          @generate="onGenerate"
        />
        <NButton v-if="canConfirm" type="primary" @click="handleConfirm">{{ confirmLabel }}</NButton>
      </NSpace>
    </header>

    <div v-if="record" class="glass-card section detail-info-card">
      <h3 class="section-title">基本信息</h3>
      <NGrid :cols="isMobile ? 1 : 2" :x-gap="24" :y-gap="0" responsive="screen">
        <NGi>
          <NDescriptions label-placement="left" :column="1" :bordered="false" size="small">
            <NDescriptionsItem label="单号">
              <span class="doc-no">{{ record.doc_no }}</span>
            </NDescriptionsItem>
            <NDescriptionsItem label="状态">
              <NTag :type="statusType[record.status] ?? 'default'" :bordered="false" size="small">
                {{ FIELD_STATUS[record.status] ?? record.status }}
              </NTag>
            </NDescriptionsItem>
            <NDescriptionsItem label="链路标识">
              <span class="link-code">{{ formatLinkCode(record.correlation_id) }}</span>
            </NDescriptionsItem>
            <NDescriptionsItem v-if="record.project_id" label="关联项目">
              <ScopeLink :project-id="record.project_id" />
            </NDescriptionsItem>
            <NDescriptionsItem v-if="record.batch_id" label="关联批次">
              <ScopeLink :batch-id="record.batch_id" />
            </NDescriptionsItem>
          </NDescriptions>
        </NGi>
        <NGi>
          <NDescriptions label-placement="left" :column="1" :bordered="false" size="small">
            <NDescriptionsItem v-for="f in detailFields" :key="f.key" :label="f.label">
              {{ record[f.key] ?? '-' }}
            </NDescriptionsItem>
            <NDescriptionsItem label="备注">{{ record.remark ?? '-' }}</NDescriptionsItem>
            <NDescriptionsItem label="创建时间">
              <span class="time-text">{{ record.created_at?.slice(0, 19) }}</span>
            </NDescriptionsItem>
          </NDescriptions>
        </NGi>
      </NGrid>
    </div>

    <TraceTimelinePanel
      v-if="record?.correlation_id"
      :correlation-id="record.correlation_id"
      :highlight-entity-id="record.id"
      :reload-token="traceReloadToken"
      class="mt-section timeline-panel"
    />

    <NGrid v-if="record?.correlation_id" :cols="isMobile ? 1 : 2" :x-gap="16" :y-gap="16" class="mt-section" responsive="screen">
      <NGi>
        <ContractRelatedPanel
          reference-type="field_document"
          :reference-id="record.id"
          :correlation-id="record.correlation_id"
          :project-id="record.project_id"
          :batch-id="record.batch_id"
          :stage="moduleKey"
        />
      </NGi>
      <NGi>
        <EntityLinkagePanel
          :correlation-id="record.correlation_id"
          :project-id="record.project_id"
          :batch-id="record.batch_id"
          :current-entity-id="record.id"
        />
      </NGi>
    </NGrid>

    <ReportPreviewModal
      v-model:show="showPreview"
      :html="previewHtml"
      :title="previewTitle"
      :filename="previewFilename"
    />
  </div>
</template>

<style scoped>
.field-record-detail {
  display: flex;
  flex-direction: column;
  gap: 0;
}

.section-title {
  margin: 0 0 var(--space-md);
  font-size: var(--font-size-base);
  font-weight: 600;
  color: var(--text-primary);
  display: flex;
  align-items: center;
  gap: var(--space-sm);
}

.section-title::before {
  content: '';
  width: 3px;
  height: 16px;
  background: var(--color-primary);
  border-radius: 2px;
}

.detail-info-card {
  padding: var(--space-lg);
}

.detail-info-card :deep(.n-descriptions) {
  background: transparent;
}

.detail-info-card :deep(.n-descriptions-table-header) {
  color: var(--text-secondary);
  font-weight: 500;
  background: transparent;
  padding-right: var(--space-lg);
}

.detail-info-card :deep(.n-descriptions-table-content) {
  padding-bottom: var(--space-sm);
  color: var(--text-primary);
}

.detail-info-card :deep(.n-descriptions-table-row) {
  border-bottom: 1px solid var(--border-color);
}

.detail-info-card :deep(.n-descriptions-table-row:last-child) {
  border-bottom: none;
}

.doc-no {
  font-family: var(--font-mono, monospace);
  font-weight: 500;
  color: var(--text-primary);
}

.link-code {
  font-family: var(--font-mono, monospace);
  font-size: var(--font-size-sm);
  color: var(--text-secondary);
  background: var(--color-bg-hover);
  padding: 2px 8px;
  border-radius: var(--radius-sm);
}

.time-text {
  color: var(--text-secondary);
  font-size: var(--font-size-sm);
}

.timeline-panel {
  border-radius: var(--radius-md);
}

@media (max-width: 768px) {
  .detail-info-card {
    padding: var(--space-md);
  }

  .detail-info-card :deep(.n-descriptions-table-header) {
    padding-right: var(--space-md);
    width: 90px !important;
    min-width: 90px !important;
  }
}
</style>
