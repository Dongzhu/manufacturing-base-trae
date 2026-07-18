<script setup lang="ts">
import { ref, onMounted, computed } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { NCard, NButton, NSpace, NTag, NInput, NSpin, NPopconfirm, useMessage } from 'naive-ui'
import {
  getInspection,
  submitInspection,
  generateReport,
  previewReport,
  reviseInspection,
  deleteInspection,
  parseSchema,
  parseMeasurements,
  INSPECTION_RESULT,
  type QualityInspection,
} from '@/api/quality'
import DynamicSchemaForm from '@/components/DynamicSchemaForm.vue'
import OCRUploadDialog from '@/components/OCRUploadDialog.vue'
import FileAttachments from '@/components/FileAttachments.vue'
import EntityLinkagePanel from '@/components/EntityLinkagePanel.vue'
import EntityCapabilityTags from '@/components/EntityCapabilityTags.vue'
import ReviseAction from '@/components/ReviseAction.vue'
import TraceTimelinePanel from '@/components/TraceTimelinePanel.vue'
import ReportActions from '@/components/ReportActions.vue'
import ReportPreviewModal from '@/components/ReportPreviewModal.vue'
import InspectionReportSealPanel from '@/components/InspectionReportSealPanel.vue'
import { useBreakpoints } from '@/composables/useBreakpoints'
import { useEntityReport } from '@/composables/useEntityReport'
import { formatInspectionType, formatLinkCode } from '@/config/displayLabels'

const route = useRoute()
const router = useRouter()
const message = useMessage()
const { isMobile } = useBreakpoints()

const loading = ref(true)
const inspection = ref<QualityInspection | null>(null)
const traceReloadToken = ref(0)
const measurements = ref<Record<string, unknown>>({})
const remark = ref('')
const showOCR = ref(false)

const schema = computed(() => parseSchema(inspection.value?.template))
const isPending = computed(() => inspection.value?.result === 'pending')
const canRevise = computed(() => inspection.value?.result != null && inspection.value.result !== 'pending')
const resultTag = computed(() => {
  const r = inspection.value?.result ?? 'pending'
  return INSPECTION_RESULT[r] ?? { label: r, type: 'default' as const }
})

const {
  showPreview, previewHtml, previewTitle, previewFilename,
  reportUrl, pdfReportUrl, generating,
  onPreview, onGenerate, loadFromRecord,
} = useEntityReport({
  mode: 'legacy',
  entityType: 'inspection',
  entityId: () => (route.params.id as string) ?? '',
  preview: () => previewReport(route.params.id as string),
  generate: () => generateReport(route.params.id as string),
  previewTitle: () => `检验报告 · ${inspection.value?.inspection_no ?? ''}`,
  previewFilename: () => `${inspection.value?.inspection_no ?? 'inspection'}-report.html`,
  generateSuccessMessage: (hasPdf) => (hasPdf ? '版式报告已生成并备份' : '报告已生成并备份'),
  generateDisabled: () => isPending.value,
})

async function load() {
  loading.value = true
  try {
    const res = await getInspection(route.params.id as string)
    inspection.value = res
    traceReloadToken.value += 1
    measurements.value = parseMeasurements(res)
    remark.value = res.remark ?? ''
    loadFromRecord(res)
  } catch (e) {
    message.error(e instanceof Error ? e.message : '加载失败')
  } finally {
    loading.value = false
  }
}

async function onSubmit() {
  try {
    const res = await submitInspection(route.params.id as string, { measurements: measurements.value, remark: remark.value })
    inspection.value = res
    traceReloadToken.value += 1
    message.success('检验已提交')
  } catch (e) {
    message.error(e instanceof Error ? e.message : '提交失败')
  }
}

function onOCRExtracted(data: Record<string, unknown>) {
  measurements.value = { ...measurements.value, ...data }
}

async function handleRevise(reason: string) {
  try {
    const res = await reviseInspection(route.params.id as string, reason)
    inspection.value = res
    traceReloadToken.value += 1
    measurements.value = parseMeasurements(res)
    message.success('已退回修正，可重新录入')
  } catch (e) {
    message.error(e instanceof Error ? e.message : '修正失败')
  }
}

async function handleDelete() {
  try {
    await deleteInspection(route.params.id as string)
    message.success('已删除')
    router.push({ name: 'quality-inspections' })
  } catch (e) {
    message.error(e instanceof Error ? e.message : '删除失败')
  }
}

function onSealsSaved(updated: QualityInspection) {
  inspection.value = updated
}

function onSealsPreview() {
  if (!isPending.value) onPreview()
}

onMounted(load)
</script>

<template>
  <div class="page inspection-detail">
    <header class="page-header page-header--detail">
      <div class="page-title-block">
        <NButton quaternary class="page-back" @click="router.back()">← 返回</NButton>
        <h2>检验详情 · {{ inspection?.inspection_no }}</h2>
        <NSpace class="capability-tags">
          <NTag :type="resultTag.type">{{ resultTag.label }}</NTag>
          <NTag>{{ formatInspectionType(inspection?.inspection_type ?? '') }}</NTag>
          <NTag v-if="inspection?.report_generated" type="success">报告已生成</NTag>
          <EntityCapabilityTags entity-key="quality_inspections" />
        </NSpace>
      </div>
      <NSpace :vertical="isMobile" class="page-actions">
        <NButton v-if="isPending" type="primary" @click="onSubmit">提交检验</NButton>
        <NButton v-if="isPending" @click="showOCR = true">报告识别录入</NButton>
        <NPopconfirm v-if="isPending" @positive-click="handleDelete">
          <template #trigger><NButton type="error" quaternary>删除</NButton></template>
          确认删除该检验单？
        </NPopconfirm>
        <ReviseAction v-if="canRevise" @revise="handleRevise" />
        <ReportActions
          :disabled="isPending"
          :generating="generating"
          :report-url="reportUrl"
          :pdf-report-url="pdfReportUrl"
          @preview="onPreview"
          @generate="onGenerate"
        />
        <NButton
          v-if="inspection?.correlation_id"
          @click="router.push({ name: 'trace-graph', query: { id: inspection.correlation_id } })"
        >
          全链路图谱
        </NButton>
      </NSpace>
    </header>

      <NSpin :show="loading">
        <div class="detail-grid">
          <NCard title="基本信息" class="glass-card" :bordered="false">
            <div class="info-row">
              <span class="info-label">链路标识：</span>
              <span class="info-value">{{ formatLinkCode(inspection?.correlation_id) }}</span>
            </div>
          </NCard>

          <NCard title="检验数据" class="glass-card" :bordered="false">
          <DynamicSchemaForm v-if="schema" :schema="schema" v-model="measurements" />
          <p v-else class="meta">无模板定义</p>
          <NInput v-model:value="remark" type="textarea" placeholder="备注" style="margin-top: 12px" />
        </NCard>

        <NCard title="文件与备份" class="glass-card" :bordered="false">
          <FileAttachments
            v-if="inspection"
            entity-type="quality_inspection"
            :entity-id="inspection.id"
          />
        </NCard>

        <InspectionReportSealPanel
          v-if="inspection && !isPending"
          :inspection="inspection"
          @saved="onSealsSaved"
          @preview="onSealsPreview"
        />
      </div>

      <TraceTimelinePanel
        v-if="inspection?.correlation_id"
        :correlation-id="inspection.correlation_id"
        :highlight-entity-id="inspection.id"
        :reload-token="traceReloadToken"
        class="mt-section"
      />

      <EntityLinkagePanel
        v-if="inspection?.correlation_id"
        :correlation-id="inspection.correlation_id"
        class="mt-section"
      />
    </NSpin>

    <OCRUploadDialog
      v-if="inspection"
      v-model:show="showOCR"
      entity-type="quality_inspection"
      :entity-id="inspection.id"
      @extracted="onOCRExtracted"
    />

    <ReportPreviewModal
      v-model:show="showPreview"
      :html="previewHtml"
      :title="previewTitle"
      :filename="previewFilename"
    />
  </div>
</template>

<style scoped>
/* 布局样式见 styles/page.css */
</style>
