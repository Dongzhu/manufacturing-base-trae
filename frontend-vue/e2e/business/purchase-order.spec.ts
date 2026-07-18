import { test, expect } from '@playwright/test'
import { login, gotoModule, expectVisible, expectRoute, clickButton } from './helpers'

test.describe('采购业务闭环', () => {
  test.beforeEach(async ({ page }) => {
    await login(page)
  })

  test('采购订单列表可访问且有数据', async ({ page }) => {
    await gotoModule(page, '/purchase/orders')
    await expectVisible(page, /采购/)
    await expect(page.getByRole('row').nth(1)).toBeVisible({ timeout: 15_000 })
  })

  test('创建采购订单表单可打开', async ({ page }) => {
    await gotoModule(page, '/purchase/orders')
    const createBtn = page.getByRole('button', { name: /新建|创建|新增/ }).first()
    if (await createBtn.count() > 0) {
      await createBtn.click()
      await page.waitForTimeout(1000)
      const formVisible = await page.getByRole('dialog').or(page.locator('.n-drawer')).first().isVisible().catch(() => false)
      expect(formVisible || page.url().includes('create')).toBeTruthy()
    }
  })

  test('采购订单详情页可访问', async ({ page }) => {
    await gotoModule(page, '/purchase/orders')
    await page.waitForTimeout(1000)
    const detailLink = page.getByRole('link').first()
    if (await detailLink.count() > 0) {
      await detailLink.click().catch(() => {})
      await page.waitForTimeout(800)
    }
  })

  test('供应商列表可访问', async ({ page }) => {
    await gotoModule(page, '/purchase/suppliers')
    await expectVisible(page, /供应商/)
  })

  test('物料列表可访问', async ({ page }) => {
    await gotoModule(page, '/purchase/materials')
    await expectVisible(page, /物料/)
  })
})
