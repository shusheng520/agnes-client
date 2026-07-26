# Architecture Document

> Agnes Client — Architectural Overview & Design Decisions

---

## Table of Contents

1. [System Architecture](#1-system-architecture)
2. [Package Architecture](#2-package-architecture)
3. [Authentication Flow](#3-authentication-flow)
4. [Chat Data Flow](#4-chat-data-flow)
5. [Account Registration Pipeline](#5-account-registration-pipeline)
6. [Account Rotation Engine](#6-account-rotation-engine)
7. [Local Proxy Design](#7-local-proxy-design)
8. [Monitoring System](#8-monitoring-system)
9. [Conversation History](#9-conversation-history)
10. [Session Extraction](#10-session-extraction)
11. [Configuration & Persistence](#11-configuration--persistence)
12. [Frontend Architecture](#12-frontend-architecture)
13. [IPC & Event System](#13-ipc--event-system)

---

## 1. System Architecture

### 1.1 High-Level Overview

Agnes Client is a **Wails v2** desktop application that bridges a **Go backend** with a **React/TypeScript frontend** via the Windows WebView2 runtime. The Go backend handles all business logic, HTTP communication, and system-level operations, while the frontend provides the user interface.

```
┌────────────────────────────────────────────────────────────────────────────┐
│                          Agnes Client Process                              │
│                                                                            │
│  ┌──────────────────────────────┐  ┌────────────────────────────────────┐ │
│  │      WebView2 Runtime        │  │          Go Backend                │ │
│  │         (Chromium)           │  │                                    │ │
│  │                              │  │  ┌────────────┐ ┌───────────────┐  │ │
│  │  ┌────────────────────┐      │  │  │  app.go    │ │  api/client   │  │ │
│  │  │  React App         │      │  │  │ (orchestr.)│ │  (HTTP/SSE)   │  │ │
│  │  │                    │ ←─bind─→  └────────────┘ └───────┬───────┘  │ │
│  │  │  State-driven      │      │  │  ┌────────────┐         │         │ │
│  │  │  Router            │      │  │  │  auth/     │    ┌────▼────┐    │ │
│  │  │  8 page components │      │  │  │  settings/ │    │  Proxy  │    │ │
│  │  │                    │ events─→  │  │  rotator/  │    │ :58968  │    │ │
│  │  │  Wails Bindings    │      │  │  │  logger/   │    └─────────┘    │ │
│  │  │  Wails Events API  │      │  │  │  monitor/  │                  │ │
│  │  └────────────────────┘      │  │  │  conv/     │                  │ │
│  └──────────────────────────────┘  │  │  diag/     │                  │ │
│                                     │  │  extract/ │                  │ │
│                                     │  └────────────┘                  │ │
│                                     └────────────────────────────────────┘ │
└────────────────────────────────────────────────────────────────────────────┘
         │                                         │
         ▼                                         ▼
  ┌───────────────┐                       ┌─────────────────┐
  │  BFF Server   │                       │  AI API Server  │
  │  agnes-code.  │                       │  api.agnes-     │
  │  agnes-ai.com │                       │  ai.com/api     │
  │  (auth/user)  │                       │  (chat/models)  │
  └───────────────┘                       └─────────────────┘
```

### 1.2 Design Decisions

| Decision | Rationale |
|----------|-----------|
| **Wails over Electron** | Single binary (~12MB vs 150MB+), lower memory usage, Go performance for crypto/syscalls |
| **No external state library** | App complexity doesn't warrant Redux/Zustand; prop drilling is manageable |
| **No external UI library** | Unique glassmorphism design would be constrained by component libraries |
| **State-driven routing** | Only 8 pages, no deep-linking needed; switch statement is simpler than React Router |
| **Go as backend language** | Native Windows API access (DPAPI, registry, credential manager), excellent crypto support |

---

## 2. Package Architecture

### 2.1 Package Dependency Graph

```
main (app.go)
  │
  ├── api          → HTTP client (models, chat, credits)
  ├── auth         → OAuth, session, DPAPI extraction
  ├── settings     → Persistent JSON config
  ├── conversation → Chat history JSON store
  ├── logger       → Ring-buffer logger
  ├── monitor      → Request metrics aggregator
  ├── proxy        → Local HTTP reverse proxy
  ├── rotator      → Account rotation engine
  ├── diagnostics  → Health checks + model probing
  ├── register     → Account registration pipeline
  │   └── email    → Temp email providers (6 implementations)
  └── extractor    → AgnesCode session decryption
```

### 2.2 Package Responsibilities

| Package | Responsibility | Key Types | Dependencies |
|---------|---------------|-----------|--------------|
| `api` | HTTP client to upstream APIs | `Client`, `ChatRequest`, `Model` | Standard library |
| `auth` | Authentication & session management | `Manager`, `Session`, `OAuthLoginManager` | Standard library |
| `settings` | Persistent config storage | `Manager`, `Settings`, `StoredSession` | Standard library |
| `conversation` | Chat history CRUD | `Store`, `Conversation`, `Message` | Standard library |
| `logger` | In-memory ring-buffer logging | `Logger`, `Entry` | Standard library |
| `monitor` | Request metrics aggregation | `Monitor`, `Snapshot`, `Record` | Standard library |
| `proxy` | Local HTTP reverse proxy | `Server` | Standard library |
| `rotator` | Circular account rotation | `Rotator`, `Account`, `Status` | Standard library |
| `diagnostics` | Health checks & model probing | `Checker`, `Prober` | `api`, `extractor` |
| `register` | Auto account registration | `RegisterOne()`, `Result` | `email`, `api` |
| `register/email` | Temp email provider abstraction | `Provider` interface + 6 impls | Various HTTP APIs |
| `extractor` | DPAPI + AES-GCM session extraction | `AgnesExtractor`, `Session` | `crypt32.dll` |

---

## 3. Authentication Flow

### 3.1 OAuth Login (7 Steps)

```
Step 1: Generate cryptographically random state string
Step 2: Build OAuth URL:
         https://app.agnes-ai.com/login
           ?client=agnes-code
           &redirect_uri=agnes://auth/callback
           &state=<random_state>
Step 3: Kill existing AgnesCode process (prevents callback interception)
         → taskkill /F /IM AgnesCode.exe
Step 4: Launch browser in isolated temp profile:
         → Chrome: --user-data-dir=%TEMP%\agnes-login-<rand> --no-first-run
         → Edge fallback
Step 5: Wait for callback on dual channels:
         → TCP IPC (127.0.0.1:18888) — primary
         → Signal file (%TEMP%\agnes-oauth-callback.txt) — fallback
Step 6: Exchange authorization code for tokens:
         POST https://api-agnes-code.agnes-ai.com/api/v1/code/auth/exchange-code
         Body: { code, redirect_uri, state, client_id }
         Response: { code: "000000", data: { access_token, user_info, bff_public_base_url } }
Step 7: Persist session:
         → Store in auth.Manager (in-memory)
         → Save to settings.json (disk)
         → Sync to rotator
         → Emit 'login-result' event to frontend
```

### 3.2 Token Refresh

```
When API returns 401 or explicitly called:
  POST https://api-agnes-code.agnes-ai.com/api/v1/user/refresh-token
  Header: Authorization: Bearer <access_token>
  Response: { code: "000000", data: { access_token: "<new_token>" } }
  
  → Update auth.Manager session
  → Update api.Client with new token
```

### 3.3 Single-Instance Protection

```
On startup:
  1. Try TCP connect to 127.0.0.1:18888
     → Success: send callback URL, exit
     → Failure: start TCP server, continue
  2. Write signal file with PID
  3. OS-level file lock on lockfile
```

### 3.4 Protocol Registration

```
Windows Registry:
  HKCR\agnes
    URL Protocol = ""
    shell\open\command = "agnes-client.exe" "%1"
  
Registered at startup, ensures OAuth callback is routed to this app.
```

---

## 4. Chat Data Flow

### 4.1 Sequence

```
Frontend                          Go Backend                       API Server
   │                                   │                               │
   │  sendMessage()                    │                               │
   │  buildMessagesJson()              │                               │
   │                                   │                               │
   │  ChatStream(model, json, cb) ────→│                               │
   │                                   │  ensureClient()               │
   │                                   │  parse messages JSON          │
   │                                   │                               │
   │                                   │  POST /chat/completions ──────→│
   │                                   │  (or /v1/... /api/v1/...)     │
   │                                   │                               │
   │                                   │  ← SSE stream ────────────────│
   │                                   │  data: {...}                  │
   │                                   │  data: {...}                  │
   │                                   │  data: [DONE]                 │
   │                                   │                               │
   │  onChunk(content) ────────────────│                               │
   │  setMessages() updates typing     │                               │
   │                                   │                               │
   │  setMessages() final assistant    │                               │
   │  SaveConversation() ────────────→│  persist JSON → disk           │
   │                                   │                               │
```

### 4.2 Multi-Path Fallback

The chat endpoint is tried across 2 base URLs × 4 paths = 8 combinations:

| # | Base URL | Path |
|---|----------|------|
| 1 | `https://api-agnes-code.agnes-ai.com` (BFF) | `/chat/completions` |
| 2 | ↑ | `/v1/chat/completions` |
| 3 | ↑ | `/api/v1/chat/completions` |
| 4 | ↑ | `/api/chat/completions` |
| 5 | `https://api.agnes-ai.com/api` (AI API) | `/chat/completions` |
| 6 | ↑ | `/v1/chat/completions` |
| 7 | ↑ | `/api/v1/chat/completions` |
| 8 | ↑ | `/api/chat/completions` |

### 4.3 SSE Stream Parsing

```
Response format:
  data: {"choices":[{"delta":{"content":"Hello"}}]}
  data: {"choices":[{"delta":{"content":" world"}}]}
  data: [DONE]

Parser:
  bufio.Scanner → line-by-line
  Skip lines without "data: " prefix
  Trim "data: " prefix
  If "[DONE]" → break
  JSON parse Delta → accumulate full content → callback per chunk
```

---

## 5. Account Registration Pipeline

### 5.1 7-Step Flow

```
┌─────────────────────────────────────────────────────────────────────┐
│                    Registration Pipeline                              │
│                                                                       │
│  ┌─────────┐  ┌─────────┐  ┌─────────┐  ┌─────────┐                 │
│  │ Step 1  │  │ Step 2  │  │ Step 3  │  │ Step 4  │                 │
│  │ Create  │─→│ Send    │─→│ Wait    │─→│ Register │                 │
│  │ Temp    │  │ Verify  │  │ For     │  │ Account  │                 │
│  │ Email   │  │ Code    │  │ Code    │  │          │                 │
│  └─────────┘  └─────────┘  └─────────┘  └────┬─────┘                 │
│                                                │                      │
│  ┌─────────┐  ┌─────────┐  ┌─────────┐        │                      │
│  │ Step 7  │  │ Step 6  │  │ Step 5  │        │                      │
│  │ Exchange│←─│ Issue   │←─│ Login   │◄───────┘                      │
│  │ For BFF │  │ Auth    │  │         │                                │
│  │ Token   │  │ Code    │  │         │                                │
│  └────┬────┘  └─────────┘  └─────────┘                                │
│       │                                                               │
│       ▼                                                               │
│  Save to settings.json → Sync to rotator → UI notification            │
└─────────────────────────────────────────────────────────────────────┘
```

### 5.2 API Endpoints Used

| Step | Endpoint | Method |
|------|----------|--------|
| 2 | `POST https://api.agnes-ai.com/api/v1/user/code/send` | JSON `{email, scene, client_id}` |
| 4 | `POST https://api.agnes-ai.com/api/v1/user/register` | JSON `{email, password, code, client_id}` |
| 5 | `POST https://api.agnes-ai.com/api/v1/user/login` | JSON `{email, password}` |
| 6 | `POST https://api.agnes-ai.com/api/v1/user/issue-authorization-code` | Bearer Token auth |
| 7 | `POST https://api-agnes-code.agnes-ai.com/api/v1/code/auth/exchange-code` | JSON `{code, ...}` |

### 5.3 Email Provider Architecture

```
Provider Interface:
  CreateEmail(ctx) → (email, token, error)
  WaitForCode(ctx, email, token, timeout) → (code, error)

Implementations:
  catchmail.io  → Free, no API key needed
  duckmail.sbs  → Mail.tm compatible, configurable base URL
  cloudflare    → Cloudflare Worker with API key auth
  cloudmail     → Self-hosted, requires admin credentials
  mailnest.top  → Paid, Outlook temp mail, requires API key
  yyds.215.im   → Paid, requires API key or JWT
```

---

## 6. Account Rotation Engine

### 6.1 Overview

The `rotator` package manages a circular list of accounts. When the active account's credit balance drops below a configurable threshold, the rotator automatically switches to the next account with sufficient balance.

### 6.2 Data Structure

```go
type Rotator struct {
    accounts  []Account    // Circular list of all accounts
    current   int          // Index of active account
    threshold float64      // Credit balance threshold
    enabled   bool         // Auto-switch enabled
    exhausted bool         // All accounts checked, none available
}
```

### 6.3 Rotation Algorithm

```
advancedPastThreshold(creditsMap):
  1. Start from current + 1 (next account)
  2. For each account in circular order:
     balance = creditsMap[account.UserID]
     if balance > threshold:
       → switch to this account
       → reset exhausted flag
       → return account
  3. If no account found:
     → set exhausted = true
     → return nil (all accounts depleted)
```

### 6.4 Auto-Switch Flow

```
30-second poll loop:
  1. Query credits for ALL accounts (GetAllAccountsCredits)
  2. Build creditsMap: { userID: totalBalance }
  3. Get current account balance
  4. If balance <= threshold:
     → rotator.AdvancePastThreshold(creditsMap)
     → If next account found:
       → Update auth.Manager session
       → Update api.Client
       → Update proxy credentials
       → Save activeUserID to settings
       → Emit 'auto-switch-event' to frontend
```

---

## 7. Local Proxy Design

### 7.1 Purpose

The local proxy provides an OpenAI API-compatible endpoint that other tools (OpenCat, NextChat, Cursor, etc.) can use. It automatically injects the current session's Bearer token, so external tools don't need to manage tokens.

### 7.2 Request Flow

```
External Tool                          Proxy Server                       Upstream
     │                                     │                                │
     │  POST /v1/chat/completions           │                                │
     │  Header: Authorization: sk-xxx       │                                │
     │  Body: { model, messages, ... } ────→│                                │
     │                                     │  Strip /v1 prefix              │
     │                                     │  → /chat/completions           │
     │                                     │  Replace Authorization header  │
     │                                     │  → Bearer <real_token>         │
     │                                     │                                │
     │                                     │  POST /chat/completions ───────→│
     │                                     │  ←── Response ─────────────────│
     │                                     │                                │
     │  ←── Stream response ───────────────│                                │
```

### 7.3 Features

| Feature | Implementation |
|---------|---------------|
| **Auth injection** | Overwrites Authorization header with real session token |
| **Request monitoring** | `OnRequest` callback records metrics to `monitor` |
| **Graceful restart** | `Update()` for hot-reload of credentials without restart |
| **Health check** | `/health` endpoint returns "ok" |
| **Port config** | Configurable port (default 58968) |
| **Timeout** | Uses `http.DefaultTransport` (no artificial timeout) |

---

## 8. Monitoring System

### 8.1 Data Model

```go
type Record struct {
    AccountID, AccountUsername string
    Model, Source              string          // "app" or "proxy"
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
    Weight                     float64          // Proportion of total requests
    ModelStats                 map[string]int64 // Per-model request count
}

type Snapshot struct {
    Accounts  []AccountStats // Sorted by request count desc
    TotalReqs int
    TotalTokens int64
    PeriodSec int              // Elapsed seconds since last reset
}
```

### 8.2 Aggregation Logic

```
GetSnapshot():
  1. Group records by AccountID
  2. For each group:
     - Calculate totals (requests, tokens, successes, failures)
     - Calculate average response time
     - Count per-model stats
     - Calculate weight = accountRequests / totalRequests
  3. Sort by request count descending
  4. Return Snapshot with totals
```

**Weighted distribution** — each account's weight is displayed as a horizontal bar in the frontend monitor table, giving a visual indication of which accounts carry the most traffic.

---

## 9. Conversation History

### 9.1 Storage

Each conversation is stored as an individual JSON file:

```
%APPDATA%\AgnesClient\conversations\
├── 1a2b3c4d5e6f7a8.json
├── 2b3c4d5e6f7a8b9.json
└── ...
```

### 9.2 File Format

```json
{
  "id": "1a2b3c4d5e6f7a8",
  "title": "How to implement binary search",
  "pinned": false,
  "createdAt": 1722000000000,
  "updatedAt": 1722000123000,
  "messages": [
    { "role": "system", "content": "你好！我是 Agnes Client..." },
    { "role": "user", "content": "How to implement binary search?" },
    { "role": "assistant", "content": "Here's a binary search implementation..." }
  ]
}
```

### 9.3 CRUD Operations

| Operation | Implementation |
|-----------|---------------|
| **List** | Read all `.json` files in dir, sort by pinned first then UpdatedAt desc |
| **Create** | Generate hex ID from nanosecond timestamp, write with system greeting |
| **Save** | Overwrite file with updated messages + UpdatedAt |
| **Rename** | Update title field in-place |
| **Toggle Pin** | Toggle boolean, resort in list view |
| **Delete** | Remove file from disk |

### 9.4 Auto-Save Triggers

| Trigger | Timing |
|---------|--------|
| Assistant completes response | After final `[DONE]` SSE signal |
| Switch conversation | Before loading target conversation |
| Create new conversation | Before switching to empty conversation |
| Title auto-generation | From first user message (first 40 chars) |

---

## 10. Session Extraction

### 10.1 Architecture

The `extractor` package decrypts AgnesCode's locally stored OAuth session using a two-step decryption process:

```
Local State File                    Session File
(%APPDATA%\AgnesCode\               (%APPDATA%\AgnesCode\
 Local State)                        code-auth-session.v1)
        │                                    │
        │  JSON parse                        │  Binary read
        │  os_crypt.encrypted_key            │  Format: [3B header][12B nonce][ciphertext][16B GCM tag]
        ▼                                    ▼
  Base64 decode ──→ DPAPI decrypt ──→ AES Key (32 bytes)
        │                                    │
        └────────── AES-256-GCM ──────────────┘
                           │
                           ▼
                    Decrypted Session JSON
                    { accessToken, userInfo, bffPublicBaseUrl, ... }
```

### 10.2 Technical Details

| Component | Detail |
|-----------|--------|
| **DPAPI** | Windows `CryptUnprotectData` from `crypt32.dll` |
| **AES-GCM** | Nonce size: 12 bytes, Tag size: 16 bytes, No additional auth data |
| **Session versions** | Header bytes distinguish v10 (`0x76, 0x31, 0x30`) and v11 (`0x76, 0x31, 0x31`) |
| **Key derivation** | Encrypted key in Local State has "DPAPI" prefix after base64 decode |
| **Desktop client compatibility** | Also supports `code-auth-session.v1` in directory selected via Settings |

---

## 11. Configuration & Persistence

### 11.1 Settings File

**Location**: `%APPDATA%\AgnesClient\settings.json`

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

### 11.2 Conversation Directory

**Location**: `%APPDATA%\AgnesClient\conversations\`

Each conversation is a separate JSON file named `{id}.json`.

### 11.3 Windows Credential Manager

**Target**: `secrets.agnes` (Windows Credential Manager)

Stores the agnesd JWT API key, readable independently of the OAuth flow.

**JSON Format**:
```json
{
  "AGNES_AI_API_KEY": "eyJ...",
  ...other keys...
}
```

---

## 12. Frontend Architecture

### 12.1 Component Tree

```
<App>
  ├── <LogListener />          (invisible, event listener)
  ├── <Sidebar />              (navigation + auth state)
  │    8 nav items
  │    Status indicator
  │    Login/Logout buttons
  │
  └── <ErrorBoundary>
        └── [page switch]
              ├── <Dashboard>
              │     Hero section
              │     Stat tiles (4)
              │     Connection info
              │     <CreditsBalance>
              │     Diagnostics summary
              │     Quick actions
              │
              ├── <Chat>
              │     <conv-sidebar>
              │       New conversation
              │       Conversation list (pin/rename/delete)
              │     <chat-main>
              │       Header (title + clear)
              │       Messages (user/assistant/system)
              │       Image attachments
              │       Input bar
              │       Model selector (dropup)
              │
              ├── <AccountPool>
              │     Metrics (5 cards)
              │     Charts (Donut + Trend)
              │     Account cards (MiniRing + info + actions)
              │     Auto-switch config
              │
              ├── <Monitor>
              │     Metrics (6 cards)
              │     Request table (12 columns)
              │
              ├── <Register>
              │     Control panel
              │     Email provider config
              │     Progress bar + log
              │     Results list
              │
              ├── <Diagnostics>
              │     Path selector
              │     Health checks (6 items)
              │     Model probing table
              │
              ├── <Settings>
              │     Path config
              │     API info
              │     Proxy config
              │     UI preferences
              │
              └── <LogViewer>
                    Filter chips
                    Search input
                    Log entries
```

### 12.2 State Management

No external state management library. State is managed via:

| Mechanism | Usage |
|-----------|-------|
| `useState` | Component-local state (messages, models, accounts, etc.) |
| `useEffect` | Side effects (data fetching, event subscriptions, timers) |
| `useCallback` | Stable function references for event handlers |
| `useRef` | DOM references (chat scroll, file input) + mutable values (abort flag) |
| `useMemo` | Derived/computed values |
| Props | Parent→child data flow |
| Wails Events | Backend→frontend real-time push |
| `localStorage` | AccountPool: credit history trend data |

### 12.3 CSS Design System

**Design Tokens** — defined as CSS custom properties in `:root`:

| Token | Value | Usage |
|-------|-------|-------|
| `--ink` | `#0f172a` | Darkest text |
| `--text` | `#334155` | Body text |
| `--muted` | `#64748b` | Secondary text |
| `--faint` | `#94a3b8` | Placeholder text |
| `--accent` | `#2563eb` | Primary blue |
| `--accent-2` | `#7c3aed` | Secondary purple |
| `--surface` | `rgba(255,255,255,0.72)` | Glass card background |
| `--line` | `#e2e8f0` | Border color |
| `--r-sm/md/lg` | `6/10/14px` | Border radius scale |

**Glassmorphism Implementation**:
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

## 13. IPC & Event System

### 13.1 Wails Bindings (Synchronous Calls)

Frontend calls Go methods directly:

```typescript
import { ListModels, ChatStream } from '../../wailsjs/go/main/App';

// Simple call
const models = await ListModels();

// Callback-based call (streaming)
const result = await ChatStream(model, json, (chunk) => {
    // Called on each SSE chunk
});
```

### 13.2 Wails Events (Real-Time Push)

Backend pushes events to frontend:

```go
wailsRuntime.EventsEmit(a.ctx, "event-name", payload)
```

Frontend listens:

```typescript
import { EventsOn, EventsOff } from '../../wailsjs/runtime';

useEffect(() => {
    const handler = (data) => { /* handle event */ };
    EventsOn('event-name', handler);
    return () => EventsOff('event-name');
}, []);
```

### 13.3 Event Catalog

| Event | Direction | Frequency | Content |
|-------|-----------|-----------|---------|
| `log-entry` | Backend → Frontend | High (every log line) | `{time, level, message}` |
| `login-result` | Backend → Frontend | Once per login | `{success, user?, error?}` |
| `credits-update` | Backend → Frontend | Every 60s | `AccountCredits[]` |
| `auto-switch-event` | Backend → Frontend | On each rotation | `{success, fromUserId, toUserId, reason}` |
| `auto-switch-status` | Backend → Frontend | On config change | `{enabled, threshold, exhausted}` |
| `auto-register-progress` | Backend → Frontend | Per registration step | `{current, total, step, email,...}` |
| `auto-register-done` | Backend → Frontend | Once per batch | `{results, successCount, totalCount}` |

### 13.4 Inter-Process Communication (IPC)

Used for single-instance protocol callback:

```
Second Instance:
  Parses agnes:// URL from command line
  → Sends to first instance via TCP 127.0.0.1:18888
  → Exits

First Instance (TCP Server):
  Receives URL on TCP socket
  → Parses code + state
  → Completes OAuth flow
```

**Fallback Chain**: TCP → Signal File (`%TEMP%\agnes-oauth-callback.txt`)

---

## Appendix: API Endpoint Reference

### AI API (`https://api.agnes-ai.com/api`)

| Method | Path | Purpose | Auth |
|--------|------|---------|------|
| GET | `/v1/models` | List AI models | Bearer token |
| POST | `/v1/chat/completions` | Streaming/non-streaming chat | Bearer token |
| POST | `/v1/user/code/send` | Send verification code | None |
| POST | `/v1/user/register` | Create account | None |
| POST | `/v1/user/login` | Authentication | None |
| POST | `/v1/user/issue-authorization-code` | Issue OAuth code | Bearer token |
| GET | `/v2/subscription/credits-balance` | Credit balance | Bearer token |

### BFF (`https://api-agnes-code.agnes-ai.com`)

| Method | Path | Purpose | Auth |
|--------|------|---------|------|
| POST | `/api/v1/code/auth/exchange-code` | Exchange OAuth code for token | None |
| POST | `/api/v1/user/refresh-token` | Refresh access token | Bearer token |
| GET | `/api/v1/user/info` | Get user profile | Bearer token |
| GET | `/api/v1/user/usage` | API usage stats (fallback chain) | Bearer token |
| GET | `/api/v1/user/subscription` | Subscription info (fallback) | Bearer token |
| GET | `/api/v1/user/quota` | Quota info (fallback) | Bearer token |
| GET | `/api/v1/user/credits` | Credits info (fallback) | Bearer token |
| GET | `/api/v1/user/billing` | Billing info (fallback) | Bearer token |

### Local Proxy (`http://localhost:{port}`)

| Method | Path | Upstream | Purpose |
|--------|------|----------|---------|
| ANY | `/v1/*` | BFF `/*` | OpenAI-compatible proxy |
| GET | `/health` | — | Health check → "ok" |
