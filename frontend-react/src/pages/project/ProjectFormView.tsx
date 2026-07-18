import { useEffect, useMemo, useState } from 'react'
import { useNavigate, useParams } from 'react-router-dom'
import { Button, Form, Input, Popconfirm, Select, Space, Table, message } from 'antd'
import type { ColumnsType } from 'antd/es/table'
import {
  addProjectRelation,
  createProject,
  deleteProjectRelation,
  getProject,
  listProjects,
  updateProject,
} from '@shared/api/project'
import type { Project, ProjectRelation, ProjectRelationType } from '@shared/domain/project-batch'
import { FLOW_LINES, type FlowLineId } from '@shared/config/processFlow'
import { GlassCard, PageHeader, PageShell } from '@/components/PageLayout'

const relationTypeOptions = [
  { label: '关联', value: 'related' },
  { label: '子项目', value: 'child' },
  { label: '交叉引用', value: 'cross' },
  { label: '拆分来源', value: 'split_from' },
]

const relationTypeLabel: Record<string, string> = {
  related: '关联',
  child: '子项目',
  cross: '交叉',
  split_from: '拆分来源',
}

export default function ProjectFormView() {
  const { id } = useParams()
  const navigate = useNavigate()
  const isEdit = Boolean(id)
  const [loading, setLoading] = useState(false)
  const [allProjects, setAllProjects] = useState<Project[]>([])
  const [relations, setRelations] = useState<ProjectRelation[]>([])
  const [pendingRelations, setPendingRelations] = useState<
    Array<{ target_project_id: string; relation_type: ProjectRelationType; remark: string }>
  >([])
  const [newRelation, setNewRelation] = useState({
    target_project_id: null as string | null,
    relation_type: 'related' as ProjectRelationType,
    remark: '',
  })
  const [form, setForm] = useState({
    code: '',
    name: '',
    customer: '',
    flow_line_id: 'standard' as FlowLineId,
    remark: '',
    parent_project_id: null as string | null,
  })

  const flowOptions = FLOW_LINES.map((f) => ({ label: f.name, value: f.id }))
  const parentOptions = allProjects.filter((p) => p.id !== id).map((p) => ({ label: `${p.code} · ${p.name}`, value: p.id }))
  const targetOptions = parentOptions

  const displayRelations = isEdit
    ? relations
    : (pendingRelations.map((r, i) => ({
        id: `pending-${i}`,
        source_project_id: '',
        target_project_id: r.target_project_id,
        relation_type: r.relation_type,
        remark: r.remark,
        target_project: allProjects.find((p) => p.id === r.target_project_id),
      })) as ProjectRelation[])

  useEffect(() => {
    void listProjects({ page_size: 200 })
      .then((res) => setAllProjects(res.data.items))
      .catch(() => {})
  }, [])

  useEffect(() => {
    if (!isEdit || !id) return
    setLoading(true)
    getProject(id)
      .then((res) => {
        const p = res.data
        setForm({
          code: p.code,
          name: p.name,
          customer: p.customer,
          flow_line_id: p.flow_line_id,
          remark: p.remark ?? '',
          parent_project_id: p.parent_project_id ?? null,
        })
        setRelations(p.relations ?? [])
      })
      .catch((e) => message.error(e instanceof Error ? e.message : '加载失败'))
      .finally(() => setLoading(false))
  }, [isEdit, id])

  async function addRelationApi() {
    if (!newRelation.target_project_id || !id) return
    try {
      const res = await addProjectRelation(id, {
        target_project_id: newRelation.target_project_id,
        relation_type: newRelation.relation_type,
        remark: newRelation.remark,
      })
      setRelations([res.data, ...relations])
      setNewRelation({ target_project_id: null, relation_type: 'related', remark: '' })
      message.success('关联已添加')
    } catch (e) {
      message.error(e instanceof Error ? e.message : '添加失败')
    }
  }

  function addRelation() {
    if (!newRelation.target_project_id) {
      message.warning('请选择关联项目')
      return
    }
    const dup = displayRelations.some(
      (r) => r.target_project_id === newRelation.target_project_id && r.relation_type === newRelation.relation_type,
    )
    if (dup) {
      message.warning('相同类型的关联已存在')
      return
    }
    if (isEdit) {
      void addRelationApi()
      return
    }
    setPendingRelations([
      ...pendingRelations,
      {
        target_project_id: newRelation.target_project_id,
        relation_type: newRelation.relation_type,
        remark: newRelation.remark,
      },
    ])
    setNewRelation({ target_project_id: null, relation_type: 'related', remark: '' })
  }

  async function removeRelation(r: ProjectRelation) {
    if (!isEdit) {
      setPendingRelations(
        pendingRelations.filter(
          (p) => !(p.target_project_id === r.target_project_id && p.relation_type === r.relation_type),
        ),
      )
      return
    }
    if (!id) return
    try {
      await deleteProjectRelation(id, r.id)
      setRelations(relations.filter((x) => x.id !== r.id))
      message.success('关联已移除')
    } catch (e) {
      message.error(e instanceof Error ? e.message : '移除失败')
    }
  }

  async function submit() {
    if (!form.code || !form.name || !form.customer) {
      message.warning('请填写必填项')
      return
    }
    setLoading(true)
    try {
      if (isEdit && id) {
        const body: Parameters<typeof updateProject>[1] = {
          name: form.name,
          customer: form.customer,
          flow_line_id: form.flow_line_id,
          remark: form.remark,
        }
        if (form.parent_project_id) body.parent_project_id = form.parent_project_id
        else body.clear_parent = true
        await updateProject(id, body)
        message.success('项目已更新')
        navigate(`/projects/${id}`)
      } else {
        const res = await createProject({
          code: form.code,
          name: form.name,
          customer: form.customer,
          flow_line_id: form.flow_line_id,
          remark: form.remark,
          parent_project_id: form.parent_project_id,
        })
        for (const rel of pendingRelations) {
          await addProjectRelation(res.data.id, rel)
        }
        message.success('项目已创建')
        navigate(`/projects/${res.data.id}`)
      }
    } catch (e) {
      message.error(e instanceof Error ? e.message : '保存失败')
    } finally {
      setLoading(false)
    }
  }

  const relationColumns: ColumnsType<ProjectRelation> = useMemo(
    () => [
      {
        title: '关联项目',
        key: 'target',
        render: (_, r) => {
          const t = r.target_project
          return t ? `${t.code} · ${t.name}` : r.target_project_id
        },
      },
      {
        title: '关系类型',
        dataIndex: 'relation_type',
        width: 100,
        render: (v: string) => relationTypeLabel[v] ?? v,
      },
      { title: '备注', dataIndex: 'remark', ellipsis: true },
      {
        title: '操作',
        key: 'actions',
        width: 80,
        render: (_, r) => (
          <Popconfirm title="确认移除该关联？" onConfirm={() => removeRelation(r)}>
            <Button type="link" danger size="small">
              移除
            </Button>
          </Popconfirm>
        ),
      },
    ],
    [relations, pendingRelations, isEdit],
  )

  return (
    <PageShell>
      <PageHeader
        title={isEdit ? '编辑项目' : '新建项目'}
        subtitle="可配置父项目层级与跨项目关联，便于子项目、分项目及交叉引用场景"
        extra={<Button onClick={() => navigate(-1)}>← 返回</Button>}
      />
      <GlassCard className="form-card form-card--narrow">
        <Form layout="vertical" disabled={loading}>
          <Form.Item label="项目编号" required>
            <Input value={form.code} disabled={isEdit} placeholder="PRJ-2026-XX01" onChange={(e) => setForm({ ...form, code: e.target.value })} />
          </Form.Item>
          <Form.Item label="项目名称" required>
            <Input value={form.name} placeholder="客户项目名称" onChange={(e) => setForm({ ...form, name: e.target.value })} />
          </Form.Item>
          <Form.Item label="客户" required>
            <Input value={form.customer} onChange={(e) => setForm({ ...form, customer: e.target.value })} />
          </Form.Item>
          <Form.Item label="父项目（子项目 / 分项目）">
            <Select
              value={form.parent_project_id ?? undefined}
              options={parentOptions}
              allowClear
              showSearch
              optionFilterProp="label"
              placeholder="无则作为独立根项目"
              onChange={(v) => setForm({ ...form, parent_project_id: v ?? null })}
            />
          </Form.Item>
          <Form.Item label="默认主线流程">
            <Select value={form.flow_line_id} options={flowOptions} onChange={(v) => setForm({ ...form, flow_line_id: v })} />
          </Form.Item>
          <Form.Item label="备注">
            <Input.TextArea rows={3} value={form.remark} onChange={(e) => setForm({ ...form, remark: e.target.value })} />
          </Form.Item>
          <div className="relations-section">
            <h3>项目关联</h3>
            <p className="section-hint">配置交叉引用、拆分来源等关联关系，将在项目树中展示</p>
            <Space wrap style={{ marginBottom: 12 }}>
              <Select
                value={newRelation.target_project_id ?? undefined}
                options={targetOptions}
                allowClear
                showSearch
                optionFilterProp="label"
                placeholder="选择关联项目"
                style={{ minWidth: 220 }}
                onChange={(v) => setNewRelation({ ...newRelation, target_project_id: v ?? null })}
              />
              <Select
                value={newRelation.relation_type}
                options={relationTypeOptions}
                style={{ minWidth: 140 }}
                onChange={(v) => setNewRelation({ ...newRelation, relation_type: v })}
              />
              <Input
                value={newRelation.remark}
                placeholder="备注（可选）"
                style={{ minWidth: 160 }}
                onChange={(e) => setNewRelation({ ...newRelation, remark: e.target.value })}
              />
              <Button onClick={addRelation}>添加关联</Button>
            </Space>
            {displayRelations.length > 0 && (
              <Table rowKey="id" size="small" columns={relationColumns} dataSource={displayRelations} pagination={false} />
            )}
          </div>
          <Space style={{ marginTop: 16 }}>
            <Button type="primary" loading={loading} onClick={submit}>
              保存
            </Button>
            <Button onClick={() => navigate(-1)}>取消</Button>
          </Space>
        </Form>
      </GlassCard>
    </PageShell>
  )
}
