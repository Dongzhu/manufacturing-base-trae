import { type Page, expect } from '@playwright/test'

export async function login(page: Page, opts: { demo?: boolean } = {}) {
  const demo = opts.demo ?? true
  await page.addInitScript((useDemo) => {
    if (useDemo) {
      sessionStorage.setItem('e2e_demo_lock', '1')
      localStorage.setItem('demo_mode', 'true')
    }
  }, demo)
  await page.goto('/login')
  await page.getByPlaceholder('请输入用户名').fill('admin')
  await page.getByPlaceholder('请输入密码').fill('admin123')
  await page.getByRole('button', { name: /登\s*录/ }).click()
  await expect(page).toHaveURL(/\/(dashboard)?$/, { timeout: 30_000 })
}

export async function gotoModule(page: Page, path: string) {
  await page.goto(path)
  await page.waitForTimeout(800)
}

export async function expectVisible(page: Page, text: string, timeout = 10_000) {
  await expect(page.getByText(text).first()).toBeVisible({ timeout })
}

export async function expectRoute(page: Page, regex: RegExp) {
  await expect(page).toHaveURL(regex, { timeout: 10_000 })
}

export async function clickButton(page: Page, name: string | RegExp) {
  const btn = page.getByRole('button', { name }).first()
  await expect(btn).toBeVisible({ timeout: 10_000 })
  await btn.click()
}

export async function clickLink(page: Page, text: string | RegExp) {
  const link = page.getByRole('link', { name: text }).first()
  if (await link.count() > 0) {
    await link.click()
    return
  }
  const clickable = page.getByText(text).first()
  await expect(clickable).toBeVisible({ timeout: 10_000 })
  await clickable.click()
}

export async function fillForm(page: Page, fields: { label: string; value: string }[]) {
  for (const field of fields) {
    const input = page.getByLabel(field.label).first()
    if (await input.count() > 0) {
      await input.fill(field.value)
    }
  }
}

export async function expectTableHasRows(page: Page, minRows = 1) {
  const rows = page.getByRole('row')
  await expect(rows.nth(minRows)).toBeVisible({ timeout: 10_000 })
}

export async function expectNoConsoleErrors(page: Page) {
  const errors: string[] = []
  page.on('console', (m) => {
    if (m.type() === 'error' && !/401|403|404|favicon|net::ERR|E2E|^\[vite\]/i.test(m.text())) {
      errors.push(m.text())
    }
  })
  return () => expect(errors, `Console errors: ${errors.join('; ')}`).toEqual([])
}
