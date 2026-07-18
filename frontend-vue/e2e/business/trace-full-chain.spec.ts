import { test, expect } from '@playwright/test'
import { login, gotoModule, expectVisible } from './helpers'

test.describe('全链路溯源业务闭环', () => {
  test.beforeEach(async ({ page }) => {
    await login(page)
  })

  test('追溯图谱页面可访问', async ({ page }) => {
    await gotoModule(page, '/traceability')
    await page.waitForTimeout(2000)
    const hasContent = await page.locator('body').innerText()
    expect(hasContent.length).toBeGreaterThan(50)
  })

  test('工序流页面可访问', async ({ page }) => {
    await gotoModule(page, '/process-flow')
    await page.waitForTimeout(2000)
    const hasContent = await page.locator('body').innerText()
    expect(hasContent.length).toBeGreaterThan(50)
  })

  test('可视化编辑器可访问', async ({ page }) => {
    await gotoModule(page, '/visual-editor')
    await page.waitForTimeout(2000)
    const hasContent = await page.locator('body').innerText()
    expect(hasContent.length).toBeGreaterThan(50)
  })

  test('驾驶舱有溯源入口', async ({ page }) => {
    await gotoModule(page, '/dashboard')
    await page.waitForTimeout(1000)
    const traceBtn = page.getByRole('button', { name: /追溯|溯源|trace/i }).first()
    const traceLink = page.getByText(/追溯|溯源/).first()
    const hasTraceEntry = await traceBtn.isVisible().catch(() => false) || await traceLink.isVisible().catch(() => false)
    expect(hasTraceEntry).toBeTruthy()
  })

  test('API 帮助中心可访问', async ({ page }) => {
    await gotoModule(page, '/api-help-center')
    await page.waitForTimeout(1000)
    const hasContent = await page.locator('body').innerText()
    expect(hasContent.length).toBeGreaterThan(50)
  })
})
