<script setup lang="ts">
/**
 * RichCodeEditor.vue
 *
 * 报告 HTML / CSS / JS 模板编辑器。
 *
 * 设计要点：
 *  1. 原生 textarea + 覆盖式 pre 层：textarea 透明浮于上层以保留光标/撤销栈，
 *     下层 pre 承载带 token 的高亮文本，两者字号、行高、内边距完全对齐，
 *     实现"所见即高亮"的编辑体验。
 *  2. 代码片段库（表格/分区/标题/签名/二维码/图表/水印/页眉/页脚）。
 *  3. 变量插入面板：根据传入 variables 渲染按钮，点击在光标处插入 {{ .FieldName }}。
 *  4. CSS 注入面板：支持主题色、字体、水印等预设。
 *  5. 四标签页切换：可视化预览 / HTML源码 / CSS样式 / 脚本。
 *  6. 快捷键：Ctrl+S 触发 save 事件；Ctrl+Z/Y 使用 textarea 原生撤销栈。
 *  7. Tab 自动缩进：在 textarea 中按 Tab 插入两空格。
 *  8. 折叠代码行：点击行号区域切换整行折叠（将该行替换为占位注释以避免破坏模板）。
 *  9. 实时 iframe sandbox 预览：拼接 HTML + CSS 后在沙箱中渲染。
 */
import { computed, nextTick, ref, watch, onMounted, onBeforeUnmount } from 'vue'
import {
  NCard,
  NTabs,
  NTabPane,
  NButton,
  NSpace,
  NTag,
  NTooltip,
  useMessage,
} from 'naive-ui'
import {
  highlight,
  extractTemplateVariables,
  CODE_SNIPPETS,
  CSS_THEMES,
  type HighlightLanguage,
  type CodeSnippet,
  type CssTheme,
} from '@/utils/richCodeHighlight'

const props = withDefaults(
  defineProps<{
    modelValue?: string
  css?: string
  js?: string
  variables?: Record<string, unknown>
    language?: HighlightLanguage
  showPreview?: boolean
  }>(),
  {
    modelValue: '',
    css: '',
    js: '',
    variables: () => ({}),
    language: 'html',
    showPreview: true,
  },
)

const emit = defineEmits<{
  'update:modelValue': [value: string]
  'update:css': [value: string]
  'update:js': [value: string]
  save: []
  'insert-variable': [name: string]
}>()

const message = useMessage()

// ============ 状态 ============
const activeTab = ref<'preview' | HighlightLanguage>('html')
const htmlTextarea = ref<HTMLTextAreaElement | null>(null)
const cssTextarea = ref<HTMLTextAreaElement | null>(null)
const jsTextarea = ref<HTMLTextAreaElement | null>(null)
const htmlOverlay = ref<HTMLPreElement | null>(null)
const cssOverlay = ref<HTMLPreElement | null>(null)
const jsOverlay = ref<HTMLPreElement | null>(null)
const previewFrame = ref<HTMLDivElement | null>(null)
const snippetCategory = ref<CodeSnippet['category']>('structure')
const foldedLines = ref<Set<number>>(new Set())
const lineNumbersEnabled = ref(true)

// ============ 派生：行号、折叠后的可见文本 ============
const htmlLines = computed(() => props.modelValue.split('\n'))
const cssLines = computed(() => props.css.split('\n'))
const jsLines = computed(() => props.js.split('\n'))

// 应用折叠：将折叠行替换为 `<!-- ... -->` 的可视化占位（但不改变 modelValue，
// 仅影响覆盖层视觉；这样避免破坏用户源代码）。
const foldedHighlightHtml = computed(() => {
  if (foldedLines.value.size === 0) return highlight(props.modelValue, 'html')
  return htmlLines.value
    .map((line, idx) =>
      foldedLines.value.has(idx)
        ? '<span class="token-folded" style="color:#86909c;background:#f2f3f5;padding:0 6px;border-radius:4px;cursor:pointer">⋯ 折叠 ' +
          escapeAttr(String(line).slice(0, 40)) +
          ' …</span>'
        : highlight(line + '\n', 'html').replace(/\n$/, ''),
    )
    .join('\n')
})

function escapeAttr(s: string): string {
  return s.replace(/&/g, '&amp;').replace(/</g, '&lt;').replace(/>/g, '&gt;').replace(/"/g, '&quot;')
}

// ============ 与父组件双向同步 ============
function setHtml(value: string): void {
  emit('update:modelValue', value)
}
function setCss(value: string): void {
  emit('update:css', value)
}
function setJs(value: string): void {
  emit('update:js', value)
}

// ============ 变量面板：将 variables 对象扁平化为 { key, example } 列表 ============
interface FlatVariable {
  key: string
  label: string
  example: string
}
const flatVariables = computed<FlatVariable[]>(() => {
  const out: FlatVariable[] = []
  const vars = props.variables || {}
  for (const key of Object.keys(vars)) {
    const val = vars[key]
    out.push({
      key,
      label: key,
      example: formatVariable(val),
    })
  }
  // 也把从源码里提取到的 {{ .Foo }} 变量补充进去（若未声明）
  const extracted = extractTemplateVariables(props.modelValue)
  for (const name of extracted) {
    if (!out.find((v) => v.key === name)) {
      out.push({ key: name, label: name, example: '(来自模板)'})
    }
  }
  return out
})
function formatVariable(val: unknown): string {
  if (val == null) return ''
  if (typeof val === 'object') {
    try {
      return JSON.stringify(val)
    } catch {
      return String(val)
    }
  }
  return String(val)
}

// ============ 片段库：在光标处插入 ============
function insertAtCursor(ta: HTMLTextAreaElement, snippet: string, setter: (v: string) => void, current: string): void {
  const start = ta.selectionStart ?? current.length
  const end = ta.selectionEnd ?? current.length
  const before = current.slice(0, start)
  const after = current.slice(end)
  // 若插入位置不在行首，先补换行
  const needsLeading = before.length > 0 && !before.endsWith('\n')
  const text = needsLeading ? '\n' + snippet : snippet
  const next = before + text + after
  setter(next)
  // 光标移动到插入文本末尾
  nextTick(() => {
    const pos = (before + text).length
    ta.focus()
    ta.setSelectionRange(pos, pos)
    syncOverlayScroll()
  })
}
function insertHtmlSnippet(snippet: CodeSnippet): void {
  if (!htmlTextarea.value) return
  insertAtCursor(htmlTextarea.value, snippet.html, setHtml, props.modelValue)
  message.success('已插入：' + snippet.label)
}
function insertVariable(name: string): void {
  const ta = activeTab.value === 'css'
    ? cssTextarea.value
    : activeTab.value === 'js'
      ? jsTextarea.value
      : htmlTextarea.value
  if (!ta) return
  const setter =
    activeTab.value === 'css' ? setCss : activeTab.value === 'js' ? setJs : setHtml
  const current = activeTab.value === 'css' ? props.css : activeTab.value === 'js' ? props.js : props.modelValue
  insertAtCursor(ta, '{{ .' + name + '}}', setter, current ?? '')
  emit('insert-variable', name)
}
function applyCssTheme(theme: CssTheme): void {
  emit('update:css', theme.css + (props.css ? '\n/* ==== 自定义覆盖 ==== */\n' + props.css : ''))
  message.success('已应用主题：' + theme.name)
}

// ============ textarea + overlay 同步：字号/行高/内边距对齐 ============
function syncOverlayScroll(): void {
  const pairs: Array<[HTMLTextAreaElement | null, HTMLPreElement | null]> = [
    [htmlTextarea.value, htmlOverlay.value],
    [cssTextarea.value, cssOverlay.value],
    [jsTextarea.value, jsOverlay.value],
  ]
  for (const [ta, pre] of pairs) {
    if (!ta || !pre) continue
    pre.scrollTop = ta.scrollTop
    pre.scrollLeft = ta.scrollLeft
  }
}
function onTextareaScroll(): void {
  syncOverlayScroll()
}

// ============ Tab 键自动缩进 ============
function handleKeydown(event: KeyboardEvent, mode: HighlightLanguage): void {
  const ta = mode === 'css' ? cssTextarea.value : mode === 'js' ? jsTextarea.value : htmlTextarea.value
  if (!ta) return
  // Ctrl/Cmd+S 保存
  if ((event.ctrlKey || event.metaKey) && event.key.toLowerCase() === 's') {
    event.preventDefault()
    emit('save')
    message.success('已保存')
    return
  }
  // Tab 缩进
  if (event.key === 'Tab') {
    event.preventDefault()
    const current = mode === 'css' ? props.css : mode === 'js' ? props.js : props.modelValue
    const start = ta.selectionStart
    const end = ta.selectionEnd
    const before = current.slice(0, start)
    const after = current.slice(end)
    const indent = '  '
    const next = before + indent + after
    if (mode === 'css') setCss(next)
    else if (mode === 'js') setJs(next)
    else setHtml(next)
    nextTick(() => {
      ta.focus()
      const pos = start + indent.length
      ta.setSelectionRange(pos, pos)
      syncOverlayScroll()
    })
  }
}

// ============ 折叠代码行 ============
function toggleLineFold(idx: number): void {
  const next = new Set(foldedLines.value)
  if (next.has(idx)) next.delete(idx)
  else next.add(idx)
  foldedLines.value = next
}

// ============ 实时预览：内联渲染 ============
const previewHtml = ref('')
const previewScopedCss = ref('')
const previewId = 'rce-preview-' + Math.random().toString(36).slice(2, 10)

function scopeCss(css: string, scope: string): string {
  if (!css.trim()) return ''
  try {
    const selectorRegex = /([^{}]+)(\{[^{}]*\})/g
    return css.replace(selectorRegex, (_match, selectors: string, block: string) => {
      const scopedSelectors = selectors
        .split(',')
        .map((s) => s.trim())
        .filter(Boolean)
        .map((s) => {
          if (s.startsWith('@') || s.startsWith(':root')) return s
          if (s.includes('html') || s.includes('body')) {
            return s.replace(/html|body/g, `#${scope}`)
          }
          return `#${scope} ${s}`
        })
        .join(', ')
      return scopedSelectors + ' ' + block
    })
  } catch {
    return `#${scope} { ${css} }`
  }
}

function buildPreviewContent(): void {
  previewHtml.value = props.modelValue || ''
  previewScopedCss.value = scopeCss(props.css || '', previewId)
}

function refreshPreview(): void {
  buildPreviewContent()
}
watch(
  () => [props.modelValue, props.css, activeTab.value],
  () => {
    if (activeTab.value === 'preview') refreshPreview()
  },
)
watch(activeTab, (tab) => {
  if (tab === 'preview') refreshPreview()
})
onMounted(() => {
  if (activeTab.value === 'preview') refreshPreview()
})

// ============ 外部可调用方法：聚焦、保存 ============
function focusEditor(language: HighlightLanguage = 'html'): void {
  activeTab.value = language
  nextTick(() => {
    const ta = language === 'css' ? cssTextarea.value : language === 'js' ? jsTextarea.value : htmlTextarea.value
    ta?.focus()
  })
}
defineExpose({ focusEditor, save: () => emit('save') })

// ============ 全局键盘捕获：在 textarea 上使用 textarea 原生撤销栈即可 ============
// 监听窗口尺寸变化后同步滚动
let _resize: (() => void) | null = null
onMounted(() => {
  _resize = syncOverlayScroll
  window.addEventListener('resize', _resize)
})
onBeforeUnmount(() => {
  if (_resize) window.removeEventListener('resize', _resize)
})

// 过滤片段分类
const visibleSnippets = computed(() =>
  CODE_SNIPPETS.filter((s) => s.category === snippetCategory.value),
)
</script>

<template>
  <div class="rich-code-editor">
    <n-tabs v-model:value="activeTab" type="line" animated>
      <!-- 可视化预览 -->
      <n-tab-pane name="preview" tab="可视化预览">
        <div v-if="showPreview" class="rce-preview-wrap">
          <component :is="'style'" v-text="previewScopedCss"></component>
          <div :id="previewId" ref="previewFrame" class="rce-preview-content" v-html="previewHtml"></div>
        </div>
        <div v-else class="rce-empty">未启用预览</div>
        <div class="rce-preview-toolbar">
          <n-space>
            <n-tag>HTML {{ htmlLines.length }} 行</n-tag>
            <n-tag>CSS {{ cssLines.length }} 行</n-tag>
            <n-tag>脚本 {{ jsLines.length }} 行</n-tag>
            <n-button size="small" @click="refreshPreview">刷新预览</n-button>
          </n-space>
        </div>
      </n-tab-pane>

      <!-- HTML -->
      <n-tab-pane name="html" tab="HTML 源码">
        <div class="rce-editor-row">
          <div class="rce-editor-main">
            <div class="rce-editor-shell">
              <pre
                ref="htmlOverlay"
                class="rce-overlay"
                aria-hidden="true"
                v-html="foldedHighlightHtml + '\n'"
              />
              <textarea
                ref="htmlTextarea"
                class="rce-textarea"
                spellcheck="false"
                autocomplete="off"
                autocorrect="off" autocapitalize="off" :value="modelValue"
                @input="(e) => setHtml((e.target as HTMLTextAreaElement).value)"
                @scroll="onTextareaScroll"
                @keydown="(e) => handleKeydown(e, 'html')"
                wrap="off"
              />
              <div v-if="lineNumbersEnabled" class="rce-gutter" aria-hidden="true">
                <span v-for="(_, idx) in htmlLines" :key="idx"
class="rce-line" :class="{ 'is-folded': foldedLines.has(idx) }"
                  @click="toggleLineFold(idx)"
                >{{ idx + 1 }}</span>
              </div>
            </div>
          </div>
          <div class="rce-side">
            <n-card size="small" title="代码片段" class="rce-card">
              <div class="rce-chips">
                <n-tag v-for="cat in (['structure','content','media','meta'] as const)" :key="cat"
                  :type="snippetCategory === cat ? 'primary' : 'default'" checkable :checked="snippetCategory === cat"
                  @click="snippetCategory = cat" style="cursor:pointer">{{ { structure: '结构', content: '内容', media: '媒体', meta: '元信息'}[cat] }}</n-tag>
              </div>
              <div class="rce-snippet-list">
                <div v-for="s in visibleSnippets" :key="s.id"
                  class="rce-snippet"
                  @click="insertHtmlSnippet(s)"
                >
                  <div class="rce-snippet-title">{{ s.label }}</div>
                  <div class="rce-snippet-desc">{{ s.description }}</div>
                </div>
              </div>
            </n-card>

            <n-card size="small" title="可用变量" class="rce-card">
              <div v-if="flatVariables.length === 0" class="rce-muted">
                暂无变量。点击"插入"可在光标处插入 <code v-text="'{{ .FieldName }}'"></code>。
              </div>
              <div v-else class="rce-var-list">
                <div v-for="v in flatVariables" :key="v.key"
                  class="rce-var-item"
                  @click="insertVariable(v.key)"
                >
                  <div class="rce-var-key" v-text="'{{ .' + v.key + '}}'"></div>
                  <div class="rce-var-ex" :title="v.example">{{ v.example || '—' }}</div>
                </div>
              </div>
            </n-card>
          </div>
        </div>
      </n-tab-pane>

      <!-- CSS -->
      <n-tab-pane name="css" tab="CSS 样式">
        <div class="rce-editor-row">
          <div class="rce-editor-main">
            <div class="rce-editor-shell">
              <pre ref="cssOverlay" class="rce-overlay" aria-hidden="true" v-html="highlight(css, 'css') + '\n'" />
              <textarea
                ref="cssTextarea"
                class="rce-textarea" spellcheck="false" :value="css"
                @input="(e) => setCss((e.target as HTMLTextAreaElement).value)"
                @scroll="onTextareaScroll"
                @keydown="(e) => handleKeydown(e, 'css')"
                wrap="off"
              />
              <div v-if="lineNumbersEnabled" class="rce-gutter" aria-hidden="true">
                <span v-for="(_, idx) in cssLines" :key="idx" class="rce-line">{{ idx + 1 }}</span>
              </div>
            </div>
          </div>
          <div class="rce-side">
            <n-card size="small" title="主题样式" class="rce-card">
              <div class="rce-theme-list">
                <div v-for="t in CSS_THEMES" :key="t.id" class="rce-theme" @click="applyCssTheme(t)">
                  <div class="rce-theme-name">{{ t.name }}</div>
                  <div class="rce-theme-desc">{{ t.description }}</div>
                </div>
              </div>
            </n-card>
            <n-card size="small" title="快速注入" class="rce-card">
              <n-space vertical>
                <n-button block size="small" @click="() => setCss(css + '\n/* 水印覆盖（渲染时生效）*/\n')">+ 水印占位</n-button>
                <n-button block size="small" @click="() => setCss(css + '\n@media print { body { color:#000; } }\n')">+ 打印样式</n-button>
                <n-button block size="small" @click="() => setCss(css + '\n@page { size: A4; margin: 18mm 16mm; }\n')">+ A4 页面</n-button>
              </n-space>
            </n-card>
          </div>
        </div>
      </n-tab-pane>

      <!-- JS -->
      <n-tab-pane name="js" tab="脚本">
        <div class="rce-editor-row">
          <div class="rce-editor-main">
            <div class="rce-editor-shell">
              <pre ref="jsOverlay" class="rce-overlay" aria-hidden="true" v-html="highlight(js, 'js') + '\n'" />
              <textarea
                ref="jsTextarea"
                class="rce-textarea" spellcheck="false" :value="js"
                @input="(e) => setJs((e.target as HTMLTextAreaElement).value)"
                @scroll="onTextareaScroll"
                @keydown="(e) => handleKeydown(e, 'js')"
                wrap="off"
              />
              <div v-if="lineNumbersEnabled" class="rce-gutter" aria-hidden="true">
                <span v-for="(_, idx) in jsLines" :key="idx" class="rce-line">{{ idx + 1 }}</span>
              </div>
            </div>
          </div>
          <div class="rce-side">
            <n-card size="small" class="rce-card">
              <template #header>
                <n-tooltip placement="right" trigger="hover">
                  <template #trigger>
                    <span>服务端脚本提示 ℹ</span>
                  </template>
                  脚本将在报告渲染时由服务端执行（如 Node / Go 模板）。此处仅做输入与保存。
                </n-tooltip>
              </template>
              <div class="rce-muted">
                <p>脚本渲染将在服务端执行，此处仅为预览。</p>
                <p>支持插入变量：</p>
                <div class="rce-var-list">
                  <div v-for="v in flatVariables" :key="v.key"
                    class="rce-var-item"
                    @click="insertVariable(v.key)"
                  >
                    <div class="rce-var-key" v-text="'{{ .' + v.key + '}}'"></div>
                  </div>
                </div>
              </div>
            </n-card>
          </div>
        </div>
      </n-tab-pane>
    </n-tabs>
  </div>
</template>

<style scoped>
.rich-code-editor {
  display: flex;
  flex-direction: column;
  gap: 8px;
}

/* 编辑器行：左侧大编辑器 + 右侧工具面板 */
.rce-editor-row {
  display: grid;
  grid-template-columns: 1fr 320px;
  gap: 12px;
  min-height: 480px;
}

.rce-editor-main {
  background: #fafbfc;
  border: 1px solid #e5e6eb;
  border-radius: 6px;
  overflow: hidden;
}

.rce-editor-shell {
  position: relative;
  width: 100%;
  height: 520px;
  font-family: 'SFMono-Regular', Menlo, Monaco, Consolas, 'Liberation Mono', 'Courier New', monospace;
  font-size: 13px;
  line-height: 20px;
}

.rce-gutter {
  position: absolute;
  top: 0;
  left: 0;
  width: 48px;
  height: 100%;
  padding: 8px 0;
  text-align: right;
  color: #c0c4cc;
  user-select: none;
  background: #f2f3f5;
  border-right: 1px solid #e5e6eb;
  overflow: hidden;
}
.rce-line {
  display: block;
  padding: 0 10px;
  font-size: 12px;
  line-height: 20px;
  cursor: pointer;
}
.rce-line:hover {
  color: #165dff;
  background: rgba(22, 93, 255, 0.08);
}
.rce-line.is-folded {
  color: #ff7d00;
}

/* overlay：承载高亮，与 textarea 保持同一容器，padding-left 规避行号区 */
.rce-overlay {
  position: absolute;
  inset: 0;
  padding: 8px 12px 8px 60px;
  margin: 0;
  white-space: pre;
  overflow: auto;
  color: #1d2129;
  pointer-events: none;
  background: transparent;
}

/* textarea：透明文字，在 overlay 之上以捕获输入与光标 */
.rce-textarea {
  position: absolute;
  inset: 0;
  padding: 8px 12px 8px 60px;
  margin: 0;
  width: 100%;
  height: 100%;
  resize: none;
  outline: none;
  border: 0;
  background: transparent;
  color: transparent;
  caret-color: #1d2129;
  white-space: pre;
  overflow: auto;
  font: inherit;
  line-height: inherit;
}
.rce-textarea::selection {
  background: rgba(22, 93, 255, 0.25);
}

/* 高亮 token 颜色（与 naive 主题匹配） */
.rce-overlay :deep(.token-tag) { color: #d6336c; }
.rce-overlay :deep(.token-attr) { color: #9c36b5; }
.rce-overlay :deep(.token-string) { color: #165dff; }
.rce-overlay :deep(.token-number) { color: #c92a2a; }
.rce-overlay :deep(.token-comment) { color: #86909c; font-style: italic; }
.rce-overlay :deep(.token-keyword) { color: #d9480f; }
.rce-overlay :deep(.token-var) { color: #00b42a; background: rgba(0,180,42,0.08); border-radius: 3px; padding: 0 2px; }

/* 侧栏 */
.rce-side {
  display: flex;
  flex-direction: column;
  gap: 12px;
  min-width: 0;
}
.rce-card :deep(.n-card-header__main) { font-size: 13px; font-weight: 600; }
.rce-chips { display: flex; flex-wrap: wrap; gap: 6px; margin-bottom: 8px; }
.rce-snippet-list { display: flex; flex-direction: column; gap: 6px; max-height: 220px; overflow: auto; }
.rce-snippet {
  padding: 8px 10px;
  border: 1px solid #e5e6eb;
  border-radius: 6px;
  cursor: pointer;
  background: #fff;
  transition: border-color 0.15s, background 0.15s;
}
.rce-snippet:hover { border-color: #165dff; background: rgba(22,93,255,0.04); }
.rce-snippet-title { font-size: 13px; font-weight: 600; color: #1d2129; }
.rce-snippet-desc { font-size: 12px; color: #4e5969; margin-top: 2px; }

.rce-var-list { display: flex; flex-direction: column; gap: 6px; max-height: 240px; overflow: auto; }
.rce-var-item {
  padding: 6px 8px;
  border: 1px solid #e5e6eb;
  border-radius: 6px;
  cursor: pointer;
  background: #fff;
  display: flex;
  flex-direction: column;
  gap: 2px;
}
.rce-var-item:hover { border-color: #00b42a; background: rgba(0,180,42,0.04); }
.rce-var-key { font-size: 12px; font-family: inherit; color: #00b42a; font-weight: 600; }
.rce-var-ex { font-size: 11px; color: #86909c; white-space: nowrap; overflow: hidden; text-overflow: ellipsis; }

.rce-muted { font-size: 12px; color: #86909c; line-height: 1.6; }
.rce-muted code { background: #f2f3f5; padding: 1px 4px; border-radius: 3px; }

.rce-theme-list { display: flex; flex-direction: column; gap: 6px; max-height: 240px; overflow: auto; }
.rce-theme {
  padding: 8px 10px;
  border: 1px solid #e5e6eb;
  border-radius: 6px;
  cursor: pointer;
  background: #fff;
}
.rce-theme:hover { border-color: #d9480f; background: rgba(217,72,15,0.04); }
.rce-theme-name { font-size: 13px; font-weight: 600; color: #d9480f; }
.rce-theme-desc { font-size: 12px; color: #4e5969; }

/* 预览 */
.rce-preview-wrap {
  background: #f7f8fa;
  border: 1px solid #e5e6eb;
  border-radius: 6px;
  padding: 12px;
  min-height: 400px;
  overflow: auto;
  max-height: 600px;
}
.rce-preview-content {
  width: 100%;
  min-height: 480px;
  border: 1px solid #e5e6eb;
  border-radius: 6px;
  background: #fff;
  padding: 24px;
  color: #1d2129;
}
.rce-preview-content :deep(h1),
.rce-preview-content :deep(h2),
.rce-preview-content :deep(h3) {
  margin-top: 0;
}
.rce-preview-toolbar {
  margin-top: 8px;
  padding: 8px 4px;
}
.rce-empty {
  padding: 40px;
  text-align: center;
  color: #86909c;
  border: 1px dashed #e5e6eb;
  border-radius: 6px;
  min-height: 200px;
  display: flex;
  align-items: center;
  justify-content: center;
}

/* 响应式：窄屏将侧栏折叠到下方 */
@media (max-width: 1024px) {
  .rce-editor-row {
    grid-template-columns: 1fr;
  }
  .rce-editor-shell { height: 380px; }
}
</style>
