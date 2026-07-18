<template>
  <div class="bom-lineage-view">
    <n-spin :show="loading">
      <template v-if="lineageData">
        <div class="bom-lineage-section">
          <h4>当前BOM</h4>
          <div class="bom-lineage-card bom-lineage-card--current">
            <div class="bom-lineage-card-header">
              <n-tag :type="scopeTagType(lineageData.root_bom?.bom_scope)" size="small">
                {{ scopeLabel(lineageData.root_bom?.bom_scope) }}
              </n-tag>
              <span class="bom-lineage-card-title">{{ lineageData.root_bom?.bom_no || 'N/A' }}</span>
            </div>
            <div class="bom-lineage-card-body">
              <span>版本: {{ lineageData.root_bom?.version || '-' }}</span>
              <span>状态: {{ lineageData.root_bom?.status || '-' }}</span>
            </div>
          </div>
        </div>

        <div v-if="lineageData.path && lineageData.path.length > 0" class="bom-lineage-section">
          <div class="bom-lineage-arrow">
            <n-icon size="24"><arrow-up /></n-icon>
          </div>
          <h4>{{ lineageData.upward ? '上级BOM' : '下级BOM' }}</h4>
          <div v-for="(node, index) in lineageData.path" :key="index">
            <div class="bom-lineage-card" @click="handleNavigate(node)">
              <div class="bom-lineage-card-header">
                <n-tag :type="scopeTagType(node.level)" size="small">
                  {{ scopeLabel(node.level) }}
                </n-tag>
                <span class="bom-lineage-card-title">{{ node.bom?.bom_no || 'N/A' }}</span>
              </div>
              <div class="bom-lineage-card-body">
                <span>版本: {{ node.bom?.version || '-' }}</span>
                <span>状态: {{ node.bom?.status || '-' }}</span>
              </div>
            </div>
            <div v-if="index < lineageData.path.length - 1" class="bom-lineage-arrow">
              <n-icon size="24"><arrow-up /></n-icon>
            </div>
          </div>
        </div>

        <n-empty v-if="!lineageData.path || lineageData.path.length === 0" description="无上级BOM（已到达根节点）" />
      </template>
      <n-empty v-else-if="!loading" description="请选择BOM查看溯源" />
    </n-spin>
  </div>
</template>

<script setup lang="ts">
import { ref, watch } from 'vue'
import { NSpin, NEmpty, NTag, NIcon } from 'naive-ui'
import { ArrowUp } from '@vicons/ionicons5'
import { bomScopeAPI } from '@/api/bom-scope'

const props = defineProps<{ bomId?: string }>()
const emit = defineEmits<{ navigate: [bomId: string, level: string] }>()

const loading = ref(false)
const lineageData = ref<any>(null)

const scopeLabel = (scope: string) => {
  const map: Record<string, string> = { project: '项目级', batch: '批次级', product: '产品级' }
  return map[scope] || scope
}

const scopeTagType = (scope: string) => {
  const map: Record<string, string> = { project: 'info', batch: 'warning', product: 'success' }
  return (map[scope] || 'default') as any
}

const loadLineage = async () => {
  if (!props.bomId) {
    lineageData.value = null
    return
  }
  loading.value = true
  try {
    const res = await bomScopeAPI.traceLineage(props.bomId)
    lineageData.value = res
  } catch {
    lineageData.value = null
  } finally {
    loading.value = false
  }
}

const handleNavigate = (node: any) => {
  if (node.bom?.id) {
    emit('navigate', node.bom.id, node.level)
  }
}

watch(() => props.bomId, loadLineage)
loadLineage()
</script>