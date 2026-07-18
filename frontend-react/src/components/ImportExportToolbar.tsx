import { useMemo, useRef, useState } from 'react'
import { Button, Dropdown, Modal, Alert, Space, message } from 'antd'
import type { MenuProps } from 'antd'
import { exportEntity, importEntity } from '@shared/api/dataio'
import { getEntityCapability } from '@shared/config/entityCapabilities'
import { formatFileFormat } from '@shared/config/displayLabels'

interface ImportExportToolbarProps {
  entity: string
  label?: string
  importable?: boolean
  exportable?: boolean
  exportParams?: Record<string, string>
  onImported?: () => void
}

function parseFilename(header: string | null, fallback: string) {
  if (!header) return fallback
  const utf8 = header.match(/filename\*=UTF-8''([^;]+)/i)
  if (utf8?.[1]) return decodeURIComponent(utf8[1])
  const plain = header.match(/filename="?([^";]+)"?/i)
  return plain?.[1] ?? fallback
}

export function ImportExportToolbar({
  entity,
  label,
  importable,
  exportable,
  exportParams,
  onImported,
}: ImportExportToolbarProps) {
  const cap = useMemo(() => getEntityCapability(entity), [entity])
  const showImport = importable ?? cap?.import ?? false
  const showExport = exportable ?? cap?.export ?? true
  const fileRef = useRef<HTMLInputElement>(null)
  const [exporting, setExporting] = useState(false)
  const [importing, setImporting] = useState(false)
  const [resultOpen, setResultOpen] = useState(false)
  const [importSummary, setImportSummary] = useState('')
  const [importErrors, setImportErrors] = useState<string[]>([])

  const exportMenu: MenuProps['items'] = ['xlsx', 'csv', 'json'].map((fmt) => ({
    key: fmt,
    label: `导出${formatFileFormat(fmt)}`,
  }))

  async function onExport(format: 'csv' | 'json' | 'xlsx') {
    setExporting(true)
    try {
      const res = await exportEntity(entity, format, exportParams)
      if (!res.ok) throw new Error('导出失败')
      const blob = await res.blob()
      const fallback = `${entity}_${new Date().toISOString().slice(0, 10)}.${format}`
      const filename = parseFilename(res.headers.get('Content-Disposition'), fallback)
      const url = URL.createObjectURL(blob)
      const a = document.createElement('a')
      a.href = url
      a.download = filename
      a.click()
      URL.revokeObjectURL(url)
      message.success(`已导出${formatFileFormat(format)}文件`)
    } catch (e) {
      message.error(e instanceof Error ? e.message : '导出失败')
    } finally {
      setExporting(false)
    }
  }

  async function onFileSelected(file: File) {
    setImporting(true)
    try {
      const res = await importEntity(entity, file)
      setImportSummary(`成功 ${res.data.success_rows} 行，失败 ${res.data.failed_rows} 行`)
      setImportErrors(res.data.errors ?? [])
      setResultOpen(true)
      onImported?.()
      message.success('导入完成')
    } catch (e) {
      message.error(e instanceof Error ? e.message : '导入失败')
    } finally {
      setImporting(false)
    }
  }

  return (
    <>
      <Space>
        {showExport && (
          <Dropdown menu={{ items: exportMenu, onClick: ({ key }) => void onExport(key as 'csv' | 'json' | 'xlsx') }}>
            <Button loading={exporting}>导出{label ?? ''}</Button>
          </Dropdown>
        )}
        {showImport && (
          <>
            <input
              ref={fileRef}
              type="file"
              accept=".csv,.txt,.json"
              style={{ display: 'none' }}
              onChange={(e) => {
                const f = e.target.files?.[0]
                if (f) void onFileSelected(f)
                e.target.value = ''
              }}
            />
            <Button loading={importing} onClick={() => fileRef.current?.click()}>
              导入{label ?? ''}
            </Button>
          </>
        )}
      </Space>
      <Modal open={resultOpen} title="导入结果" footer={null} onCancel={() => setResultOpen(false)}>
        <Alert type="info" message={importSummary} showIcon style={{ marginBottom: 12 }} />
        {importErrors.length > 0 && (
          <ul style={{ margin: 0, paddingLeft: 20, color: '#cf1322', fontSize: 13 }}>
            {importErrors.map((err) => (
              <li key={err}>{err}</li>
            ))}
          </ul>
        )}
      </Modal>
    </>
  )
}
