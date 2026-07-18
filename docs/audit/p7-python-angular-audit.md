# P7 Python 后端 + Angular 前端安全审计报告

- 审计日期：2026-07-05
- 审计范围：`backend-python/`、`devops-system/`、`frontend-angular/`
- 审计方式：只读静态分析（Grep + Read，无运行时验证）
- 审计员：安全审计 Agent

---

## 总览

| 模块 | 技术栈 | 文件数 | 代码行数 | Critical | High | Medium | Low |
|------|--------|--------|----------|----------|------|--------|-----|
| backend-python | FastAPI + python-docx + openpyxl + xhtml2pdf + PyMuPDF + pytesseract | 6 .py | ~1,429 | 2 | 4 | 4 | 4 |
| devops-system | FastAPI + pydantic-settings + python-jose + bcrypt + psutil + Docker SDK | 21 .py | ~1,908 | 4 | 5 | 6 | 7 |
| frontend-angular | Angular 17.3 standalone + Material 17.3 + Reactive Forms | 7 .ts | ~384 | 0 | 0 | 0 | 6 |
| **合计** | — | **34** | **~3,721** | **6** | **9** | **10** | **17** |

> frontend-angular 当前为纯前端演示（无 HTTP 调用、无鉴权流），整体风险低；当与后端集成时风险会显著上升，需重新评估。

---

## 一、backend-python（FastAPI OCR / 多格式渲染服务）

### 1.1 模块概览

- 入口：两个独立 FastAPI 应用
  - `app/main.py`：OCR 提取 + HTML→PDF，端口 8083（`uvicorn ... reload=True`）
  - `app/server.py`：多格式渲染（pdf/docx/xlsx/html），端口 8001
- 渲染引擎链：weasyprint → xhtml2pdf → chromium（playwright/selenium 回退）
- HTML 解析：自实现 `_Html2Nodes`（基于 `html.parser`，跳过 `<script>/<style>`）
- 依赖：FastAPI 0.115.6、python-docx 1.1.2、xhtml2pdf 0.2.16、PyMuPDF 1.25.1、pytesseract 0.3.13（部分依赖未 pin）

### 1.2 安全风险

#### Critical

**C-1. CORS 通配 + 允许凭据（双重反模式）**
- 位置：`backend-python/app/main.py:18-24`、`backend-python/app/server.py:45-51`
- 代码：
  ```python
  app.add_middleware(
      CORSMiddleware,
      allow_origins=["*"],
      allow_credentials=True,
      ...
  )
  ```
- 风险：`allow_origins=["*"]` 与 `allow_credentials=True` 同时使用违反 CORS 规范。Starlette 在该组合下会回显请求 `Origin` 头作为 `Access-Control-Allow-Origin`，等同于「任意源 + 凭据」 — 任意第三方网站都可发起带凭据的跨域请求，导致 CSRF / 凭据盗用。
- 修复：明确列出可信源列表；若不需要跨域凭据，设 `allow_credentials=False`。

**C-2. 文件上传无大小 / 类型 / 内容校验**
- 位置：`backend-python/app/main.py:42-51`
- 代码：
  ```python
  @app.post("/api/v1/ocr/extract")
  async def ocr_extract(file: UploadFile = File(...)):
      content = await file.read()   # 全量读入内存
      ...
      result = extract_from_bytes(file.filename or "upload.bin", file.content_type or "", content)
  ```
- 风险：
  1. 无最大字节数限制 → 任意大文件全量加载至内存，OOM / DoS。
  2. 仅靠 `file.filename` 后缀判定格式（`ocr_extractor.py:20-38`），可上传任意 MIME/扩展名伪装文件。
  3. 上传内容直接喂给 `pytesseract.image_to_string`、`fitz.open(stream=content, filetype="pdf")`、`docx.Document(io.BytesIO(content))` — 这些库历史上均有针对畸形输入的 CVE，可导致解析器崩溃或 RCE。
- 修复：
  - 加入 `MAX_UPLOAD_BYTES`（如 10 MB），超过则 413。
  - 用 `python-magic` 检测真实 MIME，与白名单（`application/pdf`, `image/png` 等）匹配。
  - 对 PyMuPDF 调用启用 `fitz.TOOLS.mupdf_warnings()` 监控；考虑沙箱化解析。

#### High

**H-1. `/render?format=html` 端点回显用户 HTML（反射型 XSS sink）**
- 位置：`backend-python/app/server.py:203-210`
- 代码：
  ```python
  if fmt == "html":
      html = req.html or ""
      if options and options.theme:
          html = _pdf.inject_theme_css(html, _normalize_theme_dict(options.theme))
          if options.watermark:
              html = _pdf.add_watermark(html, text=options.watermark)
      return html.encode("utf-8")
  ```
- 风险：响应 `Content-Type: text/html; charset=utf-8`，`req.html` 由调用方完全控制，仅 watermark 文本被 `_html_escape`（`pdf_generator.py:176`），主 HTML 体原样返回。若攻击者诱导受害者访问该端点（如通过 `<iframe>`），可执行任意 JS。
- 修复：默认返回 `application/octet-stream` 强制下载；或对回显 HTML 进行 CSP 限制 + sanitize。

**H-2. 敏感异常信息泄露至客户端**
- 位置：`backend-python/app/main.py:62`、`backend-python/app/server.py:166,184,201`
- 代码（main.py:62）：`raise HTTPException(500, f"PDF 生成失败: {e}")`
- 风险：将 Python 异常对象直接字符串化回传，可能泄露文件路径、库版本、内部栈信息，便于攻击者侦察。
- 修复：对外只返回通用错误 + error_id，内部异常写入日志。

**H-3. 依赖未 pin + 无 lockfile**
- 位置：`backend-python/requirements.txt:5-6,10,12,18`
- 未 pin 项：`pydantic>=2.7.0`、`jinja2>=3.1.0`、`openpyxl>=3.1.2`、`Pillow>=11.1.0`
- 风险：`Pillow` 与 `jinja2` 历史上多次出现 CVE（如 Pillow 的 image parsing 漏洞、jinja2 沙箱逃逸）。不带 hash 的 `>=` 约束在供应链投毒下无法保证可重现构建。
- 修复：生成 `requirements.lock`（`pip-compile` 或 `uv pip compile`）并带 hash 校验。

**H-4. Chromium 渲染通道使用 `--no-sandbox`**
- 位置：`backend-python/app/pdf_generator.py:271-272`
- 代码：
  ```python
  opts.add_argument("--headless=new")
  opts.add_argument("--no-sandbox")
  ```
- 风险：渲染用户提交的 HTML 时禁用 Chromium 沙箱。若 HTML 中包含恶意内容（如利用 V8 / Blink 漏洞），可逃逸至主进程并拿到容器内权限。配合 docker socket 挂载场景可横向到宿主。
- 修复：在生产环境移除 `--no-sandbox`（仅在容器内以 root 运行时才需要该参数；应改为非 root user 运行 chrome）；或改用 headless shell + seccomp profile。

#### Medium

**M-1. 生产环境启用 `reload=True`**
- 位置：`backend-python/app/main.py:69`
- 风险：`uvicorn.run("app.main:app", host="0.0.0.0", port=port, reload=True)` — watchfiles 监控文件变化触发重启，攻击者若能写入文件（如上传目录被挂载回源）可触发不可控重启；同时性能与稳定性下降。
- 修复：通过环境变量控制（如 `DEV_MODE=1`），生产默认 False。

**M-2. 无速率限制**
- 位置：`/api/v1/ocr/extract`、`/api/v1/pdf/from-html`、`/render`
- 风险：单次 chromium 渲染消耗 300+ MB RAM，PDF 渲染耗时可达数秒。无 `slowapi` / 反向代理限流，单台机器易被打爆。
- 修复：引入 `slowapi` 或在 nginx 层加 `limit_req`。

**M-3. `_render_chromium` 写临时文件用 `file://` 加载**
- 位置：`backend-python/app/pdf_generator.py:274-279`
- 风险：用户 HTML 写入 `tempfile.NamedTemporaryFile`，再 `driver.get("file://" + tmp_path)`。若 HTML 含 `<link rel="stylesheet" href="file:///etc/passwd">` 等，chromium 在 `--allow-file-access-from-files` 默认关闭时仍可能泄露部分本地资源元信息。
- 修复：使用 `data:` URL 或 `page.set_content(html)`（playwright 路径已用此法，selenium 路径未用）。

**M-4. 自实现 HTML 解析器鲁棒性不足**
- 位置：`backend-python/app/docx_generator.py:37-108`（`_Html2Nodes`）
- 风险：手写 `html.parser` 子类对畸形 HTML 容错性差（`_skip` 计数器在嵌套 `<style>` 内可能错位），虽 `script/style` 被跳过，但解析结果用于生成 docx 二进制，不直接执行 JS — 风险有限。
- 修复：迁移至 `lxml.html` 或 `beautifulsoup4`，使用成熟解析器。

#### Low

**L-1. 默认绑定 `0.0.0.0`**
- 位置：`backend-python/app/main.py:69`、`backend-python/app/server.py:256`
- 风险：无任何鉴权层直接暴露公网。容器内可接受，直接暴露需配合反代 + ACL。

**L-2. `_build_filename` 过滤不够显式**
- 位置：`backend-python/app/server.py:138-143`
- 现状：`base = "".join(ch for ch in base if ch.isalnum() or ch in "-_ ")` — 实际上 OK（CRLF、`;` 均被剔除），但缺乏单元测试覆盖。建议补测。

**L-3. OCR `confidence` 写死固定值**
- 位置：`backend-python/app/ocr_extractor.py:111,120-138`
- 风险：`confidence` 0.75~0.95 全部硬编码，下游若据此做风险决策（如低于 0.8 触发人工复核）将失效。属质量问题。

**L-4. 无单元测试**
- `backend-python/` 下无 `tests/` 目录，关键路径（HTML→docx、HTML→PDF 通道选择）无回归保护。

### 1.3 代码质量问题

1. **两个 FastAPI app 共用 `app/` 包**（`main.py` 与 `server.py`）— 入口分散，建议拆为 `app/ocr_service/` 与 `app/render_service/`。
2. `_Html2Nodes._skip` 在遇到 `<style>` 内嵌 `<style>` 时计数会失准（HTML 规范不允许嵌套，但攻击者可构造）。
3. `pdf_generator.py:467` 中 `theme_hex.lstrip("#")[:6] or "9CA3AF"` 的 `or` 分支永不触发（`[:6]` 总返回 str），逻辑无害但具有误导性。
4. `xlsx_generator.py:224` 中 `numeric / max(total, 1)` — `total` 已经判 `> 0`，`max` 多余。
5. `ocr_extractor.py:96` 中 `lang="chi_sim+eng"` 硬编码，若容器内未安装 `chi_sim` traineddata 则抛异常且未捕获（仅 `extract_image` 外层有 try/except）。
6. `app/__init__.py` 为空文件，可删除。
7. `server.py:11-12` 导入 `Optional` 但 Python 3.10+ 已支持 `X | None`，建议统一风格。

### 1.4 修复建议（优先级）

1. 立即修复 CORS 配置（C-1）。
2. 立即加上传大小/类型校验（C-2）。
3. 1 周内引入 lockfile（H-3）。
4. 1 周内去除异常信息泄露（H-2），统一返回 `error_id` + 日志。
5. 1 周内移除 `--no-sandbox`（H-4）或改非 root 运行。
6. 2 周内补单元测试与限流（M-2、L-4）。

---

## 二、devops-system（DevOps 管理系统）

### 2.1 模块概览

- 后端：FastAPI + pydantic-settings + python-jose + bcrypt + psutil + Docker SDK
- 前端：单 HTML + 原生 JS（`web/frontend/templates/index.html` + `static/js/app.js` ~1800 行）
- 配置：YAML（`config/config.yaml`）+ 环境变量（`DEVOPS_` 前缀）+ Docker Compose
- 鉴权：JWT（HS256）+ bcrypt，单硬编码用户 `admin/admin123`
- 部署：`docker-compose.yml` 启动 `devops-web` + Prometheus + Grafana

### 2.2 安全风险

#### Critical

**C-1. 硬编码默认管理员弱口令 `admin/admin123`**
- 位置：
  - `devops-system/web/backend/app/core/security.py:20-28`（`get_password_hash("admin123")`）
  - `devops-system/web/frontend/templates/index.html:32`（`<input type="password" id="password" value="admin123" ...>` — 表单预填密码！）
  - `devops-system/start.sh:51`、`start.bat:48`、`start-web.bat:20`（脚本输出明文）
  - `devops-system/web/backend/tests/conftest.py:37`
- 风险：默认凭据公开于源码与前端模板，任何获取登录页的人可直接登录为 admin。无强制改密机制，无环境变量覆盖（`DEFAULT_USERS` 为模块级 dict，未从 DB/env 加载）。
- 修复：
  - 删除前端表单 `value="admin123"`。
  - `DEFAULT_USERS` 改为从 `DEVOPS_ADMIN_USERNAME` / `DEVOPS_ADMIN_PASSWORD_HASH` 环境变量加载；首次启动若未配置则**拒绝启动**并打印告警。
  - 脚本中不再 echo 默认密码。

**C-2. 硬编码弱 JWT secret**
- 位置：`devops-system/web/backend/app/core/config.py:30-32`
- 代码：
  ```python
  secret_key: str = Field(
      default="devops-secret-key-change-in-production-please-change-this-now",
      ...
  )
  ```
- 风险：默认 secret 公开。若运维未设置 `DEVOPS_SECURITY__SECRET_KEY`，攻击者可用此字符串签名任意 JWT（`sub=admin`、`type=access`），无需密码即获 admin 权限。等价于完全绕过鉴权。
- 修复：默认值改为 `None`，启动时若为 `None` 则拒绝启动；或自动生成一次性随机 secret 并打印警告（仅开发模式）。

**C-3. 部署 API 参数注入 → 任意命令执行**
- 位置：`devops-system/web/backend/app/services/deploy_service.py:196-218`、`devops-system/web/backend/app/api/deploy.py:9-13,32-36`
- 代码：
  ```python
  # deploy.py
  class DeployRequest(BaseModel):
      type: str = "full"
      branch: str = "main"          # 无任何校验
      services: Optional[List[str]] = None

  # deploy_service.py
  subprocess.run(["git", "pull", "origin", branch], cwd=self.project_root, ...)
  subprocess.run(["npm", "install"], cwd=vue_dir, ...)
  subprocess.run(["npm", "run", "build"], cwd=vue_dir, ...)
  subprocess.run(["go", "build", "-o", "bin/server", "./cmd/server"], cwd=go_dir, ...)
  ```
- 风险：虽使用 list 形式 `subprocess.run`（无 `shell=True`），但 `branch` 是从 API 任意可控字符串，未做白名单/正则校验。git 子命令接受 `--upload-pack=<cmd>` 等参数，攻击者构造 `branch="--upload-pack=/tmp/evil.sh"` 即可实现**参数注入 → 任意命令执行**（经典 git argument injection，CVE-2017-1000117 等同族）。仅需普通用户 token 即可触发（`trigger_deploy` 只校验 `get_current_user`，非 superuser）。
- 修复：
  - `branch` 字段加正则校验：`Field(pattern=r"^[A-Za-z0-9._/-]{1,100}$")`。
  - 在 subprocess 调用前用 `--` 分隔：`["git", "pull", "origin", "--", branch]`（git 支持 `--` 终止选项解析）。
  - 同理 `services` 列表若后续参与 subprocess，需白名单。

**C-4. 备份恢复 API 路径遍历 + tarfile.extractall 解压漏洞**
- 位置：`devops-system/web/backend/app/api/backup.py:10-13,44-56`、`devops-system/web/backend/app/services/deploy_service.py:123-160`
- 代码：
  ```python
  class RestoreRequest(BaseModel):
      backup_path: str          # 任意字符串

  # deploy_service.py
  def restore_backup(self, backup_path: str):
      backup_file = Path(backup_path)
      if not backup_file.exists():
          return {"success": False, "error": "备份文件不存在"}
      with tarfile.open(backup_file, "r:gz") as tar:
          tar.extractall(tmpdir)        # 无 filter
  ```
- 风险：
  1. `backup_path` 完全由请求体控制，无白名单 / 目录限制。攻击者（admin）可指定任意系统路径，触发 tarfile 解析，泄露文件存在性信息。
  2. `tarfile.extractall` 未指定 `filter="data"`（Python <3.12 默认无过滤），tar 包内含 `../../etc/cron.d/evil` 等条目可写入目标目录之外（Zip Slip 经典变体）。
  3. 即使限制为 admin，结合 C-1/C-2 链条可被远程攻击者拿到 admin 后利用此逻辑覆盖 `backend-go/bin/server` 实现持久化 RCE。
- 修复：
  - `backup_path` 必须位于 `self.backup_dir` 之内（用 `Path.resolve()` + `is_relative_to` 校验）。
  - Python 3.12+ 用 `tar.extractall(tmpdir, filter="data")`；3.11 及以下需手动校验每个成员路径不包含 `..` 且为相对路径。

#### High

**H-1. WebSocket 日志流无鉴权**
- 位置：`devops-system/web/backend/app/api/logs.py:88-106`
- 代码：
  ```python
  @router.websocket("/stream")
  async def websocket_log_stream(websocket: WebSocket):
      await websocket.accept()
      ...
      logs = services.logs.get_logs(limit=10)
      await websocket.send_json({"type": "logs", "data": logs, ...})
  ```
- 风险：未调用 `get_current_user` / token 校验。任意未认证客户端可连接 `ws://host/api/logs/stream` 持续拉取日志。日志中含部署 ID、内部错误、操作人等敏感信息。
- 修复：在 `accept` 前从 `websocket.query_params.token` 或子协议中校验 JWT，失败则 `close(code=4401)`。

**H-2. Docker Socket 挂载至容器**
- 位置：`devops-system/docker/docker-compose.yml:16`
- 代码：`- /var/run/docker.sock:/var/run/docker.sock:ro`
- 风险：即使 `:ro`，容器内进程仍可读取所有容器列表、环境变量（含 MYSQL_ROOT_PASSWORD 等）、网络配置；通过 `docker events` 监听宿主所有容器生命周期。若 `:ro` 在某些 dockerd 版本不生效或被绕过，等同宿主 root。
- 修复：
  - 不挂载 docker.sock；改用 `docker service` 远程 API + TLS 客户端证书。
  - 或使用 [socket-proxy](https://github.com/Tecnativa/docker-socket-proxy) 限制可调用 API 子集。

**H-3. Grafana 默认弱凭据 `admin/admin123`**
- 位置：`devops-system/docker/docker-compose.yml:62-63`
- 代码：
  ```yaml
  - GF_SECURITY_ADMIN_USER=admin
  - GF_SECURITY_ADMIN_PASSWORD=admin123
  ```
- 风险：Grafana 默认密码公开于仓库，部署后无人修改则可被任意登录，进而查看所有监控面板、配置数据源（可能含 DB 凭据）。
- 修复：从 `.env` 或 secrets 读取；首次启动强制改密。

**H-4. CORS 通配 + 允许凭据**
- 位置：`devops-system/web/backend/app/main.py:88-94`、`devops-system/web/backend/app/core/config.py:38-39`
- 代码：
  ```python
  cors_origins: List[str] = Field(default_factory=lambda: ["*"], ...)
  cors_allow_credentials: bool = Field(default=True, ...)
  ```
- 风险：与 backend-python C-1 同源问题；且本服务涉及部署/备份等高危操作，凭据盗用后果更严重。
- 修复：生产环境配置具体源列表（如 `["http://localhost:5173", "https://devops.internal"]`）。

**H-5. MySQL root 密码 `123456` 硬编码于配置**
- 位置：`devops-system/config/config.yaml:33`
- 代码：`health_check: "mysqladmin ping -h localhost -uroot -p123456"`
- 风险：MySQL root 口令以明文形式出现在 yaml 中。虽 pydantic-settings 实际不加载此 yaml（仅作「文档」），但配置文件随仓库分发，且可能被运维复制到生产。
- 修复：改为 `${MYSQL_ROOT_PASSWORD}` 占位或独立 secrets 文件；移除明文。

#### Medium

**M-1. Token 未校验 `type` claim，refresh 端点通过 query 传 token**
- 位置：`devops-system/web/backend/app/core/security.py:64-71`、`devops-system/web/backend/app/api/auth.py:58-82`
- 代码：
  ```python
  @router.post("/refresh", summary="刷新Token")
  async def refresh_token(refresh_token: str):    # 默认 query 参数
      username = decode_token(refresh_token)
      ...
  ```
- 风险：
  1. `decode_token` 仅取 `sub`，不区分 access/refresh — access token 可被用作 refresh，refresh token 可被用作 access，破坏令牌生命周期。
  2. `refresh_token: str` 在 FastAPI 中默认为 query 参数，会出现在 URL 中 — 被 nginx access log、浏览器历史、Referer 头记录，token 易泄露。
- 修复：`refresh_token` 改为请求体字段（Pydantic model）；`decode_token` 校验 `payload.get("type") == expected_type`。

**M-2. access_token 过期时间 24 小时 + 无吊销列表**
- 位置：`devops-system/web/backend/app/core/config.py:35`（`access_token_expire_minutes=1440`）
- 风险：被盗 token 24h 内无法吊销。无 refresh token rotation（C-1 中 `refresh_token` 端点签发新 refresh 时未失效旧的）。
- 修复：access token 缩短至 15~60 分钟；引入 Redis 维护黑名单；refresh token 旋转 + 复用检测。

**M-3. `delete_backup` 用 `glob(f"*{backup_id}*")` 可批量删除**
- 位置：`devops-system/web/backend/app/services/deploy_service.py:162-169`、`devops-system/web/backend/app/api/backup.py:59-66`
- 风险：`backup_id` 来自 URL path，未校验。若传入 `*`，`glob("**/*")` 行为下可能匹配整个 backup_dir 内全部文件并删除。仅 admin 可触发，但破坏性大。
- 修复：`backup_id` 限定为时间戳正则 `^\d{8}-\d{6}$`；按完整文件名匹配。

**M-4. 依赖未 pin + 引入未使用依赖**
- 位置：`devops-system/web/backend/requirements.txt`
- 全部 `>=` 约束，无 lockfile；`passlib[bcrypt]>=1.7.4` 已引入但 `security.py` 直接用 `bcrypt`，passlib 未使用 — 增加攻击面。
- 修复：补 lockfile；移除未用依赖。

**M-5. 监控循环在事件循环中调用同步阻塞函数**
- 位置：`devops-system/web/backend/app/main.py:42-50`、`devops-system/web/backend/app/services/monitor_service.py:21-73`
- 风险：`monitor_loop` 为 async 函数，但 `services.monitor.get_system_metrics()` 内调用 `psutil.cpu_percent(interval=1)` 阻塞 1 秒，期间整个事件循环停滞，所有 HTTP 请求被阻塞。属可用性问题，可被攻击者放大（在监控触发期间发送请求即感受到延迟）。
- 修复：用 `asyncio.to_thread(services.monitor.get_system_metrics)` 或 `run_in_executor`。

**M-6. 部署历史 `_history.append` 不在锁内**
- 位置：`devops-system/web/backend/app/services/deploy_service.py:228-236`
- 代码：
  ```python
  finally:
      self._history.append(self._current_deploy.copy())   # 在 _deploy_lock.release() 之前但未受锁保护读取
      ...
      self._deploy_lock.release()
  ```
- 风险：`_history` 列表被异步端点 `get_deploy_history` 读取（deploy.py:48），写读未同步，可能返回部分写入状态。多 worker 下问题更严重。
- 修复：用 `asyncio.Lock` 或 `threading.Lock` 保护 `_history` 读写；或改为 `asyncio.Queue` + 单写多读复制。

#### Low

**L-1. `config.yaml` 中的 `secret_key` 未被实际加载但仍随仓库分发**
- 位置：`devops-system/config/config.yaml:10`
- 风险：误导性配置（pydantic-settings 实际只读环境变量），可能被运维误以为是生效配置。

**L-2. `LogsService.get_log_files` 返回绝对路径**
- 位置：`devops-system/web/backend/app/services/logs_service.py:99-101`
- 风险：API 响应中包含服务器绝对路径（如 `/app/logs/devops-2026-07-05.log`），泄露部署目录结构。

**L-3. `LogsService.cleanup_old_logs` 返回值伪造**
- 位置：`devops-system/web/backend/app/services/logs_service.py:155-158`
- 代码：`"removed_entries": removed * 1000` — 硬编码倍数，与实际清理日志条数无关。误导监控/告警。

**L-4. `ProjectCreate.root_path` 默认 `../`**
- 位置：`devops-system/web/backend/app/api/projects.py:11-12`
- 风险：相对路径默认值，可能导致路径计算漂移。当前 `DockerService` 用 `PROJECT_ROOT` 而非 `root_path`，故影响有限；若未来扩展需注意。

**L-5. `MonitorService._alerts` 永不 resolve**
- 位置：`devops-system/web/backend/app/services/monitor_service.py:117`
- 代码：`self._alerts = [a for a in self._alerts if not a.get("resolved", False)][-100:]`
- 风险：`resolved` 字段从无任何代码设置为 True，过滤逻辑实际只保留最近 100 条 — 死代码，告警无法真正 resolve。

**L-6. `bcrypt_rounds` 配置项未被实际使用**
- 位置：`devops-system/web/backend/app/core/config.py:37`
- `security.py:10` 调用 `bcrypt.gensalt()` 未传 `rounds` 参数（默认 12）。配置项 `bcrypt_rounds` 形同虚设。

**L-7. `start.sh` / `start.bat` 脚本输出明文密码**
- 位置：`devops-system/start.sh:51`、`start.bat:48`、`start-web.bat:20`
- 风险：终端历史 / 日志中残留密码。

### 2.3 代码质量问题

1. **`ServiceContainer` 单例**（deps.py:36）— 模块级实例，无依赖注入支持，单测需 monkeypatch。
2. **`oauth2_scheme = OAuth2PasswordBearer(..., auto_error=False)`** + `get_current_user` 中又手动抛 401 — 双重错误处理，可简化。
3. **`_monitor_task` 全局变量**（main.py:39）— 测试与多 worker 不友好。
4. **`DeployService.deploy` 用 `threading.Thread`** 而非 `asyncio.create_task` — 与 FastAPI 异步模型不一致，状态共享需手动加锁。
5. **`config.yaml` 与 `Settings` 脱节** — yaml 是「文档」，pydantic-settings 读环境变量。两者易产生不一致。
6. **`web/frontend/static/js/app.js` 单文件 1800 行** — 无模块化，难维护。
7. **`monitor_service.py:117` 死代码**（见 L-5）。
8. **`deploy_service.py:218` 中 `subprocess.run(["go", "build", ...]` 未捕获 TimeoutExpired** — `go build` 卡死时部署线程泄漏（其他 subprocess.run 已加 timeout 但未捕获异常）。
9. **`logs.py:88` WebSocket 无 ping/keepalive** — 长连接断开检测延迟。
10. **`projects.py:9-29` Pydantic models 字段全部允许 `None`** — `ProjectUpdate` 全部可选，但缺 `model_config = ConfigDict(extra='forbid')`，可传任意字段。
11. **测试存在但未在 CI 中可见**（`web/backend/tests/` 有 4 个测试文件，但本仓库根未见 CI workflow 配置覆盖）。

### 2.4 修复建议（优先级）

1. **立即**（24h 内）：
   - 删除 `admin/admin123` 默认凭据，强制环境变量注入（C-1）。
   - 移除 JWT 弱默认 secret，启动时校验（C-2）。
   - `branch` 字段加正则 + `--` 分隔（C-3）。
   - `restore_backup` 路径校验 + `tar.extractall(filter="data")`（C-4）。
   - Grafana 密码从 secrets 读取（H-3）。
2. **1 周内**：
   - WebSocket 加鉴权（H-1）。
   - 移除 docker.sock 挂载或改 socket-proxy（H-2）。
   - 修复 CORS 配置（H-4）。
   - 移除 yaml 中 MySQL 明文密码（H-5）。
   - Token type 校验 + refresh 改 body（M-1）。
3. **2 周内**：
   - 依赖 lockfile（M-4）。
   - 监控循环改异步执行（M-5）。
   - 部署历史锁修复（M-6）。

---

## 三、frontend-angular（Angular 前端）

### 3.1 模块概览

- 框架：Angular 17.3.12 standalone components + Material 17.3.10
- 路由：3 个懒加载页面（`/`、`/workflow`、`/schema-form`）
- 表单：Reactive Forms + 模板驱动
- 状态：纯组件本地状态，无 HTTP 调用、无鉴权、无 token 存储
- 依赖：均使用 `^` / `~` 范围（无 lockfile）

### 3.2 安全风险

> 当前模块为纯前端演示，未与后端集成，**无 Critical / High / Medium 风险**。以下为 Low / 信息性问题，集成后需重新评估。

#### Low

**L-1. 路由无守卫（CanActivate / CanLoad / CanMatch）**
- 位置：`frontend-angular/src/app/app.routes.ts:3-13`
- 现状：所有路由公开，无 `canActivate`。
- 风险：当前无鉴权流，by design。**集成后必须**添加 `authGuard`（`CanActivateFn`）保护敏感路由，`CanMatch` 防止懒加载 chunk 被未授权用户拉取。

**L-2. 依赖版本范围宽松，无 package-lock.json**
- 位置：`frontend-angular/package.json:11-30`
- 现状：`@angular/core: ^17.3.12`、`zone.js: ~0.14.10`、`rxjs: ~7.8.1` 等。仓库根 `package-lock.json` 未在本模块下（推测使用根目录统一 lockfile）。
- 风险：依赖范围宽松 + Angular 17 已进入「过期」阶段（Angular 19 已发布），建议升级至最新 LTS。
- 修复：提交 lockfile；评估升级至 Angular 18/19 LTS。

**L-3. 无 CSP（Content-Security-Policy）**
- 位置：`frontend-angular/src/index.html:1-16`
- 现状：无 `<meta http-equiv="Content-Security-Policy">`，无 `nonce-` 配置。
- 风险：虽当前无 XSS sink（Angular 默认转义），缺乏纵深防御。
- 修复：在 `index.html` 加 CSP meta：`default-src 'self'; script-src 'self'; ...`；或通过 nginx 配置 CSP 响应头。

**L-4. 加载第三方 CDN 资源无 SRI**
- 位置：`frontend-angular/src/index.html:8-11`
- 代码：
  ```html
  <link rel="preconnect" href="https://fonts.googleapis.com" />
  <link href="https://fonts.googleapis.com/css2?family=Roboto..." rel="stylesheet" />
  <link href="https://fonts.googleapis.com/icon?family=Material+Icons" rel="stylesheet" />
  ```
- 风险：CDN 被劫持时可注入恶意 CSS / JS（CSS 中可触发 `url()` 外发请求）。无 SRI（`integrity="sha384-..."`）。
- 修复：自托管字体与图标；或加 SRI hash。

**L-5. `WorkflowConfigComponent.addNode()` 用 `Date.now()` 生成 ID**
- 位置：`frontend-angular/src/app/pages/workflow-config/workflow-config.component.ts:118-124`
- 代码：`id: \`n${Date.now()}\``
- 风险：快速连续点击可能产生重复 ID（同毫秒），导致 `track node.id` 异常。安全问题不大，质量问题。
- 修复：用 `crypto.randomUUID()` 或自增计数器。

**L-6. 工具栏外链 `http://localhost:3000` 硬编码**
- 位置：`frontend-angular/src/app/app.component.ts:18`
- 代码：`<a mat-button href="http://localhost:3000" target="_blank" rel="noreferrer">Vue 管理端</a>`
- 风险：URL 硬编码到组件模板，部署环境改变时失效。`rel="noreferrer"` 现代浏览器隐含 `noopener`，OK。
- 修复：改为环境配置注入（`environment.ts`）。

#### 信息性

- **无 `localStorage` / `sessionStorage` 使用**（已 Grep 确认）— 集成后 token 存储策略需明确：建议优先内存 + httpOnly cookie，避免 localStorage XSS 风险。
- **无 `bypassSecurityTrust` / `[innerHTML]` / `sanitize` 调用**（已 Grep 确认）— Angular 默认防护完整。
- **`proxy.conf.json` `secure: false`** — 开发代理至 HTTP 后端，OK。
- **`schema-form-demo` 用户输入仅通过 `{{ exportJson }}` / `{{ result }}` 插值显示** — Angular 自动转义，无 XSS。
- **与 Vue 端 API 契约对比** — 当前 Angular 不发任何 HTTP 请求，无契约可对比。集成时应引用 `frontend-vue` 的 API service 层做契约对齐。

### 3.3 代码质量问题

1. **`provideHttpClient()` 无拦截器配置**（app.config.ts:12）— 集成后需 `withInterceptors([authInterceptor, errorInterceptor])`。
2. **无单元测试**（无 `.spec.ts` 文件）— Angular CLI 默认生成 `.spec.ts`，本仓库被删除。
3. **内联 `styles: \`...\``** — 简单页面可接受，复杂页面应抽 `*.component.scss`。
4. **`models.ts` 同时导出 interface 与 const 演示数据** — 小型应用 OK，扩展时建议拆 `models/` 目录。
5. **`package.json` 无 `lint` 脚本** — 应添加 `ng lint` + ESLint 配置。
6. **`home.component.ts` 与 `app.component.ts` 无 lifecycle 钩子** — 静态模板 OK。
7. **`workflow-config.component.ts:113` `get exportJson()` 每次 CD 周期都重算 JSON.stringify** — 节点数大时性能下降，建议缓存。

### 3.4 修复建议（优先级）

1. **集成前必须**：补 `authGuard`（L-1）；补 `HttpClient` 拦截器；明确 token 存储策略。
2. **1 周内**：补 CSP（L-3）；评估 SRI 或自托管字体（L-4）。
3. **2 周内**：补 `.spec.ts` 单测；补 ESLint；补 `lint` 脚本。

---

## 四、跨模块共性问题

| 问题 | 涉及模块 | 严重度 |
|------|----------|--------|
| CORS `*` + `allow_credentials=True` | backend-python、devops-system | Critical |
| 依赖未 pin + 无 lockfile | backend-python、devops-system、frontend-angular | High |
| 无速率限制 | backend-python、devops-system | Medium |
| 异常信息直接回传客户端 | backend-python、devops-system（`general_exception_handler` 已处理但部分端点绕过） | High |
| 默认 0.0.0.0 绑定 + 无鉴权层 | backend-python | Medium |
| 硬编码弱凭据 | devops-system（admin/admin123、Grafana admin/admin123、MySQL root/123456） | Critical |
| 文件 / 路径操作无白名单 | devops-system（backup_path、backup_id） | Critical |
| subprocess 调用接受用户输入参数 | devops-system（git pull branch） | Critical |

## 五、附录

### 5.1 审计文件清单

**backend-python**（6 文件）：
- `D:\dev\manufacturing-base-trae\backend-python\app\main.py`
- `D:\dev\manufacturing-base-trae\backend-python\app\server.py`
- `D:\dev\manufacturing-base-trae\backend-python\app\docx_generator.py`
- `D:\dev\manufacturing-base-trae\backend-python\app\ocr_extractor.py`
- `D:\dev\manufacturing-base-trae\backend-python\app\xlsx_generator.py`
- `D:\dev\manufacturing-base-trae\backend-python\app\pdf_generator.py`
- `D:\dev\manufacturing-base-trae\backend-python\requirements.txt`
- `D:\dev\manufacturing-base-trae\backend-python\Dockerfile`

**devops-system**（关键文件）：
- `D:\dev\manufacturing-base-trae\devops-system\web\backend\app\main.py`
- `D:\dev\manufacturing-base-trae\devops-system\web\backend\app\core\security.py`
- `D:\dev\manufacturing-base-trae\devops-system\web\backend\app\core\config.py`
- `D:\dev\manufacturing-base-trae\devops-system\web\backend\app\api\auth.py`
- `D:\dev\manufacturing-base-trae\devops-system\web\backend\app\api\deploy.py`
- `D:\dev\manufacturing-base-trae\devops-system\web\backend\app\api\backup.py`
- `D:\dev\manufacturing-base-trae\devops-system\web\backend\app\api\deps.py`
- `D:\dev\manufacturing-base-trae\devops-system\web\backend\app\api\logs.py`
- `D:\dev\manufacturing-base-trae\devops-system\web\backend\app\api\monitor.py`
- `D:\dev\manufacturing-base-trae\devops-system\web\backend\app\api\projects.py`
- `D:\dev\manufacturing-base-trae\devops-system\web\backend\app\services\docker_service.py`
- `D:\dev\manufacturing-base-trae\devops-system\web\backend\app\services\deploy_service.py`
- `D:\dev\manufacturing-base-trae\devops-system\web\backend\app\services\logs_service.py`
- `D:\dev\manufacturing-base-trae\devops-system\web\backend\app\services\monitor_service.py`
- `D:\dev\manufacturing-base-trae\devops-system\web\backend\app\services\project_service.py`
- `D:\dev\manufacturing-base-trae\devops-system\web\backend\app\models\schemas.py`
- `D:\dev\manufacturing-base-trae\devops-system\web\backend\requirements.txt`
- `D:\dev\manufacturing-base-trae\devops-system\web\backend\Dockerfile`
- `D:\dev\manufacturing-base-trae\devops-system\config\config.yaml`
- `D:\dev\manufacturing-base-trae\devops-system\docker\docker-compose.yml`
- `D:\dev\manufacturing-base-trae\devops-system\start.sh`、`start.bat`、`start-web.bat`

**frontend-angular**（关键文件）：
- `D:\dev\manufacturing-base-trae\frontend-angular\src\app\app.component.ts`
- `D:\dev\manufacturing-base-trae\frontend-angular\src\app\app.routes.ts`
- `D:\dev\manufacturing-base-trae\frontend-angular\src\app\app.config.ts`
- `D:\dev\manufacturing-base-trae\frontend-angular\src\app\models.ts`
- `D:\dev\manufacturing-base-trae\frontend-angular\src\app\pages\home\home.component.ts`
- `D:\dev\manufacturing-base-trae\frontend-angular\src\app\pages\workflow-config\workflow-config.component.ts`
- `D:\dev\manufacturing-base-trae\frontend-angular\src\app\pages\schema-form-demo\schema-form-demo.component.ts`
- `D:\dev\manufacturing-base-trae\frontend-angular\src\index.html`
- `D:\dev\manufacturing-base-trae\frontend-angular\src\main.ts`
- `D:\dev\manufacturing-base-trae\frontend-angular\proxy.conf.json`
- `D:\dev\manufacturing-base-trae\frontend-angular\package.json`

### 5.2 风险计数汇总

| 模块 | Critical | High | Medium | Low | 合计 |
|------|----------|------|--------|-----|------|
| backend-python | 2 | 4 | 4 | 4 | 14 |
| devops-system | 4 | 5 | 6 | 7 | 22 |
| frontend-angular | 0 | 0 | 0 | 6 | 6 |
| **合计** | **6** | **9** | **10** | **17** | **42** |

### 5.3 修复路线图（建议）

**Sprint 0（立即，24~48h）** — 修复所有 Critical：
1. devops-system C-1：删除默认 admin/admin123，强制环境变量。
2. devops-system C-2：JWT secret 启动校验。
3. devops-system C-3：`branch` 参数白名单 + `--` 分隔。
4. devops-system C-4：备份路径校验 + tarfile filter。
5. backend-python C-1：CORS 配置修复。
6. backend-python C-2：上传大小/类型校验。
7. devops-system H-3/H-5：Grafana + MySQL 凭据从 secrets 读取。

**Sprint 1（1~2 周）** — 修复所有 High：
1. backend-python H-1~H-4：HTML 端点回显、异常泄露、lockfile、`--no-sandbox`。
2. devops-system H-1/H-2/H-4：WebSocket 鉴权、docker.sock、CORS。

**Sprint 2（2~4 周）** — 修复 Medium 与 Low：
1. 引入 lockfile（全部模块）。
2. 引入限流。
3. 修复 token type 校验、refresh token 旋转。
4. 补单元测试与 ESLint。

---

报告结束。
