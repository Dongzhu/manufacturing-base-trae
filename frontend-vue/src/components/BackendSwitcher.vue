<script setup lang="ts">
import { ref, onMounted, h } from 'vue'
import { NButton, NPopover, NList, NListItem, NTag, NSpin, NIcon } from 'naive-ui'
import {
  ServerOutline,
  CheckmarkCircleOutline,
  EllipseOutline,
  AlertCircleOutline,
  RefreshOutline,
} from '@vicons/ionicons5'
import { useBackendStore } from '@/stores/backend'

const backendStore = useBackendStore()
const popoverVisible = ref(false)
const checking = ref(false)

onMounted(() => {
  backendStore.checkAllHealth()
})

async function refreshHealth() {
  checking.value = true
  await backendStore.checkAllHealth()
  checking.value = false
}

function selectBackend(id: string) {
  backendStore.setBackend(id)
  popoverVisible.value = false
  window.location.reload()
}

function StatusIcon(props: { status: string }) {
  if (checking.value) return () => h(NSpin, { size: 14 })
  if (props.status === 'online') return () => h(NIcon, { size: 14, color: '#18a058', style: 'margin-right:6px' }, { default: () => h(CheckmarkCircleOutline) })
  return () => h(NIcon, { size: 14, color: '#d03050', style: 'margin-right:6px' }, { default: () => h(EllipseOutline) })
}

function statusText(status: string) {
  if (checking.value) return '检测中'
  return status === 'online' ? '在线' : status === 'checking' ? '检测中' : '离线'
}

function statusColor(status: string) {
  if (checking.value) return 'warning'
  return status === 'online' ? 'success' : 'error'
}
</script>

<template>
  <NPopover
    v-model:show="popoverVisible"
    trigger="click"
    placement="bottom-end"
    :width="320"
  >
    <template #trigger>
      <NButton quaternary circle size="small" aria-label="后端服务切换">
        <NIcon :size="18" :color="backendStore.current.status === 'online' ? '#18a058' : '#d03050'">
          <ServerOutline />
        </NIcon>
      </NButton>
    </template>
    <div style="padding: 4px 0;">
      <div style="display:flex; justify-content:space-between; align-items:center; padding:0 8px 8px; border-bottom:1px solid var(--n-border-color); margin-bottom:4px;">
        <span style="font-weight:600; font-size:13px;">后端服务切换</span>
        <NButton text size="tiny" :loading="checking" @click="refreshHealth">
          <template #icon>
            <NIcon size="14"><RefreshOutline /></NIcon>
          </template>
          刷新状态
        </NButton>
      </div>
      <NList hoverable size="small">
        <NListItem
          v-for="b in backendStore.backends"
          :key="b.id"
          :class="['backend-item', { 'is-active': b.id === backendStore.currentId }]"
          style="cursor:pointer; padding:6px 8px;"
          @click="b.status === 'online' ? selectBackend(b.id) : null"
        >
          <div style="display:flex; align-items:center; justify-content:space-between; width:100%;">
            <div style="display:flex; align-items:center; gap:8px;">
              <div
                :style="{
                  width: '8px',
                  height: '8px',
                  borderRadius: '50%',
                  backgroundColor: b.color,
                  flexShrink: 0,
                }"
              />
              <div>
                <div style="font-size:13px; font-weight: b.id === backendStore.currentId ? 600 : 400;">
                  {{ b.name }}
                  <span v-if="b.id === backendStore.currentId" style="color:#18a058; font-size:11px; margin-left:4px;">✓</span>
                </div>
                <div style="font-size:11px; color:var(--n-text-color-3);">{{ b.language }}</div>
              </div>
            </div>
            <NTag size="tiny" :type="statusColor(b.status)" :bordered="false" round>
              {{ statusText(b.status) }}
            </NTag>
          </div>
        </NListItem>
      </NList>
      <div style="padding:8px; font-size:11px; color:var(--n-text-color-3); border-top:1px solid var(--n-border-color); margin-top:4px;">
        当前: {{ backendStore.current.name }} (v{{ backendStore.current.version }})
      </div>
    </div>
  </NPopover>
</template>

<style scoped>
.backend-item.is-active {
  background-color: var(--n-color-target);
}
.backend-item:hover {
  background-color: var(--n-color-hover);
}
</style>
