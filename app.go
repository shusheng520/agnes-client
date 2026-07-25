package main

import (
	"context"
	"fmt"

	"agnes-client/api"
	"agnes-client/diagnostics"
	"agnes-client/extractor"
	"agnes-client/logger"
	"agnes-client/proxy"
	"agnes-client/settings"

	wailsRuntime "github.com/wailsapp/wails/v2/pkg/runtime"
)

type App struct {
	ctx         context.Context
	client      *api.Client
	session     *extractor.Session
	settings    *settings.Manager
	log         *logger.Logger
	checker     *diagnostics.Checker
	prober      *diagnostics.Prober
	proxyServer *proxy.Server
}

func NewApp() *App {
	a := &App{
		settings:    settings.NewManager(),
		log:         logger.New(1000),
		checker:     diagnostics.NewChecker(),
		prober:      diagnostics.NewProber(),
	}
	a.proxyServer = proxy.New(a.log)
	return a
}

func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
	a.log.OnEntry(func(e logger.Entry) {
		wailsRuntime.EventsEmit(a.ctx, "log-entry", e)
	})
	a.log.Info("应用启动")

	s := a.settings.Load()
	if s.ProxyEnabled {
		if err := a.proxyServer.Start(s.ProxyPort); err != nil {
			a.log.Error("代理启动失败: %v", err)
		}
	}
}

func (a *App) ensureClient() error {
	if a.client != nil {
		return nil
	}
	ext := extractor.New()
	session, err := ext.Extract()
	if err != nil {
		a.log.Error("凭证提取失败: %v", err)
		return err
	}
	a.session = session
	a.client = api.New(session.BffPublicBaseURL, session.AccessToken)
	a.proxyServer.Update(session.BffPublicBaseURL, session.AccessToken)
	a.log.Info("凭证提取成功: %s", session.UserInfo.Username)
	return nil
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
	return &SessionInfo{
		UserID:     a.session.UserInfo.ID,
		Username:   a.session.UserInfo.Username,
		Email:      a.session.UserInfo.Email,
		ApiBaseURL: a.session.BffPublicBaseURL,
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

func (a *App) Chat(model string, message string) (string, error) {
	if err := a.ensureClient(); err != nil {
		return "", err
	}
	a.log.Info("发送消息 [%s]: %s", model, truncate(message, 50))
	resp, err := a.client.Chat(api.ChatRequest{
		Model:     model,
		Messages:  []api.ChatMessage{{Role: "user", Content: message}},
		MaxTokens: 4096,
	})
	if err != nil {
		a.log.Error("API 错误: %v", err)
		return "", err
	}
	content := ""
	if len(resp.Choices) > 0 {
		content = resp.Choices[0].Message.Content
	}
	a.log.Info("收到回复: %s tokens", formatInt(resp.Usage.TotalTokens))
	return content, nil
}

func (a *App) ChatStream(model string, message string, onChunk func(string)) (string, error) {
	if err := a.ensureClient(); err != nil {
		return "", err
	}
	a.log.Info("流式发送 [%s]: %s", model, truncate(message, 50))
	full, err := a.client.ChatStream(api.ChatRequest{
		Model:     model,
		Messages:  []api.ChatMessage{{Role: "user", Content: message}},
		MaxTokens: 4096,
	}, onChunk)
	if err != nil {
		a.log.Error("流式 API 错误: %v", err)
	}
	return full, err
}

func (a *App) GetSettings() *settings.Settings {
	return a.settings.Load()
}

func (a *App) UpdateSettings(s *settings.Settings) error {
	if err := a.settings.Save(s); err != nil {
		a.log.Error("设置保存失败: %v", err)
		return err
	}

	if s.ProxyEnabled {
		if err := a.proxyServer.Start(s.ProxyPort); err != nil {
			a.log.Error("代理启动失败: %v", err)
		}
	} else {
		a.proxyServer.Stop()
	}

	a.log.Info("设置已更新")
	return nil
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
	results, err := a.prober.ProbeAll()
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
			return ""
		}
	}
	return a.session.BffPublicBaseURL
}

func (a *App) GetApiToken() string {
	if a.client == nil {
		if err := a.ensureClient(); err != nil {
			return ""
		}
	}
	return a.session.AccessToken
}

func (a *App) GetProxyUrl() string {
	s := a.settings.Load()
	return fmt.Sprintf("http://localhost:%d/v1", s.ProxyPort)
}

func truncate(s string, n int) string {
	runes := []rune(s)
	if len(runes) <= n {
		return s
	}
	return string(runes[:n]) + "..."
}

func formatInt(n int) string {
	if n < 1000 {
		return fmtInt(n)
	}
	return formatInt(n/1000) + "," + fmtInt(n%1000)
}

func fmtInt(n int) string {
	if n < 10 {
		return "00" + itoa(n)
	}
	if n < 100 {
		return "0" + itoa(n)
	}
	return itoa(n)
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	s := ""
	for n > 0 {
		s = string(rune('0'+n%10)) + s
		n /= 10
	}
	return s
}
