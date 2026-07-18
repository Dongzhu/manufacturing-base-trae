# 02 E2E 关键场景

## 1. 端到端主链 (电力)

```
登录 → 创建 PO → 审批 → 物料到货 → IQC → 入库 → 创建 PPO → 工序开工 → IPQC → 报工 → FQC → 入库 → 销售订单 → 发货 → 现场签收 → 安装 → 资产登记 → 发票
```

## 2. 模板 binding 场景 (v1.6 重点)

```
1. 创建模板 (tpl.po.high_voltage)
2. 创建 binding (category=high_voltage, status=approved, priority=200)
3. 登录 → 创建 PO (category=high_voltage) → 详情页加载
4. ReportActions 显示 "命中绑定规则: tpl.po.high_voltage"
5. 点击预览 → 弹窗显示正确模板
6. 点击生成 → 下载 HTML
7. 报告历史新增一条
```

## 3. 状态机异常场景

- PO 从 draft 直接 attempted approved → 应被拒
- PPO 状态 in_plan 不能直接 completed
- 检验通过后不能再 modify

## 4. 跨域追溯场景

```
输入: 资产编号 ASSET-001
期望: 正向链路 ASSET-001 ← 安装 ← 现场交付 ← 发货 ← 批次 ← 入库 ← PO
反向: ASSET-001 → 现场交付 → 资产清单
```

## 5. 性能场景 (k6)

```js
import http from 'k6/http'
import { check, sleep } from 'k6'

export const options = {
  stages: [
    { duration: '1m', target: 50 },
    { duration: '3m', target: 200 },
    { duration: '1m', target: 0 },
  ],
  thresholds: {
    http_req_duration: ['p(99)<500'],
    http_req_failed: ['rate<0.01'],
  },
}

export default function () {
  const r = http.get(`${__ENV.BASE}/api/v1/purchase/orders`, {
    headers: { Authorization: `Bearer ${__ENV.TOKEN}` },
  })
  check(r, { 'status 200': (r) => r.status === 200 })
  sleep(1)
}
```
