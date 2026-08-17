<script setup lang="ts">
/**
 * PaginationBar — unified pagination control
 *
 * Adapts between Element Plus (el-pagination) and Naive UI (n-pagination).
 */
import { computed } from 'vue'

const props = defineProps<{
  page: number
  pageSize: number
  total: number
  sizes?: number[]
}>()

const emit = defineEmits<{
  'page-change': [page: number]
  'page-size-change': [size: number]
}>()

const PAGE_SIZES = [10, 20, 50, 100]

const sizeOptions = computed(() => props.sizes ?? PAGE_SIZES)

function onPageChange(p: number) {
  emit('page-change', p)
}

function onPageSizeChange(s: number) {
  emit('page-size-change', s)
}
</script>

<template>
  <div class="ut-pagination">
    <el-pagination
      :current-page="page"
      :page-size="pageSize"
      :page-sizes="sizeOptions"
      :total="total"
      layout="total, sizes, prev, pager, next, jumper"
      background
      @current-change="onPageChange"
      @size-change="onPageSizeChange"
    />
  </div>
</template>

<style scoped>
.ut-pagination {
  display: flex;
  justify-content: flex-end;
  padding: var(--space-2, 4px) 0;
}
</style>
