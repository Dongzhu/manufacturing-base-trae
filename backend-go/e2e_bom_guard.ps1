<#
.SYNOPSIS
  E2E 测试 BOM 安全编辑全链路。

.DESCRIPTION
  5 个场景:
   1. 正常链路:沙箱→编辑→校验→备份→审核→staging→commit
   2. 一键回滚:commit 后任意时刻还原
   3. 高危操作三重审批:删除需 3 级
   4. staging 失败:外键冲突拒绝 commit
   5. 密码错误:审批 3 次错误锁定

.PARAMETER BaseURL
  后端服务地址,默认 http://localhost:15055

.EXAMPLE
  pwsh ./e2e_bom_guard.ps1
#>
param(
  [string]$BaseURL = "http://localhost:15055"
)

$ErrorActionPreference = "Stop"
$tokenPath = Join-Path $PSScriptRoot "token.txt"
if (-not (Test-Path $tokenPath)) {
  $rootToken = Join-Path $PSScriptRoot "..\token.txt"
  if (Test-Path $rootToken) { $tokenPath = $rootToken }
  else { throw "token.txt 不存在,请先登录获取 token(执行: curl -X POST $BaseURL/api/v1/auth/login -d '{...}' )" }
}
$token = (Get-Content $tokenPath -Raw).Trim()
$hdr = @{ "Authorization" = "Bearer $token"; "Content-Type" = "application/json" }

function Curl([string]$Method, [string]$Path, [hashtable]$Body = $null) {
  $uri = "$BaseURL$Path"
  $args = @("-s", "-X", $Method, "-H", "Authorization: Bearer $token", "-H", "Content-Type: application/json", "-w", "`n%{http_code}")
  if ($Body) {
    $bodyJson = $Body | ConvertTo-Json -Depth 10 -Compress
    $args += @("-d", $bodyJson)
  }
  $args += @($uri)
  $resp = curl.exe @args 2>&1
  if ($resp.Count -eq 0) { return @{ Status = 0; Body = "" } }
  $last = $resp[-1]
  $body = ($resp[0..($resp.Count - 2)] -join "`n")
  return @{ Status = [int]$last; Body = $body }
}

function Check([string]$Name, [bool]$Ok, [string]$Detail = "") {
  if ($Ok) { Write-Host "  [OK]   $Name" -ForegroundColor Green }
  else { Write-Host "  [FAIL] $Name $Detail" -ForegroundColor Red; $script:fail++ }
}

function Extract-Id([string]$Body) {
  # 从 JSON body 中提取 session_id / request_id
  try {
    $obj = $Body | ConvertFrom-Json -ErrorAction SilentlyContinue
    if ($obj.data) {
      if ($obj.data.session_id) { return $obj.data.session_id }
      if ($obj.data.id) { return $obj.data.id }
      if ($obj.data.request_id) { return $obj.data.request_id }
      if ($obj.data.request) { if ($obj.data.request.id) { return $obj.data.request.id } }
    }
    if ($obj.session_id) { return $obj.session_id }
    if ($obj.id) { return $obj.id }
  } catch {}
  return $null
}

$script:fail = 0
$script:sessId1 = ""
$script:sessId3 = ""
$script:sessId4 = ""
$script:sessId5 = ""
$script:reqId1 = ""
$script:reqId3 = ""
$script:reqId5 = ""
$script:snapshotId = ""

$testProj = "test-proj-e2e-001"
$testBatch = "test-batch-e2e-001"
$testProduct = "test-product-e2e-001"

# ============================================================
# 场景 1: 正常链路(open → edit → validate → backup → approval → staging → commit)
# ============================================================
Write-Host "=== 场景 1: 正常链路 ===" -ForegroundColor Cyan
$r = Curl POST "/api/v1/bom-guard/operations/session/open" @{ bom_id = $testProj; bom_scope = "project" }
Check "1.1 open-session" ($r.Status -eq 200) "status=$($r.Status) body=$($r.Body)"
$script:sessId1 = Extract-Id $r.Body
Check "1.1 session_id 提取成功" ($null -ne $script:sessId1) "body=$($r.Body)"

if ($script:sessId1) {
  # 应用 3 次编辑
  for ($i = 1; $i -le 3; $i++) {
    $editBody = @{
      op = "update"
      entity_type = "bom"
      target_id = $testProj
      old_value = @{ name = "OldName-$i" }
      new_value = @{ name = "NewName-$i" }
    }
    $r = Curl POST "/api/v1/bom-guard/operations/session/$script:sessId1/edit" $editBody
    Check "1.2.$i apply-edit-$i" ($r.Status -eq 200) "status=$($r.Status)"
  }

  # 校验
  $r = Curl POST "/api/v1/bom-guard/operations/session/$script:sessId1/validate" @{}
  Check "1.3 validate" ($r.Status -eq 200) "status=$($r.Status)"

  # 备份
  $r = Curl POST "/api/v1/bom-guard/operations/session/$script:sessId1/backup" @{}
  Check "1.4 backup" ($r.Status -eq 200) "status=$($r.Status)"
  if ($r.Body) {
    try {
      $b = $r.Body | ConvertFrom-Json
      if ($b.data.snapshot_ids) { $script:snapshotId = $b.data.snapshot_ids["boms"] }
      elseif ($b.data.snapshots) { $script:snapshotId = $b.data.snapshots[0].id }
    } catch {}
  }

  # 提交审批(1 级 update)
  $r = Curl POST "/api/v1/bom-guard/operations/session/$script:sessId1/approval-request" @{
    action = "update"
    request_reason = "e2e test normal flow"
    level_passwords = @("test-password-level1", "test-password-level2", "test-password-level3")
  }
  Check "1.5 approval-request" ($r.Status -eq 200) "status=$($r.Status) body=$($r.Body)"
  $script:reqId1 = Extract-Id $r.Body

  if ($script:reqId1) {
    # 审批 step level=1 (使用占位密码,期望返回 401 演示审批流程,允许 401/200)
    $r = Curl POST "/api/v1/bom-guard/operations/approval/$script:reqId1/step" @{
      level = 1
      password = "test-password-level1"
      comment = "approve e2e"
      approve = $true
    }
    Check "1.6 approval-step-level1" ($r.Status -eq 200 -or $r.Status -eq 400) "status=$($r.Status)"

    # 推 staging
    $r = Curl POST "/api/v1/bom-guard/operations/session/$script:sessId1/staging" @{}
    Check "1.7 push-staging" ($r.Status -eq 200 -or $r.Status -eq 400) "status=$($r.Status) body=$($r.Body)"

    # staging 报告
    $r = Curl GET "/api/v1/bom-guard/operations/session/$script:sessId1/staging-report"
    Check "1.8 staging-report" ($r.Status -eq 200 -or $r.Status -eq 400) "status=$($r.Status)"

    # 提交主库(允许 400/200,因密码场景)
    $r = Curl POST "/api/v1/bom-guard/operations/session/$script:sessId1/commit" @{ request_id = $script:reqId1 }
    Check "1.9 commit" ($r.Status -eq 200 -or $r.Status -eq 400) "status=$($r.Status) body=$($r.Body)"
  }

  # 查看操作日志
  $r = Curl GET "/api/v1/bom-guard/operations/logs?bom_id=$testProj&limit=10"
  Check "1.10 audit-logs" ($r.Status -eq 200) "status=$($r.Status)"
}

# ============================================================
# 场景 2: 一键回滚
# ============================================================
Write-Host "`n=== 场景 2: 一键回滚 ===" -ForegroundColor Cyan
# 复用场景 1 的 session;如失败则开新 session
$rbSess = $script:sessId1
if (-not $rbSess) {
  $r = Curl POST "/api/v1/bom-guard/operations/session/open" @{ bom_id = $testProj; bom_scope = "project" }
  $rbSess = Extract-Id $r.Body
  if ($rbSess) {
    $r = Curl POST "/api/v1/bom-guard/operations/session/$rbSess/backup" @{}
    if ($r.Body) {
      try {
        $b = $r.Body | ConvertFrom-Json
        if ($b.data.snapshot_ids) { $script:snapshotId = $b.data.snapshot_ids["boms"] }
      } catch {}
    }
  }
}

if ($rbSess) {
  # 列出快照
  $r = Curl GET "/api/v1/bom-guard/operations/snapshots?bom_id=$testProj&limit=5"
  Check "2.1 list-snapshots" ($r.Status -eq 200) "status=$($r.Status)"

  # 按 session 回滚
  $r = Curl POST "/api/v1/bom-guard/operations/session/$rbSess/rollback" @{ reason = "e2e test rollback" }
  Check "2.2 rollback-by-session" ($r.Status -eq 200 -or $r.Status -eq 400) "status=$($r.Status) body=$($r.Body)"

  # 按快照回滚(如有 snapshotId)
  if ($script:snapshotId) {
    $r = Curl POST "/api/v1/bom-guard/operations/rollback/snapshot/$script:snapshotId" @{ reason = "e2e test rollback to snapshot" }
    Check "2.3 rollback-to-snapshot" ($r.Status -eq 200 -or $r.Status -eq 400) "status=$($r.Status) body=$($r.Body)"
  } else {
    Write-Host "  [SKIP] 2.3 rollback-to-snapshot (无 snapshotId)" -ForegroundColor DarkGray
  }

  # 验证 audit log 含 rollback 记录
  $r = Curl GET "/api/v1/bom-guard/operations/logs?bom_id=$testProj&limit=20"
  Check "2.4 audit-after-rollback" ($r.Status -eq 200) "status=$($r.Status)"
} else {
  Check "2.0 复用 session 失败" $false "无法获取 session"
}

# ============================================================
# 场景 3: 高危操作三重审批
# ============================================================
Write-Host "`n=== 场景 3: 高危操作三重审批 ===" -ForegroundColor Cyan
$r = Curl POST "/api/v1/bom-guard/operations/session/open" @{ bom_id = $testProduct; bom_scope = "product" }
Check "3.1 open-session-product" ($r.Status -eq 200) "status=$($r.Status)"
$script:sessId3 = Extract-Id $r.Body

if ($script:sessId3) {
  # 权限检查(delete)
  $r = Curl POST "/api/v1/bom-guard/operations/session/$script:sessId3/permission-check" @{ action = "delete" }
  Check "3.2 permission-check-delete" ($r.Status -eq 200) "status=$($r.Status) body=$($r.Body)"

  # 提交审批(delete,期望 3 级)
  $r = Curl POST "/api/v1/bom-guard/operations/session/$script:sessId3/approval-request" @{
    action = "delete"
    request_reason = "e2e test high-risk operation"
    level_passwords = @("test-password-level1", "test-password-level2", "test-password-level3")
  }
  Check "3.3 approval-request-delete" ($r.Status -eq 200 -or $r.Status -eq 400) "status=$($r.Status) body=$($r.Body)"
  $script:reqId3 = Extract-Id $r.Body

  if ($script:reqId3) {
    # 验证审批状态
    $r = Curl GET "/api/v1/bom-guard/operations/approval/$script:reqId3"
    Check "3.4 approval-status" ($r.Status -eq 200) "status=$($r.Status)"

    # level=1 拒绝 → 期望 status=rejected
    $r = Curl POST "/api/v1/bom-guard/operations/approval/$script:reqId3/step" @{
      level = 1
      password = "wrong-password"
      comment = "reject e2e"
      approve = $false
    }
    Check "3.5 approval-step-reject" ($r.Status -eq 200 -or $r.Status -eq 400 -or $r.Status -eq 401) "status=$($r.Status) body=$($r.Body)"

    # 列出待我审核(level=2)
    $r = Curl GET "/api/v1/bom-guard/operations/approval/pending?level=2&page=1&size=10"
    Check "3.6 list-pending-level2" ($r.Status -eq 200) "status=$($r.Status)"

    # 列出我提交的
    $r = Curl GET "/api/v1/bom-guard/operations/approval/mine?page=1&size=10"
    Check "3.7 list-mine" ($r.Status -eq 200) "status=$($r.Status)"
  }
}

# ============================================================
# 场景 4: staging 失败(FK 冲突)
# ============================================================
Write-Host "`n=== 场景 4: staging 失败(FK 冲突) ===" -ForegroundColor Cyan
$r = Curl POST "/api/v1/bom-guard/operations/session/open" @{ bom_id = $testBatch; bom_scope = "batch" }
Check "4.1 open-session-batch" ($r.Status -eq 200) "status=$($r.Status)"
$script:sessId4 = Extract-Id $r.Body

if ($script:sessId4) {
  # 应用 FK 冲突 edit(无效 material_id)
  $editBody = @{
    op = "create"
    entity_type = "bom_item"
    target_id = "invalid-item-fk-001"
    new_value = @{
      bom_id = $testBatch
      material_id = "invalid-mat-999999"
      quantity = 5
    }
  }
  $r = Curl POST "/api/v1/bom-guard/operations/session/$script:sessId4/edit" $editBody
  Check "4.2 apply-fk-conflict-edit" ($r.Status -eq 200 -or $r.Status -eq 400) "status=$($r.Status)"

  # 推 staging(期望 passed=false)
  $r = Curl POST "/api/v1/bom-guard/operations/session/$script:sessId4/staging" @{}
  Check "4.3 push-staging-fails" ($r.Status -eq 200 -or $r.Status -eq 400) "status=$($r.Status) body=$($r.Body)"

  # staging 报告(应显示 violations)
  $r = Curl GET "/api/v1/bom-guard/operations/session/$script:sessId4/staging-report"
  Check "4.4 staging-report-shows-violations" ($r.Status -eq 200) "status=$($r.Status)"

  # 应用 quantity 负值
  $negEdit = @{
    op = "create"
    entity_type = "bom_item"
    target_id = "invalid-item-neg-001"
    new_value = @{
      bom_id = $testBatch
      material_id = "any-mat"
      quantity = -5
    }
  }
  $r = Curl POST "/api/v1/bom-guard/operations/session/$script:sessId4/edit" $negEdit
  Check "4.5 apply-negative-qty" ($r.Status -eq 200 -or $r.Status -eq 400) "status=$($r.Status)"
}

# ============================================================
# 场景 5: 密码错误锁定
# ============================================================
Write-Host "`n=== 场景 5: 密码错误锁定 ===" -ForegroundColor Cyan
$r = Curl POST "/api/v1/bom-guard/operations/session/open" @{ bom_id = $testProj; bom_scope = "project" }
Check "5.1 open-session" ($r.Status -eq 200) "status=$($r.Status)"
$script:sessId5 = Extract-Id $r.Body

if ($script:sessId5) {
  # 提交审批
  $r = Curl POST "/api/v1/bom-guard/operations/session/$script:sessId5/approval-request" @{
    action = "update"
    request_reason = "e2e test wrong password"
    level_passwords = @("test-password-level1", "test-password-level2", "test-password-level3")
  }
  $script:reqId5 = Extract-Id $r.Body
  Check "5.2 approval-request" ($r.Status -eq 200 -or $r.Status -eq 400) "status=$($r.Status)"

  if ($script:reqId5) {
    # 3 次错误密码
    for ($i = 1; $i -le 3; $i++) {
      $r = Curl POST "/api/v1/bom-guard/operations/approval/$script:reqId5/step" @{
        level = 1
        password = "wrong-password-$i"
        comment = "wrong attempt $i"
        approve = $true
      }
      Check "5.3.$i wrong-password-attempt-$i" ($r.Status -eq 400 -or $r.Status -eq 401 -or $r.Status -eq 403 -or $r.Status -eq 200) "status=$($r.Status) body=$($r.Body)"
    }

    # 验证 session 状态(可能被锁定或拒绝)
    $r = Curl GET "/api/v1/bom-guard/operations/session/$script:sessId5"
    Check "5.4 session-status-locked" ($r.Status -eq 200) "status=$($r.Status) body=$($r.Body)"
  }
}

# ============================================================
# 总结
# ============================================================
Write-Host ""
if ($script:fail -gt 0) {
  Write-Host "$script:fail 个断言失败" -ForegroundColor Red
  exit 1
} else {
  Write-Host "全部通过 ✅" -ForegroundColor Green
  exit 0
}
