<script setup lang="ts">
import { ref, onMounted, computed, h } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import {
  NCard, NSpace, NButton, NTag, NUpload, NDataTable, NEmpty, NSpin,
  NDescriptions, NDescriptionsItem, NPopconfirm, NAlert, NGrid, NGi, useMessage,
  type DataTableColumns, type UploadCustomRequestOptions,
} from 'naive-ui'
import {
  scanUploadContract, listContractOCRResults, applyContractOCRResult,
  OCR_STATUS_LABELS,
  type ContractOCRResult, type ContractStructuredFields,
} from '@/api/contract'
import { useScrollX } from '@/composables/useScrollX'
import { useHoverInfo } from '@/composables/useHoverInfo'
import HoverInfoCard from '@/components/HoverInfoCard.vue'
import { useBreakpoints } from '@/composables/useBreakpoints'

const route = useRoute()
const router = useRouter()
const message = useMessage()
const { isMobile } = useBreakpoints()

const contractId = computed(() => route.params.id as string)
const loading = ref(false)
const uploading = ref(false)
const acting = ref(false)
const ocrResults = ref<ContractOCRResult[]>([])
const selectedResult = ref<ContractOCRResult | null>(null)
const structuredFields = ref<ContractStructuredFields | null>(null)

async function load() {
  loading.value = true
  try {
    ocrResults.value = (await listContractOCRResults(contractId.value)) ?? []
    if (ocrResults.value.length > 0) {
      selectResult(ocrResults.value[0])
    }
  } catch (e) {
    message.error(e instanceof Error ? e.message : '加载失败')
  } finally {
    loading.value = false
  }
}

function selectResult(result: ContractOCRResult) {
  selectedResult.value = result
  if (result.structured_data) {
    try {
      structuredFields.value = JSON.parse(result.structured_data)
    } catch {
      structuredFields.value = null
    }
  } else {
    structuredFields.value = null
  }
}

async function handleUpload(options: UploadCustomRequestOptions) {
  uploading.value = true
  try {
    const file = options.file.file
    if (!file) {
      message.error('文件无效')
      return
    }
    const result = await scanUploadContract(contractId.value, file)
    message.success('扫描件已上传，OCR 识别已启动')
    await load()
    if (result) {
      selectResult(result)
    }
  } catch (e) {
    message.error(e instanceof Error ? e.message : '上传失败')
  } finally {
    uploading.value = false
  }
}

async function handleApply(result: ContractOCRResult) {
  acting.value = true
  try {
    await applyContractOCRResult(contractId.value, result.id)
    message.success('OCR 结构化结果已应用到合同')
  } catch (e) {
    message.error(e instanceof Error ? e.message : '应用失败')
  } finally {
    acting.value = false
  }
}

async function refreshResult() {
  const selected = selectedResult.value
  if (!selected) return
  try {
    ocrResults.value = (await listContractOCRResults(contractId.value)) ?? []
    const updated = ocrResults.value.find(r => r.id === selected.id)
    if (updated) {
      selectResult(updated)
    }
  } catch (e) {
    message.error(e instanceof Error ? e.message : '刷新失败')
  }
}

function formatConfidence(confidence?: number) {
  if (confidence == null) return '-'
  return `${confidence.toFixed(1)}%`
}

function getConfidenceType(confidence?: number): 'success' | 'warning' | 'error' | 'default' {
  if (confidence == null) return 'default'
  if (confidence >= 90) return 'success'
  if (confidence >= 70) return 'warning'
  return 'error'
}

const resultColumns: DataTableColumns<ContractOCRResult> = [
  {
    title: '状态',
    key: 'ocr_status',
    width: 100,
    render: (r) => {
      const s = OCR_STATUS_LABELS[r.ocr_status ?? 'pending'] ?? { label: r.ocr_status ?? '-', type: 'default' as const }
      return h(NTag, { size: 'small', type: s.type, round: true }, () => s.label)
    },
  },
  {
    title: '置信度',
    key: 'confidence',
    width: 100,
    render: (r) => h(NTag, {
      size: 'small',
      type: getConfidenceType(r.confidence),
      round: true,
    }, () => formatConfidence(r.confidence)),
  },
  {
    title: 'OCR 来源',
    key: 'ocr_source',
    width: 100,
  },
  {
    title: '文件哈希',
    key: 'file_hash',
    minWidth: 160,
    ellipsis: { tooltip: true },
    render: (r) => h('span', { class: 'mono' }, r.file_hash ? r.file_hash.slice(0, 16) + '...' : '-'),
  },
  {
    title: '处理时间',
    key: 'processed_at',
    width: 160,
    render: (r) => r.processed_at ? new Date(r.processed_at).toLocaleString('zh-CN') : '-',
  },
  {
    title: '操作',
    key: 'actions',
    width: 200,
    fixed: 'right',
    render: (r) => h(NSpace, { size: 4 }, () => [
      h(NButton, {
        ghost: true,
        size: 'small',
        type: r.id === selectedResult?.id ? 'primary' : 'default',
        onClick: () => selectResult(r),
      }, () => r.id === selectedResult?.id ? '已选中' : '查看'),
      r.ocr_status === 'completed' ? h(NPopconfirm, { onPositiveClick: () => handleApply(r) }, {
        trigger: () => h(NButton, {
          ghost: true,
          size: 'small',
          type: 'success',
          loading: acting.value,
        }, () => '应用到合同'),
        default: () => '确认将 OCR 抽取的签约方/标的/日期等字段应用到合同？',
      }) : null,
    ]),
  },
]

onMounted(load)

const {
  hoveredItem: hoveredOcrResult,
  cardStyle: hoverCardStyle,
  isVisible: hoverCardVisible,
  getRowProps,
  handleCardEnter,
  handleCardLeave,
} = useHoverInfo<ContractOCRResult>({ cardClass: 'contract-scan-hover-info' })

const ocrScrollX = useScrollX(resultColumns, { fixedRightPadding: 48, maxWidth: 1800 })
</script>

<template>
  <div class="page contract-scan-page">
    <header class="page-header page-header--detail">
      <div class="page-title-block">
        <NButton quaternary class="page-back" @click="router.back()">&larr; 返回</NButton>
        <h2>纸质合同扫描 + OCR 结构化</h2>
      </div>
      <NSpace :wrap="true" :size="12" class="page-actions scan-actions">
        <NButton @click="router.push({ name: 'contract-editor', params: { id: contractId } })">返回编辑</NButton>
        <NButton @click="refreshResult">刷新状态</NButton>
      </NSpace>
    </header>

    <NAlert type="info" :show-icon="true" class="mb-md">
      上传纸质合同扫描件（PDF/图片），OCR 自动识别并结构化抽取签约方/标的/日期/金额等关键字段
    </NAlert>

    <div class="scan-upload-section glass-card section">
      <h3>扫描上传</h3>
      <div class="upload-zone">
        <div class="upload-icon">📄</div>
        <p class="upload-text">拖拽或点击上传扫描件</p>
        <p class="upload-hint">支持 PDF / PNG / JPG / JPEG / WEBP 格式</p>
        <NUpload
          :show-file-list="false"
          accept=".pdf,.png,.jpg,.jpeg,.webp"
          :custom-request="handleUpload"
          :disabled="uploading"
        >
          <NButton :loading="uploading" type="primary" size="large">
            {{ uploading ? '识别中...' : '选择扫描件上传' }}
          </NButton>
        </NUpload>
      </div>
    </div>

    <NSpin :show="loading">
      <div class="glass-card section mt-section">
        <h3>OCR 识别结果列表 <span class="section-count">({{ ocrResults.length }})</span></h3>
        <NEmpty v-if="!ocrResults.length" description="暂无 OCR 识别记录，请上传扫描件" class="empty-state" />
        <NDataTable v-else
          :columns="resultColumns"
          :data="ocrResults"
          :scroll-x="ocrScrollX"
          striped
          :row-key="(r: ContractOCRResult) => r.id"
          :row-props="getRowProps"
          :pagination="false"
          size="small"
        />
      </div>

      <div v-if="selectedResult" class="detail-sections mt-section">
        <div class="glass-card section">
          <h3>OCR 原始文本</h3>
          <div v-if="selectedResult.error_message" class="error-msg">
            <NTag type="error" size="small" round class="mb-sm">识别失败</NTag>
            <p>{{ selectedResult.error_message }}</p>
          </div>
          <pre v-else-if="selectedResult.raw_text" class="raw-text">{{ selectedResult.raw_text }}</pre>
          <NEmpty v-else description="暂无原始文本" class="empty-state--compact" />
        </div>

        <div v-if="structuredFields" class="glass-card section mt-section">
          <h3>结构化抽取结果 <span class="section-subtitle">（依据《民法典》第四百七十条合同八要素）</span></h3>
          <NDescriptions :column="isMobile ? 1 : 2" label-placement="left" bordered size="small">
            <NDescriptionsItem label="合同标题">{{ structuredFields.title ?? '-' }}</NDescriptionsItem>
            <NDescriptionsItem label="合同编号">{{ structuredFields.contract_no ?? '-' }}</NDescriptionsItem>
            <NDescriptionsItem label="合同类型">{{ structuredFields.contract_type ?? '-' }}</NDescriptionsItem>
            <NDescriptionsItem label="币种">{{ structuredFields.currency ?? '-' }}</NDescriptionsItem>
            <NDescriptionsItem label="合同金额">
              <span v-if="structuredFields.total_amount" class="amount-highlight">
                ¥{{ structuredFields.total_amount.toFixed(2) }}
              </span>
              <span v-else>-</span>
            </NDescriptionsItem>
            <NDescriptionsItem label="签署地点">{{ structuredFields.signing_location ?? '-' }}</NDescriptionsItem>
            <NDescriptionsItem label="签署日期">{{ structuredFields.sign_date ?? '-' }}</NDescriptionsItem>
            <NDescriptionsItem label="生效日期">{{ structuredFields.effective_date ?? '-' }}</NDescriptionsItem>
            <NDescriptionsItem label="到期日期">{{ structuredFields.expiry_date ?? '-' }}</NDescriptionsItem>
          </NDescriptions>

          <div v-if="structuredFields.parties?.length" class="sub-section">
            <h4>签约方</h4>
            <div class="parties-grid">
              <div v-for="(party, idx) in structuredFields.parties" :key="idx" class="party-card">
                <div class="party-header">
                  <NTag size="small" :type="party.role === 'buyer' ? 'info' : 'success'" round>
                    {{ party.role === 'buyer' ? '买方' : '卖方' }}
                  </NTag>
                </div>
                <div class="party-name">{{ party.name }}</div>
                <div v-if="party.tax_no" class="party-info">
                  <span class="info-label">税号：</span>{{ party.tax_no }}
                </div>
                <div v-if="party.legal_rep" class="party-info">
                  <span class="info-label">法人：</span>{{ party.legal_rep }}
                </div>
              </div>
            </div>
          </div>

          <div v-if="structuredFields.items?.length" class="sub-section">
            <h4>标的清单</h4>
            <div class="items-list">
              <div v-for="(item, idx) in structuredFields.items" :key="idx" class="item-row">
                <span class="item-index">{{ idx + 1 }}</span>
                <div class="item-content">
                  <span class="item-name">{{ item.name }}</span>
                  <span v-if="item.spec" class="item-spec">{{ item.spec }}</span>
                  <div class="item-meta">
                    <span v-if="item.quantity">数量: {{ item.quantity }} {{ item.unit ?? '' }}</span>
                    <span v-if="item.unit_price">单价: ¥{{ item.unit_price.toFixed(2) }}</span>
                    <span v-if="item.amount" class="item-amount">金额: ¥{{ item.amount.toFixed(2) }}</span>
                  </div>
                </div>
              </div>
            </div>
          </div>

          <div v-if="structuredFields.payment_terms || structuredFields.breach_clause || structuredFields.dispute_clause" class="sub-section">
            <h4>条款抽取</h4>
            <NDescriptions :column="1" label-placement="left" bordered size="small">
              <NDescriptionsItem v-if="structuredFields.payment_terms" label="付款条款">
                {{ structuredFields.payment_terms }}
              </NDescriptionsItem>
              <NDescriptionsItem v-if="structuredFields.breach_clause" label="违约条款">
                {{ structuredFields.breach_clause }}
              </NDescriptionsItem>
              <NDescriptionsItem v-if="structuredFields.dispute_clause" label="争议解决">
                {{ structuredFields.dispute_clause }}
              </NDescriptionsItem>
            </NDescriptions>
          </div>

          <div v-if="selectedResult.ocr_status === 'completed'" class="apply-action-bar">
            <NPopconfirm @positive-click="handleApply(selectedResult)">
              <template #trigger>
                <NButton type="primary" size="large" :loading="acting">
                  应用到合同
                </NButton>
              </template>
              确认将 OCR 抽取的签约方/标的/日期等字段应用到合同？
            </NPopconfirm>
          </div>
        </div>
      </div>
    </NSpin>

    <HoverInfoCard
      :visible="hoverCardVisible && !!hoveredOcrResult"
      :style="hoverCardStyle"
      class="contract-scan-hover-info"
      @mouseenter="handleCardEnter"
      @mouseleave="handleCardLeave"
    >
      <template #header>
        <span class="hover-info-card__code mono">{{ hoveredOcrResult?.id }}</span>
        <NTag size="small" :bordered="false" :type="OCR_STATUS_LABELS[hoveredOcrResult?.ocr_status ?? 'pending']?.type ?? 'default'" round>
          {{ OCR_STATUS_LABELS[hoveredOcrResult?.ocr_status ?? 'pending']?.label ?? hoveredOcrResult?.ocr_status ?? '-' }}
        </NTag>
      </template>
      <div class="hover-info-card__grid" v-if="hoveredOcrResult">
        <div v-if="hoveredOcrResult.file_hash" class="hover-info-card__full">
          <dt>文件哈希</dt>
          <dd class="hover-info-card__code mono hash-text">{{ hoveredOcrResult.file_hash }}</dd>
        </div>
        <div>
          <dt>置信度</dt>
          <dd>{{ formatConfidence(hoveredOcrResult.confidence) }}</dd>
        </div>
        <div>
          <dt>OCR 来源</dt>
          <dd>{{ hoveredOcrResult.ocr_source ?? '-' }}</dd>
        </div>
        <div>
          <dt>处理时间</dt>
          <dd>{{ hoveredOcrResult.processed_at ? new Date(hoveredOcrResult.processed_at).toLocaleString('zh-CN') : '-' }}</dd>
        </div>
        <div v-if="hoveredOcrResult.error_message">
          <dt>错误信息</dt>
          <dd class="text-error">{{ hoveredOcrResult.error_message }}</dd>
        </div>
      </div>
    </HoverInfoCard>
  </div>
</template>

<style scoped>
.contract-scan-page {
  padding: 0;
}

.mb-md {
  margin-bottom: var(--space-md);
  border-radius: var(--radius-md);
}

.mb-sm {
  margin-bottom: var(--space-sm);
}

.mono {
  font-family: 'Cascadia Code', 'Consolas', 'Monaco', monospace;
  font-size: var(--font-size-xs);
  word-break: break-all;
}

.scan-upload-section {
  text-align: center;
}

.upload-zone {
  padding: var(--space-xl) var(--space-md);
  border: 2px dashed var(--border-color);
  border-radius: var(--radius-md);
  background: var(--color-bg-hover);
  transition: all 0.2s ease;
}

.upload-zone:hover {
  border-color: var(--color-primary);
  background: var(--color-primary-light);
}

.upload-icon {
  font-size: 48px;
  margin-bottom: var(--space-md);
}

.upload-text {
  font-size: var(--font-size-lg);
  font-weight: 600;
  color: var(--text-primary);
  margin: 0 0 var(--space-xs);
}

.upload-hint {
  font-size: var(--font-size-sm);
  color: var(--text-secondary);
  margin: 0 0 var(--space-lg);
}

.section-count {
  font-size: var(--font-size-sm);
  font-weight: 400;
  color: var(--text-secondary);
}

.section-subtitle {
  font-size: var(--font-size-sm);
  font-weight: 400;
  color: var(--text-secondary);
}

.empty-state {
  padding: var(--space-xl) 0;
}

.empty-state--compact {
  padding: var(--space-lg) 0;
}

.detail-sections {
  display: flex;
  flex-direction: column;
}

.raw-text {
  background: var(--color-bg-hover);
  padding: var(--space-md);
  border-radius: var(--radius-sm);
  max-height: 300px;
  overflow-y: auto;
  white-space: pre-wrap;
  word-break: break-all;
  font-size: var(--font-size-sm);
  line-height: 1.7;
  margin: 0;
}

.error-msg {
  padding: var(--space-md);
  background: var(--color-error-light);
  border-radius: var(--radius-sm);
  border-left: 3px solid var(--color-error);
}

.error-msg p {
  margin: var(--space-sm) 0 0;
  color: var(--color-error);
  font-size: var(--font-size-sm);
}

.amount-highlight {
  font-weight: 600;
  color: var(--color-primary);
  font-size: var(--font-size-base);
}

.sub-section {
  margin-top: var(--space-lg);
}

.sub-section h4 {
  margin: 0 0 var(--space-md);
  font-size: var(--font-size-base);
  font-weight: 600;
  color: var(--text-primary);
  padding-bottom: var(--space-sm);
  border-bottom: 1px solid var(--border-color-light);
}

.parties-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(280px, 1fr));
  gap: var(--space-md);
}

.party-card {
  padding: var(--space-md);
  border: 1px solid var(--border-color);
  border-radius: var(--radius-sm);
  background: var(--color-card-bg);
  transition: all 0.2s ease;
}

.party-card:hover {
  border-color: var(--color-primary);
  box-shadow: var(--shadow-sm);
}

.party-header {
  margin-bottom: var(--space-sm);
}

.party-name {
  font-weight: 600;
  font-size: var(--font-size-base);
  color: var(--text-primary);
  margin-bottom: var(--space-xs);
}

.party-info {
  font-size: var(--font-size-sm);
  color: var(--text-secondary);
  margin-top: 4px;
}

.info-label {
  color: var(--text-tertiary);
}

.items-list {
  display: flex;
  flex-direction: column;
  gap: var(--space-sm);
}

.item-row {
  display: flex;
  gap: var(--space-md);
  padding: var(--space-sm) var(--space-md);
  border: 1px solid var(--border-color-light);
  border-radius: var(--radius-sm);
  background: var(--color-bg-hover);
}

.item-index {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 24px;
  height: 24px;
  border-radius: 50%;
  background: var(--color-primary-light);
  color: var(--color-primary);
  font-size: var(--font-size-xs);
  font-weight: 600;
  flex-shrink: 0;
}

.item-content {
  flex: 1;
  min-width: 0;
}

.item-name {
  font-weight: 500;
  color: var(--text-primary);
}

.item-spec {
  color: var(--text-secondary);
  margin-left: var(--space-sm);
  font-size: var(--font-size-sm);
}

.item-meta {
  display: flex;
  flex-wrap: wrap;
  gap: var(--space-md);
  margin-top: 4px;
  font-size: var(--font-size-sm);
  color: var(--text-secondary);
}

.item-amount {
  color: var(--color-primary);
  font-weight: 500;
}

.apply-action-bar {
  margin-top: var(--space-lg);
  padding-top: var(--space-lg);
  border-top: 1px solid var(--border-color-light);
  text-align: center;
}

.hash-text {
  font-size: 11px;
  word-break: break-all;
}

.text-error {
  color: var(--color-error);
}

.scan-actions {
  display: flex;
}
</style>
