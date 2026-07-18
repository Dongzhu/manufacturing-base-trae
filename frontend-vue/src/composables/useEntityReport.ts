import { ref, computed, watch } from 'vue'
import { useMessage } from 'naive-ui'
import { getFileDownloadUrl } from '@/api/files'
import type { ReportFormat } from '@/utils/reportEngine/types'
import {
  resolveTemplateBinding,
  previewByBinding,
  generateByBinding,
  listBusinessReports,
  listTemplateBindings,
  type BusinessContext,
  type ResolveResult,
  type RenderResult,
  type BusinessObjectReport,
} from '@/api/template-bindings'
import { listCustomTemplates } from '@/api/templates'
import type { CustomTemplate } from '@/api/templates'
import type { TemplateBinding } from '@/api/template-bindings'

export interface ReportGenerateResult {
  report_url: string
  file_id: string
  pdf_file_id?: string
  pdf_report_url?: string
  template_id?: string
  template_name?: string
  binding_id?: string
  match_source?: string
}

export interface ReportPreviewOptions {
  title?: string
  filename?: string
  errorMessage?: string
}

export type ReportMode = 'legacy' | 'binding'

export interface UseEntityReportConfig {
  mode: ReportMode
  entityType: string | (() => string)
  entityId: string | (() => string)
  businessContext?: () => BusinessContext
  preview?: () => Promise<string>
  generate?: () => Promise<ReportGenerateResult>
  previewTitle?: () => string
  previewFilename?: () => string
  generateSuccessMessage?: (hasPdf: boolean) => string
  generateDisabled?: () => boolean
  availableFormats?: ReportFormat[]
  defaultFormat?: ReportFormat
}

export function useEntityReport(config: UseEntityReportConfig) {
  const message = useMessage()

  const reportUrl = ref('')
  const pdfReportUrl = ref('')
  const generating = ref(false)
  const previewLoading = ref(false)
  const previewError = ref<string | null>(null)
  const selectedFormat = ref<ReportFormat>(config.defaultFormat ?? 'html')
  const selectedTemplateId = ref<string>('')
  const selectedBindingId = ref<string>('')

  const showPreview = ref(false)
  const previewHtml = ref('')
  const previewTitle = ref('报告预览')
  const previewFilename = ref('report.html')

  const resolvedBinding = ref<ResolveResult | null>(null)
  const resolvingBinding = ref(false)
  const availableTemplates = ref<CustomTemplate[]>([])
  const availableBindings = ref<TemplateBinding[]>([])
  const reportHistory = ref<BusinessObjectReport[]>([])
  const historyLoading = ref(false)
  const showHistory = ref(false)

  const availableFormats = computed(() => config.availableFormats ?? ['html', 'pdf'])
  const isBindingMode = computed(() => config.mode === 'binding')
  const hasResolvedBinding = computed(() => !!resolvedBinding.value?.template_id)
  const matchSourceLabel = computed(() => {
    const source = resolvedBinding.value?.match_source
    const labels: Record<string, string> = {
      binding: '规则匹配',
      default: '默认模板',
      report_template_id: '业务指定',
      none: '无匹配',
    }
    return source ? labels[source] ?? source : ''
  })

  function getEntityType(): string {
    return typeof config.entityType === 'function' ? config.entityType() : config.entityType
  }

  function getEntityId(): string {
    return typeof config.entityId === 'function' ? config.entityId() : config.entityId
  }

  function loadFromRecord(data: { report_url?: string; pdf_report_url?: string }) {
    reportUrl.value = data.report_url ?? ''
    pdfReportUrl.value = data.pdf_report_url ?? ''
  }

  async function resolveBinding() {
    if (!isBindingMode.value) return null
    resolvingBinding.value = true
    try {
      const ctx = config.businessContext?.() ?? {}
      const result = await resolveTemplateBinding(getEntityType(), getEntityId(), ctx)
      resolvedBinding.value = result
      if (result.template_id) {
        selectedTemplateId.value = result.template_id
      }
      if (result.binding) {
        selectedBindingId.value = result.binding.id
      }
      return result
    } catch (e) {
      console.error('Failed to resolve template binding:', e)
      return null
    } finally {
      resolvingBinding.value = false
    }
  }

  async function loadHistory() {
    historyLoading.value = true
    try {
      const reports = await listBusinessReports({
        entity_type: getEntityType(),
        entity_id: getEntityId(),
        page_size: 20,
      })
      reportHistory.value = reports
    } catch (e) {
      console.error('Failed to load report history:', e)
    } finally {
      historyLoading.value = false
    }
  }

  async function fetchPreviewHtml(): Promise<string> {
    if (isBindingMode.value) {
      const ctx = config.businessContext?.() ?? {}
      const result = await previewByBinding(
        getEntityType(),
        getEntityId(),
        ctx,
        selectedBindingId.value || undefined,
      )
      return result.html
    }
    if (config.preview) {
      return config.preview()
    }
    throw new Error('预览功能未配置')
  }

  async function openPreview(options?: ReportPreviewOptions) {
    previewLoading.value = true
    previewError.value = null
    try {
      const html = await fetchPreviewHtml()
      previewHtml.value = html
      previewTitle.value = options?.title ?? config.previewTitle?.() ?? `${getEntityType()} 报告预览`
      previewFilename.value = options?.filename ?? config.previewFilename?.() ?? `report_${Date.now()}.html`
      showPreview.value = true
    } catch (e) {
      previewError.value = e instanceof Error ? e.message : '预览失败'
      message.error(previewError.value ?? options?.errorMessage ?? '预览失败')
    } finally {
      previewLoading.value = false
    }
  }

  async function onPreview() {
    await openPreview()
  }

  async function onGenerate() {
    if (config.generateDisabled?.()) {
      message.warning('当前状态不可生成报告')
      return
    }
    generating.value = true
    previewError.value = null
    try {
      let res: ReportGenerateResult
      if (isBindingMode.value) {
        const ctx = config.businessContext?.() ?? {}
        const result: RenderResult = await generateByBinding(
          getEntityType(),
          getEntityId(),
          ctx,
          selectedBindingId.value || undefined,
        )
        res = {
          report_url: result.data?.file_url as string ?? '',
          file_id: result.report_id ?? result.data?.file_id as string ?? '',
          template_id: result.template_id,
          template_name: result.template_name,
          binding_id: result.binding_id,
          match_source: result.match_source,
        }
        if (result.data?.pdf_file_id) {
          res.pdf_file_id = result.data.pdf_file_id as string
          res.pdf_report_url = `/api/v1/files/${result.data.pdf_file_id}/download`
        }
      } else if (config.generate) {
        res = await config.generate()
      } else {
        throw new Error('生成功能未配置')
      }

      reportUrl.value = res.report_url
      pdfReportUrl.value = res.pdf_report_url ?? ''

      const fileId = res.pdf_file_id ?? res.file_id
      if (fileId) {
        window.open(getFileDownloadUrl(fileId), '_blank')
      }

      message.success(
        config.generateSuccessMessage?.(!!res.pdf_file_id)
          ?? (res.pdf_file_id ? '版式报告已生成并下载' : '报告已生成并下载'),
      )

      await loadHistory()
      return res
    } catch (e) {
      const errMsg = e instanceof Error ? e.message : '生成失败'
      previewError.value = errMsg
      message.error(errMsg)
      throw e
    } finally {
      generating.value = false
    }
  }

  function closePreview() {
    showPreview.value = false
  }

  function onRetryPreview() {
    openPreview()
  }

  function selectTemplate(templateId: string) {
    selectedTemplateId.value = templateId
    selectedBindingId.value = ''
  }

  function selectBinding(bindingId: string) {
    selectedBindingId.value = bindingId
  }

  function onFormatChange(format: ReportFormat) {
    selectedFormat.value = format
  }

  async function onDownload(format: ReportFormat) {
    if (format === 'html' && previewHtml.value) {
      const blob = new Blob([previewHtml.value], { type: 'text/html;charset=utf-8' })
      const url = URL.createObjectURL(blob)
      const a = document.createElement('a')
      a.href = url
      a.download = previewFilename.value
      a.click()
      URL.revokeObjectURL(url)
      return
    }
    await onGenerate()
  }

  function toggleHistory() {
    showHistory.value = !showHistory.value
    if (showHistory.value) {
      loadHistory()
    }
  }

  async function init() {
    if (isBindingMode.value) {
      const entityType = getEntityType()
      try {
        const [bindings, tplRes] = await Promise.all([
          listTemplateBindings({ entity_type: entityType, enabled: true, page_size: 50 }),
          listCustomTemplates({ entity_type: entityType, status: 'active', page_size: 50 }),
        ])
        availableBindings.value = bindings
        availableTemplates.value = tplRes.items
      } catch (e) {
        console.error('Failed to load templates/bindings:', e)
      }
      await resolveBinding()
      await loadHistory()
    }
  }

  watch(
    () => [getEntityType(), getEntityId()],
    () => {
      if (isBindingMode.value) {
        resolvedBinding.value = null
        selectedTemplateId.value = ''
        selectedBindingId.value = ''
        reportHistory.value = []
        init()
      }
    },
  )

  return {
    showPreview,
    previewHtml,
    previewTitle,
    previewFilename,
    previewLoading,
    previewError,
    reportUrl,
    pdfReportUrl,
    generating,
    selectedFormat,
    selectedTemplateId,
    selectedBindingId,
    resolvedBinding,
    resolvingBinding,
    availableTemplates,
    availableBindings,
    availableFormats,
    isBindingMode,
    hasResolvedBinding,
    matchSourceLabel,
    reportHistory,
    historyLoading,
    showHistory,

    loadFromRecord,
    resolveBinding,
    loadHistory,
    onPreview,
    onGenerate,
    openPreview,
    closePreview,
    onRetryPreview,
    onDownload,
    onFormatChange,
    selectTemplate,
    selectBinding,
    toggleHistory,
    init,
  }
}
