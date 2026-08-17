<script setup lang="ts">
/**
 * BatchToolbar — batch action buttons with confirm / popconfirm
 *
 * Renders a row of action buttons for the selected rows in the table toolbar.
 * Integrates with BatchActionButton.vue under the hood.
 */
import { computed } from 'vue'
import type { BatchAction } from '@/types/universal-table'

interface Props<T = Record<string, unknown>> {
  actions: BatchAction<T>[]
  selectedCount: number
  loading?: boolean
}

const props = withDefaults(defineProps<Props>(), {
  loading: false,
})

const emit = defineEmits<{
  action: [action: BatchAction]
  'selection-change': [ids: (string | number)[]]
}>()

const hasSelection = computed(() => props.selectedCount > 0)

function handleAction(action: BatchAction) {
  emit('action', action)
}
</script>

<template>
  <div v-if="actions.length > 0" class="ut-batch-toolbar">
    <span class="ut-batch-toolbar__count">
      已选 <strong>{{ selectedCount }}</strong> 条
    </span>

    <div class="ut-batch-toolbar__actions">
      <template v-for="action in actions" :key="action.key">
        <!-- Danger action: popconfirm -->
        <el-popconfirm
          v-if="action.danger && action.confirm !== false"
          :title="action.confirmMessage ?? `确定要对选中的 ${selectedCount} 条记录执行「${action.label}」操作吗？`"
          @confirm="handleAction(action)"
        >
          <template #reference>
            <el-button
              type="danger"
              size="small"
              :disabled="!hasSelection"
              :loading="loading"
            >
              {{ action.label }}
            </el-button>
          </template>
        </el-popconfirm>

        <!-- Regular action: plain button with optional confirm -->
        <el-popconfirm
          v-else-if="action.confirm !== false"
          :title="action.confirmMessage ?? `确定要对选中的 ${selectedCount} 条记录执行「${action.label}」操作吗？`"
          @confirm="handleAction(action)"
        >
          <template #reference>
            <el-button
              size="small"
              :disabled="!hasSelection"
              :loading="loading"
            >
              {{ action.label }}
            </el-button>
          </template>
        </el-popconfirm>

        <!-- No confirm -->
        <el-button
          v-else
          size="small"
          :disabled="!hasSelection"
          :loading="loading"
          @click="handleAction(action)"
        >
          {{ action.label }}
        </el-button>
      </template>
    </div>
  </div>
</template>

<style scoped>
.ut-batch-toolbar {
  display: flex;
  align-items: center;
  gap: var(--space-3, 6px);
}

.ut-batch-toolbar__count {
  font-size: 13px;
  color: var(--ut-text-secondary, var(--n-text-color-3, rgba(0,0,0,0.45)));
  white-space: nowrap;
}

.ut-batch-toolbar__actions {
  display: flex;
  align-items: center;
  gap: var(--space-2, 4px);
  flex-wrap: wrap;
}
</style>
