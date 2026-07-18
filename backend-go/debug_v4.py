"""Quick debug script for V4 state"""
import asyncio
import json
from playwright.async_api import async_playwright

BASE = "http://localhost:15057"
V4_URL = f"{BASE}/bom-studio-v4/"

async def main():
    async with async_playwright() as p:
        browser = await p.chromium.launch(headless=True, args=["--no-sandbox"])
        context = await browser.new_context(viewport={"width": 1600, "height": 900})
        page = await context.new_page()

        # Login
        await page.goto(f"{BASE}/login", wait_until="domcontentloaded")
        await page.wait_for_timeout(1500)
        await page.fill("input[placeholder='请输入用户名']", "admin")
        await page.fill("input[placeholder='请输入密码']", "admin123")
        await page.click("button[type=submit]")
        await page.wait_for_timeout(2500)
        token = await page.evaluate("() => localStorage.getItem('access_token') || ''")

        # Navigate V4 with token in URL
        await page.goto(f"{V4_URL}?token={token}", wait_until="domcontentloaded")
        await page.wait_for_timeout(6000)

        # Check state
        state = await page.evaluate("""
            () => ({
                productOptions: document.getElementById('productSelect')?.options.length,
                categoryCount: document.getElementById('categoryTabs')?.children.length,
                recentHTML: document.getElementById('recentList')?.innerHTML.substring(0,200),
                favoriteHTML: document.getElementById('favoriteList')?.innerHTML.substring(0,200),
                materialHTML: document.getElementById('materialList')?.innerHTML.substring(0,500),
                v4MaterialsCacheLen: typeof v4MaterialsCache !== 'undefined' ? v4MaterialsCache.length : 'undef',
                v4FilteredMaterialsLen: typeof v4FilteredMaterials !== 'undefined' ? v4FilteredMaterials.length : 'undef',
                v4CategoriesLen: typeof v4CategoriesCache !== 'undefined' ? v4CategoriesCache.length : 'undef',
                v4FavoritesLen: typeof v4FavoritesCache !== 'undefined' ? v4FavoritesCache.length : 'undef',
                v4RecentsLen: typeof v4RecentsCache !== 'undefined' ? v4RecentsCache.length : 'undef',
                v4TokenSet: typeof v4Token !== 'undefined' ? !!v4Token : 'undef',
            })
        """)
        print(json.dumps(state, ensure_ascii=False, indent=2))

        # Screenshot
        await page.screenshot(path="d:/dev/manufacturing-base-trae/.trae/artifacts/v4_debug.png", full_page=False)

        # Try selecting product
        await page.evaluate("""
            () => {
                const sel = document.getElementById('productSelect');
                for (const o of sel.options) {
                    if (o.value === 'PROD-001') { sel.value = 'PROD-001'; sel.dispatchEvent(new Event('change')); break; }
                }
            }
        """)
        await page.wait_for_timeout(3500)
        state2 = await page.evaluate("""
            () => ({
                bomOptions: document.getElementById('bomSelect')?.options.length,
                treeNodes: document.querySelectorAll('.tree-node-row').length,
            })
        """)
        print(json.dumps(state2, ensure_ascii=False, indent=2))

        # Click materials tab
        await page.click("button.left-tab[data-ltab='materials']")
        await page.wait_for_timeout(1000)
        state3 = await page.evaluate("""
            () => ({
                materialListChildren: document.getElementById('materialList')?.children.length,
                materialFirst: document.getElementById('materialList')?.firstElementChild?.outerHTML?.substring(0,200),
            })
        """)
        print(json.dumps(state3, ensure_ascii=False, indent=2))

        await browser.close()

asyncio.run(main())
