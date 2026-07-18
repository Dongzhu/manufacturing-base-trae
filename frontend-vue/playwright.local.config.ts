import baseConfig from './playwright.config'

/** 复用已运行的 Vite 开发服务器（不启动 webServer） */
export default {
  ...baseConfig,
  webServer: undefined,
  use: {
    ...baseConfig.use,
    baseURL: process.env.PLAYWRIGHT_BASE_URL || 'http://localhost:15057',
  },
}
