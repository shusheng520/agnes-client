# Agnes Client

A desktop client for Agnes AI models. Automatically extracts credentials from the installed AgnesCode desktop app — no login required.

## How it works

1. Reads encrypted session from `%APPDATA%\AgnesCode\code-auth-session.v1`
2. Decrypts the AES-256-GCM key via Windows DPAPI (`CryptUnprotectData`)
3. Strips the `v10` header, extracts 12-byte nonce, authenticates and decrypts with AES-GCM
4. Uses the decrypted access token to call the Agnes Cloud API (OpenAI-compatible)

## Build

```bash
wails build
```

## Usage

Run `build/bin/agnes-client.exe`. The app auto-detects your AgnesCode login.

### CLI mode

```bash
# List models
node agnes.js models

# Chat
node agnes.js chat agnes-2.5-flash "Your message"

# Show token
node agnes.js token
```

## Tech Stack

- **Backend:** Go (Wails v2)
- **Frontend:** React + TypeScript (Vite)
- **Packaging:** Native Windows executable (~11MB)

## License

MIT
