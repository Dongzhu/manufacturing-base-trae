<script setup lang="ts">
import { computed } from 'vue'
import { useRouter } from 'vue-router'
import {
  type FlowLineId,
  type ProcessStageKey,
  STAGES_CHRONOLOGICAL,
  FLOW_LINE_MAP,
  getStageStatus,
} from '@/config/processFlow'

const props = withDefaults(
  defineProps<{
    flowLineId?: FlowLineId
    currentStage?: ProcessStageKey
    showCurrentBadge?: boolean
    /** nav：全工序快捷入口；track：按主线过滤（跟踪用） */
    variant?: 'nav' | 'track'
  }>(),
  {
    flowLineId: 'standard',
    showCurrentBadge: true,
    variant: 'track',
  },
)

const router = useRouter()

const stages = computed(() => {
  const line = FLOW_LINE_MAP[props.flowLineId]
  const source =
    props.variant === 'nav'
      ? STAGES_CHRONOLOGICAL
      : STAGES_CHRONOLOGICAL.filter((s) => line.stages.includes(s.key))
  return source.map((stage) => ({
    ...stage,
    status: props.currentStage
      ? getStageStatus(stage.key, props.currentStage, props.flowLineId)
      : ('pending' as const),
  }))
})

function go(route: string) {
  router.push({ name: route })
}
</script>

<template>
  <div
    class="flow-strip"
    :class="{ 'flow-strip--nav': variant === 'nav' }"
    role="navigation"
    aria-label="全链路工序快捷入口"
  >
    <template v-for="(stage, index) in stages" :key="stage.key">
      <button
        type="button"
        class="strip-node"
        :class="stage.status"
        :style="{ '--stage-color': stage.color }"
        :aria-current="stage.status === 'active' ? 'step' : undefined"
        @click="go(stage.route)"
      >
        <span class="strip-icon">{{ stage.icon }}</span>
        <span class="strip-label">{{ stage.shortLabel }}</span>
        <span v-if="showCurrentBadge && stage.status === 'active'" class="strip-here">当前</span>
        <span v-else-if="variant === 'nav' && stage.status === 'skipped'" class="strip-skip" title="当前主线不含此工序">略</span>
      </button>
      <span v-if="index < stages.length - 1" class="strip-arrow" aria-hidden="true">→</span>
    </template>
  </div>
</template>

<style scoped>
.flow-strip {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 4px;
  padding: 4px 0;
}

.strip-node {
  display: flex;
  align-items: center;
  gap: 6px;
  padding: 8px 12px;
  border-radius: var(--radius-md);
  border: 1px solid var(--glass-border);
  background: rgba(255, 255, 255, 0.04);
  color: inherit;
  font-size: var(--font-size-sm);
  cursor: pointer;
  transition: border-color 0.15s, transform 0.15s;
  touch-action: manipulation;
}

.strip-node:hover {
  border-color: var(--stage-color);
  transform: translateY(-1px);
}

.strip-node.active {
  border-color: var(--stage-color);
  background: color-mix(in srgb, var(--stage-color) 15%, transparent);
  font-weight: 600;
}

.strip-node.completed {
  border-color: #00B42A44;
}

.strip-node.skipped {
  opacity: 0.55;
  border-style: dashed;
}

.flow-strip--nav .strip-node.skipped {
  opacity: 0.85;
}

.flow-strip--nav {
  flex-wrap: nowrap;
  overflow-x: auto;
  -webkit-overflow-scrolling: touch;
  overscroll-behavior-x: contain;
  padding-bottom: 6px;
  scrollbar-width: thin;
  scrollbar-color: rgba(148, 163, 184, 0.5) transparent;
}

.flow-strip--nav::-webkit-scrollbar {
  height: 6px;
}

.flow-strip--nav::-webkit-scrollbar-track {
  background: transparent;
}

.flow-strip--nav::-webkit-scrollbar-thumb {
  background: rgba(148, 163, 184, 0.45);
  border-radius: 3px;
}

.flow-strip--nav::-webkit-scrollbar-thumb:hover {
  background: rgba(148, 163, 184, 0.7);
}

.flow-strip--nav .strip-node {
  flex-shrink: 0;
}

.strip-skip {
  font-size: 10px;
  padding: 1px 5px;
  border-radius: 999px;
  background: rgba(148, 163, 184, 0.25);
  color: var(--text-secondary);
  margin-left: 2px;
}

.strip-icon {
  font-size: 18px;
}

.strip-label {
  white-space: nowrap;
}

.strip-here {
  font-size: 11px;
  padding: 1px 6px;
  border-radius: 999px;
  background: var(--stage-color);
  color: #fff;
  font-weight: 600;
  margin-left: 2px;
}

.strip-arrow {
  color: rgba(148, 163, 184, 0.5);
  font-size: var(--font-size-sm);
  padding: 0 2px;
  user-select: none;
}
</style>
