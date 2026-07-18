<template>
  <div class="bom-breadcrumb">
    <n-breadcrumb>
      <n-breadcrumb-item v-for="(item, index) in breadcrumbItems" :key="index" @click="handleClick(item)">
        <n-icon v-if="index > 0" size="14" style="margin-right: 4px">
          <chevron-forward />
        </n-icon>
        <span :style="{ fontWeight: item.current ? 600 : 400, color: item.current ? 'var(--bom-primary)' : 'var(--bom-text-secondary)' }">
          {{ item.label }}
        </span>
      </n-breadcrumb-item>
    </n-breadcrumb>
  </div>
</template>

<script setup lang="ts">
import { ref, watch, onMounted } from 'vue'
import { NBreadcrumb, NBreadcrumbItem, NIcon } from 'naive-ui'
import { ChevronForward } from '@vicons/ionicons5'
import { bomScopeAPI } from '@/api/bom-scope'

interface BreadcrumbItem {
  label: string
  bomId: string
  level: string
  current: boolean
}

const props = defineProps<{ bomId?: string }>()
const emit = defineEmits<{ navigate: [bomId: string, level: string] }>()

const breadcrumbItems = ref<BreadcrumbItem[]>([])

const scopeLabels: Record<string, string> = {
  project: '项目级BOM',
  batch: '批次级BOM',
  product: '产品级BOM',
}

const loadLineage = async () => {
  if (!props.bomId) {
    breadcrumbItems.value = []
    return
  }
  try {
    const res = await bomScopeAPI.traceLineage(props.bomId) as any
    const items: BreadcrumbItem[] = []

    // 从根到当前BOM构建面包屑
    if (res.path && res.path.length > 0) {
      const reversed = [...res.path].reverse()
      for (const node of reversed) {
        const label = scopeLabels[node.level] || node.bom?.bom_no || node.level
        items.push({
          label: `${label} (${node.bom?.bom_no || node.bom?.id || ''})`,
          bomId: node.bom?.id || '',
          level: node.level,
          current: false,
        })
      }
    }

    // 添加当前BOM
    items.push({
      label: `${scopeLabels[res.root_bom?.bom_scope] || '当前BOM'} (${res.root_bom?.bom_no || ''})`,
      bomId: res.root_bom?.id || props.bomId,
      level: res.root_bom?.bom_scope || 'product',
      current: true,
    })

    breadcrumbItems.value = items
  } catch {
    breadcrumbItems.value = []
  }
}

const handleClick = (item: BreadcrumbItem) => {
  if (item.bomId && item.bomId !== props.bomId) {
    emit('navigate', item.bomId, item.level)
  }
}

watch(() => props.bomId, loadLineage)
onMounted(loadLineage)
</script>