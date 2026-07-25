package main

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"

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

func (a *App) Chat(model string, messagesJson string) (string, error) {
	if err := a.ensureClient(); err != nil {
		return "", err
	}
	var messages []api.ChatMessage
	if err := json.Unmarshal([]byte(messagesJson), &messages); err != nil {
		return "", fmt.Errorf("消息格式错误: %v", err)
	}
	logPreview := truncate(fmt.Sprintf("%v", messages[0].Content), 50)
	a.log.Info("发送消息 [%s]: %s", model, logPreview)
	resp, err := a.client.Chat(api.ChatRequest{
		Model:     model,
		Messages:  messages,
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

func (a *App) ChatStream(model string, messagesJson string, onChunk func(string)) (string, error) {
	if err := a.ensureClient(); err != nil {
		return "", err
	}
	var messages []api.ChatMessage
	if err := json.Unmarshal([]byte(messagesJson), &messages); err != nil {
		return "", fmt.Errorf("消息格式错误: %v", err)
	}
	logPreview := truncate(fmt.Sprintf("%v", messages[0].Content), 50)
	a.log.Info("流式发送 [%s]: %s", model, logPreview)
	full, err := a.client.ChatStream(api.ChatRequest{
		Model:     model,
		Messages:  messages,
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


