<script setup lang="ts">
import { ref } from 'vue'
import { NModal, NUpload, NButton, NAlert, NDataTable, useMessage, type DataTableColumns, type UploadFileInfo } from 'naive-ui'
import { extractOCR, uploadFile, type OCRExtractResult } from '@/api/files'
import { formatFileFormat } from '@/config/displayLabels'

const props = defineProps<{
  entityType: string
  entityId: string
}>()

const emit = defineEmits<{
  extracted: [measurements: Record<string, unknown>, raw: OCRExtractResult]
}>()

const show = defineModel<boolean>('show', { default: false })
const message = useMessage()
const loading = ref(false)
const result = ref<OCRExtractResult | null>(null)
const sourceFile = ref<File | null>(null)

const columns: DataTableColumns<{ label: string; value: string }> = [
  { title: '识别项', key: 'label' },
  { title: '数值', key: 'value' },
]

async function onUpload(options: { file: UploadFileInfo }) {
  const raw = options.file.file
  if (!raw) return
  sourceFile.value = raw
  loading.value = true
  try {
    const res = await extractOCR(raw)
    result.value = res
    message.success(`报告识别完成，置信度 ${(res.confidence * 100).toFixed(0)}%`)
  } catch (e) {
    message.error(e instanceof Error ? e.message : '识别失败')
  } finally {
    loading.value = false
  }
}

async function apply() {
  if (!result.value) return
  if (sourceFile.value) {
    try {
      await uploadFile({
        file: sourceFile.value,
        entity_type: props.entityType,
        entity_id: props.entityId,
        category: 'original_report',
      })
    } catch {
      message.warning('原始报告备份失败，测量数据仍将应用')
    }
  }
  emit('extracted', result.value.measurements, result.value)
  show.value = false
  result.value = null
  sourceFile.value = null
}
</script>

<template>
  <NModal v-model:show="show" preset="card" title="报告识别录入" style="max-width: 560px">
    <p class="hint text-hint">支持上传纯文本、结构化数据、表格数据格式的报告内容。版式文档、文字文档、图片将记录原始文件并提取可解析字段（完整识别需接入 Python 服务）。</p>
    <NUpload :show-file-list="true" accept=".txt,.json,.csv,.pdf,.doc,.docx,.png,.jpg,.jpeg" :custom-request="onUpload as never">
      <NButton :loading="loading">选择报告文件</NButton>
    </NUpload>

    <NAlert v-if="result" type="info" :bordered="false" style="margin-top: 12px">
      格式：{{ formatFileFormat(result.source_format) }} · 置信度：{{ (result.confidence * 100).toFixed(0) }}%
    </NAlert>

    <NDataTable
      v-if="result?.layout_hints?.length"
      :columns="columns"
      :data="result.layout_hints"
      style="margin-top: 12px"
    />

    <template #footer>
      <NButton @click="show = false">取消</NButton>
      <NButton type="primary" :disabled="!result" @click="apply">应用识别结果</NButton>
    </template>
  </NModal>
</template>

<style scoped>
/* 布局样式见 styles/page.css */
</style>
