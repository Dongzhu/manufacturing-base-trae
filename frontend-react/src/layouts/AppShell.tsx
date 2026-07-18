import { useEffect, useMemo, useState, type ReactNode } from 'react'
import { Outlet, useLocation, useNavigate } from 'react-router-dom'
import {
  Avatar, Button, Drawer, Layout, Menu, Spin, theme, Typography,
} from 'antd'
import { LogoutOutlined, MenuFoldOutlined, MenuUnfoldOutlined } from '@ant-design/icons'
import type { MenuProps } from 'antd'
import { buildNavSections, type NavMenuItem, type NavSection } from '@shared/config/processFlow'
import { useAuthStore } from '@/stores/auth'
import { WorkContextBar } from '@/components/WorkContextBar'
import {
  getDefaultOpenGroups,
  getGroupKey,
  getPathByKey,
  getParentKey,
} from '@/config/navManifest'
import { BreakpointsProvider, useBreakpoints } from '@/hooks'

const { Header, Sider, Content } = Layout
const { Text } = Typography

function navToMenuItems(sections: NavSection[]): MenuProps['items'] {
  const items: MenuProps['items'] = []
  for (const section of sections) {
    if (section.type === 'divider') {
      items.push({ type: 'divider' })
      continue
    }
    if (section.type === 'item') {
      const path = getPathByKey(section.key)
      if (!path) continue
      items.push({
        key: section.key,
        icon: section.icon ? <span aria-hidden>{section.icon}</span> : undefined,
        label: section.label,
      })
      continue
    }
    items.push({
      key: section.key,
      label: section.label,
      type: 'group',
      children: section.children?.map((c) => navItemToMenu(c)).filter(Boolean) as MenuProps['items'],
    })
  }
  return items
}

function navItemToMenu(item: NavMenuItem): NonNullable<MenuProps['items']>[number] | null {
  if (item.children?.length) {
    return {
      key: item.key,
      icon: item.icon ? <span aria-hidden>{item.icon}</span> : undefined,
      label: item.label,
      children: item.children.map((c) => navItemToMenu(c)).filter(Boolean) as MenuProps['items'],
    }
  }
  if (!getPathByKey(item.key) && item.key !== 'contracts') return null
  return {
    key: item.key,
    icon: item.icon ? <span aria-hidden>{item.icon}</span> : undefined,
    label: item.label,
  }
}

/**
 * 预建索引：path → key 反向查找
 * 解决"每次 nav 走 28 项 Object.entries.find"性能问题（js-set-map-lookups）
 */
const pathIndexCache = (() => {
  const map = new Map<string, string>()
  for (const sec of buildNavSections()) {
    if (sec.type === 'item' && sec.key !== 'dashboard') {
      map.set(`/${sec.key}`, sec.key)
    } else if (sec.type === 'group') {
      for (const c of sec.children ?? []) {
        if (!c.children) map.set(`/${c.key}`, c.key)
      }
    }
  }
  // 详情页 fallback：父级 key
  for (const [p, k] of [...map.entries()]) {
    if (p !== '/') map.set(`${p}/:id`, k)
  }
  return map
})()

function resolveActiveKey(pathname: string): string {
  if (pathname === '/' || pathname === '') return 'dashboard'
  // 1) 精确匹配
  const exact = pathIndexCache.get(pathname)
  if (exact) {
    // 详情页回退到父菜单
    return getParentKey(exact) ?? exact
  }
  // 2) 最长前缀匹配
  let bestKey: string | undefined
  let bestLen = -1
  for (const [p, k] of pathIndexCache) {
    if (p !== '/' && p !== '/:id' && (pathname === p || pathname.startsWith(p + '/'))) {
      if (p.length > bestLen) {
        bestLen = p.length
        bestKey = k
      }
    }
  }
  if (bestKey) return getParentKey(bestKey) ?? bestKey
  return 'dashboard'
}

function Brand({ collapsed }: { collapsed: boolean }) {
  return (
    <div className="brand">
      <span className="brand-icon" aria-hidden>🏭</span>
      {!collapsed && <span className="brand-text">智造系统</span>}
      <Text type="secondary" className="brand-sub" style={{ display: collapsed ? 'none' : 'block' }}>
        React 管理端
      </Text>
    </div>
  )
}

export default function AppShell() {
  return (
    <BreakpointsProvider>
      <AppShellInner />
    </BreakpointsProvider>
  )
}

function AppShellInner() {
  const navigate = useNavigate()
  const location = useLocation()
  const { token, user, ready, bootstrap, logout, isLoggedIn } = useAuthStore()
  const { isMobile } = useBreakpoints()
  const [collapsed, setCollapsed] = useState(false)
  const [drawerOpen, setDrawerOpen] = useState(false)
  const { token: themeToken } = theme.useToken()

  useEffect(() => {
    void bootstrap()
  }, [bootstrap])

  useEffect(() => {
    if (ready && !isLoggedIn) {
      navigate(`/login?redirect=${encodeURIComponent(location.pathname)}`, { replace: true })
    }
  }, [ready, isLoggedIn, navigate, location.pathname])

  // menuItems 是稳定引用，依赖 buildNavSections 内部只构造一次
  const menuItems = useMemo(() => navToMenuItems(buildNavSections()), [])
  const defaultOpenKeys = useMemo(() => getDefaultOpenGroups(), [])

  const activeKey = useMemo(() => resolveActiveKey(location.pathname), [location.pathname])

  const onMenuClick: MenuProps['onClick'] = ({ key }) => {
    const path = getPathByKey(key)
    if (path) {
      navigate(path)
      setDrawerOpen(false)
    }
  }

  if (!ready || !isLoggedIn) {
    return (
      <div className="app-loading">
        <Spin size="large" tip="加载中..." />
      </div>
    )
  }

  const sidebar = (
    <>
      <Brand collapsed={collapsed} />
      <Menu
        theme="dark"
        mode="inline"
        selectedKeys={[activeKey]}
        defaultOpenKeys={defaultOpenKeys}
        items={menuItems}
        onClick={onMenuClick}
        style={{ borderRight: 0, background: 'transparent' }}
      />
    </>
  )

  return (
    <Layout className="app-shell">
      {!isMobile && (
        <Sider
          collapsible
          collapsed={collapsed}
          onCollapse={setCollapsed}
          width={240}
          collapsedWidth={68}
          className="app-sider glass-card"
          theme="dark"
        >
          {sidebar}
        </Sider>
      )}
      <Layout>
        <Header className="app-header glass-card">
          <div className="header-left">
            {isMobile ? (
              <Button type="text" icon={<MenuUnfoldOutlined />} onClick={() => setDrawerOpen(true)} />
            ) : (
              <Button
                type="text"
                icon={collapsed ? <MenuUnfoldOutlined /> : <MenuFoldOutlined />}
                onClick={() => setCollapsed((v) => !v)}
              />
            )}
          </div>
          <HeaderRight user={user} token={themeToken} onLogout={() => { logout(); navigate('/login') }} />
        </Header>
        <Content className="app-content">
          <WorkContextBar />
          <Outlet />
        </Content>
      </Layout>
      <Drawer open={drawerOpen} onClose={() => setDrawerOpen(false)} placement="left" width={280} styles={{ body: { padding: 0, background: '#0f172a' } }}>
        {sidebar}
      </Drawer>
    </Layout>
  )
}

const HeaderRight = ({
  user,
  token,
  onLogout,
}: {
  user: ReturnType<typeof useAuthStore.getState>['user']
  token: ReturnType<typeof theme.useToken>['token']
  onLogout: () => void
}) => (
  <div className="header-right">
    <Avatar style={{ backgroundColor: token.colorPrimary }}>
      {(user?.display_name ?? '管')[0]}
    </Avatar>
    <Text>{user?.display_name ?? '管理员'}</Text>
    <Button type="text" icon={<LogoutOutlined />} onClick={onLogout}>
      退出
    </Button>
  </div>
)
