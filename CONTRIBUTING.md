# Contributing to Agnes Client

Thank you for considering contributing! This document outlines the guidelines and processes for contributing.

## Table of Contents

- [Code of Conduct](#code-of-conduct)
- [Getting Started](#getting-started)
- [Development Setup](#development-setup)
- [Project Structure](#project-structure)
- [Coding Guidelines](#coding-guidelines)
- [Commit Messages](#commit-messages)
- [Pull Request Process](#pull-request-process)
- [Testing](#testing)
- [Release Process](#release-process)

## Code of Conduct

This project adheres to a [Code of Conduct](CODE_OF_CONDUCT.md). By participating, you are expected to uphold this code.

## Getting Started

1. Fork the repository
2. Clone your fork:
   ```bash
   git clone https://github.com/your-username/agnes-client.git
   ```
3. Set up development environment (see [Development Setup](#development-setup))
4. Create a feature branch:
   ```bash
   git checkout -b feature/your-feature-name
   ```
5. Make your changes
6. Build and test
7. Commit and push
8. Open a Pull Request

## Development Setup

### Prerequisites

| Tool | Version | Install |
|------|---------|---------|
| Go | 1.21+ | [go.dev](https://go.dev/dl/) |
| Node.js | 18+ | [nodejs.org](https://nodejs.org/) |
| Wails CLI | v2 | `go install github.com/wailsapp/wails/v2/cmd/wails@latest` |

### First-Time Setup

```bash
# Install Wails CLI
go install github.com/wailsapp/wails/v2/cmd/wails@latest

# Clone and enter project
git clone https://github.com/your-username/agnes-client.git
cd agnes-client

# Install frontend dependencies
cd frontend
npm install
cd ..

# Build to verify setup
wails build
```

### Development Mode (Hot Reload)

```bash
wails dev
```

This starts:
- Go backend with file-watching rebuild
- Vite dev server with HMR for frontend
- WebView2 window with developer tools

### Common Tasks

```bash
# Build production binary
wails build

# Build with debug console
wails build -debug

# TypeScript type check only
cd frontend && npx tsc --noEmit

# Go build check
go build ./...

# Regenerate Wails bindings (after adding Go methods)
wails generate module
```

## Project Structure

Key directories for contributors:

```
agnes-client/
├── app.go              # Wails binding methods (40+ exposed to frontend)
├── api/client.go       # HTTP/SSE client — chat, models, credits
├── auth/               # Authentication (OAuth, sessions, credential extraction)
├── conversation/       # Chat history store (JSON files)
├── extractor/          # AgnesCode session decryption
├── proxy/              # Local HTTP reverse proxy
├── register/           # Auto account registration pipeline
│   └── email/          # Temp email provider implementations
├── rotator/            # Account rotation engine
├── frontend/src/
│   ├── App.tsx         # Router + auth state
│   ├── App.css         # Design system (2372 lines, glassmorphism)
│   └── components/     # React page components
└── docs/               # Documentation
```

## Coding Guidelines

### Go Backend

- **Error handling**: Return errors, don't panic. Log errors via `a.log.Error()`
- **Exported methods**: Capitalized methods in `app.go` are automatically exposed to frontend via Wails bindings
- **Thread safety**: Use `sync.Mutex` for shared state (settings, sessions, monitor)
- **Imports**: Group standard library, then third-party, then internal packages
- **No external HTTP libraries**: Standard `net/http` only
- **No external crypto libraries**: Go standard `crypto/aes`, `crypto/cipher`, `encoding/base64` only

### Frontend (TypeScript/React)

- **Components**: One component per file, default export
- **State management**: React `useState`/`useEffect` — no external state libraries
- **No external UI libraries**: Pure CSS only (glassmorphism design system in `App.css`)
- **Wails bindings**: Import from `../../wailsjs/go/main/App`
- **Wails events**: Use `EventsOn`/`EventsOff` with proper cleanup in `useEffect` return
- **CSS**: Use CSS custom properties (variables in `:root`), classes follow BEM-like naming
- **TypeScript**: Use strict types, avoid `any`, prefer `interface` over `type` for objects

### General

- **No hardcoded secrets or tokens**
- **Windows compatibility**: All platform-specific code goes in `_windows.go` files
- **Documentation**: Update relevant docs when changing APIs or architecture
- **No AI-generated placeholder code**: Every line should be intentional

## Commit Messages

Follow conventional commits:

```
<type>: <description>

[optional body]
```

Types:
- `feat` — New feature
- `fix` — Bug fix
- `docs` — Documentation only
- `style` — Code style (formatting, etc.)
- `refactor` — Code change that neither fixes nor adds
- `perf` — Performance improvement
- `test` — Adding or fixing tests
- `chore` — Build process, dependencies, etc.
- `revert` — Revert a previous commit

Examples:
```
feat: add model selector dropup animation
fix: prevent null crash in conversation list
docs: add architecture diagram to README
refactor: extract SSE parsing to separate function
```

## Pull Request Process

1. **Before submitting**, ensure:
   - Code compiles (`wails build`)
   - TypeScript checks pass (`npx tsc --noEmit`)
   - No obvious bugs or regressions

2. **PR description should include**:
   - What the change does
   - Why it's needed
   - How to test it
   - Screenshots (for UI changes)

3. **Review process**:
   - At least one maintainer review required
   - Address all review comments
   - Maintainers may push minor fixes directly to your branch

4. **After approval**:
   - Squash commits if requested
   - Merge via "Squash and Merge"

## Testing

This project currently does not have automated test infrastructure. When contributing:

1. **Manual testing**: Build and run the application, test your changes manually
2. **Edge cases**: Consider:
   - First run (no saved sessions)
   - Network errors
   - Empty states (no accounts, no conversations, no models)
   - Concurrent operations (rapid clicks, multiple requests)
3. **Cross-feature impact**: Changes to one feature shouldn't break others

## Release Process

1. Update version in `frontend/package.json`
2. Update `CHANGELOG.md`
3. Build with `wails build`
4. Create GitHub Release with:
   - The `build/bin/agnes-client.exe` binary
   - Release notes from CHANGELOG
   - Version tag (e.g., `v1.0.0`)

## Questions?

Open a [Discussion](https://github.com/wuyiliu391-hub/agnes-client/discussions) or [Issue](https://github.com/wuyiliu391-hub/agnes-client/issues).
