<script setup lang="ts">
import { computed } from 'vue'
import { NProgress, NTag, NSpace, NDescriptions, NDescriptionsItem } from 'naive-ui'

export interface VsSubStep {
  code?: string
  name?: string
  status?: string
  progress?: number
}

const props = defineProps<{
  extData?: Record<string, unknown> | null
}>()

const subSteps = computed(() => {
  const raw = props.extData?.vs_sub_steps
  if (!Array.isArray(raw)) return [] as VsSubStep[]
  return raw as VsSubStep[]
})

const progress = computed(() => {
  const v = props.extData?.construction_progress
  return typeof v === 'number' ? v : 0
})

const snSamples = computed(() => {
  const raw = props.extData?.sn_samples
  return Array.isArray(raw) ? (raw as string[]) : []
})

const statusType = (status?: string) => {
  switch (status) {
    case 'completed':
      return 'success'
    case 'in_progress':
      return 'warning'
    default:
      return 'default'
  }
}

const statusLabel = (status?: string) => {
  switch (status) {
    case 'completed':
      return '已完成'
    case 'in_progress':
      return '进行中'
    case 'pending':
      return '待开始'
    default:
      return status ?? '—'
  }
}

const show = computed(() => subSteps.value.length > 0 || progress.value > 0)
</script>

<template>
  <div v-if="show" class="glass-card section vs-panel">
    <h3>视频监控施工进度</h3>
    <div v-if="progress > 0" class="vs-overall">
      <span class="vs-label">总体进度</span>
      <NProgress type="line" :percentage="progress" :indicator-placement="'inside'" processing />
    </div>

    <div v-if="subSteps.length" class="vs-steps">
      <div v-for="step in subSteps" :key="step.code ?? step.name" class="vs-step-row">
        <NSpace align="center" justify="space-between" style="width: 100%">
          <NSpace align="center" :size="8">
            <NTag size="small" :bordered="false">{{ step.code }}</NTag>
            <span>{{ step.name }}</span>
          </NSpace>
          <NSpace align="center" :size="8">
            <NTag size="small" :type="statusType(step.status)">{{ statusLabel(step.status) }}</NTag>
            <span v-if="step.progress != null" class="vs-step-pct">{{ step.progress }}%</span>
          </NSpace>
        </NSpace>
        <NProgress
          v-if="step.progress != null && step.progress > 0"
          type="line"
          :percentage="step.progress"
          :height="6"
          :show-indicator="false"
          style="margin-top:6px"
        />
      </div>
    </div>

    <NDescriptions v-if="snSamples.length" label-placement="left" :column="1" bordered class="vs-sn">
      <NDescriptionsItem label="设备 SN 样例">
        <NSpace vertical :size="4">
          <code v-for="sn in snSamples" :key="sn">{{ sn }}</code>
        </NSpace>
      </NDescriptionsItem>
    </NDescriptions>
  </div>
</template>

<style scoped>
.vs-panel h3 {
  margin-bottom: 12px;
}

.vs-overall {
  margin-bottom: 16px;
}

.vs-label {
  display: block;
  font-size: var(--font-size-sm);
  color: var(--text-secondary);
  margin-bottom: 6px;
}

.vs-steps {
  display: flex;
  flex-direction: column;
  gap: 10px;
  margin-bottom: 12px;
}

.vs-step-row {
  padding: 8px 10px;
  border-radius: 6px;
  background: rgba(255, 255, 255, 0.03);
}

.vs-step-pct {
  font-size: var(--font-size-sm);
  color: var(--text-secondary);
  min-width: 36px;
  text-align: right;
}

.vs-sn {
  margin-top: 12px;
}

.vs-sn code {
  font-size: var(--font-size-sm);
}
</style>
