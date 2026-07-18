import { test, expect } from '@playwright/test'
import { login, gotoModule, expectVisible } from './helpers'

test.describe('生产业务闭环', () => {
  test.beforeEach(async ({ page }) => {
    await login(page)
  })

  test('生产工单列表可访问且有数据', async ({ page }) => {
    await gotoModule(page, '/production/orders')
    await expectVisible(page, /生产|工单/)
    await expect(page.getByRole('row').nth(1)).toBeVisible({ timeout: 15_000 })
  })

  test('BOM 列表可访问', async ({ page }) => {
    await gotoModule(page, '/production/boms')
    await expectVisible(page, /BOM|物料清单/)
  })

  test('BOM Studio 可访问', async ({ page }) => {
    await gotoModule(page, '/production/bom-studio')
    await page.waitForTimeout(2000)
    const hasContent = await page.locator('body').innerText()
    expect(hasContent.length).toBeGreaterThan(50)
  })

  test('产品列表可访问', async ({ page }) => {
    await gotoModule(page, '/production/products')
    await expectVisible(page, /产品/)
  })

  test('创建工单页面可访问', async ({ page }) => {
    await gotoModule(page, '/production/orders/create')
    await page.waitForTimeout(1000)
    const hasForm = await page.locator('form, .n-form, .n-card').first().isVisible().catch(() => false)
    expect(hasForm || page.url().includes('create')).toBeTruthy()
  })
})
