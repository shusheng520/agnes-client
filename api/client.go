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

func (c *Client) ListModels() ([]Model, error) {
	// 尝试多个路径，BFF 可能在不同路径下提供模型列表
	paths := []string{"/models", "/v1/models", "/api/v1/models", "/api/models"}
	var lastErr error
	for _, p := range paths {
		models, err := c.listModelsAt(p)
		if err != nil {
			lastErr = err
			continue
		}
		// 成功获取到列表（可能为空），直接返回
		return models, nil
	}
	return nil, fmt.Errorf("所有模型端点均失败: %v", lastErr)
}

// listModelsAt 尝试在指定路径获取模型列表
func (c *Client) listModelsAt(path string) ([]Model, error) {
	req, err := http.NewRequest("GET", c.baseURL+path, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+c.token)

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

		var arr []Model

		// 1. data 本身是数组
		if json.Unmarshal(wrapped.Data, &arr) == nil && len(arr) > 0 {
			return arr, nil
		}

		// 2. data.models 是数组
		var withModels struct {
			Models []Model `json:"models"`
		}
		if json.Unmarshal(wrapped.Data, &withModels) == nil && len(withModels.Models) > 0 {
			return withModels.Models, nil
		}

		// 3. data.data 是数组（套娃，OpenAI 格式）
		var nestedData struct {
			Data []Model `json:"data"`
		}
		if json.Unmarshal(wrapped.Data, &nestedData) == nil && len(nestedData.Data) > 0 {
			return nestedData.Data, nil
		}

		// data 是其他形状，报错让调用方继续尝试其他路径
		return nil, fmt.Errorf("路径 %s 返回无法识别的模型数据: %s", path, string(wrapped.Data[:min(len(wrapped.Data), 300)]))
	}

	// 没有外层包装，直接试数组
	var direct []Model
	if json.Unmarshal(raw, &direct) == nil && len(direct) > 0 {
		return direct, nil
	}

	// 直接对象里的 data 数组
	var flat struct {
		Data []Model `json:"data"`
	}
	if json.Unmarshal(raw, &flat) == nil && len(flat.Data) > 0 {
		return flat.Data, nil
	}

	return nil, fmt.Errorf("无法解析 %s 响应: %s", path, string(raw[:min(len(raw), 300)]))
}

var chatPaths = []string{"/chat/completions", "/v1/chat/completions", "/api/v1/chat/completions", "/api/chat/completions"}

// 聊天也可以尝试直连 AI API（不是 BFF）
const aiAPIBase = "https://api.agnes-ai.com/api"

// chatEndpoints 生成所有要尝试的 (baseURL, path) 组合
func (c *Client) chatEndpoints() []struct{ base, path string } {
	bases := []string{c.baseURL}
	// 如果 AI API 跟 BFF 不同，也加上
	if c.baseURL != aiAPIBase {
		bases = append(bases, aiAPIBase)
	}
	var eps []struct{ base, path string }
	for _, b := range bases {
		for _, p := range chatPaths {
			eps = append(eps, struct{ base, path string }{b, p})
		}
	}
	return eps
}

func (c *Client) Chat(req ChatRequest) (*ChatResponse, error) {
	var lastErr error
	for _, ep := range c.chatEndpoints() {
		resp, err := c.chatAt(ep.base, ep.path, req)
		if err != nil {
			lastErr = err
			continue
		}
		return resp, nil
	}
	return nil, fmt.Errorf("所有聊天端点均失败: %v", lastErr)
}

// chatAt 尝试在指定 baseURL+path 发送聊天请求（非流式）
func (c *Client) chatAt(baseURL, path string, req ChatRequest) (*ChatResponse, error) {
	body, err := json.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("序列化请求失败: %w", err)
	}

	r, err := http.NewRequest("POST", baseURL+path, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	r.Header.Set("Authorization", "Bearer "+c.token)
	r.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(r)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode == 404 {
		return nil, fmt.Errorf("路径 %s 不存在 (404)", path)
	}
	if resp.StatusCode != 200 {
		b, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("API error %d: %s", resp.StatusCode, string(b))
	}

	var chatResp ChatResponse
	if err := json.NewDecoder(resp.Body).Decode(&chatResp); err != nil {
		return nil, err
	}
	return &chatResp, nil
}

func (c *Client) ChatStream(req ChatRequest, onChunk func(string)) (string, error) {
	var lastErr error
	for _, ep := range c.chatEndpoints() {
		full, err := c.chatStreamAt(ep.base, ep.path, req, onChunk)
		if err != nil {
			// Once content has been streamed to the caller, retrying another
			// endpoint would duplicate it: surface the error instead.
			if full != "" {
				return full, err
			}
			lastErr = err
			continue
		}
		return full, nil
	}
	return "", fmt.Errorf("所有聊天端点均失败: %v", lastErr)
}

// truncateForError shortens a payload so it can be embedded in an error message.
func truncateForError(s string) string {
	const limit = 200
	if len(s) <= limit {
		return s
	}
	return s[:limit] + "..."
}

// chatStreamAt 尝试在指定 baseURL+path 发送流式聊天请求
func (c *Client) chatStreamAt(baseURL, path string, req ChatRequest, onChunk func(string)) (string, error) {
	req.Stream = true
	body, err := json.Marshal(req)
	if err != nil {
		return "", fmt.Errorf("序列化请求失败: %w", err)
	}

	r, err := http.NewRequest("POST", baseURL+path, bytes.NewReader(body))
	if err != nil {
		return "", err
	}
	r.Header.Set("Authorization", "Bearer "+c.token)
	r.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(r)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode == 404 {
		return "", fmt.Errorf("路径 %s 不存在 (404)", path)
	}
	if resp.StatusCode != 200 {
		b, _ := io.ReadAll(resp.Body)
		return "", fmt.Errorf("API error %d: %s", resp.StatusCode, string(b))
	}

	var fullContent string
	scanner := bufio.NewScanner(resp.Body)
	// SSE chunks (e.g. multimodal payloads) can exceed the 64KB default limit.
	scanner.Buffer(make([]byte, 0, 64*1024), 1024*1024)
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
			return fullContent, fmt.Errorf("解析流式数据块失败: %w (%s)", err, truncateForError(data))
		}
		if len(chunk.Choices) > 0 {
			content := chunk.Choices[0].Delta.Content
			fullContent += content
			if onChunk != nil {
				onChunk(content)
			}
		}
	}
	if err := scanner.Err(); err != nil {
		return fullContent, fmt.Errorf("读取流式响应失败: %w", err)
	}
	return fullContent, nil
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

func (c *Client) GetCreditsBalance(baseURL string) (*CreditsInfo, error) {
	req, err := http.NewRequest("GET", baseURL+"/api/v2/subscription/credits-balance", nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+c.token)
	req.Header.Set("Accept", "application/json")

	resp, err := c.httpClient.Do(req)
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

func QueryCreditsByJWT(baseURL, jwtToken string) (*CreditsInfo, error) {
	req, err := http.NewRequest("GET", baseURL+"/api/v2/subscription/credits-balance", nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+jwtToken)
	req.Header.Set("Accept", "application/json")

	resp, err := (&http.Client{Timeout: 15 * time.Second}).Do(req)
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
		req, err := http.NewRequest("GET", c.baseURL+ep, nil)
		if err != nil {
			lastErr = fmt.Errorf("%s 请求构建失败: %w", ep, err)
			continue
		}
		req.Header.Set("Authorization", "Bearer "+c.token)
		req.Header.Set("Accept", "application/json")

		resp, err := c.httpClient.Do(req)
		if err != nil {
			lastErr = err
			continue
		}

		raw, readErr := io.ReadAll(resp.Body)
		resp.Body.Close()
		if readErr != nil {
			lastErr = fmt.Errorf("%s 响应读取失败: %w", ep, readErr)
			continue
		}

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
