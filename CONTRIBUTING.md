# 贡献指南

感谢你考虑为 Agnes Client 贡献！以下是参与指南。

---

## 目录

- [行为准则](#行为准则)
- [开始之前](#开始之前)
- [开发环境搭建](#开发环境搭建)
- [项目结构速览](#项目结构速览)
- [编码规范](#编码规范)
- [提交信息格式](#提交信息格式)
- [Pull Request 流程](#pull-request-流程)
- [测试](#测试)
- [发布流程](#发布流程)

---

## 行为准则

本项目采用[贡献者公约](CODE_OF_CONDUCT.md)。参与即表示你同意遵守该准则。

---

## 开始之前

1. Fork 本仓库
2. 克隆你的 Fork：
   ```bash
   git clone https://github.com/你的用户名/agnes-client.git
   ```
3. 搭建开发环境（见下方）
4. 创建特性分支：
   ```bash
   git checkout -b feature/你的特性名称
   ```
5. 修改代码
6. 编译验证
7. 提交并推送
8. 创建 Pull Request

---

## 开发环境搭建

### 前置要求

| 工具 | 最低版本 | 安装方式 |
|------|---------|---------|
| Go | 1.21+ | [go.dev](https://go.dev/dl/) |
| Node.js | 18+ | [nodejs.org](https://nodejs.org/) |
| Wails CLI | v2 | `go install github.com/wailsapp/wails/v2/cmd/wails@latest` |

### 首次配置

```bash
# 安装 Wails CLI
go install github.com/wailsapp/wails/v2/cmd/wails@latest

# 克隆并进入项目
git clone https://github.com/你的用户名/agnes-client.git
cd agnes-client

# 安装前端依赖
cd frontend
npm install
cd ..

# 编译验证
wails build
```

### 开发模式（热重载）

```bash
wails dev
```

启动后：
- Go 后端自动监听文件变更
- Vite 开发服务器支持前端热模块替换
- WebView2 窗口自动打开并显示开发者工具

### 常用命令

```bash
# 编译生产版本
wails build

# 编译带调试控制台的版本
wails build -debug

# TypeScript 类型检查
cd frontend && npx tsc --noEmit

# Go 编译检查
go build ./...

# 重新生成 Wails 绑定（新增 Go 方法后需要执行）
wails generate module
```

---

## 项目结构速览

```
agnes-client/
├── app.go              # Wails 绑定方法（40+ 个暴露给前端的 Go 方法）
├── api/client.go       # HTTP/SSE 客户端 — 聊天、模型、额度
├── auth/               # 认证（OAuth、会话、凭据提取）
├── conversation/       # 聊天历史存储（JSON 文件）
├── extractor/          # AgnesCode 会话解密
├── proxy/              # 本地 HTTP 反向代理
├── register/           # 自动注册流水线
│   └── email/          # 临时邮箱提供商实现
├── rotator/            # 账号轮换引擎
├── frontend/src/
│   ├── App.tsx         # 路由 + 认证状态
│   ├── App.css         # 设计系统（2372 行，毛玻璃风格）
│   └── components/     # React 页面组件
└── docs/               # 文档
```

---

## 编码规范

### Go 后端

- **错误处理**：返回 error，不要 panic。通过 `a.log.Error()` 记录日志
- **导出的方法**：`app.go` 中以大写字母开头的 Go 方法会自动暴露给前端
- **线程安全**：共享状态使用 `sync.Mutex`（settings、sessions、monitor）
- **导入分组**：标准库 → 第三方包 → 内部包
- **不使用第三方 HTTP 库**：只用标准库 `net/http`
- **不使用第三方加密库**：只用 Go 标准库 `crypto/aes`、`crypto/cipher`、`encoding/base64`
- **平台特定代码**：放在 `_windows.go` 文件中

### 前端（TypeScript/React）

- **组件**：每个文件一个组件，使用默认导出
- **状态管理**：React `useState`/`useEffect` — 不使用外部状态管理库
- **不使用外部 UI 库**：纯 CSS（毛玻璃设计系统在 `App.css` 中）
- **Wails 绑定**：从 `../../wailsjs/go/main/App` 导入
- **Wails 事件**：在 `useEffect` 的清理函数中调用 `EventsOff` 取消监听
- **CSS**：使用 CSS 自定义属性（`:root` 中的变量），类名遵循类似 BEM 的命名
- **TypeScript**：使用严格类型，避免 `any`，对象类型优先用 `interface`
- **无自动生成的占位代码**：每一行代码都应有明确目的

---

## 提交信息格式

遵循约定式提交：

```
<类型>: <简短的描述>

[可选的详细说明]
```

类型说明：

| 类型 | 用途 |
|------|------|
| `feat` | 新功能 |
| `fix` | 修复 Bug |
| `docs` | 仅文档变更 |
| `style` | 代码风格（格式化等） |
| `refactor` | 既不修复 Bug 也不添加功能的重构 |
| `perf` | 性能优化 |
| `test` | 添加或修改测试 |
| `chore` | 构建过程、依赖等 |
| `revert` | 回滚之前的提交 |

示例：
```
feat: 添加模型选择器的弹出动画
fix: 修复对话列表为空时的崩溃
docs: 在 README 中添加架构图
refactor: 将 SSE 解析逻辑提取为独立函数
```

---

## Pull Request 流程

1. **提交前确认**：
   - 代码能编译通过（`wails build`）
   - TypeScript 检查通过（`npx tsc --noEmit`）
   - Go 编译检查通过（`go build ./...`）
   - 已手动测试
   - 已更新相关文档

2. **PR 描述应包含**：
   - 变更内容
   - 变更原因
   - 如何测试
   - UI 变更请附截图

3. **审核流程**：
   - 至少需要一位维护者审核
   - 回复所有审核意见
   - 维护者可能直接在你的分支上做小幅修改

4. **合并后**：
   - 如果要求，请压缩提交历史
   - 使用 "Squash and Merge" 方式合并

---

## 测试

本项目目前没有自动化测试。贡献时请尽量：

1. **手动测试**：编译运行应用，手动测试你的修改
2. **边界情况**：
   - 首次运行（无已保存会话）
   - 网络错误
   - 空状态（无账号、无对话、无模型）
   - 并发操作（快速点击、多个请求同时发出）
3. **跨功能影响**：一个功能的修改不应破坏其他功能

---

## 发布流程

1. 更新 `CHANGELOG.md`
2. 更新版本号
3. 编译：`wails build`
4. 创建 GitHub Release：
   - 包含 `build/bin/agnes-client.exe`
   - 发布说明来自 CHANGELOG
   - 版本标签（如 `v1.0.0`）

---

## 有问题？

在 GitHub 上创建 [Discussion](https://github.com/wuyiliu391-hub/agnes-client/discussions) 或 [Issue](https://github.com/wuyiliu391-hub/agnes-client/issues)。
