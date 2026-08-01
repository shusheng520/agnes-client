package api

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"agnes-client/internal/jsonx"
)

type Model struct {
	ID          string `json:"id"`
	Description string `json:"description"`
	IsMemberOnly bool  `json:"is_member_only"`
	IsGray      bool   `json:"is_gray"`
}

type ChatMessage struct {
	Role    string      `json:"role"`
	Content interface{} `json:"content"`
}

type ChatRequest struct {
	Model    string        `json:"model"`
	Messages []ChatMessage `json:"messages"`
	Stream   bool          `json:"stream,omitempty"`
	MaxTokens int          `json:"max_tokens,omitempty"`
}

type ChatResponse struct {
	ID      string `json:"id"`
	Model   string `json:"model"`
	Choices []struct {
		Index        int `json:"index"`
		FinishReason string `json:"finish_reason"`
		Message      struct {
			Content string `json:"content"`
			Role    string `json:"role"`
		} `json:"message"`
	} `json:"choices"`
	Usage struct {
		PromptTokens     int `json:"prompt_tokens"`
		CompletionTokens int `json:"completion_tokens"`
		TotalTokens      int `json:"total_tokens"`
	} `json:"usage"`
}

type Client struct {
	baseURL   string
	token     string
	httpClient *http.Client
}

func New(baseURL, token string) *Client {
	return &Client{
		baseURL: strings.TrimRight(baseURL, "/"),
		token:   token,
		httpClient: &http.Client{Timeout: 60 * time.Second},
	}
}

// authedRequest 创建带 Bearer 鉴权的请求；body 非 nil 时自动设置 JSON Content-Type。
func authedRequest(method, url, token string, body []byte) (*http.Request, error) {
	var reader io.Reader
	if body != nil {
		reader = bytes.NewReader(body)
	}
	req, err := http.NewRequest(method, url, reader)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+token)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	return req, nil
}

func (c *Client) ListModels() ([]Model, error) {
	// 尝试多个路径，BFF 可能在不同路径下提供模型列表
	eps := []endpoint{{c.baseURL, "/models"}, {c.baseURL, "/v1/models"}, {c.baseURL, "/api/v1/models"}, {c.baseURL, "/api/models"}}
	return tryEndpoints(eps, "所有模型端点均失败", func(ep endpoint) ([]Model, error) {
		return c.listModelsAt(ep.path)
	})
}

// listModelsAt 尝试在指定路径获取模型列表
func (c *Client) listModelsAt(path string) ([]Model, error) {
	req, err := authedRequest("GET", c.baseURL+path, c.token, nil)
	if err != nil {
		return nil, err
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	// 404 = 路径不存在，跳过
	if resp.StatusCode == 404 {
		return nil, fmt.Errorf("路径 %s 不存在 (404)", path)
	}

	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("读取响应失败: %w", err)
	}

	// 先尝试标准 Agnes 包装 {code, message, data}
	var wrapped struct {
		Code    string          `json:"code"`
		Message string          `json:"message"`
		Data    json.RawMessage `json:"data"`
	}
	if err := json.Unmarshal(raw, &wrapped); err == nil && wrapped.Data != nil {
		// code != "000000" 说明有错误
		if wrapped.Code != "" && wrapped.Code != "000000" {
			return nil, fmt.Errorf("API 错误: %s", wrapped.Message)
		}

		// data 是空对象 {} → 这个路径可能不对，跳过
		if len(wrapped.Data) <= 2 && string(wrapped.Data) == "{}" {
			return nil, fmt.Errorf("路径 %s 返回空数据", path)
		}

		// data 可能是数组，也可能是 {models: [...]} / {data: [...]}（OpenAI 格式）
		if models, ok := jsonx.UnmarshalList[Model](wrapped.Data); ok {
			return models, nil
		}

		// data 是其他对象，返回空列表避免硬错误
		return []Model{}, nil
	}

	// 没有外层包装：裸数组或 {data: [...]}
	if models, ok := jsonx.UnmarshalList[Model](raw); ok {
		return models, nil
	}

	return nil, fmt.Errorf("无法解析 %s 响应: %s", path, string(raw[:min(len(raw), 300)]))
}

var chatPaths = []string{"/chat/completions", "/v1/chat/completions", "/api/v1/chat/completions", "/api/chat/completions"}

// 聊天也可以尝试直连 AI API（不是 BFF）
const aiAPIBase = "https://api.agnes-ai.com/api"

// endpoint 是一个待尝试的 (baseURL, path) 组合。
type endpoint struct{ base, path string }

// chatEndpoints 生成所有要尝试的 (baseURL, path) 组合
func (c *Client) chatEndpoints() []endpoint {
	bases := []string{c.baseURL}
	// 如果 AI API 跟 BFF 不同，也加上
	if c.baseURL != aiAPIBase {
		bases = append(bases, aiAPIBase)
	}
	var eps []endpoint
	for _, b := range bases {
		for _, p := range chatPaths {
			eps = append(eps, endpoint{b, p})
		}
	}
	return eps
}

// tryEndpoints 依次尝试候选端点，返回第一个成功的结果，全部失败时携带最后一个错误。
func tryEndpoints[T any](eps []endpoint, failMsg string, call func(ep endpoint) (T, error)) (T, error) {
	var lastErr error
	for _, ep := range eps {
		result, err := call(ep)
		if err != nil {
			lastErr = err
			continue
		}
		return result, nil
	}
	var zero T
	return zero, fmt.Errorf("%s: %v", failMsg, lastErr)
}

func (c *Client) Chat(req ChatRequest) (*ChatResponse, error) {
	return tryEndpoints(c.chatEndpoints(), "所有聊天端点均失败", func(ep endpoint) (*ChatResponse, error) {
		return c.chatAt(ep.base, ep.path, req)
	})
}

// postChat 向指定 baseURL+path 发送聊天请求，并校验响应状态码。
// 调用方负责关闭返回的 resp.Body。
func (c *Client) postChat(baseURL, path string, req ChatRequest) (*http.Response, error) {
	body, _ := json.Marshal(req)

	r, err := authedRequest("POST", baseURL+path, c.token, body)
	if err != nil {
		return nil, err
	}

	resp, err := c.httpClient.Do(r)
	if err != nil {
		return nil, err
	}

	if resp.StatusCode == 404 {
		resp.Body.Close()
		return nil, fmt.Errorf("路径 %s 不存在 (404)", path)
	}
	if resp.StatusCode != 200 {
		b, _ := io.ReadAll(resp.Body)
		resp.Body.Close()
		return nil, fmt.Errorf("API error %d: %s", resp.StatusCode, string(b))
	}
	return resp, nil
}

// chatAt 尝试在指定 baseURL+path 发送聊天请求（非流式）
func (c *Client) chatAt(baseURL, path string, req ChatRequest) (*ChatResponse, error) {
	resp, err := c.postChat(baseURL, path, req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var chatResp ChatResponse
	if err := json.NewDecoder(resp.Body).Decode(&chatResp); err != nil {
		return nil, err
	}
	return &chatResp, nil
}

func (c *Client) ChatStream(req ChatRequest, onChunk func(string)) (string, error) {
	return tryEndpoints(c.chatEndpoints(), "所有聊天端点均失败", func(ep endpoint) (string, error) {
		return c.chatStreamAt(ep.base, ep.path, req, onChunk)
	})
}

// chatStreamAt 尝试在指定 baseURL+path 发送流式聊天请求
func (c *Client) chatStreamAt(baseURL, path string, req ChatRequest, onChunk func(string)) (string, error) {
	req.Stream = true

	resp, err := c.postChat(baseURL, path, req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	var fullContent string
	scanner := bufio.NewScanner(resp.Body)
	for scanner.Scan() {
		line := scanner.Text()
		if !strings.HasPrefix(line, "data: ") {
			continue
		}
		data := strings.TrimSpace(line[6:])
		if data == "[DONE]" {
			break
		}

		var chunk struct {
			Choices []struct {
				Delta struct {
					Content string `json:"content"`
				} `json:"delta"`
			} `json:"choices"`
		}
		if err := json.Unmarshal([]byte(data), &chunk); err != nil {
			continue
		}
		if len(chunk.Choices) > 0 {
			content := chunk.Choices[0].Delta.Content
			fullContent += content
			if onChunk != nil {
				onChunk(content)
			}
		}
	}
	return fullContent, scanner.Err()
}

type CreditsInfo struct {
	Level                int     `json:"level"`
	LevelName            string  `json:"level_name"`
	TotalBalance         float64 `json:"total_balance"`
	TimeSensitiveBalance float64 `json:"time_sensitive_balance"`
	PermanentBalance     float64 `json:"permanent_balance"`
	DailyFreeCredits     float64 `json:"daily_free_credits"`
	SubscriptionCredits  float64 `json:"subscription_credits"`
	EffectQuotaBalance   float64 `json:"effect_quota_balance"`
	DailyEffectQuota     float64 `json:"daily_effect_quota"`
	CurrentPeriodStart   int64   `json:"current_period_start"`
	CurrentPeriodEnd     int64   `json:"current_period_end"`
	Duration             int     `json:"duration"`
	CancelAtPeriodEnd    bool    `json:"cancel_at_period_end"`
}

type UsageInfo struct {
	Source      string `json:"source"`
	Raw         string `json:"raw"`
	Endpoint    string `json:"endpoint"`
}

var usageEndpoints = []string{
	"/api/v1/user/usage",
	"/api/v1/user/subscription",
	"/api/v1/user/quota",
	"/api/v1/user/credits",
	"/api/v1/user/billing",
}

const creditsPath = "/api/v2/subscription/credits-balance"

// jwtCreditsClient 是 QueryCreditsByJWT 使用的短超时客户端。
var jwtCreditsClient = &http.Client{Timeout: 15 * time.Second}

func (c *Client) GetCreditsBalance(baseURL string) (*CreditsInfo, error) {
	return queryCredits(c.httpClient, baseURL, c.token)
}

func QueryCreditsByJWT(baseURL, jwtToken string) (*CreditsInfo, error) {
	return queryCredits(jwtCreditsClient, baseURL, jwtToken)
}

// queryCredits 用给定 token 查询额度余额。
func queryCredits(client *http.Client, baseURL, token string) (*CreditsInfo, error) {
	req, err := authedRequest("GET", baseURL+creditsPath, token, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/json")

	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		b, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("credits API error %d: %s", resp.StatusCode, string(b))
	}

	var result struct {
		Code    string      `json:"code"`
		Message string      `json:"message"`
		Data    CreditsInfo `json:"data"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}
	if result.Code != "000000" {
		return nil, fmt.Errorf("credits API: %s", result.Message)
	}
	return &result.Data, nil
}

func (c *Client) GetUsage() (*UsageInfo, error) {
	var lastErr error
	for _, ep := range usageEndpoints {
		req, err := authedRequest("GET", c.baseURL+ep, c.token, nil)
		if err != nil {
			continue
		}
		req.Header.Set("Accept", "application/json")

		resp, err := c.httpClient.Do(req)
		if err != nil {
			lastErr = err
			continue
		}

		raw, _ := io.ReadAll(resp.Body)
		resp.Body.Close()

		if resp.StatusCode == 200 && len(raw) > 0 {
			return &UsageInfo{
				Source:   ep,
				Raw:      string(raw),
				Endpoint: c.baseURL + ep,
			}, nil
		}
		lastErr = fmt.Errorf("%s returned %d: %s", ep, resp.StatusCode, string(raw))
	}
	return nil, fmt.Errorf("所有用法查询接口均失败: %v", lastErr)
}
