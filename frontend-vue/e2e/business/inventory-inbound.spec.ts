import { test, expect } from '@playwright/test'
import { login, gotoModule, expectVisible } from './helpers'

test.describe('仓储入库业务闭环', () => {
  test.beforeEach(async ({ page }) => {
    await login(page)
  })

  test('库存列表可访问', async ({ page }) => {
    await gotoModule(page, '/warehouse/inventory')
    await expectVisible(page, /库存|inventory/i)
  })

  test('出库列表可访问', async ({ page }) => {
    await gotoModule(page, '/warehouse/outbound')
    await expectVisible(page, /出库|outbound/i)
  })

  test('库存页面有数据行或空状态提示', async ({ page }) => {
    await gotoModule(page, '/warehouse/inventory')
    await page.waitForTimeout(1000)
    const hasRows = await page.getByRole('row').nth(1).isVisible().catch(() => false)
    const hasEmpty = await page.getByText(/暂无|空|no data/i).first().isVisible().catch(() => false)
    expect(hasRows || hasEmpty).toBeTruthy()
  })
})
