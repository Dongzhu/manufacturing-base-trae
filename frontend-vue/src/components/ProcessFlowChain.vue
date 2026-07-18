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
    compact?: boolean
    showPhaseLabels?: boolean
  }>(),
  {
    flowLineId: 'standard',
    compact: false,
    showPhaseLabels: true,
  },
)

const router = useRouter()

const visibleStages = computed(() => {
  const line = FLOW_LINE_MAP[props.flowLineId]
  return STAGES_CHRONOLOGICAL.filter((s) => line.stages.includes(s.key))
})

const displayStages = computed(() =>
  [...visibleStages.value].reverse().map((stage) => ({
    ...stage,
    status: props.currentStage
      ? getStageStatus(stage.key, props.currentStage, props.flowLineId)
      : ('pending' as const),
  })),
)

function go(route: string) {
  router.push({ name: route })
}
</script>

<template>
  <div class="flow-chain" :class="{ compact }">
    <div v-if="showPhaseLabels && !compact" class="phase-legend">
      <span class="legend-item supply">供方制造</span>
      <span class="legend-item delivery">现场交付</span>
      <span class="legend-item close">闭环收尾</span>
    </div>

    <div class="chain-track">
      <template v-for="(stage, index) in displayStages" :key="stage.key">
        <div
          class="chain-node"
          :class="[stage.status, stage.phase, { compact }]"
          :style="{ '--stage-color': stage.color }"
          @click="go(stage.route)"
        >
          <div class="node-icon">{{ stage.icon }}</div>
          <div class="node-body">
            <div class="node-label">{{ stage.label }}</div>
            <div v-if="!compact" class="node-hint">{{ stage.hint }}</div>
            <span v-if="stage.status === 'active'" class="node-badge">进行中</span>
            <span v-else-if="stage.status === 'completed'" class="node-badge done">已完成</span>
            <span v-else-if="stage.status === 'skipped'" class="node-badge skip">跳过</span>
          </div>
        </div>

        <div v-if="index < displayStages.length - 1" class="chain-arrow" aria-hidden="true">
          <svg viewBox="0 0 24 32" class="arrow-svg" aria-hidden="true">
            <path d="M12 30 L12 10 M6 16 L12 10 L18 16" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" />
          </svg>
        </div>
      </template>
    </div>

    <p v-if="!compact" class="chain-footnote">
      自下而上为时间顺序：底部为最先工序（原料采购），向上逐次推进至资产管理
    </p>
  </div>
</template>

<style scoped>
.flow-chain {
  width: 100%;
}

.phase-legend {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
  margin-bottom: 16px;
}

.legend-item {
  font-size: var(--font-size-sm);
  padding: 4px 10px;
  border-radius: 999px;
  border: 1px solid var(--glass-border);
}

.legend-item.supply { color: #165DFF; border-color: #165DFF44; }
.legend-item.delivery { color: #722ED1; border-color: #722ED144; }
.legend-item.close { color: #D91AD9; border-color: #D91AD944; }

.chain-track {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 0;
}

.chain-node {
  display: flex;
  align-items: flex-start;
  gap: 14px;
  width: 100%;
  max-width: 520px;
  padding: 14px 16px;
  border-radius: var(--radius-md);
  border: 1px solid var(--glass-border);
  background: rgba(255, 255, 255, 0.03);
  cursor: pointer;
  transition: transform 0.15s, border-color 0.15s, box-shadow 0.15s;
}

.chain-node:hover {
  transform: translateX(4px);
  border-color: var(--stage-color);
  box-shadow: 0 0 0 1px color-mix(in srgb, var(--stage-color) 30%, transparent);
}

.chain-node.active {
  border-color: var(--stage-color);
  background: color-mix(in srgb, var(--stage-color) 12%, transparent);
}

.chain-node.completed {
  opacity: 0.85;
}

.chain-node.skipped {
  opacity: 0.45;
  text-decoration: line-through;
}

.chain-node.compact {
  padding: 10px 12px;
  max-width: 100%;
}

.node-icon {
  font-size: 24px;
  flex-shrink: 0;
  width: 36px;
  text-align: center;
}

.node-body {
  flex: 1;
  min-width: 0;
}

.node-label {
  font-weight: 600;
  font-size: var(--font-size-base);
  margin-bottom: 2px;
}

.node-hint {
  font-size: var(--font-size-sm);
  color: var(--text-secondary);
  line-height: 1.4;
}

.node-badge {
  display: inline-block;
  margin-top: 6px;
  font-size: var(--font-size-sm);
  padding: 3px 10px;
  border-radius: 4px;
  background: var(--stage-color);
  color: #fff;
}

.node-badge.done {
  background: #00B42A;
}

.node-badge.skip {
  background: #86909C;
}

.chain-arrow {
  color: rgba(148, 163, 184, 0.6);
  padding: 2px 0;
}

.arrow-svg {
  width: 24px;
  height: 28px;
}

.chain-footnote {
  margin: 16px 0 0;
  text-align: center;
  font-size: var(--font-size-sm);
  color: var(--text-secondary);
}
</style>
