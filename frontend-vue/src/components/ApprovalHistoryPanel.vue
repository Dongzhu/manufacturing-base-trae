<script setup lang="ts">
import { ref, watch } from 'vue'
import { NSpin, NTimeline, NTimelineItem, NEmpty } from 'naive-ui'
import { listApprovalRecords, type ApprovalRecord } from '@/api/approval'

const props = defineProps<{
  entityType: string
  entityId: string
}>()

const loading = ref(false)
const records = ref<ApprovalRecord[]>([])

async function load() {
  if (!props.entityId) return
  loading.value = true
  try {
    const res = await listApprovalRecords(props.entityType, props.entityId)
    records.value = res ?? []
  } catch {
    records.value = []
  } finally {
    loading.value = false
  }
}

watch(() => [props.entityType, props.entityId], load, { immediate: true })
</script>

<template>
  <div v-if="records.length || loading" class="glass-card section">
    <h3>审批历史</h3>
    <NSpin :show="loading">
      <NTimeline v-if="records.length">
        <NTimelineItem
          v-for="rec in records"
          :key="rec.id"
          :title="`${rec.action} · ${rec.from_status} → ${rec.to_status}`"
          :time="rec.created_at?.slice(0, 19) ?? ''"
        >
          {{ rec.actor?.display_name ?? rec.actor?.username ?? rec.actor_id }}
        </NTimelineItem>
      </NTimeline>
      <NEmpty v-else-if="!loading" description="暂无审批记录" />
    </NSpin>
  </div>
</template>
