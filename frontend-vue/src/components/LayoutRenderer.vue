<script setup lang="ts">
/**
 * LayoutRenderer.vue
 *
 * 增强版布局渲染组件：将 LayoutConfigV2 渲染为 HTML 并在 iframe 中安全预览。
 * 支持：
 * - 新增强版布局引擎（v2.0）
 * - 30+ 布局模板
 * - 固定值/百分比/比例/响应式多种尺寸策略
 * - 相对/绝对/混合定位
 * - 打印优化和分页控制
 * - 触摸事件支持
 *
 * 安全：
 * - iframe 使用 sandbox="allow-same-origin"（不加 allow-scripts），禁止脚本执行
 * - 渲染引擎对所有动态文本进行 escapeHtml 转义
 * - URL 属性仅允许安全协议
 */
import { ref, computed, watch } from 'vue'
import { NEmpty, NSpin } from 'naive-ui'
import type { LayoutConfig, SchemaField } from '@/api/quality'
import type { LayoutConfigV2 } from '@/utils/visualEditor/layout/types'
import { renderLayoutToDocument } from '@/utils/visualEditor/layout/renderer'

const props = withDefaults(
  defineProps<{
    /** 布局配置（支持v1和v2） */
    config?: LayoutConfig | LayoutConfigV2 | null
    /** Schema 字段列表 */
    schemaFields?: SchemaField[]
    /** 渲染上下文数据 */
    context?: Record<string, unknown>
    /** iframe 高度 */
    height?: string
    /** 是否显示边框 */
    bordered?: boolean
    /** 是否打印模式 */
    printMode?: boolean
  }>(),
  {
    config: null,
    schemaFields: () => [],
    context: () => ({}),
    height: '500px',
    bordered: true,
    printMode: false,
  },
)

const rendering = ref(false)
const previewDoc = ref('')

const isEmptyConfig = computed(() => {
  const cfg = props.config
  if (!cfg) return true
  return !('components' in cfg) && !('areas' in cfg)
})

// 默认预览上下文
const defaultContext = computed(() => ({
  inspectionNo: 'QR-PREVIEW-001',
  inspectionType: 'IQC',
  inspectionDate: new Date().toLocaleDateString('zh-CN'),
  result: 'pass',
  resultLabel: '合格',
  templateName: '预览模板',
  defectCount: 0,
  measurements: props.schemaFields?.reduce((acc, f) => {
    acc[f.key] = f.type === 'number' ? (f.min != null ? f.min : 10) : '示例值'
    return acc
  }, {} as Record<string, unknown>) || {},
  schemaFields: props.schemaFields || [],
  remark: '',
  generatedAt: new Date().toLocaleString('zh-CN'),
  ...props.context,
}))

// 添加打印优化CSS
function addPrintStyles(html: string): string {
  const printCSS = `
    /* 打印优化样式 */
    @media print {
      /* 隐藏打印无关元素 */
      .no-print, .sidebar, .header-actions, .layout-renderer__toolbar {
        display: none !important;
      }

      /* 重置背景 */
      body {
        background: white !important;
        color: black !important;
        -webkit-print-color-adjust: exact !important;
        print-color-adjust: exact !important;
      }

      /* 确保内容可见 */
      .layout-container, .layout-area {
        background: transparent !important;
      }

      /* 避免元素内部被截断 */
      .report-section, .report-table, .chart-container, .card {
        break-inside: avoid !important;
        page-break-inside: avoid !important;
      }

      /* 强制分页 */
      .page-break {
        break-before: page !important;
        page-break-before: always !important;
      }

      /* 在元素后分页 */
      .page-break-after {
        break-after: page !important;
        page-break-after: always !important;
      }

      /* 页面边距 */
      @page {
        size: A4;
        margin: 1.5cm 1.5cm;
      }

      @page landscape {
        size: A4 landscape;
        margin: 1cm 1.5cm;
      }

      /* 边框颜色适合打印 */
      * {
        border-color: #000 !important;
      }

      /* 链接保留颜色但不显示背景 */
      a {
        color: #000 !important;
        text-decoration: underline !important;
      }
    }
  `

  // 在 </head> 之前插入打印样式
  if (html.includes('</head>')) {
    return html.replace('</head>', `<style>${printCSS}</style></head>`)
  }
  return html
}

let renderTimer: ReturnType<typeof setTimeout> | null = null

watch(
  [() => props.config, () => props.schemaFields, () => props.context],
  () => {
    rendering.value = true
    if (renderTimer) clearTimeout(renderTimer)
    renderTimer = setTimeout(() => {
      if (!props.config) {
        previewDoc.value = ''
      } else {
        // @ts-ignore - 支持v2配置直接渲染，v1配置会被兼容处理
        previewDoc.value = addPrintStyles(renderLayoutToDocument(props.config, defaultContext.value))
      }
      rendering.value = false
    }, 200)
  },
  { deep: true, immediate: true },
)
</script>

<template>
  <div class="layout-renderer" :class="{ bordered, 'print-mode': printMode }">
    <div v-if="isEmptyConfig" class="empty-state">
      <NEmpty description="暂无布局配置，请先设计布局" />
    </div>
    <template v-else>
      <div v-if="rendering" class="loading-mask">
        <NSpin size="small" />
      </div>
      <iframe
        class="renderer-frame"
        :style="{ height }"
        title="布局渲染预览"
        sandbox="allow-same-origin"
        :srcdoc="previewDoc"
      />
    </template>
  </div>
</template>

<style scoped>
.layout-renderer {
  position: relative;
  width: 100%;
  border-radius: 8px;
  overflow: hidden;
}

.layout-renderer.bordered {
  border: 1px solid var(--glass-border, rgba(148, 163, 184, 0.2));
}

.layout-renderer.print-mode {
  background: white;
}

.empty-state {
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 60px 0;
  background: rgba(15, 23, 42, 0.4);
}

.loading-mask {
  position: absolute;
  top: 0;
  left: 0;
  right: 0;
  bottom: 0;
  display: flex;
  align-items: center;
  justify-content: center;
  background: rgba(15, 23, 42, 0.3);
  z-index: 1;
}

.renderer-frame {
  width: 100%;
  border: none;
  background: #fff;
  display: block;
}
</style>
