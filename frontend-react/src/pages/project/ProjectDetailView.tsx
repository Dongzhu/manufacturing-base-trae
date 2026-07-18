import { useCallback, useEffect, useMemo, useState } from 'react'
import { useNavigate, useParams } from 'react-router-dom'
import { Button, Descriptions, Popconfirm, Progress, Space, Table, Tag, message } from 'antd'
import type { ColumnsType } from 'antd/es/table'
import { getDashboardSummary } from '@shared/api/dashboard'
import { deleteProject, getProject, type ProjectDetail } from '@shared/api/project'
import type { GoodsBatch } from '@shared/domain/project-batch'
import { FLOW_LINE_MAP, STAGE_MAP } from '@shared/config/processFlow'
import { EntityCapabilityTags } from '@/components/EntityCapabilityTags'
import { EntityLinkagePanel } from '@/components/EntityLinkagePanel'
import { EmptyHint, GlassCard, PageHeader, PageShell } from '@/components/PageLayout'
import { useBreakpoints } from '@/hooks'
import { useWorkContextStore } from '@/stores/workContext'

const lifecycleLabel: Record<string, string> = { active: '活跃', split: '已拆分', merged: '已合并', closed: '已关闭' }
const relationTypeLabel: Record<string, string> = {
  related: '关联',
  child: '子项目',
  cross: '交叉',
  split_from: '拆分来源',
}

export default function ProjectDetailView() {
  const { id = '' } = useParams()
  const navigate = useNavigate()
  const workCtx = useWorkContextStore()
  const { isMobile } = useBreakpoints()
  const [loading, setLoading] = useState(true)
  const [project, setProject] = useState<ProjectDetail | null>(null)
  const [kpi, setKpi] = useState<{ flow_progress?: number; purchase_orders?: number; production_orders?: number } | null>(null)

  const load = useCallback(async () => {
    setLoading(true)
    try {
      const [projRes, dashRes] = await Promise.all([getProject(id), getDashboardSummary({ project_id: id })])
      setProject(projRes.data)
      setKpi(dashRes.data)
    } catch (e) {
      message.error(e instanceof Error ? e.message : '加载失败')
    } finally {
      setLoading(false)
    }
  }, [id])

  useEffect(() => {
    void load()
  }, [load])

  const activeBatches = useMemo(() => project?.batches.filter((b) => b.lifecycle === 'active') ?? [], [project])

  function enterProject() {
    if (!project) return
    workCtx.enterProject(project)
    navigate('/')
  }

  function enterBatch(b: GoodsBatch) {
    workCtx.enterBatch(b)
    navigate('/')
  }

  async function handleDelete() {
    if (!project) return
    try {
      await deleteProject(project.id)
      message.success('项目已删除')
      navigate('/projects')
    } catch (e) {
      message.error(e instanceof Error ? e.message : '删除失败')
    }
  }

  const batchColumns: ColumnsType<GoodsBatch> = useMemo(
    () => [
      { title: '批次号', dataIndex: 'lot_no', width: 160 },
      { title: '物料', dataIndex: 'material_name', minWidth: 140 },
      { title: '数量', dataIndex: 'quantity', width: 80 },
      {
        title: '主线',
        dataIndex: 'flow_line_id',
        width: 120,
        render: (v: string) => FLOW_LINE_MAP[v as keyof typeof FLOW_LINE_MAP]?.name ?? v,
      },
      {
        title: '当前工序',
        dataIndex: 'current_stage',
        width: 100,
        render: (v: string) => STAGE_MAP[v as keyof typeof STAGE_MAP]?.label ?? v,
      },
      {
        title: '生命周期',
        dataIndex: 'lifecycle',
        width: 80,
        render: (v: string) => <Tag color={v === 'active' ? 'success' : 'default'}>{lifecycleLabel[v] ?? v}</Tag>,
      },
      {
        title: '操作',
        key: 'actions',
        width: 200,
        render: (_, row) => (
          <Space size={4}>
            <Button type="link" onClick={() => navigate(`/batches/${row.id}`)}>
              详情
            </Button>
            {row.lifecycle === 'active' && (
              <Button type="link" onClick={() => enterBatch(row)}>
                进入全链路
              </Button>
            )}
          </Space>
        ),
      },
    ],
    [navigate, workCtx],
  )

  if (!project && !loading) return null

  return (
    <PageShell>
      {project && (
        <>
          <PageHeader
            title={project.name}
            subtitle={`${project.code} · ${project.customer}`}
            tags={<EntityCapabilityTags entityKey="projects" />}
            extra={
              <Space wrap>
                <Button type="primary" onClick={enterProject}>
                  进入全链路工作台
                </Button>
                <Button onClick={() => navigate(`/projects/${project.id}/edit`)}>编辑</Button>
                <Button onClick={() => navigate(`/batches/create?project_id=${project.id}`)}>新建批次</Button>
                <Popconfirm title="确认删除该项目？（需无活跃批次）" onConfirm={handleDelete}>
                  <Button danger>删除项目</Button>
                </Popconfirm>
                <Button onClick={() => navigate(-1)}>← 返回</Button>
              </Space>
            }
          />
          <GlassCard className="section">
            <h3>项目概览</h3>
            <Descriptions bordered column={2}>
              <Descriptions.Item label="默认主线">{FLOW_LINE_MAP[project.flow_line_id]?.name}</Descriptions.Item>
              <Descriptions.Item label="汇总工序">{STAGE_MAP[project.current_stage]?.label}</Descriptions.Item>
              <Descriptions.Item label="父项目">
                {project.parent_project ? (
                  <Button type="link" onClick={() => navigate(`/projects/${project.parent_project!.id}`)}>
                    {project.parent_project.code} · {project.parent_project.name}
                  </Button>
                ) : (
                  '—'
                )}
              </Descriptions.Item>
              <Descriptions.Item label="活跃批次数">{activeBatches.length}</Descriptions.Item>
              <Descriptions.Item label="子项目数">{project.child_projects?.length ?? 0}</Descriptions.Item>
              <Descriptions.Item label="流程进度">
                <Progress percent={kpi?.flow_progress ?? 0} style={{ maxWidth: 200 }} />
              </Descriptions.Item>
              <Descriptions.Item label="关联采购单">{kpi?.purchase_orders ?? 0}</Descriptions.Item>
              <Descriptions.Item label="关联生产工单">{kpi?.production_orders ?? 0}</Descriptions.Item>
              <Descriptions.Item label="根链路标识" span={2}>
                {project.root_correlation_id}
              </Descriptions.Item>
            </Descriptions>
          </GlassCard>
          {(project.child_projects?.length ?? 0) > 0 && (
            <GlassCard className="section mt-section">
              <h3>子项目</h3>
              <Space wrap>
                {project.child_projects!.map((child) => (
                  <Button key={child.id} type="link" onClick={() => navigate(`/projects/${child.id}`)}>
                    {child.code} · {child.name}
                  </Button>
                ))}
              </Space>
            </GlassCard>
          )}
          {(project.relations?.length ?? 0) > 0 && (
            <GlassCard className="section mt-section">
              <h3>关联项目</h3>
              <Space direction="vertical" size={8}>
                {project.relations!.map((rel) => (
                  <div key={rel.id} className="relation-row" style={{ display: 'flex', gap: 8, flexWrap: 'wrap', alignItems: 'center' }}>
                    <Tag bordered={false}>{relationTypeLabel[rel.relation_type] ?? rel.relation_type}</Tag>
                    {rel.target_project && (
                      <Button type="link" onClick={() => navigate(`/projects/${rel.target_project!.id}`)}>
                        {rel.target_project.code} · {rel.target_project.name}
                      </Button>
                    )}
                    {rel.remark && <span style={{ color: 'var(--text-secondary)' }}>{rel.remark}</span>}
                  </div>
                ))}
              </Space>
            </GlassCard>
          )}
          <GlassCard className="section mt-section">
            <h3>货物批次</h3>
            <p className="hint">每批次独立链路标识，承载采购/生产/质检/出库/发货等全链路单据</p>
            {project.batches.length ? (
              <Table rowKey="id" columns={batchColumns} dataSource={project.batches} scroll={{ x: isMobile ? 880 : 800 }} />
            ) : (
              <EmptyHint
                title="暂无批次"
                description="创建批次后可管理全链路单据与进度指标"
                action={
                  <Button type="primary" onClick={() => navigate(`/batches/create?project_id=${project.id}`)}>
                    新建批次
                  </Button>
                }
              />
            )}
          </GlassCard>
          <EntityLinkagePanel correlationId={project.root_correlation_id} className="mt-section" />
          <GlassCard className="section mt-section">
            <h3>治理说明</h3>
            <ul>
              <li>项目级根链路标识用于汇总视图与跨批次进度统计</li>
              <li>批次级链路标识关联采购/生产/质检/出库/发货/现场/发票等单据</li>
              <li>拆分后原批次生命周期变为「已拆分」，子批次继承独立链路标识继续流转</li>
              <li>合并后源批次生命周期变为「已合并」，目标批次承接合并后的链路标识</li>
            </ul>
          </GlassCard>
        </>
      )}
    </PageShell>
  )
}
