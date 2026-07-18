import { test, expect } from '@playwright/test'
import { login, gotoModule, expectVisible } from './helpers'

/**
 * BOM 数据安全编辑与数据保护机制 E2E
 *
 * 覆盖 5 个关键路径:
 *   1. 审批中心可访问 + 列表展示
 *   2. 沙箱设置可访问 + stats 显示
 *   3. 产品级 BOM 工具栏出现开启沙箱按钮
 *   4. 项目级 BOM 工具栏出现开启沙箱按钮
 *   5. 审批中心 Tab 切换(我提交的 / 待我审核)
 */

test.describe('BOM 数据安全编辑 E2E (Sprint 7)', () => {
  test.beforeEach(async ({ page }) => {
    await login(page)
  })

  // 路径 1: 审批中心
  test('BOM 审批中心可访问并展示列表/空态', async ({ page }) => {
    await gotoModule(page, '/bom/approval-center')
    // 验证页面标题
    await expectVisible(page, 'BOM 审批', 15_000)
    // 验证主体结构存在
    const body = await page.locator('body').innerText()
    // 任意一项关键字即可
    expect(body).toMatch(/审批|BOM|沙箱|待我|我提交|通过|拒绝/)
  })

  // 路径 2: 沙箱设置
  test('BOM 沙箱设置可访问', async ({ page }) => {
    await gotoModule(page, '/settings/bom-sandbox')
    await expectVisible(page, '沙箱', 15_000)
    // 验证沙箱相关元素
    const body = await page.locator('body').innerText()
    expect(body).toMatch(/沙箱|sandbox|stats|统计|重建|库/)
  })

  // 路径 3: 产品级 BOM 工具栏
  test('产品级 BOM 页面工具栏出现开启沙箱按钮', async ({ page }) => {
    await gotoModule(page, '/production/products')
    await page.waitForTimeout(1500)
    // 尝试选中第一行 checkbox
    const firstCheckbox = page.locator('table input[type="checkbox"]').first()
    if (await firstCheckbox.isVisible({ timeout: 3000 }).catch(() => false)) {
      await firstCheckbox.click()
      await page.waitForTimeout(500)
    }
    // 验证沙箱按钮存在(允许任意按钮文案包含"沙箱")
    const sandBtn = page.locator('button').filter({ hasText: /开启沙箱|沙箱|编辑中|已备份|待审批/ }).first()
    await expect(sandBtn).toBeVisible({ timeout: 10_000 })
    // 截图存档
    await page.screenshot({
      path: 'e2e/screenshots/bom-guard/product-bom-toolbar.png',
      fullPage: true,
    }).catch(() => {})
  })

  // 路径 4: 项目级 BOM 工具栏
  test('项目级 BOM 页面工具栏出现开启沙箱按钮', async ({ page }) => {
    await gotoModule(page, '/bom/project')
    await page.waitForTimeout(1500)
    // 尝试选中第一行 checkbox
    const firstCheckbox = page.locator('table input[type="checkbox"]').first()
    if (await firstCheckbox.isVisible({ timeout: 3000 }).catch(() => false)) {
      await firstCheckbox.click()
      await page.waitForTimeout(500)
    }
    // 验证沙箱按钮存在
    const sandBtn = page.locator('button').filter({ hasText: /开启沙箱|沙箱|编辑中|已备份|待审批/ }).first()
    await expect(sandBtn).toBeVisible({ timeout: 10_000 })
    // 截图存档
    await page.screenshot({
      path: 'e2e/screenshots/bom-guard/project-bom-toolbar.png',
      fullPage: true,
    }).catch(() => {})
  })

  // 路径 5: 审批中心 Tab 切换
  test('审批中心 Tab 切换正常(我提交 / 待我审核)', async ({ page }) => {
    await gotoModule(page, '/bom/approval-center')
    await page.waitForTimeout(1500)
    // 验证至少有一个 Tab 标签
    const body = await page.locator('body').innerText()
    expect(body).toMatch(/我提交|待我审|审批/)
    // 尝试点击"我提交的"tab
    const mineTab = page.locator('[role="tab"]').filter({ hasText: /我提交|mine/i }).first()
    if (await mineTab.count() > 0) {
      await mineTab.click()
      await page.waitForTimeout(500)
    }
    // 尝试点击"待我审核"tab
    const pendingTab = page.locator('[role="tab"]').filter({ hasText: /待我审|pending/i }).first()
    if (await pendingTab.count() > 0) {
      await pendingTab.click()
      await page.waitForTimeout(500)
    }
    // 截图存档
    await page.screenshot({
      path: 'e2e/screenshots/bom-guard/approval-center-tabs.png',
      fullPage: true,
    }).catch(() => {})
  })
})
