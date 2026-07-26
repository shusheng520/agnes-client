# Reverse Engineering Report

> Agnes Code internals discovered through static analysis of the Electron application and network protocol observation.

---

## Table of Contents

1. [Overview](#1-overview)
2. [Electron Application Analysis](#2-electron-application-analysis)
3. [Agnesd Backend Process](#3-agnesd-backend-process)
4. [Session Encryption & Storage](#4-session-encryption--storage)
5. [API Architecture](#5-api-architecture)
6. [Authentication Protocol](#6-authentication-protocol)
7. [Network Protocol](#7-network-protocol)
8. [Windows Credential Manager](#8-windows-credential-manager)
9. [Frontend Bundles](#9-frontend-bundles)

---

## 1. Overview

Agnes AI provides an AI coding assistant as a desktop application called **AgnesCode**, built on Electron. This project reverse engineers the following aspects of AgnesCode:

- **Encrypted session storage** — DPAPI + AES-256-GCM local authentication persistence
- **API protocol** — OAuth flow, token exchange, chat completions
- **Backend architecture** — Dual-server model (BFF + AI API)
- **Credentials** — Windows Credential Manager storage for agnesd

All reverse engineering was performed through static analysis of the Electron renderer bundle and observation of network traffic between the official client and the API servers. **No proprietary source code is included in this project.**

---

## 2. Electron Application Analysis

### 2.1 Basic Information

| Property | Value |
|----------|-------|
| **Application** | AgnesCode |
| **Electron Version** | 41.0.0 |
| **Build Tool** | Vite |
| **Frontend Framework** | React |
| **Renderer Bundle** | `App-CjAEIVq1.js` (~6.4 MB) |
| **Main Process** | `.vite/build/main.js` (~1.7 MB) |
| **Backend Process** | `agnesd.exe` (~260 MB, Rust) |

### 2.2 Architecture

```
┌─────────────────────────────────────────────────────────────┐
│                   AgnesCode (Electron)                        │
│                                                               │
│  ┌─────────────────────┐  ┌───────────────────────────────┐  │
│  │  Main Process       │  │  Renderer Process              │  │
│  │  (main.js 1.7MB)    │  │  (App-CjAEIVq1.js 6.4MB)     │  │
│  │                     │  │                                │  │
│  │  - Spawn agnesd     │  │  - React UI                    │  │
│  │  - IPC bridge       │──│  - API calls via agnesd        │  │
│  │  - Auth callback    │  │  - Model list / chat           │  │
│  │  - Window mgmt      │  │  - Settings                    │  │
│  └─────────┬───────────┘  └────────────────────────────────┘  │
│            │                                                    │
│            ▼                                                    │
│  ┌─────────────────────────────────────────────────────────┐   │
│  │  agnesd.exe (Goose server 1.44.0, Rust) 260MB           │   │
│  │  - TLS on 127.0.0.1:{port}                              │   │
│  │  - Secret-Key authentication header                     │   │
│  │  - Proxies requests to upstream API                     │   │
│  └─────────────────────────────────────────────────────────┘   │
└─────────────────────────────────────────────────────────────┘
```

### 2.3 Key Discoveries from JS Bundle Analysis

The JavaScript bundle revealed:

1. **API Base URLs** (from `NEXT_PUBLIC_API_URL` / `NEXT_PUBLIC_NEW_API_URL`):
   ```javascript
   // Old API (Next.js proxy, deprecated in newer versions)
   "https://app.agnes-ai.com/api"
   
   // New API (direct AI API)
   "https://api.agnes-ai.com/api"
   ```

2. **Chat Endpoint** — Standard OpenAI-compatible format:
   ```javascript
   // POST to baseURL + /v1/chat/completions
   // Headers: Authorization: Bearer <token>
   // Body: { model, messages, stream, max_tokens }
   ```

3. **Model List Endpoint**:
   ```javascript
   // GET baseURL + /v1/models
   ```

4. **Two-Layer Authentication** — OAuth to BFF for user sessions, then the BFF exchanges for AI API tokens. The client never directly calls the AI API with user credentials.

5. **`k0()` URL Normalization** — The BFF URL string has `/v1` stripped via regex:
   ```javascript
   // k0 function: t.trim().replace(/\/v1\/?$/, "").replace(/\/+$/, "")
   ```

---

## 3. Agnesd Backend Process

### 3.1 Overview

`agnesd.exe` is a Rust binary (~260MB) that acts as a local proxy/agent between the Electron renderer and the upstream AI API.

### 3.2 Key Findings

| Property | Value |
|----------|-------|
| **Binary Location** | `D:\agnes\AgnesCode\resources\bin\agnesd.exe` |
| **Identity** | Fork of [Block's Goose server](https://github.com/block/goose) v1.44.0 |
| **Size** | ~260 MB (Rust static binary with all dependencies) |
| **Config** | `~/.agnes/config/config.yaml` |
| **TLS** | Self-signed certificate at `~/.agnes/config/tls/server.{key,pem}` |
| **Database** | SQLite at `~/.agnes/data/sessions/sessions.db` |
| **Port** | Dynamic (random), passed via environment variable |
| **Auth** | `X-Secret-Key` header + TLS certificate pinning |

### 3.3 Environment Variables

```
AGNES_SERVER__SECRET_KEY=<random_secret>
AGNES_PORT=<dynamic_port>
```

The secret key is randomly generated on first run and persisted in the config file. The Electron main process reads it and passes it to the renderer for API calls.

### 3.4 Self-Signed TLS

agnesd generates a self-signed TLS certificate on first launch. The Electron renderer **pins the certificate fingerprint** to prevent MITM attacks. This was the primary reason this project does **not** reuse agnesd — instead, it reimplements the API client layer to communicate directly with the upstream servers.

---

## 4. Session Encryption & Storage

### 4.1 Storage Location

| File | Path | Purpose |
|------|------|---------|
| **Local State** | `%APPDATA%\AgnesCode\Local State` | Chrome-format JSON with DPAPI-encrypted AES key |
| **Session File** | `%APPDATA%\AgnesCode\code-auth-session.v1` | Encrypted OAuth session data |

### 4.2 Encryption Chain

```
┌────────────────────────────────────────────────────────────────┐
│                    Decryption Chain                              │
│                                                                  │
│  Local State (JSON)                                              │
│  { "os_crypt": { "encrypted_key": "<base64>" } }                │
│         │                                                        │
│         ▼                                                        │
│  Base64 Decode → "DPAPI" prefix (5 bytes) + ciphertext           │
│         │                                                        │
│         ▼                                                        │
│  CryptUnprotectData (DPAPI) → AES-256-GCM Key (32 bytes)         │
│         │                                                        │
│         ▼                                                        │
│  Session File (binary)                                           │
│  [0x76, 0x31, 0x30] or [0x76, 0x31, 0x31] = "v10" / "v11"      │
│  [12 bytes nonce]                                                │
│  [ciphertext...]                                                 │
│  [16 bytes GCM authentication tag]                               │
│         │                                                        │
│         ▼                                                        │
│  AES-256-GCM Decrypt → JSON Session Data                         │
│  { accessToken, userInfo, bffPublicBaseUrl, ... }                │
└────────────────────────────────────────────────────────────────┘
```

### 4.3 Implementation

The decryption is implemented in [`extractor/`](../extractor/):

1. **`dpapi_windows.go`** — Thin wrapper around `crypt32.dll`'s `CryptUnprotectData`:
   ```go
   func DecryptDPAPI(ciphertext []byte) ([]byte, error) {
       // syscall.NewLazyDLL("crypt32").NewProc("CryptUnprotectData")
       // CRYPTPROTECT_UI_FORBIDDEN flag
   }
   ```

2. **`extractor.go`** — Orchestrates the full decryption:
   ```go
   func (e *AgnesExtractor) Extract() (*Session, error) {
       key, _ := e.extractKey(localStatePath)      // Step 1: DPAPI → AES key
       session, _ := e.decryptSession(sessionPath, key) // Step 2: AES-GCM → session
       return session, nil
   }
   ```

### 4.4 Session JSON Structure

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

## 5. API Architecture

### 5.1 Dual-Server Model

Agnes AI uses **two separate API servers** with distinct responsibilities:

```
┌──────────────┐     ┌──────────────────┐     ┌──────────────────┐
│  Desktop     │     │  BFF Server      │     │  AI API Server   │
│  Client      │────→│  agnes-code.     │────→│  api.agnes-      │
│  (Electron   │     │  agnes-ai.com    │     │  ai.com/api      │
│   or ours)   │     │                  │     │                  │
│              │     │  Auth            │     │  Chat            │
│              │     │  User management │     │  Models          │
│              │     │  Token exchange  │     │  Registration    │
│              │     │  Proxy layer     │     │  Credits         │
└──────────────┘     └──────────────────┘     └──────────────────┘
```

- **BFF (Backend for Frontend)**: `https://api-agnes-code.agnes-ai.com`
  - OAuth token exchange
  - Token refresh
  - User info retrieval
  - Some model listing endpoints

- **AI API Server**: `https://api.agnes-ai.com/api`
  - Chat completions (OpenAI-compatible)
  - Model listing
  - User registration/login
  - Credit/balance queries
  - All endpoints under `/v1/*` or `/v2/*`

### 5.2 Response Format

All API responses use a consistent wrapper format:

```json
{
  "code": "000000",
  "message": "success",
  "data": { ... }
}
```

Error responses use the same wrapper with non-zero codes:
```json
{
  "code": "000201",
  "message": "Resource not found",
  "data": {}
}
```

---

## 6. Authentication Protocol

### 6.1 OAuth Flow

```
┌──────────┐       ┌──────────────┐       ┌───────────────┐
│  Client  │       │  Auth Server │       │  BFF Server   │
│          │       │  app.agnes-  │       │  agnes-code.  │
│          │       │  ai.com      │       │  agnes-ai.com │
└────┬─────┘       └──────┬───────┘       └───────┬───────┘
     │                    │                        │
     │  1. Build Login URL                        │
     │  ──────────────────│                        │
     │                    │                        │
     │  2. Open Browser ──→                        │
     │     User logs in   │                        │
     │     Redirect back  │                        │
     │  ←─────────────────│                        │
     │  agnes://auth/callback?code=xxx&state=yyy   │
     │                    │                        │
     │  3. Exchange Code ──────────────────────────→│
     │                    │     POST /api/v1/code/  │
     │                    │     auth/exchange-code  │
     │                    │                        │
     │  ←──────────────────────────────────────────│
     │  { access_token, user_info, ... }           │
     │                    │                        │
```

### 6.2 Token Refresh

```
POST https://api-agnes-code.agnes-ai.com/api/v1/user/refresh-token
Authorization: Bearer <expired_token>

Response: { code: "000000", data: { access_token: "<new_token>" } }
```

### 6.3 Authentication Data Flow

```
OAuth Login → BFF Token → Session Storage → API Calls
     │            │             │                │
     │            │             │                ▼
     │            │             │       Chat / Models / Credits
     │            │             │       Header: Authorization: Bearer <token>
     │            │             │
     │            │             ▼
     │            │      settings.json (encrypted at rest via DPAPI)
     │            │
     │            ▼
     │      In-memory auth.Manager
     │
     ▼
Windows Credential Manager (agnesecrets.agnes)
Also stores AGNES_AI_API_KEY JWT for agnesd
```

---

## 7. Network Protocol

### 7.1 Chat Completion

```http
POST /v1/chat/completions HTTP/1.1
Host: api.agnes-ai.com
Authorization: Bearer eyJ...
Content-Type: application/json

{
  "model": "gpt-4o",
  "messages": [
    { "role": "user", "content": "Hello" }
  ],
  "stream": true,
  "max_tokens": 4096
}
```

Response (SSE stream):
```
data: {"id":"...","object":"chat.completion.chunk","choices":[{"index":0,"delta":{"role":"assistant","content":""},"finish_reason":null}]}

data: {"id":"...","object":"chat.completion.chunk","choices":[{"index":0,"delta":{"content":"Hello"},"finish_reason":null}]}

data: {"id":"...","object":"chat.completion.chunk","choices":[{"index":0,"delta":{},"finish_reason":"stop"}]}

data: [DONE]
```

### 7.2 Multi-Image Message

```json
{
  "role": "user",
  "content": [
    { "type": "text", "text": "Describe these images" },
    { "type": "image_url", "image_url": { "url": "data:image/jpeg;base64,..." } },
    { "type": "image_url", "image_url": { "url": "data:image/png;base64,..." } }
  ]
}
```

---

## 8. Windows Credential Manager

### 8.1 Storage Location

The agnesd process stores API keys in the Windows Credential Manager under the target name `secrets.agnes`.

### 8.2 Data Format

```json
{
  "AGNES_AI_API_KEY": "eyJhbGciOiJSUzI1NiIsInR5cCI6IkpXVCJ9...",
  "other_keys": "..."
}
```

### 8.3 Access Method

```go
// advapi32.dll CredReadW with CRED_TYPE_GENERIC
// Target: "secrets.agnes"
// Returns CREDENTIAL blob → JSON parse
```

This credential is stored by agnesd on first startup and can be read independently of the OAuth session. It provides a JWT token that can directly query the credits/balance API, without requiring a full OAuth login.

---

## 9. Frontend Bundles

### 9.1 Bundle Structure

| File | Size | Purpose |
|------|------|---------|
| `.vite/build/main.js` | ~1.7 MB | Electron main process |
| `.vite/build/App-CjAEIVq1.js` | ~6.4 MB | React renderer bundle |
| `resources/bin/agnesd.exe` | ~260 MB | Rust backend binary |

### 9.2 Extracted API Routes

From the renderer bundle analysis, the following API routes were identified:

| Route | Method | Called From |
|-------|--------|-------------|
| `/api/v1/code/auth/exchange-code` | POST | Auth flow |
| `/api/v1/user/refresh-token` | POST | Token refresh |
| `/api/v1/user/info` | GET | User profile |
| `/api/v1/models` | GET | Model listing |
| `/api/v1/chat/completions` | POST | Chat |
| `/api/v1/user/code/send` | POST | Registration |
| `/api/v1/user/register` | POST | Registration |
| `/api/v1/user/login` | POST | Registration |
| `/api/v1/user/issue-authorization-code` | POST | Registration |
| `/api/v2/subscription/credits-balance` | GET | Credits |

---

## Disclaimer

This reverse engineering was conducted solely for the purpose of **achieving interoperability** with the Agnes AI service. No proprietary source code, assets, or trade secrets from AgnesCode are included in this repository. All API endpoints were discovered through:

1. Static analysis of the minified JavaScript renderer bundle
2. Network traffic observation between the official client and API servers
3. Analysis of encrypted local storage formats

The decryption implementation in `extractor/` applies only to the user's **own locally stored data** and requires physical access to the Windows machine where the session was created.
