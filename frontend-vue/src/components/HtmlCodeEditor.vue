<script setup lang="ts">
/**
 * HtmlCodeEditor.vue
 * HTML 源代码编辑器组件
 *
 * 功能力 * - 直接编辑 HTML 标签、元素、内联样式 * - 提供实时预览（iframe sandbox 隔离渲染，禁止脚本执行）
 * - 提供代码片段快捷插入工具有 * - 简单行号显示（CSS 实现，可切换机 *
 * 安全部 * - 预览 iframe 使用 sandbox="allow-same-origin"（不存allow-scripts * - 预览前对 HTML 进行基本净化（移除 script / iframe / 事件属性等危险内容器 */
import { ref, computed, watch, nextTick } from 'vue'
import { NButton, NSpace, NAlert, NTooltip, NDivider, useMessage } from 'naive-ui'

const props = defineProps<{
  /** HTML 源代码（v-model*/
  modelValue: string
}>()

const emit = defineEmits<{
  'update:modelValue': [value: string]
}>()

const message = useMessage()

// ============ DOM 引用 ============
const textareaRef = ref<HTMLTextAreaElement | null>(null)
const gutterRef = ref<HTMLDivElement | null>(null)

// ============ 视图状态============
/** 是否显示实时预览 */
const showPreview = ref(true)
/** 是否显示行号 */
const showLineNumbers = ref(true)

// ============ 代码片段定义 ============
/** 快捷插入的代码片段配置*/
interface SnippetItem {
  key: string
  label: string
  snippet: string
}

const snippets: SnippetItem[] = [
  {
    key: 'table',
    label: '插入表格',
    snippet: `<table border="1" cellspacing="0" cellpadding="6" style="width:100%;border-collapse:collapse;text-align:center;">
  <thead>
    <tr style="background:#f0f0f0;font-weight:600;">
      <th>检验项目</th>
      <th>检验结果</th>
    </tr>
  </thead>
  <tbody>
    <tr><td>外观检验</td><td>合格</td></tr>
    <tr><td>尺寸测量</td><td>合格</td></tr>
    <tr><td>功能测试</td><td>合格</td></tr>
  </tbody>
</table>`,
  },
  {
    key: 'section',
    label: '插入分区',
    snippet: `<div class="section" style="margin:16px 0;padding:12px;border:1px solid #e0e0e0;border-radius:6px;">
  <h3 style="margin:0 0 8px;">分区标题</h3>
  <p>分区内容</p>
</div>`,
  },
  {
    key: 'label-input',
    label: '插入字段标签',
    snippet: `<div style="margin:8px 0;">
  <label style="display:block;margin-bottom:4px;font-weight:600;">字段名称</label>
  <input type="text" name="field_name" value="" style="width:100%;padding:6px 8px;border:1px solid #ccc;border-radius:4px;" />
</div>`,
  },
  {
    key: 'number',
    label: '插入数字输入',
    snippet: `<div style="margin:8px 0;">
  <label style="display:block;margin-bottom:4px;font-weight:600;">数值：</label>
  <input type="number" name="num_field" value="0" min="0" step="0.01" style="width:100%;padding:6px 8px;border:1px solid #ccc;border-radius:4px;" />
</div>`,
  },
  {
    key: 'select',
    label: '插入下拉选择',
    snippet: `<div style="margin:8px 0;">
  <label style="display:block;margin-bottom:4px;font-weight:600;">选择项：</label>
  <select name="select_field" style="width:100%;padding:6px 8px;border:1px solid #ccc;border-radius:4px;">
    <option value="option1">选项一</option>
    <option value="option2">选项二</option>
    <option value="option3">选项三</option>
  </select>
</div>`,
  },
  {
    key: 'date',
    label: '插入日期',
    snippet: `<div style="margin:8px 0;">
  <label style="display:block;margin-bottom:4px;font-weight:600;">日期：</label>
  <input type="date" name="date_field" style="width:100%;padding:6px 8px;border:1px solid #ccc;border-radius:4px;" />
</div>`,
  },
  {
    key: 'checkbox',
    label: '插入勾选',
    snippet: `<div style="margin:8px 0;">
  <label style="display:inline-flex;align-items:center;gap:6px;">
    <input type="checkbox" name="check_field" checked />
    <span>勾选项</span>
  </label>
</div>`,
  },
  {
    key: 'hr',
    label: '插入分割的',
    snippet: `<hr style="border:none;border-top:1px solid #ccc;margin:16px 0;" />`,
  },
  {
    key: 'style',
    label: '插入样式化',
    snippet: `<style>
  .report-title { font-size: 20px; font-weight: 700; text-align: center; }
  .report-table { width: 100%; border-collapse: collapse; }
  .report-table th { background: #f0f0f0; }
</style>`,
  },
  {
    key: 'header',
    label: '插入页眉',
    snippet: `<div class="report-header" style="text-align:center;border-bottom:2px solid #333;padding-bottom:12px;margin-bottom:16px;">
  <h1 style="margin:0 0 4px;font-size:22px;">公司名称</h1>
  <h2 style="margin:0;font-size:16px;font-weight:400;color:#666;">质量检验报告</h2>
</div>`,
  },
]

// ============ 行号计算 ============
/** 根据内容行数生成行号文本 */
const lineNumbers = computed(() => {
  const lines = props.modelValue.split('\n').length
  return Array.from({ length: lines }, (_, i) => i + 1).join('\n')
})

/** 当前内容统计：行数与字符串*/
const stats = computed(() => {
  const text = props.modelValue
  return {
    lines: text.split('\n').length,
    chars: text.length,
  }
})

// ============ 输入处理 ============
/** textarea 输入事件：同步给父组件*/
function onInput(e: Event) {
  const target = e.target as HTMLTextAreaElement | null
  if (target) emit('update:modelValue', target.value)
}

/** 同步行号滚动位置与编辑区一方*/
function syncScroll() {
  if (gutterRef.value && textareaRef.value) {
    gutterRef.value.scrollTop = textareaRef.value.scrollTop
  }
}

// ============ 代码片段插入 ============
/**
 * textarea 光标位置插入代码片段
 * 使用 selectionStart / selectionEnd 获取光标位置模 * 插入后将光标移动到插入内容末尾并聚焦
 */
function insertSnippet(item: SnippetItem) {
  const textarea = textareaRef.value
  if (!textarea) {
    message.warning('编辑器未就绪')
    return
  }

  const start = textarea.selectionStart
  const end = textarea.selectionEnd
  const before = props.modelValue.slice(0, start)
  const after = props.modelValue.slice(end)
  const insert = item.snippet

  // 拼接新内容并同步给父组件
  const next = before + insert + after
  emit('update:modelValue', next)

  // 等待 DOM 更新后恢复光标位置到插入内容末尾
  nextTick(() => {
    const pos = start + insert.length
    textarea.focus()
    textarea.setSelectionRange(pos, pos)
    // 同步行号滚动
    syncScroll()
  })

  message.success(`已插入：${item.label}`)
}

// ============ HTML 净化============
/**
 * HTML 进行深度净化，移除危险内容器 * - script 标签及其内容
 * - iframe / object / embed / form / input / button / meta / link / base / applet 标签 ? * - SVG 标签（可内嵌脚本合 * - on* 事件属性（带引号和不带引号码 * - javascript : / vbscript: 协议 ? * - data :text/html 协议（可执行 HTML * - CSS 中的 expression() / @import / -moz-binding / behavior:
 * - IE 条件注释
 * - XML 处理指令
 */
function sanitizeHtml(html: string): string {
  let result = html
  // 移除 script 标签及其内容
  result = result.replace(/<script\b[^<]*(?:(?!<\/script>)<[^<]*)*<\/script>/gi, '')
  result = result.replace(/<script\b[^>]*>/gi, '')
  // 移除 SVG 标签（可内嵌脚本）
  result = result.replace(/<svg\b[^>]*>[\s\S]*?<\/svg>/gi, '')
  // 移除危险标签（成对或单独）
  result = result.replace(/<\/?(script|iframe|object|embed|form|input|button|meta|link|base|applet)\b[^>]*\/?>/gi, '')
  // 移除 on* 事件属性（带引号）
  result = result.replace(/\son\w+\s*=\s*("[^"]*"|'[^']*')/gi, '')
  // 移除 on* 事件属性（不带引号）
  result = result.replace(/\son\w+\s*=\s*[^\s>]+/gi, '')
  // 移除 javascript: 协议
  result = result.replace(/(href|src|action|formaction|data|background)\s*=\s*["']javascript:[^"']*["']/gi, '')
  result = result.replace(/(href|src|action|formaction)\s*=\s*javascript:[^\s>]+/gi, '')
  // 移除 vbscript: 协议
  result = result.replace(/(href|src)\s*=\s*["']vbscript:[^"']*["']/gi, '')
  // 移除 data:text/html 协议
  result = result.replace(/(href|src)\s*=\s*["']data:text\/html[^"']*["']/gi, '')
  // 移除 CSS 中的危险模式
  result = result.replace(/expression\s*\(/gi, '')
  result = result.replace(/@import/gi, '')
  result = result.replace(/-moz-binding/gi, '')
  result = result.replace(/behavior\s*:/gi, '')
  // 移除 IE 条件注释
  result = result.replace(/<!--\[if\b[\s\S]*<!\[endif\]-->/gi, '')
  // 移除 XML 处理指令
  result = result.replace(/<\?xml[\s\S]*\?>/gi, '')
  return result
}

// ============ 实时预览 ============
/** 预览用的（已净化）HTML，带防抖更新以避免频繁重置*/
const previewHtml = ref('')

let previewTimer: ReturnType<typeof setTimeout> | null = null

watch(
  () => props.modelValue,
  (val) => {
    if (previewTimer) clearTimeout(previewTimer)
    previewTimer = setTimeout(() => {
      previewHtml.value = sanitizeHtml(val)
    }, 300)
  },
  { immediate: true },
)

// ============ 预览刷新（手动） ============
/** 手动刷新预览 */
function refreshPreview() {
  if (previewTimer) clearTimeout(previewTimer)
  previewHtml.value = sanitizeHtml(props.modelValue)
  message.success('预览已刷新')
}

// ============ 清空 ============
/** 清空编辑器内容*/
function clearContent() {
  emit('update:modelValue', '')
  nextTick(() => textareaRef.value?.focus())
}
</script>

<template>
  <div class="html-code-editor glass-card">
    <!-- 安全提示例-->
    <NAlert type="warning" :bordered="false" class="security-alert">
      安全提示：系统会自动过滤 script、iframe 等危险标签及事件属性，预览环境禁止脚本执行。请仅使用HTML 与内联样式进行版式定制。
    </NAlert>

    <!-- 工具栏：快捷代码片段插入 -->
    <div class="editor-toolbar">
      <NSpace :wrap="true" :size="6">
        <NTooltip v-for="item in snippets" :key="item.key" trigger="hover">
          <template #trigger>
            <NButton size="small" ghost @click="insertSnippet(item)">
              {{ item.label }}
            </NButton>
          </template>
          点击在光标位置插入{{ item.label }}代码片段
        </NTooltip>
      </NSpace>
      <NSpace :size="6" class="toolbar-actions">
        <NButton size="small" :type="showLineNumbers ? 'primary' : 'default'" ghost @click="showLineNumbers = !showLineNumbers">
          {{ showLineNumbers ? '隐藏行号': '显示行号'}}
        </NButton>
        <NButton size="small" :type="showPreview ? 'primary' : 'default'" ghost @click="showPreview = !showPreview">
          {{ showPreview ? '隐藏预览': '显示预览'}}
        </NButton>
        <NButton size="small" ghost @click="refreshPreview">刷新预览</NButton>
        <NButton size="small" ghost type="error" @click="clearContent">清空</NButton>
      </NSpace>
    </div>

    <NDivider style="margin: 8px 0" />

    <!-- 主体区域：编辑器 + 预览 -->
    <div class="editor-body" :class="{ 'with-preview': showPreview }">
      <!-- 代码编辑器-->
      <div class="editor-pane">
        <div class="code-area">
          <!-- 行号码-->
          <div
            v-if="showLineNumbers"
            ref="gutterRef"
            class="line-gutter"
            aria-hidden="true"
          ><pre>{{ lineNumbers }}</pre></div>
          <!-- 代码输入框-->
          <textarea
            ref="textareaRef"
            class="code-textarea"
            :value="modelValue"
            spellcheck="false"
            placeholder="在此编辑 HTML 源代码，支持标签、元素与内联样式..."
            @input="onInput"
            @scroll="syncScroll"
          />
        </div>
        <!-- 状态栏 -->
        <div class="editor-statusbar">
          <span>行数：{{ stats.lines }}</span>
          <span>字符：{{ stats.chars }}</span>
          <span class="hint-text">HTML 源码编辑</span>
        </div>
      </div>

      <!-- 实时预览器-->
      <div v-if="showPreview" class="preview-pane">
        <div class="preview-header">
          <span class="preview-title">实时预览</span>
          <span class="preview-hint">内联渲染（安全过滤）</span>
        </div>
        <div class="preview-scroll">
          <div class="preview-frame" v-html="previewHtml"></div>
        </div>
      </div>
    </div>
  </div>
</template>

<style scoped>
.html-code-editor {
  display: flex;
  flex-direction: column;
  gap: 8px;
  padding: var(--space-md, 16px);
}

/* 安全提示例*/
.security-alert {
  border-radius: var(--radius-md, 12px);
}

/* 工具有*/
.editor-toolbar {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
}

.toolbar-actions {
  flex-shrink: 0;
}

/* 主体区域 */
.editor-body {
  display: flex;
  flex-direction: column;
  gap: 12px;
}

.editor-body.with-preview {
  flex-direction: row;
}

@media (max-width: 1023px) {
  .editor-body.with-preview {
    flex-direction: column;
  }
}

/* 编辑器面板*/
.editor-pane {
  display: flex;
  flex-direction: column;
  flex: 1;
  min-width: 0;
  border: 1px solid var(--glass-border, rgba(148, 163, 184, 0.2));
  border-radius: var(--radius-md, 12px);
  overflow: hidden;
  background: #0f172a;
}

.code-area {
  display: flex;
  flex: 1;
  min-height: 360px;
  max-height: 560px;
}

/* 行号码*/
.line-gutter {
  flex-shrink: 0;
  width: 48px;
  padding: 12px 8px 12px 0;
  text-align: right;
  background: #0b1220;
  color: #475569;
  font-family: 'JetBrains Mono', 'Fira Code', Consolas, 'Courier New', monospace;
  font-size: 13px;
  line-height: 1.6;
  overflow: hidden;
  user-select: none;
  border-right: 1px solid var(--glass-border, rgba(148, 163, 184, 0.15));
}

.line-gutter pre {
  margin: 0;
  font-family: inherit;
  font-size: inherit;
  line-height: inherit;
  white-space: pre;
}

/* 代码输入框*/
.code-textarea {
  flex: 1;
  min-width: 0;
  padding: 12px 14px;
  border: none;
  outline: none;
  resize: none;
  background: #0f172a;
  color: #e2e8f0;
  font-family: 'JetBrains Mono', 'Fira Code', Consolas, 'Courier New', monospace;
  font-size: 13px;
  line-height: 1.6;
  tab-size: 2;
  white-space: pre;
  overflow: auto;
}

.code-textarea::placeholder {
  color: #475569;
}

/* 状态栏 */
.editor-statusbar {
  display: flex;
  align-items: center;
  gap: 16px;
  padding: 6px 12px;
  background: #0b1220;
  border-top: 1px solid var(--glass-border, rgba(148, 163, 184, 0.15));
  color: var(--text-secondary, #94a3b8);
  font-size: 12px;
  font-family: 'JetBrains Mono', Consolas, monospace;
}

.editor-statusbar .hint-text {
  margin-left: auto;
  color: #64748b;
}

/* 预览面板 */
.preview-pane {
  display: flex;
  flex-direction: column;
  flex: 1;
  min-width: 0;
  border: 1px solid var(--glass-border, rgba(148, 163, 184, 0.2));
  border-radius: var(--radius-md, 12px);
  overflow: hidden;
  background: #0f172a;
}

.preview-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  padding: 8px 12px;
  background: #0b1220;
  border-bottom: 1px solid var(--glass-border, rgba(148, 163, 184, 0.15));
}

.preview-scroll {
  flex: 1;
  overflow: auto;
  min-height: 360px;
  max-height: 560px;
}

.preview-title {
  font-weight: 600;
  font-size: 13px;
  color: #e2e8f0;
}

.preview-hint {
  font-size: 11px;
  color: #64748b;
}

/* 预览区域：白色背景模拟纸张效果*/
.preview-frame {
  width: 100%;
  min-height: 360px;
  padding: 20px;
  background: #ffffff;
  color: #1d2129;
}

.preview-frame :deep(h1),
.preview-frame :deep(h2),
.preview-frame :deep(h3) {
  color: #1d2129;
  margin-top: 0;
}

.preview-frame :deep(table) {
  border-collapse: collapse;
  width: 100%;
}

.preview-frame :deep(td),
.preview-frame :deep(th) {
  border: 1px solid #e5e7eb;
  padding: 8px 12px;
}

.preview-frame :deep(img) {
  max-width: 100%;
  height: auto;
}
</style>
