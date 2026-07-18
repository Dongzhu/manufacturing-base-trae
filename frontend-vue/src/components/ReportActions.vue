<script setup lang="ts">
import { computed } from 'vue'
import {
  NButton,
  NSpace,
  NSelect,
  NTag,
  NTooltip,
  NIcon,
  NPopover,
  NSpin,
  NEmpty,
  NTime,
} from 'naive-ui'
import type { ReportFormat } from '@/utils/reportEngine/types'
import type { CustomTemplate } from '@/api/templates'
import type { TemplateBinding, BusinessObjectReport } from '@/api/template-bindings'

const props = defineProps<{
  disabled?: boolean
  generating?: boolean
  previewLoading?: boolean
  resolving?: boolean
  reportUrl?: string
  pdfReportUrl?: string
  previewLabel?: string
  generateLabel?: string
  mode?: 'compact' | 'full'
  selectedFormat?: ReportFormat
  availableFormats?: ReportFormat[]
  templates?: CustomTemplate[]
  bindings?: TemplateBinding[]
  selectedTemplateId?: string
  selectedBindingId?: string
  matchSource?: string
  matchSourceLabel?: string
  showTemplateSelector?: boolean
  showFormatSelector?: boolean
  showHistory?: boolean
  reportHistory?: BusinessObjectReport[]
  historyLoading?: boolean
}>()

const emit = defineEmits<{
  preview: []
  generate: []
  'update:selectedFormat': [format: ReportFormat]
  'update:selectedTemplateId': [id: string]
  'update:selectedBindingId': [id: string]
  toggleHistory: []
  downloadHistory: [report: BusinessObjectReport]
}>()

const formatOptions = computed(() => {
  const formats = props.availableFormats ?? ['html', 'pdf']
  const labels: Record<ReportFormat, string> = {
    pdf: 'PDF',
    word: 'Word',
    excel: 'Excel',
    html: '网页',
  }
  return formats.map((f) => ({ label: labels[f], value: f }))
})

const templateOptions = computed(() => {
  const opts: { label: string; value: string }[] = []
  if (props.templates) {
    for (const t of props.templates) {
      let label = t.template_name
      if (t.is_default) label += ' (默认)'
      if (t.status === 'draft') label += ' [草稿]'
      opts.push({ label, value: t.id })
    }
  }
  return opts
})

const bindingOptions = computed(() => {
  const opts: { label: string; value: string }[] = []
  if (props.bindings) {
    for (const b of props.bindings) {
      let label = b.binding_name
      if (b.priority > 100) label += ` (优先级:${b.priority})`
      if (!b.enabled) label += ' [已禁用]'
      opts.push({ label, value: b.id })
    }
  }
  return opts
})

const matchSourceTagType = computed(() => {
  const types: Record<string, 'success' | 'info' | 'warning' | 'default'> = {
    binding: 'success',
    default: 'info',
    report_template_id: 'warning',
    none: 'default',
  }
  return types[props.matchSource ?? 'none'] ?? 'default'
})

function onFormatChange(value: ReportFormat | null) {
  if (value) emit('update:selectedFormat', value)
}

function parseTime(value: string | number | Date | null | undefined): number | Date | undefined {
  if (value === null || value === undefined) return undefined
  if (typeof value === 'number') return value
  if (value instanceof Date) return value
  const ts = Date.parse(value)
  return Number.isNaN(ts) ? undefined : ts
}

function onTemplateChange(value: string | null) {
  if (value) emit('update:selectedTemplateId', value)
}

function onBindingChange(value: string | null) {
  if (value) emit('update:selectedBindingId', value)
}
</script>

<template>
  <NSpace :size="mode === 'compact' ? 8 : 12" :wrap="mode !== 'compact'">
    <NPopover
      v-if="showTemplateSelector"
      trigger="click"
      placement="bottom-start"
      :width="360"
    >
      <template #trigger>
        <NButton size="small" :loading="resolving">
          <template #icon>
            <NIcon size="14">
              <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
                <rect x="3" y="3" width="18" height="18" rx="2" ry="2" />
                <line x1="3" y1="9" x2="21" y2="9" />
                <line x1="9" y1="21" x2="9" y2="9" />
              </svg>
            </NIcon>
          </template>
          模板
          <NTag v-if="matchSource" :type="matchSourceTagType" size="small" round :bordered="false" style="margin-left: 4px">
            {{ matchSourceLabel }}
          </NTag>
        </NButton>
      </template>
      <div>
        <NSpace vertical :size="12">
          <div v-if="bindings && bindings.length > 0">
            <div style="font-size: 12px; color: var(--text-color-3); margin-bottom: 6px">匹配规则</div>
            <NSelect
              :value="selectedBindingId"
              :options="bindingOptions"
              placeholder="选择绑定规则"
              size="small"
              @update:value="onBindingChange"
            />
          </div>
          <div v-if="templates && templates.length > 0">
            <div style="font-size: 12px; color: var(--text-color-3); margin-bottom: 6px">可用模板</div>
            <NSelect
              :value="selectedTemplateId"
              :options="templateOptions"
              placeholder="选择模板"
              size="small"
              filterable
              @update:value="onTemplateChange"
            />
          </div>
          <div v-if="(!templates || templates.length === 0) && (!bindings || bindings.length === 0)">
            <NEmpty size="small" description="暂无可用模板" />
          </div>
        </NSpace>
      </div>
    </NPopover>

    <NSelect
      v-if="showFormatSelector && availableFormats && availableFormats.length > 1"
      :value="selectedFormat"
      :options="formatOptions"
      size="small"
      style="width: 100px"
      @update:value="onFormatChange"
    />

    <NButton size="small" :disabled="disabled" :loading="previewLoading" @click="$emit('preview')">
      {{ previewLabel ?? '预览' }}
    </NButton>

    <NButton
      type="primary"
      ghost
      size="small"
      :disabled="disabled"
      :loading="generating"
      @click="$emit('generate')"
    >
      {{ generateLabel ?? '生成' }}
    </NButton>

    <template v-if="reportUrl || pdfReportUrl">
      <NButton v-if="reportUrl" tag="a" :href="reportUrl" target="_blank" size="small" quaternary>
        网页版
      </NButton>
      <NButton
        v-if="pdfReportUrl"
        tag="a"
        :href="pdfReportUrl"
        target="_blank"
        type="primary"
        ghost
        size="small"
      >
        PDF版
      </NButton>
    </template>

    <NTooltip v-if="showHistory" content="历史报告">
      <NPopover trigger="click" placement="bottom-end" :width="320">
        <template #trigger>
          <NButton size="small" quaternary circle @click="$emit('toggleHistory')">
            <NIcon size="16">
              <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
                <circle cx="12" cy="12" r="10" />
                <polyline points="12 6 12 12 16 14" />
              </svg>
            </NIcon>
          </NButton>
        </template>
        <div>
          <div style="font-weight: 600; margin-bottom: 8px">历史报告</div>
          <NSpin :show="historyLoading">
            <div v-if="!reportHistory || reportHistory.length === 0" style="padding: 16px 0">
              <NEmpty size="small" description="暂无历史记录" />
            </div>
            <div v-else style="max-height: 280px; overflow-y: auto">
              <NSpace vertical :size="8">
                <div
                  v-for="r in reportHistory"
                  :key="r.id"
                  class="history-item"
                  @click="emit('downloadHistory', r)"
                >
                  <div class="history-item-main">
                    <NTag size="tiny" :type="r.status === 'rendered' ? 'success' : r.status === 'failed' ? 'error' : 'default'">
                      {{ r.file_format?.toUpperCase() }}
                    </NTag>
                    <span class="history-title">{{ r.title || r.report_no || '未命名报告' }}</span>
                  </div>
                  <div class="history-time">
                    <NTime :time="parseTime(r.rendered_at)" format="yyyy-MM-dd HH:mm" />
                    <span v-if="r.file_size" style="margin-left: 8px; color: var(--text-color-3)">
                      {{ (r.file_size / 1024).toFixed(1) }}KB
                    </span>
                  </div>
                </div>
              </NSpace>
            </div>
          </NSpin>
        </div>
      </NPopover>
    </NTooltip>
  </NSpace>
</template>

<style scoped>
.history-item {
  padding: 8px 10px;
  border-radius: 6px;
  cursor: pointer;
  transition: background-color 0.2s;
}

.history-item:hover {
  background-color: var(--hover-color, #f5f7fa);
}

.history-item-main {
  display: flex;
  align-items: center;
  gap: 6px;
  font-size: 13px;
}

.history-title {
  flex: 1;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.history-time {
  margin-top: 4px;
  margin-left: 26px;
  font-size: 11px;
  color: var(--text-color-3);
}
</style>
