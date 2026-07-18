<script setup lang="ts">
/**
 * ReportTemplateGallery - 报告模板(报告模板)预置画廊
 *
 * 作用: 在"新建模板"对话框中",以卡片网格形式展示系统预置的报告模板,
 *       用户点击「使用此模板」即可一键将该模板的内容/样式填充到编辑器。
 *       解决"新建模板从空白开始、用户需手动复制 HTML"的痛点。
 *
 * 数据来源:
 *   - 后端 `GET /api/v1/templates?status=active` 返回的 active 模板(预置 + 用户发布)
 *   - 前端 `frontend-vue/src/config/reportTemplates.ts` 的 5 主题样式
 *   - 此处只对"系统预置"模板进行展示(category=report 且 is_default=true 视为预置)
 *
 * 与 PresetTemplateGallery(检验模板) 的区别:
 *   - PresetTemplateGallery 面向 quality_templates(质量检验模板)
 *   - 本组件面向 custom_templates(通用报告模板)中的 report 分类
 */
import { ref, computed, onMounted } from 'vue'
import {
  NCard,
  NButton,
  NTag,
  NInput,
  NSelect,
  NGrid,
  NGridItem,
  NSkeleton,
  NEmpty,
  NPopover,
  useMessage,
  NIcon,
} from 'naive-ui'
import { Search, FileText, ShoppingCart, Truck, ClipboardCheck, Sparkles } from '@lucide/vue'
import { listCustomTemplates } from '@/api/templates'

/** 画廊使用的模板类型（扩展了预置模板字段，兼容自定义模板返回格式） */
interface GalleryTemplate {
  id: string
  name?: string
  template_name?: string
  entity_type: string
  layout_config?: string
  description?: string
  created_at: string
  updated_at: string
  template_code?: string
  category?: string
  tags?: string
  content?: string
  is_default?: boolean
  version?: number
  template_type?: string
  status?: string
}

const props = defineProps<{
  /** 强制只显示预置模板(默认 true);置 false 时显示全部 active 模板 */
  presetOnly?: boolean
}>()

const emit = defineEmits<{
  /** 用户选择使用某个预置模板 - 父组件用其 content 填充编辑器 */
  select: [template: GalleryTemplate]
}>()

const message = useMessage()

const loading = ref(false)
const templates = ref<GalleryTemplate[]>([])
const search = ref('')
const filterEntity = ref<string | null>(null)
const hovered = ref<string | null>(null)

/** 预置模板(系统内置 / 默认)的判断:category=report 且 is_default=true */
const isPreset = (t: GalleryTemplate) => t.is_default === true && t.category === 'report'

/** 实体类型 → 业务图标/名称映射 */
const entityMeta: Record<string, { name: string; color: string; icon: any }> = {
  quality_report: { name: '质检报告', color: '#00B42A', icon: ClipboardCheck },
  purchase_order: { name: '采购报告', color: '#165DFF', icon: ShoppingCart },
  shipment: { name: '发货报告', color: '#722ED1', icon: Truck },
  acceptance_report: { name: '验收报告', color: '#0FC6C2', icon: FileText },
}

/** 实体类型 → 主题色 hex (从 db_templates.go 复制,保证前后端视觉一致) */
const entityAccent: Record<string, string> = {
  quality_report: '#165DFF',
  purchase_order: '#00B42A',
  shipment: '#722ED1',
  acceptance_report: '#0FC6C2',
}

/** 主题色样例 - 来自 config/reportTemplates.ts 的 5 主题(用于"主题色样式"卡) */
const themePresets = [
  { id: 'theme-blue', name: '蓝商务', accent: '#165DFF', desc: '默认商务风'},
  { id: 'theme-green', name: '绿质检', accent: '#00B42A', desc: '质检场景'},
  { id: 'theme-orange', name: '橙警示', accent: '#FF9A2E', desc: '高亮提醒'},
  { id: 'theme-purple', name: '紫高端', accent: '#722ED1', desc: '商务高端'},
  { id: 'theme-dark', name: '暗色科技', accent: '#165DFF', desc: '深色背景', dark: true },
]

const filtered = computed(() => {
  let list = templates.value
  if (props.presetOnly !== false) {
    list = list.filter(isPreset)
  }
  if (filterEntity.value) {
    list = list.filter(t => t.entity_type === filterEntity.value)
  }
  if (search.value.trim()) {
    const kw = search.value.trim().toLowerCase()
    list = list.filter(t =>
      (t.template_name || t.name || '').toLowerCase().includes(kw) ||
      (t.template_code || '').toLowerCase().includes(kw) ||
      (t.description || '').toLowerCase().includes(kw) ||
      (t.tags || '').toLowerCase().includes(kw),
    )
  }
  return list
})

const entityFilterOptions = computed(() => {
  const set = new Set<string>(templates.value.map(t => t.entity_type))
  return Array.from(set).map(k => ({ label: entityMeta[k]?.name || k, value: k }))
})

async function load() {
  loading.value = true
  try {
    const res = await listCustomTemplates({ status: 'active', page_size: 100 } as any)
    const items = (Array.isArray(res) ? res : (res as any).items || []) as GalleryTemplate[]
    templates.value = items
  } catch (e) {
    message.error('加载预置模板失败: ' + (e instanceof Error ? e.message : '未知错误'))
    templates.value = []
  } finally {
    loading.value = false
  }
}

function onPick(t: GalleryTemplate) {
  emit('select', t)
  message.success(`已载入「${t.template_name}」,可在编辑器中继续修改`)
}

function onPickTheme(theme: typeof themePresets[number]) {
  // 主题色样例不直接对应某条预置模板,而是给一份精简的"主题色 + 基本骨架"HTML。
  // 用户可以基于此修改,比完全从空白起步更友好。
  const accent = theme.accent
const bodyBg = theme.dark ? '#101418' : '#fff'
const textColor = theme.dark ? '#E5EAF3' : '#1d2129'
  const html = `<!DOCTYPE html><html lang="zh-CN"><head><meta charset="utf-8"><title>${theme.name}主题报告</title>
<style>
*,*::before,*::after{box-sizing:border-box}
body{font-family:"Microsoft YaHei","PingFang SC",sans-serif;margin:0;padding:32px 40px;color:${textColor};background:#f2f3f5;line-height:1.6;font-size:14px}
.page{max-width: 880px;margin:0 auto;background:${bodyBg};border-radius:12px;box-shadow:0 4px 24px rgba(0,0,0,.06);overflow:hidden}
.header{padding:28px 32px 20px;border-bottom:3px solid ${accent};background:linear-gradient(135deg,${accent}08 0%,transparent 60%)}
.brand h1{margin:0;font-size:22px;font-weight:700;color:${accent}}
.content{padding:24px 32px 32px}
.meta{display:grid;grid-template-columns:repeat(2,minmax(0,1fr));gap:10px}
.meta-item{border:1px solid ${theme.dark ? '#2A323D' : '#e5e6eb'};border-radius:8px;padding:12px 14px}
.meta-item .label{font-size:12px;opacity:.6;margin-bottom:4px}
.data-table{width:100%;border-collapse:collapse;font-size:13px}
.data-table th,.data-table td{border:1px solid ${theme.dark ? '#2A323D' : '#e5e6eb'};padding:10px 12px;text-align:left}
.data-table th{background:${theme.dark ? '#1c2127' : '#f2f3f5'}}
.footer{padding:16px 32px;border-top:1px solid ${theme.dark ? '#2A323D' : '#e5e6eb'};font-size:12px;opacity:.6;display:flex;justify-content:space-between}
</style></head><body>
<div class="page">
  <div class="header"><div class="brand"><h1>{{.DocTitle}}</h1></div></div>
  <div class="content">
    <div class="meta">
      <div class="meta-item"><div class="label">单号</div><div class="value">{{.DocNo}}</div></div>
      <div class="meta-item"><div class="label">日期</div><div class="value">{{.Date}}</div></div>
    </div>
    <h3 style="margin-top:24px;font-size:15px;border-left:3px solid ${accent};padding-left:10px">明细</h3>
    <table class="data-table"><thead><tr><th>项目</th><th>内容</th></tr></thead>
      <tbody>{{range .Items}}<tr><td>{{.Key}}</td><td>{{.Value}}</td></tr>{{end}}</tbody>
    </table>
  </div>
  <div class="footer"><span>智造全链路管控系统</span><span>${theme.name}主题</span></div>
</div>
</body></html>`

  emit('select', {
    id: `theme-${theme.id}`,
    template_code: `RPT-THEME-${theme.id.toUpperCase()}`,
    template_name: `${theme.name}主题报告`,
    description: `${theme.desc}主题样例,基于此修改可快速得到${theme.name}风格的报告`,
    entity_type: 'custom',
    category: 'custom',
    tags: `${theme.name},主题,样例`,
    template_type: 'html',
    content: html,
    is_default: false,
    version: 1,
    status: 'draft',
    created_at: new Date().toISOString(),
    updated_at: new Date().toISOString(),
    name: `${theme.name}主题报告`,
    layout_config: html,
  } as GalleryTemplate)
  message.success(`已载入「${theme.name}」主题样例`)
}

onMounted(load)

defineExpose({ load })
</script>

<template>
  <div class="gallery">
    <!-- 筛选 / 搜索 -->
    <div class="gallery-toolbar">
      <NInput v-model:value="search" placeholder="搜索预置模板名称/编码/描述/标签" clearable style="width: 280px">
        <template #prefix>
          <NIcon :component="Search" />
        </template>
      </NInput>
      <NSelect v-model:value="filterEntity" placeholder="按业务类型筛选" :options="entityFilterOptions"
        clearable style="width: 200px"
      />
      <NButton size="small" @click="load">刷新</NButton>
    </div>

    <!-- 主题色样例区(放最前,引导用户先选主题) -->
    <div class="theme-row">
      <div class="row-title">
        <NIcon :component="Sparkles" style="color:#FFB300" />
        <span>主题色样例（5 套开箱即用）</span>
        <small>点击即可载入该主题的 HTML 骨架</small>
      </div>
      <div class="theme-grid">
        <div v-for="t in themePresets" :key="t.id"
class="theme-card" :class="{ 'is-dark': t.dark }"
          :style="{ '--accent': t.accent }"
          @click="onPickTheme(t)"
        >
          <div class="theme-bar" :style="{ background: t.accent }"></div>
          <div class="theme-info">
            <div class="theme-name">{{ t.name }}</div>
            <div class="theme-desc">{{ t.desc }}</div>
          </div>
        </div>
      </div>
    </div>

    <!-- 业务预置模板区(从后端 custom_templates 加载) -->
    <div class="preset-row">
      <div class="row-title">
        <NIcon :component="FileText" style="color:#38bdf8" />
        <span>业务预置模板（{{ filtered.length }} 个）</span>
        <small>开箱即用,点击载入到编辑器后再修改</small>
      </div>
      <NSkeleton v-if="loading" text :repeat="3" style="margin-top:8px" />
      <NEmpty v-else-if="!filtered.length" description="未找到匹配的预置模板" style="margin-top:24px" />
      <NGrid v-else :cols="3" :x-gap="12" :y-gap="12" responsive="screen" :item-responsive="true">
        <NGridItem v-for="t in filtered" :key="t.id" span="1 m:1 l:1">
          <NCard
            hoverable
class="preset-card" :class="{ 'is-hovered': hovered === t.id }"
            :bordered="true"
            @mouseenter="hovered = t.id"
            @mouseleave="hovered = null"
          >
            <div class="preset-head" :style="{ borderColor: entityAccent[t.entity_type] || '#165DFF' }">
              <div class="preset-icon" :style="{ color: entityAccent[t.entity_type] || '#165DFF', background: (entityAccent[t.entity_type] || '#165DFF') + '14' }">
                <NIcon :component="entityMeta[t.entity_type]?.icon || FileText" :size="20" />
              </div>
              <div class="preset-titles">
                <div class="preset-name">{{ t.template_name }}</div>
                <code class="preset-code">{{ t.template_code }}</code>
              </div>
            </div>
            <div class="preset-desc">{{ t.description || '系统预置模板，点击「使用此模板」开始编辑。'}}</div>
            <div class="preset-tags">
              <NTag v-for="tag in (t.tags || '').split(',').filter(Boolean).slice(0, 4)" :key="tag"
                size="tiny" round :bordered="false"
              >
                {{ tag }}
              </NTag>
            </div>
            <div class="preset-meta">
              <span class="meta-item">业务: {{ entityMeta[t.entity_type]?.name || t.entity_type }}</span>
              <span class="meta-item">v{{ t.version }}</span>
            </div>
            <NPopover trigger="hover" placement="top">
              <template #trigger>
                <NButton type="primary" size="small" block @click="onPick(t)">
                  使用此模板
                </NButton>
              </template>
              点击后将模板内容载入到编辑器,可继续修改或保存
            </NPopover>
          </NCard>
        </NGridItem>
      </NGrid>
    </div>
  </div>
</template>

<style scoped>
.gallery { display: flex; flex-direction: column; gap: 16px; }
.gallery-toolbar { display: flex; gap: 12px; align-items: center; flex-wrap: wrap; }
.row-title { display: flex; align-items: center; gap: 8px; margin: 8px 0 4px; font-size: 14px; font-weight: 600; color: #e2e8f0; }
.row-title small { color: #94a3b8; font-weight: normal; font-size: 12px; }

/* 主题色样例 */
.theme-grid { display: grid; grid-template-columns: repeat(5, 1fr); gap: 10px; margin-top: 8px; }
.theme-card {
  display: flex; align-items: center; gap: 12px;
  background: #1e293b; border: 1px solid #334155; border-radius: 8px;
  padding: 10px 12px; cursor: pointer; transition: all .2s;
  position: relative; overflow: hidden;
}
.theme-card:hover { transform: translateY(-2px); border-color: var(--accent); box-shadow: 0 6px 18px rgba(0,0,0,.2); }
.theme-card.is-dark { background: #0f172a; }
.theme-bar { width: 4px; height: 36px; border-radius: 2px; flex-shrink: 0; }
.theme-name { font-size: 13px; font-weight: 600; color: #e2e8f0; }
.theme-desc { font-size: 11px; color: #94a3b8; margin-top: 2px; }

/* 预置模板卡片 */
.preset-card { background: #1e293b !important; border: 1px solid #334155; transition: all .2s; }
.preset-card.is-hovered { border-color: #38bdf8; box-shadow: 0 4px 16px rgba(56,189,248,.12); }
.preset-head { display: flex; align-items: center; gap: 10px; padding-bottom: 8px; margin-bottom: 8px; border-bottom: 1px solid; }
.preset-icon { width: 36px; height: 36px; border-radius: 8px; display: flex; align-items: center; justify-content: center; }
.preset-name { font-size: 14px; font-weight: 600; color: #e2e8f0; }
.preset-code { font-size: 11px; color: #94a3b8; font-family: monospace; }
.preset-desc { font-size: 12px; color: #94a3b8; line-height: 1.5; min-height: 36px; margin-bottom: 8px; }
.preset-tags { display: flex; gap: 4px; flex-wrap: wrap; margin-bottom: 8px; }
.preset-meta { display: flex; gap: 8px; font-size: 11px; color: #64748b; margin-bottom: 8px; }
.preset-meta .meta-item { background: #0f172a; padding: 2px 6px; border-radius: 4px; }
</style>
