import { test, expect } from '@playwright/test'
import { login, gotoModule } from './helpers'

test.describe('现场交付业务闭环', () => {
  test.beforeEach(async ({ page }) => {
    await login(page)
  })

  test('签收记录列表可访问', async ({ page }) => {
    await gotoModule(page, '/logistics/receipts')
    await page.waitForTimeout(1000)
    const hasContent = await page.locator('body').innerText()
    expect(hasContent.length).toBeGreaterThan(50)
  })

  test('安装记录列表可访问', async ({ page }) => {
    await gotoModule(page, '/field/installations')
    await page.waitForTimeout(1000)
    const hasContent = await page.locator('body').innerText()
    expect(hasContent.length).toBeGreaterThan(50)
  })

  test('验收记录列表可访问', async ({ page }) => {
    await gotoModule(page, '/field/acceptances')
    await page.waitForTimeout(1000)
    const hasContent = await page.locator('body').innerText()
    expect(hasContent.length).toBeGreaterThan(50)
  })

  test('资产管理列表可访问', async ({ page }) => {
    await gotoModule(page, '/assets')
    await page.waitForTimeout(1000)
    const hasContent = await page.locator('body').innerText()
    expect(hasContent.length).toBeGreaterThan(50)
  })

  test('现场交付仪表盘可访问', async ({ page }) => {
    await gotoModule(page, '/field')
    await page.waitForTimeout(1000)
    const hasContent = await page.locator('body').innerText()
    expect(hasContent.length).toBeGreaterThan(50)
  })
})
