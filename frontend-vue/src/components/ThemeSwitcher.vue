<script setup lang="ts">
/**
 * 主题切换组件
 *
 * 嵌入到 AppShell 顶栏右侧，提供 14 套主题（经典/电力/奢华/科技/自然/浪漫系列）的下拉选择。
 * 点击下拉项后立即切换主题并持久化；下拉面板内显示主题缩略色卡+分组标签。
 */
import { computed } from 'vue'
import { NPopover, NButton, NSpace, NTag } from 'naive-ui'
import { useTheme } from '@/composables/useTheme'

const { theme, themes, setTheme } = useTheme()

/** 当前主题的元数据 */
const currentMeta = computed(
  () => themes.find((t) => t.id === theme.value) ?? themes[0],
)

/** 切换到下一主题（按 THEME_LIST 顺序循环） */
function cycleNext(): void {
  const idx = themes.findIndex((t) => t.id === theme.value)
  const next = themes[(idx + 1) % themes.length]
  if (next) setTheme(next.id)
}

defineOptions({ name: 'ThemeSwitcher' })
</script>

<template>
  <NPopover
    trigger="click"
    placement="bottom-end"
    :show-arrow="true"
    :width="340"
    class="theme-switcher-popover"
  >
    <template #trigger>
      <NButton
        quaternary
        size="small"
        class="theme-trigger"
        :title="`主题：${currentMeta.label}（点击切换）`"
        :aria-label="`主题：${currentMeta.label}`"
      >
        <span class="theme-trigger-dots" aria-hidden="true">
          <span
            class="theme-trigger-dot"
            :style="{ background: currentMeta.preview.primary }"
          />
          <span
            class="theme-trigger-dot"
            :style="{ background: currentMeta.preview.accent }"
          />
          <span
            class="theme-trigger-dot"
            :style="{
              background: currentMeta.preview.bg,
              borderColor: currentMeta.preview.primary,
            }"
          />
        </span>
        <span class="theme-trigger-label">{{ currentMeta.label }}</span>
      </NButton>
    </template>

    <div class="theme-panel">
      <div class="theme-panel-header">
        <div class="theme-panel-title">主题风格</div>
        <button
          type="button"
          class="theme-cycle-btn"
          title="快速切换下一主题"
          @click="cycleNext"
        >
          ↻ 切换下一主题
        </button>
      </div>
      <NSpace vertical :size="4" class="theme-panel-list">
        <div
          v-for="t in themes"
          :key="t.id"
          class="theme-option-row"
          :class="{ 'is-active': t.id === theme }"
          role="button"
          tabindex="0"
          @click="setTheme(t.id)"
          @keydown.enter="setTheme(t.id)"
          @keydown.space.prevent="setTheme(t.id)"
        >
          <div class="theme-option-preview" aria-hidden="true">
            <span
              class="theme-swatch theme-swatch--primary"
              :style="{ background: t.preview.primary }"
            />
            <span
              class="theme-swatch theme-swatch--bg"
              :style="{ background: t.preview.bg, borderColor: t.preview.primary }"
            />
            <span
              class="theme-swatch theme-swatch--accent"
              :style="{ background: t.preview.accent }"
            />
          </div>
          <div class="theme-option-text">
            <div class="theme-option-label">
              {{ t.label }}
              <NTag
                v-if="t.id === theme"
                size="tiny"
                type="primary"
                round
                style="margin-left: 6px"
              >
                当前
              </NTag>
              <NTag
                v-else-if="t.group === 'power'"
                size="tiny"
                :bordered="false"
                round
                style="margin-left: 6px; background: rgba(24, 144, 255, 0.12); color: #1890ff"
              >
                电力
              </NTag>
              <NTag
                v-else-if="t.group === 'luxury'"
                size="tiny"
                :bordered="false"
                round
                style="margin-left: 6px; background: rgba(251, 191, 36, 0.14); color: #fbbf24"
              >
                奢华
              </NTag>
              <NTag
                v-else-if="t.group === 'tech'"
                size="tiny"
                :bordered="false"
                round
                style="margin-left: 6px; background: rgba(99, 102, 241, 0.14); color: #6366f1"
              >
                科技
              </NTag>
              <NTag
                v-else-if="t.group === 'nature'"
                size="tiny"
                :bordered="false"
                round
                style="margin-left: 6px; background: rgba(16, 185, 129, 0.14); color: #10b981"
              >
                自然
              </NTag>
              <NTag
                v-else-if="t.group === 'romantic'"
                size="tiny"
                :bordered="false"
                round
                style="margin-left: 6px; background: rgba(236, 72, 153, 0.14); color: #ec4899"
              >
                浪漫
              </NTag>
            </div>
            <div class="theme-option-desc">{{ t.description }}</div>
          </div>
        </div>
      </NSpace>
    </div>
  </NPopover>
</template>

<style scoped>
.theme-trigger {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  height: 32px;
  padding: 0 8px;
  border: 1px solid var(--color-card-border);
  background: var(--color-card-bg);
  color: var(--text-primary);
  border-radius: 8px;
  transition: background 0.2s, border-color 0.2s;
}

.theme-trigger:hover {
  background: var(--color-bg-hover);
  border-color: var(--color-primary);
}

.theme-trigger-dots {
  display: inline-flex;
  align-items: center;
  gap: 3px;
}

.theme-trigger-dot {
  display: inline-block;
  width: 10px;
  height: 10px;
  border-radius: 50%;
  border: 1px solid rgba(255, 255, 255, 0.25);
  box-shadow: 0 0 0 1px rgba(0, 0, 0, 0.1);
}

.theme-trigger-label {
  font-size: 13px;
  font-weight: 500;
  color: var(--text-primary);
  white-space: nowrap;
}

@media (max-width: 767px) {
  .theme-trigger-label {
    display: none;
  }
}

.theme-panel {
  display: flex;
  flex-direction: column;
  gap: 8px;
  min-width: 280px;
}

.theme-panel-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 2px 4px 6px;
  border-bottom: 1px solid var(--border-color);
}

.theme-panel-title {
  font-size: 14px;
  font-weight: 600;
  color: var(--text-primary);
}

.theme-cycle-btn {
  background: none;
  border: 1px solid var(--color-primary);
  color: var(--color-primary);
  font-size: 12px;
  padding: 3px 8px;
  border-radius: 6px;
  cursor: pointer;
  transition: background 0.15s, color 0.15s;
}

.theme-cycle-btn:hover {
  background: var(--color-primary);
  color: #ffffff;
}

.theme-panel-list {
  margin-top: 4px;
  max-height: 480px;
  overflow-y: auto;
  scrollbar-width: thin;
  scrollbar-color: var(--scrollbar-thumb) var(--scrollbar-track);
}

.theme-panel-list::-webkit-scrollbar {
  width: 6px;
}

.theme-panel-list::-webkit-scrollbar-track {
  background: var(--scrollbar-track);
}

.theme-panel-list::-webkit-scrollbar-thumb {
  background: var(--scrollbar-thumb);
  border-radius: 3px;
}

.theme-option-row {
  display: flex;
  align-items: center;
  gap: 12px;
  padding: 10px 8px;
  border-radius: 8px;
  cursor: pointer;
  transition: background 0.15s, border-color 0.15s;
  border: 1px solid transparent;
}

.theme-option-row:hover {
  background: var(--color-bg-hover);
  border-color: var(--color-card-border);
}

.theme-option-row.is-active {
  background: var(--color-primary-light);
  border-color: var(--color-primary);
}

.theme-option-preview {
  display: inline-flex;
  align-items: center;
  flex-shrink: 0;
  padding: 2px;
  border-radius: 999px;
  background: var(--color-card-bg);
  border: 1px solid var(--border-color-light);
}

.theme-swatch {
  display: inline-block;
  width: 14px;
  height: 14px;
  border-radius: 50%;
  border: 1px solid rgba(0, 0, 0, 0.1);
  box-shadow: 0 0 0 1px rgba(255, 255, 255, 0.15) inset;
}

.theme-swatch + .theme-swatch {
  margin-left: -5px;
}

.theme-option-text {
  display: flex;
  flex-direction: column;
  gap: 2px;
  min-width: 0;
  flex: 1;
}

.theme-option-label {
  display: flex;
  align-items: center;
  font-size: 14px;
  font-weight: 500;
  color: var(--text-primary);
}

.theme-option-desc {
  font-size: 12px;
  color: var(--text-secondary);
  line-height: 1.4;
}
</style>
