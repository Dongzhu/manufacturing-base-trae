<script setup lang="ts">
/**
 * InspectionReportSealPanel - 质检报告印章配置面板
 * 用于在质检报告中配置印章/签名位置
 */
import { ref, computed, onMounted } from 'vue'
import { NEmpty, NSelect, NSwitch, useMessage } from 'naive-ui'
import { listSeals, SEAL_TYPE_LABELS, type Seal } from '@/api/signature'

defineProps<{
  /** 关联的实体 ID（如质检报告 ID） */
  entityId?: string
  /** 文档类型 */
  documentType?: string
  /** 是否为只读模式 */
  readonly?: boolean
}>()

defineEmits<{
  change: [config: Record<string, unknown>]
}>()

const message = useMessage()
const loading = ref(false)
const seals = ref<Seal[]>([])
const selectedSealId = ref<string | null>(null)
const sealEnabled = ref(false)

async function loadSeals() {
  loading.value = true
  try {
    const res = await listSeals()
    seals.value = Array.isArray(res) ? res : []
  } catch (e) {
    message.error(e instanceof Error ? e.message : '加载印章失败')
  } finally {
    loading.value = false
  }
}

const sealOptions = computed(() =>
  seals.value
    .filter((s) => s.is_active)
    .map((s) => ({
      label: `${s.seal_name} (${SEAL_TYPE_LABELS[s.seal_type] ?? s.seal_type})`,
      value: s.id,
    }))
)

onMounted(loadSeals)
</script>

<template>
  <div class="seal-panel">
    <div class="seal-panel__header">
      <h4>印章配置</h4>
    </div>
    <div class="seal-panel__body">
      <div class="seal-panel__field">
        <label>启用印章</label>
        <NSwitch v-model:value="sealEnabled" :disabled="readonly" />
      </div>
      <div v-if="sealEnabled" class="seal-panel__field">
        <label>选择印章</label>
        <NSelect
          v-model:value="selectedSealId"
          :options="sealOptions"
          placeholder="请选择印章"
          :disabled="readonly"
          filterable
          clearable
        />
      </div>
      <NEmpty v-if="!sealEnabled" description="未启用印章" />
    </div>
  </div>
</template>

<style scoped>
.seal-panel {
  display: flex;
  flex-direction: column;
  gap: var(--space-sm);
}

.seal-panel__header h4 {
  margin: 0;
  font-size: var(--font-size-base);
  font-weight: 600;
}

.seal-panel__body {
  display: flex;
  flex-direction: column;
  gap: var(--space-sm);
  padding: var(--space-sm);
}

.seal-panel__field {
  display: flex;
  flex-direction: column;
  gap: 4px;
}

.seal-panel__field label {
  font-size: var(--font-size-sm);
  color: var(--text-secondary);
  font-weight: 500;
}
</style>
