<script setup lang="ts">
/**
 * EditButton - 编辑操作按钮组件
 * 支持权限控制、状态联动、响应式设计、路由跳转等多种使用场景
 */
import { computed } from 'vue'
import { useRouter } from 'vue-router'
import { NButton, NIcon, NTooltip } from 'naive-ui'
import { useEntityPermission } from '@/composables/useEntityPermission'
import { useBreakpoints } from '@/composables/useBreakpoints'
import type { EditButtonProps, ButtonSize } from '@/components/types/componentTypes'
import { COMPONENT_DESIGN_STANDARDS } from '@/components/types/componentTypes'

const props = withDefaults(defineProps<EditButtonProps>(), {
  size: COMPONENT_DESIGN_STANDARDS.DEFAULT_BUTTON_SIZE,
  visible: true,
  ghost: true,
})

const emit = defineEmits<{
  /** 点击事件 */
  click: []
}>()

const router = useRouter()
const { canEditCapability } = useEntityPermission()
const { isMobile } = useBreakpoints()

/** 权限校验 */
const canEdit = computed(() => {
  if (props.entityKey) return canEditCapability(props.entityKey)
  return true
})

/** 状态联动校验*/
const isStatusAllowed = computed(() => {
  if (!props.status) return true
  
  // 如果定义了允许的状态列表，检查当前状态是否在列表人
  if (props.allowedStatuses?.length) {
    return props.allowedStatuses.includes(props.status)
  }
  
  // 如果定义了禁止的状态列表，检查当前状态是否不在列表中
  if (props.forbiddenStatuses?.length) {
    return !props.forbiddenStatuses.includes(props.status)
  }
  
  return true
})

/** 按钮标签 */
const btnLabel = computed(() => props.label ?? '编辑')

/** 响应式尺寸*/
const adaptiveSize = computed<ButtonSize>(() => {
  if (isMobile.value) return 'medium'
  return props.size ?? COMPONENT_DESIGN_STANDARDS.DEFAULT_BUTTON_SIZE
})

/** 是否显示按钮 */
const isVisible = computed(() => {
  if (props.visible === false) return false
  return canEdit.value && isStatusAllowed.value
})

/** 是否禁用 */
const isDisabled = computed(() => {
  if (props.disabled) return true
  return !isStatusAllowed.value
})

/** 禁用原因提示 */
const disabledReason = computed(() => {
  if (!isStatusAllowed.value && props.status) {
    return `当前状态"${props.status}" 不允许编辑操作`
  }
  return ''})

/** 处理点击 */
function handleClick() {
  if (props.onClick) {
    props.onClick()
    return
  }

  // 路由跳转
  if (props.routeName && props.recordId) {
    router.push({ name: props.routeName, params: { id: props.recordId } })
    return
  }

  if (props.routePath) {
    router.push(props.routePath)
    return
  }

  emit('click')
}
</script>

<template>
  <!-- 有禁用原因时显示提示 -->
  <NTooltip v-if="isVisible && isDisabled && disabledReason" :disabled="!disabledReason">
    <template #trigger>
      <NButton
type="primary" :ghost="ghost"
        :size="adaptiveSize"
        :disabled="isDisabled"
        :loading="loading"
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

  <!-- 正常状态-->
  <NButton
    v-else-if="isVisible"
type="primary" :ghost="ghost"
    :size="adaptiveSize"
    :disabled="isDisabled"
    :loading="loading"
    @click="handleClick"
  >
    <template #icon>
      <NIcon v-if="icon">
        <span>{{ icon }}</span>
      </NIcon>
    </template>
    {{ btnLabel }}
  </NButton>
</template>

<style scoped>
/* 移动端触摸目标优先*/
.n-button {
  min-height: var(--touch-target-min, 44px);
}
</style>