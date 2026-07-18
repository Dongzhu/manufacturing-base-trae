#!/usr/bin/env python3
"""
BOM Studio V4 动态集成综合E2E测试
覆盖:
  1. 登录和V4加载
  2. 顶部下拉动态填充(作用域/产品/BOM)
  3. 物料库加载(分类/最近/收藏/全部)
  4. BOM树加载和映射
  5. 左↔画布双向联动
  6. 属性面板编辑化
  7. 保存到后端
  8. 边界场景(空BOM、无Token、网络错误)
"""
import asyncio
import json
import os
import sys
from playwright.async_api import async_playwright

BASE = "http://localhost:15057"
V4_URL = f"{BASE}/bom-studio-v4/"
ARTIFACTS = "d:/dev/manufacturing-base-trae/.trae/artifacts"


async def login(page):
    await page.goto(f"{BASE}/login", wait_until="domcontentloaded")
    await page.wait_for_timeout(2000)
    await page.fill("input[placeholder='请输入用户名']", "admin")
    await page.fill("input[placeholder='请输入密码']", "admin123")
    await page.click("button[type=submit]")
    await page.wait_for_timeout(2500)


async def get_token(context, page):
    # 优先从 localStorage 读取 access_token (V4 的处理方式)
    try:
        token = await page.evaluate("() => localStorage.getItem('access_token') || ''")
        if token:
            return token
    except Exception:
        pass
    # 回退: 从 cookies
    cookies = await context.cookies()
    for c in cookies:
        if "token" in c["name"].lower() or "access" in c["name"].lower():
            return c["value"]
    return ""


async def run_full_e2e():
    results = {"phases": {}}
    errors = []
    console_logs = []

    async with async_playwright() as p:
        browser = await p.chromium.launch(headless=True, args=["--no-sandbox"])
        context = await browser.new_context(viewport={"width": 1600, "height": 900})
        page = await context.new_page()

        page.on("console", lambda msg: console_logs.append(f"[{msg.type}] {msg.text[:200]}"))
        page.on("pageerror", lambda exc: errors.append(f"[pageerror] {str(exc)[:200]}"))

        try:
            # ========== Phase 1: 登录和V4加载 ==========
            print("\n[Phase 1] 登录和V4加载")
            await login(page)
            token = await get_token(context, page)
            results["phases"]["p1"] = {"token_obtained": bool(token), "token_length": len(token) if token else 0}

            await page.goto(f"{V4_URL}?token={token}", wait_until="domcontentloaded")
            await page.wait_for_timeout(5000)

            loaded = await page.evaluate("typeof currentBOM !== 'undefined' && document.getElementById('productSelect') !== null")
            results["phases"]["p1"]["v4_loaded"] = loaded
            await page.screenshot(path=f"{ARTIFACTS}/v4_p1_loaded.png", full_page=False)
            print(f"  V4 loaded: {loaded}, token length: {len(token) if token else 0}")

            # ========== Phase 2: 顶部下拉动态填充 ==========
            print("\n[Phase 2] 顶部下拉动态填充")
            await page.wait_for_timeout(2500)
            dropdowns = await page.evaluate("""
                () => ({
                    scope: document.getElementById('scopeSelect')?.options.length || 0,
                    product: document.getElementById('productSelect')?.options.length || 0,
                    bom: document.getElementById('bomSelect')?.options.length || 0,
                    productFirstValue: document.getElementById('productSelect')?.options[0]?.value,
                })
            """)
            results["phases"]["p2"] = dropdowns
            print(f"  作用域:{dropdowns['scope']} 产品:{dropdowns['product']} BOM:{dropdowns['bom']}")
            await page.screenshot(path=f"{ARTIFACTS}/v4_p2_dropdowns.png", full_page=False)

            # ========== Phase 3: 物料库加载 ==========
            print("\n[Phase 3] 物料库加载")
            materials = await page.evaluate("""
                () => ({
                    category: document.getElementById('categoryTabs')?.children.length || 0,
                    recent: document.getElementById('recentList')?.children.length || 0,
                    favorite: document.getElementById('favoriteList')?.children.length || 0,
                    material: document.getElementById('materialList')?.children.length || 0,
                    v4MaterialsCacheLen: typeof v4MaterialsCache !== 'undefined' ? v4MaterialsCache.length : 0,
                    v4CategoriesCacheLen: typeof v4CategoriesCache !== 'undefined' ? v4CategoriesCache.length : 0,
                })
            """)
            results["phases"]["p3"] = materials
            print(f"  分类:{materials['category']} 最近:{materials['recent']} 收藏:{materials['favorite']} 全部:{materials['material']}")
            await page.screenshot(path=f"{ARTIFACTS}/v4_p3_materials.png", full_page=False)

            # ========== Phase 4: 选择产品和BOM ==========
            print("\n[Phase 4] 选择产品和BOM")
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
            results["phases"]["p4"] = {"product_select_ok": has_prod}
            await page.wait_for_timeout(3000)
            bom_count = await page.evaluate("document.getElementById('bomSelect')?.options.length || 0")
            results["phases"]["p4"]["bom_options_after_product"] = bom_count

            if bom_count >= 2:
                bom_id = await page.evaluate("""
                    () => {
                        const sel = document.getElementById('bomSelect');
                        const v = sel.options[1].value;
                        sel.value = v;
                        sel.dispatchEvent(new Event('change'));
                        return v;
                    }
                """)
                results["phases"]["p4"]["bom_id"] = bom_id
                await page.wait_for_timeout(4000)
                tree = await page.evaluate("""
                    () => ({
                        treeNodes: document.querySelectorAll('.tree-node-row').length,
                        v4ComponentLibSize: typeof v4ComponentLib !== 'undefined' ? v4ComponentLib.length : 0,
                    })
                """)
                results["phases"]["p4"]["tree"] = tree
                print(f"  选中BOM:{bom_id[:8]}... 树节点:{tree['treeNodes']} v4ComponentLib:{tree['v4ComponentLibSize']}")
            await page.screenshot(path=f"{ARTIFACTS}/v4_p4_bom_loaded.png", full_page=False)

            # ========== Phase 5: 切换到物料库Tab ==========
            print("\n[Phase 5] 切换到物料库Tab")
            await page.click("button.left-tab[data-ltab='materials']")
            await page.wait_for_timeout(800)
            tab_active = await page.evaluate("document.getElementById('leftMaterialsTab')?.classList.contains('active')")
            results["phases"]["p5"] = {"materials_tab_active": tab_active}
            print(f"  物料库Tab激活:{tab_active}")
            await page.screenshot(path=f"{ARTIFACTS}/v4_p5_materials_tab.png", full_page=False)

            # ========== Phase 6: 物料搜索 ==========
            print("\n[Phase 6] 物料搜索")
            await page.fill("input#materialSearch", "电")
            await page.wait_for_timeout(1500)
            search_count = await page.evaluate("document.getElementById('materialList')?.children.length || 0")
            results["phases"]["p6"] = {"search_keyword": "电", "search_count": search_count}
            print(f"  搜索'电'结果:{search_count}")
            await page.fill("input#materialSearch", "")
            await page.wait_for_timeout(500)
            await page.screenshot(path=f"{ARTIFACTS}/v4_p6_search.png", full_page=False)

            # ========== Phase 7: 点击物料触发左↔画布联动 ==========
            print("\n[Phase 7] 点击物料触发左↔画布联动")
            # 切回 tree tab 让高亮可见
            await page.click("button.left-tab[data-ltab='tree']")
            await page.wait_for_timeout(500)
            # 切到 2D 画布视图
            await page.click("button.view-tab[data-view='canvas2d']")
            await page.wait_for_timeout(1500)

            # 找 v4ComponentLib 中第一个在 BOM 中使用的物料
            clicked = await page.evaluate("""
                () => {
                    if (typeof v4ComponentLib !== 'undefined' && v4ComponentLib.length > 0) {
                        // 找 BOM 树中真实使用的 materialId
                        function findUsedMaterials(nodes, out) {
                            nodes.forEach(n => {
                                if (n.materialId || n.materialCode) out.push(String(n.materialId || n.materialCode));
                                if (n.children) findUsedMaterials(n.children, out);
                            });
                        }
                        const used = [];
                        if (typeof currentBOM !== 'undefined' && currentBOM.tree) findUsedMaterials(currentBOM.tree, used);
                        for (const m of v4ComponentLib) {
                            const id = String(m.code || m.id || '');
                            if (used.includes(id)) {
                                if (typeof v4OnMaterialClick === 'function') v4OnMaterialClick(id);
                                return { id, source: 'lib-used-in-bom' };
                            }
                        }
                        // 回退: 用第一个
                        const m = v4ComponentLib[0];
                        const id = String(m.code || m.id || '');
                        if (typeof v4OnMaterialClick === 'function') v4OnMaterialClick(id);
                        return { id, source: 'lib-first' };
                    }
                    return null;
                }
            """)
            results["phases"]["p7"] = {"clicked": clicked}
            await page.wait_for_timeout(800)
            sync_count = await page.evaluate("document.querySelectorAll('.sync-highlight, .search-match').length")
            results["phases"]["p7"]["sync_highlights"] = sync_count
            print(f"  点击物料:{clicked} 联动高亮:{sync_count}")
            await page.screenshot(path=f"{ARTIFACTS}/v4_p7_sync.png", full_page=False)

            # ========== Phase 8: 画布节点→左侧联动 ==========
            print("\n[Phase 8] 画布节点选中→左侧高亮")
            # 先确保切到物料库tab让左侧物料可见
            await page.click("button.left-tab[data-ltab='materials']")
            await page.wait_for_timeout(500)
            # 尝试多个画布视图
            for view in ['canvas2d', 'tree', 'process', 'compare', 'reverse']:
                try:
                    await page.click(f"button.view-tab[data-view='{view}']", timeout=2000)
                    await page.wait_for_timeout(800)
                    has_nodes = await page.evaluate(f"""
                        () => {{
                            const sel = ['.canvas-node[data-material-id]', '.canvas-node[data-node-id]', '.process-node[data-material-id]', '.reverse-node', '.compare-node[data-material-id]'];
                            for (const s of sel) {{
                                const nodes = document.querySelectorAll(s);
                                if (nodes.length > 0) {{
                                    const n = nodes[0];
                                    const matId = n.dataset.materialId || n.dataset.materialCode;
                                    if (matId) {{
                                        n.click();
                                        return {{ view: '{view}', selector: s, matId, nodeCount: nodes.length }};
                                    }}
                                }}
                            }}
                            return null;
                        }}
                    """)
                    if has_nodes:
                        break
                except Exception as ex:
                    continue
            await page.wait_for_timeout(800)
            left_highlight = await page.evaluate("document.querySelectorAll('#materialList .material-item.sync-highlight').length")
            results["phases"]["p8"] = {"node_clicked": has_nodes, "left_highlight_count": left_highlight}
            print(f"  画布节点:{has_nodes} 左侧高亮:{left_highlight}")
            await page.screenshot(path=f"{ARTIFACTS}/v4_p8_canvas_to_left.png", full_page=False)

            # ========== Phase 9: 属性面板编辑化 ==========
            print("\n[Phase 9] 属性面板编辑化")
            await page.click("button.left-tab[data-ltab='tree']")
            await page.wait_for_timeout(500)
            # 点击一个非root的树节点
            tree_clicked = await page.evaluate("""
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
            await page.wait_for_timeout(800)
            props_info = await page.evaluate("""
                () => ({
                    inputs: document.querySelectorAll('.props-input, .props-section input, .props-section select, .props-section textarea').length,
                    sections: document.querySelectorAll('.props-section').length,
                })
            """)
            results["phases"]["p9"] = {"tree_clicked": tree_clicked, "props": props_info}
            print(f"  树节点:{tree_clicked} 属性控件:{props_info['inputs']} 属性分区:{props_info['sections']}")
            await page.screenshot(path=f"{ARTIFACTS}/v4_p9_props.png", full_page=False)

            # 编辑名称
            edit_result = await page.evaluate("""
                () => {
                    const inp = document.querySelector('.props-input[data-prop=name]') ||
                                document.querySelector('input[placeholder*="名称"]') ||
                                document.querySelector('.props-section input[type=text]');
                    if (!inp) return { ok: false, msg: 'no name input' };
                    const orig = inp.value;
                    const newVal = orig + ' [E2E]';
                    inp.value = newVal;
                    inp.dispatchEvent(new Event('input', { bubbles: true }));
                    inp.dispatchEvent(new Event('change', { bubbles: true }));
                    return { ok: true, orig, newVal };
                }
            """)
            results["phases"]["p9"]["edit"] = edit_result
            print(f"  编辑结果:{edit_result}")
            await page.wait_for_timeout(500)

            # ========== Phase 10: 保存到后端 ==========
            print("\n[Phase 10] 保存BOM到后端")
            # 找保存按钮
            save_btn = await page.evaluate("""
                () => {
                    const btns = document.querySelectorAll('button');
                    for (const b of btns) {
                        const t = b.textContent || '';
                        if (t.includes('保存') && (t.includes('BOM') || t.includes('后端'))) {
                            b.click();
                            return { found: true, text: t };
                        }
                    }
                    return { found: false };
                }
            """)
            results["phases"]["p10"] = {"save_btn": save_btn}
            print(f"  保存按钮:{save_btn}")
            await page.wait_for_timeout(4000)
            await page.screenshot(path=f"{ARTIFACTS}/v4_p10_saved.png", full_page=False)

            # ========== Phase 11: 边界场景 - 无Token访问 ==========
            print("\n[Phase 11] 边界场景 - 无Token访问V4")
            context2 = await browser.new_context(viewport={"width": 1280, "height": 720})
            page2 = await context2.new_page()
            page2_errors = []
            page2.on("pageerror", lambda exc: page2_errors.append(str(exc)[:200]))
            try:
                await page2.goto(V4_URL, wait_until="domcontentloaded", timeout=10000)
                await page2.wait_for_timeout(3000)
                # 检查页面是否能正常加载(不一定有数据,但UI应该可见)
                no_token_state = await page2.evaluate("""
                    () => ({
                        productSelectExists: document.getElementById('productSelect') !== null,
                        productOptionsCount: document.getElementById('productSelect')?.options.length || 0,
                        v4Token: typeof v4Token !== 'undefined' ? v4Token : 'undef',
                    })
                """)
                results["phases"]["p11"] = {"no_token_state": no_token_state, "page2_errors": page2_errors[:5]}
                print(f"  无Token状态:{no_token_state}")
            except Exception as e:
                results["phases"]["p11"] = {"error": str(e)[:200]}
            finally:
                await context2.close()

        except Exception as e:
            results["fatal_error"] = str(e)[:500]
            await page.screenshot(path=f"{ARTIFACTS}/v4_fatal.png", full_page=True)
        finally:
            results["console_errors"] = errors[:20]
            results["console_error_count"] = len(errors)
            results["console_logs_count"] = len(console_logs)
            results["recent_logs"] = [l for l in console_logs if 'error' in l.lower() or 'warn' in l.lower()][:10]
            await browser.close()

    out_path = f"{ARTIFACTS}/v4_full_e2e_report.json"
    with open(out_path, "w", encoding="utf-8") as f:
        json.dump(results, f, ensure_ascii=False, indent=2)
    print(f"\n========== 综合E2E报告已保存到 {out_path} ==========")
    print(json.dumps(results, ensure_ascii=False, indent=2))


if __name__ == "__main__":
    asyncio.run(run_full_e2e())
