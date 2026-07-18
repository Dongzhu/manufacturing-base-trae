<script setup lang="ts">
import { ref, watch } from 'vue'
import { NButton, NUpload, NList, NListItem, NThing, useMessage, type UploadFileInfo } from 'naive-ui'
import { listFiles, uploadFile, getFileDownloadUrl, type DocumentFile } from '@/api/files'
import { formatFileCategory, formatFileSize } from '@/config/displayLabels'

const props = defineProps<{
  entityType: string
  entityId: string
  title?: string
}>()

const message = useMessage()
const files = ref<DocumentFile[]>([])
const loading = ref(false)

async function load() {
  if (!props.entityId) return
  loading.value = true
  try {
    const res = await listFiles(props.entityType, props.entityId)
    files.value = res
  } catch (e) {
    message.error(e instanceof Error ? e.message : '加载附件失败')
  } finally {
    loading.value = false
  }
}

async function onUpload(options: { file: UploadFileInfo }) {
  const raw = options.file.file
  if (!raw) return
  try {
    await uploadFile({ file: raw, entity_type: props.entityType, entity_id: props.entityId })
    message.success('上传成功')
    load()
  } catch (e) {
    message.error(e instanceof Error ? e.message : '上传失败')
  }
}

watch(() => props.entityId, load, { immediate: true })
</script>

<template>
  <div class="attachments">
    <div class="attachments-header">
      <span class="title">{{ title ?? '关联文件' }}</span>
      <NUpload :show-file-list="false" :custom-request="onUpload as never">
        <NButton>上传备份</NButton>
      </NUpload>
    </div>
    <NList v-if="files.length" bordered>
      <NListItem v-for="f in files" :key="f.id">
        <NThing :title="f.original_name" :description="`${formatFileCategory(f.file_category)} · ${formatFileSize(f.file_size)}`">
          <template #header-extra>
            <NButton
              quaternary
              tag="a"
              :href="getFileDownloadUrl(f.id)"
              target="_blank"
            >
              查看
            </NButton>
          </template>
        </NThing>
      </NListItem>
    </NList>
    <p v-else-if="!loading" class="meta">暂无关联文件</p>
  </div>
</template>

<style scoped>
/* 布局样式见 styles/page.css */
</style>
