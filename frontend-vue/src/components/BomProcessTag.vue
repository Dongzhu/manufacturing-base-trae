<script setup lang="ts">
import { computed } from 'vue'
import { NTag } from 'naive-ui'

const props = defineProps<{
  processStage?: string | null
  subProcess?: string | null
  size?: 'small' | 'tiny'
}>()

const PROCESS_CONFIG: Record<string, { label: string; color: string }> = {
  procurement: { label: '采购', color: '#1b6b4a' },
  quality_incoming: { label: '来料检验', color: '#2a5a9e' },
  production: { label: '生产', color: '#c4521a' },
  installation: { label: '安装', color: '#b8860b' },
  acceptance: { label: '验收', color: '#7c3aed' },
  outbound: { label: '出库', color: '#6b675e' },
  shipping: { label: '发货', color: '#6b675e' },
}

const SUB_PROCESS_CONFIG: Record<string, { label: string }> = {
  'VS-2': { label: '基础施工'},
  'VS-3': { label: '管线敷设'},
  'VS-4': { label: '设备安装'},
  'VS-5': { label: '系统调试'},
  'VS-6': { label: '试运行'},
  'VS-7': { label: '正式验收'},
}

const mainLabel = computed(() => {
  if (!props.processStage) return ''
  return PROCESS_CONFIG[props.processStage]?.label ?? props.processStage
})

const mainColor = computed(() => {
  if (!props.processStage) return undefined
  return PROCESS_CONFIG[props.processStage]?.color ?? undefined
})

const subLabel = computed(() => {
  if (!props.subProcess) return ''
  return SUB_PROCESS_CONFIG[props.subProcess]?.label ?? props.subProcess
})

const displayLabel = computed(() => {
  if (subLabel.value && mainLabel.value) return `${mainLabel.value} / ${subLabel.value}`
  return mainLabel.value
})
</script>

<template>
  <NTag v-if="displayLabel" :size="size ?? 'small'"
    :bordered="false"
    :color="{ color: mainColor + '18', textColor: mainColor, borderColor: mainColor }"
    round style="font-weight:600"
  >
    {{ displayLabel }}
  </NTag>
</template>
