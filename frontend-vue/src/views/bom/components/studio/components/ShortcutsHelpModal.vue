<script setup lang="ts">
import { computed } from 'vue'
import { NModal, NTag, NDivider, NEmpty } from 'naive-ui'
import { describeBinding, type ShortcutGroup } from '@/composables/useKeyboardShortcuts'

interface Props {
  show: boolean
  groups: ShortcutGroup[]
}

const props = defineProps<Props>()

const emit = defineEmits<{
  'update:show': [val: boolean]
}>()

const visible = computed({
  get: () => props.show,
  set: (v) => emit('update:show', v),
})
</script>

<template>
  <NModal v-model:show="visible" preset="card" style="width: 600px; max-width: 90vw" :bordered="false" :mask-closable="true" :closable="true" title="键盘快捷键">
    <div class="shortcuts-content">
      <NEmpty v-if="!groups.length" description="暂未配置快捷键" />
      <div v-else class="groups-container">
        <div v-for="group in groups" :key="group.name" class="shortcut-group">
          <div class="group-name">{{ group.name }}</div>
          <NDivider style="margin: 8px 0" />
          <div class="shortcut-list">
            <div v-for="sc in group.shortcuts" :key="sc.key + describeBinding(sc)" class="shortcut-item">
              <span class="shortcut-desc">{{ sc.description }}</span>
              <NTag size="small" :bordered="false" type="default" class="shortcut-keys">
                {{ describeBinding(sc) }}
              </NTag>
            </div>
          </div>
        </div>
      </div>
    </div>
  </NModal>
</template>

<style scoped>
.modal-header {
  display: flex;
  align-items: center;
  gap: 8px;
  font-size: 15px;
  font-weight: 600;
  color: #1e293b;
}

.shortcuts-content {
  max-height: 60vh;
  overflow-y: auto;
  padding: 4px 0;
}

.groups-container {
  display: flex;
  flex-direction: column;
  gap: 18px;
}

.shortcut-group {
  display: flex;
  flex-direction: column;
}

.group-name {
  font-size: 13px;
  font-weight: 600;
  color: #475569;
  text-transform: uppercase;
  letter-spacing: 0.5px;
}

.shortcut-list {
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.shortcut-item {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 4px 0;
  font-size: 13px;
}

.shortcut-desc {
  color: #334155;
  flex: 1 1 auto;
}

.shortcut-keys {
  font-family: 'JetBrains Mono', 'Fira Code', monospace;
  font-size: 11px;
  font-weight: 600;
  background: #f1f5f9 !important;
  color: #1e293b !important;
}
</style>
