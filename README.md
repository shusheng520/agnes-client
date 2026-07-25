<div align="center">
  <img src="build/appicon.png" width="80" alt="Agnes Client">
  <h1 align="center"><b>Agnes Client</b></h1>
  <p align="center">An open-source desktop client for Agnes AI models.<br>Auto-extracts credentials from AgnesCode — no manual API key required.</p>
  <p>
    <img src="https://img.shields.io/badge/build-passing-brightgreen">
    <img src="https://img.shields.io/badge/platform-Windows-blue">
    <img src="https://img.shields.io/badge/license-MIT-green">
  </p>
</div>

---

## ✨ Features

- **Zero‑config auth** — Decrypts AgnesCode's DPAPI + AES-256-GCM session file automatically
- **Multi‑model chat** — All available models including member‑only, with streaming output
- **Dashboard** — Account info, API URL, token copy buttons
- **Diagnostics** — 6 self‑checks (path → Local State → session → DPAPI → decrypt → token validity)
- **Model probe** — Test every model's availability with latency
- **Live logs** — Real‑time backend log stream (Info / Warn / Error)
- **Local proxy** — OpenAI‑compatible proxy at `http://localhost:58968/v1` for other tools
- **System tray** — Minimize on close, stays running for background proxy
- **Modern UI** — Glassmorphism design, gradient background, smooth animations, Chinese interface

---

## 📋 Prerequisites

**You must install AgnesCode and log in at least once.**

Agnes Client reads the encrypted session stored locally by AgnesCode. It does NOT provide its own login page.

1. Download and install [AgnesCode](https://agnes-ai.com)
2. Open AgnesCode and sign in (Google / GitHub / email)
3. Verify you can access models, then close AgnesCode (it does not need to keep running)

---

## 📦 Installation

### Download prebuilt binary

Download `agnes-client.exe` from the [Releases](https://github.com/anomalyco/agnes-client/releases) page and run it directly.

### Build from source

```bash
go install github.com/wailsapp/wails/v2/cmd/wails@latest

git clone https://github.com/anomalyco/agnes-client.git
cd agnes-client
wails build

# Output: build/bin/agnes-client.exe (~12 MB)
```

---

## ⚙️ Configuration

Navigate to **Settings** (gear icon in sidebar).

| Option | Description |
|---|---|
| **AgnesCode path** | Custom path to AgnesCode config directory (default: `%APPDATA%\AgnesCode`) |
| **API URL** | Current API endpoint, with copy button |
| **API Key** | Auto‑extracted access token, with copy button |
| **Local proxy** | Enable to start an OpenAI‑compatible proxy server |
| **Proxy port** | Default `58968` |
| **Theme** | Light glassmorphism |
| **Language** | Chinese |

### Using the proxy with other tools

```text
API Base URL: http://localhost:58968/v1
API Key:      (injected automatically, any value works)
```

---

## 🏗️ Tech Stack

| Layer | Technology |
|---|---|
| **Desktop framework** | [Wails v2](https://wails.io) (Go → native Windows) |
| **Backend** | Go — credential extraction, API client, diagnostics, logger, settings |
| **Frontend** | React 19 + TypeScript + Vite |
| **Styling** | CSS glassmorphism (backdrop-filter) + gradient + animations |
| **Encryption** | Windows DPAPI (`CryptUnprotectData`) + AES-256-GCM |
| **System tray** | [getlantern/systray](https://github.com/getlantern/systray) |
| **Binary** | Single ~12 MB exe, no runtime dependencies |

### Project structure

```
agnes-client/
├── main.go                 # Entry point + system tray
├── app.go                  # Wails bindings (20+ methods)
├── api/                    # OpenAI-compatible HTTP/SSE client
├── extractor/              # DPAPI + AES-GCM session decryption
├── diagnostics/            # Self‑checks + model probing
├── settings/               # JSON persistent config
├── logger/                 # Ring‑buffer log + Wails event push
└── frontend/src/
    ├── App.tsx / App.css   # Router + glassmorphism theme
    └── components/         # Sidebar / Dashboard / Chat / Diagnostics / LogViewer / Settings
```

---

## 🔐 Security

- All DPAPI decryption and token handling happen locally, zero data uploaded
- Session token stays in process memory, never written to disk
- Source code is fully auditable in `extractor/` and `api/`

---

## 📄 License

MIT
