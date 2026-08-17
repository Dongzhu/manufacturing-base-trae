<script setup lang="ts">
/**
 * HoverPreviewCard — cursor-following record info popover
 *
 * Wraps HoverInfoCard + useHoverInfo for use inside UniversalTable.
 * When a table row is hovered for 300ms, the card appears next to the cursor
 * showing full record data fetched via config.fetch.
 */
import { ref, watch } from 'vue'
import HoverInfoCard from '@/components/HoverInfoCard.vue'
import { useHoverInfo } from '@/composables/useHoverInfo'
import type { UniversalColumn, HoverCardConfig } from '@/types/universal-table'

interface Props {
  config: HoverCardConfig<Record<string, unknown>>
  columns: UniversalColumn<Record<string, unknown>>[]
  row: Record<string, unknown> | null
}

const props = defineProps<Props>()
const emit = defineEmits<{ 'fetch-done': [data: Record<string, unknown>] }>()

const previewData = ref<Record<string, unknown>>({})
const isFetching = ref(false)

// ---------------------------------------------------------------------------
// useHoverInfo handles enter/leave timing + cursor-follow positioning
// ---------------------------------------------------------------------------

const { isVisible, cardStyle, handleEnter, handleLeave, handleCardEnter, handleCardLeave } =
  useHoverInfo<{ row: Record<string, unknown> }>({
    enterDelay: props.config.delay ?? 300,
    leaveDelay: 200,
    offset: 16,
    zIndex: 3200,
  })

// ---------------------------------------------------------------------------
// Fetch preview data when row changes
// ---------------------------------------------------------------------------

watch(
  () => props.row,
  async (row) => {
    if (!row) {
      previewData.value = {}
      return
    }
    previewData.value = { ...(row as Record<string, unknown>) }
    if (!props.config.fetch) return
    isFetching.value = true
    try {
      const full = await props.config.fetch(row)
      previewData.value = full
      emit('fetch-done', full)
    } catch {
      // keep local data on failure
    } finally {
      isFetching.value = false
    }
  }
)

function formatCell(value: unknown): string {
  if (value === null || value === undefined) return '—'
  if (typeof value === 'boolean') return value ? '是' : '否'
  if (value instanceof Date) return value.toLocaleDateString('zh-CN')
  return String(value)
}

defineExpose({
  isVisible,
  cardStyle,
  handleEnter,
  handleLeave,
  handleCardEnter,
  handleCardLeave,
})
</script>

<template>
  <HoverInfoCard
    :visible="isVisible"
    :style="cardStyle"
    :width="config.width ?? 420"
    @mouseenter="handleCardEnter"
    @mouseleave="handleCardLeave"
  >
    <template #header>
      <slot name="card-header">
        <span class="hover-info-card__code">
          {{ row ? String(row[columns[0]?.key ?? 'id'] ?? '—') : '—' }}
        </span>
      </slot>
    </template>

    <div class="hover-info-card__body">
      <!-- Loading skeleton -->
      <div v-if="isFetching" class="hover-preview-skeleton">
        <div v-for="n in 4" :key="n" class="skeleton-row">
          <div class="skeleton-label" />
          <div class="skeleton-value" />
        </div>
      </div>

      <!-- Field grid -->
      <dl v-else class="hover-info-card__grid">
        <div
          v-for="col in columns.filter(c => col.key in (previewData as object))"
          :key="col.key"
        >
          <dt>{{ col.title }}</dt>
          <dd>
            <slot :name="`preview-${col.key}`" :value="previewData[col.key]" :row="previewData">
              {{ formatCell(previewData[col.key]) }}
            </slot>
          </dd>
        </div>
      </dl>
    </div>

    <template v-if="$slots['card-footer']" #footer>
      <slot name="card-footer" :row="previewData" />
    </template>
  </HoverInfoCard>
</template>

<style scoped>
.hover-preview-skeleton {
  display: flex;
  flex-direction: column;
  gap: 10px;
}

.skeleton-row {
  display: flex;
  gap: 12px;
  align-items: center;
}

.skeleton-label {
  width: 64px;
  height: 11px;
  border-radius: 6px;
  flex-shrink: 0;
  background: linear-gradient(90deg, rgba(0,0,0,0.06) 25%, rgba(0,0,0,0.1) 50%, rgba(0,0,0,0.06) 75%);
  background-size: 200% 100%;
  animation: shimmer 1.4s ease-in-out infinite;
}

.skeleton-value {
  flex: 1;
  height: 11px;
  max-width: 200px;
  border-radius: 6px;
  background: linear-gradient(90deg, rgba(0,0,0,0.06) 25%, rgba(0,0,0,0.1) 50%, rgba(0,0,0,0.06) 75%);
  background-size: 200% 100%;
  animation: shimmer 1.4s ease-in-out infinite 0.1s;
}

@keyframes shimmer {
  0%   { background-position: 200% 0; }
  100% { background-position: -200% 0; }
}
</style>
