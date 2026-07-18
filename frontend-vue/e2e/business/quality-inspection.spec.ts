import { test, expect } from '@playwright/test'
import { login, gotoModule, expectVisible } from './helpers'

test.describe('质检业务闭环', () => {
  test.beforeEach(async ({ page }) => {
    await login(page)
  })

  test('质检检验列表可访问', async ({ page }) => {
    await gotoModule(page, '/quality/inspections')
    await expectVisible(page, /质检|检验|inspection/i)
  })

  test('质检模板列表可访问', async ({ page }) => {
    await gotoModule(page, '/quality/templates')
    await expectVisible(page, /模板|template/i)
  })

  test('检验列表有表格或卡片', async ({ page }) => {
    await gotoModule(page, '/quality/inspections')
    await page.waitForTimeout(1000)
    const hasTable = await page.getByRole('table').or(page.locator('.n-data-table')).first().isVisible().catch(() => false)
    const hasCard = await page.locator('.n-card').first().isVisible().catch(() => false)
    expect(hasTable || hasCard).toBeTruthy()
  })
})
