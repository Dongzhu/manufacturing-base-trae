/**
 * reportEngine/index.ts
 *
 * 报告生成引擎统一入口。
 * 支持 PDF / Word / Excel / HTML 四种格式，
 * 以及可视化、代码级、样式级、脚本级四层定制。
 */

import type { GenerateOptions, GenerateResult, ReportFormat, StyleConfig, WebGeneration, PreviewConfig, PreviewState } from './types'
import { DEFAULT_PREVIEW_CONFIG } from './types'
import { generateStructuredPDF, generatePDFFromHTML, downloadPDF, DEFAULT_PDF_STYLE } from './pdfGenerator'
import { generateWordFromSections, autoGenerateWordSections, downloadWord, DEFAULT_WORD_STYLE } from './wordGenerator'
import { generateExcelFromSheets, autoGenerateExcelSheets, downloadExcel, DEFAULT_EXCEL_STYLE } from './excelGenerator'
import { generateHTMLFile, downloadHTML, generateHTML } from './htmlGenerator'

export * from './types'
export * from './designSystem'
export { DEFAULT_PDF_STYLE } from './pdfGenerator'
export { DEFAULT_WORD_STYLE } from './wordGenerator'
export { DEFAULT_EXCEL_STYLE } from './excelGenerator'
export { generatePDFFromHTML, generateStructuredPDF } from './pdfGenerator'
export { generateWordFromSections, autoGenerateWordSections } from './wordGenerator'
export { generateExcelFromSheets, autoGenerateExcelSheets } from './excelGenerator'
export { generateHTMLFile, generateHTML, generateWeb2HTML, generateWeb3HTML, generateWeb4HTML } from './htmlGenerator'

/**
 * 统一报告生成入口
 */
export async function generateReport(options: GenerateOptions): Promise<GenerateResult> {
  const { format, template, context, filename } = options
  const style = template.style
  const name = filename || `${context.title}_${context.reportNo || Date.now()}`

  switch (format) {
    case 'pdf': {
      // 如果模板有 HTML 内容，从 HTML 生成 PDF
      if (template.htmlContent) {
        // 创建临时 DOM 元素渲染 HTML
        const container = document.createElement('div')
        container.innerHTML = template.htmlContent
        container.style.width = '794px' // A4 宽度 (210mm @ 96dpi)
        container.style.padding = '20px'
        container.style.background = style.backgroundColor
        container.style.color = style.textColor
        container.style.fontFamily = style.fontFamily
        document.body.appendChild(container)
        try {
          const result = await generatePDFFromHTML(container, name, style, options.dpi || 200)
          return result
        } finally {
          document.body.removeChild(container)
        }
      }
      // 否则从数据生成结构化 PDF
      return generateStructuredPDF(context, name, style)
    }

    case 'word': {
      const sections = template.wordStructure || autoGenerateWordSections(context)
      return generateWordFromSections(sections, context, name, style)
    }

    case 'excel': {
      const sheets = template.excelSheets || autoGenerateExcelSheets(context)
      return generateExcelFromSheets(sheets, context, name, style)
    }

    case 'html': {
      return generateHTMLFile(
        context,
        name,
        style,
        template.webGeneration || 'web3',
        template.htmlContent,
        template.customCSS,
      )
    }

    default:
      throw new Error(`不支持的报告格式: ${format}`)
  }
}

/** 下载报告 */
export function downloadReport(result: GenerateResult): void {
  switch (result.format) {
    case 'pdf': downloadPDF(result); break
    case 'word': downloadWord(result); break
    case 'excel': downloadExcel(result); break
    case 'html': downloadHTML(result); break
  }
}

/** 预览报告（在新窗口打开） */
export function previewReport(result: GenerateResult): void {
  const url = URL.createObjectURL(result.blob)
  window.open(url, '_blank')
  // 延迟释放，避免窗口未加载完
  setTimeout(() => URL.revokeObjectURL(url), 60000)
}

/** 获取格式对应的 MIME 类型 */
export function getMimeType(format: ReportFormat): string {
  switch (format) {
    case 'pdf': return 'application/pdf'
    case 'word':
      return 'application/vnd.openxmlformats-officedocument.wordprocessingml.document'
    case 'excel':
      return 'application/vnd.openxmlformats-officedocument.spreadsheetml.sheet'
    case 'html':
      return 'text/html'
  }
}

/** 获取格式对应的文件扩展名 */
export function getFileExtension(format: ReportFormat): string {
  switch (format) {
    case 'pdf': return '.pdf'
    case 'word':
      return '.docx'
    case 'excel':
      return '.xlsx'
    case 'html':
      return '.html'
  }
}

/** 获取格式中文名 */
export function getFormatLabel(format: ReportFormat): string {
  switch (format) {
    case 'pdf': return 'PDF 报告'
    case 'word':
      return 'Word 文档'
    case 'excel':
      return 'Excel 表格'
    case 'html':
      return 'HTML 网页'}
}

/** 将前端 ReportFormat 转换为后端 template_type ('html'|'docx'|'xlsx'|'pdf') */
export function toBackendTemplateType(format: ReportFormat): 'html' | 'docx' | 'xlsx' | 'pdf' {
  switch (format) {
    case 'word': return 'docx'
    case 'excel': return 'xlsx'
    case 'pdf': return 'pdf'
    case 'html': return 'html'
  }
}

/** 将后端 template_type 转换为前端 ReportFormat */
export function fromBackendTemplateType(type: string): ReportFormat {
  switch (type) {
    case 'docx': return 'word'
    case 'xlsx': return 'excel'
    case 'pdf': return 'pdf'
    case 'html': return 'html'
    default: return 'pdf'
  }
}

/** 获取 Web 代次中文名 */
export function getWebGenerationLabel(gen: WebGeneration): string {
  switch (gen) {
    case 'web2': return 'Web 2.0（经典响应式）'
    case 'web3': return 'Web 3.0（语义化+暗色模式）'
    case 'web4': return 'Web 4.0（AI增强+3D交互）'}
}

/** 创建默认样式 */
export function createDefaultStyle(format: ReportFormat): StyleConfig {
  switch (format) {
    case 'pdf': return { ...DEFAULT_PDF_STYLE }
    case 'word': return { ...DEFAULT_WORD_STYLE }
    case 'excel': return { ...DEFAULT_EXCEL_STYLE }
    default: return { ...DEFAULT_PDF_STYLE }
  }
}

/**
 * 创建预览配置
 */
export function createPreviewConfig(options?: Partial<PreviewConfig>): PreviewConfig {
  return { ...DEFAULT_PREVIEW_CONFIG, ...options }
}

/**
 * 创建预览状态
 */
export function createPreviewState(format: ReportFormat): PreviewState {
  return {
    loading: false,
    visible: false,
    zoom: DEFAULT_PREVIEW_CONFIG.defaultZoom || 100,
    currentPage: 1,
    totalPages: 1,
    currentFormat: format,
    content: null,
  }
}

/**
 * 获取预览内容的URL
 */
export function getPreviewUrl(result: GenerateResult): string {
  return URL.createObjectURL(result.blob)
}

/**
 * 释放预览URL资源
 */
export function releasePreviewUrl(url: string): void {
  URL.revokeObjectURL(url)
}

/**
 * 生成预览HTML内容（用于所见即所得预览）
 */
export async function generatePreviewHTML(
  options: GenerateOptions,): Promise<string> {
  const { context, template } = options
  const style = template.style
  
  const htmlContent = generateHTML(
    context,
    style,
    template.webGeneration || 'web3',
    template.htmlContent,
    template.customCSS,
  )
  
  return htmlContent
}

/**
 * 生成预览并获取预览状态
 */
export async function generatePreview(
  options: GenerateOptions,
  config: PreviewConfig = DEFAULT_PREVIEW_CONFIG,
): Promise<PreviewState> {
  const result = await generateReport({ ...options, returnBlob: true })
  const url = URL.createObjectURL(result.blob)
  
  return {
    loading: false,
    visible: true,
    zoom: config.defaultZoom || 100,
    currentPage: 1,
    totalPages: 1,
    currentFormat: options.format,
    content: url,
  }
}
