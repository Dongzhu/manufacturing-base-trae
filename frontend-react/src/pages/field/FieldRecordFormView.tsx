import { useEffect, useMemo, useState } from 'react'
import { useNavigate } from 'react-router-dom'
import { Button, Form, Input, InputNumber, Space, message } from 'antd'
import { createFieldRecord, getFieldRecord, updateFieldRecord } from '@shared/api/field'
import { getFieldModule } from '@shared/config/fieldModules'
import { EntityLinkagePanel } from '@/components/EntityLinkagePanel'
import { GlassCard, PageHeader, PageShell } from '@/components/PageLayout'
import { useWorkContextStore } from '@/stores/workContext'
import { fieldModulePaths } from './fieldPaths'

type ExtraField = { key: string; label: string; type: 'text' | 'number' | 'textarea'; required?: boolean }

function extraFieldsForModule(moduleKey: string): ExtraField[] {
  switch (moduleKey) {
    case 'delivery-receipts':
      return [
        { key: 'shipment_no', label: '发货单号', type: 'text' },
        { key: 'signer_name', label: '签收人', type: 'text' },
        { key: 'received_qty', label: '实收数量', type: 'number' },
        { key: 'discrepancy', label: '差异说明', type: 'textarea' },
      ]
    case 'installations':
      return [
        { key: 'technician', label: '安装工程师', type: 'text' },
        { key: 'location', label: '安装位置', type: 'text' },
        { key: 'debug_result', label: '调试结果', type: 'textarea' },
      ]
    case 'acceptances':
      return [
        { key: 'signoff_by', label: '验收签字人', type: 'text' },
        { key: 'acceptance_score', label: '验收得分', type: 'number' },
        { key: 'go_live_date', label: '上线日期', type: 'text' },
      ]
    case 'assets':
      return [
        { key: 'asset_name', label: '资产名称', type: 'text', required: true },
        { key: 'asset_value', label: '资产原值', type: 'number', required: true },
        { key: 'depreciation_years', label: '折旧年限', type: 'number' },
      ]
    default:
      return []
  }
}

interface FieldRecordFormViewProps {
  moduleKey: string
  recordId?: string
  isEdit?: boolean
}

export function FieldRecordFormView({ moduleKey, recordId, isEdit }: FieldRecordFormViewProps) {
  const navigate = useNavigate()
  const workCtx = useWorkContextStore()
  const mod = getFieldModule(moduleKey)
  const paths = fieldModulePaths(moduleKey)
  const extraFields = useMemo(() => extraFieldsForModule(moduleKey), [moduleKey])

  const [loading, setLoading] = useState(false)
  const [form, setForm] = useState<Record<string, unknown>>({
    remark: '',
    correlation_id: workCtx.correlation_id ?? '',
    project_id: workCtx.project_id,
    batch_id: workCtx.batch_id,
  })

  const linkageCorrelationId = (form.correlation_id as string) || workCtx.correlation_id || undefined

  useEffect(() => {
    if (!isEdit || !recordId) return
    setLoading(true)
    getFieldRecord(moduleKey, recordId)
      .then((res) => setForm({ ...res.data }))
      .catch((e) => message.error(e instanceof Error ? e.message : '加载失败'))
      .finally(() => setLoading(false))
  }, [isEdit, recordId, moduleKey])

  function setField(key: string, value: unknown) {
    setForm((prev) => ({ ...prev, [key]: value }))
  }

  async function submit() {
    for (const f of extraFields) {
      if (f.required && !form[f.key]) {
        message.warning(`请填写 ${f.label}`)
        return
      }
    }
    setLoading(true)
    try {
      if (isEdit && recordId) {
        await updateFieldRecord(moduleKey, recordId, form)
        message.success('已保存')
        navigate(paths.detail(recordId))
      } else {
        const res = await createFieldRecord(moduleKey, form)
        message.success('已创建')
        navigate(paths.detail(res.data.id))
      }
    } catch (e) {
      message.error(e instanceof Error ? e.message : '保存失败')
    } finally {
      setLoading(false)
    }
  }

  return (
    <PageShell>
      <PageHeader
        title={`${isEdit ? '编辑' : '新建'}${mod.title}`}
        subtitle="保存后将按链路标识自动同步批次工序进度"
        extra={<Button onClick={() => navigate(-1)}>← 返回</Button>}
      />
      <GlassCard className="form-card form-card--narrow">
        <Form layout="vertical" disabled={loading}>
          <Form.Item label="关联链路标识">
            <Input
              value={String(form.correlation_id ?? '')}
              placeholder="留空则自动生成"
              onChange={(e) => setField('correlation_id', e.target.value)}
            />
          </Form.Item>
          {extraFields.map((f) => (
            <Form.Item key={f.key} label={f.label} required={f.required}>
              {f.type === 'number' ? (
                <InputNumber
                  value={form[f.key] as number}
                  min={0}
                  style={{ width: '100%' }}
                  onChange={(v) => setField(f.key, v)}
                />
              ) : f.type === 'textarea' ? (
                <Input.TextArea rows={2} value={String(form[f.key] ?? '')} onChange={(e) => setField(f.key, e.target.value)} />
              ) : (
                <Input value={String(form[f.key] ?? '')} onChange={(e) => setField(f.key, e.target.value)} />
              )}
            </Form.Item>
          ))}
          <Form.Item label="备注">
            <Input.TextArea rows={2} value={String(form.remark ?? '')} onChange={(e) => setField('remark', e.target.value)} />
          </Form.Item>
          <Space>
            <Button type="primary" loading={loading} onClick={submit}>
              保存
            </Button>
            <Button onClick={() => navigate(-1)}>取消</Button>
          </Space>
        </Form>
      </GlassCard>
      {linkageCorrelationId && (
        <EntityLinkagePanel
          correlationId={linkageCorrelationId}
          projectId={(form.project_id as string) ?? workCtx.project_id}
          batchId={(form.batch_id as string) ?? workCtx.batch_id}
          compact
          className="mt-section"
        />
      )}
    </PageShell>
  )
}

export default FieldRecordFormView
