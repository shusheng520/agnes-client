<div align="center">
  <img src="build/appicon.png" width="100" alt="Agnes Client">
  <h1><b>Agnes Client</b></h1>
  <p><b>开源的 Agnes AI 第三方桌面客户端</b> — 多账号管理 · 自动注册 · 额度监控 · 本地代理</p>
  <p>
    <img src="https://img.shields.io/badge/platform-Windows%20x64-blue?logo=windows" alt="平台">
    <img src="https://img.shields.io/badge/Go-1.25-%2300ADD8?logo=go" alt="Go版本">
    <img src="https://img.shields.io/badge/React-19-61DAFB?logo=react" alt="React版本">
    <img src="https://img.shields.io/badge/build-Wails%20v2-%23DF0000?logo=wails" alt="构建框架">
    <img src="https://img.shields.io/badge/license-MIT-green" alt="许可证">
  </p>
  <p>
    <a href="#-功能特性">功能特性</a> •
    <a href="#-快速开始">快速开始</a> •
    <a href="#-系统架构">系统架构</a> •
    <a href="#-逆向工程">逆向工程</a> •
    <a href="#-从源码编译">从源码编译</a> •
    <a href="#-常见问题">常见问题</a>
  </p>
</div>

---

## ✨ 功能特性

### 🔐 认证与会话管理

| 功能 | 说明 |
|------|------|
| **OAuth 登录** | 浏览器完成授权 → 捕获 `agnes://` 协议回调 → 交换 JWT Token |
| **多账号号池** | 存储 / 切换 / 删除多个账号，每个账号独立会话 |
| **会话持久化** | 加密 Token 保存至本地 JSON 文件，重启不丢失 |
| **Token 自动刷新** | Access Token 过期后自动通过 refresh-token 接口续期 |
| **AgnesCode 凭证提取** | DPAPI + AES-256-GCM 解密已有的 AgnesCode 会话，零配置迁移 |

### 💬 AI 对话

| 功能 | 说明 |
|------|------|
| **多模型支持** | 自动拉取可用模型列表，支持会员专享模型 |
| **流式输出** | SSE 实时流式返回，逐 token 显示 |
| **多模态输入** | 支持粘贴 / 上传图片，自动转为 base64 多模态消息 |
| **对话历史** | 本地 JSON 文件持久化，支持重命名 / 置顶 / 删除 / 自动保存 |
| **模型选择器** | 向上弹出下拉列表，显示模型 ID 和描述 |

### 👥 多账号与自动切换

| 功能 | 说明 |
|------|------|
| **号池管理** | 列表查看所有账号，一键切换活跃账号 |
| **额度监控** | 实时查询每个账号的额度（总额 / 有时效 / 永久 / 每日免费 / 订阅） |
| **批量额度查询** | 60 秒自动轮询 + 手动刷新，后端事件推送前端更新 |
| **自动切换** | 当前账号额度低于阈值时自动轮换到下一个可用账号 |
| **额度趋势图** | SVG 折线图展示额度历史变化趋势（localStorage 持久化） |

### 📦 自动注册

| 功能 | 说明 |
|------|------|
| **7 步注册流水线** | 创建临时邮箱 → 收验证码 → 注册 → 登录 → 授权 → 换 Token |
| **6 种邮箱提供商** | catchmail（免费）/ duckmail / cloudflare / cloudmail / mailnest / yyds |
| **批量注册** | 支持批量顺序注册（避免频率限制），实时进度推送 |
| **自动入池** | 注册成功后自动保存到号池，立即可用 |

### 🔧 工具与诊断

| 功能 | 说明 |
|------|------|
| **6 项自检** | 检测 AgnesCode 目录 / Local State / 会话文件 / DPAPI / 解密 / Token 有效期 |
| **模型探测** | 逐个模型发送测试请求，验证可用性和响应延迟 |
| **请求监控** | 按账号统计请求数 / 成功率 / Token 消耗 / 响应时间 / 模型分布 |
| **实时日志** | 后端日志通过 Wails 事件实时推送到前端 |

### 🌐 本地代理

| 功能 | 说明 |
|------|------|
| **OpenAI 兼容** | 启动 `http://localhost:58968/v1`，自动注入 Bearer Token |
| **任意工具接入** | OpenCat / NextChat / Cursor 等配置代理地址即可复用会话 |
| **请求监控** | 代理请求自动计入监控统计 |

---

## 🚀 快速开始

### 前置条件

本客户端主要面向已拥有 Agnes AI 账号的用户。支持以下两种方式使用：

**方式一 — OAuth 登录（推荐）：**

1. 运行程序，点击左侧导航栏的「登录」按钮
2. 浏览器自动打开 Agnes AI 登录页面
3. 完成登录后自动跳回客户端，即可使用

**方式二 — 自动注册（无账号用户）：**

1. 进入「注册」页面，选择邮箱提供商
2. 点击「开始注册」，自动完成账号创建
3. 注册成功后自动切换到新账号

### 下载安装

从 [Releases](https://github.com/wuyiliu391-hub/agnes-client/releases) 下载最新版本的 `agnes-client.exe`，直接运行即可。

---

## 🏗 系统架构

```
┌──────────────────────────────────────────────────────────────────┐
│                     Agnes Client 系统架构图                         │
└──────────────────────────────────────────────────────────────────┘

┌────────────────────────────────────────────────────────────────────────────┐
│  桌面壳层 (Wails v2)                                                       │
│  ┌────────────────────────┐  ┌──────────────────────────────────────────┐ │
│  │  WebView2 (React 前端) │  │  Go 后端 (app.go)                       │ │
│  │                        │  │                                          │ │
│  │  仪表盘  聊天  号池     │  │  ┌──────────┐  ┌──────────┐             │ │
│  │  监控    注册  诊断     │  │  │ auth/    │  │ api/     │             │ │
│  │  设置    日志          │  │  │ 认证管理  │  │ HTTP客户端│             │ │
│  │                        │  │  └────┬─────┘  └────┬─────┘             │ │
│  │  ┌─────────────────┐   │  │       │              │                    │ │
│  │  │ Wails Bindings  │───┼──┼───────┼──────────────┼────                │ │
│  │  │ (方法调用)       │   │  │  ┌────▼─────┐  ┌────▼──────┐            │ │
│  │  │ Wails Events    │◄──┼──┼──│ app.go   │  │ HTTP/SSE  │            │ │
│  │  │ (事件推送)       │   │  │  │(40+ 方法)│  │ 网络请求   │            │ │
│  │  └─────────────────┘   │  │  └────┬─────┘  └────┬──────┘            │ │
│  │                        │  │       │              │                    │ │
│  └────────────────────────┘  │  ┌────▼─────┐  ┌────▼──────┐            │ │
│                               │  │ settings/│  │ proxy/   │            │ │
│                               │  │ conv/    │  │ 本地代理  │            │ │
│                               │  │ rotator/ │  │ :58968   │            │ │
│                               │  │ logger/  │  └────┬──────┘            │ │
│                               │  │ monitor/ │       │                    │ │
│                               │  └──────────┘       │                    │ │
└───────────────────────────────┼──────────────────────┼────────────────────┘
                                │                      │
                       ┌────────▼────────┐   ┌─────────▼──────────┐
                       │  BFF 服务器     │   │  AI API 服务器     │
                       │  api-agnes-code │   │  api.agnes-ai.com  │
                       │  .agnes-ai.com  │   │  /api/v1/...       │
                       │  认证 / 用户     │   │  聊天 / 模型       │
                       └─────────────────┘   └────────────────────┘
```

### 聊天数据流

```
用户输入 → buildMessagesJson() → ChatStream(model, json, callback)
    │
    ▼
App.ChatStream()
    │
    ▼
api.Client.ChatStream()
    │
    ▼
POST {baseURL}/chat/completions  →  SSE 流式返回
    │
    ▼
bufio.Scanner 逐行解析 (data: 前缀)
    │
    ▼
onChunk(content) → setMessages() → UI 逐字更新
    │
    ▼
SaveConversation() → JSON 文件写入磁盘
```

### OAuth 登录流程

```
1. 生成随机 state 字符串
2. 构建 OAuth URL: app.agnes-ai.com/login?client=agnes-code&...
3. 杀掉 AgnesCode 进程（防止回调被拦截）
4. 启动隔离浏览器（Chrome/Edge 临时 profile）
5. 用户完成登录 → 重定向到 agnes://auth/callback?code=xxx
6. TCP IPC (端口 18888) 或信号文件接收回调
7. POST BFF /api/v1/code/auth/exchange-code → 换取 JWT Token
8. 持久化会话到 settings.json，同步到号池和轮换器
```

---

## 🛠 技术栈

| 层级 | 技术 |
|------|------|
| **桌面框架** | [Wails v2.13.0](https://wails.io) — Go 后端 + WebView2 前端 |
| **后端语言** | Go 1.25 |
| **前端框架** | React 19.1.0 + TypeScript 5.6.3 |
| **构建工具** | Vite 7.0.0 |
| **界面样式** | 纯 CSS 毛玻璃设计（2372 行，无 UI 库依赖） |
| **前后端通信** | Wails Bindings + Events API |
| **系统托盘** | [getlantern/systray](https://github.com/getlantern/systray) |
| **单实例锁** | TCP 端口 18888 + 信号文件降级 |
| **加密解密** | Windows DPAPI (crypt32.dll) + AES-256-GCM |
| **自定义协议** | `agnes://` 协议注册（Windows 注册表） |

---

## 📁 项目结构

```
agnes-client/
│
├── main.go                      # 入口：系统托盘、单实例锁、IPC
├── app.go                       # Wails 绑定层（40+ 个导出方法）
├── go.mod / go.sum              # Go 模块依赖
├── wails.json                   # Wails 构建配置
│
├── api/client.go                # HTTP/SSE 客户端（模型、聊天、额度）
├── auth/                        # 认证子系统
│   ├── auth.go                  #   会话管理、Code Exchange、Token 刷新
│   ├── oauth_login.go           #   OAuth 流程编排
│   ├── protocol_windows.go      #   agnes:// 协议注册、TCP IPC、信号文件
│   ├── credential_windows.go    #   Windows 凭据管理器（secrets.agnes）
│   └── pipe_windows.go          #   （占位）命名管道 IPC
│
├── conversation/store.go        # 对话历史持久化（JSON 文件 CRUD）
├── diagnostics/                 # 健康检查
│   ├── checker.go               #   6 项自检
│   └── prober.go                #   模型可用性探测
├── extractor/                   # AgnesCode 会话提取（逆向工程）
│   ├── extractor.go             #   DPAPI + AES-256-GCM 解密
│   └── dpapi_windows.go         #   CryptUnprotectData 系统调用
├── logger/logger.go             # 环形缓冲区日志 + Wails 事件推送
├── monitor/monitor.go           # 请求指标聚合（按账号统计）
├── proxy/server.go              # 本地 HTTP 反向代理
├── register/                    # 自动注册
│   ├── register.go              #   7 步注册流水线
│   └── email/                   #   6 种临时邮箱提供商实现
├── rotator/rotator.go           # 账号轮换引擎
├── settings/settings.go         # 持久化配置（%APPDATA%\AgnesClient\settings.json）
│
└── frontend/                    # React TypeScript 前端
    └── src/
        ├── App.tsx              #   状态驱动路由 + 认证状态 + ErrorBoundary
        ├── App.css              #   毛玻璃设计系统（2372 行）
        ├── main.tsx             #   React 入口
        └── components/
            ├── Sidebar.tsx      #   8 项导航侧边栏
            ├── Dashboard.tsx    #   仪表盘首页（欢迎、统计、额度）
            ├── Chat.tsx         #   聊天界面（对话列表 + 消息 + 模型选择）
            ├── AccountPool.tsx  #   号池管理（额度图表 + 自动切换配置）
            ├── Monitor.tsx      #   请求监控表格
            ├── Diagnostics.tsx  #   健康检查 + 模型探测
            ├── Settings.tsx     #   应用设置
            ├── Register.tsx     #   自动注册面板
            ├── LogViewer.tsx    #   日志查看器
            ├── LogListener.tsx  #   实时日志事件监听（无渲染）
            └── CreditsBalance.tsx # 额度概览组件
```

---

## 🔐 逆向工程

本项目包含对 AgnesCode（Electron 桌面应用）的逆向工程分析，主要发现：

| 发现项 | 详情 |
|--------|------|
| **框架** | Electron 41.0.0, Vite 构建, React 前端 |
| **后端进程** | `agnesd.exe` — 260MB Rust 二进制（Goose server 1.44.0 的 fork） |
| **会话加密** | DPAPI 加密的 AES-256-GCM 密钥，存储在 `Local State` 文件中 |
| **会话文件** | `code-auth-session.v1` 位于 `%APPDATA%\AgnesCode\` |
| **Windows 凭据** | 凭据管理器中 `secrets.agnes` 目标，包含 `AGNES_AI_API_KEY` JWT |
| **API 架构** | 双服务器：BFF（`api-agnes-code.agnes-ai.com`）+ AI API（`api.agnes-ai.com/api`） |
| **认证流程** | OAuth2 通过 `agnes://` 自定义协议回调 |
| **模型端点** | OpenAI 兼容的 `/v1/models` 和 `/v1/chat/completions` |

详细逆向分析报告见 [docs/REVERSE_ENGINEERING.md](docs/REVERSE_ENGINEERING.md)。

---

## 🔨 从源码编译

### 前置要求

| 工具 | 最低版本 | 安装方式 |
|------|---------|---------|
| Go | 1.21+ | [go.dev](https://go.dev/dl/) |
| Node.js | 18+ | [nodejs.org](https://nodejs.org/) |
| Wails CLI | v2 | `go install github.com/wailsapp/wails/v2/cmd/wails@latest` |

### 编译步骤

```bash
# 克隆仓库
git clone https://github.com/wuyiliu391-hub/agnes-client.git
cd agnes-client

# 安装前端依赖
cd frontend
npm install
cd ..

# 编译（生产模式）
wails build

# 产物位置
# ./build/bin/agnes-client.exe  （约 12 MB，单文件无额外依赖）
```

### 开发模式

```bash
# 热重载开发模式
wails dev

# 启动后：
# - Go 后端自动监听文件变更
# - Vite 开发服务器支持前端 HMR
# - WebView2 窗口自动打开
```

---

## ❓ 常见问题

<details>
<summary><b>提示「未登录」怎么办？</b></summary>

点击左侧导航栏的「登录」按钮，浏览器会自动打开 Agnes AI 登录页面。完成登录后会自动跳回客户端。如果浏览器未自动打开，请检查默认浏览器设置或防火墙。
</details>

<details>
<summary><b>如何查看 API Key？</b></summary>

在仪表盘或设置页面可以看到 API URL 和 API Key（已脱敏），点击复制按钮即可复制到剪贴板。
</details>

<details>
<summary><b>如何用第三方工具接入本地代理？</b></summary>

在设置页面启用「本地代理」，然后在 OpenAI 兼容的客户端中配置：
- API Base URL: `http://localhost:58968/v1`
- API Key: 任意值（代理会自动注入真实的 Token）
</details>

<details>
<summary><b>如何切换账号？</b></summary>

进入「号池」页面，点击目标账号的「切换」按钮即可。当前对话会自动保存。
</details>

<details>
<summary><b>自动注册的邮箱能用多久？</b></summary>

取决于所使用的邮箱提供商。catchmail.io 免费邮箱通常保持几小时到几天。付费服务（mailnest / yyds）提供更长的有效期。
</details>

<details>
<summary><b>对话历史存在哪里？</b></summary>

`%APPDATA%\AgnesClient\conversations\` 目录下，每个对话一个独立的 JSON 文件。
</details>

---

## 🤝 参与贡献

欢迎贡献！请阅读 [CONTRIBUTING.md](CONTRIBUTING.md) 了解参与指南。

快速开始：
1. Fork 本仓库
2. 创建特性分支（`git checkout -b feature/amazing-feature`）
3. 修改代码
4. 编译验证（`wails build`）
5. 提交（`git commit -m 'feat: 添加某个功能'`）
6. 推送（`git push origin feature/amazing-feature`）
7. 创建 Pull Request

---

## 📄 许可证

本项目基于 MIT 许可证开源 — 详见 [LICENSE](LICENSE) 文件。

---

## ⚠️ 免责声明

本项目仅用于**教育和研究目的**。它是 Agnes AI 平台的独立第三方客户端，与 Agnes AI 官方无关，也未获其认可。用户需自行遵守 Agnes AI 的服务条款。

本项目中实施的逆向工程仅用于实现与 Agnes AI API 服务的互操作性，不包含任何 AgnesCode 的专有源代码。
