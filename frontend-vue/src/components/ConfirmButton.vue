<script setup lang="ts">
/**
 * ConfirmButton - 确认操作按钮组件
 * 用于出库确认、收货确认等场景
 * 支持权限控制、状态联动、响应式设计
 */
import { computed, ref } from 'vue'
import { NButton, NIcon, NTooltip, useMessage } from 'naive-ui'
import { useEntityPermission } from '@/composables/useEntityPermission'
import { useBreakpoints } from '@/composables/useBreakpoints'
import type { ConfirmButtonProps, ButtonSize, PermissionProps } from '@/components/types/componentTypes'
import { COMPONENT_DESIGN_STANDARDS } from '@/components/types/componentTypes'

const props = withDefaults(defineProps<ConfirmButtonProps>(), {
  size: COMPONENT_DESIGN_STANDARDS.DEFAULT_BUTTON_SIZE,
  visible: true,
  label: '确认',
})

const emit = defineEmits<{
  click: []
}>()

const { canEditCapability } = useEntityPermission()
const { isMobile } = useBreakpoints()
const message = useMessage()

const confirming = ref(false)

const permissionProps = props as unknown as PermissionProps
/** 权限校验 */
const canConfirm = computed(() => {
  if (permissionProps.entityKey) return canEditCapability(permissionProps.entityKey)
  return true
})

/** 状态联动校验 */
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

/** 响应式尺寸 */
const adaptiveSize = computed<ButtonSize>(() => {
  if (isMobile.value) return 'medium'
  return props.size ?? COMPONENT_DESIGN_STANDARDS.DEFAULT_BUTTON_SIZE
})

/** 是否显示按钮 */
const isVisible = computed(() => {
  if (props.visible === false) return false
  return canConfirm.value && isStatusAllowed.value
})

/** 是否禁用 */
const isDisabled = computed(() => {
  if (props.disabled) return true
  return !isStatusAllowed.value
})

/** 禁用原因提示 */
const disabledReason = computed(() => {
  if (!isStatusAllowed.value && props.status) {
    return `当前状态 "${props.status}" 不允许确认操作`
  }
  return ''})

/** 处理点击 */
async function handleClick() {
  if (confirming.value) return
  
  confirming.value = true
  try {
    if (props.onConfirm) {
      await props.onConfirm()
    }
    emit('click')
    message.success('确认成功')
  } catch (error) {
    message.error(error instanceof Error ? error.message : '确认失败')
    if (props.onCancel) {
      props.onCancel()
    }
  } finally {
    confirming.value = false
  }
}
</script>

<template>
  <!-- 有禁用原因时显示提示 -->
  <NTooltip v-if="isVisible && isDisabled && disabledReason">
    <template #trigger>
      <NButton
type="primary" :size="adaptiveSize"
        :disabled="true"
        :loading="loading || confirming"
      >
        <template #icon>
          <NIcon v-if="icon">
            <span>{{ icon }}</span>
          </NIcon>
        </template>
        {{ label }}
      </NButton>
    </template>
    {{ disabledReason }}
  </NTooltip>

  <!-- 正常状态 -->
  <NButton
    v-else-if="isVisible"
type="primary" :size="adaptiveSize"
    :disabled="isDisabled"
    :loading="loading || confirming"
    @click="handleClick"
  >
    <template #icon>
      <NIcon v-if="icon">
        <span>{{ icon }}</span>
      </NIcon>
    </template>
    {{ label }}
  </NButton>
</template>

<style scoped>
/* 移动端触摸目标优化 */
.n-button {
  min-height: var(--touch-target-min, 44px);
}
</style>