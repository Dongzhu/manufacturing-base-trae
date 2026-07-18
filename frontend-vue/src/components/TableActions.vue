<script setup lang="ts">
/**
 * TableActions - 表格操作列通用按钮组
 * 根据行数据状态动态显示：详情、编辑、删除、确认、退回修正等操作
 * 支持响应式设计、下拉菜单模式、权限控制
 */
import { computed } from 'vue'
import { NButton, NPopconfirm, NSpace, NIcon, NDropdown, NTooltip } from 'naive-ui'
import { useBreakpoints } from '@/composables/useBreakpoints'
import type { TableActionsProps, TableActionConfig, ButtonSize } from '@/components/types/componentTypes'

export type ActionConfig<T = Record<string, unknown>> = TableActionConfig<T>
import { COMPONENT_DESIGN_STANDARDS } from '@/components/types/componentTypes'

const props = withDefaults(defineProps<TableActionsProps<any>>(), {
  gap: COMPONENT_DESIGN_STANDARDS.BUTTON_GAP,
  size: COMPONENT_DESIGN_STANDARDS.DEFAULT_BUTTON_SIZE,
  dropdownMode: false,
  dropdownTrigger: 'click',
})

const { isMobile } = useBreakpoints()

/** 响应式尺寸*/
const adaptiveSize = computed<ButtonSize>(() => {
  if (isMobile.value) return 'medium'
  return props.size ?? COMPONENT_DESIGN_STANDARDS.DEFAULT_BUTTON_SIZE
})

/** 是否使用下拉菜单模式（移动端或操作超过个时间*/
const useDropdown = computed(() => {
  if (props.dropdownMode) return true
  if (isMobile.value && props.actions.length > 2) return true
  return false
})

/** 可见操作列表 */
const visibleActions = computed(() =>
  props.actions.filter(action => isVisible(action, props.row))
)

/** 下拉菜单选项 */
const dropdownOptions = computed(() =>
  visibleActions.value.map(action => ({
    label: getLabel(action, props.row),
    key: action.key,
    type: 'item' as const,
  }))
)

/** 判断操作是否可见 */
function isVisible(action: TableActionConfig, row: unknown): boolean {
  if (action.showWhen) {
    return action.showWhen(row as never)
  }
  return true
}

/** 判断操作是否禁用 */
function isDisabled(action: TableActionConfig, row: unknown): boolean {
  if (action.disabled) {
    return action.disabled(row as never)
  }
  return false
}

/** 获取操作标签 */
function getLabel(action: TableActionConfig, row: unknown): string {
  if (typeof action.label === 'function') {
    return action.label(row as never)
  }
  return action.label
}

/** 获取按钮类型 */
function getButtonType(action: TableActionConfig): 'primary' | 'error' | 'warning' | 'default' | 'info' | 'success' {
  if (action.danger) return 'error'
  return action.type ?? 'primary'
}

/** 处理下拉菜单选择 */
function handleDropdownSelect(key: string) {
  const action = props.actions.find(a => a.key === key)
  if (action && !isDisabled(action, props.row)) {
    action.handler(props.row as never)
  }
}
</script>

<template>
  <!-- 下拉菜单模式 -->
  <NDropdown v-if="useDropdown && visibleActions.length" :trigger="dropdownTrigger"
    :options="dropdownOptions"
    @select="handleDropdownSelect"
  >
    <NButton ghost :size="adaptiveSize">
      操作
    </NButton>
  </NDropdown>

  <!-- 按钮组模板-->
  <NSpace v-else-if="!useDropdown && visibleActions.length" :size="gap" :wrap="false">
    <template v-for="action in visibleActions" :key="action.key">
      <!-- 需要确认的危险操作 -->
      <NPopconfirm
        v-if="action.danger && action.confirmText"
        @positive-click="() => action.handler(row as never)"
      >
        <template #trigger>
          <NTooltip v-if="action.tooltip">
            <template #trigger>
              <NButton
                :type="getButtonType(action)"
                ghost
                :size="adaptiveSize"
                :disabled="isDisabled(action, row)"
                v-bind="action.buttonProps"
              >
                <template #icon>
                  <NIcon v-if="action.icon">
                    <span>{{ action.icon }}</span>
                  </NIcon>
                </template>
                {{ getLabel(action, row) }}
              </NButton>
            </template>
            {{ action.tooltip }}
          </NTooltip>
          <NButton v-else :type="getButtonType(action)"
            ghost
            :size="adaptiveSize"
            :disabled="isDisabled(action, row)"
            v-bind="action.buttonProps"
          >
            <template #icon>
              <NIcon v-if="action.icon">
                <span>{{ action.icon }}</span>
              </NIcon>
            </template>
            {{ getLabel(action, row) }}
          </NButton>
        </template>
        {{ action.confirmText }}
      </NPopconfirm>

      <!-- 普通操作-->
      <NTooltip v-else-if="action.tooltip">
        <template #trigger>
          <NButton
            :type="getButtonType(action)"
            ghost
            :size="adaptiveSize"
            :disabled="isDisabled(action, row)"
            @click="action.handler(row as never)"
            v-bind="action.buttonProps"
          >
            <template #icon>
              <NIcon v-if="action.icon">
                <span>{{ action.icon }}</span>
              </NIcon>
            </template>
            {{ getLabel(action, row) }}
          </NButton>
        </template>
        {{ action.tooltip }}
      </NTooltip>

      <NButton v-else :type="getButtonType(action)"
        ghost
        :size="adaptiveSize"
        :disabled="isDisabled(action, row)"
        @click="action.handler(row as never)"
        v-bind="action.buttonProps"
      >
        <template #icon>
          <NIcon v-if="action.icon">
            <span>{{ action.icon }}</span>
          </NIcon>
        </template>
        {{ getLabel(action, row) }}
      </NButton>
    </template>
  </NSpace>
</template>

<style scoped>
/* 移动端触摸目标优先*/
.n-button {
  min-height: var(--touch-target-min, 44px);
}

@media (max-width: 767px) {
  .n-space {
    flex-wrap: wrap;
  }
}
</style>