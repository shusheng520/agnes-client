# Agnes Client

> 一个开源的 Agnes AI 桌面客户端，自动提取 AgnesCode 登录凭证，无需手动输入 API Key。

![build](https://img.shields.io/badge/build-passing-brightgreen)

**Agnes Client** 是一个轻量级 Windows 桌面客户端，连接 [Agnes AI](https://agnes-ai.com) 云端模型（DeepSeek、GLM、Qwen、Agnes 系列等）。它直接读取已安装的 **AgnesCode** 桌面应用的加密会话，自动完成身份认证，开箱即用。

---

## ✨ 功能

- **自动凭证提取** — 从 AgnesCode 的加密会话文件（DPAPI + AES-256-GCM）自动解密 token，零配置
- **多模型聊天** — 支持所有可用模型（包括会员专享模型），实时流式输出
- **仪表盘** — 账号信息、连接状态、API 地址和令牌一键复制
- **诊断工具** — 6 项自检（目录 / Local State / 会话文件 / DPAPI / 解密 / Token 有效期）
- **模型探测** — 逐个测试所有模型可用性，显示响应延迟
- **实时日志** — 后端日志实时推送，分级显示（Info / Warn / Error）
- **本地代理** — 启动 OpenAI 兼容代理，其他工具（Cursor、Goose 等）可通过 `http://localhost:58968/v1` 复用会话
- **浅色玻璃态 UI** — 渐变背景 + 毛玻璃卡片 + 平滑动画
- **系统托盘** — 关闭窗口自动最小化至托盘，不中断后台代理

---

## 📋 前提条件

**必须先安装 AgnesCode 并至少登录一次。**

Agnes Client 不会提供自己的登录页面，而是通过读取 AgnesCode 存储在本地的加密会话文件来获取认证信息。

1. 前往 [Agnes AI 官网](https://agnes-ai.com) 下载并安装 **AgnesCode**
2. 打开 AgnesCode，登录你的账号（支持 Google / GitHub / 邮箱等）
3. 确认能正常访问模型后，关闭 AgnesCode（无需保持运行）

> ⚠️ Agnes Client 仅读取本地加密文件，不会向 AgnesCode 发送任何数据，也不会修改其配置。

---

## 📦 安装

### 下载预编译包

从 [Releases](https://github.com/anomalyco/agnes-client/releases) 下载 `agnes-client.exe`，直接运行即可。

### 从源码构建

```bash
# 安装 Go 1.21+ 和 Node.js 18+
# 安装 Wails CLI
go install github.com/wailsapp/wails/v2/cmd/wails@latest

# 克隆仓库
git clone https://github.com/anomalyco/agnes-client.git
cd agnes-client

# 构建
wails build

# 产物在 build/bin/agnes-client.exe
```

---

## ⚙️ 配置

设置页（左侧导航 → ⚙️）提供以下选项：

| 选项 | 说明 |
|---|---|
| **AgnesCode 路径** | 自定义 AgnesCode 安装目录（默认 `%APPDATA%\AgnesCode`） |
| **API URL** | 当前使用的 API 地址，带复制按钮 |
| **API Key** | 自动提取的访问令牌，带复制按钮 |
| **本地代理** | 启用后监听 `localhost:{port}`，转发 OpenAI 兼容请求 |
| **代理端口** | 默认 `58968` |
| **主题** | 浅色玻璃态 |
| **语言** | 中文 |

### 其他工具接入

启用本地代理后，其他 OpenAI 兼容客户端可配置：

```
API Base URL: http://localhost:58968/v1
API Key:      (自动注入，可任意填写或留空)
```

---

## 🖼️ 截图

*(暂无截图 — 运行 `build/bin/agnes-client.exe` 可查看实时界面)*

界面布局：
- 左侧导航：仪表盘 / 聊天 / 诊断 / 日志 / 设置
- 右侧内容区：毛玻璃卡片 + 渐变背景 + 动画过渡

---

## 🏗️ 技术栈

| 层 | 技术 |
|---|---|
| **桌面框架** | [Wails v2](https://wails.io) (Go → 原生 Windows) |
| **后端** | Go — 凭证提取、API 客户端、诊断引擎、日志系统、配置持久化 |
| **前端** | React 19 + TypeScript + Vite |
| **样式** | CSS 毛玻璃效果 (backdrop-filter) + 渐变背景 + 过渡动画 |
| **加密** | Windows DPAPI (`CryptUnprotectData`) + AES-256-GCM |
| **系统托盘** | [getlantern/systray](https://github.com/getlantern/systray) |
| **产物** | 单文件 exe (~12MB)，无额外运行时依赖 |

### 项目结构

```
agnes-client/
├── main.go                 # 入口 + 系统托盘
├── app.go                  # Wails 绑定层 (20+ 方法)
├── api/                    # OpenAI 兼容 HTTP/SSE 客户端
├── extractor/              # DPAPI + AES-GCM 会话解密
├── diagnostics/            # 6 项自检 + 模型探测
├── settings/               # JSON 持久化配置
├── logger/                 # 环形缓冲日志 + Wails Event 推送
└── frontend/src/
    ├── App.tsx / App.css   # 路由 + 浅色玻璃态主题
    └── components/         # Sidebar / Dashboard / Chat / Diagnostics / LogViewer / Settings
```

---

## 🔐 安全说明

- 所有敏感操作（DPAPI 解密、Token 存储）在本机完成，不上传任何数据
- 会话令牌保存在进程内存中，不写入磁盘
- 如需自行验证，可阅读 `extractor/` 和 `api/` 目录源码

---

## 📄 License

MIT
