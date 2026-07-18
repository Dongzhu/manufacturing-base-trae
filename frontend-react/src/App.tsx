import { Suspense } from 'react'
import { RouterProvider } from 'react-router-dom'
import { App as AntApp, ConfigProvider, Spin, theme } from 'antd'
import zhCN from 'antd/locale/zh_CN'
import { router } from './router'
import { SwrProvider } from './swr'
import '../../packages/design-tokens/index.css'
import './styles/app.css'

export default function App() {
  return (
    <ConfigProvider
      locale={zhCN}
      theme={{
        algorithm: theme.darkAlgorithm,
        token: {
          colorPrimary: '#165dff',
          borderRadius: 8,
          fontFamily: '"Inter", "PingFang SC", "Microsoft YaHei", sans-serif',
        },
      }}
    >
      <AntApp>
        <SwrProvider>
          <Suspense fallback={<div className="app-loading"><Spin size="large" tip="加载页面..." /></div>}>
            <RouterProvider router={router} />
          </Suspense>
        </SwrProvider>
      </AntApp>
    </ConfigProvider>
  )
}
