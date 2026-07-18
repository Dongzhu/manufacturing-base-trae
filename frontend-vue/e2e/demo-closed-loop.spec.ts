import { test, expect } from '@playwright/test'

const realBackend = process.env.E2E_REAL_BACKEND === '1'

test.describe('真实后端全链路', () => {
  test.skip(!realBackend, '需设置 E2E_REAL_BACKEND=1 并启动 MySQL + migrate + Go API')

  test.beforeEach(async ({ page }) => {
    await page.goto('/login')
    await page.getByPlaceholder('请输入用户名').fill('admin')
    await page.getByPlaceholder('请输入密码').fill('admin123')
    await page.getByRole('button', { name: /登\s*录/ }).click()
    await expect(page).toHaveURL(/\/(dashboard)?$/, { timeout: 30_000 })
  })

  test('登录后驾驶舱展示 KPI', async ({ page }) => {
    await expect(page.getByText('智能驾驶舱').first()).toBeVisible({ timeout: 15_000 })
    await expect(page.locator('.kpi-card, .n-card').first()).toBeVisible()
  })

  test('签收入库与验收有种子数据', async ({ page }) => {
    await page.goto('/logistics/receipts')
    await expect(page.getByText('DR202601').first()).toBeVisible({ timeout: 10_000 })

    await page.goto('/field/acceptances')
    await expect(page.getByText('ACC202601').first()).toBeVisible({ timeout: 10_000 })
  })

  test('采购单状态流转', async ({ page }) => {
    await page.goto('/purchase/orders')
    const draftRow = page.getByRole('row', { name: /PO202601200003/ })
    await draftRow.getByRole('button', { name: '详情' }).click()
    await expect(page).toHaveURL(/purchase\/orders\//)
    await expect(page.getByRole('button', { name: /提交审批/ }).first()).toBeVisible({ timeout: 10_000 })
    await page.getByRole('button', { name: /提交审批/ }).first().click()
    await expect(page.getByText(/已提交|submitted/i).first()).toBeVisible({ timeout: 10_000 })
  })

  test('BOM 历史版本可编辑删除', async ({ page }) => {
    await page.goto('/production/boms')
    await expect(page.getByText('V0.9').first()).toBeVisible({ timeout: 10_000 })
    const historyRow = page.getByRole('row', { name: /V0\.9/ })
    await expect(historyRow.getByRole('button', { name: '编辑' })).toBeVisible()
    await expect(historyRow.getByRole('button', { name: '删除' })).toBeVisible()
  })

  test('报告模板支持删除操作', async ({ page }) => {
    await page.goto('/templates/reports')
    await expect(page.getByText('RPT-QC-DEMO').first()).toBeVisible({ timeout: 10_000 })
    await expect(page.getByRole('button', { name: '删除' }).first()).toBeVisible()
  })

  test('客户与销售订单主数据', async ({ page }) => {
    await page.goto('/logistics/customers')
    await expect(page.getByText('CUST001').first()).toBeVisible({ timeout: 10_000 })

    await page.goto('/logistics/sales-orders')
    await expect(page.getByText('SO202601010001').first()).toBeVisible({ timeout: 10_000 })
  })

  test('系统参数页可访问', async ({ page }) => {
    await page.goto('/settings/params')
    await expect(page.getByText('编号规则').first()).toBeVisible({ timeout: 10_000 })
  })

  test('电力项目 PWR-101 全链路单据可见', async ({ page }) => {
    await page.addInitScript(() => {
      localStorage.setItem('mfg-work-context', JSON.stringify({
        mode: 'project',
        project_id: 'a1000001-0000-0000-0000-000000000101',
        label: 'PWR-2026-101',
      }))
    })
    await page.goto('/purchase/orders')
    await expect(page.getByText('PO-PWR-101').first()).toBeVisible({ timeout: 10_000 })
    await page.goto('/production/orders')
    await expect(page.getByText('PRD-PWR-101').first()).toBeVisible({ timeout: 10_000 })
    await page.goto('/logistics/shipments')
    await expect(page.getByText('SH-PWR-101').first()).toBeVisible({ timeout: 10_000 })
  })
})
