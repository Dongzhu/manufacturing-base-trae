<script setup lang="ts">
/**
 * SearchFilterBar - 列表页搜索筛选栏组件
 * 支持关键字搜索、状态下拉筛选、日期范围筛选、高级搜索、快捷筛选等
 * 响应式设计，移动端自动折叠
 */
import { ref, watch, computed, onMounted } from 'vue'
import {
  NInput,
  NInputNumber,
  NSelect,
  NButton,
  NSpace,
  NDatePicker,
  NCascader,
  NCheckboxGroup,
  NCheckbox,
  NCollapse,
  NCollapseItem,
  NIcon,
  type SelectOption,
  type CascaderOption,
} from 'naive-ui'
import { useBreakpoints } from '@/composables/useBreakpoints'
import type { SearchFilterBarProps, FilterFieldConfig } from '@/components/types/componentTypes'
import { COMPONENT_DESIGN_STANDARDS } from '@/components/types/componentTypes'

const props = withDefaults(defineProps<SearchFilterBarProps>(), {
  searchText: '搜索',
  resetText: '重置',
  showButtons: true,
  showAdvanced: false,
  autoSearch: false,
  searchDelay: COMPONENT_DESIGN_STANDARDS.SEARCH_DELAY,
  collapsible: false,
  defaultExpanded: true,
})

const emit = defineEmits<{
  /** 搜索事件 */
  search: [values: Record<string, unknown>]
  /** 重置事件 */
  reset: []
  /** 高级搜索事件 */
  advancedSearch: [values: Record<string, unknown>]
}>()

const { isMobile } = useBreakpoints()

const searchValues = ref<Record<string, string | number | boolean | null | undefined | unknown[]>>({})
const expanded = ref(props.defaultExpanded)
const searchTimer = ref<number | null>(null)

/** 快捷筛选字段*/
const quickFilters = computed(() => 
  props.fields.filter(f => f.quickFilter && !f.hideOnMobile)
)

/** 普通筛选字段*/
const normalFilters = computed(() =>
  props.fields.filter(f => !f.quickFilter)
)

/** 高级筛选字段*/
const advancedFilters = computed(() =>
  props.fields.filter(f => f.type === 'multiSelect' || f.type === 'cascade')
)

/** 是否显示折叠按钮 */
const showCollapseBtn = computed(() =>
  props.collapsible && normalFilters.value.length > 3
)

/** 是否显示高级搜索 */
const showAdvancedSearch = computed(() =>
  props.showAdvanced && advancedFilters.value.length > 0
)

/** 初始化默认值*/
function initDefaults() {
  const defaults: Record<string, string | number | boolean | null | undefined | unknown[]> = {}
  for (const field of props.fields) {
    if (field.defaultValue !== undefined) {
      defaults[field.key] = field.defaultValue as string | number | boolean | null | undefined | unknown[]
    }
  }
  searchValues.value = defaults
}

onMounted(initDefaults)

watch(() => props.fields, initDefaults, { deep: true })

/** 触发搜索 */
function triggerSearch() {
  emit('search', { ...searchValues.value })
}

/** 延迟搜索 */
function delayedSearch() {
  if (searchTimer.value) {
    clearTimeout(searchTimer.value)
  }
  searchTimer.value = window.setTimeout(() => {
    triggerSearch()
  }, props.searchDelay)
}

/** 处理搜索 */
function handleSearch() {
  triggerSearch()
}

/** 处理重置 */
function handleReset() {
  searchValues.value = {}
  initDefaults()
  emit('reset')
  if (props.autoSearch) {
    triggerSearch()
  }
}

/** 处理高级搜索 */
function handleAdvancedSearch() {
  emit('advancedSearch', { ...searchValues.value })
}

/** 触发表单提交（回车搜索） */
function handleKeydown(e: KeyboardEvent) {
  if (e.key === 'Enter') {
    handleSearch()
  }
}

/** 字段值更新*/
function updateFieldValue(key: string, value: unknown) {
  searchValues.value[key] = value as string | number | boolean | null | undefined | unknown[]
  if (props.autoSearch) {
    delayedSearch()
  }
}

/** 获取字段宽度 */
function getFieldWidth(field: FilterFieldConfig): string {
  if (isMobile.value) return '100%'
  if (field.width) return typeof field.width === 'number' ? `${field.width}px` :field.width
  return '160px'
}

/** 切换折叠状态*/
function toggleExpanded() {
  expanded.value = !expanded.value
}
</script>

<template>
  <div class="filter-bar">
    <!-- 快捷筛选区 -->
    <NSpace v-if="quickFilters.length" :vertical="isMobile"
      :size="isMobile ? 'small' : 'medium'"
      align="center"
      class="quick-filter-section"
    >
      <NCheckboxGroup v-for="field in quickFilters.filter(f => f.type === 'multiSelect')" :key="field.key" v-model:value="(searchValues[field.key] as string[])"
        @update:value="(v: unknown) => updateFieldValue(field.key, v)"
      >
        <NSpace>
          <NCheckbox v-for="opt in field.options" :key="opt.value"
            :value="opt.value"
            :label="opt.label"
          />
        </NSpace>
      </NCheckboxGroup>
    </NSpace>

    <!-- 搜索输入库-->
    <NSpace
      :vertical="isMobile"
      :size="isMobile ? 'small' : 'medium'"
      align="center"
      wrap
    >
      <!-- 关键字搜索框 -->
      <NInput v-if="fields.some(f => f.type === 'text')" :placeholder="fields.find(f => f.type === 'text')?.placeholder ?? '输入关键字搜索'" clearable :style="{ minWidth: getFieldWidth(fields.find(f => f.type === 'text')!) }"
        @update:value="(v: string) => { const f = fields.find(f => f.type === 'text'); if (f) updateFieldValue(f.key, v) }"
        @keydown="handleKeydown"
      />

      <!-- 折叠/展开按钮 -->
      <NButton
        v-if="showCollapseBtn"
        ghost
        size="small"
        @click="toggleExpanded"
      >
        <template #icon>
          <NIcon>
            <span>{{ expanded ? '收起': '展开'}}</span>
          </NIcon>
        </template>
        {{ expanded ? '收起筛选': '更多筛选'}}
      </NButton>

      <!-- 普通筛选字段-->
      <template v-if="expanded || !showCollapseBtn">
        <!-- 下拉筛选-->
        <NSelect v-for="field in normalFilters.filter(f => f.type === 'select')" :key="field.key" v-model:value="(searchValues[field.key] as string | number | null)"
          :options="(field.options as SelectOption[]) ?? []"
          :placeholder="field.placeholder ?? field.label"
          :clearable="field.clearable ?? true"
          :style="{ minWidth: getFieldWidth(field) }"
          @update:value="(v: unknown) => updateFieldValue(field.key, v)"
        />

        <!-- 日期筛选-->
        <NDatePicker v-for="field in normalFilters.filter(f => f.type === 'date')" :key="field.key" v-model:formatted-value="(searchValues[field.key] as string | null)"
          type="date"
          :placeholder="field.placeholder ?? field.label"
          :clearable="field.clearable ?? true"
          :style="{ minWidth: getFieldWidth(field) }"
          @update:formatted-value="(v) => updateFieldValue(field.key, v)"
        />

        <!-- 日期范围筛选-->
        <NDatePicker v-for="field in normalFilters.filter(f => f.type === 'dateRange')" :key="field.key" v-model:formatted-value="(searchValues[field.key] as [string, string] | null)"
          type="daterange"
          :placeholder="field.placeholder ?? field.label"
          :clearable="field.clearable ?? true"
          :style="{ minWidth: getFieldWidth(field) }"
          @update:formatted-value="(v) => updateFieldValue(field.key, v)"
        />

        <!-- 数字筛选-->
        <NInputNumber v-for="field in normalFilters.filter(f => f.type === 'number')" :key="field.key" v-model:value="(searchValues[field.key] as number | null)"
          :placeholder="field.placeholder ?? field.label"
          :clearable="field.clearable ?? true"
          :style="{ minWidth: getFieldWidth(field) }"
          @update:value="(v: number | null) => updateFieldValue(field.key, v)"
        />
      </template>
    </NSpace>

    <!-- 高级搜索引-->
    <NCollapse v-if="showAdvancedSearch" class="advanced-section">
      <NCollapseItem title="高级筛选" name="advanced">
        <NSpace vertical :size="isMobile ? 'small' : 'medium'">
          <!-- 多选筛选-->
          <NCheckboxGroup v-for="field in advancedFilters.filter(f => f.type === 'multiSelect')" :key="field.key" v-model:value="(searchValues[field.key] as string[])"
            @update:value="(v: unknown) => updateFieldValue(field.key, v)"
          >
            <template #label>
              <span class="field-label">{{ field.label }}</span>
            </template>
            <NSpace>
              <NCheckbox v-for="opt in field.options" :key="opt.value"
                :value="opt.value"
                :label="opt.label"
              />
            </NSpace>
          </NCheckboxGroup>

          <!-- 级联筛选-->
          <NCascader v-for="field in advancedFilters.filter(f => f.type === 'cascade')" :key="field.key" v-model:value="(searchValues[field.key] as (string | number)[] | null)"
            :options="(field.options as CascaderOption[]) ?? []"
            :placeholder="field.placeholder ?? field.label"
            :clearable="field.clearable ?? true"
            check-strategy="child"
            show-path @update:value="(v: unknown) => updateFieldValue(field.key, v)"
          />
        </NSpace>
      </NCollapseItem>
    </NCollapse>

    <!-- 操作按钮 -->
    <NSpace v-if="showButtons" :size="isMobile ? 'small' : 'medium'" class="action-buttons">
      <NButton type="primary" @click="handleSearch">
        {{ searchText }}
      </NButton>
      <NButton @click="handleReset">
        {{ resetText }}
      </NButton>
      <NButton
        v-if="showAdvancedSearch"
        ghost
        @click="handleAdvancedSearch"
      >
        高级搜索
      </NButton>
    </NSpace>
  </div>
</template>

<style scoped>
.filter-bar {
  display: flex;
  flex-direction: column;
  gap: var(--space-sm);
  padding: var(--space-sm) var(--space-md);
  margin-bottom: var(--space-md);
  background: rgba(255, 255, 255, 0.02);
  border-radius: var(--radius-md);
}

.quick-filter-section {
  padding-bottom: var(--space-sm);
  border-bottom: 1px solid var(--glass-border);
}

.advanced-section {
  margin-top: var(--space-sm);
}

.action-buttons {
  margin-top: var(--space-sm);
  padding-top: var(--space-sm);
  border-top: 1px solid var(--glass-border);
}

.field-label {
  font-weight: 500;
  margin-bottom: var(--space-xs);
}

@media (min-width: 768px) {
  .filter-bar {
    flex-direction: row;
    flex-wrap: wrap;
    align-items: center;
    gap: var(--space-md);
  }

  .quick-filter-section,
  .advanced-section,
  .action-buttons {
    border: none;
    padding: 0;
    margin: 0;
  }
}

@media (max-width: 767px) {
  .filter-bar .n-input,
  .filter-bar .n-select,
  .filter-bar .n-date-picker,
  .filter-bar .n-number-input,
  .filter-bar .n-cascader {
    width: 100%;
    min-width: unset;
  }

  .action-buttons {
    flex-direction: column;
    width: 100%;
  }

  .action-buttons .n-button {
    width: 100%;
  }
}
</style>