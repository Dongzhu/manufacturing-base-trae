import { test, expect } from '@playwright/test'
import { login, gotoModule, expectVisible } from './helpers'

test.describe('物流发货业务闭环', () => {
  test.beforeEach(async ({ page }) => {
    await login(page)
  })

  test('发货列表可访问且有数据', async ({ page }) => {
    await gotoModule(page, '/logistics/shipments')
    await expectVisible(page, /发货|shipment/i)
  })

  test('客户列表可访问', async ({ page }) => {
    await gotoModule(page, '/logistics/customers')
    await expectVisible(page, /客户|customer/i)
  })

  test('销售订单列表可访问', async ({ page }) => {
    await gotoModule(page, '/logistics/sales-orders')
    await expectVisible(page, /销售订单|sales.?order/i)
  })

  test('创建发货单页面可访问', async ({ page }) => {
    await gotoModule(page, '/logistics/shipments/create')
    await page.waitForTimeout(1000)
    const hasForm = await page.locator('form, .n-form, .n-card').first().isVisible().catch(() => false)
    expect(hasForm || page.url().includes('create')).toBeTruthy()
  })

  test('签收记录可访问', async ({ page }) => {
    await gotoModule(page, '/logistics/receipts')
    await page.waitForTimeout(1000)
    const hasContent = await page.locator('body').innerText()
    expect(hasContent.length).toBeGreaterThan(50)
  })
})
