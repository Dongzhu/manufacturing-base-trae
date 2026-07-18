import { useCallback, useEffect, useMemo, useState } from 'react'
import { useNavigate } from 'react-router-dom'
import { Button, Popconfirm, Space, Table, Tag, message } from 'antd'
import type { ColumnsType } from 'antd/es/table'
import { deleteProject, listProjects } from '@shared/api/project'
import type { Project } from '@shared/domain/project-batch'
import { FLOW_LINE_MAP, STAGE_MAP } from '@shared/config/processFlow'
import { EntityCapabilityTags } from '@/components/EntityCapabilityTags'
import { ImportExportToolbar } from '@/components/ImportExportToolbar'
import { EmptyHint, GlassCard, PageHeader, PageShell } from '@/components/PageLayout'
import { useBreakpoints } from '@/hooks'
import { useWorkContextStore } from '@/stores/workContext'

const statusColor: Record<string, string> = {
  planning: 'default',
  executing: 'processing',
  delivering: 'warning',
  completed: 'success',
}

const statusLabel: Record<string, string> = {
  planning: '规划中',
  executing: '执行中',
  delivering: '交付中',
  completed: '已完工',
}

export default function ProjectListView() {
  const navigate = useNavigate()
  const workCtx = useWorkContextStore()
  const { isMobile } = useBreakpoints()
  const [loading, setLoading] = useState(false)
  const [projects, setProjects] = useState<Project[]>([])

  const load = useCallback(async () => {
    setLoading(true)
    try {
      setProjects((await listProjects({ page_size: 50 })).data.items)
    } catch (e) {
      message.error(e instanceof Error ? e.message : '加载失败')
    } finally {
      setLoading(false)
    }
  }, [])

  useEffect(() => {
    void load()
  }, [load])

  function enterProject(p: Project) {
    workCtx.enterProject(p)
    navigate('/')
  }

  async function handleDelete(p: Project) {
    try {
      await deleteProject(p.id)
      message.success('项目已删除')
      void load()
    } catch (e) {
      message.error(e instanceof Error ? e.message : '删除失败')
    }
  }

  const columns: ColumnsType<Project> = useMemo(
    () => [
      { title: '项目编号', dataIndex: 'code', width: 140 },
      { title: '项目名称', dataIndex: 'name', minWidth: 180 },
      { title: '客户', dataIndex: 'customer', width: 140 },
      {
        title: '默认主线',
        dataIndex: 'flow_line_id',
        width: 150,
        render: (v: string) => FLOW_LINE_MAP[v as keyof typeof FLOW_LINE_MAP]?.name ?? v,
      },
      {
        title: '汇总工序',
        dataIndex: 'current_stage',
        width: 110,
        render: (v: string) => STAGE_MAP[v as keyof typeof STAGE_MAP]?.label ?? v,
      },
      {
        title: '状态',
        dataIndex: 'status',
        width: 90,
        render: (status: string) => <Tag color={statusColor[status]}>{statusLabel[status] ?? status}</Tag>,
      },
      {
        title: '操作',
        key: 'actions',
        width: 320,
        render: (_, row) => (
          <Space size={4}>
            <Button type="link" onClick={() => navigate(`/projects/${row.id}`)}>
              详情
            </Button>
            <Button type="link" onClick={() => enterProject(row)}>
              进入全链路
            </Button>
            <Button type="link" onClick={() => navigate(`/projects/${row.id}/edit`)}>
              编辑
            </Button>
            <Popconfirm title="确认删除该项目？（需无活跃批次）" onConfirm={() => handleDelete(row)}>
              <Button type="link" danger>
                删除
              </Button>
            </Popconfirm>
          </Space>
        ),
      },
    ],
    [navigate, workCtx],
  )

  return (
    <PageShell>
      <PageHeader
        title="项目管理"
        subtitle="项目为业务容器，可含多批次货物；每批次独立链路标识承载全链路单据"
        tags={<EntityCapabilityTags entityKey="projects" />}
        extra={
          <Space wrap>
            <ImportExportToolbar entity="projects" label="项目" importable={false} />
            <Button type="primary" onClick={() => navigate('/projects/create')}>
              新建项目
            </Button>
          </Space>
        }
      />
      <GlassCard className="table-wrap">
        {!loading && !projects.length ? (
          <EmptyHint
            title="暂无项目"
            description="创建项目后可管理多批次货物与全链路单据"
            action={
              <Button type="primary" onClick={() => navigate('/projects/create')}>
                新建项目
              </Button>
            }
          />
        ) : (
          <Table rowKey="id" loading={loading} columns={columns} dataSource={projects} scroll={{ x: isMobile ? 900 : undefined }} />
        )}
      </GlassCard>
    </PageShell>
  )
}
