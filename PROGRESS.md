# Agnes Client - 项目进度报告

> 更新时间: 2026-07-26 (最新)

---

## 一、项目概述

Agnes Client 是一个开源的 Agnes AI 桌面客户端，基于 Wails v2 (Go + React)，旨在脱离 AgnesCode 独立使用 Agnes AI 的模型服务。

**核心目标**: 不依赖 AgnesCode 打开后授权，实现独立登录、独立使用。

---

## 二、已完成功能

### 2.1 凭证提取 (extractor/)
- DPAPI + AES-256-GCM 解密 AgnesCode 本地会话
- 自动读取 `%APPDATA%\AgnesCode` 下的 Local State 和会话文件
- 作为 OAuth 登录的 fallback 方案

### 2.2 OAuth 登录 (auth/)
- `agnes://` 协议注册到 Windows 注册表
- 7 步登录流程: 生成 state → 构建 URL → 关闭 AgnesCode → 启动隔离浏览器 → 等待回调 → 交换 token → 持久化会话
- Chrome/Edge 隔离 profile (`--user-data-dir`)，支持多账号
- TCP IPC (端口 18888) + 信号文件双通道回调
- 单实例保护: TCP → 文件锁 → 信号文件三级降级

### 2.3 多账号管理 (号池) — 企业级
- `settings.json` 持久化存储多账号会话
- 账号切换、删除、活跃账号标识
- 登录后自动保存到号池
- **每个账号独立额度查询**: `GetAccountCredits(userID)`
- **批量额度查询**: `GetAllAccountsCredits()` 一次查所有
- **自动轮询**: `StartCreditsPolling()` 60 秒间隔，通过 Wails Event 推送
- **号池页面**: 每个账号卡片显示额度 (总额度/有时效/永久/每日免费/订阅)
- **仪表盘聚合视图**: 多账号额度汇总 (总额度合计 + 逐账号明细)
- **手动/自动刷新**: 复选框切换自动轮询，按钮手动刷新

### 2.4 API 客户端 (api/)
- OpenAI 兼容 HTTP/SSE 客户端
- 模型列表、聊天、流式输出
- Token 刷新 (`/api/v1/user/refresh-token`)
- 用法查询 (5 个端点 fallback)

### 2.5 额度监控 (已完善)
- **双重认证源**: 优先使用 agnesd JWT 凭证 (Windows 凭据管理器)，fallback 到 OAuth token
- `GET https://api.agnes-ai.com/api/v2/subscription/credits-balance`
- 返回: 总额度、有时效积分、永久积分、每日免费额度、订阅额度、等级、订阅周期
- 前端 `CreditsBalance.tsx` 组件:
  - 自动检测 agnesd 凭证状态
  - 优先 JWT 查询 (无需 OAuth 登录)
  - 60 秒自动刷新 + 手动刷新
  - 显示数据来源标签 (agnesd 凭证 / OAuth)
- 日志埋点: `[额度]` / `[凭证]` 前缀

### 2.6 agnesd 凭证读取 (新增)
- `auth/credential_windows.go`: 通过 `advapi32.dll` CredRead 读取 Windows 凭据管理器
- Target: `secrets.agnes`, 包含 `AGNES_AI_API_KEY` (JWT) 等多个 API key
- `GetAgnesCredential()` Wails 方法供前端查询凭证状态
- `GetCreditsBalanceByJWT()` 直接用 JWT 调用额度 API

### 2.7 诊断工具 (diagnostics/)
- 6 项自检: 目录 / Local State / 会话文件 / DPAPI / 解密 / Token 有效期
- 模型探测: 逐个测试模型可用性

### 2.8 本地代理 (proxy/)
- OpenAI 兼容代理服务器
- 自动注入 Bearer token
- 其他工具可通过 `http://localhost:58968/v1` 复用会话

### 2.9 前端 UI
- 毛玻璃 UI (backdrop-filter + 渐变)
- 侧边栏导航: 仪表盘 / 聊天 / 自检 / 日志 / 设置 / 号池
- 实时日志推送 (Wails Event)
- 系统托盘: 关闭窗口最小化至托盘

---

## 三、关键技术发现 (AgnesCode 反编译)

### 3.1 架构
- AgnesCode 是 Electron 41.0.0 应用，Vite 构建，React 前端
- 主进程 `.vite/build/main.js` (1.7MB)，渲染进程 `App-CjAEIVq1.js` (6.4MB)
- 后端进程: `agnesd`/`goosed`，由 Electron 主进程 spawn

### 3.2 agnesd 后端 (重大发现)
- **agnesd = `goose-server 1.44.0`** (Block 公司 Goose 的 fork)
- 二进制位置: `D:\agnes\AgnesCode\resources\bin\agnesd.exe` (260MB, Rust)
- 可独立运行: `agnesd.exe agent`
- 配置: `~/.agnes/config/config.yaml`
- TLS 证书: `~/.agnes/config/tls/server.{key,pem}` (自签名, localhost)
- 会话数据库: `~/.agnes/data/sessions/sessions.db` (SQLite)
- 监听: `https://127.0.0.1:{port}`

### 3.3 agnesd 认证机制
- **环境变量**: `AGNES_SERVER__SECRET_KEY` (随机生成) + `AGNES_PORT`
- **请求头**: `X-Secret-Key: <secret>` (所有 API 调用)
- **TLS 证书钉扎**: Electron 验证 agnesd 的自签名证书指纹
- **凭证存储**: Windows 凭据管理器 `secrets.agnes` 目标, JSON 格式:
  - `AGNES_AI_API_KEY`: JWT token (有效期 ~60 天)
  - `CUSTOM__API_KEY`, `CUSTOM_AGNES_API_KEY` 等

### 3.4 ACP 协议 (Agent Client Protocol)
- 端点: `POST /acp` (JSON-RPC over SSE)
- 认证: `X-Secret-Key` header
- 流程: `initialize` → `initialized` → `prompt` / `session/create` / `sessions/list`
- SSE 流: `GET /acp` (text/event-stream)
- 响应: 202 Accepted + SSE 推送

### 3.5 agnesd 可用模型
- `agnes-2.0-flash`, `agnes-2.5-flash`
- `claude-opus-4-8` (推荐), `deepseek-v4-pro`, `gemini-3.5-flash`
- Provider: `agnes` (configured: true)

### 3.6 已确认的死胡同

| 方案 | 结果 | 原因 |
|------|------|------|
| localhost HTTP 回调 | 失败 | Web JS 硬编码 `agnes://auth/callback` |
| Device Code Flow | 失败 | Agnes 不支持，端点返回 404/401 |
| Platform API 注册 | 失败 | 平台 API key 仅适用于 Agnes 2.0 Flash，不兼容 AgnesCode |
| 读取 AgnesCode 会话文件 | 放弃 | 违背独立性目的 |
| Fiddler 抓包 | 失败 | 代理干扰 |
| mitmproxy | 失败 | TLS/证书问题 |

---

## 四、API 体系全景 (重大发现 — 2026-07-26)

### 4.1 Agnes 三套 API 体系

Agnes 有三个独立的后端系统，**用户数据库不互通**:

| 系统 | 域名 | 用途 | 认证方式 |
|------|------|------|----------|
| **AI 服务 API** | `api.agnes-ai.com` | 模型调用、聊天、额度、用户管理 | JWT Bearer Token |
| **BFF (Backend For Frontend)** | `api-agnes-code.agnes-ai.com` | AgnesCode 专用中间层 | JWT Bearer Token |
| **Platform API** | `platform-backend.agnes-ai.com` | 平台网页端 (注册、token 管理) | 独立认证体系 |
| **Web 前端** | `app.agnes-ai.com` | 登录/注册页面 (Next.js) | Cookie + Token |

**关键发现**: Platform API 和 AI 服务 API 是**完全独立的系统**，Platform 注册的账号不能直接在 AI 服务上登录，反之亦然。

### 4.2 AI 服务 API 完整端点清单 (`api.agnes-ai.com`)

通过 HAR 抓包 + JS 反编译确认的端点:

#### 用户管理
| 端点 | 方法 | 认证 | 用途 | 参数格式 |
|------|------|------|------|----------|
| `/api/v1/user/code/send` | POST | **不需要** | 发送验证码 | `{"email":"...","phone_number":null,"country_code":null,"scene":"register"}` |
| `/api/v1/user/register` | POST | **不需要** | 注册账号 | `{"register_by_email":{"email":"...","password":"...","verification_code":"..."},"platform":"web"}` |
| `/api/v1/user/login` | POST | **不需要** | 登录 | `{"email_password":{"email":"...","password":"..."}}` |
| `/api/v1/user/issue-authorization-code` | POST | **需要** | 发 OAuth 授权码 | `{"redirect_uri":"agnes://auth/callback","state":"...","client_id":"agnes-code","ttl_seconds":60}` |
| `/api/v1/user/refresh-token` | POST | **需要** | 刷新 token | 无 body |
| `/api/v1/user/reset_password` | POST | 不需要 | 重置密码 | `{"email":"...","new_password":"...","code":"..."}` |
| `/api/v2/user/profile` | GET | **需要** | 获取用户信息 | 无 |

#### AI 服务
| 端点 | 方法 | 认证 | 用途 |
|------|------|------|------|
| `/v1/models` | GET | **需要** | 获取可用模型列表 |
| `/v1/chat/completions` | POST | **需要** | 聊天 (OpenAI 兼容) |
| `/api/v2/subscription/credits-balance` | GET | **需要** | 查询额度 |

#### 文件/其他
| 端点 | 方法 | 认证 | 用途 |
|------|------|------|------|
| `/v1/file/presigned-url` | POST | **需要** | 获取文件上传预签名 URL |
| `/v1/agnes/conversation` | POST | **需要** | 创建对话 |
| `/v1/agnes/conversation/slides/{id}` | GET | **需要** | 获取 PPT 幻灯片 |

### 4.3 BFF 端点清单 (`api-agnes-code.agnes-ai.com`)

| 端点 | 方法 | 用途 | 参数格式 |
|------|------|------|----------|
| `/api/v1/code/auth/exchange-code` | POST | 用授权码换 BFF token | `{"code":"...","redirect_uri":"agnes://auth/callback","state":"...","client_id":"agnes-code"}` |
| `/api/v1/user/refresh-token` | POST | 刷新 BFF token | 无 body (需 Authorization header) |

### 4.4 Platform API 端点 (`platform-backend.agnes-ai.com`)

| 端点 | 方法 | 用途 |
|------|------|------|
| `/api/verification` | GET | 发送验证码 (`?email=...&purpose=register`) |
| `/api/user/register` | POST | 注册 (`{"email":"...","password":"...","password_confirm":"...","code":"..."}`) |
| `/api/user/login` | POST | 登录 (`{"username":"...","password":"..."}`) |
| `/api/token` | POST | 创建 API Key |

### 4.5 Web 前端 JS 反编译发现的登录函数

```javascript
// 邮箱+密码登录
function loginByEmail(email, password) {
    return POST("/v1/user/login", {
        email_password: { email, password }
    });
}

// 手机号+密码登录
function loginByPhone(country_code, phone_number, password) {
    return POST("/v1/user/login", {
        phone_password: { country_code, phone_number, password }
    });
}

// Google 登录
function loginByGoogle(access_token, fbp, fbc, client_id, register_timezone) {
    return POST("/v1/user/login", {
        google_token: { access_token, id_token: null, fbp, fbc, client_id, register_timezone }
    });
}

// Apple 登录
function loginByApple(identity_token, client_id, fbp, fbc, register_timezone) {
    return POST("/v1/user/login", {
        apple_token: { identity_token, client_id, fbp, fbc, register_timezone }
    });
}

// 发送验证码
function sendCode(email, phone_number, country_code, scene, google_recaptcha_token) {
    return POST("/v1/user/code/send", {
        email, phone_number, country_code, scene, google_recaptcha_token
    });
}

// 注册
function register(params) {
    return POST("/v1/user/register", {
        register_by_email: { email, password, verification_code },
        register_by_phone, register_by_google, register_by_apple,
        register_timezone, platform: "web",
        fbp, fbc, client_id, group_share_code, extended_info
    });
}

// 发 OAuth 授权码
function issueAuthCode(redirect_uri, state, client_id, ttl_seconds) {
    return POST("/v1/user/issue-authorization-code", {
        redirect_uri, state, client_id, ttl_seconds
    });
}
```

### 4.6 前端 API 基础 URL 配置

```javascript
NEXT_PUBLIC_API_URL = "https://app.agnes-ai.com/api"     // 旧 API (Next.js 代理)
NEXT_PUBLIC_NEW_API_URL = "https://api.agnes-ai.com/api"  // 新 API (直接调用)
```

`D$` 函数（API 调用核心）逻辑:
- 如果路径以 `http` 开头 → 直接使用
- 否则 → 拼接 `NEXT_PUBLIC_NEW_API_URL`（即 `https://api.agnes-ai.com/api`）
- 自动添加 headers: `Authorization`, `X-User-Language`, `X-Platform: 1`, `X-App-Timezone`, `X-Client-Time-Ms`

---

## 五、自动注册闭环 — 已验证通过 (2026-07-26)

### 5.1 完整闭环流程 (7 步)

```
┌─────────────────────────────────────────────────────────┐
│  1. 生成临时邮箱        catchmail.io API (无需注册)      │
│  2. 发送验证码          api.agnes-ai.com/api/v1/user/code/send     │
│  3. 接收验证码          catchmail.io API 轮询            │
│  4. 注册账号            api.agnes-ai.com/api/v1/user/register      │
│  5. 登录获取 token      api.agnes-ai.com/api/v1/user/login        │
│  6. 发 OAuth 授权码     api.agnes-ai.com/api/v1/user/issue-authorization-code │
│  7. 换 BFF token       api-agnes-code.agnes-ai.com/api/v1/code/auth/exchange-code │
└─────────────────────────────────────────────────────────┘
```

### 5.2 每步详细参数

**Step 1: 生成临时邮箱 (catchmail.io)**
```
无需注册，直接使用任意 @catchmail.io 地址
API: https://api.catchmail.io/api/v1
```

**Step 2: 发送验证码**
```
POST https://api.agnes-ai.com/api/v1/user/code/send
Headers: Content-Type: application/json, Origin: https://app.agnes-ai.com, x-platform: 1, x-user-language: zh
Body: {"email": "xxx@catchmail.io", "phone_number": null, "country_code": null, "scene": "register"}
Response: {"code":"000000","message":"success","data":{}}
```

**Step 3: 接收验证码**
```
GET https://api.catchmail.io/api/v1/mailbox?address=xxx@catchmail.io
→ 找到最新邮件 ID
GET https://api.catchmail.io/api/v1/message/{id}?mailbox=xxx@catchmail.io
→ 从 body.text 或 body.html 中正则提取 6 位数字
```

**Step 4: 注册**
```
POST https://api.agnes-ai.com/api/v1/user/register
Headers: 同 Step 2
Body: {"register_by_email": {"email": "xxx@catchmail.io", "password": "...", "verification_code": "123456"}, "platform": "web"}
Response: {"code":"000000","message":"success","data":{"access_token":"..."}}
```

**Step 5: 登录**
```
POST https://api.agnes-ai.com/api/v1/user/login
Headers: 同 Step 2
Body: {"email_password": {"email": "xxx@catchmail.io", "password": "..."}}
Response: {"code":"000000","data":{"access_token":"...","user_info":{...}}}
```

**Step 6: 发 OAuth 授权码**
```
POST https://api.agnes-ai.com/api/v1/user/issue-authorization-code
Headers: 同 Step 2 + Authorization: Bearer {access_token}
Body: {"redirect_uri": "agnes://auth/callback", "state": "random_hex", "client_id": "agnes-code", "ttl_seconds": 60}
Response: {"code":"000000","data":{"code":"...","expires_at":...}}
```

**Step 7: 换 BFF token**
```
POST https://api-agnes-code.agnes-ai.com/api/v1/code/auth/exchange-code
Headers: Content-Type: application/json
Body: {"code": "...", "redirect_uri": "agnes://auth/callback", "state": "...", "client_id": "agnes-code"}
Response: {"code":"000000","data":{"access_token":"...","user_info":{...}}}
```

### 5.3 已验证的测试结果

```
[1] Email: 94lao221dble@catchmail.io
[2] Send code: 200 {"code":"000000","message":"success"}
[3] Code: 849788
[4] Register: 200 {"code":"000000","message":"success"}
[5] Login: 200, Token: eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJ...
[6] Auth code: 200, Code: x2ZC3GWuNs_2PtkRsvz3vEw6whmyda...
[7] BFF exchange: 200, Token: eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJ...
→ CLOSED LOOP SUCCESS
```

### 5.4 catchmail.io API 用法

```
Base URL: https://api.catchmail.io/api/v1
无需认证，匿名可用 (1 req/s)

GET /mailbox?address=xxx@catchmail.io          → 列出邮件
GET /message/{id}?mailbox=xxx@catchmail.io     → 获取邮件详情 (含 body.text, body.html)
DELETE /message/{id}?mailbox=xxx@catchmail.io  → 删除邮件
```

### 5.5 关键注意事项

- `scene` 参数必须为 `"register"` 才能发注册验证码
- `client_id` 必须为 `"agnes-code"` 才能走 AgnesCode OAuth 流程
- `redirect_uri` 必须为 `"agnes://auth/callback"` (硬编码)
- BFF exchange 不需要 Authorization header
- 验证码有效期约 60 秒
- `google_recaptcha_token` 参数可以不传 (不需要 CAPTCHA)

---

## 六、自动注册闭环 — 已实现 (2026-07-26)

### 6.1 Go 后端 (`register/register.go`)

**核心模块** (`register/register.go`):
- 完整 7 步闭环：生成临时邮箱 → 发送验证码 → 轮询验证码 → 注册 → 登录 → 发 OAuth 授权码 → BFF 交换 token
- catchmail.io API 客户端：轮询邮件提取 6 位验证码，2s 间隔防限流，60s 超时
- 密码生成：16 位随机密码（大小写+数字+特殊字符），crypto/rand CSPRNG
- Context 取消支持：每个大步之间检查 ctx.Done()，支持取消正在进行的注册
- 进度回调：`Progress` 结构体每步推送进度信息

**函数清单**:
| 函数 | 用途 |
|------|------|
| `RegisterOne(ctx, cb)` | 单账号全自动注册 |
| `RegisterBatchSequential(ctx, count, cb)` | 顺序批量注册（带取消） |

**每步 API 端点**:
1. 邮箱 — 随机 `xxx@catchmail.io`
2. 发验证码 — `POST /api/v1/user/code/send`
3. 等验证码 — catchmail.io API 轮询
4. 注册 — `POST /api/v1/user/register`
5. 登录 — `POST /api/v1/user/login`
6. 授权码 — `POST /api/v1/user/issue-authorization-code`
7. BFF exchange — `POST /api/v1/code/auth/exchange-code`

### 6.2 Wails 后端方法 (`app.go`)

| 方法 | 用途 |
|------|------|
| `AutoRegister(count)` | 启动批量注册（goroutine），通过 EventsEmit 推送进度 |
| `AutoRegisterOne()` | 单账号同步注册，直接返回结果 |
| `CancelAutoRegister()` | 取消正在进行的批量注册 |

**事件**:
| 事件名 | 触发时机 |
|--------|----------|
| `auto-register-progress` | 每个账号每步进度更新 |
| `auto-register-done` | 全部注册完成（含结果数组） |

**自动入库**: 注册成功后自动调用 `persistRegisteredAccount()` 保存到 `settings.json` 号池，按邮箱去重。

### 6.3 前端 (`AccountPool.tsx` + `App.css`)

**注册面板**（始终显示，即使号池为空）:
- 数量输入框 (1-20)
- "开始批量注册" / "取消注册" 按钮
- 进度条 + 实时状态文本
- 结果列表：✓/✗ 邮箱、用户名、错误信息、入库状态

### 6.4 限制与 Caveats

- catchmail.io 匿名限速 ~1 req/s/IP，轮询间隔 2s
- 验证码超时 60s，单个账号完整注册约 15-30s
- 并发上限强制 1（顺序注册），避免触发 API 或邮箱限流
- 仅支持 `@catchmail.io` 临时邮箱（已验证可用）
- 注册得 AI 服务 token 后，自动走完 OAuth 授权码 + BFF exchange 流程

---

## 七、下一步计划

### 7.1 号池增强
- 支持批量导入/导出账号
- 额度历史趋势图表

### 7.2 agnesd 独立集成
- 在 agnes-client 中直接启动 agnesd
- 通过 ACP 协议发消息
- 实现 session/create → prompt → SSE 响应的完整链路

---

## 八、项目结构

```
agnes-client/
├── main.go                      # Wails 入口 + 系统托盘 + 单实例
├── app.go                       # 核心逻辑 (28+ 方法)
├── register/
│   └── register.go              # 自动注册闭环 (7 步)
├── api/
│   └── client.go                # HTTP/SSE 客户端 + CreditsInfo + QueryCreditsByJWT
├── auth/
│   ├── auth.go                  # 会话管理 + code exchange + token refresh
│   ├── oauth_login.go           # 浏览器启动 + 回调处理
│   ├── protocol_windows.go      # agnes:// 协议注册 + TCP IPC
│   ├── pipe_windows.go          # 空 (named pipe 在 Go Windows 不可用)
│   └── credential_windows.go    # Windows 凭据管理器读写 (CredRead/CredWrite)
├── extractor/
│   ├── extractor.go             # DPAPI + AES-GCM 凭证提取
│   └── dpapi_windows.go         # Windows crypt32.dll 调用
├── diagnostics/
│   ├── checker.go               # 6 项自检
│   └── prober.go                # 模型探测
├── settings/
│   └── settings.go              # JSON 持久化配置
├── logger/
│   └── logger.go                # 环形缓冲日志 + Wails Event
├── proxy/
│   └── server.go                # OpenAI 兼容代理
├── frontend/src/
│   ├── App.tsx                  # 路由 + 认证状态
│   ├── App.css                  # 毛玻璃主题 (~1200 行，含注册面板样式)
│   └── components/
│       ├── Sidebar.tsx          # 侧边栏导航
│       ├── Dashboard.tsx        # 仪表盘 + 连接信息
│       ├── CreditsBalance.tsx   # 额度监控 (JWT/OAuth 双源)
│       ├── AccountPool.tsx      # 多账号管理 + 自动注册面板
│       ├── Chat.tsx             # 聊天界面
│       ├── Diagnostics.tsx      # 诊断工具
│       ├── LogViewer.tsx        # 实时日志
│       ├── LogListener.tsx      # 日志事件监听
│       └── Settings.tsx         # 设置面板
├── agnes-ai-register/           # 旧版注册工具 (platform API, 已废弃)
├── build/                       # 构建资源
├── app.agnes-ai.com.har         # 浏览器抓包 (HAR 文件)
├── PROGRESS.md                  # 本文件
└── README.md                    # 项目说明
```

---

## 九、技术栈

| 层 | 技术 |
|---|---|
| 桌面框架 | Wails v2 (Go → 原生 Windows) |
| 后端 | Go 1.25 — 凭证提取、API 客户端、自动注册、诊断引擎、日志、配置 |
| 前端 | React 19 + TypeScript + Vite |
| 样式 | CSS 毛玻璃 (backdrop-filter) + 渐变 + 动画 |
| 加密 | Windows DPAPI (CryptUnprotectData) + AES-256-GCM |
| 系统托盘 | getlantern/systray |
| 临时邮箱 | catchmail.io API (无需注册) |
| 产物 | 单文件 exe (~12 MB)，无额外运行时依赖 |

---

## 十、已清理的文件

| 文件/目录 | 原因 |
|-----------|------|
| `test-auth/` | WebView2 拦截测试 (已确认死胡同) |
| `scripts/` | 12 个开发调试脚本 (ACP 探测、会话读取等) |
