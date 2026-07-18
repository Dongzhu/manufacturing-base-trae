import { defineStore, acceptHMRUpdate } from 'pinia'
import { ref, computed } from 'vue'
import type { ReportFormat } from '@/utils/reportEngine/types'
import {
  listCustomTemplates,
  getCustomTemplate,
  createCustomTemplate,
  updateCustomTemplate,
  deleteCustomTemplate,
  cloneTemplate,
  publishTemplate,
  deprecateTemplate,
  archiveTemplate,
  listTemplateVersions,
  rollbackTemplateVersion,
  renderTemplate,
  renderTemplateAdvanced,
  type CustomTemplate,
  type TemplateVersion,
  type ListTemplatesParams,
  type CreateTemplateInput,
  type UpdateTemplateInput,
} from '@/api/templates'
import {
  listTemplateBindings,
  resolveTemplateBinding,
  previewByBinding,
  generateByBinding,
  listBusinessReports,
  type TemplateBinding,
  type BusinessContext,
  type ResolveResult,
  type RenderResult as BindingRenderResult,
  type BusinessObjectReport,
} from '@/api/template-bindings'

export interface ReportEntityRef {
  entityType: string
  entityId: string
  context?: BusinessContext
}

export const useReportStore = defineStore('report', () => {
  const templates = ref<CustomTemplate[]>([])
  const templatesLoading = ref(false)
  const templatesTotal = ref(0)
  const currentTemplate = ref<CustomTemplate | null>(null)
  const templateVersions = ref<TemplateVersion[]>([])
  const versionsLoading = ref(false)

  const bindings = ref<TemplateBinding[]>([])
  const bindingsLoading = ref(false)
  const resolvedBinding = ref<ResolveResult | null>(null)
  const resolvingBinding = ref(false)

  const previewHtml = ref('')
  const previewLoading = ref(false)
  const previewError = ref<string | null>(null)
  const showPreview = ref(false)
  const selectedFormat = ref<ReportFormat>('html')

  const currentEntity = ref<ReportEntityRef | null>(null)
  const reportHistory = ref<BusinessObjectReport[]>([])
  const historyLoading = ref(false)

  const activeTemplates = computed(() =>
    templates.value.filter((t) => t.status === 'active' || t.status === 'draft'),
  )

  const defaultTemplate = computed(() =>
    templates.value.find((t) => t.is_default && t.status === 'active'),
  )

  async function fetchTemplates(params?: ListTemplatesParams) {
    templatesLoading.value = true
    try {
      const res = await listCustomTemplates(params)
      templates.value = res.items
      templatesTotal.value = res.total
      return res
    } finally {
      templatesLoading.value = false
    }
  }

  async function fetchTemplate(id: string) {
    const tpl = await getCustomTemplate(id)
    currentTemplate.value = tpl
    return tpl
  }

  async function createTpl(data: CreateTemplateInput) {
    const tpl = await createCustomTemplate(data)
    await fetchTemplates()
    return tpl
  }

  async function updateTpl(id: string, data: UpdateTemplateInput) {
    const tpl = await updateCustomTemplate(id, data)
    if (currentTemplate.value?.id === id) {
      currentTemplate.value = tpl
    }
    await fetchTemplates()
    return tpl
  }

  async function deleteTpl(id: string) {
    await deleteCustomTemplate(id)
    if (currentTemplate.value?.id === id) {
      currentTemplate.value = null
    }
    await fetchTemplates()
  }

  async function cloneTpl(id: string, newCode?: string) {
    const tpl = await cloneTemplate(id, newCode)
    await fetchTemplates()
    return tpl
  }

  async function publishTpl(id: string) {
    const tpl = await publishTemplate(id)
    if (currentTemplate.value?.id === id) {
      currentTemplate.value = tpl
    }
    await fetchTemplates()
    return tpl
  }

  async function deprecateTpl(id: string) {
    const tpl = await deprecateTemplate(id)
    if (currentTemplate.value?.id === id) {
      currentTemplate.value = tpl
    }
    await fetchTemplates()
    return tpl
  }

  async function archiveTpl(id: string) {
    const tpl = await archiveTemplate(id)
    if (currentTemplate.value?.id === id) {
      currentTemplate.value = tpl
    }
    await fetchTemplates()
    return tpl
  }

  async function fetchVersions(id: string) {
    versionsLoading.value = true
    try {
      templateVersions.value = await listTemplateVersions(id)
      return templateVersions.value
    } finally {
      versionsLoading.value = false
    }
  }

  async function rollbackVersion(id: string, version: number) {
    const tpl = await rollbackTemplateVersion(id, version)
    if (currentTemplate.value?.id === id) {
      currentTemplate.value = tpl
    }
    await fetchVersions(id)
    await fetchTemplates()
    return tpl
  }

  async function previewTpl(
    id: string,
    context: Record<string, unknown>,
    content?: string,
  ) {
    previewLoading.value = true
    previewError.value = null
    try {
      const res = await renderTemplate(id, context, content)
      previewHtml.value = res.html
      showPreview.value = true
      return res.html
    } catch (e) {
      previewError.value = e instanceof Error ? e.message : '预览失败'
      throw e
    } finally {
      previewLoading.value = false
    }
  }

  async function previewTplAdvanced(
    entityType: string,
    context: Record<string, unknown>,
    overrides?: { css_override?: string; js_override?: string; html_template?: string; theme_color?: string },
  ) {
    previewLoading.value = true
    previewError.value = null
    try {
      const res = await renderTemplateAdvanced(entityType, context, overrides)
      previewHtml.value = res.html
      showPreview.value = true
      return res.html
    } catch (e) {
      previewError.value = e instanceof Error ? e.message : '预览失败'
      throw e
    } finally {
      previewLoading.value = false
    }
  }

  async function fetchBindings(entityType?: string, projectId?: string) {
    bindingsLoading.value = true
    try {
      bindings.value = await listTemplateBindings({
        entity_type: entityType,
        project_id: projectId,
        enabled: true,
      })
      return bindings.value
    } finally {
      bindingsLoading.value = false
    }
  }

  async function resolveForEntity(entityType: string, entityId: string, context?: BusinessContext) {
    resolvingBinding.value = true
    currentEntity.value = { entityType, entityId, context }
    try {
      resolvedBinding.value = await resolveTemplateBinding(entityType, entityId, context)
      return resolvedBinding.value
    } finally {
      resolvingBinding.value = false
    }
  }

  async function previewForBinding(bindingId?: string) {
    if (!currentEntity.value) throw new Error('未设置当前实体')
    previewLoading.value = true
    previewError.value = null
    try {
      const res = await previewByBinding(
        currentEntity.value.entityType,
        currentEntity.value.entityId,
        currentEntity.value.context,
        bindingId,
      )
      previewHtml.value = res.html
      showPreview.value = true
      return res
    } catch (e) {
      previewError.value = e instanceof Error ? e.message : '预览失败'
      throw e
    } finally {
      previewLoading.value = false
    }
  }

  async function generateForBinding(bindingId?: string): Promise<BindingRenderResult> {
    if (!currentEntity.value) throw new Error('未设置当前实体')
    try {
      const res = await generateByBinding(
        currentEntity.value.entityType,
        currentEntity.value.entityId,
        currentEntity.value.context,
        bindingId,
      )
      await fetchHistory()
      return res
    } catch (e) {
      throw e instanceof Error ? e : new Error('生成失败')
    }
  }

  async function fetchHistory() {
    if (!currentEntity.value) return
    historyLoading.value = true
    try {
      reportHistory.value = await listBusinessReports({
        entity_type: currentEntity.value.entityType,
        entity_id: currentEntity.value.entityId,
        page_size: 20,
      })
      return reportHistory.value
    } finally {
      historyLoading.value = false
    }
  }

  function closePreview() {
    showPreview.value = false
  }

  function setFormat(format: ReportFormat) {
    selectedFormat.value = format
  }

  function setCurrentEntity(entityType: string, entityId: string, context?: BusinessContext) {
    currentEntity.value = { entityType, entityId, context }
    resolvedBinding.value = null
    reportHistory.value = []
  }

  function clearCurrentEntity() {
    currentEntity.value = null
    resolvedBinding.value = null
    reportHistory.value = []
    previewHtml.value = ''
  }

  function $reset() {
    templates.value = []
    templatesLoading.value = false
    templatesTotal.value = 0
    currentTemplate.value = null
    templateVersions.value = []
    versionsLoading.value = false
    bindings.value = []
    bindingsLoading.value = false
    resolvedBinding.value = null
    resolvingBinding.value = false
    previewHtml.value = ''
    previewLoading.value = false
    previewError.value = null
    showPreview.value = false
    selectedFormat.value = 'html'
    currentEntity.value = null
    reportHistory.value = []
    historyLoading.value = false
  }

  return {
    templates,
    templatesLoading,
    templatesTotal,
    currentTemplate,
    templateVersions,
    versionsLoading,
    bindings,
    bindingsLoading,
    resolvedBinding,
    resolvingBinding,
    previewHtml,
    previewLoading,
    previewError,
    showPreview,
    selectedFormat,
    currentEntity,
    reportHistory,
    historyLoading,
    activeTemplates,
    defaultTemplate,

    fetchTemplates,
    fetchTemplate,
    createTpl,
    updateTpl,
    deleteTpl,
    cloneTpl,
    publishTpl,
    deprecateTpl,
    archiveTpl,
    fetchVersions,
    rollbackVersion,
    previewTpl,
    previewTplAdvanced,
    fetchBindings,
    resolveForEntity,
    previewForBinding,
    generateForBinding,
    fetchHistory,
    closePreview,
    setFormat,
    setCurrentEntity,
    clearCurrentEntity,
    $reset,
  }
})

if (import.meta.hot) {
  import.meta.hot.accept(acceptHMRUpdate(useReportStore, import.meta.hot))
}
