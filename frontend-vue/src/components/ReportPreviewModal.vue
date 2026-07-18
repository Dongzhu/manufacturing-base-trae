<script setup lang="ts">
import { ref, watch, computed } from 'vue'
import {
  NModal,
  NButton,
  NSpace,
  NScrollbar,
  NSelect,
  NInputNumber,
  NIcon,
  NSpin,
  NAlert,
  NTooltip,
} from 'naive-ui'
import type { ReportFormat } from '@/utils/reportEngine/types'

const props = withDefaults(
  defineProps<{
    show: boolean
    html?: string
    title?: string
    filename?: string
    loading?: boolean
    error?: string | null
    format?: ReportFormat
    availableFormats?: ReportFormat[]
    showZoom?: boolean
    showFormatSelector?: boolean
    showDownload?: boolean
    showPrint?: boolean
    width?: string | number
  }>(),
  {
    title: '报告预览',
    filename: () => `report_${Date.now()}.html`,
    loading: false,
    error: null,
    format: 'html',
    availableFormats: () => ['html', 'pdf', 'word', 'excel'],
    showZoom: true,
    showFormatSelector: true,
    showDownload: true,
    showPrint: true,
    width: 'min(1100px, 96vw)',
  },
)

const emit = defineEmits<{
  'update:show': [value: boolean]
  'update:format': [format: ReportFormat]
  download: [format: ReportFormat]
  print: []
  retry: []
}>()

const contentLoaded = ref(false)
const loadError = ref(false)
const zoom = ref(100)

const modalTitle = computed(() => props.title ?? '报告预览')

const zoomOptions = [
  { label: '50%', value: 50 },
  { label: '75%', value: 75 },
  { label: '100%', value: 100 },
  { label: '125%', value: 125 },
  { label: '150%', value: 150 },
  { label: '200%', value: 200 },
  { label: '适应宽度', value: -1 },
]

const formatOptions = computed(() => {
  const labels: Record<ReportFormat, string> = {
    pdf: 'PDF 版式',
    word: 'Word 文档',
    excel: 'Excel 表格',
    html: '网页预览',
  }
  return props.availableFormats.map((f) => ({ label: labels[f], value: f }))
})

const contentScale = computed(() => zoom.value === -1 ? 1 : zoom.value / 100)

const contentContainerStyle = computed(() => {
  if (zoom.value === -1) {
    return { overflow: 'auto' as const }
  }
  const scale = contentScale.value
  return {
    overflow: 'auto' as const,
    padding: `0 ${(1 - scale) * 50}%`,
  }
})

const contentStyle = computed(() => {
  const scale = contentScale.value
  return {
    transform: zoom.value === -1 ? 'none' : `scale(${scale})`,
    transformOrigin: 'top center' as const,
    minHeight: '600px',
    background: '#fff',
    boxShadow: '0 4px 12px rgba(0, 0, 0, 0.08)',
    borderRadius: '6px',
    padding: '24px',
  }
})

watch(
  () => props.show,
  (visible) => {
    if (!visible) {
      contentLoaded.value = false
      loadError.value = false
      zoom.value = 100
      return
    }
    loadContent()
  },
)

watch(
  () => props.html,
  () => {
    if (props.show) {
      contentLoaded.value = false
      loadError.value = false
      loadContent()
    }
  },
)

function loadContent() {
  if (!props.html) {
    loadError.value = true
    return
  }
  loadError.value = false
  setTimeout(() => {
    contentLoaded.value = true
  }, 150)
}

function close() {
  emit('update:show', false)
}

function onPrint() {
  emit('print')
  const printWindow = window.open('', '_blank')
  if (printWindow && props.html) {
    printWindow.document.write(props.html)
    printWindow.document.close()
    printWindow.focus()
    setTimeout(() => printWindow.print(), 300)
  } else {
    window.print()
  }
}

function onDownload() {
  emit('download', props.format)
  if (props.format === 'html' && props.html) {
    downloadHTML()
  }
}

function downloadHTML() {
  const blob = new Blob([props.html!], { type: 'text/html;charset=utf-8' })
  const url = URL.createObjectURL(blob)
  const a = document.createElement('a')
  a.href = url
  a.download = props.filename?.replace(/\.[^.]+$/, '.html') ?? `report_${Date.now()}.html`
  a.click()
  URL.revokeObjectURL(url)
}

function onZoomIn() {
  if (zoom.value === -1) zoom.value = 100
  zoom.value = Math.min(zoom.value + 25, 200)
}

function onZoomOut() {
  if (zoom.value === -1) zoom.value = 100
  zoom.value = Math.max(zoom.value - 25, 50)
}

function onZoomChange(value: number | null) {
  if (value !== null) {
    zoom.value = value
  }
}

function onFormatChange(value: ReportFormat | null) {
  if (value) {
    emit('update:format', value)
  }
}

function onRetry() {
  emit('retry')
  loadContent()
}
</script>

<template>
  <NModal
    :show="show"
    preset="card"
    :title="modalTitle"
    :style="`width: ${typeof width === 'number' ? width + 'px' : width}; max-height: 94vh`"
    :segmented="{ content: true, footer: 'soft' }"
    @update:show="emit('update:show', $event)"
  >
    <div class="preview-toolbar" v-if="showZoom || showFormatSelector">
      <NSpace align="center" :size="12">
        <template v-if="showFormatSelector">
          <span class="toolbar-label">格式：</span>
          <NSelect
            :value="format"
            :options="formatOptions"
            size="small"
            style="width: 130px"
            @update:value="onFormatChange"
          />
        </template>
        <template v-if="showZoom && format === 'html'">
          <span class="toolbar-divider" />
          <NTooltip content="缩小">
            <NButton size="small" quaternary circle @click="onZoomOut">
              <NIcon size="16">
                <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
                  <circle cx="11" cy="11" r="8" />
                  <line x1="21" y1="21" x2="16.65" y2="16.65" />
                  <line x1="8" y1="11" x2="14" y2="11" />
                </svg>
              </NIcon>
            </NButton>
          </NTooltip>
          <NSelect
            :value="zoom"
            :options="zoomOptions"
            size="small"
            style="width: 110px"
            @update:value="onZoomChange"
          />
          <NInputNumber
            v-model:value="zoom"
            size="small"
            :min="25"
            :max="300"
            :show-button="false"
            style="width: 70px"
            @update:value="(v: number | null) => v && (zoom = v)"
          >
            <template #suffix>%</template>
          </NInputNumber>
          <NTooltip content="放大">
            <NButton size="small" quaternary circle @click="onZoomIn">
              <NIcon size="16">
                <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
                  <circle cx="11" cy="11" r="8" />
                  <line x1="21" y1="21" x2="16.65" y2="16.65" />
                  <line x1="11" y1="8" x2="11" y2="14" />
                  <line x1="8" y1="11" x2="14" y2="11" />
                </svg>
              </NIcon>
            </NButton>
          </NTooltip>
        </template>
      </NSpace>
    </div>

    <NScrollbar style="max-height: calc(94vh - 200px)">
      <div class="preview-frame-wrap">
        <NSpin v-if="loading || !contentLoaded" :show="loading || !contentLoaded" class="preview-loading">
          <template #description>
            <span v-if="loading">报告生成中...</span>
            <span v-else-if="!contentLoaded && !loadError">加载预览中...</span>
          </template>
        </NSpin>

        <NAlert
          v-if="error || loadError"
          type="error"
          show-icon
          style="margin: 24px"
          :title="error ? '报告生成失败' : '预览加载失败'"
        >
          <template #default>
            <p>{{ error || '无法加载报告内容，请重试或检查网络连接。' }}</p>
            <NButton size="small" type="primary" ghost style="margin-top: 8px" @click="onRetry">
              重新加载
            </NButton>
          </template>
        </NAlert>

        <div v-show="contentLoaded && !loadError && !error" :style="contentContainerStyle">
          <div class="preview-content" :style="contentStyle" v-html="html"></div>
        </div>
      </div>
    </NScrollbar>

    <template #footer>
      <NSpace justify="space-between" align="center" wrap>
        <NSpace>
          <NButton @click="close">关闭</NButton>
        </NSpace>
        <NSpace>
          <NButton v-if="showDownload" @click="onDownload">下载 {{ format.toUpperCase() }}</NButton>
          <NButton v-if="showPrint" type="default" @click="onPrint">
            <template #icon>
              <NIcon size="16">
                <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
                  <polyline points="6 9 6 2 18 2 18 9" />
                  <path d="M6 18H4a2 2 0 0 1-2-2v-5a2 2 0 0 1 2-2h16a2 2 0 0 1 2 2v5a2 2 0 0 1-2 2h-2" />
                  <rect x="6" y="14" width="12" height="8" />
                </svg>
              </NIcon>
            </template>
            打印
          </NButton>
          <NButton type="primary" @click="onDownload">
            <template #icon>
              <NIcon size="16">
                <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
                  <path d="M21 15v4a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2v-4" />
                  <polyline points="7 10 12 15 17 10" />
                  <line x1="12" y1="15" x2="12" y2="3" />
                </svg>
              </NIcon>
            </template>
            导出报告
          </NButton>
        </NSpace>
      </NSpace>
    </template>
  </NModal>
</template>

<style scoped>
.preview-toolbar {
  padding: 8px 0 12px 0;
  border-bottom: 1px solid var(--border-color, #e5e6eb);
  margin-bottom: 12px;
}

.toolbar-label {
  font-size: 13px;
  color: var(--text-color-2, #4e5969);
}

.toolbar-divider {
  width: 1px;
  height: 20px;
  background: var(--border-color, #e5e6eb);
  margin: 0 4px;
}

.preview-frame-wrap {
  background: #f2f3f5;
  border-radius: 8px;
  padding: 16px;
  min-height: 520px;
  position: relative;
}

.preview-loading {
  position: absolute;
  top: 50%;
  left: 50%;
  transform: translate(-50%, -50%);
  z-index: 10;
}

.preview-content {
  color: #1d2129;
  word-break: break-word;
}

.preview-content :deep(h1),
.preview-content :deep(h2),
.preview-content :deep(h3),
.preview-content :deep(h4) {
  color: #1d2129;
  margin-top: 0;
}

.preview-content :deep(table) {
  border-collapse: collapse;
  width: 100%;
  margin: 16px 0;
}

.preview-content :deep(td),
.preview-content :deep(th) {
  border: 1px solid #e5e7eb;
  padding: 8px 12px;
  text-align: left;
}

.preview-content :deep(th) {
  background: #f7f8fa;
  font-weight: 600;
}

.preview-content :deep(img) {
  max-width: 100%;
  height: auto;
}
</style>
