import { useEffect, useState } from 'react'
import { useNavigate, useSearchParams } from 'react-router-dom'
import { Alert, Button, Card, Form, Input, Space, Typography, message } from 'antd'
import { createDemoToken, enableDemoMode } from '@shared/api/demo/mode'
import { DEMO_USER } from '@shared/api/demo/seed-data'
import { refreshTokenCache } from '@shared/api/request'
import { useAuthStore } from '@/stores/auth'

const { Title, Text } = Typography

export default function LoginView() {
  const navigate = useNavigate()
  const [params] = useSearchParams()
  const { login, isLoggedIn } = useAuthStore()
  const [loading, setLoading] = useState(false)
  const [demoLoading, setDemoLoading] = useState(false)
  const sessionExpired = params.get('expired') === '1'

  useEffect(() => {
    if (isLoggedIn) {
      const redirect = params.get('redirect')
      navigate(redirect && redirect.startsWith('/') ? redirect : '/', { replace: true })
    }
    // 仅依赖具体的 query 值，避免 params 对象引用变化引发不必要重渲染
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [isLoggedIn, navigate, params.get('redirect')])

  async function handleLogin(values: { username: string; password: string }) {
    setLoading(true)
    try {
      await login(values.username, values.password)
      refreshTokenCache()
      message.success('登录成功')
      const redirect = params.get('redirect')
      navigate(redirect && redirect.startsWith('/') && redirect !== '/login' ? redirect : '/', { replace: true })
    } catch (e) {
      message.error(e instanceof Error ? e.message : '登录失败，请确认后端服务已启动')
    } finally {
      setLoading(false)
    }
  }

  async function handleDemoMode() {
    setDemoLoading(true)
    try {
      // 演示模式 = enable flag + create token，两者本质独立可"并行"
      enableDemoMode()
      const token = createDemoToken()
      localStorage.setItem('access_token', token)
      localStorage.setItem('user', JSON.stringify(DEMO_USER))
      refreshTokenCache()
      useAuthStore.setState({ token, user: DEMO_USER, isLoggedIn: true, ready: true })
      message.success('已进入演示模式')
      navigate('/', { replace: true })
    } finally {
      setDemoLoading(false)
    }
  }

  return (
    <div className="login-page">
      <Card className="login-card glass-card" style={{ width: 'min(100% - 32px, 440px)' }}>
        <Space direction="vertical" size="middle" style={{ width: '100%' }}>
          <div className="login-header">
            <span className="login-logo">🏭</span>
            <Title level={3} style={{ margin: '8px 0 0', color: 'var(--text-primary)' }}>
              智造全链路管控系统
            </Title>
            <Text type="secondary">React 管理端 · 全链路追溯 · 多端协同</Text>
          </div>

          {sessionExpired && (
            <Alert type="warning" message="登录已过期，请重新登录" showIcon />
          )}

          <Form layout="vertical" initialValues={{ username: 'admin', password: 'admin123' }} onFinish={handleLogin}>
            <Form.Item name="username" label="用户名" rules={[{ required: true }]}>
              <Input size="large" autoComplete="username" />
            </Form.Item>
            <Form.Item name="password" label="密码" rules={[{ required: true }]}>
              <Input.Password size="large" autoComplete="current-password" />
            </Form.Item>
            <Button type="primary" htmlType="submit" block size="large" loading={loading}>
              登 录
            </Button>
          </Form>

          <Button block size="large" loading={demoLoading} onClick={handleDemoMode}>
            演示模式（无需后端）
          </Button>

          <Text type="secondary" style={{ fontSize: 12, textAlign: 'center', display: 'block' }}>
            默认账号：admin / admin123
          </Text>
        </Space>
      </Card>
    </div>
  )
}
