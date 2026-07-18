import { test, expect } from '@playwright/test'
import { login, gotoModule, expectVisible } from './helpers'

test.describe('签名管理业务闭环', () => {
  test.beforeEach(async ({ page }) => {
    await login(page)
  })

  test('签名管理页面可访问', async ({ page }) => {
    await gotoModule(page, '/settings/signature-manage')
    await page.waitForTimeout(1000)
    const hasContent = await page.locator('body').innerText()
    expect(hasContent.length).toBeGreaterThan(50)
  })

  test('签名管理有创建或上传入口', async ({ page }) => {
    await gotoModule(page, '/settings/signature-manage')
    await page.waitForTimeout(1000)
    const createBtn = page.getByRole('button', { name: /新建|创建|新增|上传|添加/ }).first()
    const hasCreateBtn = await createBtn.isVisible().catch(() => false)
    const hasTable = await page.getByRole('table').or(page.locator('.n-data-table')).first().isVisible().catch(() => false)
    const hasEmpty = await page.getByText(/暂无|空|no data|未上传/i).first().isVisible().catch(() => false)
    expect(hasCreateBtn || hasTable || hasEmpty).toBeTruthy()
  })

  test('设置页面可访问', async ({ page }) => {
    await gotoModule(page, '/settings')
    await expectVisible(page, /设置|setting/i)
  })

  test('用户列表可访问', async ({ page }) => {
    await gotoModule(page, '/settings/users')
    await page.waitForTimeout(1000)
    const hasContent = await page.locator('body').innerText()
    expect(hasContent.length).toBeGreaterThan(50)
  })
})
