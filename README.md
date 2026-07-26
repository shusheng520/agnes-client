<div align="center">
  <img src="build/appicon.png" width="100" alt="Agnes Client">
  <h1>Agnes Client</h1>
  <p><strong>开源的 Agnes AI 第三方桌面客户端 — 多账号管理 · 自动注册 · 额度监控 · 本地代理</strong></p>
  <p>
    <img src="https://img.shields.io/badge/platform-Windows%20x64-blue?logo=windows" alt="Platform">
    <img src="https://img.shields.io/badge/Go-1.25-%2300ADD8?logo=go" alt="Go">
    <img src="https://img.shields.io/badge/React-19-61DAFB?logo=react" alt="React">
    <img src="https://img.shields.io/badge/build-Wails%20v2-%23DF0000?logo=wails" alt="Wails">
    <img src="https://img.shields.io/badge/license-MIT-green" alt="License">
    <img src="https://img.shields.io/badge/status-active-brightgreen" alt="Status">
  </p>
  <p>
    <a href="#-features">功能</a> •
    <a href="#-screenshots">截图</a> •
    <a href="#-quick-start">快速开始</a> •
    <a href="#-architecture">架构</a> •
    <a href="#-reverse-engineering">逆向工程</a> •
    <a href="#-building-from-source">编译</a> •
    <a href="#-faq">FAQ</a>
  </p>
</div>

---

## ✨ Features

### 🔐 认证 & 会话管理
| 功能 | 说明 |
|------|------|
| **OAuth 登录** | 浏览器完成授权 → 捕获 `agnes://` 协议回调 → 交换 JWT Token |
| **多账号号池** | 存储/切换/删除多个账号，每账号独立会话 |
| **会话持久化** | 加密 Token 保存至本地 JSON，重启不丢失 |
| **Token 自动刷新** | Access Token 过期自动通过 refresh-token 续期 |
| **AgnesCode 凭证提取** | DPAPI + AES-256-GCM 解密已有会话，零配置迁移 |

### 💬 AI 对话
| 功能 | 说明 |
|------|------|
| **多模型支持** | 自动拉取可用模型列表，支持会员专享模型 |
| **流式输出** | SSE 实时流式返回，逐 token 显示 |
| **多模态输入** | 支持粘贴/上传图片，自动转为 base64 多模态消息 |
| **对话历史** | 本地 JSON 持久化，支持重命名/置顶/删除/自动保存 |
| **模型选择器** | 向上弹出下拉列表，显示模型 ID + 描述 |

### 👥 多账号 & 自动切换
| 功能 | 说明 |
|------|------|
| **号池管理** | 列表查看所有账号，一键切换活跃账号 |
| **额度监控** | 实时查询每账号额度（总额/有时效/永久/每日免费/订阅） |
| **批量额度查询** | 60 秒自动轮询 + 手动刷新，Wails Event 推送更新 |
| **自动切换** | 当前账号额度低于阈值时自动轮换到下一个可用账号 |
| **额度趋势图** | SVG 折线图展示额度历史变化趋势 (localStorage) |

### 📦 自动注册
| 功能 | 说明 |
|------|------|
| **7 步注册流水线** | 创建临时邮箱 → 收验证码 → 注册 → 登录 → 授权 → 换 Token |
| **6 种邮箱提供商** | catchmail(免费) / duckmail / cloudflare / cloudmail / mailnest / yyds |
| **批量注册** | 支持批量顺序注册（避免频控），实时进度推送 |
| **自动入池** | 注册成功后自动保存到号池，立即可用 |

### 🔧 工具 & 诊断
| 功能 | 说明 |
|------|------|
| **6 项自检** | 检测 AgnesCode 目录 / Local State / 会话文件 / DPAPI / 解密 / Token 有效期 |
| **模型探测** | 逐个模型发测试请求，验证可用性 + 响应延迟 |
| **请求监控** | 按账号统计请求数/成功率/Token 消耗/响应时间/模型分布 |
| **实时日志** | 后端日志通过 Wails Event 实时推送到前端 |

### 🌐 本地代理
| 功能 | 说明 |
|------|------|
| **OpenAI 兼容** | 启动 `http://localhost:58968/v1`，自动注入 Bearer Token |
| **任意工具接入** | OpenCat / NextChat / Cursor 等配置代理地址即可复用会话 |
| **请求监控** | 代理请求自动计入监控统计 |

---

## 📸 Screenshots

> TODO: Add screenshots here
>
> ```
> [Dashboard]  [Chat]  [Account Pool]  [Monitor]
> ```

---

## 🚀 Quick Start

### 前置条件

**本客户端主要面向已拥有 Agnes AI 账号的用户。** 支持两种方式使用：

**方式 A — OAuth 登录（推荐）：**
1. 运行程序，点击左侧「登录」按钮
2. 浏览器自动打开 Agnes AI 登录页
3. 完成登录后自动跳回，即可使用

**方式 B — 自动注册（无账号用户）：**
1. 进入「注册」页面，选择邮箱提供商
2. 点击「开始注册」，自动完成账号创建
3. 注册成功后自动切换到新账号

### 下载

从 [Releases](https://github.com/wuyiliu391-hub/agnes-client/releases) 下载最新 `agnes-client.exe`，直接运行。

---

## 🏗 Architecture

```
┌─────────────────────────────────────────────────────────────────┐
│                    Agnes Client Architecture                      │
└─────────────────────────────────────────────────────────────────┘

┌────────────────────────────────────────────────────────────────────────┐
│  Desktop Shell (Wails v2)                                              │
│  ┌──────────────────────┐  ┌────────────────────────────────────────┐ │
│  │  WebView2 (React)    │  │  Go Backend (app.go)                   │ │
│  │                      │  │                                        │ │
│  │  ┌──────────┐        │  │  ┌──────────┐  ┌──────────┐           │ │
│  │  │ Sidebar  │        │  │  │ auth/    │  │ api/     │           │ │
│  │  │ (8 pages)│        │  │  │ Manager  │  │ Client   │           │ │
│  │  └──────────┘        │  │  └────┬─────┘  └────┬─────┘           │ │
│  │  ┌──────────┐        │  │       │              │                  │ │
│  │  │Dashboard │        │  │  ┌────▼─────┐  ┌────▼──────┐          │ │
│  │  │ Chat     │ ←── Wails ──→│ app.go   │  │ HTTP/SSE  │          │ │
│  │  │ Monitor  │   Bindings   │ (40+     │  │ Requests  │          │ │
│  │  │ Account  │  ────────→  │  methods) │  └────┬──────┘          │ │
│  │  │ Register │        │  │  └────┬─────┘       │                  │ │
│  │  │ Settings │        │  │       │              │                  │ │
│  │  │ Logs     │        │  │  ┌────▼─────┐  ┌────▼──────┐          │ │
│  │  │ Diag.    │        │  │  │ settings/ │  │ proxy/   │          │ │
│  │  └──────────┘        │  │  │ conv./    │  │ Server   │          │ │
│  │                      │  │  │ rotator/  │  │ :58968   │          │ │
│  │  Events API ←────────├──│──│ logger/   │  └────┬──────┘          │ │
│  │  (real-time push)    │  │  │ monitor/  │       │                  │ │
│  └──────────────────────┘  │  └──────────┘       │                  │ │
└────────────────────────────┼──────────────────────┼──────────────────┘
                             │                      │
                    ┌────────▼────────┐   ┌─────────▼──────────┐
                    │  BFF Server     │   │  AI API Server     │
                    │  api-agnes-code │   │  api.agnes-ai.com  │
                    │  .agnes-ai.com  │   │  /api/v1/...       │
                    │  Auth / User    │   │  Chat / Models     │
                    └─────────────────┘   └────────────────────┘
```

### Component Diagram

```
┌──────────────────────────────────────────────────────────────────────┐
│  app.go (Main Orchestrator)                                          │
│                                                                      │
│  ┌──────────┐  ┌──────────┐  ┌──────────┐  ┌───────────────────┐   │
│  │ Client   │  │ Auth Mgr │  │ Settings │  │ ConversationStore │   │
│  │ (api/)   │  │ (auth/)  │  │(settings/)│  │ (conversation/)    │   │
│  └────┬─────┘  └────┬─────┘  └────┬─────┘  └────────┬──────────┘   │
│       │             │             │                   │              │
│  ┌────▼─────┐  ┌────▼─────┐  ┌────▼─────┐  ┌────────▼──────────┐   │
│  │ Proxy   │  │ Rotator  │  │ Logger   │  │ Monitor           │   │
│  │ (proxy/)│  │(rotator/)│  │(logger/)  │  │ (monitor/)        │   │
│  └─────────┘  └──────────┘  └──────────┘  └───────────────────┘   │
│                                                                      │
│  ┌──────────┐  ┌──────────┐  ┌──────────────┐                      │
│  │ Checker  │  │ Prober   │  │ Extractor    │                      │
│  │(diag/)   │  │(diag/)   │  │(extractor/)  │                      │
│  └──────────┘  └──────────┘  └──────────────┘                      │
└──────────────────────────────────────────────────────────────────────┘
```

### Data Flow — Chat

```
User Input
    │
    ▼
Chat.tsx ───buildMessagesJson()───→ ChatStream(model, json, callback)
    │                                      │
    │                                      ▼
    │                              App.ChatStream()
    │                                      │
    │                                      ▼
    │                              api.Client.ChatStream()
    │                                      │
    │                                      ▼
    │                              POST {baseURL}/chat/completions
    │                                      │ (SSE stream)
    │                                      ▼
    │                              bufio.Scanner (data: prefix)
    │                                      │
    │                                      ▼
    │                              onChunk(content) ──→ setMessages() ──→ UI更新
    │                                      │
    │                                      ▼
    │                              SaveConversation() ──→ JSON file on disk
```

### Data Flow — OAuth Login

```
User clicks "Login"
    │
    ▼
App.StartLogin()
    │
    ├─ 1. Generate state
    ├─ 2. Build login URL (app.agnes-ai.com/login?client=agnes-code&...)
    ├─ 3. Kill AgnesCode process (prevent callback hijack)
    ├─ 4. Launch Chrome/Edge (isolated temp profile)
    │
    ▼
Browser opens → User logs in → Redirect to agnes://auth/callback?code=...
    │
    ▼
TCP IPC (port 18888) or Signal File (%TEMP%\agnes-oauth-callback.txt)
    │
    ▼
HandleCallbackURL() → Parse code + state
    │
    ▼
POST BFF /api/v1/code/auth/exchange-code → {access_token, user_info, ...}
    │
    ├─ Store session in auth.Manager
    ├─ Persist to settings.json
    ├─ Sync to rotator (for auto-switch)
    └─ Emit 'login-result' event → Frontend updates UI
```

### Data Flow — Auto Account Registration

```
Register.tsx → AutoRegister(count)
    │
    ▼
RegisterBatchSequential()
    │
    ├─ [1/7] provider.CreateEmail()     → temp email inbox
    ├─ [2/7] POST /v1/user/code/send    → send verification code
    ├─ [3/7] provider.WaitForCode()     → wait & extract 6-digit code
    ├─ [4/7] POST /v1/user/register     → create account
    ├─ [5/7] POST /v1/user/login        → get AI API JWT
    ├─ [6/7] POST /v1/user/issue-authorization-code → OAuth code
    ├─ [7/7] POST /api/v1/code/auth/exchange-code   → BFF token
    │
    ▼
persistRegisteredAccount() → settings.json → syncRotator()
    │
    ▼
Emit 'auto-register-progress' (per step) → 'auto-register-done' (complete)
```

---

## 🛠 Technology Stack

| Layer | Technology |
|-------|-----------|
| **Desktop Framework** | [Wails v2.13.0](https://wails.io) — Go backend + WebView2 frontend |
| **Backend Language** | Go 1.25 |
| **Frontend** | React 19.1.0 + TypeScript 5.6.3 |
| **Build Tool** | Vite 7.0.0 |
| **Styling** | Pure CSS Glassmorphism (2372 lines, no UI library) |
| **IPC** | Wails Bindings (`window.go.main.App.*`) + Events API |
| **System Tray** | [getlantern/systray](https://github.com/getlantern/systray) |
| **Single Instance** | TCP port 18888 + signal file fallback |
| **Encryption** | Windows DPAPI (`crypt32.dll`) + AES-256-GCM |
| **Protocol** | `agnes://` custom scheme registration (Windows Registry) |

### Go Dependencies

| Package | Purpose |
|---------|---------|
| `github.com/wailsapp/wails/v2` | Desktop application framework |
| `github.com/getlantern/systray` | System tray icon & menu |
| `golang.org/x/sys` | Windows system calls (DPAPI, registry) |
| Standard library only | HTTP client, JSON, crypto, net |

The Go backend uses **zero third-party HTTP/API libraries** — all API calls use `net/http` with `bufio.Scanner` for SSE streaming. The frontend uses **zero third-party UI libraries** — all components are hand-built.

---

## 📁 Project Structure

```
agnes-client/
│
├── main.go                      # Entry point: system tray, single-instance IPC
├── app.go                       # Wails binding layer (40+ exported methods)
├── go.mod / go.sum              # Go module dependencies
├── wails.json                   # Wails build configuration
│
├── api/                         # HTTP/SSE API client
│   └── client.go                #   OpenAI-compatible chat, models, credits endpoints
│
├── auth/                        # Authentication subsystem
│   ├── auth.go                  #   Session management, code exchange, token refresh
│   ├── oauth_login.go           #   OAuth flow orchestrator
│   ├── protocol_windows.go      #   agnes:// protocol, TCP IPC, signal files
│   ├── credential_windows.go    #   Windows Credential Manager (secrets.agnes)
│   └── pipe_windows.go          #   (placeholder) named pipe IPC
│
├── conversation/                # Chat history persistence
│   └── store.go                 #   JSON file-based CRUD: create, list, save, rename, pin, delete
│
├── diagnostics/                 # Health checks
│   ├── checker.go               #   6-item diagnostic suite
│   └── prober.go                #   Model availability probing
│
├── extractor/                   # AgnesCode session extraction (reverse engineering)
│   ├── extractor.go             #   DPAPI + AES-256-GCM decryption
│   └── dpapi_windows.go         #   CryptUnprotectData syscall
│
├── logger/                      # Logging subsystem
│   └── logger.go                #   Ring buffer logger with Wails event push
│
├── monitor/                     # Request metrics
│   └── monitor.go               #   Per-account aggregation: count, tokens, latency, success rate
│
├── proxy/                       # Local HTTP reverse proxy
│   └── server.go                #   /v1/* → BFF with auth injection
│
├── register/                    # Auto account registration
│   ├── register.go              #   7-step registration pipeline
│   └── email/                   #   Temp email providers (6 implementations)
│       ├── provider.go          #     Provider interface
│       ├── common.go            #     Shared utilities
│       ├── catchmail.go         #     Catchmail.io (free)
│       ├── yyds.go              #     YYDS API (paid)
│       ├── mailnest.go          #     MailNest.top
│       ├── cloudmail.go         #     Self-hosted CloudMail
│       ├── cloudflare.go        #     Cloudflare Worker
│       └── duckmail.go          #     DuckMail.sbs / Mail.tm compatible
│
├── rotator/                     # Account rotation engine
│   └── rotator.go               #   Circular queue + threshold-based auto-switch
│
├── settings/                    # Persistent configuration
│   └── settings.go              #   %APPDATA%\AgnesClient\settings.json
│
└── frontend/                    # React TypeScript frontend
    └── src/
        ├── App.tsx              #   State-driven router + auth state + ErrorBoundary
        ├── App.css              #   Glassmorphism design system (2372 lines)
        ├── main.tsx             #   React entry point
        └── components/
            ├── Sidebar.tsx      #   8-item navigation sidebar
            ├── Dashboard.tsx    #   Home dashboard with hero, stats, credits
            ├── Chat.tsx         #   Full chat UI with conversation sidebar
            ├── AccountPool.tsx  #   Multi-account pool with charts & auto-switch config
            ├── Monitor.tsx      #   Request monitoring table
            ├── Diagnostics.tsx  #   Health checks + model probing
            ├── Settings.tsx     #   Application settings
            ├── Register.tsx     #   Auto-registration panel
            ├── LogViewer.tsx    #   Log viewer with filter & search
            ├── LogListener.tsx  #   invisible real-time log event listener
            └── CreditsBalance.tsx # Credit balance overview component
```

---

## 🔐 Reverse Engineering

This project contains significant reverse engineering work on the AgnesCode (Electron) desktop application. Key findings are documented in:

- **[docs/REVERSE_ENGINEERING.md](docs/REVERSE_ENGINEERING.md)** — Full reverse engineering report
- **[docs/ARCHITECTURE.md](docs/ARCHITECTURE.md)** — Detailed technical architecture

### Summary of Discoveries

<details>
<summary><b>Click to expand</b></summary>

| Discovery | Detail |
|-----------|--------|
| **Framework** | Electron 41.0.0, Vite build, React frontend |
| **Backend Process** | `agnesd.exe` — 260MB Rust binary (Goose server 1.44.0 fork) |
| **Session Encryption** | DPAPI-encrypted AES-256-GCM key in `Local State` file |
| **Session File** | `code-auth-session.v1` at `%APPDATA%\AgnesCode\` |
| **Windows Credential** | `secrets.agnes` in Credential Manager with `AGNES_AI_API_KEY` JWT |
| **API Architecture** | Dual: BFF (`api-agnes-code.agnes-ai.com`) + AI API (`api.agnes-ai.com/api`) |
| **Auth Flow** | OAuth2 with `agnes://` custom protocol callback |
| **Model Endpoint** | OpenAI-compatible `/v1/models` and `/v1/chat/completions` |

</details>

---

## 🔨 Building from Source

### Prerequisites

| Tool | Minimum Version | Install |
|------|----------------|---------|
| Go | 1.21+ | [go.dev](https://go.dev/dl/) |
| Node.js | 18+ | [nodejs.org](https://nodejs.org/) |
| Wails CLI | v2 | `go install github.com/wailsapp/wails/v2/cmd/wails@latest` |

### Build Steps

```bash
# Clone
git clone https://github.com/wuyiliu391-hub/agnes-client.git
cd agnes-client

# Install frontend dependencies
cd frontend
npm install
cd ..

# Build (production)
wails build

# Output
# ./build/bin/agnes-client.exe  (~12 MB standalone)
```

### Development

```bash
# Hot-reload development mode
wails dev

# This starts the Go backend + Vite dev server + WebView2
# Frontend changes hot-reload automatically
# Go backend changes trigger rebuild
```

### Build Options

```bash
# Build with debug console (useful for troubleshooting)
wails build -debug

# Build without compression (faster build)
wails build -compress false

# Build with obfuscation
wails build -obfuscate
```

---

## 💡 FAQ

<details>
<summary><b>Q: 提示 "未登录" 怎么办？</b></summary>

点击左侧「登录」按钮，浏览器会打开 Agnes AI 登录页。完成登录后自动跳回。如果浏览器未自动打开，检查默认浏览器设置或防火墙。
</details>

<details>
<summary><b>Q: 如何查看 API Key？</b></summary>

在仪表盘或设置页可看到 API URL 和 API Key（已脱敏），点击复制按钮即可。
</details>

<details>
<summary><b>Q: 如何用第三方工具接入本地代理？</b></summary>

启用设置页的「本地代理」，然后在 OpenAI 兼容客户端中配置：
- API Base URL: `http://localhost:58968/v1`
- API Key: 任意值（代理自动注入真实 Token）
</details>

<details>
<summary><b>Q: 如何切换账号？</b></summary>

进入「号池」页面，点击目标账号的「切换」按钮。当前对话会自动保存。
</details>

<details>
<summary><b>Q: 自动注册的邮箱能用多久？</b></summary>

取决于所使用的邮箱提供商。catchmail.io 免费邮箱通常保持几小时到几天。付费服务（mailnest/yyds）提供更长的有效期。
</details>

<details>
<summary><b>Q: 对话历史存在哪里？</b></summary>

`%APPDATA%\AgnesClient\conversations\` 目录，每个对话一个 JSON 文件。
</details>

---

## 🤝 Contributing

Contributions are welcome! Please see [CONTRIBUTING.md](CONTRIBUTING.md) for guidelines.

### Quick Start for Contributors

1. Fork the repository
2. Create a feature branch (`git checkout -b feature/amazing-feature`)
3. Make changes
4. Build and test (`wails build`)
5. Commit (`git commit -m 'Add amazing feature'`)
6. Push (`git push origin feature/amazing-feature`)
7. Open a Pull Request

---

## 📄 License

This project is licensed under the MIT License — see [LICENSE](LICENSE) for details.

---

## ⚠️ Disclaimer

This project is for **educational and research purposes**. It is an independent third-party client for the Agnes AI platform, not affiliated with or endorsed by Agnes AI. Users are responsible for compliance with Agnes AI's terms of service.

The reverse engineering conducted in this project was performed solely to achieve interoperability with the Agnes AI API service, and does not include any proprietary AgnesCode source code.
