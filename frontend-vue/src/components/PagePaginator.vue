<script setup lang="ts">
import { computed, ref } from 'vue'
import { NButton, NSelect, NInput } from 'naive-ui'

export interface Props {
  page: number
  pageSize: number
  itemCount: number
  pageSizeOptions?: number[]
  showPageSizeSelector?: boolean
  showJumpTo?: boolean
  showTotal?: boolean
  selectedCount?: number
  disabled?: boolean
  size?: 'tiny' | 'small' | 'medium' | 'large'
}

const props = withDefaults(defineProps<Props>(), {
  pageSizeOptions: () => [10, 20, 50, 100, 200],
  showPageSizeSelector: true,
  showJumpTo: true,
  showTotal: true,
  selectedCount: 0,
  disabled: false,
  size: 'small'
})

const emit = defineEmits<{
  'update:page': [page: number]
  'update:pageSize': [pageSize: number]
}>()

const jumpPage = ref('')

const isShowAll = computed(() => props.pageSize === 0)

const effectivePageSize = computed(() => {
  if (isShowAll.value) return props.itemCount || 1
  return props.pageSize
})

const pageCount = computed(() => {
  if (props.itemCount === 0) return 0
  return Math.ceil(props.itemCount / effectivePageSize.value)
})

const showFirst = computed(() => props.page > 1)
const showPrev = computed(() => props.page > 1)
const showNext = computed(() => props.page < pageCount.value)
const showLast = computed(() => props.page < pageCount.value)

const pageSizeOptionsWithAll = computed(() => {
  const seen = new Set<number>()
  const options = props.pageSizeOptions
    .filter(size => Number.isFinite(size) && size > 0)
    .filter(size => {
      if (seen.has(size)) return false
      seen.add(size)
      return true
    })
    .map(size => ({ label: `${size} 条`, value: size }))
  return [...options, { label: '全部', value: 0 }]
})

const totalText = computed(() => {
  let text = `共 ${props.itemCount} 条记录`
  if (props.selectedCount > 0) {
    text += `，已选 ${props.selectedCount} 条`
  }
  return text
})

function handlePageChange(page: number) {
  if (props.disabled || pageCount.value < 1) return
  const targetPage = Math.min(Math.max(page, 1), pageCount.value)
  if (targetPage === props.page) return
  emit('update:page', targetPage)
}

function handlePageSizeChange(size: number) {
  if (props.disabled) return
  if (size === props.pageSize) return
  emit('update:pageSize', size)
  emit('update:page', 1)
}

function handleJumpTo() {
  if (props.disabled || pageCount.value < 1) return
  const targetPage = Math.floor(Number(jumpPage.value))
  if (!Number.isFinite(targetPage)) return
  handlePageChange(targetPage)
  jumpPage.value = ''
}

function getPageNumbers(): (number | string)[] {
  const total = pageCount.value
  const current = props.page
  const numbers: (number | string)[] = []
  if (total <= 7) {
    for (let i = 1; i <= total; i++) {
      numbers.push(i)
    }
  } else {
    if (current <= 3) {
      numbers.push(1, 2, 3, 4, '...', total)
    } else if (current >= total - 2) {
      numbers.push(1, '...', total - 3, total - 2, total - 1, total)
    } else {
      numbers.push(1, '...', current - 1, current, current + 1, '...', total)
    }
  }

  return numbers
}
</script>

<template>
  <nav class="page-paginator" aria-label="分页导航">
    <div v-if="showTotal" class="paginator-section total-info">
      <span>{{ totalText }}</span>
    </div>

    <div v-if="pageCount > 1" class="pagination-controls" aria-label="页码切换">
      <NButton
        :size="size" ghost :disabled="disabled || !showFirst"
        @click="handlePageChange(1)"
        class="nav-btn"
        aria-label="第一页"
      >
        &#171;
      </NButton>
      <NButton
        :size="size" ghost :disabled="disabled || !showPrev"
        @click="handlePageChange(page - 1)"
        class="nav-btn"
        aria-label="上一页"
      >
        &#8249;
      </NButton>
      
      <div class="page-numbers">
        <template v-for="num in getPageNumbers()" :key="num">
          <span v-if="num === '...'" class="ellipsis">&#8230;</span>
          <NButton v-else :size="size"
            :type="num === page ? 'primary' : 'default'"
            :secondary="num !== page"
            :disabled="disabled"
            @click="handlePageChange(num as number)"
            class="page-btn"
            :aria-current="num === page ? 'page' :undefined"
          >
            {{ num }}
          </NButton>
        </template>
      </div>
      
      <NButton
        :size="size" ghost :disabled="disabled || !showNext"
        @click="handlePageChange(page + 1)"
        class="nav-btn"
        aria-label="下一页"
      >
        &#8250;
      </NButton>
      <NButton
        :size="size" ghost :disabled="disabled || !showLast"
        @click="handlePageChange(pageCount)"
        class="nav-btn"
        aria-label="最后一页"
      >
        &#187;
      </NButton>
    </div>

    <div class="paginator-section paginator-actions">
      <div v-if="showPageSizeSelector" class="page-size-selector">
        <span class="muted-label">每页</span>
        <NSelect
          :value="pageSize"
          :options="pageSizeOptionsWithAll"
          :size="size"
          :disabled="disabled"
          class="page-size-select" @update:value="handlePageSizeChange"
        />
      </div>

      <div v-if="showJumpTo && pageCount > 1" class="jump-to">
        <span class="muted-label">跳至</span>
        <NInput v-model:value="jumpPage"
          :size="size"
          :disabled="disabled"
          class="jump-input" native-type="number" :min="1"
          :max="pageCount"
          :placeholder="String(page)"
          @keyup.enter="handleJumpTo"
        />
        <span class="muted-label">页</span>
        <NButton
          :size="size"
          :disabled="disabled || !jumpPage"
          secondary
          @click="handleJumpTo"
        >
          确定
        </NButton>
      </div>
    </div>
  </nav>
</template>

<style scoped>
.page-paginator {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  width: 100%;
  min-height: 56px;
  padding: 12px 16px;
  flex-wrap: wrap;
  box-sizing: border-box;
  overflow: visible;
}

.paginator-section {
  display: flex;
  align-items: center;
  min-width: 0;
}

.total-info {
  color: #64748b;
  font-size: 13px;
  flex: 1 1 160px;
  white-space: nowrap;
}

.page-size-selector {
  display: flex;
  align-items: center;
  gap: 8px;
  color: #64748b;
  font-size: 13px;
  white-space: nowrap;
}

.page-size-select {
  width: 106px;
}

.paginator-actions {
  justify-content: flex-end;
  gap: 14px;
  flex: 1 1 260px;
  flex-wrap: wrap;
}

.pagination-controls {
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 6px;
  flex: 0 1 auto;
  min-width: min-content;
}

.nav-btn,
.page-btn {
  min-width: 30px;
  border-radius: 8px;
}

.page-numbers {
  display: flex;
  align-items: center;
  gap: 6px;
}

.ellipsis {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  min-width: 24px;
  height: 28px;
  color: #94a3b8;
  user-select: none;
}

.jump-to {
  display: flex;
  align-items: center;
  gap: 8px;
  color: #64748b;
  font-size: 13px;
  white-space: nowrap;
}

.jump-input {
  width: 64px;
}

.muted-label {
  color: #64748b;
}

@media (max-width: 767px) {
  .page-paginator {
    justify-content: center;
    gap: 12px;
    padding: 14px 10px;
  }

  .total-info,
  .paginator-actions {
    flex: 1 1 100%;
    justify-content: center;
  }

  .pagination-controls {
    order: -1;
    width: 100%;
    overflow-x: auto;
    padding-bottom: 2px;
  }

  .page-numbers {
    flex-shrink: 0;
  }

  .jump-to {
    order: 1;
  }
}
</style>