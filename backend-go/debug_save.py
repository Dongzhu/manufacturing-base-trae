#!/usr/bin/env python3
"""调试V4保存请求体"""
import asyncio
from playwright.async_api import async_playwright

async def main():
    async with async_playwright() as p:
        browser = await p.chromium.launch(headless=True, args=['--no-sandbox'])
        ctx = await browser.new_context(viewport={'width': 1600, 'height': 900})
        page = await ctx.new_page()
        requests = []
        async def on_req(req):
            if 'boms' in req.url and req.method == 'PUT':
                requests.append({'method': req.method, 'url': req.url, 'post_data': req.post_data})
        page.on('request', on_req)
        page.on('console', lambda msg: print(f"[console.{msg.type}] {msg.text[:200]}") if msg.type in ['error', 'warning'] else None)
        await page.goto('http://localhost:15057/login', wait_until='domcontentloaded')
        await page.wait_for_timeout(2000)
        await page.fill("input[placeholder='\u8bf7\u8f93\u5165\u7528\u6237\u540d']", 'admin')
        await page.fill("input[placeholder='\u8bf7\u8f93\u5165\u5bc6\u7801']", 'admin123')
        await page.click('button[type=submit]')
        await page.wait_for_timeout(2500)
        token = await page.evaluate("() => localStorage.getItem('access_token') || ''")
        print(f"Token: {token[:30] if token else 'EMPTY'}")
        await page.goto(f'http://localhost:15057/bom-studio-v4/?token={token}', wait_until='domcontentloaded')
        await page.wait_for_timeout(5000)
        await page.evaluate("""
            () => {
                const sel = document.getElementById('productSelect');
                for (const o of sel.options) {
                    if (o.value === 'PROD-001') { sel.value = 'PROD-001'; sel.dispatchEvent(new Event('change')); break; }
                }
            }
        """)
        await page.wait_for_timeout(3000)
        await page.evaluate("""
            () => {
                const sel = document.getElementById('bomSelect');
                const v = sel.options[1].value;
                sel.value = v;
                sel.dispatchEvent(new Event('change'));
            }
        """)
        await page.wait_for_timeout(4000)
        await page.evaluate("""
            () => {
                const btns = document.querySelectorAll('button');
                for (const b of btns) {
                    if (b.textContent.includes('保存BOM到后端')) { b.click(); return; }
                }
            }
        """)
        await page.wait_for_timeout(5000)
        for r in requests:
            print('URL:', r['url'])
            print('BODY:', r['post_data'][:3000] if r['post_data'] else 'none')
        await browser.close()

asyncio.run(main())
