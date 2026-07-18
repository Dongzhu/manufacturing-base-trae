<script setup lang="ts">
import { NEmpty, NButton } from 'naive-ui'

defineProps<{
  title?: string
  description?: string
  actionLabel?: string
  compact?: boolean
}>()

const emit = defineEmits<{ action: [] }>()
</script>

<template>
  <div :class="['empty-hint', compact ? 'empty-hint--compact' : 'glass-card']">
    <NEmpty :description="title ?? '暂无数据'">
      <template v-if="description || actionLabel" #extra>
        <p v-if="description" class="desc">{{ description }}</p>
        <NButton v-if="actionLabel" type="primary" @click="emit('action')">{{ actionLabel }}</NButton>
      </template>
    </NEmpty>
  </div>
</template>

<style scoped>
/* 布局样式见 styles/page.css */
</style>
