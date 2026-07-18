import { useCallback, useEffect, useMemo, useState } from 'react'
import { useNavigate, useParams } from 'react-router-dom'
import { Button, Descriptions, Form, Input, InputNumber, Modal, Popconfirm, Select, Space, Table, Tag, Timeline, message } from 'antd'
import type { ColumnsType } from 'antd/es/table'
import { getDashboardSummary, type DashboardSummary } from '@shared/api/dashboard'
import {
  advanceBatchStage,
  deleteBatch,
  getBatch,
  listBatches,
  listProjects,
  mergeBatches,
  splitBatch,
  updateBatch,
  type BatchDetail,
} from '@shared/api/project'
import type { GoodsBatch } from '@shared/domain/project-batch'
import { FLOW_LINE_MAP, STAGE_MAP, STAGES_CHRONOLOGICAL, getFlowProgress, type ProcessStageKey } from '@shared/config/processFlow'
import { EntityCapabilityTags } from '@/components/EntityCapabilityTags'
import { EntityLinkagePanel } from '@/components/EntityLinkagePanel'
import { EmptyHint, GlassCard, PageHeader, PageShell } from '@/components/PageLayout'
import { useBreakpoints } from '@/hooks'
import { useWorkContextStore } from '@/stores/workContext'

const lifecycleLabel: Record<string, string> = { active: '活跃', split: '已拆分', merged: '已合并', closed: '已关闭' }

export default function BatchDetailView() {
  const { id = '' } = useParams()
  const navigate = useNavigate()
  const workCtx = useWorkContextStore()
  const { isMobile } = useBreakpoints()
  const [loading, setLoading] = useState(true)
  const [batch, setBatch] = useState<BatchDetail | null>(null)
  const [kpi, setKpi] = useState<DashboardSummary | null>(null)
  const [showSplit, setShowSplit] = useState(false)
  const [showMerge, setShowMerge] = useState(false)
  const [showAdvance, setShowAdvance] = useState(false)
  const [showEdit, setShowEdit] = useState(false)
  const [actionLoading, setActionLoading] = useState(false)
  const [editForm, setEditForm] = useState({ lot_no: '', material_name: '', quantity: 1, unit: 'pcs', remark: '' })
  const [splitForm, setSplitForm] = useState([{ quantity: 1, lot_no: '' }])
  const [mergeForm, setMergeForm] = useState({
    target_project_id: '',
    lot_no: '',
    material_name: '',
    remark: '',
    source_batch_ids: [] as string[],
  })
  const [advanceStage, setAdvanceStage] = useState<ProcessStageKey>('procurement')
  const [projectOptions, setProjectOptions] = useState<{ label: string; value: string }[]>([])
  const [mergeCandidates, setMergeCandidates] = useState<GoodsBatch[]>([])
  const stageOptions = STAGES_CHRONOLOGICAL.map((s) => ({ label: s.label, value: s.key }))
  const progress = batch ? getFlowProgress(batch.flow_line_id, batch.current_stage) : 0

  const load = useCallback(async () => {
    setLoading(true)
    try {
      const [bRes, dashRes, projRes] = await Promise.all([
        getBatch(id),
        getDashboardSummary({ batch_id: id }),
        listProjects({ page_size: 50 }),
      ])
      setBatch(bRes.data)
      setKpi(dashRes.data)
      setEditForm({
        lot_no: bRes.data.lot_no,
        material_name: bRes.data.material_name,
        quantity: bRes.data.quantity,
        unit: bRes.data.unit,
        remark: bRes.data.remark ?? '',
      })
      setProjectOptions(projRes.data.items.map((p) => ({ label: `${p.code} · ${p.name}`, value: p.id })))
      setMergeForm((prev) => ({
        ...prev,
        target_project_id: bRes.data.project_id,
        material_name: bRes.data.material_name,
      }))
      setAdvanceStage(bRes.data.current_stage)
      setMergeCandidates((await listBatches({ page_size: 100, lifecycle: 'active' })).data.items.filter((x) => x.id !== id))
    } catch (e) {
      message.error(e instanceof Error ? e.message : '加载失败')
    } finally {
      setLoading(false)
    }
  }, [id])

  useEffect(() => {
    void load()
  }, [load])

  function enterBatchFlow() {
    if (!batch) return
    workCtx.enterBatch(batch)
    navigate('/')
  }

  async function doSplit() {
    if (!batch) return
    setActionLoading(true)
    try {
      await splitBatch(batch.id, splitForm)
      message.success('拆分成功')
      setShowSplit(false)
      await load()
    } catch (e) {
      message.error(e instanceof Error ? e.message : '拆分失败')
    } finally {
      setActionLoading(false)
    }
  }

  async function doMerge() {
    const ids = mergeForm.source_batch_ids.length ? mergeForm.source_batch_ids : batch ? [batch.id] : []
    if (ids.length < 1) {
      message.warning('请至少选择一个源批次')
      return
    }
    setActionLoading(true)
    try {
      await mergeBatches({
        source_batch_ids: ids,
        target_project_id: mergeForm.target_project_id,
        lot_no: mergeForm.lot_no,
        material_name: mergeForm.material_name,
        remark: mergeForm.remark,
      })
      message.success('合并成功')
      setShowMerge(false)
      await load()
    } catch (e) {
      message.error(e instanceof Error ? e.message : '合并失败')
    } finally {
      setActionLoading(false)
    }
  }

  async function doAdvance() {
    if (!batch) return
    setActionLoading(true)
    try {
      await advanceBatchStage(batch.id, advanceStage)
      message.success('工序已推进')
      setShowAdvance(false)
      await load()
    } catch (e) {
      message.error(e instanceof Error ? e.message : '推进失败')
    } finally {
      setActionLoading(false)
    }
  }

  async function doEdit() {
    if (!batch) return
    setActionLoading(true)
    try {
      await updateBatch(batch.id, editForm)
      message.success('已更新')
      setShowEdit(false)
      await load()
    } catch (e) {
      message.error(e instanceof Error ? e.message : '更新失败')
    } finally {
      setActionLoading(false)
    }
  }

  async function handleDelete() {
    if (!batch) return
    try {
      await deleteBatch(batch.id)
      message.success('批次已删除')
      navigate('/projects')
    } catch (e) {
      message.error(e instanceof Error ? e.message : '删除失败')
    }
  }

  const childColumns: ColumnsType<GoodsBatch> = useMemo(
    () => [
      { title: '批次号', dataIndex: 'lot_no', width: 160 },
      { title: '数量', dataIndex: 'quantity', width: 80 },
      {
        title: '当前工序',
        dataIndex: 'current_stage',
        render: (v: string) => STAGE_MAP[v as keyof typeof STAGE_MAP]?.label,
      },
      {
        title: '操作',
        key: 'a',
        width: 120,
        render: (_, row) => (
          <Button type="link" onClick={() => navigate(`/batches/${row.id}`)}>
            详情
          </Button>
        ),
      },
    ],
    [navigate],
  )

  if (!batch && !loading) return null

  return (
    <PageShell>
      {batch && (
        <>
          <PageHeader
            title={batch.lot_no}
            subtitle={`${batch.material_name} · ${batch.project?.name}`}
            tags={<EntityCapabilityTags entityKey="projects" />}
            extra={
              <Space wrap>
                {batch.lifecycle === 'active' && (
                  <Button type="primary" onClick={enterBatchFlow}>
                    进入全链路工作台
                  </Button>
                )}
                {batch.lifecycle === 'active' && <Button onClick={() => setShowSplit(true)}>拆分批次</Button>}
                {batch.lifecycle === 'active' && <Button onClick={() => setShowMerge(true)}>合并批次</Button>}
                {batch.lifecycle === 'active' && <Button onClick={() => setShowAdvance(true)}>推进工序</Button>}
                {batch.lifecycle === 'active' && <Button onClick={() => setShowEdit(true)}>编辑</Button>}
                {batch.lifecycle === 'active' && (
                  <Popconfirm title="确认删除该批次？" onConfirm={handleDelete}>
                    <Button danger>删除</Button>
                  </Popconfirm>
                )}
                <Button onClick={() => navigate(`/traceability?id=${batch.correlation_id}`)}>链路追溯</Button>
                <Button onClick={() => navigate(-1)}>← 返回</Button>
              </Space>
            }
          />
          <GlassCard className="section">
            <h3>批次详情</h3>
            <Descriptions bordered column={2}>
              <Descriptions.Item label="生命周期">
                <Tag color={batch.lifecycle === 'active' ? 'success' : 'default'}>{lifecycleLabel[batch.lifecycle]}</Tag>
              </Descriptions.Item>
              <Descriptions.Item label="数量">
                {batch.quantity} {batch.unit}
              </Descriptions.Item>
              <Descriptions.Item label="默认主线">{FLOW_LINE_MAP[batch.flow_line_id]?.name}</Descriptions.Item>
              <Descriptions.Item label="当前工序">{STAGE_MAP[batch.current_stage]?.label}</Descriptions.Item>
              <Descriptions.Item label="流程进度">{progress}%</Descriptions.Item>
              <Descriptions.Item label="关联采购单数">{kpi?.purchase_orders ?? 0}</Descriptions.Item>
              <Descriptions.Item label="链路标识" span={2}>
                {batch.correlation_id}
              </Descriptions.Item>
              {batch.parent_batch_id && <Descriptions.Item label="父批次">{batch.parent_batch_id}</Descriptions.Item>}
              {batch.merged_from?.length ? (
                <Descriptions.Item label="合并来源" span={2}>
                  {batch.merged_from.join(', ')}
                </Descriptions.Item>
              ) : null}
            </Descriptions>
          </GlassCard>
          <GlassCard className="section mt-section">
            <h3>子批次（拆分产物）</h3>
            {batch.children?.length ? (
              <Table rowKey="id" columns={childColumns} dataSource={batch.children} scroll={{ x: isMobile ? 480 : 400 }} />
            ) : (
              <EmptyHint title="暂无子批次" description="拆分后产生的子批次将显示在此处" />
            )}
          </GlassCard>
          {(batch.lineage?.length ?? 0) > 0 && (
            <GlassCard className="section mt-section">
              <h3>谱系时间线</h3>
              <Timeline
                items={batch.lineage!.map((ev) => ({
                  color: ev.event_type === 'split' ? 'orange' : 'blue',
                  children: (
                    <>
                      {ev.event_type === 'split' ? '拆分' : '合并'} · {ev.remark}
                      <div style={{ color: 'var(--text-secondary)', fontSize: 12 }}>
                        {new Date(ev.created_at).toLocaleString('zh-CN')}
                      </div>
                    </>
                  ),
                }))}
              />
            </GlassCard>
          )}
          <EntityLinkagePanel correlationId={batch.correlation_id} className="mt-section" />
          <Modal title="拆分批次" open={showSplit} onCancel={() => setShowSplit(false)} footer={null}>
            <p>将当前批次（总量 {batch.quantity}）拆分为多个子批次，各子批次获得独立链路标识。</p>
            {splitForm.map((row, idx) => (
              <Space key={idx} style={{ display: 'flex', marginBottom: 8 }}>
                <InputNumber min={0.001} placeholder="数量" value={row.quantity} onChange={(v) => {
                  const next = [...splitForm]
                  next[idx] = { ...next[idx], quantity: v ?? 1 }
                  setSplitForm(next)
                }} />
                <Input placeholder="子批次号（可选）" value={row.lot_no} onChange={(e) => {
                  const next = [...splitForm]
                  next[idx] = { ...next[idx], lot_no: e.target.value }
                  setSplitForm(next)
                }} style={{ width: 180 }} />
                {splitForm.length > 1 && (
                  <Button danger type="link" onClick={() => setSplitForm(splitForm.filter((_, i) => i !== idx))}>
                    删除
                  </Button>
                )}
              </Space>
            ))}
            <Button block type="dashed" onClick={() => setSplitForm([...splitForm, { quantity: 1, lot_no: '' }])} style={{ marginBottom: 16 }}>
              + 添加拆分项
            </Button>
            <Space style={{ justifyContent: 'flex-end', width: '100%' }}>
              <Button onClick={() => setShowSplit(false)}>取消</Button>
              <Button type="primary" loading={actionLoading} onClick={doSplit}>
                确认拆分
              </Button>
            </Space>
          </Modal>
          <Modal title="合并批次" open={showMerge} onCancel={() => setShowMerge(false)} footer={null}>
            <Form layout="vertical">
              <Form.Item label="源批次（可多选，默认含当前批次）">
                <Select
                  mode="multiple"
                  value={mergeForm.source_batch_ids}
                  options={mergeCandidates.map((b) => ({ label: `${b.lot_no} · ${b.material_name}`, value: b.id }))}
                  onChange={(v) => setMergeForm({ ...mergeForm, source_batch_ids: v })}
                />
              </Form.Item>
              <Form.Item label="目标项目">
                <Select value={mergeForm.target_project_id} options={projectOptions} onChange={(v) => setMergeForm({ ...mergeForm, target_project_id: v })} />
              </Form.Item>
              <Form.Item label="新批次号">
                <Input value={mergeForm.lot_no} placeholder="LOT-MERGE-..." onChange={(e) => setMergeForm({ ...mergeForm, lot_no: e.target.value })} />
              </Form.Item>
              <Form.Item label="备注">
                <Input.TextArea value={mergeForm.remark} onChange={(e) => setMergeForm({ ...mergeForm, remark: e.target.value })} />
              </Form.Item>
            </Form>
            <Space style={{ justifyContent: 'flex-end', width: '100%' }}>
              <Button onClick={() => setShowMerge(false)}>取消</Button>
              <Button type="primary" loading={actionLoading} onClick={doMerge}>
                确认合并
              </Button>
            </Space>
          </Modal>
          <Modal title="推进工序" open={showAdvance} onCancel={() => setShowAdvance(false)} footer={null}>
            <Select value={advanceStage} options={stageOptions} onChange={setAdvanceStage} style={{ width: '100%' }} />
            <Space style={{ justifyContent: 'flex-end', width: '100%', marginTop: 16 }}>
              <Button onClick={() => setShowAdvance(false)}>取消</Button>
              <Button type="primary" loading={actionLoading} onClick={doAdvance}>
                确认
              </Button>
            </Space>
          </Modal>
          <Modal title="编辑批次" open={showEdit} onCancel={() => setShowEdit(false)} footer={null}>
            <Form layout="vertical">
              <Form.Item label="批次号">
                <Input value={editForm.lot_no} onChange={(e) => setEditForm({ ...editForm, lot_no: e.target.value })} />
              </Form.Item>
              <Form.Item label="物料名称">
                <Input value={editForm.material_name} onChange={(e) => setEditForm({ ...editForm, material_name: e.target.value })} />
              </Form.Item>
              <Form.Item label="数量">
                <InputNumber min={0.001} style={{ width: '100%' }} value={editForm.quantity} onChange={(v) => setEditForm({ ...editForm, quantity: v ?? 1 })} />
              </Form.Item>
              <Form.Item label="备注">
                <Input.TextArea value={editForm.remark} onChange={(e) => setEditForm({ ...editForm, remark: e.target.value })} />
              </Form.Item>
            </Form>
            <Space style={{ justifyContent: 'flex-end', width: '100%' }}>
              <Button onClick={() => setShowEdit(false)}>取消</Button>
              <Button type="primary" loading={actionLoading} onClick={doEdit}>
                保存
              </Button>
            </Space>
          </Modal>
        </>
      )}
    </PageShell>
  )
}
