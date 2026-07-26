# Security Policy

## Supported Versions

| Version | Supported |
|---------|-----------|
| Latest Release | ✅ |
| Development (main branch) | ⚠️ Limited |

## Reporting a Vulnerability

If you discover a security vulnerability, please **do not** open a public issue. Instead, report it privately.

Contact: [GitHub Issues](https://github.com/wuyiliu391-hub/agnes-client/issues) (mark as "security" in title)

Please include:
- Description of the vulnerability
- Steps to reproduce
- Potential impact
- Suggested fix (if any)

You should receive a response within 48 hours. If the vulnerability is confirmed, we will:
1. Work on a fix
2. Release a patched version
3. Credit the reporter (if desired)

## Security Design

### Credential Handling

| Concern | Mitigation |
|---------|------------|
| **API Token Storage** | Tokens are stored in `%APPDATA%\AgnesClient\settings.json`. No additional encryption is applied (relies on filesystem-level security). |
| **Process Memory** | Tokens are held in Go process memory. No secure memory wiping is implemented (standard Go memory management). |
| **Network** | All API communication uses HTTPS/TLS. The local proxy (HTTP) is bound to `127.0.0.1` only. |
| **Extracted Sessions** | Session decryption operates entirely locally. No data is transmitted externally. |

### Known Limitations

1. **settings.json encryption**: Session tokens in `settings.json` are stored as plaintext JSON. On a multi-user system or with malware access, tokens could be extracted. Future improvement: encrypt with DPAPI.

2. **No certificate pinning**: The HTTP client trusts system certificate authorities. In enterprise environments with MITM TLS proxies, this is expected behavior.

3. **Logging**: Debug logs (when enabled) may contain truncated token prefixes. Debug logging is disabled by default.

### Best Practices for Users

- Keep your Windows user account password-protected
- Use full-disk encryption (BitLocker)
- Do not share `%APPDATA%\AgnesClient\settings.json` or `code-auth-session.v1`
- Log out of unused sessions from the "Account Pool" page

## Dependency Security

| Dependency | Risk | Mitigation |
|------------|------|------------|
| Wails v2 | Low | Widely used, actively maintained |
| WebView2 | Low | Microsoft-maintained, auto-updated |
| React 19 | Low | Widely used, active community |
| getlantern/systray | Low | Minimal attack surface |
| Go standard library | Very Low | Google-maintained, audited |

## Bug Bounty

This project does not currently offer a bug bounty program. Security researchers are nonetheless encouraged to report vulnerabilities responsibly.
