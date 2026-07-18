import { defineConfig, devices } from '@playwright/test'

const realBackend = process.env.E2E_REAL_BACKEND === '1'
const backendStartCommand =
  process.platform === 'win32'
    ? 'powershell -NoProfile -ExecutionPolicy Bypass -File ../scripts/ci-backend.ps1'
    : 'bash ../scripts/ci-backend.sh'

export default defineConfig({
  testDir: './e2e',
  fullyParallel: !realBackend,
  forbidOnly: !!process.env.CI,
  retries: process.env.CI ? 2 : 0,
  // Demo 与真实后端均共用单个 Vite 实例，高并发易导致登录/导航超时
  workers: 1,
  reporter: process.env.CI ? [['github'], ['list']] : 'list',
  use: {
    baseURL: process.env.PLAYWRIGHT_BASE_URL || 'http://localhost:15057',
    trace: 'on-first-retry',
    locale: 'zh-CN',
  },
  projects: [
    {
      name: 'chromium',
      use: { ...devices['Desktop Chrome'] },
      testIgnore: realBackend ? undefined : ['**/demo-closed-loop.spec.ts'],
    },
  ],
  webServer: realBackend
    ? [
        {
          command: backendStartCommand,
          url: 'http://localhost:8088/health',
          reuseExistingServer: !process.env.CI,
          timeout: 180_000,
          cwd: '.',
        },
        {
          command: 'npm run dev',
          url: process.env.PLAYWRIGHT_BASE_URL || 'http://localhost:15057',
          reuseExistingServer: !process.env.CI,
          timeout: 120_000,
          env: {
            VITE_DEV_API_PROXY: 'http://localhost:8088',
          },
        },
      ]
    : {
        command: 'npm run dev',
        url: process.env.PLAYWRIGHT_BASE_URL || 'http://localhost:15057',
        reuseExistingServer: !process.env.CI,
        timeout: 120_000,
      },
})
