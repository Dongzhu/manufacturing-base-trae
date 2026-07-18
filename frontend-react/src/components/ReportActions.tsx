import { Button, Space } from 'antd'

interface ReportActionsProps {
  disabled?: boolean
  generating?: boolean
  reportUrl?: string
  pdfReportUrl?: string
  previewLabel?: string
  generateLabel?: string
  onPreview: () => void
  onGenerate: () => void
}

export function ReportActions({
  disabled,
  generating,
  reportUrl,
  pdfReportUrl,
  previewLabel = '预览报告',
  generateLabel = '生成报告',
  onPreview,
  onGenerate,
}: ReportActionsProps) {
  return (
    <Space wrap>
      <Button disabled={disabled} onClick={onPreview}>
        {previewLabel}
      </Button>
      <Button disabled={disabled} loading={generating} onClick={onGenerate}>
        {generateLabel}
      </Button>
      {reportUrl && (
        <Button type="link" href={reportUrl} target="_blank" rel="noreferrer">
          打开 HTML 报告
        </Button>
      )}
      {pdfReportUrl && (
        <Button type="link" href={pdfReportUrl} target="_blank" rel="noreferrer">
          打开 PDF 报告
        </Button>
      )}
    </Space>
  )
}
