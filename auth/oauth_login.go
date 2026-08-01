package auth

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"html"
	"net/http"
	"os/exec"
	"sync"
	"time"
)

// NewState 生成密码学随机的 OAuth state（防 CSRF / 回调注入）。
func NewState() string {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		// crypto/rand 失败时不应继续登录流程
		panic("failed to generate OAuth state: " + err.Error())
	}
	return hex.EncodeToString(b)
}

const (
	CallbackPort = 58969
)

type OAuthLoginManager struct {
	mu     sync.Mutex
	server *http.Server
	codeCh chan callbackResult
}

type callbackResult struct {
	Code  string
	State string
	Err   error
}

func NewOAuthLoginManager() *OAuthLoginManager {
	return &OAuthLoginManager{
		codeCh: make(chan callbackResult, 1),
	}
}

func (m *OAuthLoginManager) Start() error {
	EnsureProtocolRegistered()
	m.StartPolling()
	return nil
}

func (m *OAuthLoginManager) Stop() error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.server != nil {
		m.server.Close()
		m.server = nil
	}
	return nil
}

func (m *OAuthLoginManager) GetLoginURL(state string, authManager *Manager) (string, string) {
	if state == "" {
		state = NewState()
	}
	return authManager.BuildLoginURL(state), state
}

func (m *OAuthLoginManager) WaitForResult(timeout time.Duration) (code, state string, err error) {
	select {
	case result := <-m.codeCh:
		if result.Err != nil {
			return "", "", result.Err
		}
		return result.Code, result.State, nil
	case <-time.After(timeout):
		return "", "", fmt.Errorf("OAuth login timed out after %v", timeout)
	}
}

func (m *OAuthLoginManager) Cancel() {
	m.Stop()
}

// StartPolling polls for signal files from other instances.
func (m *OAuthLoginManager) StartPolling() {
	go func() {
		ticker := time.NewTicker(200 * time.Millisecond)
		defer ticker.Stop()
		for range ticker.C {
			url, err := CheckCallbackSignal()
			if err == nil && url != "" {
				fmt.Printf("[OAuth] 收到信号文件回调: %s\n", RedactCallbackURL(url))
				m.HandleCallbackURL(url)
			}
		}
	}()
}

// KillAgnesCode kills all AgnesCode processes to prevent it from intercepting the agnes:// callback.
func KillAgnesCode() {
	debugLog("[Login] Killing AgnesCode processes...")
	exec.Command("taskkill", "/F", "/IM", "AgnesCode.exe").Run()
	// Also kill any Electron child processes that might be AgnesCode
	exec.Command("taskkill", "/F", "/IM", "electron.exe").Run()
	time.Sleep(500 * time.Millisecond)
	debugLog("[Login] AgnesCode processes killed")
}

// LaunchBrowser opens the system browser with an isolated profile for login.
func (m *OAuthLoginManager) LaunchBrowser(loginURL string, state string) error {
	m.Stop()
	m.codeCh = make(chan callbackResult, 1)

	// Kill AgnesCode first to prevent it from intercepting the agnes:// callback
	KillAgnesCode()

	// Re-register our protocol handler (in case AgnesCode re-registered it)
	EnsureProtocolRegistered()

	// Open the system browser with isolated profile
	if err := OpenLoginURL(loginURL); err != nil {
		m.Stop()
		return fmt.Errorf("failed to open browser: %w", err)
	}

	return nil
}

func (m *OAuthLoginManager) handleCallback(w http.ResponseWriter, r *http.Request) {
	code := r.URL.Query().Get("code")
	state := r.URL.Query().Get("state")

	if code == "" {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprintf(w, `<!DOCTYPE html><html><head><meta charset="utf-8"><title>登录失败</title>
<style>body{font-family:system-ui;display:flex;justify-content:center;align-items:center;height:100vh;margin:0;background:#f0f2f5}
.box{text-align:center;padding:40px;background:white;border-radius:12px;box-shadow:0 2px 12px rgba(0,0,0,0.1)}</style></head>
<body><div class="box"><h2 style="color:#ef4444">授权失败</h2><p>未收到授权码，请重试。</p>
<script>setTimeout(function(){window.close()},3000)</script></div></body></html>`)
		return
	}

	// Send code to the waiting goroutine
	select {
	case m.codeCh <- callbackResult{Code: code, State: state}:
	default:
	}

	// Show success page and auto-close
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	safeCode := html.EscapeString(code[:min(8, len(code))])
	fmt.Fprintf(w, `<!DOCTYPE html><html><head><meta charset="utf-8"><title>登录成功</title>
<style>body{font-family:system-ui;display:flex;justify-content:center;align-items:center;height:100vh;margin:0;background:#f0f2f5}
.box{text-align:center;padding:40px;background:white;border-radius:12px;box-shadow:0 2px 12px rgba(0,0,0,0.1)}
.check{font-size:48px;margin-bottom:12px}</style></head>
<body><div class="box"><div class="check">&#10004;</div>
<h2 style="color:#22c55e">登录成功</h2><p>授权码已获取 (%s...)</p>
<p style="color:#94a3b8;font-size:13px">此窗口将自动关闭</p>
<script>setTimeout(function(){window.close()},2000)</script></div></body></html>`, safeCode)

	// Shut down the server after a short delay
	go func() {
		time.Sleep(3 * time.Second)
		m.Stop()
	}()
}

// HandleCallbackURL is called when the agnes:// protocol handler receives a callback.
func (m *OAuthLoginManager) HandleCallbackURL(callbackURL string) error {
	code, state, err := ParseCallbackURL(callbackURL)
	if err != nil {
		return err
	}

	select {
	case m.codeCh <- callbackResult{Code: code, State: state}:
	default:
	}

	return nil
}
