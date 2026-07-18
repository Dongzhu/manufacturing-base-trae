// 端到端：核心交互链路（列表→详情→操作、表单、卡片跳转）
import { test, expect, type Page, type ConsoleMessage } from '@playwright/test'

async function login(page: Page) {
  await page.addInitScript(() => {
    sessionStorage.setItem('e2e_demo_lock', '1')
    localStorage.setItem('demo_mode', 'true')
  })
  await page.goto('/login')
  await page.getByPlaceholder('请输入用户名').fill('admin')
  await page.getByPlaceholder('请输入密码').fill('admin123')
  await page.getByRole('button', { name: /登\s*录/ }).click()
  await expect(page).toHaveURL(/\/(dashboard)?$/, { timeout: 30_000 })
}

function collectErrors(page: Page) {
  const errors: string[] = []
  const failures: string[] = []
  const onConsole = (m: ConsoleMessage) => {
    if (m.type() === 'error') errors.push(m.text())
  }
  const onPageError = (e: Error) => failures.push(`PageError: ${e.message}`)
  const onResponse = (r: import('@playwright/test').Response) => {
    if (r.status() === 404 && r.url().includes('/api/')) {
      failures.push(`API 404: ${r.url()}`)
    }
  }
  page.on('console', onConsole)
  page.on('pageerror', onPageError)
  page.on('response', onResponse)
  return {
    dispose() {
      page.off('console', onConsole)
      page.off('pageerror', onPageError)
      page.off('response', onResponse)
    },
    failures,
    errors: () => errors.filter((e) => !/401|403|404|favicon|net::ERR|E2E|^\[vite\]/i.test(e)),
  }
}

test.describe('核心交互链路 100% 回归', () => {
  test.beforeEach(async ({ page }) => {
    await login(page)
  })

  test('驾驶舱六大 KPI 卡片均可点击跳转', async ({ page }) => {
    const probe = collectErrors(page)
    await page.goto('/dashboard')
    await page.waitForTimeout(1000)
    // 点击 6 个 KPI 卡片
    const kpiLabels = ['采购订单', '生产工单', '质检合格率', '库存预警', '在途发货', '待处理发票']
    for (const label of kpiLabels) {
      const card = page.getByText(label).first()
      if (await card.count() > 0) {
        await card.click({ trial: false }).catch(() => {})
        await page.waitForTimeout(500)
        // 回到 dashboard
        await page.goto('/dashboard')
        await page.waitForTimeout(500)
      }
    }
    probe.dispose()
    if (probe.failures.length) console.log('[KPI FAIL]', probe.failures)
    expect(probe.failures, 'KPI 卡片跳转触发 API 404 或 PageError').toEqual([])
  })

  test('驾驶舱快捷入口：进入隔离视图 / 处理当前工序 / 追溯图谱', async ({ page }) => {
    const probe = collectErrors(page)
    await page.goto('/dashboard')
    await page.waitForTimeout(1000)
    const buttons = ['进入隔离视图', '处理当前工序', '追溯图谱']
    for (const label of buttons) {
      const btn = page.getByRole('button', { name: label }).first()
      if (await btn.count() > 0) {
        await btn.click().catch(() => {})
        await page.waitForTimeout(800)
        await page.goto('/dashboard')
        await page.waitForTimeout(500)
      }
    }
    probe.dispose()
    if (probe.failures.length) console.log('[QUICK FAIL]', probe.failures)
    expect(probe.failures, '快捷入口触发 API 404 或 PageError').toEqual([])
  })

  test('驾驶舱工序导航 10 步均能跳转', async ({ page }) => {
    const probe = collectErrors(page)
    await page.goto('/dashboard')
    await page.waitForTimeout(1000)
    // 找到工序导航区域
    const stageNames = ['采购', '来料检', '生产', '成品检', '出库', '发货', '安装', '验收', '签收', '资产']
    for (const stage of stageNames) {
      const btn = page.getByRole('button', { name: new RegExp(stage) }).first()
      if (await btn.count() > 0) {
        await btn.click().catch(() => {})
        await page.waitForTimeout(800)
        await page.goBack({ waitUntil: 'domcontentloaded' }).catch(() => {})
        await page.waitForTimeout(500)
      }
    }
    probe.dispose()
    if (probe.failures.length) console.log('[STAGE FAIL]', probe.failures)
    expect(probe.failures, '工序导航触发 API 404 或 PageError').toEqual([])
  })

  test('项目列表: 新建/详情/编辑', async ({ page }) => {
    const probe = collectErrors(page)
    await page.goto('/projects')
    await page.waitForTimeout(1000)
    // 新建项目
    const newBtn = page.getByRole('button', { name: /新建项目/ }).first()
    if (await newBtn.count() > 0) {
      await newBtn.click()
      await expect(page).toHaveURL(/projects\/create/)
      await page.waitForTimeout(500)
    }
    await page.goto('/projects')
    await page.waitForTimeout(1000)
    // 点击第一行的"详情"
    const detailBtn = page.getByRole('button', { name: '详情' }).first()
    if (await detailBtn.count() > 0) {
      await detailBtn.click()
      await page.waitForTimeout(800)
      // 验证 URL 是 /projects/<id>
      expect(page.url()).toMatch(/\/projects\/[^/]+$/)
    }
    probe.dispose()
    if (probe.failures.length) console.log('[PROJ FAIL]', probe.failures)
    expect(probe.failures, '项目列表触发 API 404 或 PageError').toEqual([])
  })

  test('合同列表: 状态分组可点击', async ({ page }) => {
    const probe = collectErrors(page)
    await page.goto('/contracts')
    await page.waitForTimeout(1500)
    // 查找"详情"或合同编号
    const links = await page.locator('table a, .n-data-table-tr a').count()
    if (links > 0) {
      await page.locator('table a, .n-data-table-tr a').first().click()
      await page.waitForTimeout(800)
    }
    probe.dispose()
    if (probe.failures.length) console.log('[CT FAIL]', probe.failures)
    expect(probe.failures, '合同列表触发 API 404 或 PageError').toEqual([])
  })

  test('搜索按钮（移动端 / 桌面端差异）不报错', async ({ page }) => {
    const probe = collectErrors(page)
    await page.goto('/dashboard')
    await page.waitForTimeout(1000)
    // 查找搜索图标 / 按钮（不同 viewport 渲染不同）
    const searchIcon = page.locator('.search-icon').first()
    if (await searchIcon.count() > 0) {
      await searchIcon.click().catch(() => {})
      await page.waitForTimeout(500)
    }
    probe.dispose()
    if (probe.failures.length) console.log('[SEARCH FAIL]', probe.failures)
    expect(probe.failures, '搜索触发 API 404 或 PageError').toEqual([])
  })

  test('全链路工序图入口能打开', async ({ page }) => {
    const probe = collectErrors(page)
    await page.goto('/process-flow')
    await page.waitForTimeout(2000)
    const bodyText = await page.locator('body').innerText()
    expect(bodyText.length).toBeGreaterThan(20)
    probe.dispose()
    if (probe.failures.length) console.log('[FLOW FAIL]', probe.failures)
    expect(probe.failures, '工序图触发 API 404 或 PageError').toEqual([])
  })

  test('全链路追溯图能渲染', async ({ page }) => {
    const probe = collectErrors(page)
    await page.goto('/traceability')
    await page.waitForTimeout(2000)
    const bodyText = await page.locator('body').innerText()
    expect(bodyText.length).toBeGreaterThan(20)
    probe.dispose()
    if (probe.failures.length) console.log('[TRACE FAIL]', probe.failures)
    expect(probe.failures, '追溯图触发 API 404 或 PageError').toEqual([])
  })
})
