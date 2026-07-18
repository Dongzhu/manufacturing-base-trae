import { useMemo } from 'react'
import { useNavigate } from 'react-router-dom'
import { Button, Card, Col, Descriptions, Row, Space, Tag, Typography } from 'antd'
import { isDemoMode } from '@shared/api/demo/mode'
import { formatRole } from '@shared/config/displayLabels'
import { useAuthStore } from '@/stores/auth'
import { PageHeader, PageShell } from '@/components/PageLayout'

const { Text } = Typography

const sections = [
  {
    title: '组织与用户',
    desc: '当前登录账号与角色权限；可查看系统用户列表',
    icon: '👥',
    status: '基础可用',
    showUser: true,
    actions: [{ label: '查看用户列表', path: '/settings/users' }],
  },
  {
    title: '流程模板',
    desc: '自定义主线流程、工序跳过规则、个性化展示',
    icon: '📐',
    status: '首页可配置',
    showUser: false,
    actions: [{ label: '前往驾驶舱配置', path: '/' }],
  },
  {
    title: '主数据',
    desc: '物料、产品、供应商、客户等基础档案',
    icon: '📚',
    status: '部分可用',
    showUser: false,
    actions: [
      { label: '供应商', path: '/purchase/suppliers' },
      { label: '物料', path: '/purchase/materials' },
      { label: '物料清单', path: '/production/boms' },
      { label: '客户', path: '/logistics/customers' },
      { label: '项目', path: '/projects' },
    ],
  },
  {
    title: '模板与报告',
    desc: '质检字段模板、报告模板设计',
    icon: '📄',
    status: '可用',
    showUser: false,
    actions: [
      { label: '质检模板', path: '/quality/templates' },
      { label: '报告模板', path: '/templates/reports' },
    ],
  },
  {
    title: '财务结算',
    desc: '发票开具、发送、收款登记与流水查询',
    icon: '💰',
    status: '可用',
    showUser: false,
    actions: [
      { label: '发票管理', path: '/finance/invoices' },
      { label: '收款记录', path: '/finance/payments' },
    ],
  },
  {
    title: '现场与交付',
    desc: '签收入库、安装调试、验收上线、资产管理',
    icon: '🏗️',
    status: '可用',
    showUser: false,
    actions: [
      { label: '签收入库', path: '/logistics/receipts' },
      { label: '安装调试', path: '/field/installations' },
      { label: '验收上线', path: '/field/acceptances' },
      { label: '资产管理', path: '/assets' },
    ],
  },
  {
    title: '系统参数',
    desc: '编号规则、通知策略、集成配置（后续版本扩展）',
    icon: '🔧',
    status: '后续扩展',
    showUser: false,
    actions: [] as Array<{ label: string; path: string }>,
  },
]

export default function SettingsView() {
  const navigate = useNavigate()
  const user = useAuthStore((s) => s.user)
  const runModeLabel = useMemo(() => (isDemoMode() ? '演示模式（无后端）' : '后端联机'), [])

  const userSummary = user ? `${user.display_name || user.username}（${user.username}）` : '未登录'

  return (
    <PageShell>
      <PageHeader title="⚙️ 系统设置" subtitle="配置管理功能始终位于导航最底部，与业务工序分离" />
      <Row gutter={[12, 12]}>
        {sections.map((item) => (
          <Col span={24} key={item.title}>
            <Card className="glass-card setting-card" bordered={false} hoverable>
              <div className="setting-row" style={{ display: 'flex', gap: 12, alignItems: 'flex-start' }}>
                <span className="setting-icon" style={{ fontSize: 24 }}>
                  {item.icon}
                </span>
                <div className="setting-body" style={{ flex: 1 }}>
                  <div className="setting-title" style={{ fontWeight: 600 }}>
                    {item.title}
                  </div>
                  <Text type="secondary">{item.desc}</Text>
                </div>
                <span className="setting-status">{item.status}</span>
              </div>
              {item.showUser && user && (
                <Descriptions column={1} size="small" style={{ marginTop: 12 }}>
                  <Descriptions.Item label="当前用户">{userSummary}</Descriptions.Item>
                  <Descriptions.Item label="角色">
                    <Space size={8} wrap>
                      {user.roles.map((role) => (
                        <Tag key={role} bordered={false}>
                          {formatRole(role)}
                        </Tag>
                      ))}
                    </Space>
                  </Descriptions.Item>
                  <Descriptions.Item label="运行模式">{runModeLabel}</Descriptions.Item>
                </Descriptions>
              )}
              {item.actions.length > 0 && (
                <Space wrap style={{ marginTop: 12 }}>
                  {item.actions.map((act) => (
                    <Button key={act.path} type="primary" ghost onClick={() => navigate(act.path)}>
                      {act.label}
                    </Button>
                  ))}
                </Space>
              )}
            </Card>
          </Col>
        ))}
      </Row>
    </PageShell>
  )
}
