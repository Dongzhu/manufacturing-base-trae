import { test, expect } from '@playwright/test'

const KEY_ROUTES = [
  { name: '驾驶舱', path: '/' },
  { name: '采购订单', path: '/purchase/orders' },
  { name: '产品主数据', path: '/production/products' },
  { name: '项目管理', path: '/projects' },
  { name: '签收入库', path: '/logistics/receipts' },
  { name: '项目验收', path: '/field/acceptances' },
  { name: '收款记录', path: '/finance/payments' },
]

test.describe('Demo 模式 UI（无后端）', () => {
  test.beforeEach(async ({ page }) => {
    await page.addInitScript(() => {
      sessionStorage.setItem('e2e_demo_lock', '1')
      localStorage.setItem('demo_mode', 'true')
      // 仅每个测试的首次加载时重置参数，避免同用例内跳转清掉已保存的前缀
      if (!sessionStorage.getItem('demo_settings_reset')) {
        localStorage.removeItem('demo_system_settings')
        sessionStorage.setItem('demo_settings_reset', '1')
      }
    })
    await page.goto('/login')
    await page.getByPlaceholder('请输入用户名').fill('admin')
    await page.getByPlaceholder('请输入密码').fill('admin123')
    await page.getByRole('button', { name: /登\s*录/ }).click()
    await expect(page).toHaveURL(/\/(dashboard)?$/, { timeout: 15_000 })
  })

  test('驾驶舱 KPI 可见', async ({ page }) => {
    await expect(page.getByText('智能驾驶舱').first()).toBeVisible({ timeout: 10_000 })
  })

  test('关键页面有演示种子', async ({ page }) => {
    await page.goto('/logistics/receipts')
    await expect(page.getByText('DR202601').first()).toBeVisible({ timeout: 10_000 })

    await page.goto('/field/acceptances')
    await expect(page.getByText('ACC202601').first()).toBeVisible({ timeout: 10_000 })

    await page.goto('/purchase/orders')
    await expect(page.getByText('PO202601200003').first()).toBeVisible({ timeout: 10_000 })
  })

  test('九步相关页面不空白', async ({ page }) => {
    for (const route of KEY_ROUTES) {
      await page.goto(route.path)
      await expect(page.locator('.page, .glass-card, .n-card').first()).toBeVisible({ timeout: 15_000 })
      const bodyText = await page.locator('body').innerText()
      expect(bodyText.length, `${route.name} 页面内容过少`).toBeGreaterThan(50)
    }
  })

  test('报告模板支持删除操作', async ({ page }) => {
    await page.goto('/templates/reports')
    await expect(page.getByText('RPT-QC-DEMO').first()).toBeVisible({ timeout: 10_000 })
    await expect(page.getByRole('button', { name: '删除' }).first()).toBeVisible()
  })

  test('BOM 历史版本可编辑删除', async ({ page }) => {
    await page.goto('/production/boms')
    await expect(page.getByText('V0.9').first()).toBeVisible({ timeout: 10_000 })
    const historyRow = page.getByRole('row', { name: /V0\.9/ })
    await expect(historyRow.getByRole('button', { name: '编辑' })).toBeVisible()
    await expect(historyRow.getByRole('button', { name: '删除' })).toBeVisible()
  })

  test('设置用户列表可访问', async ({ page }) => {
    await page.goto('/settings')
    await page.getByRole('button', { name: '查看用户列表' }).click()
    await expect(page).toHaveURL(/settings\/users/)
    await expect(page.getByText('admin').first()).toBeVisible({ timeout: 10_000 })
  })

  test('客户与销售订单主数据', async ({ page }) => {
    await page.goto('/logistics/customers')
    await expect(page.getByText('CUST001').first()).toBeVisible({ timeout: 10_000 })

    await page.goto('/logistics/sales-orders')
    await expect(page.getByText('SO202601010001').first()).toBeVisible({ timeout: 10_000 })
  })

  test('草稿销售订单可确认', async ({ page }) => {
    await page.goto('/logistics/sales-orders')
    await page.getByRole('row', { name: /SO202601200001/ }).getByRole('button', { name: '详情' }).click()
    await page.getByRole('button', { name: /确认订单/ }).first().click()
    await expect(page.getByText(/已确认|confirmed/i).first()).toBeVisible({ timeout: 10_000 })
  })

  test('草稿采购单可提交审批', async ({ page }) => {
    await page.goto('/purchase/orders')
    await page.getByRole('row', { name: /PO202601200003/ }).getByRole('button', { name: '详情' }).click()
    await page.getByRole('button', { name: /提交审批/ }).first().click()
    await expect(page.getByText(/已提交|submitted/i).first()).toBeVisible({ timeout: 10_000 })
  })

  test('草稿销售订单可编辑行项目', async ({ page }) => {
    await page.goto('/logistics/sales-orders')
    await page.getByRole('row', { name: /SO202601200001/ }).getByRole('button', { name: '详情' }).click()
    await page.locator('.page-actions').getByRole('button', { name: '编辑' }).click()
    await expect(page.getByText('合计').first()).toBeVisible({ timeout: 10_000 })
    await page.getByRole('button', { name: '保存' }).click()
    await expect(page.getByText(/已保存|保存成功/i).first()).toBeVisible({ timeout: 10_000 })
  })

  test('系统参数页可访问', async ({ page }) => {
    await page.goto('/settings')
    await page.getByRole('button', { name: '配置系统参数' }).click()
    await expect(page).toHaveURL(/settings\/params/)
    await expect(page.getByText('编号规则').first()).toBeVisible({ timeout: 10_000 })
    await expect(page.getByText('发货单号前缀').first()).toBeVisible()
  })

  test('供应商列表可进入详情', async ({ page }) => {
    await page.goto('/purchase/suppliers')
    await expect(page.getByText('SUP001').first()).toBeVisible({ timeout: 10_000 })
    await page.getByRole('row', { name: /SUP001/ }).getByRole('button', { name: '详情' }).click()
    await expect(page).toHaveURL(/purchase\/suppliers\//)
    await expect(page.getByText('供应商 · SUP001').first()).toBeVisible({ timeout: 10_000 })
  })

  test('产品主数据 CRUD 联动', async ({ page }) => {
    await page.goto('/production/products')
    await expect(page.getByText('产品主数据').first()).toBeVisible({ timeout: 10_000 })
    await page.getByRole('button', { name: '新建产品' }).click()
    await page.locator('.n-form-item').filter({ hasText: '编码' }).locator('input').fill('PRD-E2E-001')
    await page.locator('.n-form-item').filter({ hasText: '名称' }).locator('input').fill('E2E测试产品')
    await page.getByRole('button', { name: '保存' }).click()
    await expect(page.getByText('PRD-E2E-001').first()).toBeVisible({ timeout: 10_000 })
    await page.getByRole('row', { name: /PRD-E2E-001/ }).getByRole('button', { name: '详情' }).click()
    await expect(page.getByText('E2E测试产品').first()).toBeVisible({ timeout: 10_000 })
    await page.getByRole('button', { name: 'BOM 管理' }).click()
    await expect(page).toHaveURL(/production\/boms/)
  })

  test('收款记录页可登记收款', async ({ page }) => {
    await page.goto('/finance/payments')
    await expect(page.getByRole('button', { name: '登记收款' })).toBeVisible({ timeout: 10_000 })
  })

  test('电力项目 scope 过滤采购单', async ({ page }) => {
    await page.addInitScript(() => {
      localStorage.setItem('mfg-work-context', JSON.stringify({
        mode: 'project',
        project_id: 'a1000001-0000-0000-0000-000000000101',
        label: 'PWR-2026-101',
        flow_line_id: 'standard',
        current_stage: 'procurement',
      }))
    })
    await page.goto('/purchase/orders')
    await expect(page.getByText('PO-PWR-101').first()).toBeVisible({ timeout: 10_000 })
    await expect(page.getByText('PO-PWR-102')).toHaveCount(0)
  })

  test('用户管理可新建与编辑', async ({ page }) => {
    await page.goto('/settings/users')
    await expect(page.getByRole('button', { name: '新建用户' })).toBeVisible({ timeout: 10_000 })
    await page.getByRole('button', { name: '新建用户' }).click()
    await page.locator('.n-form-item').filter({ hasText: '用户名' }).locator('input').fill('e2e-user')
    await page.locator('.n-form-item').filter({ hasText: /^密码$/ }).locator('input').fill('pass1234')
    await page.locator('.n-form-item').filter({ hasText: '显示名' }).locator('input').fill('E2E测试用户')
    await page.getByRole('button', { name: '保存' }).click()
    await expect(page.getByText('e2e-user').first()).toBeVisible({ timeout: 10_000 })
  })

  test('出库详情 WorkflowActions 确认出库', async ({ page }) => {
    await page.goto('/warehouse/outbound')
    const draftLink = page.getByRole('button', { name: '详情' }).first()
    if (await draftLink.isVisible()) {
      await draftLink.click()
      const confirmBtn = page.getByRole('button', { name: /确认出库/ }).first()
      if (await confirmBtn.isVisible()) {
        await confirmBtn.click()
        await page.getByRole('button', { name: '确认' }).click()
        await expect(page.getByText(/已确认|confirmed/i).first()).toBeVisible({ timeout: 10_000 })
      }
    }
  })

  test('编号前缀可保存并用于新建采购单', async ({ page }) => {
    test.setTimeout(60_000)
    await page.goto('/settings/params')
    const poItem = page.locator('.n-form-item').filter({ hasText: '采购单号前缀' })
    await poItem.locator('input').click()
    await poItem.locator('input').fill('XP')
    await poItem.locator('input').blur()
    await page.getByRole('button', { name: '保存' }).click()
    await expect(page.getByText(/已保存|保存成功/i).first()).toBeVisible({ timeout: 10_000 })

    await page.goto('/purchase/orders/create')
    await page.locator('.n-form-item').filter({ hasText: '供应商' }).locator('.n-base-selection').click()
    await page.getByText(/SUP001/).first().click()
    await page.getByRole('button', { name: '下一步' }).click()
    await page.locator('.n-dynamic-input').locator('.n-base-selection').first().click()
    await page.getByText(/MAT-001/).first().click()
    await page.getByRole('button', { name: '下一步' }).click()
    await page.getByRole('button', { name: '创建订单' }).click()
    await expect(page).toHaveURL(/purchase\/orders\//, { timeout: 15_000 })
    await expect(page.getByText(/^XP\d{8}\d{4}$/).first()).toBeVisible({ timeout: 10_000 })
  })
})
