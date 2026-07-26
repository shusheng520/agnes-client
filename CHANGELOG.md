# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

### Added
- Comprehensive documentation set: ARCHITECTURE.md, CONTRIBUTING.md, SECURITY.md, CODE_OF_CONDUCT.md, CHANGELOG.md
- Reverse engineering report: docs/REVERSE_ENGINEERING.md
- MIT LICENSE file

### Fixed
- Chat 404 error: now tries 8 endpoint combinations (2 base URLs × 4 paths)
- Conversation list null crash: Go returns empty slice instead of nil
- Frontend defensive null checks on conversation list mapping

### Changed
- Complete README.md rewrite with architecture diagrams, feature matrix, data flow charts
- Model selector moved from chat toolbar to below input as dropup

## [0.2.0] - 2026-07-26

### Added
- Chat history persistence with local JSON storage
- Conversation sidebar: new, rename, pin, delete conversations
- Auto-save conversation after each assistant response
- Multi-path fallback for model listing endpoint
- ErrorBoundary component to prevent white screen crashes
- Monitor crash fix: never return nil slice from GetSnapshot

### Fixed
- `monitor/monitor.go`: Snapshot{} initialized with empty slice instead of nil
- Frontend null-checks on monitor data before `.reduce()` calls

## [0.1.0] - 2026-07-18

### Added
- Initial project setup with Wails v2
- OAuth login flow (7 steps)
- DPAPI + AES-256-GCM session extraction
- Multi-account pool management
- AI chat with streaming output
- Local OpenAI-compatible proxy server
- Auto account registration (6 email providers)
- Account rotation engine with credit-based auto-switch
- Request monitoring system
- 6-item diagnostic suite
- Model probing tool
- Real-time log viewer
- Glassmorphism UI design system
- System tray support
- Single-instance IPC mechanism
- Windows Credential Manager integration

[Unreleased]: https://github.com/wuyiliu391-hub/agnes-client/compare/v0.2.0...HEAD
[0.2.0]: https://github.com/wuyiliu391-hub/agnes-client/compare/v0.1.0...v0.2.0
[0.1.0]: https://github.com/wuyiliu391-hub/agnes-client/releases/tag/v0.1.0
