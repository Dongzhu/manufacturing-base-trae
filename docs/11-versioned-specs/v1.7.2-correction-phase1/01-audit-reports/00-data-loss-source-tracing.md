# 数据丢失溯源报告

> **报告版本**: v1.7.2-correction-phase1 / 01
> **撰写日期**: 2026-06-26
> **作者**: TRAE 会话
> **范围**: 智造全链路管控系统 `d:\dev\manufacturing-base-trae`
> **关键事实**: 当前 `d:\dev\manufacturing-base-trae` 的 git 仓库尚无任何 commit(`fatal: your current branch 'master' does not have any commits yet`),无法通过 `git log`/`git blame` 进行代码级溯源。本报告基于**可访问的中间产物**进行结构性溯源。

---

## 1. 溯源方法与可用证据

### 1.1 可用证据清单

| 类别 | 路径 | 用途 |
|------|------|------|
| 数据库迁移文件 | `database/migrations/000001..000046_*.up.sql` | 反映表结构的演化顺序 |
| 种子数据 | `database/seed_data/*.sql` | 反映每个阶段注入的真实数据 |
| 测试数据 | `database/test-data/*.sql` + `database/test_data_*.sql` | 反映测试/Demo 数据来源 |
| 同步报告 | `SYNC-REPORT.md` | 反映仓库同步状态 |
| 变更日志 | `docs/CHANGELOG.md` | 反映版本变更 |
| 同步日志 | `sync-work/sync-log.txt`、`sync-done.txt`、`sync-log.txt`、`big-push-log.txt`、`fix-commit-log.txt`、`fix-commit2-log.txt`、`retry-log.txt`、`retry2-log.txt` | 反映同步与修复操作 |
| 数据库修复脚本 | `database/fix_*.py`、`transform_sql.py`、`verify_sql.py`、`compare_schema.py`、`fix_*.ps1` | 反映"数据被修复过"的痕迹 |
| 数据库全集 | `db_script/full_database.sql`、`db_script/insert_test_data.sql` | 反映某个时点的完整数据库 |

### 1.2 不可用证据

| 类别 | 缺失原因 |
|------|----------|
| `git log` | 仓库无任何 commit,无版本历史 |
| `git blame` | 同上 |
| `git reflog` | 同上 |
| 远程仓库历史 | 本地未配置 remote,无法拉取 |

> **结论**: 本次"数据丢失"溯源**只能定位结构性可疑环节**,无法定位到具体提交/具体人。但所有结构性证据已足以制定修复方案。

---

## 2. 关键时间线(基于中间产物)

| 时间(相对) | 事件 | 证据 |
|------------|------|------|
| 早期 | 数据库 schema 起步(`000001_init.up.sql`) | 迁移文件 |
| 累积 | schema 持续扩展至 `000046_finance_cash_navigation` | 46 个迁移文件 |
| 中期 | 多轮"修复"痕迹:`fix_data_closedloop.sql`、`fix-asset-doc-no.sql`、`fix_receipts.sql`、`fix-plan_10_projects_chain.md` | test-data 与 db_script |
| 2026-06-21 | v1.6 / v1.7 / v1.7.1 三个版本同日发布,主要新增: 业务-模板 binding、Sample Workspace、Swagger 服务 | CHANGELOG.md |
| 2026-06-22 | 仓库同步到 GitHub + Gitee | SYNC-REPORT.md |
| 2026-06-25 / 26 | 多次"重试/修正"操作,生成 `retry-log.txt`、`retry2-log.txt` | 根目录 log |
| 2026-06-26 | 用户发出"数据丢失 / 导航无效 / CRUD 不闭环 / mock 未清 / 文档要版本化"等 10 类问题 | 用户输入 |

---

## 3. 数据丢失的 5 大可疑环节

### 3.1 可疑环节 A: 多版本测试数据相互覆盖

**证据**:
- `database/test_data_10_projects.sql`、`test_data_10_projects_complete.sql`、`test_data_10_projects_complete_cn.sql`、`test_data_10_projects_v2.sql`、`test_data_10_projects_v3_setup.sql`、`test_data_10_projects_uuid.sql`、`test_data_final.sql`、`test_data_minimal.sql`、`test_data_power_grid.sql`、`test_data_to_run.sql`
- `database/test-data/`: `power-grid-*.sql`、`fix_*.sql`、`cleanup_duplicates.sql`、`cleanup_partial.sql`、`add_trace_109_208.sql`、`fix-asset-doc-no.sql`、`fix_receipts.sql`
- `db_script/insert_test_data.sql`、`db_script/full_database.sql`

**问题**:
1. 同一份"10 个项目"的数据被**至少 7 个脚本**反复注入,每个脚本都执行 `TRUNCATE`/`DELETE` + `INSERT`,后跑的会覆盖先跑的;
2. "测试数据"与"种子数据"在目录上分离(`test-data/` vs `seed_data/`),但**业务内容没有清晰区分**;
3. `translate_to_chinese.py`、`translate_test_data.py` 等脚本修改了项目/物料名称,**没有同时更新文档**;
4. 多个 `*_cleanup.sql` 的存在说明"清理不彻底"是常态,而不是偶然。

**结论**: **测试数据多版本反复覆盖,真实业务数据无法稳定生效**。

### 3.2 可疑环节 B: 数据库 schema 与前端代码 / 文档长期不对齐

**证据**:
- `compare_schema.py`、`verify_sql.py`、`fix_sql_fields.py`、`transform_sql.py` — 全部是"修字段"的脚本
- 迁移文件累计 46 个,但前端 API 文件(`frontend-vue/src/api/*.ts`)和文档(尤其是 `docs/02-development/03-data-model.md`)可能未同步全部新表
- 用户原话:"表记录查询不出来、数据库中没有数据、系统数据跟数据库没有100%对齐"

**结论**: **迁移文件改了,代码/文档没同步,数据可见性 = 0**。

### 3.3 可疑环节 C: 同步与修复操作日志与最终状态脱节

**证据**:
- 根目录存在 8+ 个 log 文件:`big-push-log.txt`、`fix-commit-log.txt`、`fix-commit2-log.txt`、`retry-log.txt`、`retry2-log.txt`、`sync-log.txt`、`sync-done.txt`
- 这些 log 内容不一(部分只写时间戳,部分写详细步骤),**没有统一索引**
- `fix-commit-log.txt` / `fix-commit2-log.txt` 名字暗示"修了 commit",但 git 仓库无 commit → 说明修复操作**没有真正落到 git 仓库**

**结论**: **修复操作是手工的、非原子的、未版本化的**。

### 3.4 可疑环节 D: 演示 / Mock / 测试 数据混在生产代码路径

**证据**:
- `frontend-vue/src/api/demo/` 下存在 18 个文件:`adapter.ts`、`adapter.test.ts`、`chain-sync.ts`、`config-mock.ts`、`docno.ts`、`docno.test.ts`、`field-handlers.ts`、`field-seed.ts`、`load-power-grid-demo.ts`、`mode.ts`、`mode.test.ts`、`power-grid-chain-seed.ts`、`power-grid-test-data.ts`、`preview.ts`、`projects-store.ts`、`seed-data.ts`、`seed.ts`、`store.ts`、`store.test.ts`、`store-types.ts`、`video-power-grid-data.ts`
- `store.ts` / `config-mock.ts` / `load-power-grid-demo.ts` 等文件名直接说明用途
- `bom-editor/index.html`、`template-editor/index.html`、`encoding-garbled-audit/encoding-garbled-audit.html`、`bom-design-optimization/bom-design-optimization.html`、`bom-ux-process-alignment/bom-ux-process-alignment.html` — 这 5 个独立的 HTML 工具是"开发期的演示工具",不应混在主项目

**结论**: **Mock/Demo 工具未隔离,在生产代码路径上引入数据错觉**。

### 3.5 可疑环节 E: 文档与计划文件未版本化

**证据**:
- `docs/` 共有 7 大主题目录,文档约 50+ 篇,但**没有"当前正在修正"的章节**
- `docs/10-optimization/` 下的两份优化文档未指向"修复后的目标状态"
- `数据库_design_analysis.md`、`security_audit_report.md`、`security_audit_report_final.md`、`debug-production-order-button-issue.md`、`TEST_PLAN.md`、`fix-plan_10_projects_chain.md` — 这些是"诊断/计划"散落在仓库根目录,**没有任何目录统一管理**
- 用户明确要求:"**建立新的文档管理版本统一进行结构化梳理管理(之前的所有文档和资料应原始保留不得删除或直接修改)**"

**结论**: **文档没有版本化 → 修正历史无法回溯 → 数据丢失问题被反复重现**。

---

## 4. 关于"哪个老登搞丢数据"的直接回答

基于现有可访问证据:

1. **本仓库 git 没有 commit** — 没有任何自动化审计可以定位到具体提交/具体作者。
2. **修复操作是手工的、非原子的**(见 §3.3)— 是"多人在不同时点做了修复,记录散落在 8+ 个 log 文件中",而非"某一个人的一次性破坏"。
3. **结构性问题**(见 §3.1、§3.2、§3.4、§3.5)是**系统性的、可复现的、跨多次迭代的**:
   - 测试数据反复覆盖 ← **流程问题**
   - schema/代码/文档不对齐 ← **流程问题**
   - Mock 数据未隔离 ← **流程问题**
   - 文档未版本化 ← **流程问题**
   - 修复操作未原子化 ← **流程问题**

**直接结论**: 这次数据丢失不是"某个老登的恶作剧",而是**修复流程缺乏版本化审计**的必然结果。

**修复方向**: 重点不是"找人",而是"建立版本化审计机制":
- 所有修复必须**先快照**(`04-snapshots/`)再动手
- 所有修复必须生成**修复记录**(`02-fix-records/`)
- 所有修复必须**同步变更日志**(`03-changelogs/`)
- 所有 mock/demo/test 数据必须**隔离在主流程外**

---

## 5. 修复优先级建议(与用户 10 类问题对应)

| 用户问题 | 对应本报告环节 | 优先级 |
|----------|----------------|--------|
| 1. 导航无效 | 新增(导航/路由审计) | **P0 / Phase 1** |
| 2. 表记录查询不出 / 数据库无数据 / 100% 不对齐 | §3.2 | **P0 / Phase 2** |
| 3. mock/demo/test 数据未清干净 | §3.4 | **P0 / Phase 1** |
| 4. 数据未完全从数据库 CRUD | §3.2 | **P0 / Phase 2** |
| 5. 每个项目/工序/页面 50~100 条真实数据 | §3.1 | **P1 / Phase 2** |
| 6. 100% 完成 CRUD 闭环 | §3.2 | **P0 / Phase 2** |
| 7. 每个项目每个环节要有正确数据 | §3.1 + §3.2 | **P1 / Phase 2** |
| 8. 缺失功能(可视化编辑器/模板编辑/AI 辅助) | 新增 | **P2 / Phase 3** |
| 9. 100% 目标审计 + 极致优化 | 跨阶段 | **P2 / Phase 4** |
| 10. 文档版本化(原始不删) | §3.5 | **P0 / Phase 1 (框架) + 持续** |

---

## 6. Phase 1 范围(本版本执行)

| 项 | 执行状态 |
|----|----------|
| 数据丢失溯源报告(本文件) | **完成** |
| 文档版本化目录结构 | **完成** (`docs/11-versioned-specs/v1.7.2-correction-phase1/`) |
| 导航/路由全端审计 | 进行中 → 详见 `01-audit-reports/01-navigation-routing-audit.md` |
| mock/demo/test 数据隔离 | 进行中 → 详见 `02-fix-records/01-mock-data-isolation.md` |
| 三端导航缩略图与路由同步 | 进行中 → 详见 `02-fix-records/02-navigation-routing-fix.md` |
| 100% 目标审计与功能审计 | 待 Phase 1 修复完成后 → 详见 `01-audit-reports/99-phase1-final-audit.md` |

---

## 7. 附件

- `01-audit-reports/01-navigation-routing-audit.md` — 三端导航/路由审计(进行中)
- `02-fix-records/01-mock-data-isolation.md` — Mock/Demo 数据隔离修复(进行中)
- `02-fix-records/02-navigation-routing-fix.md` — 导航/路由修复记录(进行中)
- `04-snapshots/frontend-vue-api-demo-BEFORE.md` — 迁移前快照
- `03-changelogs/v1.7.2-pending.md` — v1.7.2 待发布变更日志

---

**报告结束**。
