import { test, expect } from '@playwright/test'
import { login, gotoModule, expectVisible } from './helpers'

test.describe('财务对账业务闭环', () => {
  test.beforeEach(async ({ page }) => {
    await login(page)
  })

  test('发票列表可访问', async ({ page }) => {
    await gotoModule(page, '/finance/invoices')
    await expectVisible(page, /发票|invoice/i)
  })

  test('付款列表可访问', async ({ page }) => {
    await gotoModule(page, '/finance/payments')
    await expectVisible(page, /付款|payment/i)
  })

  test('财务驾驶舱可访问', async ({ page }) => {
    await gotoModule(page, '/finance/dashboard')
    await page.waitForTimeout(1000)
    const hasContent = await page.locator('body').innerText()
    expect(hasContent.length).toBeGreaterThan(50)
  })

  test('收付款管理可访问', async ({ page }) => {
    await gotoModule(page, '/finance/cash-receipts')
    await page.waitForTimeout(1000)
    const hasContent = await page.locator('body').innerText()
    expect(hasContent.length).toBeGreaterThan(50)
  })

  test('应收款列表可访问', async ({ page }) => {
    await gotoModule(page, '/finance/receivable')
    await page.waitForTimeout(1000)
    const hasContent = await page.locator('body').innerText()
    expect(hasContent.length).toBeGreaterThan(50)
  })

  test('应付款列表可访问', async ({ page }) => {
    await gotoModule(page, '/finance/payable')
    await page.waitForTimeout(1000)
    const hasContent = await page.locator('body').innerText()
    expect(hasContent.length).toBeGreaterThan(50)
  })
})
