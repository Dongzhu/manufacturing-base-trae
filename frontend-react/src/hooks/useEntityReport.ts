import { useCallback, useEffect, useRef, useState } from 'react'
import { message } from 'antd'
import { getFileDownloadUrl } from '@shared/api/files'

export interface ReportGenerateResult {
  report_url: string
  file_id: string
  pdf_file_id?: string
  pdf_report_url?: string
}

/**
 * 报告生成 Hook —— 使用 latest ref 模式解决 config 对象引用变化
 * 导致 useCallback 失效、ReportActions 频繁重渲染的问题。
 *
 * 调用方可以放心传入内联对象 { preview, generate, ... }，无需 useMemo 包一层。
 */
export function useEntityReport(config: {
  preview: () => Promise<string>
  generate: () => Promise<{ data: ReportGenerateResult }>
  previewTitle: () => string
  previewFilename: () => string
  generateSuccessMessage?: (hasPdf: boolean) => string
  generateDisabled?: () => boolean
}) {
  const [showPreview, setShowPreview] = useState(false)
  const [previewHtml, setPreviewHtml] = useState('')
  const [previewTitle, setPreviewTitle] = useState('报告预览')
  const [previewFilename, setPreviewFilename] = useState('report.html')
  const [reportUrl, setReportUrl] = useState('')
  const [pdfReportUrl, setPdfReportUrl] = useState('')
  const [generating, setGenerating] = useState(false)

  // latest ref：每次渲染时把最新 config 存起来，回调里取最新值
  const configRef = useRef(config)
  useEffect(() => {
    configRef.current = config
  })

  const loadFromRecord = useCallback((data: { report_url?: string; pdf_report_url?: string }) => {
    setReportUrl(data.report_url ?? '')
    setPdfReportUrl(data.pdf_report_url ?? '')
  }, [])

  // 空依赖：identity 永远稳定，下游 React.memo 组件不会被打穿
  const onPreview = useCallback(async () => {
    const cfg = configRef.current
    try {
      const html = await cfg.preview()
      setPreviewHtml(html)
      setPreviewTitle(cfg.previewTitle())
      setPreviewFilename(cfg.previewFilename())
      setShowPreview(true)
    } catch (e) {
      message.error(e instanceof Error ? e.message : '预览失败')
    }
  }, [])

  const onGenerate = useCallback(async () => {
    const cfg = configRef.current
    if (cfg.generateDisabled?.()) {
      message.warning('当前状态不可生成报告')
      return
    }
    setGenerating(true)
    try {
      const res = await cfg.generate()
      setReportUrl(res.data.report_url)
      setPdfReportUrl(res.data.pdf_report_url ?? '')
      const fileId = res.data.pdf_file_id ?? res.data.file_id
      window.open(getFileDownloadUrl(fileId), '_blank')
      message.success(
        cfg.generateSuccessMessage?.(!!res.data.pdf_file_id) ??
          (res.data.pdf_file_id ? '版式报告已生成' : '报告已生成'),
      )
    } catch (e) {
      message.error(e instanceof Error ? e.message : '生成失败')
    } finally {
      setGenerating(false)
    }
  }, [])

  return {
    showPreview,
    setShowPreview,
    previewHtml,
    previewTitle,
    previewFilename,
    reportUrl,
    pdfReportUrl,
    generating,
    onPreview,
    onGenerate,
    loadFromRecord,
  }
}
