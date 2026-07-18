<script setup lang="ts">
import { ref, watch } from 'vue'
import { useRouter } from 'vue-router'
import { NPopover, NTag, NSpin, NButton } from 'naive-ui'
import { getTraceLinks, type LinkGraph } from '@/api/traceability'
import { STAGE_MAP, type ProcessStageKey } from '@/config/processFlow'
import { formatStatus, formatEntityType } from '@/config/displayLabels'
import { navigateLinkageHint } from '@/config/traceEvents'

const props = defineProps<{
  correlationId?: string
}>()

const router = useRouter()
const loading = ref(false)
const graph = ref<LinkGraph | null>(null)
const show = ref(false)

const stageLabel = (key: string) => STAGE_MAP[key as ProcessStageKey]?.label ?? key

async function load() {
  if (!props.correlationId) {
    graph.value = null
    return
  }
  loading.value = true
  try {
    const res = await getTraceLinks(props.correlationId)
    graph.value = res
  } catch {
    graph.value = null
  } finally {
    loading.value = false
  }
}

function openTrace() {
  if (!props.correlationId) return
  show.value = false
  void router.push({ name: 'trace-graph', query: { id: props.correlationId } })
}

watch(() => props.correlationId, load, { immediate: true })
watch(show, (v) => { if (v && props.correlationId) void load() })
</script>

<template>
  <NPopover v-if="correlationId" v-model:show="show" trigger="click" placement="bottom" :width="320">
    <template #trigger>
      <NTag class="linkage-chip" :bordered="false" type="info" size="small" @click.stop>
        {{ graph?.current_stage ? stageLabel(graph.current_stage) : '链路' }}
        <span v-if="graph?.links?.length"> · {{ graph.links.length }}单</span>
      </NTag>
    </template>
    <NSpin :show="loading" size="small">
      <div class="popover-body">
        <div v-if="graph?.project" class="pop-row">
          <span class="pop-label">项目</span>
          <span>{{ graph.project.code }}</span>
        </div>
        <div v-if="graph?.batch" class="pop-row">
          <span class="pop-label">批次</span>
          <span>{{ graph.batch.code }}</span>
        </div>
        <div v-if="graph?.context?.delivery" class="pop-row">
          <span class="pop-label">交付</span>
          <NTag size="tiny">{{ formatStatus(graph.context.delivery.status) }}</NTag>
        </div>
        <div v-if="graph?.links?.length" class="pop-links">
          <div
            v-for="link in graph.links.slice(0, 8)"
            :key="`${link.entity_type}-${link.entity_id}`"
            class="pop-link"
            @click="navigateLinkageHint(router, link.route_hint, link.entity_id, link.entity_type, link.source_type); show = false"
          >
            <span>{{ stageLabel(link.stage) }}</span>
            <span>{{ formatEntityType(link.entity_type) }} · {{ link.doc_no }}</span>
          </div>
          <p v-if="graph.links.length > 8" class="pop-more">还有 {{ graph.links.length - 8 }} 条…</p>
        </div>
        <NButton quaternary type="primary" size="tiny" block @click="openTrace">打开追溯图谱</NButton>
      </div>
    </NSpin>
  </NPopover>
  <span v-else class="linkage-chip-empty">—</span>
</template>

<style scoped>
.linkage-chip {
  cursor: pointer;
}

.linkage-chip-empty {
  color: var(--text-secondary);
}

.popover-body {
  display: flex;
  flex-direction: column;
  gap: 8px;
  max-height: 280px;
  overflow-y: auto;
}

.pop-row {
  display: flex;
  gap: 8px;
  font-size: var(--font-size-sm);
}

.pop-label {
  color: var(--text-secondary);
  min-width: 36px;
}

.pop-links {
  display: flex;
  flex-direction: column;
  gap: 4px;
}

.pop-link {
  display: flex;
  flex-direction: column;
  gap: 2px;
  padding: 6px 8px;
  border-radius: var(--radius-sm);
  cursor: pointer;
  font-size: var(--font-size-sm);
}

.pop-link:hover {
  background: rgba(255, 255, 255, 0.06);
}

.pop-more {
  font-size: var(--font-size-sm);
  color: var(--text-secondary);
  margin: 4px 0 0;
}
</style>
