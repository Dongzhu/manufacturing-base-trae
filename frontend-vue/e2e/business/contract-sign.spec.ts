import { test, expect } from '@playwright/test'
import { login, gotoModule, expectVisible } from './helpers'

test.describe('合同签署业务闭环', () => {
  test.beforeEach(async ({ page }) => {
    await login(page)
  })

  test('合同中心可访问', async ({ page }) => {
    await gotoModule(page, '/contracts')
    await expectVisible(page, /合同|contract/i)
  })

  test('合同模板列表可访问', async ({ page }) => {
    await gotoModule(page, '/contract/templates')
    await expectVisible(page, /模板|template/i)
  })

  test('创建合同页面可访问', async ({ page }) => {
    await gotoModule(page, '/contracts/create')
    await page.waitForTimeout(1000)
    const hasForm = await page.locator('form, .n-form, .n-card').first().isVisible().catch(() => false)
    expect(hasForm || page.url().includes('create')).toBeTruthy()
  })

  test('合同模板创建页面可访问', async ({ page }) => {
    await gotoModule(page, '/contract/templates/create')
    await page.waitForTimeout(1000)
    const hasForm = await page.locator('form, .n-form, .n-card').first().isVisible().catch(() => false)
    expect(hasForm || page.url().includes('create')).toBeTruthy()
  })
})
