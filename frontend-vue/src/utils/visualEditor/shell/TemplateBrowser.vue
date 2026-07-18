<script setup lang="ts">
/**
 * shell/TemplateBrowser.vue
 *
 * 模板库浏览/搜索/应用。
 * 用法：
 *   <TemplateBrowser v-model:open="show" @apply="(tpl) => loadTemplate(tpl)" />
 */
import { computed, ref } from 'vue'
import { templateRegistry, type Template } from '../core/templates'
import { themes } from '../core/themes'

defineProps<{
  open: boolean
}>()
const emit = defineEmits<{
  'update:open': [v: boolean]
  apply: [template: Template]
}>()

const search = ref('')
const activeCategory = ref<Template['meta']['category'] | 'all'>('all')

const categories: { value: Template['meta']['category'] | 'all'; label: string; icon: string }[] = [
  { value: 'all', label: '全部', icon: '📚'},
  { value: 'pdf-report', label: 'PDF 报告', icon: '📄'},
  { value: 'word-document', label: 'Word 文档', icon: '📝'},
  { value: 'spreadsheet', label: '表格 / 电子报表', icon: '📊'},
  { value: 'web3', label: 'Web 3.0 现代网页', icon: '🌐'},
  { value: 'web4', label: 'Web 4.0 / AI 产品', icon: '🤖'},
]

const templates = computed(() => {
  let list = templateRegistry.getAll()
  if (activeCategory.value !== 'all') {
    list = list.filter((t) => t.meta.category === activeCategory.value)
  }
  if (search.value.trim()) {
    const q = search.value.toLowerCase()
    list = list.filter((t) =>
      t.meta.title.toLowerCase().includes(q) ||
      t.meta.description.toLowerCase().includes(q) ||
      t.meta.tags.some((t2) => t2.toLowerCase().includes(q)),
    )
  }
  return list
})

function applyTemplate(tpl: Template) {
  emit('apply', tpl)
  emit('update:open', false)
}

const themeColor = (id?: string) => {
  const t = themes.find((x) => x.id === id) || themes[0]
  return t.colors.primary
}

const themeLabel = (id?: string) => themes.find((x) => x.id === id)?.name || '经典蓝'
</script>

<template>
  <div v-if="open" class="tpl-modal-overlay" @click.self="emit('update:open', false)">
    <div class="tpl-modal">
      <div class="tpl-header">
        <div class="tpl-title">📚 模板库</div>
        <div class="tpl-search">
          <input v-model="search" placeholder="搜索模板标题、描述、标签..." />
        </div>
        <button class="tpl-close" @click="emit('update:open', false)">✕</button>
      </div>

      <div class="tpl-body">
        <aside class="tpl-categories">
          <button v-for="cat in categories" :key="cat.value"
class="tpl-cat" :class="{ active: activeCategory === cat.value }"
            @click="activeCategory = cat.value"
          >
            <span class="tpl-cat-icon">{{ cat.icon }}</span>
            <span class="tpl-cat-label">{{ cat.label }}</span>
          </button>
          <div class="tpl-hint">
            <div>💡 小提示</div>
            <p>应用模板后，可在 <b>变量</b> 面板替换模板中的 <code v-text="'{{company}}'"></code> 等占位符，并随时通过 <b>导出</b> 菜单生成 PDF / Word / Excel / HTML。</p>
          </div>
        </aside>

        <section class="tpl-grid">
          <article v-for="tpl in templates" :key="tpl.meta.id"
class="tpl-card" :style="{ ['--accent' as any]: themeColor(tpl.meta.themeId) }"
          >
            <div class="tpl-card-head">
              <span class="tpl-icon">{{ tpl.meta.icon }}</span>
              <div class="tpl-name">{{ tpl.meta.title }}</div>
              <span class="tpl-theme-dot" :style="{ background: themeColor(tpl.meta.themeId) }" :title="'主题：' + themeLabel(tpl.meta.themeId)"></span>
            </div>
            <p class="tpl-desc">{{ tpl.meta.description }}</p>
            <div class="tpl-tags">
              <span v-for="tag in tpl.meta.tags" :key="tag" class="tpl-tag">{{ tag }}</span>
            </div>
            <button class="tpl-apply" @click="applyTemplate(tpl)">应用此模板 →</button>
          </article>

          <div v-if="!templates.length" class="tpl-empty">未找到符合条件的模板</div>
        </section>
      </div>
    </div>
  </div>
</template>

<style scoped>
.tpl-modal-overlay {
  position: fixed;
  inset: 0;
  background: rgba(15, 23, 42, 0.5);
  z-index: 1000;
  display: flex;
  align-items: center;
  justify-content: center;
  backdrop-filter: blur(6px);
}

.tpl-modal {
  width: min(960px, 92vw);
  height: min(640px, 86vh);
  background: #fff;
  border-radius: 12px;
  box-shadow: 0 24px 64px rgba(15, 23, 42, 0.3);
  display: flex;
  flex-direction: column;
  overflow: hidden;
}

.tpl-header {
  display: flex;
  align-items: center;
  gap: 16px;
  padding: 16px 20px;
  border-bottom: 1px solid #e2e8f0;
  background: #f8fafc;
}
.tpl-title { font-size: 18px; font-weight: 700; color: #0f172a; }
.tpl-search { flex: 1; }
.tpl-search input {
  width: 100%; padding: 8px 12px; border-radius: 6px;
  border: 1px solid #cbd5e1; font-size: 13px;
  outline: none;
}
.tpl-search input:focus { border-color: #1e40af; background: #fff; }
.tpl-close {
  border: none; background: transparent; color: #64748b;
  font-size: 18px; cursor: pointer; padding: 4px 8px;
}
.tpl-close:hover { color: #1e40af; }

.tpl-body { display: flex; flex: 1; min-height: 0; }

.tpl-categories {
  width: 200px;
  border-right: 1px solid #e2e8f0;
  padding: 12px;
  background: #f8fafc;
  overflow-y: auto;
}
.tpl-cat {
  display: flex;
  align-items: center;
  gap: 8px;
  width: 100%;
  padding: 10px 12px;
  border: 1px solid transparent;
  border-radius: 6px;
  background: #fff;
  color: #334155;
  font-size: 13px;
  cursor: pointer;
  text-align: left;
  margin-bottom: 4px;
  transition: all 0.12s;
}
.tpl-cat:hover { background: #eff6ff; border-color: #bfdbfe; color: #1e40af; }
.tpl-cat.active { background: #1e40af; color: #fff; border-color: #1e40af; }
.tpl-cat-icon { font-size: 16px; }

.tpl-hint {
  margin-top: 24px; padding: 12px; border-radius: 8px;
  background: #fffbeb; color: #92400e; font-size: 12px; line-height: 1.6;
}
.tpl-hint > div { font-weight: 700; margin-bottom: 4px; color: #b45309; }

.tpl-grid {
  flex: 1;
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(220px, 1fr));
  gap: 12px;
  padding: 16px;
  overflow-y: auto;
  align-content: start;
}

.tpl-card {
  border: 1px solid #e2e8f0;
  border-top: 4px solid var(--accent, #1e40af);
  border-radius: 10px;
  padding: 14px;
  background: #fff;
  display: flex;
  flex-direction: column;
  gap: 8px;
  transition: transform 0.15s, box-shadow 0.15s;
}
.tpl-card:hover {
  transform: translateY(-2px);
  box-shadow: 0 8px 24px rgba(30, 64, 175, 0.1);
}
.tpl-card-head {
  display: flex; align-items: center; gap: 8px;
}
.tpl-icon {
  width: 32px; height: 32px; display: flex; align-items: center; justify-content: center;
  background: color-mix(in srgb, var(--accent) 12%, #fff);
  border-radius: 6px; font-size: 18px;
}
.tpl-name { font-weight: 700; color: #0f172a; font-size: 14px; flex: 1; }
.tpl-theme-dot {
  width: 10px; height: 10px; border-radius: 999px;
}
.tpl-desc {
  color: #475569; font-size: 12px; line-height: 1.55;
  margin: 0;
}
.tpl-tags { display: flex; flex-wrap: wrap; gap: 4px; margin-top: 4px; }
.tpl-tag {
  font-size: 11px; color: #475569;
  background: #f1f5f9; padding: 2px 8px; border-radius: 999px;
}
.tpl-apply {
  margin-top: auto;
  padding: 8px 12px; border-radius: 6px;
  border: 1px solid color-mix(in srgb, var(--accent) 70%, #000);
  background: #fff; color: var(--accent, #1e40af);
  cursor: pointer; font-size: 12px; font-weight: 600;
  transition: background 0.12s, color 0.12s;
}
.tpl-apply:hover { background: var(--accent, #1e40af); color: #fff; }

.tpl-empty {
  grid-column: 1 / -1;
  text-align: center; color: #94a3b8; padding: 60px 0;
  font-size: 13px;
}
</style>
