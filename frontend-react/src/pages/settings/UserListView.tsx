import { useCallback, useEffect, useMemo, useState } from 'react'
import { useNavigate } from 'react-router-dom'
import { Button, Space, Table, Tag, message } from 'antd'
import type { ColumnsType } from 'antd/es/table'
import { listUsers, type UserListItem } from '@shared/api/auth'
import { formatRole } from '@shared/config/displayLabels'
import { EmptyHint, GlassCard, PageHeader, PageShell } from '@/components/PageLayout'

export default function UserListView() {
  const navigate = useNavigate()
  const [loading, setLoading] = useState(false)
  const [data, setData] = useState<UserListItem[]>([])

  const load = useCallback(async () => {
    setLoading(true)
    try {
      setData((await listUsers()).data)
    } catch (e) {
      message.error(e instanceof Error ? e.message : '加载失败')
    } finally {
      setLoading(false)
    }
  }, [])

  useEffect(() => {
    void load()
  }, [load])

  const columns: ColumnsType<UserListItem> = useMemo(
    () => [
      { title: '用户名', dataIndex: 'username', width: 120 },
      { title: '显示名', dataIndex: 'display_name', width: 140 },
      { title: '邮箱', dataIndex: 'email', minWidth: 180, ellipsis: true },
      {
        title: '角色',
        dataIndex: 'roles',
        width: 160,
        render: (roles: string[]) => roles.map((r) => formatRole(r)).join('、') || '—',
      },
      {
        title: '状态',
        dataIndex: 'is_active',
        width: 90,
        render: (active: boolean) => <Tag color={active ? 'success' : 'default'}>{active ? '启用' : '禁用'}</Tag>,
      },
      {
        title: '最近登录',
        dataIndex: 'last_login_at',
        width: 170,
        render: (v: string) => v?.slice(0, 19) ?? '—',
      },
    ],
    [],
  )

  return (
    <PageShell>
      <PageHeader
        title="👥 用户列表"
        subtitle="只读查看系统账号与角色（完整组织管理后续扩展）"
        extra={
          <Space>
            <Button onClick={() => navigate('/settings')}>← 返回设置</Button>
            <Button onClick={load}>刷新</Button>
          </Space>
        }
      />
      <GlassCard className="table-wrap">
        {!loading && !data.length ? (
          <EmptyHint title="暂无用户" description="系统中尚未配置用户账号" />
        ) : (
          <>
            <p className="table-scroll-hint">← 左右滑动查看更多列 →</p>
            <Table rowKey="username" columns={columns} dataSource={data} loading={loading} scroll={{ x: 720 }} />
          </>
        )}
      </GlassCard>
    </PageShell>
  )
}
