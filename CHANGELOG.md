# 更新日志

所有重要变更均记录在此文件中。

格式遵循 [Keep a Changelog](https://keepachangelog.com/zh-CN/1.1.0/)，
版本号遵循 [Semantic Versioning](https://semver.org/lang/zh-CN/)。

---

## [未发布]

### 新增
- 完整的开源文档套件：ARCHITECTURE.md、CONTRIBUTING.md、SECURITY.md、CODE_OF_CONDUCT.md、CHANGELOG.md
- 逆向工程报告：docs/REVERSE_ENGINEERING.md
- MIT 许可证 LICENSE 文件
- GitHub Issue 模板（Bug 报告/功能请求）
- GitHub Pull Request 模板
- GitHub Actions CI 构建工作流

### 修复
- 聊天 404 错误：现在尝试 8 种端点组合（2 个基地址 × 4 个路径）
- 对话列表空值崩溃：Go 返回空切片而非 nil
- 前端对话列表映射增加防御性空值检查

### 变更
- 完整重写 README.md，增加架构图、功能矩阵、数据流程图
- 模型选择器从聊天工具栏移至输入框下方，改为向上弹出

## [0.2.0] - 2026-07-26

### 新增
- 对话历史持久化，本地 JSON 文件存储
- 对话侧边栏：新建、重命名、置顶、删除对话
- AI 回复完成后自动保存对话
- 模型列表端点多路径降级
- ErrorBoundary 组件，防止白屏崩溃
- Monitor 崩溃修复：GetSnapshot 不再返回空切片

### 修复
- `monitor/monitor.go`：Snapshot{} 初始化为空切片而非 nil
- 前端在 monitor 数据上调用 `.reduce()` 前的空值检查

## [0.1.0] - 2026-07-18

### 新增
- 使用 Wails v2 搭建初始项目
- OAuth 登录流程（7 步）
- DPAPI + AES-256-GCM 会话提取
- 多账号号池管理
- AI 聊天流式输出
- 本地 OpenAI 兼容代理服务器
- 自动账号注册（6 种邮箱提供商）
- 基于额度的账号自动轮换
- 请求监控系统
- 6 项自检诊断工具
- 模型可用性探测
- 实时日志查看器
- 毛玻璃 UI 设计系统
- 系统托盘支持
- 单实例 IPC 机制
- Windows 凭据管理器集成

[未发布]: https://github.com/wuyiliu391-hub/agnes-client/compare/v0.2.0...HEAD
[0.2.0]: https://github.com/wuyiliu391-hub/agnes-client/compare/v0.1.0...v0.2.0
[0.1.0]: https://github.com/wuyiliu391-hub/agnes-client/releases/tag/v0.1.0
