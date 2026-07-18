<script setup lang="ts">
/**
 * CreateButton - 新建操作按钮组件
 * 支持权限控制、图标、响应式设计、路由跳转等多种使用场景
 */
import { computed } from 'vue'
import { useRouter } from 'vue-router'
import { NButton, NIcon } from 'naive-ui'
import { useEntityPermission } from '@/composables/useEntityPermission'
import { useBreakpoints } from '@/composables/useBreakpoints'
import type { CreateButtonProps, ButtonSize } from '@/components/types/componentTypes'
import { COMPONENT_DESIGN_STANDARDS } from '@/components/types/componentTypes'

const props = withDefaults(defineProps<CreateButtonProps>(), {
  size: COMPONENT_DESIGN_STANDARDS.DEFAULT_BUTTON_SIZE,
  visible: true,
})

const emit = defineEmits<{
  /** 点击事件 */
  click: []
}>()

const router = useRouter()
const { canEditCapability } = useEntityPermission()
const { isMobile } = useBreakpoints()

/** 权限校验 */
const canCreate = computed(() => {
  if (props.entityKey) return canEditCapability(props.entityKey)
  return true
})

/** 按钮标签 */
const btnLabel = computed(() => props.label ?? '新建')

/** 响应式尺寸 */
const adaptiveSize = computed<ButtonSize>(() => {
  if (isMobile.value) return 'medium'
  return props.size ?? COMPONENT_DESIGN_STANDARDS.DEFAULT_BUTTON_SIZE
})

/** 是否显示按钮 */
const isVisible = computed(() => {
  if (props.visible === false) return false
  return canCreate.value
})

/** 处理点击 */
function handleClick() {
  if (props.onClick) {
    props.onClick()
    return
  }

  // 路由跳转
  if (props.routeName) {
    router.push({ name: props.routeName })
    return
  }

  if (props.routePath) {
    router.push(props.routePath)
    return
  }

  emit('click')
}

/** 图标渲染 */
function renderIcon() {
  if (!props.icon) return null
  // 如果是 Naive UI 内置图标名称，可以扩展支持
  return props.icon
}
</script>

<template>
  <NButton
    v-if="isVisible"
type="primary" :size="adaptiveSize"
    :disabled="disabled"
    :loading="loading"
    :ghost="ghost"
    @click="handleClick"
  >
    <template #icon>
      <NIcon v-if="icon">
        <!-- 支持自定义图标组件 -->
        <component :is="renderIcon()" v-if="typeof renderIcon() !== 'string'" />
        <span v-else>{{ icon }}</span>
      </NIcon>
    </template>
    {{ btnLabel }}
  </NButton>
</template>

<style scoped>
/* 移动端触摸目标优化 */
.n-button {
  min-height: var(--touch-target-min, 44px);
}

@media (max-width: 767px) {
  .n-button {
    width: 100%;
  }
}
</style>