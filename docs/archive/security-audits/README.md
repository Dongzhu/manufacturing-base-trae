# 历史安全审计报告归档

本目录归档了项目早期多次进行的安全审计报告。这些报告结论高度重复（硬编码凭据、调试路由、JWT、CORS、SQL 注入、safeHTML XSS 等），已由 2026-07 的全面审计修复计划（P1-P10）统一处理。

## 归档文件清单

| 文件 | 说明 |
|------|------|
| `security_audit_report.md` | 初始安全审计报告 |
| `security_audit_report_2026.md` | 2026 年度安全审计 |
| `security_audit_report_v2.md` | v2 版本审计 |
| `security_audit_report_v3.md` | v3 版本审计 |
| `security_audit_report_v4.md` | v4 版本审计 |
| `security_audit_report_v5.md` | v5 版本审计 |
| `security_audit_report_final.md` | 最终版审计（归档前最新） |

## 当前生效的审计文档

以下文档反映了最新的审计与修复状态，请优先参考：

- `docs/audit/AUDIT_REMEDIATION_FINAL.md` — P1-P10 全面审计修复最终报告
- `docs/audit/baseline-coverage.md` — 前端覆盖率基线
- `docs/audit/p7-html-modules-audit.md` — P7 HTML 模块审计（bom-studio 等）
- `docs/audit/p7-python-angular-audit.md` — P7 Python/Angular 模块审计
- `docs/QUALITY_GATES.md` — CI 质量门禁规范

## 归档原因

这些报告在根目录下分散存放，版本号混乱且结论重复。归档到统一目录后，根目录保持整洁，开发者只需参考 `docs/audit/` 下的最新文档。
