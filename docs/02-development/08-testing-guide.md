# 08 测试指南

## 1. 测试金字塔

```
        ╱  ╲         E2E (Playwright)         慢,少
       ╱────╲
      ╱ Integ ╲      集成 (Gin test)           中
     ╱──────────╲
    ╱  Unit tests ╲   单元 (Go testing/Vitest)  快,多
   ╱──────────────╲
```

## 2. 后端测试

### 2.1 单元 (Service)

```go
func TestBindingService_Resolve(t *testing.T) {
  db := testutil.NewTestDB(t)   // 内存 sqlite 或 docker
  defer testutil.Cleanup(db)
  s := template.NewBindingService(db)

  // seed
  tpl := testutil.SeedTemplate(t, db, ...)
  testutil.SeedBinding(t, db, template.TemplateBinding{
    EntityType: "production.order", Category: "high_voltage",
    TemplateID: tpl.ID, Priority: 200, Enabled: true,
  })

  res, err := s.ResolveBinding(ctx, "production.order", "PO-1", template.BusinessContext{
    Category: "high_voltage",
  })
  require.NoError(t, err)
  assert.Equal(t, "binding", res.MatchSource)
  assert.Equal(t, tpl.ID, res.TemplateID)
}
```

### 2.2 集成 (Handler)

```go
func TestBindingHandler_Create(t *testing.T) {
  router := testutil.NewTestRouter(t)
  router.POST("/template-bindings", handler.NewBindingHandler(svc).Create)

  body := `{"binding_name":"x","entity_type":"production.order","template_id":"xxx"}`
  req := httptest.NewRequest("POST", "/template-bindings", strings.NewReader(body))
  req.Header.Set("Content-Type", "application/json")
  w := httptest.NewRecorder()
  router.ServeHTTP(w, req)

  assert.Equal(t, 201, w.Code)
}
```

## 3. 前端测试

### 3.1 单元 (Vitest)

```ts
import { describe, it, expect } from 'vitest'
import { render } from '@testing-library/vue'
import ReportActions from '@/components/ReportActions.vue'

describe('ReportActions', () => {
  it('emits preview', async () => {
    const { getByText, emitted } = render(ReportActions, { props: {} })
    await getByText('预览报告').click()
    expect(emitted().preview).toBeTruthy()
  })
})
```

### 3.2 组件测 (Vue Test Utils)

```ts
import { mount } from '@vue/test-utils'
import { NConfigProvider } from 'naive-ui'

it('shows binding select when bindingMode is true', () => {
  const wrapper = mount(ReportActions, {
    global: { plugins: [NConfigProvider] },
    props: { bindingMode: true, candidateBindings: [{ id: 'b1', binding_name: 'X' }] }
  })
  expect(wrapper.find('.n-select').exists()).toBe(true)
})
```

### 3.3 E2E (Playwright)

```ts
// tests/e2e/template-binding.spec.ts
import { test, expect } from '@playwright/test'

test('purchase order detail → preview report', async ({ page }) => {
  await page.goto('/login')
  await page.fill('input[name=username]', 'admin')
  await page.fill('input[name=password]', 'admin123')
  await page.click('button:has-text("登录")')

  await page.goto('/purchase/orders/PO-1')
  await page.click('button:has-text("预览报告")')
  await expect(page.locator('.report-preview-modal')).toBeVisible()
})
```

## 4. 测试数据

- 位置: `database/test-data/`
- 文件: `power-grid-full-chain.sql` 等
- E2E 前自动加载: `scripts/ci-setup-db.sh`

## 5. 覆盖率

| 层级 | 目标 |
|------|------|
| Service | ≥ 70% |
| Handler | ≥ 50% |
| Composable | ≥ 60% |
| Component (核心) | ≥ 50% |
| E2E (主流程) | 100% 覆盖 |

## 6. CI

`.github/workflows/ci.yml`:

```yaml
- name: Go test
  run: cd backend-go && go test ./... -coverprofile=cover.out
- name: Vue test
  run: cd frontend-vue && npm run test:unit
- name: Playwright
  run: cd frontend-vue && npx playwright test
```

## 7. 测试命名

- 文件: `xxx_test.go` / `xxx.spec.ts`
- 函数: `TestXxx_Scenario` / `describe('Xxx', () => it('should ...'))`
