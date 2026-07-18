<script setup lang="ts">
/**
 * components/ReportStudio.vue
 *
 * 报告工作室 — 集成 PDF/Word/Excel/HTML 四种格式报告的
 * 预览、定制和导出功能。
 *
 * 四层定制：
 * 1. 可视化级 — 选择模板、配置布局区域
 * 2. 代码级 — 直接编辑 HTML 源码
 * 3. 样式级 — CSS 变量、主题、自定义样式
 * 4. 脚本级 — 安全沙箱内执行自定义脚本
 */

import { ref, computed, watch, onMounted, nextTick } from 'vue'
import { NTabs, NTabPane, NButton, NSelect, NInput, NInputNumber, NColorPicker,
  NSwitch, NTag, NSpace, NEmpty, NModal, NCollapse, NCollapseItem,
  NGrid, NGridItem, NDivider, useMessage } from 'naive-ui'
import type { ReportTemplate, ReportContext, ReportFormat, StyleConfig, WebGeneration } from '@/utils/reportEngine/types'
import { PRESET_REPORT_TEMPLATES, getTemplatesByFormat, getTemplateCategories } from '@/config/reportTemplates'
import { generateReport, downloadReport, getFormatLabel, getWebGenerationLabel, createDefaultStyle, toBackendTemplateType, fromBackendTemplateType } from '@/utils/reportEngine'
import { renderToIframe, renderToDocument, getLevelDescription, getGenerationDescription, type RenderConfig } from '@/utils/advancedRenderer'
import { useReportStore } from '@/stores/report'
import ReportPreviewModal from './ReportPreviewModal.vue'

const emit = defineEmits<{ (e: 'back'): void }>()

const message = useMessage()
const reportStore = useReportStore()

// ============ 状态 ============
const activeFormat = ref<ReportFormat>('pdf')
const selectedTemplateId = ref<string>('')
const templateSource = ref<'preset' | 'custom'>('preset')
const customizationLevel = ref<'visual' | 'code' | 'style' | 'script'>('visual')
const webGeneration = ref<WebGeneration>('web3')
const generating = ref(false)
const previewHtml = ref('')
const showPreviewModal = ref(false)
const zoomLevel = ref(100)
const fitWidth = ref(true)

// 自定义模板保存
const savingTemplate = ref(false)
const newTplName = ref('')
const newTplCode = ref('')
const showSaveDialog = ref(false)

// 样式配置
const styleConfig = ref<StyleConfig>(createDefaultStyle('pdf'))

// 代码级
const htmlCode = ref('')
const customCSS = ref('')

// 脚本级
const preProcessScript = ref('')
const postProcessScript = ref('')

// 预览 iframe
const previewIframe = ref<HTMLIFrameElement | null>(null)

// ============ 计算属性 ============
const categories = computed(() => getTemplateCategories())

const presetTemplates = computed(() => getTemplatesByFormat(activeFormat.value))

const backendTplType = computed(() => toBackendTemplateType(activeFormat.value))

const customTemplates = computed(() =>
  reportStore.templates.filter((t) => t.category === 'custom'),
)

const templates = computed(() => {
  if (templateSource.value === 'custom') {
    return customTemplates.value.map((t) => ({
      id: t.id,
      name: t.template_name,
      description: t.description || '',
      tags: typeof t.tags === 'string' ? t.tags.split(',').map((s) => s.trim()).filter(Boolean) : [],
    }))
  }
  return presetTemplates.value.map((t) => ({
    id: t.id,
    name: t.name,
    description: t.description,
    tags: t.tags || [],
  }))
})

const selectedTemplate = computed(() => {
  if (templateSource.value === 'custom') {
    const tpl = customTemplates.value.find((t) => t.id === selectedTemplateId.value)
    if (tpl) {
      let parsedLayout: Record<string, unknown> = {}
      if (tpl.layout_config) {
        try { parsedLayout = JSON.parse(tpl.layout_config) } catch { /* ignore */ }
      }
      return {
        id: tpl.id,
        name: tpl.template_name,
        description: tpl.description || '',
        entityType: tpl.entity_type || 'custom_report',
        format: fromBackendTemplateType(tpl.template_type || 'pdf'),
        style: createDefaultStyle(activeFormat.value),
        tags: typeof tpl.tags === 'string' ? tpl.tags.split(',').map((s) => s.trim()).filter(Boolean) : [],
        htmlContent: tpl.content || '',
        customCSS: (parsedLayout.customCSS as string) || '',
      } as ReportTemplate
    }
    return null
  }
  return PRESET_REPORT_TEMPLATES.find((t) => t.id === selectedTemplateId.value)
})

const zoomStyle = computed(() => ({
  transform: fitWidth.value ? 'none' : `scale(${zoomLevel.value / 100})`,
  transformOrigin: 'top center',
  width: fitWidth.value ? '100%' : `${zoomLevel.value}%`,
}))

// 示例数据
const sampleContext = computed<ReportContext>(() => ({
  entityType: selectedTemplate.value?.entityType || 'quality_report',
  title: selectedTemplate.value?.name || '示例报告',
  reportNo: 'RPT-' + Date.now().toString(36).toUpperCase(),
  generatedAt: new Date().toLocaleString('zh-CN'),
  generatedBy: 'Admin User',
  fields: {
    '项目名称': '某新能源储能并网监控系统项目',
    '项目编号': 'PWR-2026-209',
    '批次号': 'BATCH-2026-001',
    '产品名称': '储能逆变器 10kW',
    '规格型号': 'INV-10K-G2',
    '检验类型': 'FQC 成品检验',
    '检验日期': '2026-06-21',
    '检验员': '张三',
    '抽样数量': 20,
    '合格数量': 19,
    '不合格数量': 1,
    '合格率': '95%',
    '判定结果': '合格',
  },
  tables: [
    {
      key: 'inspection_items',
      title: '检验项目与结果',
      columns: [
        { key: 'no', label: '序号', align: 'center' as const },
        { key: 'item', label: '检验项'},
        { key: 'standard', label: '标准值'},
        { key: 'actual', label: '实测值'},
        { key: 'unit', label: '单位', align: 'center' as const },
        { key: 'result', label: '判定', align: 'center' as const },
      ],
      rows: [
        { no: 1, item: '外观检查', standard: '无划痕、变形', actual: '符合', unit: '-', result: '合格'},
        { no: 2, item: '尺寸测量', standard: '500×300×200mm', actual: '500×300×200mm', unit: 'mm', result: '合格'},
        { no: 3, item: '绝缘电阻', standard: '≥100MΩ', actual: '120MΩ', unit: 'MΩ', result: '合格'},
        { no: 4, item: '耐压测试', standard: '1500V/1min', actual: '通过', unit: 'V', result: '合格'},
        { no: 5, item: '效率测试', standard: '≥97%', actual: '97.3%', unit: '%', result: '合格'},
        { no: 6, item: '温升测试', standard: '≤80K', actual: '85K', unit: 'K', result: '不合格'},
      ],
      summary: { no: '合计', item: '6项', result: '5合格1不合格'},
    },
  ],
  signatures: [
    { label: '检验员', name: '张三', role: '质量工程师', date: '2026-06-21' },
    { label: '复核人', name: '李四', role: '质量主管', date: '2026-06-21' },
    { label: '批准人', name: '王五', role: '质量总监', date: '2026-06-21' },
  ],
}))

// ============ 方法 ============

function selectFormat(format: ReportFormat) {
  activeFormat.value = format
  styleConfig.value = createDefaultStyle(format)
  templateSource.value = 'preset'
  const firstTemplate = getTemplatesByFormat(format)[0]
  selectedTemplateId.value = firstTemplate?.id || ''
  zoomLevel.value = 100
  fitWidth.value = true
  updatePreview()
}

function selectTemplate(id: string) {
  selectedTemplateId.value = id
  if (templateSource.value === 'custom') {
    const tpl = customTemplates.value.find((t) => t.id === id)
    if (tpl) {
      styleConfig.value = createDefaultStyle(activeFormat.value)
      let parsedLayout: Record<string, unknown> = {}
      if (tpl.layout_config) {
        try { parsedLayout = JSON.parse(tpl.layout_config) } catch { /* ignore */ }
      }
      if (parsedLayout.styleConfig) {
        Object.assign(styleConfig.value, parsedLayout.styleConfig)
      }
      htmlCode.value = tpl.content || ''
      customCSS.value = (parsedLayout.customCSS as string) || ''
      preProcessScript.value = (parsedLayout.preProcessScript as string) || ''
      postProcessScript.value = (parsedLayout.postProcessScript as string) || ''
      if (tpl.theme_color) styleConfig.value.primaryColor = tpl.theme_color
    }
  } else {
    const tpl = PRESET_REPORT_TEMPLATES.find((t) => t.id === id)
    if (tpl) {
      styleConfig.value = { ...tpl.style }
      if (tpl.webGeneration) webGeneration.value = tpl.webGeneration
      if (tpl.htmlContent) htmlCode.value = tpl.htmlContent
      if (tpl.customCSS) customCSS.value = tpl.customCSS
      preProcessScript.value = ''
      postProcessScript.value = ''
    }
  }
  updatePreview()
}

function toggleTemplateSource() {
  const newSource = templateSource.value === 'preset' ? 'custom' : 'preset'
  templateSource.value = newSource
  if (newSource === 'custom') {
    reportStore.fetchTemplates({ category: 'custom', template_type: backendTplType.value, page_size: 50 }).then(() => {
      const first = customTemplates.value[0]
      selectedTemplateId.value = first?.id || ''
      if (first) selectTemplate(first.id)
      else {
        htmlCode.value = ''
        customCSS.value = ''
        preProcessScript.value = ''
        postProcessScript.value = ''
        updatePreview()
      }
    })
  } else {
    const firstTemplate = getTemplatesByFormat(activeFormat.value)[0]
    selectedTemplateId.value = firstTemplate?.id || ''
    selectTemplate(selectedTemplateId.value)
  }
}

function updatePreview() {
  nextTick(() => {
    const iframe = previewIframe.value
    if (!iframe) return
const config : RenderConfig = {
      level: customizationLevel.value,
      webGeneration: webGeneration.value,
      htmlContent: htmlCode.value || undefined,
      customCSS: customCSS.value || undefined,
      scripts: {
        preProcess: preProcessScript.value || undefined,
        postProcess: postProcessScript.value || undefined,
      },
      style: styleConfig.value,
    }

    renderToIframe(iframe, sampleContext.value, config)
  })
}

async function handleGenerate() {
  if (!selectedTemplate.value) {
    message.warning('请先选择一个模板')
    return
  }

  generating.value = true
  try {
    const template: ReportTemplate = {
      ...selectedTemplate.value,
      style: styleConfig.value,
      webGeneration: webGeneration.value,
      htmlContent: htmlCode.value || undefined,
      customCSS: customCSS.value || undefined,
    }

    const result = await generateReport({
      format: activeFormat.value,
      template,
      context: sampleContext.value,
      filename: `${sampleContext.value.title}_${sampleContext.value.reportNo}`,
    })

    downloadReport(result)
    message.success(`${getFormatLabel(activeFormat.value)} 已生成并下载（${(result.size / 1024).toFixed(1)} KB）`)
  } catch (e) {
    console.error('[ReportStudio] Generation failed:', e)
    message.error('生成失败: ' + (e as Error).message)
  } finally {
    generating.value = false
  }
}

// 样式预设
const stylePresets = [
  { name: '蓝色商务', style: { primaryColor: '#165DFF', secondaryColor: '#00B42A', textColor: '#1D2129', backgroundColor: '#FFFFFF', borderColor: '#E5E6EB' } },
  { name: '绿色质检', style: { primaryColor: '#00B42A', secondaryColor: '#165DFF', textColor: '#1D2129', backgroundColor: '#FFFFFF', borderColor: '#E5E6EB' } },
  { name: '橙色警示', style: { primaryColor: '#FF9A2E', secondaryColor: '#F53F3F', textColor: '#1D2129', backgroundColor: '#FFFFFF', borderColor: '#E5E6EB' } },
  { name: '紫色高端', style: { primaryColor: '#722ED1', secondaryColor: '#165DFF', textColor: '#1D2129', backgroundColor: '#FFFFFF', borderColor: '#E5E6EB' } },
  { name: '暗色科技', style: { primaryColor: '#165DFF', secondaryColor: '#00B42A', textColor: '#E5EAF3', backgroundColor: '#101418', borderColor: '#2A323D' } },
]

function applyStylePreset(preset: typeof stylePresets[0]) {
  Object.assign(styleConfig.value, preset.style)
  updatePreview()
}

// 代码片段
const codeSnippets = [
  { label: '表格', code: '<table style="width:100%;border-collapse:collapse;"><tr><th style="border:1px solid #ddd;padding:8px;">表头</th></tr><tr><td style="border:1px solid #ddd;padding:8px;">数据</td></tr></table>'},
  { label: '字段标签', code: '<div style="display:flex;justify-content:space-between;padding:8px 0;border-bottom:1px solid #eee;"><span style="color:#666;">字段名:</span><span style="font-weight:600;">字段值</span></div>'},
  { label: '标题', code: '<h2 style="color:#165DFF;border-left:4px solid #165DFF;padding-left:8px;">章节标题</h2>'},
  { label: '分割线', code: '<hr style="border:none;border-top:2px solid #165DFF;margin:16px 0;" />'},
  { label: '提示框', code: '<div style="background:#E8F3FF;border:1px solid #165DFF;border-radius:8px;padding:12px;color:#165DFF;">💡 提示信息</div>'},
  { label: '模板变量', code: '<span style="color:#165DFF;font-weight:600;">{{.FieldName}}</span>'},
]

function insertSnippet(snippet: typeof codeSnippets[0]) {
  htmlCode.value += snippet.code
  updatePreview()
}

function zoomIn() {
  fitWidth.value = false
  zoomLevel.value = Math.min(300, zoomLevel.value + 25)
}

function zoomOut() {
  fitWidth.value = false
  zoomLevel.value = Math.max(25, zoomLevel.value - 25)
}

function resetZoom() {
  zoomLevel.value = 100
  fitWidth.value = true
}

function openSaveDialog() {
  newTplName.value = selectedTemplate.value?.name ? `${selectedTemplate.value.name} (定制)` : '我的报告模板'
  newTplCode.value = `custom_${activeFormat.value}_${Date.now().toString(36)}`
  showSaveDialog.value = true
}

async function saveAsCustomTemplate() {
  if (!newTplName.value.trim()) {
    message.warning('请输入模板名称')
    return
  }
  savingTemplate.value = true
  try {
    const layoutConfig = JSON.stringify({
      styleConfig: { ...styleConfig.value },
      customCSS: customCSS.value,
      preProcessScript: preProcessScript.value,
      postProcessScript: postProcessScript.value,
      webGeneration: webGeneration.value,
    })
    await reportStore.createTpl({
      template_name: newTplName.value.trim(),
      template_code: newTplCode.value.trim() || `custom_${Date.now()}`,
      entity_type: 'custom_report',
      template_type: backendTplType.value,
      content: htmlCode.value || '',
      layout_config: layoutConfig,
      theme_color: styleConfig.value.primaryColor,
      description: `基于 ${selectedTemplate.value?.name || '默认模板'} 定制，${getFormatLabel(activeFormat.value)}格式`,
      tags: `自定义,${getFormatLabel(activeFormat.value)}`,
      category: 'custom',
    })
    message.success('模板已保存')
    showSaveDialog.value = false
    templateSource.value = 'custom'
    reportStore.fetchTemplates({ category: 'custom', page_size: 50 })
  } catch (e) {
    message.error('保存失败: ' + (e as Error).message)
  } finally {
    savingTemplate.value = false
  }
}

function openFullPreview() {
  if (!selectedTemplate.value) {
    message.warning('请先选择一个模板')
    return
  }
  const config: RenderConfig = {
    level: customizationLevel.value,
    webGeneration: webGeneration.value,
    htmlContent: htmlCode.value || undefined,
    customCSS: customCSS.value || undefined,
    scripts: {
      preProcess: preProcessScript.value || undefined,
      postProcess: postProcessScript.value || undefined,
    },
    style: styleConfig.value,
  }
  previewHtml.value = renderToDocument(sampleContext.value, config)
  showPreviewModal.value = true
}

// 监听变化更新预览
watch([customizationLevel, webGeneration, htmlCode, customCSS, preProcessScript, postProcessScript, styleConfig], updatePreview, { deep: true })

watch(activeFormat, () => {
  zoomLevel.value = 100
  fitWidth.value = true
})

onMounted(() => {
  selectFormat('pdf')
})
</script>

<template>
  <div class="report-studio">
    <!-- 顶部格式选择 -->
    <div class="studio-header">
      <div class="studio-header-left">
        <button class="back-btn" @click="emit('back')">← 返回</button>
        <h2 class="studio-title">报告工作室</h2>
      </div>
      <p class="studio-subtitle">PDF / Word / Excel / HTML 四格式 · 可视化/代码/样式/脚本 四层定制</p>
    </div>

    <!-- 格式选择卡片 -->
    <div class="format-cards">
      <div v-for="cat in categories" :key="cat.key"
class="format-card" :class="{ active: activeFormat === cat.key }"
        @click="selectFormat(cat.key as ReportFormat)"
      >
        <div class="format-icon">{{ cat.icon }}</div>
        <div class="format-info">
          <div class="format-name">{{ cat.label }}</div>
          <div class="format-count">{{ cat.count }} 个模板</div>
        </div>
      </div>
    </div>

    <div class="studio-body">
      <!-- 左侧：模板列表 -->
      <div class="studio-left">
        <div class="panel-title-row">
          <div class="panel-title" style="margin-bottom:0;border-bottom:none;">模板库</div>
          <NSelect
            :value="templateSource"
            size="tiny"
            style="width: 100px"
            :options="[
              { label: '预置', value: 'preset' },
              { label: '自定义', value: 'custom' },
            ]"
            @update:value="toggleTemplateSource"
          />
        </div>
        <div v-if="selectedTemplate" class="current-tpl-info">
          <NTag size="small" type="info" round>{{ selectedTemplate.name }}</NTag>
          <NButton size="tiny" quaternary @click="openSaveDialog">
            <template #icon>
              <svg width="12" height="12" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M19 21H5a2 2 0 0 1-2-2V5a2 2 0 0 1 2-2h11l5 5v11a2 2 0 0 1-2 2z"/><polyline points="17 21 17 13 7 13 7 21"/><polyline points="7 3 7 8 15 8"/></svg>
            </template>
            保存
          </NButton>
        </div>
        <div class="template-list">
          <div v-for="tpl in templates" :key="tpl.id"
class="template-item" :class="{ selected: selectedTemplateId === tpl.id }"
            @click="selectTemplate(tpl.id)"
          >
            <div class="template-name">{{ tpl.name }}</div>
            <div class="template-desc">{{ tpl.description }}</div>
            <div class="template-tags">
              <NTag v-for="tag in (tpl.tags || []).slice(0, 3)" :key="tag" size="small" round>{{ tag }}</NTag>
            </div>
          </div>
          <NEmpty v-if="templates.length === 0" :description="templateSource === 'custom' ? '暂无自定义模板，定制后可保存' : '暂无模板'" />
        </div>
      </div>

      <!-- 中间：预览区 -->
      <div class="studio-center">
        <div class="preview-toolbar">
          <div class="zoom-controls">
            <NButton size="tiny" quaternary @click="zoomOut" :disabled="zoomLevel <= 25">
              <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><circle cx="11" cy="11" r="8"/><line x1="21" y1="21" x2="16.65" y2="16.65"/><line x1="8" y1="11" x2="14" y2="11"/></svg>
            </NButton>
            <NButton size="tiny" quaternary @click="resetZoom" :type="fitWidth ? 'primary' : 'default'">
              {{ fitWidth ? '适配宽度' : zoomLevel + '%' }}
            </NButton>
            <NButton size="tiny" quaternary @click="zoomIn" :disabled="zoomLevel >= 300">
              <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><circle cx="11" cy="11" r="8"/><line x1="21" y1="21" x2="16.65" y2="16.65"/><line x1="11" y1="8" x2="11" y2="14"/><line x1="8" y1="11" x2="14" y2="11"/></svg>
            </NButton>
          </div>
          <NSpace>
            <NButton size="small" @click="openFullPreview" :disabled="!selectedTemplate">全屏预览</NButton>
            <NButton size="small" type="primary" @click="handleGenerate" :loading="generating" :disabled="!selectedTemplate">
              生成 {{ getFormatLabel(activeFormat) }}
            </NButton>
          </NSpace>
        </div>
        <div class="preview-container">
          <div class="preview-scroll">
            <div class="preview-wrapper" :style="zoomStyle">
              <iframe ref="previewIframe" class="preview-iframe" sandbox="allow-same-origin allow-scripts" />
            </div>
          </div>
        </div>
      </div>

      <!-- 右侧：定制面板 -->
      <div class="studio-right">
        <NTabs v-model:value="customizationLevel" type="line" animated>
          <!-- 可视化级 -->
          <NTabPane name="visual" tab="可视化">
            <div class="custom-panel">
              <div class="custom-desc">{{ getLevelDescription('visual') }}</div>
              <NCollapse>
                <NCollapseItem title="样式预设" name="presets">
                  <div class="preset-grid">
                    <div v-for="preset in stylePresets" :key="preset.name"
                      class="preset-item"
                      @click="applyStylePreset(preset)"
                    >
                      <div class="preset-colors">
                        <div class="preset-color" :style="{ background: preset.style.primaryColor }"></div>
                        <div class="preset-color" :style="{ background: preset.style.secondaryColor }"></div>
                        <div class="preset-color" :style="{ background: preset.style.backgroundColor, border: '1px solid #ddd' }"></div>
                      </div>
                      <div class="preset-name">{{ preset.name }}</div>
                    </div>
                  </div>
                </NCollapseItem>
                <NCollapseItem title="颜色配置" name="colors">
                  <NGrid :cols="2" :x-gap="12" :y-gap="8">
                    <NGridItem><div class="prop-label">主色调</div><NColorPicker v-model:value="styleConfig.primaryColor" /></NGridItem>
                    <NGridItem><div class="prop-label">辅助色</div><NColorPicker v-model:value="styleConfig.secondaryColor" /></NGridItem>
                    <NGridItem><div class="prop-label">文字颜色</div><NColorPicker v-model:value="styleConfig.textColor" /></NGridItem>
                    <NGridItem><div class="prop-label">背景色</div><NColorPicker v-model:value="styleConfig.backgroundColor" /></NGridItem>
                    <NGridItem><div class="prop-label">边框色</div><NColorPicker v-model:value="styleConfig.borderColor" /></NGridItem>
                  </NGrid>
                </NCollapseItem>
                <NCollapseItem title="排版配置" name="layout">
                  <NGrid :cols="2" :x-gap="12" :y-gap="8">
                    <NGridItem><div class="prop-label">标题字号</div><NInputNumber v-model:value="styleConfig.titleFontSize" :min="10" :max="48" /></NGridItem>
                    <NGridItem><div class="prop-label">正文字号</div><NInputNumber v-model:value="styleConfig.bodyFontSize" :min="8" :max="24" /></NGridItem>
                    <NGridItem><div class="prop-label">页边距(mm)</div><NInputNumber v-model:value="styleConfig.margin" :min="5" :max="40" /></NGridItem>
                    <NGridItem><div class="prop-label">显示页码</div><NSwitch v-model:value="styleConfig.showPageNumber" /></NGridItem>
                  </NGrid>
                  <div class="prop-label" style="margin-top:8px">水印文字</div>
                  <NInput v-model:value="styleConfig.watermark" placeholder="如：机密 / 草稿" />
                </NCollapseItem>
                <NCollapseItem title="Web 代次" name="webgen">
                  <div class="custom-desc">{{ getGenerationDescription(webGeneration) }}</div>
                  <NSelect v-model:value="webGeneration"
                    :options="[
                      { label: getWebGenerationLabel('web2'), value: 'web2' },
                      { label: getWebGenerationLabel('web3'), value: 'web3' },
                      { label: getWebGenerationLabel('web4'), value: 'web4' },
                    ]"
                  />
                </NCollapseItem>
              </NCollapse>
            </div>
          </NTabPane>

          <!-- 代码级 -->
          <NTabPane name="code" tab="代码">
            <div class="custom-panel">
              <div class="custom-desc">{{ getLevelDescription('code') }}</div>
              <div class="snippet-bar">
                <NButton v-for="snip in codeSnippets" :key="snip.label" size="tiny" @click="insertSnippet(snip)">{{ snip.label }}</NButton>
              </div>
              <div class="prop-label">HTML 源码编辑</div>
              <NInput v-model:value="htmlCode"
type="textarea" :rows="18"
                placeholder="在此编辑 HTML 源码，支持模板变量 {{.FieldName}}"
                style="font-family: 'Consolas', 'Monaco', monospace; font-size: 12px;"
              />
            </div>
          </NTabPane>

          <!-- 样式级 -->
          <NTabPane name="style" tab="样式">
            <div class="custom-panel">
              <div class="custom-desc">{{ getLevelDescription('style') }}</div>
              <NCollapse default-expanded-names="css">
                <NCollapseItem title="颜色配置" name="colors">
                  <NGrid :cols="2" :x-gap="12" :y-gap="8">
                    <NGridItem><div class="prop-label">主色调</div><NColorPicker v-model:value="styleConfig.primaryColor" /></NGridItem>
                    <NGridItem><div class="prop-label">辅助色</div><NColorPicker v-model:value="styleConfig.secondaryColor" /></NGridItem>
                    <NGridItem><div class="prop-label">文字颜色</div><NColorPicker v-model:value="styleConfig.textColor" /></NGridItem>
                    <NGridItem><div class="prop-label">背景色</div><NColorPicker v-model:value="styleConfig.backgroundColor" /></NGridItem>
                  </NGrid>
                </NCollapseItem>
                <NCollapseItem title="自定义 CSS" name="css">
                  <NInput v-model:value="customCSS"
type="textarea" :rows="12"
                    placeholder="在此编写自定义 CSS，将注入到报告样式中。已净化 expression/@import/behavior。"
                    style="font-family: 'Consolas', 'Monaco', monospace; font-size: 12px;"
                  />
                </NCollapseItem>
              </NCollapse>
            </div>
          </NTabPane>

          <!-- 脚本级 -->
          <NTabPane name="script" tab="脚本">
            <div class="custom-panel">
              <div class="custom-desc">{{ getLevelDescription('script') }}</div>
              <div class="prop-label">数据预处理脚本（渲染前执行）</div>
              <NInput v-model:value="preProcessScript"
type="textarea" :rows="6"
                placeholder="// 在安全沙箱中执行，可修改 context 对象&#10;// context.fields.NewField = context.fields.OldField * 2;"
                style="font-family: 'Consolas', 'Monaco', monospace; font-size: 12px;"
              />
              <NDivider />
              <div class="prop-label">后处理脚本（渲染后执行）</div>
              <NInput v-model:value="postProcessScript"
type="textarea" :rows="6"
                placeholder="// 在安全沙箱中执行，用于添加交互逻辑&#10;// document.querySelectorAll('.ar-field').forEach(el => el.addEventListener('click', () => alert(el.textContent)));"
                style="font-family: 'Consolas', 'Monaco', monospace; font-size: 12px;"
              />
              <NDivider />
              <NTag type="warning" size="small">脚本在 sandbox iframe 中执行，已移除 eval/Function/cookie/location 等危险 API</NTag>
            </div>
          </NTabPane>
        </NTabs>
      </div>
    </div>

    <!-- 全屏预览弹窗 -->
    <ReportPreviewModal
      :show="showPreviewModal"
      @update:show="showPreviewModal = $event"
      :html="previewHtml"
      :title="`${selectedTemplate?.name || '报告'} - ${getFormatLabel(activeFormat)} 预览`"
      :format="activeFormat"
      :filename="`${sampleContext.title}_${sampleContext.reportNo}.html`"
      :show-format-selector="false"
      @download="handleGenerate"
    />

    <!-- 保存模板对话框 -->
    <NModal v-model:show="showSaveDialog" preset="card" title="保存为自定义模板" :style="{ width: '480px' }">
      <NSpace vertical :size="12">
        <div>
          <div class="prop-label">模板名称</div>
          <NInput v-model:value="newTplName" placeholder="请输入模板名称" />
        </div>
        <div>
          <div class="prop-label">模板编码</div>
          <NInput v-model:value="newTplCode" placeholder="唯一编码，如 custom_pdf_001" />
        </div>
        <NTag size="small" type="info">当前定制的 HTML/CSS/样式/脚本配置将一并保存</NTag>
      </NSpace>
      <template #footer>
        <NSpace justify="end">
          <NButton @click="showSaveDialog = false">取消</NButton>
          <NButton type="primary" :loading="savingTemplate" @click="saveAsCustomTemplate">保存</NButton>
        </NSpace>
      </template>
    </NModal>
  </div>
</template>

<style scoped>
.report-studio {
  height: 100%;
  display: flex;
  flex-direction: column;
  background: var(--body-bg, #f5f7fa);
  overflow: hidden;
}

.studio-header {
  padding: 16px 24px;
  background: var(--card-bg, #fff);
  border-bottom: 1px solid var(--border-color, #e5e6eb);
}
.studio-header-left { display: flex; align-items: center; gap: 12px; }
.back-btn {
  padding: 6px 14px; font-size: 14px; border: 1px solid var(--border-color, #e5e6eb);
  border-radius: 6px; background: var(--card-bg, #fff); color: var(--text-1, #1d2129);
  cursor: pointer; transition: all 0.2s; white-space: nowrap;
}
.back-btn:hover { border-color: #165DFF; color: #165DFF; background: rgba(22, 93, 255, 0.05); }
.studio-title { margin: 0; font-size: 20px; font-weight: 700; color: var(--text-1, #1d2129); }
.studio-subtitle { margin: 4px 0 0; font-size: 12px; color: var(--text-3, #86909c); }

.format-cards {
  display: flex;
  gap: 12px;
  padding: 12px 24px;
  background: var(--card-bg, #fff);
  border-bottom: 1px solid var(--border-color, #e5e6eb);
}
.format-card {
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 10px 16px;
  border: 2px solid var(--border-color, #e5e6eb);
  border-radius: 10px;
  cursor: pointer;
  transition: all 0.2s;
  background: var(--card-bg, #fff);
}
.format-card:hover { border-color: #165DFF; transform: translateY(-1px); }
.format-card.active { border-color: #165DFF; background: rgba(22, 93, 255, 0.05); }
.format-icon { font-size: 28px; }
.format-name { font-size: 14px; font-weight: 600; color: var(--text-1, #1d2129); }
.format-count { font-size: 11px; color: var(--text-3, #86909c); }

.studio-body {
  flex: 1;
  display: flex;
  gap: 1px;
  background: var(--border-color, #e5e6eb);
  overflow: hidden;
}

.studio-left, .studio-right {
  background: var(--card-bg, #fff);
  overflow-y: auto;
  padding: 12px;
}
.studio-left { width: 280px; flex-shrink: 0; }
.studio-right { width: 360px; flex-shrink: 0; }

.studio-center {
  flex: 1;
  background: var(--card-bg, #fff);
  display: flex;
  flex-direction: column;
  overflow: hidden;
}

.panel-title {
  font-size: 14px;
  font-weight: 600;
  color: var(--text-1, #1d2129);
  margin-bottom: 12px;
  padding-bottom: 8px;
  border-bottom: 1px solid var(--border-color, #e5e6eb);
}

.template-list {
  display: flex;
  flex-direction: column;
  gap: 8px;
}
.template-item {
  padding: 12px;
  border: 1px solid var(--border-color, #e5e6eb);
  border-radius: 8px;
  cursor: pointer;
  transition: all 0.2s;
}
.template-item:hover { border-color: #165DFF; background: rgba(22, 93, 255, 0.03); }
.template-item.selected { border-color: #165DFF; background: rgba(22, 93, 255, 0.08); }
.template-name { font-size: 13px; font-weight: 600; color: var(--text-1, #1d2129); margin-bottom: 4px; }
.template-desc { font-size: 11px; color: var(--text-3, #86909c); line-height: 1.5; margin-bottom: 6px; display: -webkit-box; -webkit-line-clamp: 2; -webkit-box-orient: vertical; overflow: hidden; }
.template-tags { display: flex; gap: 4px; flex-wrap: wrap; }

.preview-toolbar {
  padding: 8px 16px;
  border-bottom: 1px solid var(--border-color, #e5e6eb);
  display: flex;
  justify-content: space-between !important;
  align-items: center;
  flex-shrink: 0;
}
.preview-container {
  flex: 1;
  overflow: hidden;
  background: #f0f2f5;
  display: flex;
  flex-direction: column;
}
.preview-iframe {
  width: 100%;
  height: 100%;
  min-height: 1123px;
  border: none;
  border-radius: 8px;
  background: #fff;
}

.custom-panel { padding: 4px 0; }
.custom-desc {
  font-size: 12px;
  color: var(--text-3, #86909c);
  line-height: 1.6;
  margin-bottom: 12px;
  padding: 8px 10px;
  background: rgba(22, 93, 255, 0.04);
  border-radius: 6px;
  border-left: 3px solid #165DFF;
}

.snippet-bar {
  display: flex;
  flex-wrap: wrap;
  gap: 4px;
  margin-bottom: 12px;
}

.prop-label {
  font-size: 12px;
  color: var(--text-2, #4e5969);
  margin-bottom: 4px;
  margin-top: 4px;
}

.preset-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(100px, 1fr));
  gap: 8px;
}
.preset-item {
  padding: 8px;
  border: 1px solid var(--border-color, #e5e6eb);
  border-radius: 6px;
  cursor: pointer;
  text-align: center;
  transition: all 0.2s;
}
.preset-item:hover { border-color: #165DFF; }
.preset-colors { display: flex; gap: 4px; justify-content: center; margin-bottom: 6px; }
.preset-color { width: 20px; height: 20px; border-radius: 4px; }
.preset-name { font-size: 11px; color: var(--text-2, #4e5969); }

.panel-title-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-bottom: 8px;
  padding-bottom: 8px;
  border-bottom: 1px solid var(--border-color, #e5e6eb);
}

.current-tpl-info {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 6px 8px;
  margin-bottom: 8px;
  background: rgba(22, 93, 255, 0.04);
  border-radius: 6px;
}

.zoom-controls {
  display: flex;
  align-items: center;
  gap: 2px;
  background: var(--body-bg, #f5f7fa);
  border-radius: 6px;
  padding: 2px;
}

.preview-scroll {
  width: 100%;
  height: 100%;
  overflow: auto;
  display: flex;
  justify-content: center;
  padding: 16px 0;
}

.preview-wrapper {
  transition: transform 0.15s ease, width 0.15s ease;
  min-width: 794px;
}

.preview-wrapper :deep(.preview-iframe) {
  box-shadow: 0 2px 12px rgba(0, 0, 0, 0.08);
}
</style>
