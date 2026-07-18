<script setup lang="ts">
/**
 * TemplateSelector.vue
 *
 * 布局模板选择器：展示 30+ 种预定义布局模板，支持预览和一键应用。
 * 按分类展示：基础布局、比例拆分、网格、标签页、自由、报告、仪表盘
 */
import { ref, computed } from 'vue'
import { NModal, NEmpty } from 'naive-ui'
import {
  LAYOUT_TEMPLATES,
  getTemplatesByCategory,
  getAllTemplateCategories,
  type LayoutTemplate,
  type LayoutTemplateType,
} from '@/utils/visualEditor/layout'

const props = withDefaults(
  defineProps<{
    /** 当前选中的模板类型 */
    activeTemplate?: LayoutTemplateType | null
    /** 是否显示为模态框 */
    modal?: boolean
  }>(),
  {
    activeTemplate: null,
    modal: false,
  },
)

const emit = defineEmits<{
  'select': [template: LayoutTemplate]
  'close': []
}>()

const showModal = ref(props.modal)
const searchText = ref('')
const activeCategory = ref<string>('basic')

const categories = computed(() => getAllTemplateCategories())

const filteredTemplates = computed(() => {
  const templates = activeCategory.value
    ? getTemplatesByCategory(activeCategory.value as LayoutTemplate['category'])
    : LAYOUT_TEMPLATES

  if (!searchText.value) return templates

  const q = searchText.value.toLowerCase()
  return templates.filter(
    (t) =>
      t.name.toLowerCase().includes(q) ||
      t.description.toLowerCase().includes(q) ||
      t.type.toLowerCase().includes(q),
  )
})

function selectTemplate(tpl: LayoutTemplate) {
  emit('select', tpl)
  if (props.modal) {
    showModal.value = false
  }
}

function close() {
  showModal.value = false
  emit('close')
}

// 生成模板预览的 grid-area 示意
function getTemplatePreviewStyle(tpl: LayoutTemplate): string {
  if (tpl.gridTemplateAreas) {
    const lines = tpl.gridTemplateAreas.split('"').filter((s: string) => s.trim())
    return lines.join(' | ')
  }
  if (tpl.gridTemplateColumns) {
    return `cols: ${tpl.gridTemplateColumns}`
  }
  if (tpl.direction === 'row') return '→ row'
  if (tpl.direction === 'column') return '↓ col'
  if (tpl.direction === 'grid') return '⊞ grid'
  if (tpl.direction === 'absolute') return '◈ free'
  if (tpl.direction === 'tabs') return '▤ tabs'
  return ''}
</script>

<template>
  <!-- 内嵌模式 -->
  <div v-if="!modal" class="template-selector">
    <!-- 分类标签 -->
    <div class="template-categories">
      <button v-for="cat in categories" :key="cat.key"
class="category-btn" :class="{ active: activeCategory === cat.key }"
        @click="activeCategory = cat.key"
      >
        <span class="category-icon">{{ cat.icon }}</span>
        <span class="category-name">{{ cat.name }}</span>
        <span class="category-count">{{ getTemplatesByCategory(cat.key as LayoutTemplate['category']).length }}</span>
      </button>
    </div>

    <!-- 搜索 -->
    <div class="template-search">
      <input
        v-model="searchText"
        type="text"
        class="search-input"
        placeholder="搜索模板..."
      />
    </div>

    <!-- 模板网格 -->
    <div class="template-grid">
      <div v-for="tpl in filteredTemplates" :key="tpl.type"
class="template-card" :class="{ active: activeTemplate === tpl.type }"
        @click="selectTemplate(tpl)"
      >
        <div class="template-preview">
          <div class="preview-icon">{{ tpl.icon }}</div>
          <div class="preview-areas">{{ getTemplatePreviewStyle(tpl) }}</div>
        </div>
        <div class="template-info">
          <div class="template-name">{{ tpl.name }}</div>
          <div class="template-desc">{{ tpl.description }}</div>
        </div>
        <div class="template-tags">
          <span class="tag tag-{{ tpl.category }}">{{ tpl.category }}</span>
          <span class="tag tag-areas">{{ tpl.areas.length }}区</span>
        </div>
      </div>
    </div>

    <div v-if="!filteredTemplates.length" class="empty-state">
      <NEmpty description="没有匹配的模板" />
    </div>
  </div>

  <!-- 模态框模式 -->
  <NModal v-else :show="showModal"
    title="选择布局模板"
    preset="card" style="width:90vw; max-width: 900px"
    @close="close"
  >
    <div class="template-selector">
      <!-- 分类标签 -->
      <div class="template-categories">
        <button v-for="cat in categories" :key="cat.key"
class="category-btn" :class="{ active: activeCategory === cat.key }"
          @click="activeCategory = cat.key"
        >
          <span class="category-icon">{{ cat.icon }}</span>
          <span class="category-name">{{ cat.name }}</span>
        </button>
      </div>

      <!-- 模板网格 -->
      <div class="template-grid" style="max-height: 60vh; overflow-y: auto">
        <div v-for="tpl in filteredTemplates" :key="tpl.type"
class="template-card" :class="{ active: activeTemplate === tpl.type }"
          @click="selectTemplate(tpl)"
        >
          <div class="template-preview">
            <div class="preview-icon">{{ tpl.icon }}</div>
            <div class="preview-areas">{{ getTemplatePreviewStyle(tpl) }}</div>
          </div>
          <div class="template-info">
            <div class="template-name">{{ tpl.name }}</div>
            <div class="template-desc">{{ tpl.description }}</div>
          </div>
          <div class="template-tags">
            <span class="tag tag-{{ tpl.category }}">{{ tpl.category }}</span>
            <span class="tag tag-areas">{{ tpl.areas.length }}区</span>
          </div>
        </div>
      </div>
    </div>
  </NModal>
</template>

<style scoped>
.template-selector {
  display: flex;
  flex-direction: column;
  gap: 12px;
}

.template-categories {
  display: flex;
  gap: 6px;
  flex-wrap: wrap;
  padding-bottom: 8px;
  border-bottom: 1px solid rgba(148, 163, 184, 0.2);
}

.category-btn {
  display: flex;
  align-items: center;
  gap: 6px;
  padding: 6px 14px;
  border: 1px solid rgba(148, 163, 184, 0.2);
  border-radius: 20px;
  background: transparent;
  color: var(--text-secondary, #94a3b8);
  font-size: 13px;
  cursor: pointer;
  transition: all 0.2s;
}

.category-btn:hover {
  border-color: #165DFF;
  color: #165DFF;
  background: rgba(22, 93, 255, 0.06);
}

.category-btn.active {
  border-color: #165DFF;
  color: #fff;
  background: #165DFF;
}

.category-icon { font-size: 14px; }
.category-count {
  font-size: 11px;
  opacity: 0.6;
  background: rgba(148, 163, 184, 0.2);
  border-radius: 10px;
  padding: 0 6px;
}

.template-search {
  margin-bottom: 4px;
}

.search-input {
  width: 100%;
  padding: 8px 12px;
  border: 1px solid rgba(148, 163, 184, 0.2);
  border-radius: 8px;
  background: rgba(15, 23, 42, 0.3);
  color: var(--text-primary, #e2e8f0);
  font-size: 13px;
  outline: none;
  transition: border-color 0.2s;
  box-sizing: border-box;
}

.search-input:focus {
  border-color: #165DFF;
}

.search-input::placeholder {
  color: #64748b;
}

.template-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(200px, 1fr));
  gap: 10px;
}

.template-card {
  position: relative;
  display: flex;
  flex-direction: column;
  border: 1px solid rgba(148, 163, 184, 0.15);
  border-radius: 10px;
  padding: 12px;
  background: rgba(15, 23, 42, 0.2);
  cursor: pointer;
  transition: all 0.2s;
  overflow: hidden;
}

.template-card:hover {
  border-color: #165DFF;
  background: rgba(15, 23, 42, 0.4);
  transform: translateY(-2px);
  box-shadow: 0 4px 12px rgba(22, 93, 255, 0.15);
}

.template-card.active {
  border-color: #165DFF;
  background: rgba(22, 93, 255, 0.08);
  box-shadow: 0 0 0 2px rgba(22, 93, 255, 0.3);
}

.template-preview {
  display: flex;
  flex-direction: column;
  align-items: center;
  padding: 16px 8px;
  background: rgba(255, 255, 255, 0.03);
  border-radius: 6px;
  margin-bottom: 8px;
}

.preview-icon {
  font-size: 28px;
  line-height: 1;
  margin-bottom: 4px;
}

.preview-areas {
  font-size: 10px;
  color: #64748b;
  text-align: center;
  font-family: 'Courier New', monospace;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
  max-width: 100%;
}

.template-info {
  flex: 1;
  margin-bottom: 6px;
}

.template-name {
  font-size: 13px;
  font-weight: 600;
  color: var(--text-primary, #e2e8f0);
  margin-bottom: 2px;
}

.template-desc {
  font-size: 11px;
  color: #64748b;
  line-height: 1.4;
  display: -webkit-box;
  -webkit-line-clamp: 2;
  -webkit-box-orient: vertical;
  overflow: hidden;
}

.template-tags {
  display: flex;
  gap: 4px;
}

.tag {
  font-size: 10px;
  padding: 2px 6px;
  border-radius: 4px;
  background: rgba(148, 163, 184, 0.15);
  color: #94a3b8;
}

.tag-basic { background: rgba(22, 93, 255, 0.15); color: #165DFF; }
.tag-split { background: rgba(255, 125, 0, 0.15); color: #FF7D00; }
.tag-grid { background: rgba(15, 198, 194, 0.15); color: #0FC6C2; }
.tag-tabs { background: rgba(114, 46, 209, 0.15); color: #722ED1; }
.tag-free { background: rgba(89, 95, 233, 0.15); color: #5B5FE9; }
.tag-report { background: rgba(0, 180, 42, 0.15); color: #00B42A; }
.tag-dashboard { background: rgba(52, 145, 250, 0.15); color: #3491FA; }
.tag-areas { background: rgba(148, 163, 184, 0.15); color: #94a3b8; }

.empty-state {
  display: flex;
  justify-content: center;
  padding: 40px 0;
}
</style>