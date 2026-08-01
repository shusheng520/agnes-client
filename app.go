package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"time"

	"agnes-client/api"
	"agnes-client/auth"
	"agnes-client/conversation"
	"agnes-client/diagnostics"
	"agnes-client/logger"
	"agnes-client/monitor"
	"agnes-client/proxy"
	"agnes-client/register"
	"agnes-client/register/email"
	"agnes-client/rotator"
	"agnes-client/settings"

	wailsRuntime "github.com/wailsapp/wails/v2/pkg/runtime"
)

type App struct {
	ctx          context.Context
	client       *api.Client
	authManager  *auth.Manager
	oauthManager *auth.OAuthLoginManager
	settings     *settings.Manager
	convStore    *conversation.Store
	log          *logger.Logger
	checker      *diagnostics.Checker
	prober       *diagnostics.Prober
	proxyServer  *proxy.Server
	rotator      *rotator.Rotator
	monitor      *monitor.Monitor
	autoRegisterCancel context.CancelFunc
	pollStop     chan struct{}
	creditsPollStop chan struct{}
}

func NewApp() *App {
	a := &App{
		authManager:  auth.New(),
		oauthManager: auth.NewOAuthLoginManager(),
		settings:     settings.NewManager(),
		convStore:    conversation.NewStore(filepath.Join(os.Getenv("APPDATA"), "AgnesClient", "conversations")),
		log:          logger.New(1000),
		checker:      diagnostics.NewChecker(),
		prober:       diagnostics.NewProber(),
		monitor:      monitor.New(10000),
	}
	a.proxyServer = proxy.New(a.log)
	// 初始化 rotator（空账号列表，后面 restoreSession 时会重新加载）
	a.rotator = rotator.New(nil, "")

	// 代理请求回调 → 写监控
	a.proxyServer.OnRequest = func(method, path string, statusCode int, durationMs int64) {
		// 代理层不知道当前账号，通过活跃 session 获取
		s := a.authManager.GetSession()
		userID := ""
		username := ""
		if s != nil {
			userID = s.UserInfo.ID
			username = s.UserInfo.Username
		}
		model := ""
		// 从 path 识别模型（简单处理）
		if path == "/chat/completions" {
			model = "proxy-chat"
		}
		a.monitor.Record(userID, username, model, "proxy", 0, 0, durationMs, statusCode < 500, "")
	}
	return a
}

func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
	a.log.OnEntry(func(e logger.Entry) {
		wailsRuntime.EventsEmit(a.ctx, "log-entry", e)
	})
	a.log.Info("应用启动")

	// Register agnes:// protocol and start OAuth manager
	if err := a.oauthManager.Start(); err != nil {
		a.log.Error("OAuth 初始化失败: %v", err)
	} else {
		a.log.Info("OAuth 登录管理器已就绪 (agnes:// 协议)")
	}

	s := a.loadSettings()
	if s.ProxyEnabled {
		if err := a.proxyServer.Start(s.ProxyPort); err != nil {
			a.log.Error("代理启动失败: %v", err)
		}
	}
}

// loadSettings reads the settings, logging read failures instead of hiding them.
func (a *App) loadSettings() *settings.Settings {
	cfg, err := a.settings.Load()
	if err != nil {
		a.log.Error("设置读取失败，沿用上次已知配置: %v", err)
	}
	return cfg
}

// saveSettings persists the settings, logging failures so they are not lost.
func (a *App) saveSettings(cfg *settings.Settings) error {
	if err := a.settings.Save(cfg); err != nil {
		a.log.Error("设置保存失败: %v", err)
		return err
	}
	return nil
}

func (a *App) initClient(baseURL, token string) {
	a.client = api.New(baseURL, token)
	a.proxyServer.Update(baseURL, token)
}

func (a *App) restoreSessionFromSettings() bool {
	cfg := a.loadSettings()
	if len(cfg.Sessions) == 0 {
		return false
	}
	activeID := cfg.ActiveUserID
	for _, stored := range cfg.Sessions {
		if activeID != "" && stored.UserID != activeID {
			continue
		}
		if stored.AccessToken == "" {
			continue
		}
		as := &auth.Session{
			AccessToken:      stored.AccessToken,
			BffPublicBaseURL: stored.BffPublicBaseURL,
			UserInfo: auth.UserInfo{
				ID:           stored.UserID,
				Username:     stored.Username,
				Email:        stored.Email,
				AuthProvider: stored.AuthProvider,
			},
			NewapiReady:       true,
			NewapiInitialized: true,
		}
		a.authManager.SetBFFURL(stored.BffPublicBaseURL)
		a.authManager.SetSession(as)
		// Use the normalized BFF URL from authManager (strips /v1)
		a.initClient(a.authManager.GetBFFURL(), stored.AccessToken)
		// ensure activeUserId is set
		if cfg.ActiveUserID == "" {
			cfg.ActiveUserID = stored.UserID
			a.saveSettings(cfg)
		}
		a.log.Info("已恢复登录会话: %s", stored.Username)
		a.syncRotator()
		// 如果之前启用了自动切换，恢复轮询
		if cfg.AutoSwitchEnabled {
			a.startAutoSwitchPoll()
		}
		return true
	}
	return false
}

func (a *App) ensureClient() error {
	if a.client != nil {
		return nil
	}

	if s := a.authManager.GetSession(); s != nil {
		a.log.Info("使用 OAuth 会话: %s", s.UserInfo.Username)
		a.authManager.SetBFFURL(s.BffPublicBaseURL)
		a.initClient(a.authManager.GetBFFURL(), s.AccessToken)
		return nil
	}

	if a.restoreSessionFromSettings() {
		return nil
	}

	return fmt.Errorf("未登录，请先通过浏览器登录")
}

func (a *App) persistSession() {
	s := a.authManager.GetSession()
	if s == nil || s.AccessToken == "" {
		return
	}
	cfg := a.loadSettings()
	stored := settings.StoredSession{
		AccessToken:      s.AccessToken,
		UserID:           s.UserInfo.ID,
		Username:         s.UserInfo.Username,
		Email:            s.UserInfo.Email,
		AuthProvider:     s.UserInfo.AuthProvider,
		BffPublicBaseURL: s.BffPublicBaseURL,
	}
	// update existing or append
	found := false
	for i, existing := range cfg.Sessions {
		if existing.UserID == stored.UserID {
			cfg.Sessions[i] = stored
			found = true
			break
		}
	}
	if !found {
		cfg.Sessions = append(cfg.Sessions, stored)
	}
	cfg.ActiveUserID = stored.UserID
	a.saveSettings(cfg)
	a.syncRotator()
}

// syncRotator 从 settings 同步账号列表到 rotator
func (a *App) syncRotator() {
	cfg := a.loadSettings()
	accounts := make([]rotator.Account, 0, len(cfg.Sessions))
	for _, s := range cfg.Sessions {
		accounts = append(accounts, rotator.Account{
			UserID:      s.UserID,
			Username:    s.Username,
			Email:       s.Email,
			AccessToken: s.AccessToken,
			BffURL:      s.BffPublicBaseURL,
		})
	}
	a.rotator.Reset(accounts, cfg.ActiveUserID)
	// 同步阈值设置
	a.rotator.SetEnabled(cfg.AutoSwitchEnabled)
	a.rotator.SetThreshold(cfg.AutoSwitchThreshold)
}

type SessionInfo struct {
	UserID     string `json:"userId"`
	Username   string `json:"username"`
	Email      string `json:"email"`
	ApiBaseURL string `json:"apiBaseUrl"`
}

func (a *App) RefreshSession() (*SessionInfo, error) {
	if err := a.ensureClient(); err != nil {
		return nil, err
	}
	s := a.authManager.GetSession()
	if s == nil {
		return nil, fmt.Errorf("未登录")
	}
	return &SessionInfo{
		UserID:     s.UserInfo.ID,
		Username:   s.UserInfo.Username,
		Email:      s.UserInfo.Email,
		ApiBaseURL: s.BffPublicBaseURL,
	}, nil
}

type ModelInfo struct {
	ID          string `json:"id"`
	Description string `json:"description"`
}

func (a *App) ListModels() ([]ModelInfo, error) {
	if err := a.ensureClient(); err != nil {
		return nil, err
	}
	models, err := a.client.ListModels()
	if err != nil {
		a.log.Error("模型列表获取失败: %v", err)
		return nil, err
	}
	result := make([]ModelInfo, len(models))
	for i, m := range models {
		result[i] = ModelInfo{ID: m.ID, Description: m.Description}
	}
	return result, nil
}

func (a *App) Chat(model string, messagesJson string) (string, error) {
	if err := a.ensureClient(); err != nil {
		return "", err
	}
	var messages []api.ChatMessage
	if err := json.Unmarshal([]byte(messagesJson), &messages); err != nil {
		return "", fmt.Errorf("消息格式错误: %v", err)
	}
	if len(messages) == 0 {
		return "", fmt.Errorf("消息列表为空")
	}
	logPreview := truncate(fmt.Sprintf("%v", messages[0].Content), 50)
	a.log.Info("发送消息 [%s]: %s", model, logPreview)
	start := time.Now()
	resp, err := a.client.Chat(api.ChatRequest{
		Model:     model,
		Messages:  messages,
		MaxTokens: 4096,
	})
	durationMs := time.Since(start).Milliseconds()
	s := a.authManager.GetSession()
	uid, uname := "", ""
	if s != nil {
		uid, uname = s.UserInfo.ID, s.UserInfo.Username
	}
	if err != nil {
		a.log.Error("API 错误: %v", err)
		a.monitor.Record(uid, uname, model, "app", 0, 0, durationMs, false, err.Error())
		return "", err
	}
	content := ""
	if len(resp.Choices) > 0 {
		content = resp.Choices[0].Message.Content
	}
	a.monitor.Record(uid, uname, model, "app", resp.Usage.PromptTokens, resp.Usage.CompletionTokens, durationMs, true, "")
	a.log.Info("收到回复: %s tokens", formatInt(resp.Usage.TotalTokens))
	return content, nil
}

func (a *App) ChatStream(model string, messagesJson string, onChunk func(string)) (string, error) {
	if err := a.ensureClient(); err != nil {
		return "", err
	}
	var messages []api.ChatMessage
	if err := json.Unmarshal([]byte(messagesJson), &messages); err != nil {
		return "", fmt.Errorf("消息格式错误: %v", err)
	}
	if len(messages) == 0 {
		return "", fmt.Errorf("消息列表为空")
	}
	logPreview := truncate(fmt.Sprintf("%v", messages[0].Content), 50)
	a.log.Info("流式发送 [%s]: %s", model, logPreview)
	start := time.Now()
	full, err := a.client.ChatStream(api.ChatRequest{
		Model:     model,
		Messages:  messages,
		MaxTokens: 4096,
	}, onChunk)
	durationMs := time.Since(start).Milliseconds()
	s := a.authManager.GetSession()
	uid, uname := "", ""
	if s != nil {
		uid, uname = s.UserInfo.ID, s.UserInfo.Username
	}
	if err != nil {
		a.log.Error("流式 API 错误: %v", err)
		a.monitor.Record(uid, uname, model, "app", 0, 0, durationMs, false, err.Error())
		return full, err
	}
	// 流式响应不记录 token 数（只有最后才知道，但这里简化处理）
	a.monitor.Record(uid, uname, model, "app", 0, 0, durationMs, true, "")
	return full, nil
}

// ListConversations 返回所有对话列表
func (a *App) ListConversations() []conversation.Conversation {
	convs, err := a.convStore.List()
	if err != nil {
		a.log.Error("对话列表读取失败: %v", err)
	}
	return convs
}

// CreateConversation 创建一个新的空对话并返回
func (a *App) CreateConversation() (*conversation.Conversation, error) {
	saved, err := a.convStore.Save(conversation.Conversation{
		Title: "新对话",
		Messages: []conversation.Message{
			{Role: "system", Content: "你好！我是 Agnes Client，有什么可以帮你的？"},
		},
	})
	if err != nil {
		a.log.Error("创建对话失败: %v", err)
		return nil, err
	}
	a.log.Info("创建对话: %s", saved.ID)
	return &saved, nil
}

// SaveConversation 保存对话（标题和消息）
func (a *App) SaveConversation(id, title, messagesJson string) (*conversation.Conversation, error) {
	var msgs []conversation.Message
	if err := json.Unmarshal([]byte(messagesJson), &msgs); err != nil {
		return nil, fmt.Errorf("消息格式错误: %v", err)
	}
	conv, err := a.convStore.Get(id)
	if err != nil {
		return nil, err
	}
	conv.Title = title
	conv.Messages = msgs
	saved, err := a.convStore.Save(*conv)
	if err != nil {
		a.log.Error("保存对话失败: %v", err)
		return nil, err
	}
	return &saved, nil
}

// DeleteConversation 删除对话
func (a *App) DeleteConversation(id string) error {
	a.log.Info("删除对话: %s", id)
	return a.convStore.Delete(id)
}

// RenameConversation 重命名对话
func (a *App) RenameConversation(id, title string) error {
	a.log.Info("重命名对话 %s -> %s", id, title)
	return a.convStore.Rename(id, title)
}

// TogglePinConversation 切换对话置顶状态
func (a *App) TogglePinConversation(id string) error {
	a.log.Info("切换对话置顶: %s", id)
	return a.convStore.TogglePin(id)
}

func (a *App) GetSettings() *settings.Settings {
	return a.loadSettings()
}

func (a *App) UpdateSettings(s *settings.Settings) error {
	if err := a.saveSettings(s); err != nil {
		return err
	}

	var proxyErr error
	if s.ProxyEnabled {
		if err := a.proxyServer.Start(s.ProxyPort); err != nil {
			a.log.Error("代理启动失败: %v", err)
			proxyErr = fmt.Errorf("设置已保存，但代理启动失败: %w", err)
		}
	} else {
		a.proxyServer.Stop()
	}

	// 同步自动切换配置到 rotator
	a.rotator.SetEnabled(s.AutoSwitchEnabled)
	a.rotator.SetThreshold(s.AutoSwitchThreshold)
	if s.AutoSwitchEnabled {
		a.startAutoSwitchPoll()
	} else {
		a.stopAutoSwitchPoll()
	}

	a.log.Info("设置已更新")
	return proxyErr
}

func (a *App) RunDiagnostics(customPath string) []diagnostics.CheckResult {
	a.log.Info("运行自检测试...")
	results := a.checker.RunAll(customPath)
	passCount := 0
	for _, r := range results {
		if r.Status == "pass" {
			passCount++
		}
	}
	a.log.Info("自检测试完成: %d/%d 通过", passCount, len(results))
	return results
}

func (a *App) ProbeModels() ([]diagnostics.ProbeResult, error) {
	a.log.Info("开始探测模型...")
	if err := a.ensureClient(); err != nil {
		return nil, err
	}
	results, err := a.prober.ProbeWithClient(a.client)
	if err != nil {
		a.log.Error("模型探测失败: %v", err)
		return nil, err
	}
	successCount := 0
	for _, r := range results {
		if r.Status == "success" {
			successCount++
		}
	}
	a.log.Info("模型探测完成: %d/%d 可用", successCount, len(results))
	return results, nil
}

func (a *App) SelectDirectory() (string, error) {
	dir, err := wailsRuntime.OpenDirectoryDialog(a.ctx, wailsRuntime.OpenDialogOptions{
		Title: "选择 AgnesCode 目录",
	})
	if err != nil {
		return "", err
	}
	return dir, nil
}

func (a *App) GetLogs() []logger.Entry {
	return a.log.Entries()
}

func (a *App) ClearLogs() {
	a.log.Clear()
}

func (a *App) GetApiUrl() string {
	if a.client == nil {
		if err := a.ensureClient(); err != nil {
			a.log.Warn("获取 API 地址失败: %v", err)
			return ""
		}
	}
	return a.authManager.GetBFFURL()
}

func (a *App) GetApiToken() string {
	if a.client == nil {
		if err := a.ensureClient(); err != nil {
			a.log.Warn("获取 API Token 失败: %v", err)
			return ""
		}
	}
	s := a.authManager.GetSession()
	if s == nil {
		return ""
	}
	return s.AccessToken
}

func (a *App) GetProxyUrl() string {
	s := a.loadSettings()
	return fmt.Sprintf("http://localhost:%d/v1", s.ProxyPort)
}

func truncate(s string, n int) string {
	runes := []rune(s)
	if len(runes) <= n {
		return s
	}
	return string(runes[:n]) + "..."
}

type LoginURLResult struct {
	URL   string `json:"url"`
	State string `json:"state"`
}

func (a *App) StartLogin() (*LoginURLResult, error) {
	state := fmt.Sprintf("%x", time.Now().UnixNano())
	loginURL, _ := a.oauthManager.GetLoginURL(state, a.authManager)

	a.log.Info("[1/7] 生成 state: %s", state)
	a.log.Info("[2/7] 构建登录 URL: %s", loginURL[:min(60, len(loginURL))]+"...")
	a.log.Info("[3/7] 关闭 AgnesCode 进程（防止抢占回调）")
	debugLog("StartLogin called")

	if err := a.oauthManager.LaunchBrowser(loginURL, state); err != nil {
		a.log.Error("[3/7] 浏览器启动失败: %v", err)
		debugLog(fmt.Sprintf("Browser launch FAILED: %v", err))
		wailsRuntime.EventsEmit(a.ctx, "login-result", map[string]interface{}{
			"success": false,
			"error":   fmt.Sprintf("启动浏览器失败: %v", err),
		})
		return nil, fmt.Errorf("启动浏览器失败: %w", err)
	}

	a.log.Info("[4/7] 浏览器已打开（隔离 profile），等待用户完成登录...")
	debugLog("Browser launched, waiting for callback...")

	go func() {
		a.log.Info("[5/7] 等待 agnes:// 回调...")
		debugLog("WaitForResult goroutine started, waiting...")
		code, receivedState, err := a.oauthManager.WaitForResult(5 * time.Minute)
		if err != nil {
			a.log.Error("[5/7] 等待超时: %v", err)
			debugLog(fmt.Sprintf("WaitForResult FAILED: %v", err))
			wailsRuntime.EventsEmit(a.ctx, "login-result", map[string]interface{}{
				"success": false,
				"error":   err.Error(),
			})
			return
		}

		a.log.Info("[5/7] 收到授权码: %s... state=%s", code[:min(8, len(code))], receivedState[:min(8, len(receivedState))])
		debugLog(fmt.Sprintf("Code received: %s... state=%s", code[:min(8, len(code))], receivedState))

		a.log.Info("[6/7] 调用 exchange-code API 交换 token...")
		a.log.Info("[6/7]   BFF: %s", a.authManager.GetBFFURL())
		a.log.Info("[6/7]   RedirectURI: %s", auth.RedirectURI)
		a.log.Info("[6/7]   ClientID: %s", auth.ClientID)
		session, err := a.authManager.ExchangeCode(code, receivedState)
		if err != nil {
			a.log.Error("[6/7] 令牌交换失败: %v", err)
			debugLog(fmt.Sprintf("ExchangeCode FAILED: %v", err))
			wailsRuntime.EventsEmit(a.ctx, "login-result", map[string]interface{}{
				"success": false,
				"error":   err.Error(),
			})
			return
		}

		a.log.Info("[6/7] 令牌交换成功!")
		a.log.Info("[7/7] 用户: %s (%s)", session.UserInfo.Username, session.UserInfo.Email)
		a.log.Info("[7/7] BFF URL: %s", session.BffPublicBaseURL)
		a.log.Info("[7/7] Token: %s...", session.AccessToken[:min(12, len(session.AccessToken))])
		debugLog(fmt.Sprintf("Exchange SUCCESS: %s (%s)", session.UserInfo.Username, session.UserInfo.Email))

		a.authManager.SetBFFURL(session.BffPublicBaseURL)
		a.authManager.SetSession(session)
		a.initClient(session.BffPublicBaseURL, session.AccessToken)
		a.persistSession()
		a.log.Info("[7/7] 账号已保存到号池!")
		debugLog("Session persisted, emitting login-result event")

		wailsRuntime.EventsEmit(a.ctx, "login-result", map[string]interface{}{
			"success": true,
			"user": map[string]interface{}{
				"id":       session.UserInfo.ID,
				"username": session.UserInfo.Username,
				"email":    session.UserInfo.Email,
			},
		})
	}()

	return &LoginURLResult{
		URL:   loginURL,
		State: state,
	}, nil
}

func (a *App) CancelLogin() {
	if err := a.oauthManager.Cancel(); err != nil {
		a.log.Error("取消登录时关闭回调服务失败: %v", err)
	}
	a.log.Info("登录已取消")
}

// persistRegisteredAccount 将自动注册成功的账号持久化到号池
func (a *App) persistRegisteredAccount(r *register.Result) {
	if r == nil || !r.Success || r.AccessToken == "" {
		return
	}
	cfg := a.loadSettings()
	bff := r.BffPublicBaseURL
	if bff == "" {
		bff = auth.DefaultBFF
	}
	stored := settings.StoredSession{
		AccessToken:      r.AccessToken,
		UserID:           r.UserID,
		Username:         r.Username,
		Email:            r.Email,
		AuthProvider:     "register",
		BffPublicBaseURL: bff,
	}
	// 避免重复
	for i, existing := range cfg.Sessions {
		if existing.UserID == stored.UserID {
			cfg.Sessions[i] = stored
			if err := a.saveSettings(cfg); err != nil {
				return
			}
			a.log.Info("自动注册账号已更新到号池: %s", r.Email)
			return
		}
		if existing.Email == r.Email {
			a.log.Info("邮箱 %s 已存在于号池，跳过", r.Email)
			return
		}
	}
	cfg.Sessions = append(cfg.Sessions, stored)
	if err := a.saveSettings(cfg); err != nil {
		return
	}
	a.log.Info("自动注册账号已保存到号池: %s (%s)", r.Email, r.Username)
}

// buildEmailProvider 从设置中构建邮箱 Provider。
func (a *App) buildEmailProvider() (email.Provider, error) {
	cfg := a.loadSettings()
	name := cfg.EmailProvider
	if name == "" {
		name = "catchmail"
	}
	p, err := email.Get(email.Config{
		ProviderName: name,
		Options:      cfg.EmailProviderConfig,
	})
	if err == nil {
		return p, nil
	}
	a.log.Warn("[自动注册] 邮箱提供商 %q 初始化失败，回退 catchmail: %v", name, err)

	fallback, fallbackErr := email.Get(email.Config{ProviderName: "catchmail"})
	if fallbackErr != nil {
		return nil, fmt.Errorf("邮箱提供商 %q 初始化失败 (%v)，catchmail 回退也失败: %w", name, err, fallbackErr)
	}
	return fallback, nil
}

// AutoRegister 开始批量自动注册。
// 注册进度通过 'auto-register-progress' 事件推送。
// 全部完成后通过 'auto-register-done' 事件推送结果数组。
func (a *App) AutoRegister(count int) error {
	if count < 1 {
		count = 1
	}
	if count > 20 {
		count = 20
	}

	provider, err := a.buildEmailProvider()
	if err != nil {
		a.log.Error("[自动注册] %v", err)
		return err
	}

	ctx, cancel := context.WithCancel(context.Background())
	a.autoRegisterCancel = cancel

	a.log.Info("[自动注册] 开始批量注册 %d 个账号，邮箱提供商: %s", count, provider.Name())

	go func() {
		results := register.RegisterBatchSequential(ctx, provider, count, func(p register.Progress) {
			a.log.Info("[自动注册] [%d/%d] %s: %s", p.Current, p.Total, p.Step, p.Message)
			if p.Error != "" {
				a.log.Error("[自动注册] [%d/%d] 失败: %s", p.Current, p.Total, p.Error)
			}
			wailsRuntime.EventsEmit(a.ctx, "auto-register-progress", map[string]interface{}{
				"current": p.Current,
				"total":   p.Total,
				"step":    p.Step,
				"email":   p.Email,
				"message": p.Message,
				"error":   p.Error,
			})
		})

		successCount := 0
		for _, r := range results {
			if r.Success {
				a.persistRegisteredAccount(r)
				successCount++
			}
		}

		a.log.Info("[自动注册] 完成: %d/%d 成功", successCount, count)

		wailsRuntime.EventsEmit(a.ctx, "auto-register-done", map[string]interface{}{
			"results":      results,
			"successCount": successCount,
			"totalCount":   count,
		})
	}()
	return nil
}

// AutoRegisterOne 快速注册单个账号（不经过批量进度）
func (a *App) AutoRegisterOne() (*register.Result, error) {
	provider, err := a.buildEmailProvider()
	if err != nil {
		a.log.Error("[自动注册] %v", err)
		return nil, err
	}
	a.log.Info("[自动注册] 快速注册，邮箱提供商: %s", provider.Name())
	result := register.RegisterOne(context.Background(), provider, func(p register.Progress) {
		a.log.Info("[自动注册] %s: %s", p.Step, p.Message)
		if p.Error != "" {
			a.log.Error("[自动注册] 失败: %s", p.Error)
		}
	})
	if result.Success {
		a.persistRegisteredAccount(result)
		a.log.Info("[自动注册] 单账号注册成功: %s", result.Email)
	} else {
		a.log.Error("[自动注册] 单账号注册失败: %s", result.Error)
	}
	return result, nil
}

// CancelAutoRegister 取消正在进行的批量注册
func (a *App) CancelAutoRegister() {
	if a.autoRegisterCancel != nil {
		a.autoRegisterCancel()
		a.autoRegisterCancel = nil
		a.log.Info("自动注册已取消")
	}
}

type userInfoResponse struct {
	Code    string `json:"code"`
	Message string `json:"message,omitempty"`
	Data    *struct {
		ID           string `json:"id"`
		Username     string `json:"username"`
		Email        string `json:"email"`
		AuthProvider string `json:"auth_provider"`
		AvatarURL    string `json:"avatar_url"`
	} `json:"data,omitempty"`
}

func (a *App) fetchUserInfo(accessToken string) (*auth.UserInfo, error) {
	bffURL := a.authManager.GetBFFURL()
	if bffURL == "" {
		bffURL = auth.DefaultBFF
	}

	req, err := http.NewRequest("GET", bffURL+"/api/v1/user/info", nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+accessToken)

	client := &http.Client{Timeout: 15 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("读取用户信息响应失败: %w", err)
	}
	var ur userInfoResponse
	if err := json.Unmarshal(raw, &ur); err != nil {
		return nil, fmt.Errorf("解析用户信息失败: %w", err)
	}

	if ur.Code != "000000" || ur.Data == nil {
		msg := ur.Message
		if msg == "" {
			msg = fmt.Sprintf("获取用户信息失败 (HTTP %d)", resp.StatusCode)
		}
		return nil, fmt.Errorf("%s", msg)
	}

	provider := ur.Data.AuthProvider
	if provider == "" {
		provider = "unknown"
	}

	return &auth.UserInfo{
		ID:           ur.Data.ID,
		Username:     ur.Data.Username,
		Email:        ur.Data.Email,
		AuthProvider: provider,
	}, nil
}

func (a *App) RefreshAuthToken() (bool, error) {
	session, err := a.authManager.RefreshToken()
	if err != nil {
		a.log.Error("令牌刷新失败: %v", err)
		return false, err
	}
	a.initClient(session.BffPublicBaseURL, session.AccessToken)
	a.log.Info("令牌刷新成功")
	return true, nil
}

func (a *App) Logout() {
	s := a.authManager.GetSession()
	userID := ""
	if s != nil {
		userID = s.UserInfo.ID
	}
	a.authManager.ClearSession()
	a.client = nil
	a.proxyServer.Update("", "")
	if userID != "" {
		cfg := a.loadSettings()
		for i, stored := range cfg.Sessions {
			if stored.UserID == userID {
				cfg.Sessions = append(cfg.Sessions[:i], cfg.Sessions[i+1:]...)
				break
			}
		}
		if cfg.ActiveUserID == userID {
			cfg.ActiveUserID = ""
			// activate first remaining session if any
			if len(cfg.Sessions) > 0 {
				cfg.ActiveUserID = cfg.Sessions[0].UserID
			}
		}
		a.saveSettings(cfg)
	}
	a.log.Info("已退出登录")
}

type AuthStatus struct {
	LoggedIn bool   `json:"loggedIn"`
	Username string `json:"username,omitempty"`
	Email    string `json:"email,omitempty"`
	UserID   string `json:"userId,omitempty"`
}

func (a *App) GetAuthStatus() AuthStatus {
	s := a.authManager.GetSession()
	if s == nil || s.AccessToken == "" {
		return AuthStatus{LoggedIn: false}
	}
	return AuthStatus{
		LoggedIn: true,
		Username: s.UserInfo.Username,
		Email:    s.UserInfo.Email,
		UserID:   s.UserInfo.ID,
	}
}

type StoredAccountInfo struct {
	UserID           string `json:"userId"`
	Username         string `json:"username"`
	Email            string `json:"email"`
	AuthProvider     string `json:"authProvider"`
	BffPublicBaseURL string `json:"bffPublicBaseUrl"`
	IsActive         bool   `json:"isActive"`
}

func (a *App) ListAccounts() []StoredAccountInfo {
	cfg := a.loadSettings()
	activeID := cfg.ActiveUserID
	result := make([]StoredAccountInfo, 0, len(cfg.Sessions))
	for _, s := range cfg.Sessions {
		result = append(result, StoredAccountInfo{
			UserID:           s.UserID,
			Username:         s.Username,
			Email:            s.Email,
			AuthProvider:     s.AuthProvider,
			BffPublicBaseURL: s.BffPublicBaseURL,
			IsActive:         s.UserID == activeID,
		})
	}
	return result
}

func (a *App) SwitchAccount(userID string) (*SessionInfo, error) {
	cfg := a.loadSettings()
	for _, stored := range cfg.Sessions {
		if stored.UserID == userID {
			if stored.AccessToken == "" {
				return nil, fmt.Errorf("账号 %s token 为空", stored.Username)
			}
			as := &auth.Session{
				AccessToken:      stored.AccessToken,
				BffPublicBaseURL: stored.BffPublicBaseURL,
				UserInfo: auth.UserInfo{
					ID:           stored.UserID,
					Username:     stored.Username,
					Email:        stored.Email,
					AuthProvider: stored.AuthProvider,
				},
				NewapiReady:       true,
				NewapiInitialized: true,
			}
			a.authManager.SetBFFURL(stored.BffPublicBaseURL)
			a.authManager.SetSession(as)
			a.initClient(a.authManager.GetBFFURL(), stored.AccessToken)
			cfg.ActiveUserID = stored.UserID
			if err := a.saveSettings(cfg); err != nil {
				return nil, err
			}
			a.syncRotator()
			a.log.Info("已切换到账号: %s", stored.Username)
			return &SessionInfo{
				UserID:     stored.UserID,
				Username:   stored.Username,
				Email:      stored.Email,
				ApiBaseURL: stored.BffPublicBaseURL,
			}, nil
		}
	}
	return nil, fmt.Errorf("未找到账号 %s", userID)
}

func (a *App) RemoveAccount(userID string) error {
	cfg := a.loadSettings()
	for i, stored := range cfg.Sessions {
		if stored.UserID == userID {
			cfg.Sessions = append(cfg.Sessions[:i], cfg.Sessions[i+1:]...)
			if cfg.ActiveUserID == userID {
				cfg.ActiveUserID = ""
				if len(cfg.Sessions) > 0 {
					cfg.ActiveUserID = cfg.Sessions[0].UserID
				}
			}
			if err := a.saveSettings(cfg); err != nil {
				return err
			}
			a.syncRotator()
			a.log.Info("已删除账号: %s", stored.Username)

			// if removed the active account, clear runtime state
			active := a.authManager.GetSession()
			if active != nil && stored.UserID == active.UserInfo.ID {
				a.authManager.ClearSession()
				a.client = nil
				a.proxyServer.Update("", "")
				// try to activate next account
				if cfg.ActiveUserID != "" {
					if _, err := a.SwitchAccount(cfg.ActiveUserID); err != nil {
						a.log.Error("切换到下一个账号失败: %v", err)
					}
				}
			}
			return nil
		}
	}
	return fmt.Errorf("未找到账号 %s", userID)
}

func (a *App) GetAccountUsage() (*api.UsageInfo, error) {
	if err := a.ensureClient(); err != nil {
		return nil, err
	}
	return a.client.GetUsage()
}

func (a *App) GetCreditsBalance() (*api.CreditsInfo, error) {
	a.log.Info("[额度] 开始查询额度信息...")
	if err := a.ensureClient(); err != nil {
		a.log.Error("[额度] 客户端初始化失败: %v", err)
		return nil, err
	}
	a.log.Info("[额度] 调用 api.agnes-ai.com/api/v2/subscription/credits-balance")
	credits, err := a.client.GetCreditsBalance("https://api-agnes-ai.com")
	if err != nil {
		a.log.Error("[额度] 查询失败: %v", err)
		return nil, err
	}
	a.log.Info("[额度] 查询成功! 总额度=%.0f, 有时效=%.0f, 永久=%.0f, 等级=%d(%s)",
		credits.TotalBalance, credits.TimeSensitiveBalance, credits.PermanentBalance, credits.Level, credits.LevelName)
	return credits, nil
}

func (a *App) GetAccountCredits(userID string) (*api.CreditsInfo, error) {
	a.log.Info("[额度] 查询账号 %s 的额度...", userID)
	cfg := a.loadSettings()
	for _, stored := range cfg.Sessions {
		if stored.UserID == userID {
			if stored.AccessToken == "" {
				return nil, fmt.Errorf("账号 %s token 为空", stored.Username)
			}
			a.log.Info("[额度] 调用 api.agnes-ai.com (token: %s...)", stored.AccessToken[:min(12, len(stored.AccessToken))])
			credits, err := api.QueryCreditsByJWT("https://api.agnes-ai.com", stored.AccessToken)
			if err != nil {
				a.log.Error("[额度] 账号 %s 查询失败: %v", stored.Username, err)
				return nil, err
			}
			a.log.Info("[额度] 账号 %s: 总额度=%.0f, 有时效=%.0f, 永久=%.0f",
				stored.Username, credits.TotalBalance, credits.TimeSensitiveBalance, credits.PermanentBalance)
			return credits, nil
		}
	}
	return nil, fmt.Errorf("未找到账号 %s", userID)
}

type AgnesCredentialInfo struct {
	HasAgnesKey bool   `json:"hasAgnesKey"`
	AgnesAPIKey string `json:"agnesApiKey,omitempty"`
	Error       string `json:"error,omitempty"`
}

func (a *App) GetAgnesCredential() *AgnesCredentialInfo {
	ac, err := auth.ReadAgnesCredential()
	if err != nil {
		a.log.Error("[凭证] 读取 agnes 凭据失败: %v", err)
		return &AgnesCredentialInfo{Error: err.Error()}
	}
	a.log.Info("[凭证] 成功读取 agnes 凭据, JWT=%s...", ac.AgnesAPIKey[:min(20, len(ac.AgnesAPIKey))])
	return &AgnesCredentialInfo{
		HasAgnesKey: ac.AgnesAPIKey != "",
		AgnesAPIKey: ac.AgnesAPIKey,
	}
}

func (a *App) GetCreditsBalanceByJWT() (*api.CreditsInfo, error) {
	a.log.Info("[额度] 使用 agnesd JWT 凭证查询额度...")
	ac, err := auth.ReadAgnesCredential()
	if err != nil {
		a.log.Error("[额度] 读取凭证失败: %v", err)
		return nil, fmt.Errorf("读取 agnes 凭据失败: %w", err)
	}
	if ac.AgnesAPIKey == "" {
		return nil, fmt.Errorf("agnes JWT token 为空")
	}

	a.log.Info("[额度] 调用 api.agnes-ai.com/api/v2/subscription/credits-balance (JWT)")
	credits, err := api.QueryCreditsByJWT("https://api.agnes-ai.com", ac.AgnesAPIKey)
	if err != nil {
		a.log.Error("[额度] JWT 查询失败: %v", err)
		return nil, err
	}
	a.log.Info("[额度] JWT 查询成功! 总额度=%.0f, 有时效=%.0f, 永久=%.0f, 等级=%d(%s)",
		credits.TotalBalance, credits.TimeSensitiveBalance, credits.PermanentBalance, credits.Level, credits.LevelName)
	return credits, nil
}

type AccountCredits struct {
	UserID   string           `json:"userId"`
	Username string           `json:"username"`
	Email    string           `json:"email"`
	Active   bool             `json:"active"`
	Credits  *api.CreditsInfo `json:"credits,omitempty"`
	Error    string           `json:"error,omitempty"`
}

func (a *App) GetAllAccountsCredits() []AccountCredits {
	a.log.Info("[额度] 批量查询所有账号额度...")
	cfg := a.loadSettings()
	results := make([]AccountCredits, 0, len(cfg.Sessions))
	for _, stored := range cfg.Sessions {
		ac := AccountCredits{
			UserID:   stored.UserID,
			Username: stored.Username,
			Email:    stored.Email,
			Active:   stored.UserID == cfg.ActiveUserID,
		}
		if stored.AccessToken == "" {
			ac.Error = "token 为空"
			results = append(results, ac)
			continue
		}
		credits, err := api.QueryCreditsByJWT("https://api.agnes-ai.com", stored.AccessToken)
		if err != nil {
			ac.Error = err.Error()
			a.log.Error("[额度] 账号 %s 查询失败: %v", stored.Username, err)
		} else {
			ac.Credits = credits
			a.log.Info("[额度] %s: 总额度=%.0f", stored.Username, credits.TotalBalance)
		}
		results = append(results, ac)
	}
	a.log.Info("[额度] 批量查询完成, 共 %d 个账号", len(results))
	return results
}

func (a *App) StartCreditsPolling() {
	a.log.Info("[额度] 启动自动轮询 (60秒)")
	// 停掉旧的
	if a.creditsPollStop != nil {
		close(a.creditsPollStop)
	}
	stop := make(chan struct{})
	a.creditsPollStop = stop

	go func() {
		ticker := time.NewTicker(60 * time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-ticker.C:
				if a.client == nil {
					continue
				}
				results := a.GetAllAccountsCredits()
				wailsRuntime.EventsEmit(a.ctx, "credits-update", results)
			case <-stop:
				a.log.Info("[额度] 轮询已停止")
				return
			}
		}
	}()
}

// StopCreditsPolling 停用额度轮询
func (a *App) StopCreditsPolling() {
	if a.creditsPollStop != nil {
		close(a.creditsPollStop)
		a.creditsPollStop = nil
		a.log.Info("[额度] 轮询已停止")
	}
}

// GetMonitorSnapshot 获取请求监控快照
func (a *App) GetMonitorSnapshot() monitor.Snapshot {
	return a.monitor.GetSnapshot()
}

// ResetMonitor 重置监控数据
func (a *App) ResetMonitor() {
	a.monitor.Reset()
	a.log.Info("[监控] 已重置")
}

// AutoSwitchStatus 自动切换状态
type AutoSwitchStatus struct {
	Enabled        bool    `json:"enabled"`
	Threshold      float64 `json:"threshold"`
	CurrentUserID  string  `json:"currentUserId"`
	CurrentIndex   int     `json:"currentIndex"`
	TotalAccounts  int     `json:"totalAccounts"`
	Exhausted      bool    `json:"exhausted"`
	PollStopped    bool    `json:"pollStopped"`
}

// GetAutoSwitchStatus 获取自动切换状态
func (a *App) GetAutoSwitchStatus() AutoSwitchStatus {
	st := a.rotator.GetStatus()
	return AutoSwitchStatus{
		Enabled:       st.Enabled,
		Threshold:     st.Threshold,
		CurrentUserID: st.CurrentUserID,
		CurrentIndex:  st.CurrentIndex,
		TotalAccounts: st.TotalAccounts,
		Exhausted:     st.Exhausted,
	}
}

// SetAutoSwitchConfig 设置自动切换配置
func (a *App) SetAutoSwitchConfig(enabled bool, threshold float64) error {
	cfg := a.loadSettings()
	cfg.AutoSwitchEnabled = enabled
	cfg.AutoSwitchThreshold = threshold
	if err := a.saveSettings(cfg); err != nil {
		return err
	}

	a.rotator.SetEnabled(enabled)
	a.rotator.SetThreshold(threshold)

	if enabled {
		a.log.Info("[自动切换] 已启用，阈值=%.0f", threshold)
		a.startAutoSwitchPoll()
	} else {
		a.log.Info("[自动切换] 已停用")
		a.stopAutoSwitchPoll()
	}

	wailsRuntime.EventsEmit(a.ctx, "auto-switch-status", a.GetAutoSwitchStatus())
	return nil
}

// startAutoSwitchPoll 启动自动切换轮询
func (a *App) startAutoSwitchPoll() {
	a.stopAutoSwitchPoll() // 先停旧的
	pollStop := make(chan struct{})
	a.pollStop = pollStop

	a.log.Info("[自动切换] 启动额度轮询 (30秒)")
	go func() {
		ticker := time.NewTicker(30 * time.Second)
		defer ticker.Stop()

		// 立即执行一次
		a.autoSwitchPollOnce()

		for {
			select {
			case <-ticker.C:
				a.autoSwitchPollOnce()
			case <-pollStop:
				return
			}
		}
	}()
}

// stopAutoSwitchPoll 停止自动切换轮询
func (a *App) stopAutoSwitchPoll() {
	if a.pollStop != nil {
		close(a.pollStop)
		a.pollStop = nil
	}
}

// autoSwitchPollOnce 单次轮询 + 自动切换
func (a *App) autoSwitchPollOnce() {
	if !a.rotator.IsEnabled() {
		return
	}

	cfg := a.loadSettings()
	if len(cfg.Sessions) <= 1 {
		return
	}

	// 1. 查出所有账号额度
	creditsList := a.GetAllAccountsCredits()
	creditsMap := make(map[string]float64, len(creditsList))
	for _, ac := range creditsList {
		if ac.Credits != nil {
			creditsMap[ac.UserID] = ac.Credits.TotalBalance
		} else {
			creditsMap[ac.UserID] = -1 // 查询失败，标记为负
		}
	}

	// 2. 检查当前账号额度
	current := a.rotator.GetCurrent()
	if current == nil {
		return
	}

	currentBalance, hasCredits := creditsMap[current.UserID]
	threshold := a.rotator.GetThreshold()

	// 如果查询失败或额度 <= 阈值，触发切换
	shouldSwitch := !hasCredits || currentBalance < 0 || currentBalance <= threshold

	// 如果额度正常但开启了轮询模式（即使未耗尽也轮换），也切换
	// 这里采取：只有当前账号额度不足时才切换
	if !shouldSwitch {
		return
	}

	// 3. 切换到下一个有额度的账号
	a.log.Info("[自动切换] 当前账号 %s 额度=%.0f, 阈值=%.0f, 查找下一个可用账号...",
		current.Username, currentBalance, threshold)

	if a.rotator.IsExhausted() {
		a.log.Warn("[自动切换] 所有账号额度均已耗尽!")
		wailsRuntime.EventsEmit(a.ctx, "auto-switch-event", map[string]interface{}{
			"success": false,
			"reason":  "所有账号额度均已耗尽",
			"fromUserId":   current.UserID,
			"fromUsername": current.Username,
		})
		return
	}

	next := a.rotator.AdvancePastThreshold(creditsMap)
	if next == nil {
		a.log.Warn("[自动切换] 无可用账号!")
		wailsRuntime.EventsEmit(a.ctx, "auto-switch-event", map[string]interface{}{
			"success": false,
			"reason":  "无可用账号",
			"fromUserId":   current.UserID,
			"fromUsername": current.Username,
		})
		return
	}

	// 4. 执行切换
	fromUsername := current.Username
	a.log.Info("[自动切换] 切换到账号: %s", next.Username)

	// 更新运行时状态
	for _, stored := range cfg.Sessions {
		if stored.UserID == next.UserID {
			as := &auth.Session{
				AccessToken:      stored.AccessToken,
				BffPublicBaseURL: stored.BffPublicBaseURL,
				UserInfo: auth.UserInfo{
					ID:           stored.UserID,
					Username:     stored.Username,
					Email:        stored.Email,
					AuthProvider: stored.AuthProvider,
				},
				NewapiReady:       true,
				NewapiInitialized: true,
			}
			a.authManager.SetBFFURL(stored.BffPublicBaseURL)
			a.authManager.SetSession(as)
			a.initClient(a.authManager.GetBFFURL(), stored.AccessToken)
			cfg.ActiveUserID = stored.UserID
			a.saveSettings(cfg)
			break
		}
	}

	// 5. 推送切换事件
	wailsRuntime.EventsEmit(a.ctx, "auto-switch-event", map[string]interface{}{
		"success":      true,
		"fromUserId":   current.UserID,
		"fromUsername": fromUsername,
		"toUserId":     next.UserID,
		"toUsername":   next.Username,
		"toEmail":      next.Email,
		"reason":       fmt.Sprintf("账号 %s 额度不足 (%.0f <= %.0f)", fromUsername, currentBalance, threshold),
	})
	a.log.Info("[自动切换] 完成: %s → %s", fromUsername, next.Username)

	// 6. 同步推送额度更新（让前端 UI 及时刷新）
	wailsRuntime.EventsEmit(a.ctx, "credits-update", creditsList)
	wailsRuntime.EventsEmit(a.ctx, "auto-switch-status", a.GetAutoSwitchStatus())
}

func formatInt(n int) string {
	s := strconv.Itoa(n)
	if len(s) <= 3 {
		return s
	}
	var b []byte
	for i, c := range s {
		if i > 0 && (len(s)-i)%3 == 0 {
			b = append(b, ',')
		}
		b = append(b, byte(c))
	}
	return string(b)
}


