<script setup lang="ts">
/**
 * DetailButton - 查看详情按钮组件
 * 支持权限控制、响应式设计、路由跳过
 */
import { computed } from 'vue'
import { useRouter } from 'vue-router'
import { NButton, NIcon } from 'naive-ui'
import { useBreakpoints } from '@/composables/useBreakpoints'
import type { DetailButtonProps, ButtonSize } from '@/components/types/componentTypes'
import { COMPONENT_DESIGN_STANDARDS } from '@/components/types/componentTypes'

const props = withDefaults(defineProps<DetailButtonProps>(), {
  size: COMPONENT_DESIGN_STANDARDS.DEFAULT_BUTTON_SIZE,
  visible: true,
  ghost: true,
  label: '详情',
})

const emit = defineEmits<{
  click: []
}>()

const router = useRouter()
const { isMobile } = useBreakpoints()

/** 响应式尺寸*/
const adaptiveSize = computed<ButtonSize>(() => {
  if (isMobile.value) return 'medium'
  return props.size ?? COMPONENT_DESIGN_STANDARDS.DEFAULT_BUTTON_SIZE
})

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
  <NButton
    v-if="visible !== false"
type="primary" :ghost="ghost"
    :size="adaptiveSize"
    :disabled="disabled"
    :loading="loading"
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
/* 移动端触摸目标优先*/
.n-button {
  min-height: var(--touch-target-min, 44px);
}
</style>