import { useEffect, useState } from 'react'
import { useNavigate, useSearchParams } from 'react-router-dom'
import { Button, Form, Input, InputNumber, Select, Space, message } from 'antd'
import { createBatch, listProjects } from '@shared/api/project'
import { FLOW_LINES, STAGES_CHRONOLOGICAL, type FlowLineId, type ProcessStageKey } from '@shared/config/processFlow'
import { GlassCard, PageHeader, PageShell } from '@/components/PageLayout'

export default function BatchFormView() {
  const navigate = useNavigate()
  const [searchParams] = useSearchParams()
  const [loading, setLoading] = useState(false)
  const [projectOptions, setProjectOptions] = useState<{ label: string; value: string }[]>([])
  const [form, setForm] = useState({
    project_id: searchParams.get('project_id') ?? '',
    lot_no: '',
    material_name: '',
    quantity: 1,
    unit: 'pcs',
    flow_line_id: 'standard' as FlowLineId,
    current_stage: 'procurement' as ProcessStageKey,
    remark: '',
  })

  const flowOptions = FLOW_LINES.map((f) => ({ label: f.name, value: f.id }))
  const stageOptions = STAGES_CHRONOLOGICAL.map((s) => ({ label: s.label, value: s.key }))

  useEffect(() => {
    listProjects({ page_size: 50 })
      .then((list) => {
        const opts = list.data.items.map((p) => ({ label: `${p.code} · ${p.name}`, value: p.id }))
        setProjectOptions(opts)
        if (!form.project_id && opts[0]) {
          setForm((prev) => ({ ...prev, project_id: opts[0].value }))
        }
      })
      .catch(() => {})
  }, [])

  async function submit() {
    if (!form.project_id || !form.lot_no || !form.material_name) {
      message.warning('请填写必填项')
      return
    }
    setLoading(true)
    try {
      const res = await createBatch(form)
      message.success('批次已创建')
      navigate(`/batches/${res.data.id}`)
    } catch (e) {
      message.error(e instanceof Error ? e.message : '创建失败')
    } finally {
      setLoading(false)
    }
  }

  return (
    <PageShell>
      <PageHeader
        title="新建货物批次"
        subtitle="批次创建时自动生成链路标识，后续采购/生产/质检单据将挂载此标识"
        extra={<Button onClick={() => navigate(-1)}>← 返回</Button>}
      />
      <GlassCard className="form-card form-card--narrow">
        <Form layout="vertical" disabled={loading}>
          <Form.Item label="所属项目" required>
            <Select
              value={form.project_id || undefined}
              options={projectOptions}
              showSearch
              optionFilterProp="label"
              onChange={(v) => setForm({ ...form, project_id: v })}
            />
          </Form.Item>
          <Form.Item label="批次号" required>
            <Input value={form.lot_no} placeholder="如 PC-2026-0001" onChange={(e) => setForm({ ...form, lot_no: e.target.value })} />
          </Form.Item>
          <Form.Item label="物料/成品名称" required>
            <Input value={form.material_name} onChange={(e) => setForm({ ...form, material_name: e.target.value })} />
          </Form.Item>
          <Form.Item label="数量">
            <InputNumber min={0.001} style={{ width: '100%' }} value={form.quantity} onChange={(v) => setForm({ ...form, quantity: v ?? 1 })} />
          </Form.Item>
          <Form.Item label="工序主线（可覆盖项目默认）">
            <Select value={form.flow_line_id} options={flowOptions} onChange={(v) => setForm({ ...form, flow_line_id: v })} />
          </Form.Item>
          <Form.Item label="起始工序">
            <Select value={form.current_stage} options={stageOptions} onChange={(v) => setForm({ ...form, current_stage: v })} />
          </Form.Item>
          <Form.Item label="备注">
            <Input.TextArea rows={2} value={form.remark} onChange={(e) => setForm({ ...form, remark: e.target.value })} />
          </Form.Item>
          <Space>
            <Button type="primary" loading={loading} onClick={submit}>
              创建
            </Button>
            <Button onClick={() => navigate(-1)}>取消</Button>
          </Space>
        </Form>
      </GlassCard>
    </PageShell>
  )
}
