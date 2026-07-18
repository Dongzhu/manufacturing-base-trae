"""Snapshot frontend pages for visual verification."""
import sys
from pathlib import Path
from playwright.sync_api import sync_playwright

OUT = Path(r"d:\dev\manufacturing-base-trae\docs\audit\shots")
OUT.mkdir(parents=True, exist_ok=True)

BASE = "http://localhost:15057"
API = "http://localhost:15055"


def shoot(page, name: str):
    p = OUT / f"{name}.png"
    page.screenshot(path=str(p), full_page=True)
    print(f"[shot] {name} -> {p} ({p.stat().st_size // 1024} KB)")


def main():
    with sync_playwright() as p:
        browser = p.chromium.launch(headless=True)
        ctx = browser.new_context(viewport={"width": 1440, "height": 900})
        page = ctx.new_page()

        # Capture console errors
        errors = []
        page.on("pageerror", lambda e: errors.append(f"pageerror: {e}"))
        page.on("console", lambda m: errors.append(f"console.{m.type}: {m.text}") if m.type in ("error", "warning") else None)

        # 1. Landing / login
        page.goto(BASE, wait_until="networkidle")
        page.wait_for_timeout(800)
        shoot(page, "01-landing")

        # Try login if login form present
        try:
            # Common selectors
            if page.locator('input[placeholder*="用户名"], input[placeholder*="账号"], input[type="text"]').first.is_visible(timeout=2000):
                page.locator('input[type="text"], input[placeholder*="用户"], input[placeholder*="账号"]').first.fill("admin")
                page.locator('input[type="password"]').first.fill("admin123")
                page.wait_for_timeout(300)
                shoot(page, "02-login-filled")
                # Click login button
                page.locator('button:has-text("登录"), button:has-text("登 录"), button[type="submit"]').first.click()
                page.wait_for_load_state("networkidle")
                page.wait_for_timeout(1500)
                shoot(page, "03-after-login")
        except Exception as e:
            print(f"[login] skipped: {e}")

        # Visit key routes
        routes = [
            ("dashboard", "仪表盘"),
            ("purchase/suppliers", "供应商"),
            ("production/orders", "生产订单"),
            ("production/boms", "BOM 列表"),
            ("finance/invoices", "发票"),
            ("finance/cash-receipts", "收付款"),
            ("contracts", "合同中心"),
            ("warehouse/inventory", "库存"),
            ("logistics/shipments", "发货"),
            ("quality/inspections", "质检"),
            ("projects", "项目"),
            ("traceability", "追溯图谱"),
            ("field", "现场交付"),
            ("finance/dashboard", "财务驾驶舱"),
        ]
        for path, label in routes:
            try:
                page.goto(f"{BASE}/{path}", wait_until="networkidle")
                page.wait_for_timeout(600)
                shoot(page, f"route-{path.replace('/', '-')}")
            except Exception as e:
                print(f"[route] {path} failed: {e}")

        # Dump errors
        if errors:
            err_file = OUT / "console-errors.txt"
            err_file.write_text("\n".join(errors), encoding="utf-8")
            print(f"[errors] {len(errors)} entries -> {err_file}")
        else:
            print("[errors] none")

        browser.close()


if __name__ == "__main__":
    main()
