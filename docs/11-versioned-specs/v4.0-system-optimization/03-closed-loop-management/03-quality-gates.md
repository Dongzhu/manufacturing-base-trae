# 质量门禁详细规范

## 1. 代码质量门禁（每次提交自动检查）

### 1.1 前端（Vue/TypeScript）
| 检查项 | 工具 | 阈值 | 阻断级别 |
|--------|------|------|----------|
| TypeScript类型检查 | vue-tsc --strict | 0 error | 阻断合并 |
| ESLint检查 | eslint | 0 error, 0 warning | 阻断合并 |
| 单元测试通过率 | vitest run | 100%通过 | 阻断合并 |
| 新增代码覆盖率 | vitest --coverage | ≥90% Lines | 阻断合并 |
| 构建产物检查 | vite build | 构建成功 | 阻断合并 |
| 循环依赖检测 | dpdm | 0循环依赖 | 警告 |
| `as any`数量 | grep统计 | 新增代码0处 | 警告 |
| console.log残留 | eslint no-console | 0处 | 警告 |

### 1.2 后端（Go）
| 检查项 | 工具 | 阈值 | 阻断级别 |
|--------|------|------|----------|
| 编译检查 | go build | 0 error | 阻断合并 |
| Lint检查 | golangci-lint | 0 error | 阻断合并 |
| 单元测试通过率 | go test | 100%通过 | 阻断合并 |
| 测试覆盖率 | go test -cover | ≥90% Lines | 阻断合并 |
| 竞态检测 | go test -race | 0 data race | 阻断合并 |
| 安全扫描 | gosec | 0 Critical/High | 阻断合并 |
| SQL注入检查 | 静态分析 | 0风险 | 阻断合并 |

### 1.3 通用安全检查
| 检查项 | 工具 | 阈值 | 阻断级别 |
|--------|------|------|----------|
| 密钥泄露扫描 | gitleaks | 0命中 | 阻断合并 |
| 依赖漏洞扫描 | npm audit / govulncheck | 0 Critical/High | 阻断合并 |
| Docker镜像扫描 | trivy | 0 Critical/High | 阻断合并 |

---

## 2. Phase里程碑门禁

### M1（Phase1结束：2026-07-27）
| 检查项 | 验收标准 | 验证方法 |
|--------|----------|----------|
| 安全漏洞修复 | 0 Critical/High漏洞 | 安全扫描报告 |
| TypeScript严格模式 | 0 error（strict: true） | vue-tsc --strict |
| ESLint | 0 error, 0 warning | eslint输出 |
| Go Lint | 0 error | golangci-lint |
| `as any`治理 | 数量减少80%+ | 数量对比统计 |
| 死代码清理 | 无未引用代码、无TODO mock | 代码扫描 |
| CI门禁 | 12+项全部通过 | CI状态 |
| 文档同步 | 修复记录已更新 | 文档检查 |

### M2（Phase2结束：2026-08-10）
| 检查项 | 验收标准 | 验证方法 |
|--------|----------|----------|
| 功能闭环率 | 100%模块CRUD闭环 | 每个模块走通流程 |
| 三级联动一致性 | 100%数据一致 | 切换测试+对账脚本 |
| BOM 8层防护 | 压力测试通过（50并发） | 并发测试报告 |
| 跨模块事件 | 全链路触发正确 | E2E测试 |
| P0/P1 Bug | 0个 | Bug跟踪系统 |
| 核心E2E场景 | 100%通过 | Playwright报告 |
| 文档同步 | 所有API/数据模型更新 | 文档检查 |

### M3（Phase3结束：2026-08-24）
| 检查项 | 验收标准 | 验证方法 |
|--------|----------|----------|
| API P95响应时间 | <500ms | k6压测报告 |
| 吞吐量提升 | ≥30% vs 基线 | k6对比测试 |
| 页面首屏加载 | <2s | Lighthouse |
| 缓存命中率 | >85% | Redis监控 |
| 慢查询 | >100ms查询=0 | 慢查询日志 |
| 并发100用户 | 错误率<0.1% | k6压测 |
| 内存泄漏 | 24h稳定 | 稳定性测试 |

### M4（Phase4结束：2026-09-07）
| 检查项 | 验收标准 | 验证方法 |
|--------|----------|----------|
| 前端Lines覆盖率 | ≥90% | Vitest coverage |
| 前端Branches覆盖率 | ≥85% | Vitest coverage |
| Go测试覆盖率 | ≥90%（所有包） | go test -cover |
| E2E测试场景 | ≥30个 | Playwright场景数 |
| 所有bug | P0=0, P1=0, P2≤5 | Bug跟踪系统 |
| 性能回归 | P95不退化 | 对比压测 |
| CI覆盖率门禁 | 生效，不达标阻断 | CI配置验证 |

### M5（Phase5结束：2026-09-12，上线门禁）
| 检查项 | 验收标准 | 验证方法 |
|--------|----------|----------|
| 全链路E2E | 100%通过 | E2E测试报告 |
| 性能压测 | 所有指标达标 | 压测报告 |
| 500并发峰值 | 系统稳定，无雪崩 | 峰值压测 |
| 24h稳定性 | 内存/连接池稳定 | 稳定性测试报告 |
| 监控大盘 | 所有关键指标可观测 | Grafana检查 |
| 告警配置 | P0/P1告警渠道可用 | 告警测试 |
| 备份恢复 | RTO/RPO达标 | 恢复演练 |
| 文档齐全 | 运维/用户/API文档齐全 | 文档检查 |
| 安全扫描 | 0 Critical/High | 安全扫描报告 |
| 上线Checklist | 100%勾选 | Checklist签字 |

---

## 3. 性能基线与对比

### 3.1 性能基线测量（Phase1开始前完成）
在优化开始前必须先测量基线数据，作为对比基准：
```bash
# 1. API响应时间基线
k6 run --vus 50 --duration 5m scripts/performance/baseline.js

# 2. 前端性能基线
lighthouse http://localhost:5173 --view

# 3. 数据库慢查询基线
SET GLOBAL long_query_time = 0.1;
# 运行典型业务场景，记录慢查询
```

### 3.2 关键API性能目标
| API端点 | 当前基线（估计） | 目标P95 |
|---------|-----------------|---------|
| GET /api/v1/projects | ~200ms | <100ms |
| GET /api/v1/purchase-orders | ~300ms | <200ms |
| GET /api/v1/bom-scope/*/tree | ~1-2s | <300ms |
| GET /api/v1/dashboard/kpis | ~500ms | <100ms |
| POST /api/v1/production-orders | ~300ms | <200ms |
| 报告生成 | ~2-5s | <500ms |

---

## 4. 测试覆盖率门禁配置

### 4.1 前端Vitest配置（vite.config.ts）
```typescript
test: {
  coverage: {
    provider: 'v8',
    reporter: ['text', 'json', 'html'],
    branches: 85,
    functions: 90,
    lines: 90,
    statements: 90,
    thresholdAutoUpdate: false,
    exclude: [
      '**/*.d.ts',
      '**/*.config.*',
      '**/mock/**',
      '**/test-utils/**'
    ]
  }
}
```

### 4.2 后端Go测试配置
```bash
# 运行测试并检查覆盖率
go test -race -coverprofile=coverage.out ./...
go tool cover -func=coverage.out | grep total:

# CI中强制检查（脚本）
COVERAGE=$(go tool cover -func=coverage.out | grep total: | awk '{print $3}' | sed 's/%//')
if (( $(echo "$COVERAGE < 90" | bc -l) )); then
  echo "Coverage $COVERAGE% is below 90%"
  exit 1
fi
```

---

## 5. 代码评审Checklist

每个PR评审必须检查：
- [ ] 功能实现是否正确，符合需求
- [ ] 代码是否清晰易读，命名规范
- [ ] 是否有适当的注释（复杂逻辑）
- [ ] 错误处理是否完善
- [ ] 是否有单元测试，覆盖率达标
- [ ] 是否有日志记录，便于排查问题
- [ ] 是否有安全问题（SQL注入、XSS、权限）
- [ ] 是否有性能问题（N+1、全表扫描、大循环）
- [ ] 是否符合项目编码规范
- [ ] 相关文档是否已更新
