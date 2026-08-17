<script setup lang="ts">
/**
 * SearchFilterBar — keyword search inside UniversalTable toolbar
 *
 * v-model: the keyword string; emit search/reset for the parent to reload.
 */
import { computed } from 'vue'
import { Search } from '@element-plus/icons-vue'

const props = defineProps<{
  modelValue?: string
  placeholder?: string
}>()

const emit = defineEmits<{
  'update:modelValue': [value: string]
  search: []
  reset: []
}>()

const localValue = computed({
  get: () => props.modelValue ?? '',
  set: v => emit('update:modelValue', v),
})

function onSearch() { emit('search') }
function onReset() {
  emit('update:modelValue', '')
  emit('reset')
}
function onKeydown(e: KeyboardEvent) {
  if (e.key === 'Enter') onSearch()
}
</script>

<template>
  <div class="ut-search-bar">
    <el-input
      v-model="localValue"
      :placeholder="placeholder ?? '搜索...'"
      clearable
      :prefix-icon="Search"
      size="small"
      style="width: 240px"
      @keydown="onKeydown"
      @clear="onReset"
    />
    <el-button size="small" @click="onSearch">搜索</el-button>
    <el-button size="small" @click="onReset">重置</el-button>
  </div>
</template>

<style scoped>
.ut-search-bar {
  display: flex;
  align-items: center;
  gap: var(--space-2, 4px);
}
</style>
