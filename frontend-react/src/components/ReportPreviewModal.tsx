import { Modal } from 'antd'

interface ReportPreviewModalProps {
  open: boolean
  html: string
  title: string
  filename?: string
  onClose: () => void
}

export function ReportPreviewModal({ open, html, title, onClose }: ReportPreviewModalProps) {
  return (
    <Modal title={title} open={open} onCancel={onClose} footer={null} width="80%" style={{ top: 24 }}>
      {html ? <iframe title={title} srcDoc={html} style={{ width: '100%', height: '70vh', border: 'none' }} /> : null}
    </Modal>
  )
}
