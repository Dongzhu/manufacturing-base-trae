<script setup lang="ts">
/**
 * DeleteButton - 删除操作按钮组件
 * 封装危险操作确认逻辑，支持单条删除、批量删除、权限控制、状态联系
 */
import { computed, ref } from 'vue'
import { NButton, NPopconfirm, NIcon, NTooltip, NModal, NText, NSpace, useMessage } from 'naive-ui'
import { useEntityPermission } from '@/composables/useEntityPermission'
import { useBreakpoints } from '@/composables/useBreakpoints'
import type { DeleteButtonProps, ButtonSize } from '@/components/types/componentTypes'
import { COMPONENT_DESIGN_STANDARDS } from '@/components/types/componentTypes'

const props = withDefaults(defineProps<DeleteButtonProps>(), {
  size: COMPONENT_DESIGN_STANDARDS.DEFAULT_BUTTON_SIZE,
  visible: true,
  ghost: true,
  requireConfirm: true,
})

const emit = defineEmits<{
  /** 确认删除 */
  confirm: []
  /** 批量删除 */
  batchDelete: [ids: (string | number)[]]
}>()

const { canEditCapability } = useEntityPermission()
const { isMobile } = useBreakpoints()
const message = useMessage()

const deleting = ref(false)
const showBatchModal = ref(false)

/** 权限校验 */
const canDelete = computed(() => {
  if (props.entityKey) return canEditCapability(props.entityKey)
  return true
})

/** 状态联动校验*/
const isStatusAllowed = computed(() => {
  if (!props.status) return true
  
  if (props.allowedStatuses?.length) {
    return props.allowedStatuses.includes(props.status)
  }
  
  if (props.forbiddenStatuses?.length) {
    return !props.forbiddenStatuses.includes(props.status)
  }
  
  return true
})

/** 按钮标签 */
const btnLabel = computed(() => {
  if (props.batchMode && props.batchIds?.length) {
    return `${props.label ?? '删除'} (${props.batchIds.length})`
  }
  return props.label ?? '删除'})

/** 确认文本 */
const confirmText = computed(() => {
  if (props.confirmText) return props.confirmText
  if (props.batchMode && props.batchIds?.length) {
    return COMPONENT_DESIGN_STANDARDS.BATCH_DELETE_CONFIRM_TEXT
  }
  return COMPONENT_DESIGN_STANDARDS.DELETE_CONFIRM_TEXT
})

/** 响应式尺寸*/
const adaptiveSize = computed<ButtonSize>(() => {
  if (isMobile.value) return 'medium'
  return props.size ?? COMPONENT_DESIGN_STANDARDS.DEFAULT_BUTTON_SIZE
})

/** 是否显示按钮 */
const isVisible = computed(() => {
  if (props.visible === false) return false
  return canDelete.value && isStatusAllowed.value
})

/** 是否禁用 */
const isDisabled = computed(() => {
  if (props.disabled) return true
  if (props.batchMode && !props.batchIds?.length) return true
  return !isStatusAllowed.value
})

/** 禁用原因提示 */
const disabledReason = computed(() => {
  if (!isStatusAllowed.value && props.status) {
    return `当前状态"${props.status}" 不允许删除操作`
  }
  if (props.batchMode && !props.batchIds?.length) {
    return '请先选择要删除的记录'}
  return ''})

/** 执行删除 */
async function executeDelete() {
  if (deleting.value) return
  
  deleting.value = true
  try {
    if (props.onDelete) {
      await props.onDelete()
    }
    
    if (props.batchMode && props.batchIds?.length) {
      emit('batchDelete', props.batchIds)
    } else {
      emit('confirm')
    }
    
    message.success('删除成功')
  } catch (error) {
    message.error(error instanceof Error ? error.message : '删除失败')
  } finally {
    deleting.value = false
    showBatchModal.value = false
  }
}

/** 处理确认 */
function handleConfirm() {
  const ids = props.batchIds ?? []
  if (props.batchMode && ids.length > 5) {
    showBatchModal.value = true
  } else {
    executeDelete()
  }
}
</script>

<template>
  <!-- 有禁用原因时显示提示 -->
  <NTooltip v-if="isVisible && isDisabled && disabledReason">
    <template #trigger>
      <NButton
type="error" :ghost="ghost"
        :size="adaptiveSize"
        :disabled="true"
        :loading="loading || deleting"
      >
        <template #icon>
          <NIcon v-if="icon">
            <span>{{ icon }}</span>
          </NIcon>
        </template>
        {{ btnLabel }}
      </NButton>
    </template>
    {{ disabledReason }}
  </NTooltip>

  <!-- 需要确认的删除 -->
  <NPopconfirm
    v-else-if="isVisible && requireConfirm"
    @positive-click="handleConfirm"
  >
    <template #trigger>
      <NButton
type="error" :ghost="ghost"
        :size="adaptiveSize"
        :disabled="isDisabled"
        :loading="loading || deleting"
        tag="button"
      >
        <template #icon>
          <NIcon v-if="icon">
            <span>{{ icon }}</span>
          </NIcon>
        </template>
        {{ btnLabel }}
      </NButton>
    </template>
    {{ confirmText }}
  </NPopconfirm>

  <!-- 不需要确认的删除 -->
  <NButton
    v-else-if="isVisible"
type="error" :ghost="ghost"
    :size="adaptiveSize"
    :disabled="isDisabled"
    :loading="loading || deleting"
    @click="executeDelete"
  >
    <template #icon>
      <NIcon v-if="icon">
        <span>{{ icon }}</span>
      </NIcon>
    </template>
    {{ btnLabel }}
  </NButton>

  <!-- 批量删除确认弹窗 -->
  <NModal v-model:show="showBatchModal"
    preset="dialog"
    title="批量删除确认"
    positive-text="确认删除"
    negative-text="取消"
    type="error"
    @positive-click="executeDelete"
  >
    <NSpace vertical>
      <NText>
        您即将删除<strong>{{ batchIds?.length ?? 0 }}</strong> 条记录，此操作不可撤销售
      </NText>
      <NText depth="3">
        请确认这些记录可以安全删除，建议先导出备份有
      </NText>
    </NSpace>
  </NModal>
</template>

<style scoped>
/* 移动端触摸目标优先*/
.n-button {
  min-height: var(--touch-target-min, 44px);
}
</style>