# 架构文档

> Agnes Client — 系统架构设计与技术决策

---

## 目录

1. [系统概览](#1-系统概览)
2. [包架构](#2-包架构)
3. [认证流程](#3-认证流程)
4. [聊天数据流](#4-聊天数据流)
5. [自动注册流水线](#5-自动注册流水线)
6. [账号轮换引擎](#6-账号轮换引擎)
7. [本地代理设计](#7-本地代理设计)
8. [监控系统](#8-监控系统)
9. [对话历史](#9-对话历史)
10. [会话提取](#10-会话提取)
11. [配置与持久化](#11-配置与持久化)
12. [前端架构](#12-前端架构)
13. [IPC 与事件系统](#13-ipc-与事件系统)

---

## 1. 系统概览

### 1.1 高层架构

Agnes Client 是一个 **Wails v2** 桌面应用，通过 Windows WebView2 运行时将 **Go 后端**与 **React/TypeScript 前端** 连接在一起。Go 后端负责所有业务逻辑、HTTP 通信和系统级操作，前端负责用户界面。

```
┌────────────────────────────────────────────────────────────────────────────┐
│                          Agnes Client 进程                                   │
│                                                                              │
│  ┌──────────────────────────────┐  ┌──────────────────────────────────────┐ │
│  │      WebView2 运行时          │  │          Go 后端                     │ │
│  │         (Chromium)           │  │                                      │ │
│  │                              │  │  ┌────────────┐ ┌───────────────┐   │ │
│  │  ┌────────────────────┐      │  │  │  app.go    │ │  api/client   │   │ │
│  │  │  React 应用         │      │  │  │ (编排器)    │ │  (HTTP/SSE)   │   │ │
│  │  │                    │ ←──绑定──→  └────────────┘ └───────┬───────┘   │ │
│  │  │  状态驱动路由       │      │  │  ┌────────────┐         │           │ │
│  │  │  8 个页面组件      │      │  │  │  auth/     │    ┌────▼────┐     │ │
│  │  │                    │ 事件──→  │  │  settings/ │    │  代理   │     │ │
│  │  │  Wails 方法绑定    │      │  │  │  rotator/  │    │ :58968  │     │ │
│  │  │  Wails 事件 API    │      │  │  │  logger/   │    └─────────┘     │ │
│  │  └────────────────────┘      │  │  │  monitor/  │                    │ │
│  └──────────────────────────────┘  │  │  conv/     │                    │ │
│                                     │  │  diag/     │                    │ │
│                                     │  │  extract/  │                    │ │
│                                     │  └────────────┘                    │ │
│                                     └──────────────────────────────────────┘ │
└────────────────────────────────────────────────────────────────────────────┘
         │                                         │
         ▼                                         ▼
  ┌───────────────┐                       ┌─────────────────┐
  │  BFF 服务器   │                       │  AI API 服务器  │
  │  agnes-code.  │                       │  api.agnes-     │
  │  agnes-ai.com │                       │  ai.com/api     │
  │  (认证/用户)   │                       │  (聊天/模型)     │
  └───────────────┘                       └─────────────────┘
```

### 1.2 架构决策

| 决策 | 理由 |
|------|------|
| **选用 Wails 而非 Electron** | 单文件二进制（~12MB 对比 150MB+），更低内存占用，Go 在加密和系统调用方面性能更佳 |
| **不使用外部状态管理库** | 应用复杂度不足以引入 Redux/Zustand；属性传递完全够用 |
| **不使用外部 UI 库** | 独特的毛玻璃设计风格受限于组件库约束 |
| **状态驱动路由** | 只有 8 个页面，无需深层链接；switch 语句比 React Router 更简洁 |
| **Go 作为后端语言** | 原生 Windows API 访问（DPAPI、注册表、凭据管理器），优秀的加密库支持 |

---

## 2. 包架构

### 2.1 包依赖关系

```
main (app.go)
  │
  ├── api          → HTTP 客户端（模型、聊天、额度）
  ├── auth         → OAuth、会话、DPAPI 提取
  ├── settings     → 持久化 JSON 配置
  ├── conversation → 聊天历史 JSON 存储
  ├── logger       → 环形缓冲区日志
  ├── monitor      → 请求指标聚合
  ├── proxy        → 本地 HTTP 反向代理
  ├── rotator      → 账号轮换引擎
  ├── diagnostics  → 健康检查 + 模型探测
  ├── register     → 账号注册流水线
  │   └── email    → 临时邮箱提供商（6 种实现）
  └── extractor    → AgnesCode 会话解密
```

### 2.2 各包职责

| 包 | 职责 | 核心类型 | 依赖 |
|----|------|---------|------|
| `api` | 上游 API 的 HTTP 客户端 | `Client`, `ChatRequest`, `Model` | 标准库 |
| `auth` | 认证与会话管理 | `Manager`, `Session`, `OAuthLoginManager` | 标准库 |
| `settings` | 持久化配置存储 | `Manager`, `Settings`, `StoredSession` | 标准库 |
| `conversation` | 聊天历史 CRUD | `Store`, `Conversation`, `Message` | 标准库 |
| `logger` | 环形缓冲区日志 | `Logger`, `Entry` | 标准库 |
| `monitor` | 请求指标聚合 | `Monitor`, `Snapshot`, `Record` | 标准库 |
| `proxy` | 本地 HTTP 反向代理 | `Server` | 标准库 |
| `rotator` | 环形账号轮换 | `Rotator`, `Account`, `Status` | 标准库 |
| `diagnostics` | 健康检查和模型探测 | `Checker`, `Prober` | `api`, `extractor` |
| `register` | 自动账号注册 | `RegisterOne()`, `Result` | `email`, `api` |
| `register/email` | 临时邮箱提供商抽象 | `Provider` 接口 + 6 种实现 | 各个 HTTP API |
| `extractor` | DPAPI + AES-GCM 会话提取 | `AgnesExtractor`, `Session` | `crypt32.dll` |

---

## 3. 认证流程

### 3.1 OAuth 登录（7 步）

```
第 1 步：生成密码学安全的随机 state 字符串
第 2 步：构建 OAuth URL：
         https://app.agnes-ai.com/login
           ?client=agnes-code
           &redirect_uri=agnes://auth/callback
           &state=<随机state>
第 3 步：杀掉正在运行的 AgnesCode 进程（防止回调被拦截）
         → taskkill /F /IM AgnesCode.exe
第 4 步：在隔离浏览器中打开登录页面：
         → Chrome: --user-data-dir=%TEMP%\agnes-login-<随机> --no-first-run
         → Edge 作为降级方案
第 5 步：等待回调，通过两个通道接收：
         → TCP IPC（127.0.0.1:18888）— 主通道
         → 信号文件（%TEMP%\agnes-oauth-callback.txt）— 降级方案
第 6 步：交换授权码换取 Token：
         POST https://api-agnes-code.agnes-ai.com/api/v1/code/auth/exchange-code
         请求体：{ code, redirect_uri, state, client_id }
         响应：{ code: "000000", data: { access_token, user_info, bff_public_base_url } }
第 7 步：持久化会话：
         → 保存在 auth.Manager 中（内存）
         → 保存到 settings.json（磁盘）
         → 同步到 rotator（用于自动切换）
         → 触发 'login-result' 事件通知前端
```

### 3.2 Token 刷新

```
当 API 返回 401 或主动调用时：
  POST https://api-agnes-code.agnes-ai.com/api/v1/user/refresh-token
  请求头：Authorization: Bearer <当前token>
  响应：{ code: "000000", data: { access_token: "<新token>" } }
  
  → 更新 auth.Manager 中的会话
  → 更新 api.Client 的 Token
```

### 3.3 单实例保护

```
启动时：
  1. 尝试 TCP 连接 127.0.0.1:18888
     → 成功：发送回调 URL，退出进程
     → 失败：启动 TCP 服务端，继续执行
  2. 写入信号文件记录 PID
  3. 获取操作系统级文件锁
```

### 3.4 协议注册

```
Windows 注册表：
  HKCR\agnes
    URL Protocol = ""
    shell\open\command = "agnes-client.exe" "%1"
  
  应用启动时注册，确保 OAuth 回调被路由到此应用
```

---

## 4. 聊天数据流

### 4.1 完整时序

```
前端                              Go 后端                          API 服务器
   │                                   │                               │
   │  sendMessage()                    │                               │
   │  buildMessagesJson()              │                               │
   │                                   │                               │
   │  ChatStream(模型, JSON, 回调) ────→│                               │
   │                                   │  ensureClient()               │
   │                                   │  解析消息 JSON               │
   │                                   │                               │
   │                                   │  POST /chat/completions ──────→│
   │                                   │  (或 /v1/... /api/v1/...)    │
   │                                   │                               │
   │                                   │  ← SSE 流返回 ───────────────│
   │                                   │  data: {...}                  │
   │                                   │  data: {...}                  │
   │                                   │  data: [DONE]                 │
   │                                   │                               │
   │  回调 onChunk(内容) ──────────────│                               │
   │  setMessages() 更新正在输入状态    │                               │
   │                                   │                               │
   │  setMessages() 最终回复           │                               │
   │  SaveConversation() ────────────→│  持久化 JSON → 磁盘           │
```

### 4.2 多路径降级

聊天端点会尝试 2 个基地址 × 4 个路径 = 8 种组合：

| 顺序 | 基地址 | 路径 |
|------|--------|------|
| 1 | `https://api-agnes-code.agnes-ai.com`（BFF） | `/chat/completions` |
| 2 | ↑ | `/v1/chat/completions` |
| 3 | ↑ | `/api/v1/chat/completions` |
| 4 | ↑ | `/api/chat/completions` |
| 5 | `https://api.agnes-ai.com/api`（AI API） | `/chat/completions` |
| 6 | ↑ | `/v1/chat/completions` |
| 7 | ↑ | `/api/v1/chat/completions` |
| 8 | ↑ | `/api/chat/completions` |

### 4.3 SSE 流解析

```
响应格式：
  data: {"choices":[{"delta":{"content":"Hello"}}]}
  data: {"choices":[{"delta":{"content":" world"}}]}
  data: [DONE]

解析器：
  bufio.Scanner → 逐行读取
  跳过不含 "data: " 前缀的行
  去掉 "data: " 前缀
  遇到 "[DONE]" → 结束
  JSON 解析 Delta 字段 → 累加完整内容 → 每块调用回调
```

---

## 5. 自动注册流水线

### 5.1 7 步流程

```
┌─────────────────────────────────────────────────────────────────────┐
│                      注册流水线                                        │
│                                                                       │
│  ┌─────────┐  ┌─────────┐  ┌─────────┐  ┌─────────┐                 │
│  │ 第 1 步  │  │ 第 2 步  │  │ 第 3 步  │  │ 第 4 步  │                 │
│  │ 创建临时 │─→│ 发送验证  │─→│ 等待验证  │─→│ 注册账号  │                 │
│  │ 邮箱     │  │ 码      │  │ 码      │  │         │                 │
│  └─────────┘  └─────────┘  └─────────┘  └────┬─────┘                 │
│                                                │                      │
│  ┌─────────┐  ┌─────────┐  ┌─────────┐        │                      │
│  │ 第 7 步  │  │ 第 6 步  │  │ 第 5 步  │        │                      │
│  │ 交换 BFF │←─│ 签发授权  │←─│ 登录账号  │◄───────┘                      │
│  │ Token   │  │ 码      │  │         │                                │
│  └────┬────┘  └─────────┘  └─────────┘                                │
│       │                                                               │
│       ▼                                                               │
│  保存到 settings.json → 同步到 rotator → 通知前端                       │
└─────────────────────────────────────────────────────────────────────┘
```

### 5.2 使用的 API 端点

| 步骤 | 端点 | 方法 |
|------|------|------|
| 2 | `POST https://api.agnes-ai.com/api/v1/user/code/send` | JSON `{email, scene, client_id}` |
| 4 | `POST https://api.agnes-ai.com/api/v1/user/register` | JSON `{email, password, code, client_id}` |
| 5 | `POST https://api.agnes-ai.com/api/v1/user/login` | JSON `{email, password}` |
| 6 | `POST https://api.agnes-ai.com/api/v1/user/issue-authorization-code` | Bearer Token 认证 |
| 7 | `POST https://api-agnes-code.agnes-ai.com/api/v1/code/auth/exchange-code` | JSON `{code, ...}` |

### 5.3 邮箱提供商架构

```
Provider 接口：
  CreateEmail(ctx) → (email, token, error)
  WaitForCode(ctx, email, token, timeout) → (code, error)

实现列表：
  catchmail.io  → 免费，无需 API Key
  duckmail.sbs  → Mail.tm 兼容，可配置基地址
  cloudflare    → Cloudflare Worker，需 API Key 认证
  cloudmail     → 自托管，需管理员凭据
  mailnest.top  → 付费，Outlook 临时邮箱，需 API Key
  yyds.215.im   → 付费，需 API Key 或 JWT
```

---

## 6. 账号轮换引擎

### 6.1 概述

`rotator` 包管理一个账号的环形列表。当当前账号的额度低于可配置的阈值时，rotator 自动切换到下一个有足够额度的账号。

### 6.2 数据结构

```go
type Rotator struct {
    accounts  []Account    // 账号环形列表
    current   int          // 当前活跃账号索引
    threshold float64      // 额度阈值
    enabled   bool         // 自动切换开关
    exhausted bool         // 所有账号已检查完毕，无可用账号
}
```

### 6.3 轮换算法

```
AdvancePastThreshold(creditsMap):
  1. 从当前索引 + 1 开始（下一个账号）
  2. 按环形顺序遍历每个账号：
     余额 = creditsMap[账号.UserID]
     如果余额 > 阈值：
       → 切换到该账号
       → 重置 exhausted 标志
       → 返回该账号
  3. 如果没找到可用账号：
     → 设置 exhausted = true
     → 返回 nil（所有账号已耗尽）
```

### 6.4 自动切换流程

```
30 秒轮询循环：
  1. 查询所有账号的额度（GetAllAccountsCredits）
  2. 构建额度映射：{ userID: totalBalance }
  3. 获取当前账号余额
  4. 如果余额 <= 阈值：
     → rotator.AdvancePastThreshold(creditsMap)
     → 如果找到下一个账号：
       → 更新 auth.Manager 会话
       → 更新 api.Client
       → 更新代理凭据
       → 保存 activeUserID 到 settings
       → 触发 'auto-switch-event' 事件通知前端
```

---

## 7. 本地代理设计

### 7.1 用途

本地代理提供一个 OpenAI API 兼容的端点，其他工具（OpenCat、NextChat、Cursor 等）可以通过它使用会话。代理会自动注入当前会话的 Bearer Token，外部工具无需管理 Token。

### 7.2 请求流程

```
外部工具                          代理服务器                          上游服务器
     │                                │                                │
     │  POST /v1/chat/completions     │                                │
     │  请求头: Authorization: sk-xxx │                                │
     │  请求体: { model, messages } ──→│                                │
     │                                │  去掉 /v1 前缀                 │
     │                                │  → /chat/completions           │
     │                                │  替换 Authorization 请求头     │
     │                                │  → Bearer <真实token>          │
     │                                │                                │
     │                                │  POST /chat/completions ───────→│
     │                                │  ←── 响应返回 ─────────────────│
     │                                │                                │
     │  ←── 流式响应 ────────────────│                                │
```

### 7.3 特性

| 特性 | 实现 |
|------|------|
| **认证注入** | 覆盖 Authorization 请求头为真实的会话 Token |
| **请求监控** | `OnRequest` 回调记录指标到 `monitor` |
| **优雅重启** | `Update()` 支持不重启服务就热加载新凭据 |
| **健康检查** | `/health` 端点返回 "ok" |
| **端口配置** | 可配置端口（默认 58968） |
| **超时** | 使用 `http.DefaultTransport`（无人工超时） |

---

## 8. 监控系统

### 8.1 数据模型

```go
type Record struct {
    AccountID, AccountUsername string
    Model, Source              string   // "app"（直接聊天）或 "proxy"（代理）
    PromptTokens, CompletionTokens, TotalTokens int
    ResponseTimeMs             int64
    Timestamp                  time.Time
    Success                    bool
    Error                      string
}

type AccountStats struct {
    AccountID, Username        string
    RequestCount, SuccessCount, FailureCount int
    TotalPromptTokens, TotalCompletionTokens, TotalTokens int64
    AvgResponseTimeMs          float64
    LastRequestAt              int64
    Weight                     float64          // 占总请求数的比例
    ModelStats                 map[string]int64  // 按模型的请求计数
}

type Snapshot struct {
    Accounts  []AccountStats    // 按请求数降序排列
    TotalReqs int
    TotalTokens int64
    PeriodSec int               // 距上次重置的秒数
}
```

### 8.2 聚合逻辑

```
GetSnapshot() 聚合逻辑：
  1. 按 AccountID 对记录分组
  2. 对每个分组：
     - 计算总量（请求数、Token、成功数、失败数）
     - 计算平均响应时间
     - 统计按模型的请求数
     - 计算权重 = 该账号请求数 / 总请求数
  3. 按请求数降序排序
  4. 返回包含总计数据的 Snapshot
```

**权重分布** — 每个账号的权重在前端监控页面以横向条显示，直观展示各账号承担了多少流量。

---

## 9. 对话历史

### 9.1 存储方式

每个对话保存为独立的 JSON 文件：

```
%APPDATA%\AgnesClient\conversations\
├── 1a2b3c4d5e6f7a8.json
├── 2b3c4d5e6f7a8b9.json
└── ...
```

### 9.2 文件格式

```json
{
  "id": "1a2b3c4d5e6f7a8",
  "title": "如何实现二分查找",
  "pinned": false,
  "createdAt": 1722000000000,
  "updatedAt": 1722000123000,
  "messages": [
    { "role": "system", "content": "你好！我是 Agnes Client..." },
    { "role": "user", "content": "如何实现二分查找？" },
    { "role": "assistant", "content": "以下是二分查找的实现..." }
  ]
}
```

### 9.3 CRUD 操作

| 操作 | 实现 |
|------|------|
| **列出** | 读取目录下所有 `.json` 文件，按置顶优先、然后按更新时间降序排列 |
| **创建** | 从纳秒时间戳生成十六进制 ID，写入包含系统问候语的文件 |
| **保存** | 覆盖文件，更新消息内容和更新时间 |
| **重命名** | 原地更新标题字段 |
| **置顶切换** | 切换布尔值，在列表视图中重新排序 |
| **删除** | 从磁盘删除文件 |

### 9.4 自动保存触发时机

| 触发条件 | 时机 |
|----------|------|
| AI 回复完成 | 收到 SSE 流的 `[DONE]` 信号后 |
| 切换对话 | 加载目标对话之前 |
| 创建新对话 | 切换到空对话之前 |
| 标题自动生成 | 从第一条用户消息截取前 40 个字符 |

---

## 10. 会话提取

### 10.1 架构

`extractor` 包通过两步解密过程解密 AgnesCode 本地存储的 OAuth 会话：

```
Local State 文件                    会话文件
(%APPDATA%\AgnesCode\              (%APPDATA%\AgnesCode\
 Local State)                       code-auth-session.v1)
        │                                    │
        │  JSON 解析                         │  二进制读取
        │  os_crypt.encrypted_key           │  格式：[3B 头部][12B nonce][密文][16B GCM 标签]
        ▼                                    ▼
  Base64 解码 ──→ DPAPI 解密 ──→ AES 密钥 (32 字节)
        │                                    │
        └────────── AES-256-GCM ──────────────┘
                           │
                           ▼
                    解密后的会话 JSON
                    { accessToken, userInfo, bffPublicBaseUrl, ... }
```

### 10.2 技术细节

| 组件 | 详情 |
|------|------|
| **DPAPI** | Windows `CryptUnprotectData` 来自 `crypt32.dll` |
| **AES-GCM** | Nonce 大小：12 字节，标签大小：16 字节，无附加认证数据 |
| **会话版本** | 头部字节区分 v10（`0x76, 0x31, 0x30`）和 v11（`0x76, 0x31, 0x31`） |
| **密钥派生** | Local State 中的加密密钥在 base64 解码后有 "DPAPI" 前缀 |
| **桌面客户端兼容** | 也支持在设置中选择自定义目录下的 `code-auth-session.v1` |

---

## 11. 配置与持久化

### 11.1 设置文件

**位置**：`%APPDATA%\AgnesClient\settings.json`

```json
{
  "customAgnesPath": "",
  "proxyEnabled": true,
  "proxyPort": 58968,
  "theme": "light",
  "language": "zh",
  "sessions": [
    {
      "accessToken": "eyJ...",
      "userId": "usr_abc123",
      "username": "user@example.com",
      "email": "user@example.com",
      "authProvider": "google",
      "bffPublicBaseUrl": "https://api-agnes-code.agnes-ai.com"
    }
  ],
  "activeUserId": "usr_abc123",
  "autoSwitchEnabled": false,
  "autoSwitchThreshold": 10,
  "emailProvider": "catchmail",
  "emailProviderConfig": {}
}
```

### 11.2 对话目录

**位置**：`%APPDATA%\AgnesClient\conversations\`

每个对话是一个独立的 JSON 文件，文件名为 `{id}.json`。

### 11.3 Windows 凭据管理器

**目标**：`secrets.agnes`（Windows 凭据管理器）

存储 agnesd 的 JWT API Key，可不依赖 OAuth 流程独立读取。

**JSON 格式**：
```json
{
  "AGNES_AI_API_KEY": "eyJ...",
  ...其他密钥...
}
```

---

## 12. 前端架构

### 12.1 组件树

```
<App>
  ├── <LogListener />          （不可见，事件监听）
  ├── <Sidebar />              （导航 + 认证状态）
  │    8 个导航项
  │    状态指示器
  │    登录/登出按钮
  │
  └── <ErrorBoundary>
        └── [页面切换]
              ├── <Dashboard>      仪表盘
              ├── <Chat>           聊天
              ├── <AccountPool>    号池管理
              ├── <Monitor>        请求监控
              ├── <Register>       自动注册
              ├── <Diagnostics>    诊断工具
              ├── <Settings>       设置面板
              └── <LogViewer>      日志查看器
```

### 12.2 状态管理

不使用外部状态管理库，完全通过 React 内置机制管理：

| 机制 | 用途 |
|------|------|
| `useState` | 组件本地状态（消息、模型、账号等） |
| `useEffect` | 副作用（数据获取、事件订阅、定时器） |
| `useCallback` | 事件处理函数的稳定引用 |
| `useRef` | DOM 引用（聊天滚动、文件输入）+ 可变值（中止标志） |
| `useMemo` | 派生/计算值 |
| Props | 父组件 → 子组件数据流 |
| Wails Events | 后端 → 前端实时推送 |
| `localStorage` | 号池页面：额度历史趋势数据 |

### 12.3 CSS 设计系统

**设计 Token** — 在 `:root` 中定义为 CSS 自定义属性：

| Token | 值 | 用途 |
|-------|-----|------|
| `--ink` | `#0f172a` | 最深文字色 |
| `--text` | `#334155` | 正文色 |
| `--muted` | `#64748b` | 次要文字 |
| `--faint` | `#94a3b8` | 占位符文字 |
| `--accent` | `#2563eb` | 主蓝色 |
| `--accent-2` | `#7c3aed` | 辅助紫色 |
| `--surface` | `rgba(255,255,255,0.72)` | 毛玻璃卡片背景 |
| `--line` | `#e2e8f0` | 边框色 |
| `--r-sm/md/lg` | `6/10/14px` | 圆角缩放 |

**毛玻璃实现**：
```css
.glass-card {
    background: rgba(255, 255, 255, 0.72);
    backdrop-filter: blur(12px);
    -webkit-backdrop-filter: blur(12px);
    border: 1px solid rgba(226, 232, 240, 0.6);
    border-radius: 14px;
    box-shadow: 0 1px 2px rgba(15, 23, 42, 0.04);
}
```

---

## 13. IPC 与事件系统

### 13.1 Wails 绑定（同步调用）

前端直接调用 Go 方法：

```typescript
import { ListModels, ChatStream } from '../../wailsjs/go/main/App';

// 简单调用
const models = await ListModels();

// 回调式调用（流式）
const result = await ChatStream(model, json, (chunk) => {
    // 每个 SSE 数据块回调一次
});
```

### 13.2 Wails 事件（实时推送）

后端向前端推送事件：

```go
wailsRuntime.EventsEmit(a.ctx, "事件名", 数据)
```

前端监听：

```typescript
import { EventsOn, EventsOff } from '../../wailsjs/runtime';

useEffect(() => {
    const handler = (data) => { /* 处理事件 */ };
    EventsOn('事件名', handler);
    return () => EventsOff('事件名');
}, []);
```

### 13.3 事件清单

| 事件 | 方向 | 频率 | 数据内容 |
|------|------|------|---------|
| `log-entry` | 后端 → 前端 | 高（每行日志） | `{time, level, message}` |
| `login-result` | 后端 → 前端 | 每次登录一次 | `{success, user?, error?}` |
| `credits-update` | 后端 → 前端 | 每 60 秒 | `AccountCredits[]` |
| `auto-switch-event` | 后端 → 前端 | 每次轮换 | `{success, fromUserId, toUserId, reason}` |
| `auto-switch-status` | 后端 → 前端 | 配置变更 | `{enabled, threshold, exhausted}` |
| `auto-register-progress` | 后端 → 前端 | 每步注册 | `{current, total, step, email,...}` |
| `auto-register-done` | 后端 → 前端 | 每批一次 | `{results, successCount, totalCount}` |

### 13.4 进程间通信（IPC）

用于单实例协议回调：

```
第二个实例：
  从命令行解析 agnes:// URL
  → 通过 TCP 127.0.0.1:18888 发送给第一个实例
  → 退出

第一个实例（TCP 服务端）：
  在 TCP socket 上接收 URL
  → 解析 code + state
  → 完成 OAuth 流程
```

**降级链路**：TCP → 信号文件（`%TEMP%\agnes-oauth-callback.txt`）

---

## 附录：API 端点参考

### AI API（`https://api.agnes-ai.com/api`）

| 方法 | 路径 | 用途 | 认证 |
|------|------|------|------|
| GET | `/v1/models` | 列出 AI 模型 | Bearer token |
| POST | `/v1/chat/completions` | 流式/非流式聊天 | Bearer token |
| POST | `/v1/user/code/send` | 发送验证码 | 无 |
| POST | `/v1/user/register` | 创建账号 | 无 |
| POST | `/v1/user/login` | 登录认证 | 无 |
| POST | `/v1/user/issue-authorization-code` | 签发 OAuth 授权码 | Bearer token |
| GET | `/v2/subscription/credits-balance` | 查询额度余额 | Bearer token |

### BFF（`https://api-agnes-code.agnes-ai.com`）

| 方法 | 路径 | 用途 | 认证 |
|------|------|------|------|
| POST | `/api/v1/code/auth/exchange-code` | OAuth code 换取 Token | 无 |
| POST | `/api/v1/user/refresh-token` | 刷新 Access Token | Bearer token |
| GET | `/api/v1/user/info` | 获取用户资料 | Bearer token |
| GET | `/api/v1/user/usage` | API 用量统计（降级链） | Bearer token |
| GET | `/api/v1/user/subscription` | 订阅信息（降级） | Bearer token |
| GET | `/api/v1/user/quota` | 配额信息（降级） | Bearer token |
| GET | `/api/v1/user/credits` | 积分信息（降级） | Bearer token |
| GET | `/api/v1/user/billing` | 账单信息（降级） | Bearer token |

### 本地代理（`http://localhost:{port}`）

| 方法 | 路径 | 上游目标 | 用途 |
|------|------|----------|------|
| 任意 | `/v1/*` | BFF `/*` | OpenAI 兼容代理 |
| GET | `/health` | — | 健康检查 → "ok" |
