"""
P4 verification screenshots - capture key pages after TS error fixes.
"""
import asyncio
from playwright.async_api import async_playwright
import os
import time

OUT_DIR = r"d:\dev\manufacturing-base-trae\docs\audit\shots_p4"
os.makedirs(OUT_DIR, exist_ok=True)

BASE = "http://localhost:15057"
API = "http://localhost:15055/api/v1"

ROUTES = [
    ("/", "01-home.png"),
    ("/login", "02-login.png"),
    ("/dashboard", "03-dashboard.png"),
    ("/procurement/orders", "04-purchase-orders.png"),
    ("/production/orders", "05-production.png"),
    ("/warehouse/inventory", "06-warehouse.png"),
    ("/quality/inspections", "07-quality.png"),
    ("/logistics/shipments", "08-shipments.png"),
    ("/finance/receivable", "09-finance.png"),
    ("/contracts", "10-contracts.png"),
    ("/field", "11-field.png"),
    ("/projects", "12-projects.png"),
    ("/templates/custom", "13-templates.png"),
    ("/settings/users", "14-settings-users.png"),
    ("/settings/roles", "15-settings-roles.png"),
    ("/finance/cash-hub", "16-cash-hub.png"),
    ("/logistics/customers", "17-customers.png"),
    ("/process-flow", "18-process-flow.png"),
]


async def main():
    async with async_playwright() as p:
        browser = await p.chromium.launch(headless=True)
        ctx = await browser.new_context(viewport={"width": 1440, "height": 900})
        page = await ctx.new_page()

        errors = []
        page.on("console", lambda msg: errors.append(f"[{msg.type}] {msg.text}") if msg.type in ("error", "warning") else None)

        # Login first
        await page.goto(f"{BASE}/login", wait_until="networkidle")
        await page.fill('input[placeholder="请输入用户名"]', "admin")
        await page.fill('input[placeholder="请输入密码"]', "admin123")
        await page.click('button.login-submit')
        await page.wait_for_timeout(2500)
        await page.wait_for_load_state("networkidle")

        for route, filename in ROUTES:
            if route == "/login":
                continue
            try:
                await page.goto(f"{BASE}{route}", wait_until="networkidle", timeout=15000)
                await page.wait_for_timeout(800)
                await page.screenshot(path=os.path.join(OUT_DIR, filename))
                print(f"OK  {route} -> {filename}")
            except Exception as e:
                print(f"FAIL {route}: {e}")
                try:
                    await page.screenshot(path=os.path.join(OUT_DIR, filename))
                except:
                    pass

        # Save console errors
        with open(os.path.join(OUT_DIR, "console-errors.txt"), "w", encoding="utf-8") as f:
            if errors:
                f.write("\n".join(errors))
            else:
                f.write("(no console errors/warnings)\n")
        print(f"\nConsole errors/warnings: {len(errors)}")

        await browser.close()

asyncio.run(main())
