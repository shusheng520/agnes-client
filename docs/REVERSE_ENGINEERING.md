# 逆向工程报告

> 通过对 AgnesCode（Electron 应用）的静态分析和 API 协议观察，发现的内部技术细节。

---

## 目录

1. [概述](#1-概述)
2. [Electron 应用分析](#2-electron-应用分析)
3. [Agnesd 后端进程](#3-agnesd-后端进程)
4. [会话加密与存储](#4-会话加密与存储)
5. [API 架构](#5-api-架构)
6. [认证协议](#6-认证协议)
7. [网络协议](#7-网络协议)
8. [Windows 凭据管理器](#8-windows-凭据管理器)
9. [前端打包产物分析](#9-前端打包产物分析)

---

## 1. 概述

Agnes AI 提供了一个名为 **AgnesCode** 的 AI 编程助手桌面应用，基于 Electron 构建。本项目逆向工程了 AgnesCode 的以下方面：

- **加密会话存储** — DPAPI + AES-256-GCM 本地认证持久化机制
- **API 协议** — OAuth 流程、Token 交换、聊天补全
- **后端架构** — 双服务器模型（BFF + AI API）
- **凭据存储** — agnesd 的 Windows 凭据管理器存储

所有逆向工程均通过对 Electron 渲染进程打包文件的静态分析和官方客户端与 API 服务器之间的网络流量观察完成。**本仓库不包含任何专有源代码。**

---

## 2. Electron 应用分析

### 2.1 基本信息

| 属性 | 值 |
|------|-----|
| **应用名称** | AgnesCode |
| **Electron 版本** | 41.0.0 |
| **构建工具** | Vite |
| **前端框架** | React |
| **渲染进程包** | `App-CjAEIVq1.js`（约 6.4 MB） |
| **主进程** | `.vite/build/main.js`（约 1.7 MB） |
| **后端进程** | `agnesd.exe`（约 260 MB，Rust） |

### 2.2 架构

```
┌─────────────────────────────────────────────────────────────┐
│                   AgnesCode (Electron)                        │
│                                                               │
│  ┌─────────────────────┐  ┌───────────────────────────────┐  │
│  │  主进程              │  │  渲染进程                      │  │
│  │  (main.js 1.7MB)    │  │  (App-CjAEIVq1.js 6.4MB)     │  │
│  │                     │  │                                │  │
│  │  - 启动 agnesd      │  │  - React UI                   │  │
│  │  - IPC 桥接         │──│  - 通过 agnesd 调用 API        │  │
│  │  - 认证回调处理      │  │  - 模型列表 / 聊天            │  │
│  │  - 窗口管理          │  │  - 设置面板                   │  │
│  └─────────┬───────────┘  └────────────────────────────────┘  │
│            │                                                    │
│            ▼                                                    │
│  ┌─────────────────────────────────────────────────────────┐   │
│  │  agnesd.exe (Goose server 1.44.0 的 fork, Rust) ~260MB   │   │
│  │  - 在 127.0.0.1:{随机端口} 上提供 TLS 服务                │   │
│  │  - 使用 Secret-Key 请求头认证                              │   │
│  │  - 将请求代理到上游 API                                    │   │
│  └─────────────────────────────────────────────────────────┘   │
└─────────────────────────────────────────────────────────────┘
```

### 2.3 JS 打包产物分析发现

从 JS 打包文件中提取的关键信息：

1. **API 基地址**（来自 `NEXT_PUBLIC_API_URL` / `NEXT_PUBLIC_NEW_API_URL`）：
   ```javascript
   // 旧版 API（Next.js 代理，较新版本已弃用）
   "https://app.agnes-ai.com/api"
   
   // 新版 API（直接调用 AI API）
   "https://api.agnes-ai.com/api"
   ```

2. **聊天端点** — 标准的 OpenAI 兼容格式：
   ```javascript
   // POST 到 baseURL + /v1/chat/completions
   // 请求头: Authorization: Bearer <token>
   // 请求体: { model, messages, stream, max_tokens }
   ```

3. **模型列表端点**：
   ```javascript
   // GET baseURL + /v1/models
   ```

4. **双层认证** — 通过 BFF 完成 OAuth 获取用户会话，然后 BFF 再换取 AI API 的 Token。客户端不会直接用用户凭据调用 AI API。

5. **`k0()` URL 归一化函数** — BFF URL 通过正则去掉 `/v1` 后缀：
   ```javascript
   // k0 函数: t.trim().replace(/\/v1\/?$/, "").replace(/\/+$/, "")
   ```

---

## 3. Agnesd 后端进程

### 3.1 概述

`agnesd.exe` 是一个 Rust 二进制文件（约 260MB），充当 Electron 渲染进程和上游 AI API 之间的本地代理/网关。

### 3.2 关键发现

| 属性 | 值 |
|------|-----|
| **二进制位置** | `D:\agnes\AgnesCode\resources\bin\agnesd.exe` |
| **身份** | Block 公司 [Goose server](https://github.com/block/goose) v1.44.0 的 fork |
| **大小** | 约 260 MB（Rust 静态编译，包含所有依赖） |
| **配置文件** | `~/.agnes/config/config.yaml` |
| **TLS 证书** | 自签名证书，位于 `~/.agnes/config/tls/server.{key,pem}` |
| **数据库** | SQLite，位于 `~/.agnes/data/sessions/sessions.db` |
| **端口** | 动态分配（随机），通过环境变量传递 |
| **认证** | `X-Secret-Key` 请求头 + TLS 证书钉扎 |

### 3.3 环境变量

```
AGNES_SERVER__SECRET_KEY=<随机密钥>
AGNES_PORT=<动态端口>
```

密钥在首次运行时随机生成并持久化到配置文件中。Electron 主进程读取该密钥并传递给渲染进程用于 API 调用。

### 3.4 自签名 TLS

agnesd 在首次启动时生成自签名 TLS 证书。Electron 渲染进程**钉扎了证书指纹**以防止中间人攻击。这也是本项目**不直接复用 agnesd** 的主要原因 — 而是重新实现了 API 客户端层，直接与上游服务器通信。

---

## 4. 会话加密与存储

### 4.1 存储位置

| 文件 | 路径 | 用途 |
|------|------|------|
| **Local State** | `%APPDATA%\AgnesCode\Local State` | Chrome 格式 JSON，包含 DPAPI 加密的 AES 密钥 |
| **会话文件** | `%APPDATA%\AgnesCode\code-auth-session.v1` | 加密的 OAuth 会话数据 |

### 4.2 加密链条

```
┌────────────────────────────────────────────────────────────────┐
│                    解密链条                                       │
│                                                                  │
│  Local State (JSON)                                              │
│  { "os_crypt": { "encrypted_key": "<base64>" } }                │
│         │                                                        │
│         ▼                                                        │
│  Base64 解码 → "DPAPI" 前缀（5 字节）+ 密文                      │
│         │                                                        │
│         ▼                                                        │
│  CryptUnprotectData (DPAPI) → AES-256-GCM 密钥 (32 字节)          │
│         │                                                        │
│         ▼                                                        │
│  会话文件 (二进制)                                                │
│  [0x76, 0x31, 0x30] 或 [0x76, 0x31, 0x31] = "v10" / "v11"      │
│  [12 字节 nonce]                                                  │
│  [密文...]                                                        │
│  [16 字节 GCM 认证标签]                                           │
│         │                                                        │
│         ▼                                                        │
│  AES-256-GCM 解密 → JSON 会话数据                                 │
│  { accessToken, userInfo, bffPublicBaseUrl, ... }                │
└────────────────────────────────────────────────────────────────┘
```

### 4.3 实现

解密逻辑在 [`extractor/`](../extractor/) 包中实现：

1. **`dpapi_windows.go`** — 对 `crypt32.dll` 的 `CryptUnprotectData` 的轻量封装：
   ```go
   func DecryptDPAPI(ciphertext []byte) ([]byte, error) {
       // syscall.NewLazyDLL("crypt32").NewProc("CryptUnprotectData")
       // CRYPTPROTECT_UI_FORBIDDEN 标志
   }
   ```

2. **`extractor.go`** — 编排完整解密流程：
   ```go
   func (e *AgnesExtractor) Extract() (*Session, error) {
       key, _ := e.extractKey(localStatePath)      // 第 1 步：DPAPI → AES 密钥
       session, _ := e.decryptSession(sessionPath, key) // 第 2 步：AES-GCM → 会话
       return session, nil
   }
   ```

### 4.4 会话 JSON 结构

```json
{
  "accessToken": "eyJ...",
  "userInfo": {
    "id": "usr_...",
    "username": "user@example.com",
    "email": "user@example.com",
    "authProvider": "google"
  },
  "newapiReady": true,
  "newapiInitialized": true,
  "bffPublicBaseUrl": "https://api-agnes-code.agnes-ai.com"
}
```

---

## 5. API 架构

### 5.1 双服务器模型

Agnes AI 使用**两个独立的 API 服务器**，职责明确分离：

```
┌──────────────┐     ┌──────────────────┐     ┌──────────────────┐
│  桌面客户端  │     │  BFF 服务器      │     │  AI API 服务器   │
│  (Electron   │────→│  agnes-code.     │────→│  api.agnes-      │
│   或本客户端)│     │  agnes-ai.com    │     │  ai.com/api      │
│              │     │                  │     │                  │
│              │     │  认证            │     │  聊天            │
│              │     │  用户管理        │     │  模型            │
│              │     │  Token 交换      │     │  注册            │
│              │     │  代理层          │     │  额度            │
└──────────────┘     └──────────────────┘     └──────────────────┘
```

- **BFF（前端后端）**：`https://api-agnes-code.agnes-ai.com`
  - OAuth Token 交换
  - Token 刷新
  - 用户信息查询
  - 部分模型列表接口

- **AI API 服务器**：`https://api.agnes-ai.com/api`
  - 聊天补全（OpenAI 兼容）
  - 模型列表
  - 用户注册/登录
  - 额度/余额查询
  - 所有端点都在 `/v1/*` 或 `/v2/*` 路径下

### 5.2 响应格式

所有 API 响应都使用一致的包装格式：

```json
{
  "code": "000000",
  "message": "success",
  "data": { ... }
}
```

错误响应使用非零 code：
```json
{
  "code": "000201",
  "message": "Resource not found",
  "data": {}
}
```

---

## 6. 认证协议

### 6.1 OAuth 流程

```
┌──────────┐       ┌──────────────┐       ┌───────────────┐
│  客户端  │       │  认证服务器   │       │  BFF 服务器   │
│          │       │  app.agnes-  │       │  agnes-code.  │
│          │       │  ai.com      │       │  agnes-ai.com │
└────┬─────┘       └──────┬───────┘       └───────┬───────┘
     │                    │                        │
     │  1. 构建登录 URL                             │
     │  ──────────────────│                        │
     │                    │                        │
     │  2. 打开浏览器 ────→                        │
     │     用户登录后      │                        │
     │     重定向回来      │                        │
     │  ←─────────────────│                        │
     │  agnes://auth/callback?code=xxx&state=yyy   │
     │                    │                        │
     │  3. 交换授权码 ──────────────────────────────→│
     │                    │     POST /api/v1/code/  │
     │                    │     auth/exchange-code  │
     │                    │                        │
     │  ←──────────────────────────────────────────│
     │  { access_token, user_info, ... }           │
```

### 6.2 Token 刷新

```
POST https://api-agnes-code.agnes-ai.com/api/v1/user/refresh-token
请求头：Authorization: Bearer <过期token>

响应：{ code: "000000", data: { access_token: "<新token>" } }
```

### 6.3 认证数据流

```
OAuth 登录 → BFF Token → 会话存储 → API 调用
     │            │          │           │
     │            │          │           ▼
     │            │          │   聊天 / 模型 / 额度
     │            │          │   请求头：Authorization: Bearer <token>
     │            │          │
     │            │          ▼
     │            │   settings.json
     │            │
     │            ▼
     │     auth.Manager（内存）
     │
     ▼
Windows 凭据管理器 (secrets.agnes)
也存储 AGNES_AI_API_KEY JWT（给 agnesd 用）
```

---

## 7. 网络协议

### 7.1 聊天补全请求

```http
POST /v1/chat/completions HTTP/1.1
Host: api.agnes-ai.com
Authorization: Bearer eyJ...
Content-Type: application/json

{
  "model": "gpt-4o",
  "messages": [
    { "role": "user", "content": "你好" }
  ],
  "stream": true,
  "max_tokens": 4096
}
```

响应（SSE 流）：
```
data: {"id":"...","object":"chat.completion.chunk","choices":[{"index":0,"delta":{"role":"assistant","content":""},"finish_reason":null}]}

data: {"id":"...","object":"chat.completion.chunk","choices":[{"index":0,"delta":{"content":"你好"},"finish_reason":null}]}

data: {"id":"...","object":"chat.completion.chunk","choices":[{"index":0,"delta":{},"finish_reason":"stop"}]}

data: [DONE]
```

### 7.2 多图片消息

```json
{
  "role": "user",
  "content": [
    { "type": "text", "text": "描述这些图片" },
    { "type": "image_url", "image_url": { "url": "data:image/jpeg;base64,..." } },
    { "type": "image_url", "image_url": { "url": "data:image/png;base64,..." } }
  ]
}
```

---

## 8. Windows 凭据管理器

### 8.1 存储位置

agnesd 进程将 API 密钥存储在 Windows 凭据管理器中，目标名为 `secrets.agnes`。

### 8.2 数据格式

```json
{
  "AGNES_AI_API_KEY": "eyJhbGciOiJSUzI1NiIsInR5cCI6IkpXVCJ9...",
  "other_keys": "..."
}
```

### 8.3 访问方法

```go
// advapi32.dll CredReadW 使用 CRED_TYPE_GENERIC
// 目标： "secrets.agnes"
// 返回 CREDENTIAL 结构体 → JSON 解析
```

该凭据由 agnesd 在首次启动时存储，可以不依赖 OAuth 登录独立读取。它提供了一个 JWT Token，可直接查询额度/余额 API。

---

## 9. 前端打包产物分析

### 9.1 打包产物结构

| 文件 | 大小 | 用途 |
|------|------|------|
| `.vite/build/main.js` | ~1.7 MB | Electron 主进程 |
| `.vite/build/App-CjAEIVq1.js` | ~6.4 MB | React 渲染进程包 |
| `resources/bin/agnesd.exe` | ~260 MB | Rust 后端二进制 |

### 9.2 提取的 API 路由

从渲染进程包分析中提取了以下 API 路由：

| 路由 | 方法 | 调用来源 |
|------|------|---------|
| `/api/v1/code/auth/exchange-code` | POST | 认证流程 |
| `/api/v1/user/refresh-token` | POST | Token 刷新 |
| `/api/v1/user/info` | GET | 用户资料 |
| `/api/v1/models` | GET | 模型列表 |
| `/api/v1/chat/completions` | POST | 聊天 |
| `/api/v1/user/code/send` | POST | 注册 |
| `/api/v1/user/register` | POST | 注册 |
| `/api/v1/user/login` | POST | 注册 |
| `/api/v1/user/issue-authorization-code` | POST | 注册 |
| `/api/v2/subscription/credits-balance` | GET | 额度查询 |

---

## 免责声明

此逆向工程仅用于**实现与 Agnes AI 服务的互操作性**。本仓库不包含 AgnesCode 的任何专有源代码、资产或商业机密。所有 API 端点通过以下方式发现：

1. 对压缩的 JavaScript 渲染进程包进行静态分析
2. 观察官方客户端与 API 服务器之间的网络流量
3. 分析本地加密存储格式

`extractor/` 中的解密实现仅适用于用户**自己的本地存储数据**，需要物理访问创建会话的 Windows 机器。
