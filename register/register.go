package register

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"math/big"
	"net/http"
	"strings"
	"time"

	"agnes-client/register/email"
)

// AI API 基础地址
const apiBase = "https://api.agnes-ai.com/api"
const bffBase = "https://api-agnes-code.agnes-ai.com"

// 默认密码长度
const passwordLength = 16

// Result 单账号注册结果
type Result struct {
	Email     string `json:"email"`
	Password  string `json:"password"`
	UserID    string `json:"userId"`
	Username  string `json:"username"`
	Success   bool   `json:"success"`
	Error     string `json:"error,omitempty"`
	// BFF session 数据，注册成功后可直接持久化
	AccessToken      string `json:"accessToken,omitempty"`
	BffPublicBaseURL string `json:"bffPublicBaseUrl,omitempty"`
}

// Progress 注册进度，通过 callback 推送到 app.go
type Progress struct {
	Current int    `json:"current"`
	Total   int    `json:"total"`
	Step    string `json:"step"` // email|code_send|code_wait|register|login|auth_code|exchange|done|failed
	Email   string `json:"email,omitempty"`
	Message string `json:"message,omitempty"`
	Error   string `json:"error,omitempty"`
}

// StepCallback 进度回调，在 app.go 中接入 Wails EventsEmit
type StepCallback func(p Progress)

// httpClient 复用 HTTP 客户端
var httpClient = &http.Client{Timeout: 30 * time.Second}

// -------- 工具函数 --------

func randomString(n int) (string, error) {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		return "", fmt.Errorf("随机数生成失败: %w", err)
	}
	return hex.EncodeToString(b), nil
}

func randomDigits(n int) (string, error) {
	const chars = "0123456789"
	b := make([]byte, n)
	for i := range b {
		idx, err := randomInt(len(chars))
		if err != nil {
			return "", err
		}
		b[i] = chars[idx]
	}
	return string(b), nil
}

func randomPassword(n int) (string, error) {
	const upper = "ABCDEFGHIJKLMNOPQRSTUVWXYZ"
	const lower = "abcdefghijklmnopqrstuvwxyz"
	const digits = "0123456789"
	const special = "!@#$%^&*"
	all := upper + lower + digits + special

	pick := func(set string) (byte, error) {
		i, err := randomInt(len(set))
		if err != nil {
			return 0, err
		}
		return set[i], nil
	}

	b := make([]byte, n)
	sets := []string{upper, lower, digits, special}
	for i, set := range sets {
		c, err := pick(set)
		if err != nil {
			return "", err
		}
		b[i] = c
	}
	for i := len(sets); i < n; i++ {
		c, err := pick(all)
		if err != nil {
			return "", err
		}
		b[i] = c
	}
	for i := range b {
		j, err := randomInt(n)
		if err != nil {
			return "", err
		}
		b[i], b[j] = b[j], b[i]
	}
	return string(b), nil
}

func randomInt(max int) (int, error) {
	n, err := rand.Int(rand.Reader, big.NewInt(int64(max)))
	if err != nil {
		return 0, fmt.Errorf("随机数生成失败: %w", err)
	}
	return int(n.Int64()), nil
}

// -------- HTTP 请求 --------

func apiPost(path string, body interface{}) ([]byte, error) {
	payload, err := json.Marshal(body)
	if err != nil {
		return nil, fmt.Errorf("序列化请求失败: %w", err)
	}
	url := apiBase + path
	req, err := http.NewRequest("POST", url, strings.NewReader(string(payload)))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Origin", "https://app.agnes-ai.com")
	req.Header.Set("x-platform", "1")
	req.Header.Set("x-user-language", "zh")

	resp, err := httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("HTTP 请求失败: %w", err)
	}
	defer resp.Body.Close()

	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("读取响应失败: %w", err)
	}
	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("HTTP %d: %s", resp.StatusCode, string(raw))
	}
	return raw, nil
}

func apiPostAuth(path string, body interface{}, token string) ([]byte, error) {
	payload, err := json.Marshal(body)
	if err != nil {
		return nil, fmt.Errorf("序列化请求失败: %w", err)
	}
	url := apiBase + path
	req, err := http.NewRequest("POST", url, strings.NewReader(string(payload)))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Origin", "https://app.agnes-ai.com")
	req.Header.Set("x-platform", "1")
	req.Header.Set("x-user-language", "zh")
	req.Header.Set("Authorization", "Bearer "+token)

	resp, err := httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("HTTP 请求失败: %w", err)
	}
	defer resp.Body.Close()

	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("读取响应失败: %w", err)
	}
	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("HTTP %d: %s", resp.StatusCode, string(raw))
	}
	return raw, nil
}

// -------- API 基础响应 --------

type apiResponse struct {
	Code    string          `json:"code"`
	Message string          `json:"message,omitempty"`
	Data    json.RawMessage `json:"data,omitempty"`
}

func checkCode(raw []byte) error {
	var ar apiResponse
	if err := json.Unmarshal(raw, &ar); err != nil {
		return fmt.Errorf("解析响应失败: %w", err)
	}
	if ar.Code != "000000" {
		msg := ar.Message
		if msg == "" {
			msg = "未知错误"
		}
		return fmt.Errorf("API 错误: %s", msg)
	}
	return nil
}

// -------- RegisterOne: 完整 7 步闭环 --------

func checkCtx(ctx context.Context) bool {
	if ctx == nil {
		return true
	}
	return ctx.Err() == nil
}

// RegisterOne 使用指定的邮箱 Provider 执行单个账号的自动注册闭环。
// ctx 可用于取消操作；如果为 nil 则不可取消。
// 通过 cb 回调推送进度，返回注册结果。
func RegisterOne(ctx context.Context, provider email.Provider, cb StepCallback) *Result {
	total := 1
	res := &Result{}
	password, err := randomPassword(passwordLength)
	if err != nil {
		res.Error = err.Error()
		cb(Progress{Current: 1, Total: total, Step: "failed", Error: res.Error})
		return res
	}
	res.Password = password

	// ---- Step 1: 创建邮箱 ----
	if !checkCtx(ctx) {
		res.Error = "已取消"
		return res
	}
	cb(Progress{Current: 1, Total: total, Step: "email", Email: "", Message: fmt.Sprintf("创建 %s 邮箱...", provider.Name())})

	emailAddr, _, err := provider.CreateEmail(ctx)
	if err != nil {
		res.Error = fmt.Sprintf("创建邮箱失败: %v", err)
		cb(Progress{Current: 1, Total: total, Step: "failed", Email: "", Error: res.Error})
		return res
	}
	res.Email = emailAddr
	cb(Progress{Current: 1, Total: total, Step: "email", Email: emailAddr, Message: "邮箱已创建"})
	time.Sleep(500 * time.Millisecond)

	// ---- Step 2: 发送验证码 ----
	if !checkCtx(ctx) {
		res.Error = "已取消"
		return res
	}
	cb(Progress{Current: 1, Total: total, Step: "code_send", Email: emailAddr, Message: "发送验证码"})

	sendBody := map[string]interface{}{
		"email":          emailAddr,
		"phone_number":   nil,
		"country_code":   nil,
		"scene":          "register",
	}
	raw, err := apiPost("/v1/user/code/send", sendBody)
	if err != nil {
		res.Error = fmt.Sprintf("发送验证码失败: %v", err)
		cb(Progress{Current: 1, Total: total, Step: "failed", Email: emailAddr, Error: res.Error})
		return res
	}
	if err := checkCode(raw); err != nil {
		res.Error = fmt.Sprintf("发送验证码失败: %v", err)
		cb(Progress{Current: 1, Total: total, Step: "failed", Email: emailAddr, Error: res.Error})
		return res
	}
	cb(Progress{Current: 1, Total: total, Step: "code_wait", Email: emailAddr, Message: "等待验证码邮件..."})

	// ---- Step 3: 轮询验证码 ----
	// 需要用 CreateEmail 返回的 token（catchmail 等没有独立 token 的，email 本身就当 token 用）
	emailToken := emailAddr
	code, err := provider.WaitForCode(ctx, emailAddr, emailToken, 60*time.Second)
	if err != nil {
		res.Error = fmt.Sprintf("获取验证码失败: %v", err)
		cb(Progress{Current: 1, Total: total, Step: "failed", Email: emailAddr, Error: res.Error})
		return res
	}
	cb(Progress{Current: 1, Total: total, Step: "register", Email: emailAddr, Message: "验证码已获取，注册中..."})

	if !checkCtx(ctx) {
		res.Error = "已取消"
		return res
	}

	// ---- Step 4: 注册 ----
	registerBody := map[string]interface{}{
		"register_by_email": map[string]interface{}{
			"email":             emailAddr,
			"password":          res.Password,
			"verification_code": code,
		},
		"platform": "web",
	}
	raw, err = apiPost("/v1/user/register", registerBody)
	if err != nil {
		res.Error = fmt.Sprintf("注册失败: %v", err)
		cb(Progress{Current: 1, Total: total, Step: "failed", Email: emailAddr, Error: res.Error})
		return res
	}
	if err := checkCode(raw); err != nil {
		res.Error = fmt.Sprintf("注册失败: %v", err)
		cb(Progress{Current: 1, Total: total, Step: "failed", Email: emailAddr, Error: res.Error})
		return res
	}
	if !checkCtx(ctx) {
		res.Error = "已取消"
		return res
	}
	cb(Progress{Current: 1, Total: total, Step: "login", Email: emailAddr, Message: "注册成功，登录中..."})

	// ---- Step 5: 登录 ----
	loginBody := map[string]interface{}{
		"email_password": map[string]interface{}{
			"email":    emailAddr,
			"password": res.Password,
		},
	}
	raw, err = apiPost("/v1/user/login", loginBody)
	if err != nil {
		res.Error = fmt.Sprintf("登录失败: %v", err)
		cb(Progress{Current: 1, Total: total, Step: "failed", Email: emailAddr, Error: res.Error})
		return res
	}

	var loginResp struct {
		Code    string `json:"code"`
		Message string `json:"message,omitempty"`
		Data    *struct {
			AccessToken string `json:"access_token"`
			UserInfo    *struct {
				ID       string `json:"id"`
				Username string `json:"username"`
				Email    string `json:"email"`
			} `json:"user_info"`
		} `json:"data,omitempty"`
	}
	if err := json.Unmarshal(raw, &loginResp); err != nil {
		res.Error = fmt.Sprintf("解析登录响应失败: %v", err)
		cb(Progress{Current: 1, Total: total, Step: "failed", Email: emailAddr, Error: res.Error})
		return res
	}
	if loginResp.Code != "000000" || loginResp.Data == nil || loginResp.Data.AccessToken == "" {
		msg := loginResp.Message
		if msg == "" {
			msg = "登录失败"
		}
		res.Error = msg
		cb(Progress{Current: 1, Total: total, Step: "failed", Email: emailAddr, Error: res.Error})
		return res
	}

	aiToken := loginResp.Data.AccessToken
	if loginResp.Data.UserInfo != nil {
		res.UserID = loginResp.Data.UserInfo.ID
		res.Username = loginResp.Data.UserInfo.Username
	}
	if !checkCtx(ctx) {
		res.Error = "已取消"
		return res
	}
	cb(Progress{Current: 1, Total: total, Step: "auth_code", Email: emailAddr, Message: "登录成功，获取授权码..."})

	// ---- Step 6: 发 OAuth 授权码 ----
	state, err := randomString(16)
	if err != nil {
		res.Error = err.Error()
		cb(Progress{Current: 1, Total: total, Step: "failed", Email: emailAddr, Error: res.Error})
		return res
	}
	authCodeBody := map[string]interface{}{
		"redirect_uri": "agnes://auth/callback",
		"state":        state,
		"client_id":    "agnes-code",
		"ttl_seconds":  60,
	}
	raw, err = apiPostAuth("/v1/user/issue-authorization-code", authCodeBody, aiToken)
	if err != nil {
		res.Error = fmt.Sprintf("获取授权码失败: %v", err)
		cb(Progress{Current: 1, Total: total, Step: "failed", Email: emailAddr, Error: res.Error})
		return res
	}

	var authCodeResp struct {
		Code    string `json:"code"`
		Message string `json:"message,omitempty"`
		Data    *struct {
			Code string `json:"code"`
		} `json:"data,omitempty"`
	}
	if err := json.Unmarshal(raw, &authCodeResp); err != nil {
		res.Error = fmt.Sprintf("解析授权码响应失败: %v", err)
		cb(Progress{Current: 1, Total: total, Step: "failed", Email: emailAddr, Error: res.Error})
		return res
	}
	if authCodeResp.Code != "000000" || authCodeResp.Data == nil || authCodeResp.Data.Code == "" {
		msg := authCodeResp.Message
		if msg == "" {
			msg = "获取授权码失败"
		}
		res.Error = msg
		cb(Progress{Current: 1, Total: total, Step: "failed", Email: emailAddr, Error: res.Error})
		return res
	}

	authCode := authCodeResp.Data.Code
	if !checkCtx(ctx) {
		res.Error = "已取消"
		return res
	}
	cb(Progress{Current: 1, Total: total, Step: "exchange", Email: emailAddr, Message: "授权码已获取，交换 BFF token..."})

	// ---- Step 7: BFF 交换 token ----
	exchangeBody := map[string]interface{}{
		"code":         authCode,
		"redirect_uri": "agnes://auth/callback",
		"state":        state,
		"client_id":    "agnes-code",
	}
	exchangePayload, err := json.Marshal(exchangeBody)
	if err != nil {
		res.Error = fmt.Sprintf("BFF 交换请求序列化失败: %v", err)
		cb(Progress{Current: 1, Total: total, Step: "failed", Email: emailAddr, Error: res.Error})
		return res
	}
	exchangeURL := bffBase + "/api/v1/code/auth/exchange-code"

	req, err := http.NewRequest("POST", exchangeURL, strings.NewReader(string(exchangePayload)))
	if err != nil {
		res.Error = fmt.Sprintf("BFF 交换失败: %v", err)
		cb(Progress{Current: 1, Total: total, Step: "failed", Email: emailAddr, Error: res.Error})
		return res
	}
	req.Header.Set("Content-Type", "application/json")

	exchangeResp, err := httpClient.Do(req)
	if err != nil {
		res.Error = fmt.Sprintf("BFF 交换失败: %v", err)
		cb(Progress{Current: 1, Total: total, Step: "failed", Email: emailAddr, Error: res.Error})
		return res
	}
	defer exchangeResp.Body.Close()

	exchangeRaw, err := io.ReadAll(exchangeResp.Body)
	if err != nil {
		res.Error = fmt.Sprintf("BFF 交换响应读取失败: %v", err)
		cb(Progress{Current: 1, Total: total, Step: "failed", Email: emailAddr, Error: res.Error})
		return res
	}
	if exchangeResp.StatusCode != 200 {
		res.Error = fmt.Sprintf("BFF 交换 HTTP %d: %s", exchangeResp.StatusCode, string(exchangeRaw))
		cb(Progress{Current: 1, Total: total, Step: "failed", Email: emailAddr, Error: res.Error})
		return res
	}

	var exchangeResult struct {
		Code    string `json:"code"`
		Message string `json:"message,omitempty"`
		Data    *struct {
			AccessToken      string `json:"access_token"`
			BffPublicBaseURL string `json:"bff_public_base_url"`
			UserInfo         *struct {
				ID       string `json:"id"`
				Username string `json:"username"`
				Email    string `json:"email"`
			} `json:"user_info"`
		} `json:"data,omitempty"`
	}
	if err := json.Unmarshal(exchangeRaw, &exchangeResult); err != nil {
		res.Error = fmt.Sprintf("解析 BFF 交换响应失败: %v", err)
		cb(Progress{Current: 1, Total: total, Step: "failed", Email: emailAddr, Error: res.Error})
		return res
	}
	if exchangeResult.Code != "000000" || exchangeResult.Data == nil || exchangeResult.Data.AccessToken == "" {
		msg := exchangeResult.Message
		if msg == "" {
			msg = "BFF 交换失败"
		}
		res.Error = msg
		cb(Progress{Current: 1, Total: total, Step: "failed", Email: emailAddr, Error: res.Error})
		return res
	}

	// 成功！
	res.Success = true
	res.AccessToken = exchangeResult.Data.AccessToken
	res.BffPublicBaseURL = exchangeResult.Data.BffPublicBaseURL
	if exchangeResult.Data.UserInfo != nil {
		res.UserID = exchangeResult.Data.UserInfo.ID
		res.Username = exchangeResult.Data.UserInfo.Username
	}
	if res.BffPublicBaseURL == "" {
		res.BffPublicBaseURL = bffBase
	}

	cb(Progress{Current: 1, Total: total, Step: "done", Email: emailAddr,
		Message: fmt.Sprintf("注册成功 ✓ %s", emailAddr)})

	return res
}

// RegisterBatchSequential 顺序批量注册，每个完成后回调进度。
// ctx 可用于取消；如果为 nil 则不可取消。
// provider 指定邮箱服务商。
// 比并发模式更温和，不容易触发限流。
func RegisterBatchSequential(ctx context.Context, provider email.Provider, count int, cb StepCallback) []*Result {
	results := make([]*Result, count)
	for i := 0; i < count; i++ {
		if !checkCtx(ctx) {
			for j := i; j < count; j++ {
				results[j] = &Result{Error: "已取消"}
			}
			cb(Progress{Current: i + 1, Total: count, Step: "cancelled", Message: "注册已取消"})
			return results
		}
		r := RegisterOne(ctx, provider, func(p Progress) {
			p.Current = i + 1
			p.Total = count
			cb(p)
		})
		results[i] = r
	}
	return results
}
