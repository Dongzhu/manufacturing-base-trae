<script setup lang="ts">
/**
 * PageHeader - 通用页面头部组件
 * 整合标题、描述、能力标签、操作按钮区域
 */
import { NSpace } from 'naive-ui'
import EntityCapabilityTags from './EntityCapabilityTags.vue'

defineProps<{
  /** 页面标题 */
  title: string
  /** 副标题/描述 */
  subtitle?: string
  /** 实体类型标识（用于展示能力标签） */
  entityKey?: string
  /** 是否为详情页头部 */
  isDetail?: boolean
  /** 返回按钮文字（仅详情页模式） */
  backLabel?: string
}>()

const emit = defineEmits<{
  back: []
}>()

function handleBack() {
  emit('back')
}
</script>

<template>
  <header :class="['page-header', isDetail ? 'page-header--detail' : 'page-header--top']">
    <div class="page-header__left">
      <!-- 返回按钮（详情页模式） -->
      <button
        v-if="isDetail && backLabel"
        class="page-back-btn"
        @click="handleBack"
      >
        ← {{ backLabel }}
      </button>

      <!-- 标题区块 -->
      <div class="page-title-block">
        <h2>{{ title }}</h2>

        <!-- 能力标签 -->
        <EntityCapabilityTags v-if="entityKey" :entity-key="entityKey"
        />
      </div>

      <!-- 副标题 -->
      <p v-if="subtitle" class="subtitle">{{ subtitle }}</p>
    </div>

    <!-- 操作按钮区域 -->
    <div class="page-header__right">
      <NSpace class="page-actions">
        <slot name="actions" />
      </NSpace>
    </div>
  </header>
</template>

<style scoped>
.page-header {
  display: flex;
  flex-direction: column;
  gap: var(--space-sm);
  margin-bottom: var(--space-md);
}

@media (min-width: 768px) {
  .page-header {
    flex-direction: row;
    align-items: center;
    justify-content: space-between;
  }

  .page-header--detail {
    align-items: flex-start;
  }

  .page-header--top {
    align-items: flex-start;
  }
}

.page-header h2 {
  margin: 0;
  font-size: var(--font-size-title);
  font-weight: 700;
  line-height: 1.3;
}

.page-header .subtitle {
  margin: 4px 0 0;
  color: var(--text-secondary);
  font-size: var(--font-size-sm);
  line-height: 1.5;
}

.page-actions {
  display: flex;
  flex-wrap: wrap;
  gap: var(--space-sm);
  align-items: center;
}

.page-back-btn {
  background: none;
  border: none;
  color: var(--text-secondary);
  cursor: pointer;
  font-size: var(--font-size-sm);
  margin-bottom: var(--space-xs);
  padding: 4px 8px;
  border-radius: var(--radius-sm);
  transition: background 0.15s;
}

.page-back-btn:hover {
  background: rgba(255, 255, 255, 0.06);
}

.page-title-block h2 {
  margin: var(--space-xs) 0;
  display: inline-flex;
  align-items: center;
  gap: var(--space-sm);
  flex-wrap: wrap;
}
</style>
