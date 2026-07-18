<script setup lang="ts">
import { ref, computed } from 'vue'
import { NButton, NSpace, NUpload, NModal, NAlert, NDropdown, useMessage } from 'naive-ui'
import type { UploadFileInfo, DropdownOption } from 'naive-ui'
import { formatFileFormat } from '@/config/displayLabels'
import { exportEntity } from '@/api/dataio'
import { importEntity } from '@/api/dataio'
import { getEntityCapability } from '@/config/entityCapabilities'

const props = withDefaults(defineProps<{
  entity: string
  label?: string
  importable?: boolean | null
  exportable?: boolean | null
  /** 导出时附加的筛选参数（工作上下文、选中行等） */
  exportParams?: Record<string, string>
}>(), {
  importable: null,
  exportable: null,
})

const cap = computed(() => getEntityCapability(props.entity))
const showImport = computed(() => props.importable ?? cap.value?.import ?? false)
const showExport = computed(() => props.exportable ?? cap.value?.export ?? true)

const emit = defineEmits<{ imported: [] }>()

const message = useMessage()
const exporting = ref(false)
const importing = ref(false)
const showResult = ref(false)
const importErrors = ref<string[]>([])
const importSummary = ref('')

const exportOptions: DropdownOption[] = [
  { label: `导出${formatFileFormat('xlsx')}`, key: 'xlsx' },
  { label: `导出${formatFileFormat('csv')}`, key: 'csv' },
  { label: `导出${formatFileFormat('json')}`, key: 'json' },
]

function parseFilename(header: string | null, fallback: string) {
  if (!header) return fallback
  const utf8 = header.match(/filename\*=UTF-8''([^;]+)/i)
  if (utf8?.[1]) return decodeURIComponent(utf8[1])
  const plain = header.match(/filename="?([^";]+)"?/i)
  return plain?.[1] ?? fallback
}

async function onExport(format: 'csv' | 'json' | 'xlsx') {
  exporting.value = true
  try {
    const res = await exportEntity(props.entity, format, props.exportParams)
    if (!res.ok) throw new Error('导出失败')
    const blob = await res.blob()
    const fallback = `${props.entity}_${new Date().toISOString().slice(0, 10)}.${format}`
    const filename = parseFilename(res.headers.get('Content-Disposition'), fallback)
    const url = URL.createObjectURL(blob)
    const a = document.createElement('a')
    a.href = url
    a.download = filename
    a.click()
    URL.revokeObjectURL(url)
    message.success(`已导出${formatFileFormat(format)}文件`)
  } catch (e) {
    message.error(e instanceof Error ? e.message : '导出失败')
  } finally {
    exporting.value = false
  }
}

async function onImport(options: { file: UploadFileInfo }) {
  const raw = options.file.file
  if (!raw) return
  importing.value = true
  try {
    const res = await importEntity(props.entity, raw)
    importSummary.value = `成功 ${res.success_rows} 行，失败 ${res.failed_rows} 行`
    importErrors.value = res.errors ?? []
    showResult.value = true
    emit('imported')
    message.success('导入完成')
  } catch (e) {
    message.error(e instanceof Error ? e.message : '导入失败')
  } finally {
    importing.value = false
  }
}
</script>

<template>
  <NSpace>
    <NDropdown
      v-if="showExport"
      trigger="click"
      :options="exportOptions"
      @select="(key) => onExport(key as 'csv' | 'json' | 'xlsx')"
    >
      <NButton :loading="exporting">
        导出{{ label ?? '' }}
      </NButton>
    </NDropdown>
    <NUpload
      v-if="showImport"
      :show-file-list="false"
      accept=".csv,.txt,.json"
      :custom-request="onImport as never"
    >
      <NButton :loading="importing">导入{{ label ?? '' }}</NButton>
    </NUpload>
  </NSpace>

  <NModal v-model:show="showResult" preset="card" title="导入结果" style="max-width: 480px">
    <NAlert type="info" :bordered="false">{{ importSummary }}</NAlert>
    <ul v-if="importErrors.length" class="error-list">
      <li v-for="(err, i) in importErrors" :key="i">{{ err }}</li>
    </ul>
  </NModal>
</template>

<style scoped>
.error-list {
  margin: 12px 0 0;
  padding-left: 20px;
  font-size: var(--font-size-sm);
  color: #F53F3F;
}
</style>
