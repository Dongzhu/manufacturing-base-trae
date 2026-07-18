"""Re-verify field dashboard after rail-style fix."""
from pathlib import Path
from playwright.sync_api import sync_playwright

OUT = Path(r"d:\dev\manufacturing-base-trae\docs\audit\shots")
OUT.mkdir(parents=True, exist_ok=True)
BASE = "http://localhost:15057"


def main():
    with sync_playwright() as p:
        browser = p.chromium.launch(headless=True)
        ctx = browser.new_context(viewport={"width": 1440, "height": 900})
        page = ctx.new_page()

        warnings = []
        page.on("console", lambda m: warnings.append(f"{m.type}: {m.text}") if m.type in ("error", "warning") else None)

        # Login first
        page.goto(BASE, wait_until="networkidle")
        page.wait_for_timeout(500)
        try:
            page.locator('input[type="text"], input[placeholder*="用户"], input[placeholder*="账号"]').first.fill("admin")
            page.locator('input[type="password"]').first.fill("admin123")
            page.locator('button:has-text("登录"), button:has-text("登 录"), button[type="submit"]').first.click()
            page.wait_for_load_state("networkidle")
            page.wait_for_timeout(1000)
        except Exception as e:
            print(f"[login] {e}")

        # Visit field dashboard
        page.goto(f"{BASE}/field", wait_until="networkidle")
        page.wait_for_timeout(800)
        page.screenshot(path=str(OUT / "field-after-fix.png"), full_page=True)
        print(f"[shot] field-after-fix.png ({ (OUT / 'field-after-fix.png').stat().st_size // 1024 } KB)")

        if warnings:
            print(f"[warnings] {len(warnings)} entries:")
            for w in warnings:
                print(f"  - {w}")
        else:
            print("[warnings] none")

        browser.close()


if __name__ == "__main__":
    main()
