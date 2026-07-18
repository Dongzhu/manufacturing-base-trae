import { test, expect, type Page, type ConsoleMessage } from '@playwright/test'

const ALL_ROUTES: Array<{ name: string; path: string }> = [
  { name: '驾驶舱', path: '/' },
  { name: '全链路工序', path: '/process-flow' },

  // 采购
  { name: '供应商列表', path: '/purchase/suppliers' },
  { name: '物料主数据', path: '/purchase/materials' },
  { name: '采购订单', path: '/purchase/orders' },
  { name: '采购订单-创建', path: '/purchase/orders/create' },
  { name: '采购订单-示例详情', path: '/purchase/orders/po-demo-001' },

  // 生产
  { name: '生产工单', path: '/production/orders' },
  { name: '生产工单-创建', path: '/production/orders/create' },
  { name: '产品主数据', path: '/production/products' },
  { name: '物料清单BOM', path: '/production/boms' },
  { name: '产品-示例详情', path: '/production/products/prod-demo-001' },

  // 质量
  { name: '检验记录', path: '/quality/inspections' },
  { name: '检验模板', path: '/quality/templates' },
  { name: '检验-示例详情', path: '/quality/inspections/qc-demo-001' },

  // 模板
  { name: '报告模板', path: '/templates/reports' },

  // 仓库
  { name: '库存', path: '/warehouse/inventory' },
  { name: '出库', path: '/warehouse/outbound' },
  { name: '出库-示例详情', path: '/warehouse/outbound/out-demo-001' },

  // 物流
  { name: '发货单', path: '/logistics/shipments' },
  { name: '发货-创建', path: '/logistics/shipments/create' },
  { name: '客户档案', path: '/logistics/customers' },
  { name: '销售订单', path: '/logistics/sales-orders' },
  { name: '销售订单-创建', path: '/logistics/sales-orders/create' },
  { name: '销售订单-示例详情', path: '/logistics/sales-orders/so-demo-001' },
  { name: '客户-示例详情', path: '/logistics/customers/cust-demo-001' },

  // 现场/场签
  { name: '签收入库', path: '/logistics/receipts' },
  { name: '签收入库-创建', path: '/logistics/receipts/create' },
  { name: '签收-示例详情', path: '/logistics/receipts/dr-demo-001' },
  { name: '安装调试', path: '/field/installations' },
  { name: '安装-创建', path: '/field/installations/create' },
  { name: '安装-示例详情', path: '/field/installations/ins-demo-001' },
  { name: '项目验收', path: '/field/acceptances' },
  { name: '验收-创建', path: '/field/acceptances/create' },
  { name: '验收-示例详情', path: '/field/acceptances/acc-demo-001' },

  // 资产
  { name: '资产管理', path: '/assets' },
  { name: '资产-创建', path: '/assets/create' },
  { name: '资产-示例详情', path: '/assets/asset-demo-001' },

  // 项目
  { name: '项目管理', path: '/projects' },
  { name: '项目-创建', path: '/projects/create' },
  { name: '项目-示例详情', path: '/projects/proj-not-found' }, // 模拟 404/不存在的 ID，验证页面无白屏/不报错
  { name: '项目-真实ID', path: '/projects/a0000001-0000-0000-0000-000000000001' },
  { name: '批次-示例详情', path: '/batches/bat-demo-001' },

  // 财务
  { name: '发票', path: '/finance/invoices' },
  { name: '发票-示例详情', path: '/finance/invoices/inv-demo-001' },
  { name: '收款记录', path: '/finance/payments' },

  // 合同
  { name: '合同中心', path: '/contracts' },
  { name: '合同-创建', path: '/contracts/create' },
  { name: '合同-示例详情', path: '/contracts/ct-demo-001' },

  // 设置
  { name: '设置', path: '/settings' },
  { name: '用户管理', path: '/settings/users' },
  { name: '系统参数', path: '/settings/params' },
  { name: '签名管理', path: '/settings/signatures' },

  // 追溯
  { name: '全链路追溯', path: '/traceability' },
]

async function login(page: Page) {
  await page.addInitScript(() => {
    sessionStorage.setItem('e2e_demo_lock', '1')
    localStorage.setItem('demo_mode', 'true')
  })
  await page.goto('/login')
  await page.getByPlaceholder('请输入用户名').fill('admin')
  await page.getByPlaceholder('请输入密码').fill('admin123')
  await page.getByRole('button', { name: /登\s*录/ }).click()
  await expect(page).toHaveURL(/\/(dashboard)?$/, { timeout: 30_000 })
}

test.describe('全量路由健康扫描', () => {
  test.beforeEach(async ({ page }) => {
    await login(page)
  })

  for (const route of ALL_ROUTES) {
    test(`路由加载无白屏/无控制台错误: ${route.name} (${route.path})`, async ({ page }) => {
      const errors: string[] = []
      const warnings: string[] = []
      const failures: string[] = []

      const onConsole = (msg: ConsoleMessage) => {
        const text = msg.text()
        if (msg.type() === 'error') errors.push(text)
        if (msg.type() === 'warning') warnings.push(text)
      }
      const onPageError = (err: Error) => {
        failures.push(`PageError: ${err.message}\n${err.stack ?? ''}`)
      }
      const onRequestFailed = (req: import('@playwright/test').Request) => {
        // 忽略 demo 模式没有的后端 4xx/5xx 噪音
        const url = req.url()
        if (url.includes('/api/') && req.failure()?.errorText) {
          // 仅记录网络层失败（不是业务返回）
          if (req.failure()?.errorText?.includes('net::')) {
            failures.push(`RequestFailed: ${url} -> ${req.failure()?.errorText}`)
          }
        }
      }
      const onResponse = (res: import('@playwright/test').Response) => {
        if (res.status() === 404) failures.push(`HTTP404: ${res.url()}`)
      }

      page.on('console', onConsole)
      page.on('pageerror', onPageError)
      page.on('requestfailed', onRequestFailed)
      page.on('response', onResponse)

      await page.goto(route.path, { waitUntil: 'domcontentloaded' })
      // 等到 layout 出现
      await page.waitForTimeout(800)
      const bodyText = await page.locator('body').innerText()
      expect(bodyText.length, `${route.name} 渲染内容为空`).toBeGreaterThan(20)

      page.off('console', onConsole)
      page.off('pageerror', onPageError)
      page.off('requestfailed', onRequestFailed)
      page.off('response', onResponse)

      // 控制台错误只允许 demo 模式下少量（已知 401/网络）
      const realErrors = errors.filter(
        (e) => !/401|403|404|favicon|net::ERR|Demo|演示|locked|E2E|^\[vite\]/i.test(e),
      )
      if (realErrors.length) {
        console.log(`[CONSOLE] ${route.name}:`, realErrors.slice(0, 5))
      }
      if (failures.length) {
        console.log(`[FAIL] ${route.name}:`, failures.slice(0, 5))
      }
      expect(failures, `路由 ${route.path} 触发 404 / 网络失败`).toEqual([])
      expect(realErrors, `路由 ${route.path} 触发未预期控制台错误`).toEqual([])
    })
  }
})
