import { Card, Space, Typography } from 'antd'
import type { ReactNode } from 'react'

const { Title, Text } = Typography

interface PageHeaderProps {
  title: string
  subtitle?: string
  extra?: ReactNode
  tags?: ReactNode
}

export function PageHeader({ title, subtitle, extra, tags }: PageHeaderProps) {
  return (
    <div className="page-header">
      <div>
        <Space align="center" wrap>
          <Title level={3} style={{ margin: 0, color: 'var(--text-primary)' }}>
            {title}
          </Title>
          {tags}
        </Space>
        {subtitle && (
          <Text type="secondary" style={{ display: 'block', marginTop: 4 }}>
            {subtitle}
          </Text>
        )}
      </div>
      {extra && <Space wrap>{extra}</Space>}
    </div>
  )
}

export function PageShell({ children }: { children: ReactNode }) {
  return <div className="page">{children}</div>
}

export function GlassCard({ children, className, onClick }: { children: ReactNode; className?: string; onClick?: () => void }) {
  return (
    <Card bordered={false} className={`glass-card ${className ?? ''}`} onClick={onClick}>
      {children}
    </Card>
  )
}

export function EmptyHint({ title, description, action }: { title: string; description?: string; action?: ReactNode }) {
  return (
    <div className="empty-hint">
      <Title level={5}>{title}</Title>
      {description && <Text type="secondary">{description}</Text>}
      {action && <div style={{ marginTop: 16 }}>{action}</div>}
    </div>
  )
}
