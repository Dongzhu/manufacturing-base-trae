"""
V4 BOM Studio 动态集成 E2E 验证脚本
验证：
  1. V4 页面能加载（无 JS 错误）
  2. 顶部下拉从后端动态加载产品
  3. 选产品→BOM 下拉更新
  4. 选 BOM→加载树形结构
  5. 左侧物料库 Tab 切换
  6. 物料搜索/分类筛选
  7. 节点选中后属性面板可编辑
  8. 编辑属性后保存 BOM 到后端
"""
import asyncio
import json
import os
import sys
from playwright.async_api import async_playwright

BASE = "http://localhost:15057"
V4_URL = f"{BASE}/bom-studio-v4/"
ARTIFACTS = "d:/dev/manufacturing-base-trae/.trae/artifacts"
os.makedirs(ARTIFACTS, exist_ok=True)

# Test credentials
USER = "admin"
PWD = "admin123"


async def login(page):
    await page.goto(f"{BASE}/login", wait_until="domcontentloaded")
    await page.wait_for_timeout(1500)
    # Wait for the login form to render
    try:
        await page.wait_for_selector("input[placeholder='请输入用户名']", timeout=5000)
        await page.fill("input[placeholder='请输入用户名']", USER)
        await page.fill("input[placeholder='请输入密码']", PWD)
    except Exception:
        # try alternative
        await page.fill("input[type=text]:visible", USER)
        await page.fill("input[type=password]:visible", PWD)
    # Click login
    try:
        await page.click("button[type=submit]", timeout=5000)
    except Exception:
        pass
    await page.wait_for_timeout(2500)


async def get_token(page):
    """Get auth token from localStorage"""
    return await page.evaluate("() => localStorage.getItem('access_token') || localStorage.getItem('token') || ''")


async def navigate_v4(page, token):
    """Navigate to V4 with token in URL"""
    await page.goto(f"{V4_URL}?token={token}", wait_until="domcontentloaded")
    await page.wait_for_timeout(4500)


async def main():
    results = {}
    errors = []

    async with async_playwright() as p:
        browser = await p.chromium.launch(headless=True, args=["--no-sandbox"])
        context = await browser.new_context(viewport={"width": 1600, "height": 900})
        page = await context.new_page()

        # Collect console errors
        page.on("console", lambda msg: errors.append(f"[{msg.type}] {msg.text}") if msg.type == "error" else None)
        page.on("pageerror", lambda exc: errors.append(f"[pageerror] {exc}"))

        try:
            # Step 1: Login
            print("[Step 1] 登录...")
            await login(page)
            token = await get_token(page)
            if not token:
                # try to extract from cookies
                cookies = await context.cookies()
                for c in cookies:
                    if "token" in c["name"].lower():
                        token = c["value"]
                        break
            results["token_obtained"] = bool(token)
            print(f"  token: {token[:30] if token else 'NONE'}")

            # Step 2: Open V4
            print("[Step 2] 打开 V4...")
            await navigate_v4(page, token)
            await page.screenshot(path=f"{ARTIFACTS}/v4_step2_loaded.png", full_page=False)
            results["v4_loaded"] = True

            # Step 3: Wait for products to populate
            print("[Step 3] 等待产品下拉加载...")
            await page.wait_for_timeout(3500)
            product_count = await page.evaluate("document.getElementById('productSelect')?.options.length || 0")
            results["product_count"] = product_count
            print(f"  产品下拉选项数: {product_count}")
            await page.screenshot(path=f"{ARTIFACTS}/v4_step3_products.png", full_page=False)

            # Step 4: Check material library loaded
            print("[Step 4] 检查物料库...")
            material_count = await page.evaluate("document.getElementById('materialList')?.children.length || 0")
            category_count = await page.evaluate("document.getElementById('categoryTabs')?.children.length || 0")
            results["material_count_dom"] = material_count
            results["category_count"] = category_count
            print(f"  物料列表项数: {material_count}, 分类数: {category_count}")

            # Step 5: Select a product
            print("[Step 5] 选择产品 PROD-001...")
            # Find option value matching PROD-001
            has_prod = await page.evaluate("""
                () => {
                    const sel = document.getElementById('productSelect');
                    if (!sel) return false;
                    for (const o of sel.options) {
                        if (o.value === 'PROD-001') { sel.value = 'PROD-001'; sel.dispatchEvent(new Event('change')); return true; }
                    }
                    return false;
                }
            """)
            results["product_select_ok"] = has_prod
            await page.wait_for_timeout(2500)
            bom_count = await page.evaluate("document.getElementById('bomSelect')?.options.length || 0")
            results["bom_count"] = bom_count
            print(f"  BOM下拉选项数: {bom_count}")
            await page.screenshot(path=f"{ARTIFACTS}/v4_step5_product.png", full_page=False)

            # Step 6: Select first BOM
            print("[Step 6] 选择第一个BOM...")
            bom_selected = await page.evaluate("""
                () => {
                    const sel = document.getElementById('bomSelect');
                    if (!sel || sel.options.length < 2) return null;
                    const v = sel.options[1].value;
                    sel.value = v;
                    sel.dispatchEvent(new Event('change'));
                    return v;
                }
            """)
            results["bom_selected"] = bom_selected
            print(f"  选中BOM: {bom_selected}")
            await page.wait_for_timeout(3500)
            tree_node_count = await page.evaluate("document.querySelectorAll('.tree-node-row').length")
            results["tree_node_count"] = tree_node_count
            print(f"  树节点数: {tree_node_count}")
            await page.screenshot(path=f"{ARTIFACTS}/v4_step6_bom.png", full_page=False)

            # Step 7: Switch to material library tab
            print("[Step 7] 切换到物料库Tab...")
            await page.click("button.left-tab[data-ltab='materials']")
            await page.wait_for_timeout(800)
            mat_visible = await page.evaluate("document.getElementById('leftMaterialsTab')?.classList.contains('active')")
            results["materials_tab_active"] = mat_visible
            await page.screenshot(path=f"{ARTIFACTS}/v4_step7_materials.png", full_page=False)

            # Step 8: Material search
            print("[Step 8] 物料搜索...")
            await page.fill("input#materialSearch", "电")
            await page.wait_for_timeout(1500)
            search_results = await page.evaluate("document.getElementById('materialList')?.children.length || 0")
            results["search_results"] = search_results
            print(f"  搜索结果: {search_results}")
            await page.fill("input#materialSearch", "")
            await page.wait_for_timeout(500)

            # Step 9: Click on a material to test left->canvas highlight
            print("[Step 9] 点击物料触发左↔画布联动...")
            # First switch back to tree tab to see if there are matching nodes
            await page.click("button.left-tab[data-ltab='tree']")
            await page.wait_for_timeout(500)
            # Click a material in the materials list - prefer one in current BOM
            clicked = await page.evaluate("""
                () => {
                    // Try a material that is in currentBOM via v4ComponentLib
                    const inBom = (typeof v4ComponentLib !== 'undefined' && v4ComponentLib.length > 0) ? v4ComponentLib[0] : null;
                    if (inBom && inBom.id) {
                        v4OnMaterialClick(inBom.id);
                        return inBom.id;
                    }
                    const items = document.querySelectorAll('#materialList .material-item');
                    if (items.length === 0) return null;
                    const id = items[0].dataset.materialId;
                    items[0].click();
                    return id;
                }
            """)
            results["material_clicked"] = clicked
            results["v4ComponentLib_size"] = await page.evaluate("typeof v4ComponentLib !== 'undefined' ? v4ComponentLib.length : -1")
            await page.wait_for_timeout(1500)
            sync_highlights = await page.evaluate("document.querySelectorAll('.sync-highlight, .search-match').length")
            results["sync_highlights"] = sync_highlights
            print(f"  点击物料ID: {clicked}, 联动高亮数: {sync_highlights}")
            await page.screenshot(path=f"{ARTIFACTS}/v4_step9_sync.png", full_page=False)

            # Step 10: Click tree node to test canvas->left highlight
            print("[Step 10] 选中画布节点测试反向联动...")
            # Switch to 2D canvas view
            await page.click("button.view-tab[data-view='canvas2d']")
            await page.wait_for_timeout(1200)
            # Click on first node in tree
            await page.click("button.left-tab[data-ltab='tree']")
            await page.wait_for_timeout(500)
            # Find a non-root node and click
            clicked_node = await page.evaluate("""
                () => {
                    const rows = document.querySelectorAll('.tree-node-row');
                    for (const r of rows) {
                        if (r.dataset.id !== 'root') {
                            r.click();
                            return r.dataset.id;
                        }
                    }
                    return null;
                }
            """)
            results["node_selected"] = clicked_node
            await page.wait_for_timeout(800)
            # Check property panel has inputs
            props_inputs = await page.evaluate("document.querySelectorAll('.props-input').length")
            results["props_inputs"] = props_inputs
            print(f"  选中节点: {clicked_node}, 属性面板输入控件数: {props_inputs}")
            await page.screenshot(path=f"{ARTIFACTS}/v4_step10_node.png", full_page=False)

            # Step 11: Edit a property
            print("[Step 11] 编辑属性...")
            edit_ok = await page.evaluate("""
                () => {
                    const inp = document.querySelector('.props-input[data-prop=name]');
                    if (!inp) return null;
                    const orig = inp.value;
                    inp.value = orig + ' [测试]';
                    inp.dispatchEvent(new Event('change'));
                    return orig;
                }
            """)
            results["edit_orig"] = edit_ok
            await page.wait_for_timeout(800)
            await page.screenshot(path=f"{ARTIFACTS}/v4_step11_edit.png", full_page=False)

            # Step 12: Save BOM
            print("[Step 12] 保存BOM到后端...")
            save_btn_visible = await page.evaluate("""
                () => {
                    const btns = document.querySelectorAll('button');
                    for (const b of btns) {
                        if (b.textContent.includes('保存BOM到后端')) {
                            b.click();
                            return true;
                        }
                    }
                    return false;
                }
            """)
            results["save_clicked"] = save_btn_visible
            await page.wait_for_timeout(3500)
            await page.screenshot(path=f"{ARTIFACTS}/v4_step12_save.png", full_page=False)

        except Exception as e:
            print(f"[FATAL] {e}")
            await page.screenshot(path=f"{ARTIFACTS}/v4_error.png", full_page=True)
            results["fatal_error"] = str(e)
        finally:
            results["console_errors"] = errors[:20]
            results["console_error_count"] = len(errors)
            await browser.close()

    # Write report
    with open(f"{ARTIFACTS}/v4_e2e_report.json", "w", encoding="utf-8") as f:
        json.dump(results, f, ensure_ascii=False, indent=2)
    print(f"\n========== 报告 ==========")
    print(json.dumps(results, ensure_ascii=False, indent=2))


if __name__ == "__main__":
    asyncio.run(main())
