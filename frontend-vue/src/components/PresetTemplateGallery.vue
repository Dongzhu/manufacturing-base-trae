<script setup lang="ts">
/**
 * PresetTemplateGallery - 预置检验模板库组件
 *
 * 以卡片网格形式展示系统预置的成品检验模板，支持的 *  - 按检验类型（IQC/IPQC/FQC/OQC）筛选 *  - 关键字搜索（名称 / 编码 / 描述价 *  - 点击卡片选择模板（用于基于预置模板创建自定义模板变 *  - 克隆、预览操作 *
 * 配色说明（与项目暗色主题一致） *  - IQC 来料检验：绿色
 *  - IPQC 过程检验：蓝色
 *  - FQC 成品终检：橙色 *  - OQC 出货检验：紫色
 */
import { ref, computed } from 'vue'
import {
  NButton,
  NButtonGroup,
  NInput,
  NTag,
  NSpace,
  NGrid,
  NGridItem,
  NSkeleton,
} from 'naive-ui'
import { Search } from '@lucide/vue'
import { parseSchema, type QualityTemplate } from '@/api/quality'
import EmptyHint from '@/components/EmptyHint.vue'
import { useBreakpoints } from '@/composables/useBreakpoints'

/** 预置模板扩展类型（含 description/tags 等 UI 展示字段） */
interface PresetTemplate extends QualityTemplate {
  description?: string
  tags?: string
}

const props = defineProps<{
  /** 预置模板列表 */
  templates: PresetTemplate[]
  /** 加载状态*/
  loading: boolean
}>()

const emit = defineEmits<{
  /** 选择模板（点击卡片/ 点击「选择使用」） */
  select: [template: PresetTemplate]
  /** 克隆模板 */
  clone: [template: PresetTemplate]
  /** 预览模板 */
  preview: [template: PresetTemplate]
}>()

const { columns } = useBreakpoints()
/** 卡片网格列数：移动端 1 列，平板 2 列，桌面 3 列，宽屏 4 */
const gridCols = computed(() => columns.value)

/** 当前选中的检验类型筛选（'all' 表示全部分*/
const activeType = ref<string>('all')
/** 搜索关键字*/
const searchKeyword = ref('')

/** 检验类型元信息：中文标准+ 主题色+ NTag 配色 */
interface TypeMeta {
  /** 中文标签 */
  label: string
  /** 主题色（用于卡片左边框/ 悬浮发光纤*/
  accent: string
  /** NTag color 属性*/
  tagColor: { color: string; textColor: string; borderColor: string }
}

const TYPE_META: Record<string, TypeMeta> = {
  IQC: {
    label: '来料检验',
    accent: '#00b42a',
    tagColor: { color: 'rgba(0, 180, 42, 0.16)', textColor: '#52c41a', borderColor: 'rgba(0, 180, 42, 0.45)'},
  },
  IPQC: {
    label: '过程检验',
    accent: '#165dff',
    tagColor: { color: 'rgba(22, 93, 255, 0.16)', textColor: '#4080ff', borderColor: 'rgba(22, 93, 255, 0.45)'},
  },
  FQC: {
    label: '成品终检',
    accent: '#ff7d00',
    tagColor: { color: 'rgba(255, 125, 0, 0.16)', textColor: '#ff9a2e', borderColor: 'rgba(255, 125, 0, 0.45)'},
  },
  OQC: {
    label: '出货检验',
    accent: '#722ed1',
    tagColor: { color: 'rgba(114, 46, 209, 0.16)', textColor: '#9254de', borderColor: 'rgba(114, 46, 209, 0.45)'},
  },
}

/** 类型筛选选项（顺序即按钮顺序流*/
const TYPE_FILTERS = [
  { key: 'IQC' },
  { key: 'IPQC' },
  { key: 'FQC' },
  { key: 'OQC' },
]

/** 兜底的类型元信息（未知类型） */
const FALLBACK_META: TypeMeta = {
  label: '其他检验',
  accent: '#86909c',
  tagColor: { color: 'rgba(134, 144, 156, 0.16)', textColor: '#a8b3c0', borderColor: 'rgba(134, 144, 156, 0.4)'},
}

/** 获取检验类型元信息 */
function getTypeMeta(type: string): TypeMeta {
  return TYPE_META[type] ?? FALLBACK_META
}

/** 过滤后的模板列表：按类型 + 关键字*/
const filteredTemplates = computed(() => {
  const keyword = searchKeyword.value.trim().toLowerCase()
  return props.templates.filter((tpl) => {
    // 类型筛选
    if (activeType.value !== 'all' && tpl.template_type !== activeType.value) return false
    // 关键字搜索：名称、编码、描述
    if (keyword) {
      const haystack = `${tpl.template_name ?? ''} ${tpl.template_code ?? ''} ${tpl.description ?? ''}`.toLowerCase()
      if (!haystack.includes(keyword)) return false
    }
    return true
  })
})

/** 空状态描述文本*/
const emptyDescription = computed(() => {
  if (searchKeyword.value || activeType.value !== 'all') {
    return '尝试切换检验类型或调整搜索关键字'
  }
  return '系统暂未配置预置检验模板'
})

/** 解析模板字段数量 */
function getFieldCount(tpl: PresetTemplate): number {
  const parsed = parseSchema(tpl)
  return parsed?.fields?.length ?? 0
}

/** 解析模板标签列表（tags 字段为逗号分隔字符串） */
function getTagList(tpl: PresetTemplate): string[] {
  if (!tpl.tags) return []
  return tpl.tags
    .split(',')
    .map((t: string) => t.trim())
    .filter(Boolean)
}
</script>

<template>
  <div class="preset-gallery">
    <!-- 顶部筛选栏：检验类型按钮组 + 搜索引-->
    <div class="glass-card gallery-toolbar">
      <NSpace align="center" :wrap="true" :size="12" class="toolbar-left">
        <NButtonGroup size="small">
          <NButton
            :type="activeType === 'all' ? 'primary' : 'default'"
            @click="activeType = 'all'"
          >
            全部
          </NButton>
          <NButton v-for="t in TYPE_FILTERS" :key="t.key"
            :color="activeType === t.key ? getTypeMeta(t.key).accent :undefined"
            :type="activeType === t.key ? 'primary' : 'default'"
            @click="activeType = t.key"
          >
            <template #icon>
              <span class="type-dot" :style="{ background: getTypeMeta(t.key).accent }" />
            </template>
            {{ t.key }}
          </NButton>
        </NButtonGroup>

        <NInput v-model:value="searchKeyword"
          placeholder="搜索模板名称、编码或描述"
          clearable
          size="small"
          class="gallery-search"
        >
          <template #prefix>
            <Search :size="14" class="search-icon" />
          </template>
        </NInput>
      </NSpace>

      <span class="gallery-count">{{ filteredTemplates.length }} 个模板</span>
    </div>

    <!-- 加载状态：骨架构-->
    <NGrid v-if="loading" :cols="gridCols" :x-gap="16" :y-gap="16">
      <NGridItem v-for="i in 6" :key="i">
        <div class="glass-card preset-card preset-card--skeleton">
          <NSkeleton text :repeat="6" />
        </div>
      </NGridItem>
    </NGrid>

    <!-- 空状态-->
    <EmptyHint
      v-else-if="!filteredTemplates.length"
      title="暂无匹配的预置模板"
      :description="emptyDescription"
    />

    <!-- 卡片网格 -->
    <NGrid v-else :cols="gridCols" :x-gap="16" :y-gap="16">
      <NGridItem v-for="tpl in filteredTemplates" :key="tpl.id">
        <div
class="glass-card preset-card" :style="{ '--accent': getTypeMeta(tpl.template_type).accent }"
          @click="emit('select', tpl)"
        >
          <!-- 顶部：检验类型标准-->
          <div class="card-header">
            <NTag
              :color="getTypeMeta(tpl.template_type).tagColor"
              size="small"
              round
            >
              {{ tpl.template_type }} · {{ getTypeMeta(tpl.template_type).label }}
            </NTag>
            <span v-if="tpl.is_default" class="default-badge">默认</span>
          </div>

          <!-- 标题 -->
          <h3 class="card-title" :title="tpl.template_name">{{ tpl.template_name }}</h3>

          <!-- 描述：最多显示2 -->
          <p class="card-desc">{{ tpl.description || '暂无描述'}}</p>

          <!-- 底部信息：字段数据+ 标签 -->
          <div class="card-footer">
            <span class="field-count">{{ getFieldCount(tpl) }} 个字段</span>
            <div v-if="getTagList(tpl).length" class="card-tags">
              <NTag v-for="tag in getTagList(tpl).slice(0, 3)" :key="tag" size="small" :bordered="false"
                class="card-tag"
              >
                {{ tag }}
              </NTag>
              <span v-if="getTagList(tpl).length > 3" class="more-tags">
                +{{ getTagList(tpl).length - 3 }}
              </span>
            </div>
          </div>

          <!-- 操作按钮：选择使用 / 克隆 / 预览 -->
          <div class="card-actions" @click.stop>
            <NButton size="small" type="primary" @click="emit('select', tpl)">选择使用</NButton>
            <NButton size="small" ghost @click="emit('clone', tpl)">克隆</NButton>
            <NButton size="small" ghost @click="emit('preview', tpl)">预览</NButton>
          </div>
        </div>
      </NGridItem>
    </NGrid>
  </div>
</template>

<style scoped>
.preset-gallery {
  display: flex;
  flex-direction: column;
  gap: var(--space-md);
}

/* ============ 顶部筛选栏 ============ */
.gallery-toolbar {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  justify-content: space-between;
  gap: var(--space-sm) var(--space-md);
  padding: var(--space-sm) var(--space-md);
}

.toolbar-left {
  flex: 1;
  min-width: 0;
}

.gallery-toolbar :deep(.n-button-group) {
  flex-shrink: 0;
}

/* 类型按钮前的彩色圆点 */
.type-dot {
  display: inline-block;
  width: 8px;
  height: 8px;
  border-radius: 50%;
}

.gallery-search {
  flex: 1;
  min-width: 200px;
  max-width: 320px;
}

.search-icon {
  color: var(--text-secondary);
  flex-shrink: 0;
}

.gallery-count {
  font-size: var(--font-size-sm);
  color: var(--text-secondary);
  white-space: nowrap;
  flex-shrink: 0;
}

/* ============ 预置模板卡片 ============ */
.preset-card {
  position: relative;
  display: flex;
  flex-direction: column;
  gap: var(--space-sm);
  height: 100%;
  padding: var(--space-md);
  cursor: pointer;
  overflow: hidden;
  /* 左侧主题色装饰条 */
  border-left: 3px solid var(--accent, var(--color-primary));
  transition: transform 0.2s ease, box-shadow 0.2s ease, border-color 0.2s ease;
}

/* 右上角主题色光晕（悬浮时显现场*/
.preset-card::before {
  content: '';
  position: absolute;
  inset: 0;
  background: radial-gradient(
    circle at top right,
    color-mix(in srgb, var(--accent, var(--color-primary)) 14%, transparent),
    transparent 60%
  );
  opacity: 0;
  transition: opacity 0.2s ease;
  pointer-events: none;
}

/* 悬浮效果：微微上海+ 发光边框 */
.preset-card:hover {
  transform: translateY(-4px);
  border-color: color-mix(in srgb, var(--accent, var(--color-primary)) 60%, var(--glass-border));
  box-shadow:
    0 8px 24px -8px color-mix(in srgb, var(--accent, var(--color-primary)) 45%, transparent),
    0 0 0 1px color-mix(in srgb, var(--accent, var(--color-primary)) 35%, transparent);
}

.preset-card:hover::before {
  opacity: 1;
}

/* 骨架屏卡片*/
.preset-card--skeleton {
  cursor: default;
  border-left-color: var(--glass-border);
  min-height: 210px;
}

.preset-card--skeleton:hover {
  transform: none;
  box-shadow: none;
  border-color: var(--glass-border);
}

/* ============ 卡片内容 ============ */
.card-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: var(--space-sm);
}

.default-badge {
  font-size: var(--font-size-xs, 12px);
  padding: 1px 8px;
  border-radius: 999px;
  background: rgba(255, 125, 0, 0.15);
  color: #ff9a2e;
  border: 1px solid rgba(255, 125, 0, 0.35);
  white-space: nowrap;
}

.card-title {
  margin: 0;
  font-size: var(--font-size-base);
  font-weight: 600;
  line-height: 1.4;
  color: var(--text-primary);
  overflow: hidden;
  text-overflow: ellipsis;
  display: -webkit-box;
  -webkit-line-clamp: 1;
  -webkit-box-orient: vertical;
}

/* 描述：最小2 行，多余省略 */
.card-desc {
  margin: 0;
  font-size: var(--font-size-sm);
  line-height: 1.5;
  color: var(--text-secondary);
  overflow: hidden;
  text-overflow: ellipsis;
  display: -webkit-box;
  -webkit-line-clamp: 2;
  -webkit-box-orient: vertical;
  /* 固定两行高度，保证同行卡片底部对齐*/
  min-height: calc(var(--font-size-sm) * 1.5 * 2);
  flex: 1;
}

.card-footer {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: var(--space-xs) var(--space-sm);
  padding-top: var(--space-sm);
  border-top: 1px solid var(--glass-border);
}

.field-count {
  font-size: var(--font-size-sm);
  color: var(--text-secondary);
  white-space: nowrap;
}

.card-tags {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 4px;
  overflow: hidden;
}

.card-tag {
  background: rgba(255, 255, 255, 0.05) !important;
}

.more-tags {
  font-size: var(--font-size-xs, 12px);
  color: var(--text-secondary);
  white-space: nowrap;
}

/* 操作按钮组*/
.card-actions {
  display: flex;
  gap: var(--space-xs);
  padding-top: var(--space-xs);
}

.card-actions .n-button {
  flex-shrink: 0;
}

/* ============ 响应商============ */
@media (max-width: 767px) {
  .gallery-toolbar {
    flex-direction: column;
    align-items: stretch;
  }

  .gallery-search {
    max-width: none;
  }

  .gallery-count {
    text-align: right;
  }
}
</style>
