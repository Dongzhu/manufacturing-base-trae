<script setup lang="ts">
/**
 * BOMConfigTemplates.vue - BOM 组态模板库（行业标准模板）
 *
 * v2.1 P2 增强：以卡片网格展示 10+ 行业标准模板
 * - 行业类型筛选
 * - 关键字搜索（名称 / 编码 / 描述 / 标签）
 * - 模板预览（查看物料项、公式、规则）
 * - 选择应用（emit select）
 */
import { ref, computed, onMounted } from 'vue'
import { NCard, NSpace, NTag, NButton, NInput, NSelect, NEmpty, NSpin, NModal, NDataTable } from 'naive-ui'
import { bomScopeAPI } from '@/api/bom-scope'

interface BOMConfigTemplate {
  id: string
  name: string
  code: string
  description?: string
  industry_type?: string
  scope?: string
  usage_count?: number
  tags?: string
  template_data?: any
}

const props = defineProps<{
  show: boolean
  productCode?: string
}>()

const emit = defineEmits<{
  (e: 'update:show', value: boolean): void
  (e: 'select', template: BOMConfigTemplate): void
}>()

const templates = ref<BOMConfigTemplate[]>([])
const loading = ref(false)
const loadError = ref<string | null>(null)
const searchKeyword = ref('')
const selectedIndustry = ref<string | null>(null)
const previewTpl = ref<BOMConfigTemplate | null>(null)

const industries = computed(() => {
  const set = new Set<string>()
  templates.value.forEach(t => {
    if (t.industry_type) set.add(t.industry_type)
  })
  return [
    { label: '全部行业', value: '', type: 'ignored' as const },
    ...Array.from(set).map(v => ({ label: v, value: v })),
  ]
})

const filteredTemplates = computed(() => {
  let list = templates.value
  if (selectedIndustry.value) {
    list = list.filter(t => t.industry_type === selectedIndustry.value)
  }
  if (searchKeyword.value.trim()) {
    const kw = searchKeyword.value.trim().toLowerCase()
    list = list.filter(t =>
      t.name?.toLowerCase().includes(kw) ||
      t.code?.toLowerCase().includes(kw) ||
      t.description?.toLowerCase().includes(kw) ||
      t.tags?.toLowerCase().includes(kw)
    )
  }
  return list
})

async function loadTemplates() {
  loading.value = true
  loadError.value = null
  try {
    const res: any = await bomScopeAPI.listConfigTemplates()
    const list = Array.isArray(res) ? res : (res?.items || [])
    templates.value = Array.isArray(list) ? list : []
  } catch (err: any) {
    console.error('[BOMConfigTemplates] 加载模板失败:', err)
    loadError.value = err?.message || '加载模板失败'
  } finally {
    loading.value = false
  }
}

function handleSelect(t: BOMConfigTemplate) {
  emit('select', t)
  emit('update:show', false)
}

function handlePreview(t: BOMConfigTemplate) {
  previewTpl.value = t
}

function handleClosePreview() {
  previewTpl.value = null
}

function handleClose() {
  emit('update:show', false)
}

onMounted(() => {
  if (props.show) loadTemplates()
})
</script>

<template>
  <NModal
    :show="show"
    preset="card"
    title="BOM 行业标准模板库"
    style="max-width: 980px"
    @update:show="handleClose"
  >
    <div class="bom-template-library">
      <p class="library-hint">
        当前产品：<code>{{ productCode || '未选择产品' }}</code>
        <span class="library-count">共 {{ filteredTemplates.length }} 个模板（已加载 {{ templates.length }}）</span>
      </p>

      <NSpace :size="12" class="filter-row" align="center">
        <NInput
          v-model:value="searchKeyword"
          placeholder="搜索名称/编码/描述/标签"
          clearable
          style="width: 240px"
        />
        <NSelect
          v-model:value="selectedIndustry"
          :options="industries"
          placeholder="按行业筛选"
          clearable
          style="width: 180px"
        />
        <NButton size="small" @click="loadTemplates" :loading="loading">刷新</NButton>
      </NSpace>

      <div v-if="loading" class="library-loading">
        <NSpin size="small" />
        <span>正在加载模板…</span>
      </div>
      <NEmpty v-else-if="filteredTemplates.length === 0" description="暂无匹配模板" style="margin-top: 24px" />
      <div v-else class="template-grid">
        <NCard
          v-for="t in filteredTemplates"
          :key="t.id"
          size="small"
          hoverable
          class="template-card-item"
        >
          <template #header>
            <NSpace align="center" :size="6">
              <span class="tpl-name">{{ t.name }}</span>
              <NTag size="tiny" :bordered="false" type="info">{{ t.industry_type || '通用' }}</NTag>
            </NSpace>
          </template>
          <template #header-extra>
            <code class="tpl-code">{{ t.code }}</code>
          </template>
          <p class="tpl-desc">{{ t.description || '暂无描述' }}</p>
          <div v-if="t.tags" class="tpl-tags">
            <NTag v-for="tag in t.tags.split(',')" :key="tag" size="tiny" :bordered="false" type="default">
              {{ tag.trim() }}
            </NTag>
          </div>
          <template #footer>
            <NSpace justify="end" :size="6">
              <NButton size="tiny" @click="handlePreview(t)">预览</NButton>
              <NButton size="tiny" type="primary" @click="handleSelect(t)">使用此模板</NButton>
            </NSpace>
          </template>
        </NCard>
      </div>
    </div>

    <template #footer>
      <NSpace justify="end">
        <NButton size="small" @click="handleClose">关闭</NButton>
      </NSpace>
    </template>
  </NModal>

  <!-- 预览弹窗 -->
  <NModal
    :show="!!previewTpl"
    preset="card"
    :title="`预览模板：${previewTpl?.name || ''}`"
    style="max-width: 720px"
    @update:show="handleClosePreview"
  >
    <div v-if="previewTpl" class="preview-content">
      <NSpace vertical :size="8">
        <div><strong>编码：</strong><code>{{ previewTpl.code }}</code></div>
        <div><strong>行业：</strong>{{ previewTpl.industry_type || '通用' }}</div>
        <div><strong>说明：</strong>{{ previewTpl.description }}</div>
        <div v-if="previewTpl.tags"><strong>标签：</strong>{{ previewTpl.tags }}</div>
        <div v-if="previewTpl.template_data?.items?.length">
          <strong>物料项（{{ previewTpl.template_data.items.length }} 条）：</strong>
          <div class="table-scroll table-scroll--auto" style="margin-top: 8px">
            <NDataTable
              :columns="[
                { title: '物料编码', key: 'material_code', minWidth: 120 },
                { title: '名称', key: 'name', minWidth: 140 },
                { title: '数量', key: 'quantity', width: 80 },
                { title: '单位', key: 'unit', width: 60 },
              ]"
              :data="previewTpl.template_data.items"
              :scroll-x="480"
              size="small"
              :bordered="false"
              :max-height="240"
              :pagination="false"
            />
          </div>
        </div>
      </NSpace>
    </div>
  </NModal>
</template>

<style scoped>
.bom-template-library {
  display: flex;
  flex-direction: column;
  gap: 12px;
}

.library-hint {
  font-size: 13px;
  color: var(--text-secondary);
  margin: 0;
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.library-count {
  font-size: 12px;
  color: var(--text-tertiary);
}

.filter-row {
  padding: 8px 0;
  border-bottom: 1px solid var(--glass-border);
}

.library-loading {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 24px;
  font-size: 13px;
  color: var(--text-secondary);
}

.template-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(280px, 1fr));
  gap: 12px;
  max-height: 480px;
  overflow-y: auto;
  padding: 4px;
}

.template-card-item {
  transition: all 0.2s ease;
}

.tpl-name {
  font-weight: 600;
  font-size: 14px;
}

.tpl-code {
  font-size: 11px;
  color: var(--text-tertiary);
  background: rgba(255, 255, 255, 0.05);
  padding: 1px 6px;
  border-radius: 3px;
}

.tpl-desc {
  font-size: 12px;
  color: var(--text-secondary);
  line-height: 1.5;
  margin: 0 0 8px 0;
  min-height: 36px;
}

.tpl-tags {
  display: flex;
  flex-wrap: wrap;
  gap: 4px;
  margin-bottom: 8px;
}

.preview-content {
  font-size: 13px;
}
</style>
