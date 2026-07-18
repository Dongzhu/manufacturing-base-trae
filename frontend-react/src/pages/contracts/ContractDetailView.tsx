import { useCallback, useEffect, useMemo, useState } from 'react'
import { useNavigate, useParams, useLocation } from 'react-router-dom'
import {
  Button, Descriptions, Form, Input, InputNumber, Modal, Popconfirm, Select, Space, Spin, Tag, message,
} from 'antd'
import {
  getContract, updateContract, deleteContract, contractAction, createContract,
  CONTRACT_TYPES, CONTRACT_STATUS, type Contract,
} from '@shared/api/contract'
import { STAGE_MAP, PROCESS_STAGES, type ProcessStageKey } from '@shared/config/processFlow'
import { formatEntityType } from '@shared/config/displayLabels'
import { EntityCapabilityTags } from '@/components/EntityCapabilityTags'
import { EntityLinkagePanel } from '@/components/EntityLinkagePanel'
import { ContractRelatedPanel } from '@/components/ContractRelatedPanel'
import { TraceTimelinePanel } from '@/components/TraceTimelinePanel'
import { GlassCard, PageHeader, PageShell } from '@/components/PageLayout'
import { useBreakpoints } from '@/hooks'
import { traceUrl } from '@/utils/routeNavigation'

function errMsg(e: unknown, fallback: string) {
  return e instanceof Error ? e.message : fallback
}

export default function ContractDetailView() {
  const { id } = useParams<{ id: string }>()
  const location = useLocation()
  const navigate = useNavigate()
  const { isMobile } = useBreakpoints()
  const isCreate = location.pathname.endsWith('/create')

  const [loading, setLoading] = useState(!isCreate)
  const [acting, setActing] = useState(false)
  const [contract, setContract] = useState<Contract | null>(null)
  const [traceReloadToken, setTraceReloadToken] = useState(0)
  const [editOpen, setEditOpen] = useState(false)
  const [form] = Form.useForm()
  const [createForm] = Form.useForm()

  const typeOptions = useMemo(() => Object.entries(CONTRACT_TYPES).map(([value, label]) => ({ label, value })), [])
  const stageOptions = useMemo(() => PROCESS_STAGES.map((s) => ({ label: s.label, value: s.key })), [])
  const canEdit = contract?.status === 'draft' || contract?.status === 'pending'

  const load = useCallback(async () => {
    if (isCreate || !id) {
      setLoading(false)
      createForm.setFieldsValue({ contract_type: 'framework', total_amount: 0, correlation_id: crypto.randomUUID() })
      return
    }
    setLoading(true)
    try {
      const res = await getContract(id)
      setContract(res.data)
      setTraceReloadToken((t) => t + 1)
    } catch (e) {
      message.error(errMsg(e, '加载失败'))
    } finally {
      setLoading(false)
    }
  }, [createForm, id, isCreate])

  useEffect(() => { void load() }, [load])

  async function handleAction(action: 'submit' | 'sign' | 'execute' | 'complete' | 'terminate') {
    if (!contract) return
    setActing(true)
    try {
      const res = await contractAction(contract.id, action)
      setContract(res.data)
      setTraceReloadToken((t) => t + 1)
      message.success('操作成功')
    } catch (e) {
      message.error(errMsg(e, '操作失败'))
    } finally {
      setActing(false)
    }
  }

  async function handleDelete() {
    if (!contract) return
    setActing(true)
    try {
      await deleteContract(contract.id)
      message.success('已删除')
      navigate('/contracts')
    } catch (e) {
      message.error(errMsg(e, '删除失败'))
    } finally {
      setActing(false)
    }
  }

  async function saveCreate() {
    const values = await createForm.validateFields()
    setActing(true)
    try {
      const res = await createContract({
        title: values.title,
        contract_type: values.contract_type,
        stage: values.stage,
        party_name: values.party_name,
        material_name: values.material_name,
        total_amount: values.total_amount ?? 0,
        correlation_id: values.correlation_id ?? crypto.randomUUID(),
        remark: values.remark,
      })
      message.success('合同已创建')
      navigate(`/contracts/${res.data.id}`, { replace: true })
    } catch (e) {
      message.error(errMsg(e, '创建失败'))
    } finally {
      setActing(false)
    }
  }

  async function saveEdit() {
    if (!contract) return
    const values = await form.validateFields()
    setActing(true)
    try {
      const res = await updateContract(contract.id, values)
      setContract(res.data)
      setEditOpen(false)
      message.success('已保存')
    } catch (e) {
      message.error(errMsg(e, '保存失败'))
    } finally {
      setActing(false)
    }
  }

  if (isCreate) {
    return (
      <PageShell>
        <PageHeader title="新建合同" extra={<EntityCapabilityTags entityKey="contracts" />} />
        <GlassCard>
          <Form form={createForm} layout="vertical" style={{ maxWidth: 560 }}>
            <Form.Item name="title" label="标题" rules={[{ required: true }]}>
              <Input placeholder="合同标题" />
            </Form.Item>
            <Form.Item name="contract_type" label="类型" rules={[{ required: true }]}>
              <Select options={typeOptions} />
            </Form.Item>
            <Form.Item name="stage" label="工序">
              <Select options={stageOptions} allowClear placeholder="关联工序" />
            </Form.Item>
            <Form.Item name="party_name" label="签约方">
              <Input placeholder="供应商/客户名称" />
            </Form.Item>
            <Form.Item name="material_name" label="货品">
              <Input placeholder="关联货品名称" />
            </Form.Item>
            <Form.Item name="total_amount" label="金额">
              <InputNumber min={0} style={{ width: '100%' }} />
            </Form.Item>
            <Form.Item name="remark" label="备注">
              <Input.TextArea rows={2} />
            </Form.Item>
            <Form.Item name="correlation_id" hidden><Input /></Form.Item>
            <Space>
              <Button onClick={() => navigate(-1)}>取消</Button>
              <Button type="primary" loading={acting} onClick={() => void saveCreate()}>创建</Button>
            </Space>
          </Form>
        </GlassCard>
      </PageShell>
    )
  }

  return (
    <PageShell>
      <Spin spinning={loading}>
        {contract && (
          <>
            <PageHeader
              title={contract.title}
              tags={(
                <Space>
                  <Tag>{CONTRACT_TYPES[contract.contract_type] ?? contract.contract_type}</Tag>
                  <Tag>{CONTRACT_STATUS[contract.status]?.label ?? contract.status}</Tag>
                  <EntityCapabilityTags entityKey="contracts" />
                </Space>
              )}
              extra={(
                <Space wrap>
                  <Button onClick={() => navigate('/contracts')}>返回列表</Button>
                  {canEdit && (
                    <Button onClick={() => {
                      form.setFieldsValue({
                        title: contract.title,
                        total_amount: contract.total_amount,
                        party_name: contract.party_name,
                        material_name: contract.material_name,
                        remark: contract.remark,
                      })
                      setEditOpen(true)
                    }}
                    >
                      编辑
                    </Button>
                  )}
                  {contract.status === 'draft' && <Button loading={acting} onClick={() => void handleAction('submit')}>提交</Button>}
                  {contract.status === 'pending' && <Button type="primary" loading={acting} onClick={() => void handleAction('sign')}>签署</Button>}
                  {contract.status === 'signed' && <Button loading={acting} onClick={() => void handleAction('execute')}>开始执行</Button>}
                  {contract.status === 'executing' && <Button loading={acting} onClick={() => void handleAction('complete')}>完成</Button>}
                  {contract.status === 'draft' && (
                    <Popconfirm title="确认删除该合同？" onConfirm={() => void handleDelete()}>
                      <Button danger loading={acting}>删除</Button>
                    </Popconfirm>
                  )}
                  <Button onClick={() => navigate(traceUrl(contract.correlation_id))}>追溯</Button>
                </Space>
              )}
            />
            <GlassCard>
              <Descriptions bordered column={isMobile ? 1 : 2}>
                <Descriptions.Item label="合同编号">{contract.contract_no}</Descriptions.Item>
                <Descriptions.Item label="签约方">{contract.party_name || '-'}</Descriptions.Item>
                <Descriptions.Item label="工序">{contract.stage ? STAGE_MAP[contract.stage as ProcessStageKey]?.label ?? contract.stage : '-'}</Descriptions.Item>
                <Descriptions.Item label="货品">{contract.material_name || '-'}</Descriptions.Item>
                <Descriptions.Item label="金额">¥{contract.total_amount.toLocaleString()} {contract.currency}</Descriptions.Item>
                <Descriptions.Item label="来源单据">{contract.reference_type ? `${formatEntityType(contract.reference_type)} / ${contract.reference_id?.slice(0, 8)}…` : '手动创建'}</Descriptions.Item>
                <Descriptions.Item label="签署日期">{contract.sign_date?.slice(0, 10) ?? '-'}</Descriptions.Item>
                <Descriptions.Item label="有效期">{contract.effective_date?.slice(0, 10) ?? '-'} ~ {contract.expiry_date?.slice(0, 10) ?? '-'}</Descriptions.Item>
                {contract.remark && <Descriptions.Item label="备注" span={2}>{contract.remark}</Descriptions.Item>}
              </Descriptions>
            </GlassCard>
            <TraceTimelinePanel correlationId={contract.correlation_id} highlightEntityId={contract.id} reloadToken={traceReloadToken} />
            <ContractRelatedPanel
              referenceType={contract.reference_type}
              referenceId={contract.reference_id}
              correlationId={contract.correlation_id}
              excludeId={contract.id}
              compact
            />
            <EntityLinkagePanel
              correlationId={contract.correlation_id}
              projectId={contract.project_id}
              batchId={contract.batch_id}
              currentEntityId={contract.id}
            />
          </>
        )}
      </Spin>
      <Modal title="编辑合同" open={editOpen} onCancel={() => setEditOpen(false)} onOk={() => void saveEdit()} confirmLoading={acting}>
        <Form form={form} layout="vertical">
          <Form.Item name="title" label="标题" rules={[{ required: true }]}><Input /></Form.Item>
          <Form.Item name="party_name" label="签约方"><Input /></Form.Item>
          <Form.Item name="material_name" label="货品"><Input /></Form.Item>
          <Form.Item name="total_amount" label="金额"><InputNumber min={0} style={{ width: '100%' }} /></Form.Item>
          <Form.Item name="remark" label="备注"><Input.TextArea rows={2} /></Form.Item>
        </Form>
      </Modal>
    </PageShell>
  )
}
