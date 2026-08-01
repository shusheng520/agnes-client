package auth

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

const (
	DefaultBFF         = "https://api-agnes-code.agnes-ai.com"
	ClientID           = "agnes-code"
	RedirectURI        = "agnes://auth/callback"
	LoginURL           = "https://app.agnes-ai.com/login"
	ExchangePath       = "/api/v1/code/auth/exchange-code"
	RefreshPath        = "/api/v1/user/refresh-token"
)

var debugLogFile = filepath.Join(os.TempDir(), "agnes-client-debug.log")

func debugLog(msg string) {
	f, err := os.OpenFile(debugLogFile, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		return
	}
	defer f.Close()
	_, _ = f.WriteString(fmt.Sprintf("[%s] [auth] %s\n", time.Now().Format("15:04:05.000"), msg))
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

type UserInfo struct {
	ID           string `json:"id"`
	Username     string `json:"username"`
	Email        string `json:"email"`
	AuthProvider string `json:"auth_provider"`
}

type Session struct {
	AccessToken       string   `json:"accessToken"`
	UserInfo          UserInfo `json:"userInfo"`
	NewapiReady       bool     `json:"newapiReady"`
	NewapiInitialized bool     `json:"newapiInitialized"`
	BffPublicBaseURL  string   `json:"bffPublicBaseUrl"`
}

type exchangeRequest struct {
	Code        string `json:"code"`
	RedirectURI string `json:"redirect_uri"`
	State       string `json:"state"`
	ClientID    string `json:"client_id"`
}

type exchangeResponse struct {
	Code    string `json:"code"`
	Message string `json:"message,omitempty"`
	Data    *struct {
		AccessToken       string     `json:"access_token"`
		UserInfo          *UserInfo  `json:"user_info"`
		NewapiReady       *bool      `json:"newapi_ready"`
		NewapiInitialized *bool      `json:"newapi_initialized"`
		BffPublicBaseURL  *string    `json:"bff_public_base_url"`
	} `json:"data,omitempty"`
}

type refreshResponse struct {
	Code    string `json:"code"`
	Message string `json:"message,omitempty"`
	Data    *struct {
		AccessToken string `json:"access_token"`
	} `json:"data,omitempty"`
}

type Manager struct {
	mu      sync.Mutex
	session *Session
	bffURL  string
}

func New() *Manager {
	return &Manager{
		bffURL: DefaultBFF,
	}
}

func (m *Manager) SetBFFURL(bff string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	bff = strings.TrimRight(bff, "/")
	// Strip /v1 suffix like AgnesCode does (k0() function)
	// AgnesCode: t.trim().replace(/\/v1\/?$/, "").replace(/\/+$/, "")
	bff = strings.TrimSuffix(bff, "/v1")
	m.bffURL = bff
}

func (m *Manager) GetBFFURL() string {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.bffURL
}

func (m *Manager) BuildLoginURL(state string) string {
	v := url.Values{}
	v.Set("client", ClientID)
	v.Set("redirect_uri", RedirectURI)
	v.Set("state", state)
	return LoginURL + "?" + v.Encode()
}

func (m *Manager) ExchangeCode(code, state string) (*Session, error) {
	m.mu.Lock()
	bff := m.bffURL
	m.mu.Unlock()

	body := exchangeRequest{
		Code:        code,
		RedirectURI: RedirectURI,
		State:       state,
		ClientID:    ClientID,
	}

	payload, err := json.Marshal(body)
	if err != nil {
		return nil, fmt.Errorf("序列化交换请求失败: %w", err)
	}
	exchangeURL := bff + ExchangePath
	debugLog(fmt.Sprintf("ExchangeCode: POST %s, body=%s", exchangeURL, string(payload)))
	resp, err := http.Post(exchangeURL, "application/json", strings.NewReader(string(payload)))
	if err != nil {
		debugLog(fmt.Sprintf("ExchangeCode: HTTP error: %v", err))
		return nil, fmt.Errorf("交换请求失败: %w", err)
	}
	defer resp.Body.Close()

	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		debugLog(fmt.Sprintf("ExchangeCode: read error: %v", err))
		return nil, fmt.Errorf("读取交换响应失败: %w", err)
	}
	debugLog(fmt.Sprintf("ExchangeCode: HTTP %d, response=%s", resp.StatusCode, string(raw[:min(500, len(raw))])))
	var xr exchangeResponse
	if err := json.Unmarshal(raw, &xr); err != nil {
		debugLog(fmt.Sprintf("ExchangeCode: JSON parse error: %v", err))
		return nil, fmt.Errorf("解析交换响应失败: %w", err)
	}

	if xr.Code != "000000" || xr.Data == nil {
		msg := xr.Message
		if msg == "" {
			msg = fmt.Sprintf("交换失败 (HTTP %d)", resp.StatusCode)
		}
		debugLog(fmt.Sprintf("ExchangeCode: API error: %s", msg))
		return nil, fmt.Errorf("登录失败: %s", msg)
	}

	session := &Session{
		AccessToken:       xr.Data.AccessToken,
		NewapiReady:       true,
		NewapiInitialized: true,
		BffPublicBaseURL:  bff,
	}
	if xr.Data.UserInfo != nil {
		session.UserInfo = *xr.Data.UserInfo
	}
	if xr.Data.NewapiReady != nil {
		session.NewapiReady = *xr.Data.NewapiReady
	}
	if xr.Data.NewapiInitialized != nil {
		session.NewapiInitialized = *xr.Data.NewapiInitialized
	}
	if xr.Data.BffPublicBaseURL != nil {
		session.BffPublicBaseURL = *xr.Data.BffPublicBaseURL
	}

	m.mu.Lock()
	m.session = session
	m.mu.Unlock()

	return session, nil
}

func (m *Manager) RefreshToken() (*Session, error) {
	m.mu.Lock()
	session := m.session
	bff := m.bffURL
	m.mu.Unlock()

	if session == nil || session.AccessToken == "" {
		return nil, fmt.Errorf("未登录")
	}

	req, err := http.NewRequest("POST", bff+RefreshPath, nil)
	if err != nil {
		return nil, fmt.Errorf("构建刷新请求失败: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+session.AccessToken)

	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("刷新请求失败: %w", err)
	}
	defer resp.Body.Close()

	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("读取刷新响应失败: %w", err)
	}
	var rr refreshResponse
	if err := json.Unmarshal(raw, &rr); err != nil {
		return nil, fmt.Errorf("解析刷新响应失败: %w", err)
	}

	if rr.Code != "000000" || rr.Data == nil || rr.Data.AccessToken == "" {
		msg := rr.Message
		if msg == "" {
			msg = "刷新令牌失败"
		}
		return nil, fmt.Errorf("%s", msg)
	}

	m.mu.Lock()
	if m.session == nil {
		m.mu.Unlock()
		return nil, fmt.Errorf("会话已失效")
	}
	m.session.AccessToken = rr.Data.AccessToken
	session = m.session
	m.mu.Unlock()

	return session, nil
}

func (m *Manager) GetSession() *Session {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.session == nil {
		return nil
	}
	c := *m.session
	return &c
}

func (m *Manager) SetSession(s *Session) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.session = s
}

func (m *Manager) ClearSession() {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.session = nil
}
