<div align="center">
  <img src="build/appicon.png" width="80" alt="Agnes Client">
  <h1 align="center"><b>Agnes Client</b></h1>
  <p align="center">开源的 Agnes AI 桌面客户端，自动读取 AgnesCode 登录凭证，开箱即用。</p>
  <p>
    <img src="https://img.shields.io/badge/build-passing-brightgreen">
    <img src="https://img.shields.io/badge/platform-Windows-blue">
    <img src="https://img.shields.io/badge/license-MIT-green">
  </p>
</div>

---

## ✨ 功能

- **零配置认证** — 自动解密 AgnesCode 的 DPAPI + AES-256-GCM 加密会话，无需手动输入 API Key
- **多模型聊天** — 支持所有可用模型（含会员专享），实时流式输出
- **仪表盘** — 账号信息、API 地址、Token 一键复制
- **诊断工具** — 6 项自检（目录 / Local State / 会话文件 / DPAPI / 解密 / Token 有效期）
- **模型探测** — 逐个测试模型可用性，显示响应延迟
- **实时日志** — 后端日志实时推送，分级显示
- **本地代理** — 启动 OpenAI 兼容代理，其他工具可通过 `http://localhost:58968/v1` 复用会话
- **系统托盘** — 关闭窗口最小化至托盘，后台代理不中断
- **毛玻璃 UI** — 渐变背景 + 毛玻璃卡片 + 平滑动画，全中文界面

---

## 📋 前提条件

**必须先安装 AgnesCode 并至少登录一次。**

本客户端不提供登录页，而是通过读取 AgnesCode 存储在本地加密会话文件来自动获取认证信息。

1. 前往 [Agnes AI 官网](https://agnes-ai.com) 下载并安装 **AgnesCode**
2. 打开 AgnesCode，登录你的账号（Google / GitHub / 邮箱均可）
3. 确认能正常访问模型后，关闭 AgnesCode（无需保持运行）

---

## 📦 安装

### 下载预编译包

从 [Releases](https://github.com/wuyiliu391-hub/agnes-client/releases) 下载 `agnes-client.exe`，直接运行即可。

### 从源码构建

```bash
# 安装 Go 1.21+ 和 Node.js 18+
go install github.com/wailsapp/wails/v2/cmd/wails@latest

git clone https://github.com/wuyiliu391-hub/agnes-client.git
cd agnes-client
wails build

# 产物在 build/bin/agnes-client.exe
```

---

## ⚙️ 配置

设置页（左侧导航 → ⚙️ 齿轮图标）提供以下选项：

| 选项 | 说明 |
|---|---|
| **AgnesCode 路径** | 自定义 AgnesCode 配置目录（默认 `%APPDATA%\AgnesCode`） |
| **API URL** | 当前 API 地址，带复制按钮 |
| **API Key** | 自动提取的访问令牌，带复制按钮 |
| **本地代理** | 启用后监听本地端口，转发 OpenAI 兼容请求 |
| **代理端口** | 默认 `58968` |
| **主题** | 浅色玻璃态 |
| **语言** | 中文 |

### 其他工具接入

启用本地代理后，OpenAI 兼容客户端可配置：

```
API Base URL: http://localhost:58968/v1
API Key:      (自动注入，任意值即可)
```

---

## 🏗️ 技术栈

| 层 | 技术 |
|---|---|
| **桌面框架** | [Wails v2](https://wails.io)（Go → 原生 Windows） |
| **后端** | Go — 凭证提取、API 客户端、诊断引擎、日志、配置 |
| **前端** | React 19 + TypeScript + Vite |
| **样式** | CSS 毛玻璃（backdrop-filter）+ 渐变 + 动画 |
| **加密** | Windows DPAPI（CryptUnprotectData）+ AES-256-GCM |
| **系统托盘** | [getlantern/systray](https://github.com/getlantern/systray) |
| **产物** | 单文件 exe（~12 MB），无额外运行时依赖 |

### 项目结构

```
agnes-client/
├── main.go                 # 入口 + 系统托盘
├── app.go                  # Wails 绑定层（20+ 方法）
├── api/                    # OpenAI 兼容 HTTP/SSE 客户端
├── extractor/              # DPAPI + AES-GCM 会话解密
├── diagnostics/            # 自检 + 模型探测
├── settings/               # JSON 持久化配置
├── logger/                 # 环形缓冲日志 + Wails Event 推送
└── frontend/src/
    ├── App.tsx / App.css   # 路由 + 毛玻璃主题
    └── components/         # Sidebar / Dashboard / Chat / Diagnostics / LogViewer / Settings
```

---

## 🔐 安全说明

- 所有 DPAPI 解密和令牌处理在本机完成，不上传任何数据
- 会话令牌保存在进程内存中，不写入磁盘
- 源码完全可审计，见 `extractor/` 和 `api/` 目录

---

## 📄 许可证

MIT
