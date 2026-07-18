<script setup lang="ts">
import { computed } from 'vue'
import { useRouter } from 'vue-router'
import { NTimeline, NTimelineItem, NTag, NButton, NSpace } from 'naive-ui'
import {
  type TraceTimelineEntry,
  type TraceTimelineSortMode,
  formatTraceEventLabel,
  formatTraceEventDescription,
  resolveTraceEventLinks,
  navigateTraceLink,
  extractDocNo,
  sortTraceTimelineItems,
  getTraceEventStageLabel,
} from '@/config/traceEvents'
import { formatEntityType } from '@/config/displayLabels'

const props = withDefaults(defineProps<{
  items: TraceTimelineEntry[]
  emptyText?: string
  /** 高亮 aggregate_id 与当前详情页匹配的节点 */
  highlightEntityId?: string
  /** 展示顺序：时间 / 工序 升序或倒序 */
  sortMode?: TraceTimelineSortMode
}>(), {
  emptyText: '暂无追溯记录',
  sortMode: 'time_asc',
})

const router = useRouter()

const showStageTag = computed(() => props.sortMode.startsWith('stage_'))

const sortedItems = computed(() => sortTraceTimelineItems(props.items, props.sortMode))

const enriched = computed(() =>
  sortedItems.value.map((item) => {
    const eventType = item.eventType ?? item.label ?? ''
    const isCorrelation = item.aggregateType === 'correlation' || item.eventType === 'correlation' || item.label === 'TraceID' || item.label === '链路起点'
    const title = isCorrelation
      ? '链路起点'
      : formatTraceEventLabel(eventType)
    const description = isCorrelation
      ? '同一业务链路下的所有节点从此标识关联，可在下方查看关联单据'
      : formatTraceEventDescription(eventType, item.eventData)
    const docNo = extractDocNo(item.eventData, item.aggregateType)
    const links = isCorrelation
      ? (item.correlationId
        ? [{
            label: '打开全链路追溯图谱',
            routeName: 'trace-graph',
            query: { id: item.correlationId },
            kind: 'detail' as const,
          }]
        : [])
      : resolveTraceEventLinks(item)
    const time = (item.occurredAt ?? item.timestamp)?.slice(0, 19)
    const typeLabel = formatEntityType(item.aggregateType ?? '')
    const stageLabel = showStageTag.value ? getTraceEventStageLabel(item) : undefined
    const isHighlight = Boolean(
      props.highlightEntityId
      && item.aggregateId
      && item.aggregateId === props.highlightEntityId,
    )
    return { item, title, description, docNo, links, time, typeLabel, stageLabel, isCorrelation, isHighlight }
  }),
)

function openLink(link: ReturnType<typeof resolveTraceEventLinks>[0]) {
  navigateTraceLink(router, link)
}
</script>

<template>
  <NTimeline v-if="enriched.length">
    <NTimelineItem
      v-for="{ item, title, description, docNo, links, time, typeLabel, stageLabel, isCorrelation, isHighlight } in enriched"
      :key="item.id"
      :title="title"
      :time="time"
      :type="isHighlight ? 'success' : isCorrelation ? 'default' : undefined"
    >
      <template v-if="!isCorrelation && (typeLabel || stageLabel || isHighlight)" #header>
        <NSpace :size="6">
          <NTag v-if="stageLabel" type="warning" :bordered="false" size="small">{{ stageLabel }}</NTag>
          <NTag v-if="typeLabel" :bordered="false" size="small">{{ typeLabel }}</NTag>
          <NTag v-if="isHighlight" type="success" size="small" :bordered="false">当前单据</NTag>
        </NSpace>
      </template>
      <div class="trace-item-body" :class="{ 'trace-item-body--highlight': isHighlight }">
        <p v-if="description" class="trace-desc">{{ description }}</p>
        <p v-if="docNo && !links.some((l) => l.label.includes(docNo))" class="trace-doc-no">
          单号：{{ docNo }}
        </p>
        <NSpace v-if="links.length" wrap :size="8" class="trace-links">
          <NButton
            v-for="(link, idx) in links"
            :key="`${item.id}-link-${idx}`"
            text
            type="primary"
            tag="a"
            @click.prevent="openLink(link)"
          >
            {{ link.label }} →
          </NButton>
        </NSpace>
      </div>
    </NTimelineItem>
  </NTimeline>
  <p v-else class="trace-empty">{{ emptyText }}</p>
</template>

<style scoped>
.trace-item-body {
  display: flex;
  flex-direction: column;
  gap: 6px;
  margin-top: 4px;
}

.trace-item-body--highlight {
  padding-left: 8px;
  border-left: 2px solid var(--success-color, #18a058);
}

.trace-desc {
  margin: 0;
  font-size: var(--font-size-sm);
  color: var(--text-secondary);
  line-height: 1.5;
}

.trace-doc-no {
  margin: 0;
  font-size: var(--font-size-sm);
  color: var(--text-secondary);
}

.trace-links {
  margin-top: 2px;
}

.trace-empty {
  margin: 0;
  color: var(--text-secondary);
  font-size: var(--font-size-sm);
}
</style>
