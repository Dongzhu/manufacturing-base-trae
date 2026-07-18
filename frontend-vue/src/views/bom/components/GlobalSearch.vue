<template>
  <n-modal v-model:show="showModal" preset="card" title="" style="width: 640px; max-width: 90vw">
    <div class="global-search">
      <n-input
        ref="inputRef"
        v-model:value="keyword"
        placeholder="搜索 BOM 编号、物料编码或名称（Ctrl+K 唤起）"
        size="large"
        clearable
        @input="onInput"
      >
        <template #prefix><n-icon><search-outline /></n-icon></template>
        <template #suffix>
          <n-tag v-if="searching" type="info" size="small">搜索中</n-tag>
        </template>
      </n-input>

      <div v-if="!keyword" class="hint-block">
        <n-space vertical>
          <div>
            <n-text depth="3">提示：输入 BOM 编号、版本号或物料名称进行搜索</n-text>
          </div>
          <div>
            <n-text depth="3">支持快捷键：<n-tag size="small">↑↓</n-tag> 选择，<n-tag size="small">Enter</n-tag> 打开，<n-tag size="small">Esc</n-tag> 关闭</n-text>
          </div>
        </n-space>
      </div>

      <div v-else-if="results" class="search-results">
        <n-spin :show="searching">
          <div v-if="results.boms?.length > 0" class="result-section">
            <div class="section-title">BOM（{{ results.boms.length }}）</div>
            <div
              v-for="(item, idx) in results.boms"
              :key="item.id"
              class="result-item"
              :class="{ active: selectedIndex === idx }"
              @click="handleSelectBOM(item)"
              @mouseenter="selectedIndex = idx"
            >
              <n-space align="center" :wrap="false">
                <n-tag :type="getScopeType(item.bom_scope)" size="small">{{ getScopeLabel(item.bom_scope) }}</n-tag>
                <span class="item-no">{{ item.bom_no }}</span>
                <n-tag size="small">v{{ item.version }}</n-tag>
                <n-text v-if="item.status" depth="3" style="font-size: 12px">{{ getStatusLabel(item.status) }}</n-text>
              </n-space>
            </div>
          </div>

          <div v-if="results.materials?.length > 0" class="result-section">
            <div class="section-title">物料（{{ results.materials.length }}）</div>
            <div
              v-for="(item, idx) in results.materials"
              :key="item.id"
              class="result-item"
              :class="{ active: selectedIndex === (results.boms?.length || 0) + idx }"
              @click="handleSelectMaterial(item)"
              @mouseenter="selectedIndex = (results.boms?.length || 0) + idx"
            >
              <n-space align="center" :wrap="false">
                <n-icon><cube-outline /></n-icon>
                <span class="item-no">{{ item.code }}</span>
                <span>{{ item.name }}</span>
              </n-space>
            </div>
          </div>

          <n-empty
            v-if="!searching && results.value?.boms?.length === 0 && results.value?.materials?.length === 0"
            :description="`未找到 \"${keyword.value}\" 相关结果`"
            style="padding: 30px 0"
          />
        </n-spin>
      </div>
    </div>
  </n-modal>
</template>

<script setup lang="ts">
import { ref, nextTick, onMounted, onBeforeUnmount } from 'vue'
import { useRouter } from 'vue-router'
import { NModal, NInput, NIcon, NTag, NText, NSpace, NSpin, NEmpty, useMessage } from 'naive-ui'
import { SearchOutline, CubeOutline } from '@vicons/ionicons5'
import { bomScopeAPI } from '@/api/bom-scope'

const router = useRouter()
const message = useMessage()

const showModal = ref(false)
const keyword = ref('')
const searching = ref(false)
const results = ref<any>(null)
const selectedIndex = ref(0)
const inputRef = ref<any>(null)
let searchTimer: ReturnType<typeof setTimeout> | null = null

function open() {
  showModal.value = true
  keyword.value = ''
  results.value = null
  selectedIndex.value = 0
  nextTick(() => {
    inputRef.value?.focus?.()
  })
}

function close() {
  showModal.value = false
}

function onInput(val: string) {
  if (searchTimer) clearTimeout(searchTimer)
  if (!val.trim()) {
    results.value = null
    return
  }
  searching.value = true
  searchTimer = setTimeout(() => doSearch(val), 300)
}

async function doSearch(kw: string) {
  try {
    const res: any = await bomScopeAPI.globalSearch(kw)
    results.value = res || { boms: [], materials: [] }
    selectedIndex.value = 0
  } catch (err) {
    message.error('搜索失败')
    results.value = { boms: [], materials: [] }
  } finally {
    searching.value = false
  }
}

function handleSelectBOM(bom: any) {
  close()
  router.push({ name: 'production-bom-v2', query: { bomId: bom.id, scope: bom.bom_scope } })
}

function handleSelectMaterial(mat: any) {
  close()
  message.info(`查看物料：${mat.code} - ${mat.name}`)
}

function getScopeType(scope: string): any {
  const m: Record<string, string> = { project: 'success', batch: 'warning', product: 'info' }
  return m[scope] || 'default'
}

function getScopeLabel(scope: string) {
  const m: Record<string, string> = { project: '项目级', batch: '批次级', product: '产品级' }
  return m[scope] || scope
}

function getStatusLabel(status: string) {
  const m: Record<string, string> = { draft: '草稿', active: '启用', inactive: '停用' }
  return m[status] || status
}

function handleGlobalKeydown(e: KeyboardEvent) {
  if ((e.ctrlKey || e.metaKey) && e.key === 'k') {
    e.preventDefault()
    open()
  }
}

onMounted(() => {
  window.addEventListener('keydown', handleGlobalKeydown)
})

onBeforeUnmount(() => {
  window.removeEventListener('keydown', handleGlobalKeydown)
  if (searchTimer) clearTimeout(searchTimer)
})

defineExpose({ open, close })
</script>

<style scoped>
.global-search { display: flex; flex-direction: column; gap: 12px; }
.hint-block { padding: 30px 10px; text-align: center; }
.search-results { max-height: 60vh; overflow-y: auto; }
.result-section { margin-bottom: 12px; }
.section-title {
  font-size: 12px; font-weight: 600; color: var(--text-2, #6b7a99);
  padding: 4px 8px; text-transform: uppercase; letter-spacing: 0.5px;
}
.result-item {
  padding: 8px 10px; border-radius: 6px; cursor: pointer; transition: background 0.15s;
}
.result-item:hover, .result-item.active { background: var(--bg-2, #161d30); }
.item-no { font-weight: 500; font-family: monospace; }
</style>