package email

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

/*
Cloudflare Worker 临时邮箱（cloudflare_temp_email 兼容）。

配置 Options:
  - api_base:       Worker 地址（必填）
  - api_key:        API 密钥（可选）
  - auth_mode:      鉴权模式: none / bearer / x-api-key / x-admin-auth（可选，默认 none）
  - custom_auth:    自定义密码（可选，cloudflare_temp_email 的 PASSWORDS）
  - default_domain: 默认域名（可选，如不填则自动选已验证域名）
  - random_subdomain: true/false 是否启用随机子域（可选，默认 false）
*/

type CloudflareProvider struct {
	client           *http.Client
	apiBase          string
	apiKey           string
	authMode         string
	customAuth       string
	defaultDomain    string
	randomSubdomain  bool
	domainIndex      int
}

func init() {
	Register("cloudflare", func(cfg Config) (Provider, error) {
		base := GetOption(cfg.Options, "api_base")
		if base == "" {
			return nil, fmt.Errorf("Cloudflare 需要配置 api_base")
		}
		return &CloudflareProvider{
			client:          &http.Client{Timeout: 30 * time.Second},
			apiBase:         strings.TrimRight(base, "/"),
			apiKey:          GetOption(cfg.Options, "api_key"),
			authMode:        GetOption(cfg.Options, "auth_mode"),
			customAuth:      GetOption(cfg.Options, "custom_auth"),
			defaultDomain:   GetOption(cfg.Options, "default_domain"),
			randomSubdomain: GetOption(cfg.Options, "random_subdomain") == "true",
		}, nil
	})
}

func (p *CloudflareProvider) Name() string { return "cloudflare" }

func (p *CloudflareProvider) cfHeaders(contentType bool) map[string]string {
	h := map[string]string{}
	if contentType {
		h["Content-Type"] = "application/json"
	}
	mode := strings.ToLower(p.authMode)
	switch {
	case p.apiKey == "":
		// no auth
	case mode == "x-api-key":
		h["X-API-Key"] = p.apiKey
	case mode == "x-admin-auth":
		h["x-admin-auth"] = p.apiKey
	case mode != "none" && mode != "":
		h["Authorization"] = "Bearer " + p.apiKey
	}
	if p.customAuth != "" {
		h["x-custom-auth"] = p.customAuth
	}
	return h
}

func (p *CloudflareProvider) cfGet(path string) ([]byte, error) {
	req, _ := http.NewRequest("GET", p.apiBase+path, nil)
	for k, v := range p.cfHeaders(false) {
		req.Header.Set(k, v)
	}
	resp, err := p.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("Cloudflare GET %s HTTP %d", path, resp.StatusCode)
	}
	return io.ReadAll(resp.Body)
}

func (p *CloudflareProvider) cfPost(path string, payload interface{}) ([]byte, error) {
	body, _ := json.Marshal(payload)
	req, _ := http.NewRequest("POST", p.apiBase+path, bytes.NewReader(body))
	for k, v := range p.cfHeaders(true) {
		req.Header.Set(k, v)
	}
	resp, err := p.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		raw, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("Cloudflare POST %s HTTP %d: %s", path, resp.StatusCode, string(raw))
	}
	return io.ReadAll(resp.Body)
}

type cfDomain struct {
	Domain     string `json:"domain"`
	IsVerified bool   `json:"isVerified"`
	IsActive   bool   `json:"isActive"`
}

func (p *CloudflareProvider) getDomains() ([]cfDomain, error) {
	data, err := p.cfGet("/api/domains")
	if err != nil {
		return nil, fmt.Errorf("获取 Cloudflare 域名失败: %w", err)
	}
	var list []cfDomain
	if err := json.Unmarshal(data, &list); err == nil {
		return list, nil
	}
	// 可能是 { data: [...] }
	var wrapper struct {
		Data []cfDomain `json:"data"`
	}
	if err := json.Unmarshal(data, &wrapper); err == nil {
		return wrapper.Data, nil
	}
	return nil, fmt.Errorf("Cloudflare 域名格式异常: %s", string(data[:min(len(data), 200)]))
}

func (p *CloudflareProvider) CreateEmail(ctx context.Context) (string, string, error) {
	domain := p.defaultDomain
	if domain == "" {
		domains, err := p.getDomains()
		if err != nil {
			return "", "", err
		}
		// 优先选已验证域名
		for _, d := range domains {
			if d.IsVerified && d.Domain != "" {
				domain = d.Domain
				break
			}
		}
		if domain == "" && len(domains) > 0 {
			domain = domains[0].Domain
		}
	}

	username := generateUsername(10)
	payload := map[string]interface{}{
		"name": username,
	}
	if domain != "" {
		payload["domain"] = domain
	}
	if p.randomSubdomain {
		payload["enableRandomSubdomain"] = true
	}

	data, err := p.cfPost("/api/new_address", payload)
	if err != nil {
		// fallback: 先列域名再走 mailbox 流程
		domains, dErr := p.getDomains()
		if dErr != nil || len(domains) == 0 {
			return "", "", err
		}
		verified := domains[0]
		for _, d := range domains {
			if d.IsVerified {
				verified = d
				break
			}
		}
		address := fmt.Sprintf("%s@%s", username, verified.Domain)
		password := generateUsername(16)
		createPayload := map[string]interface{}{
			"address":   address,
			"password":  password,
			"expiresIn": 0,
		}
		// 尝试 /api/accounts
		createData, cErr := p.cfPost("/api/accounts", createPayload)
		if cErr != nil {
			return "", "", fmt.Errorf("Cloudflare 创建邮箱失败: %v (primary: %v)", cErr, err)
		}
		// 获取 token
		tokenPayload := map[string]string{"address": address, "password": password}
		tokenData, tErr := p.cfPost("/api/token", tokenPayload)
		if tErr != nil {
			return "", "", fmt.Errorf("Cloudflare 获取 token 失败: %w", tErr)
		}
		var tokenResult struct {
			Token string `json:"token"`
			Data  *struct {
				Token string `json:"token"`
			} `json:"data"`
		}
		if json.Unmarshal(tokenData, &tokenResult); tokenResult.Token != "" {
			return address, tokenResult.Token, nil
		}
		if tokenResult.Data != nil && tokenResult.Data.Token != "" {
			return address, tokenResult.Data.Token, nil
		}
		_ = createData
		return address, "", nil
	}

	var result struct {
		Address string `json:"address"`
		JWT     string `json:"jwt"`
	}
	if err := json.Unmarshal(data, &result); err != nil {
		return "", "", fmt.Errorf("Cloudflare 解析创建结果失败: %w", err)
	}
	if result.Address == "" || result.JWT == "" {
		return "", "", fmt.Errorf("Cloudflare 创建结果缺少 address/jwt: %s", string(data))
	}
	return result.Address, result.JWT, nil
}

func (p *CloudflareProvider) getMessages(token string) ([]map[string]interface{}, error) {
	req, _ := http.NewRequest("GET", p.apiBase+"/api/mails", nil)
	headers := map[string]string{
		"Authorization": "Bearer " + token,
	}
	if p.customAuth != "" {
		headers["x-custom-auth"] = p.customAuth
	}
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	resp, err := p.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	data, _ := io.ReadAll(resp.Body)
	var list []map[string]interface{}
	if json.Unmarshal(data, &list) == nil {
		return list, nil
	}
	var wrapper struct {
		Data []map[string]interface{} `json:"data"`
	}
	if json.Unmarshal(data, &wrapper) == nil {
		return wrapper.Data, nil
	}
	return nil, nil
}

func (p *CloudflareProvider) getMessageDetail(token, msgID string) (map[string]interface{}, error) {
	url := p.apiBase + "/api/mail/" + msgID
	req, _ := http.NewRequest("GET", url, nil)
	headers := map[string]string{
		"Authorization": "Bearer " + token,
	}
	if p.customAuth != "" {
		headers["x-custom-auth"] = p.customAuth
	}
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	resp, err := p.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	data, _ := io.ReadAll(resp.Body)
	var result map[string]interface{}
	if json.Unmarshal(data, &result) == nil {
		if inner, ok := result["data"].(map[string]interface{}); ok {
			return inner, nil
		}
		return result, nil
	}
	return nil, fmt.Errorf("解析失败")
}

func (p *CloudflareProvider) WaitForCode(ctx context.Context, email, token string, timeout time.Duration) (string, error) {
	deadline := time.Now().Add(timeout)
	seen := map[string]int{}
	nextResendAt := time.Now().Add(35 * time.Second)

	for time.Now().Before(deadline) {
		select {
		case <-ctx.Done():
			return "", ctx.Err()
		default:
		}

		messages, err := p.getMessages(token)
		if err != nil {
			time.Sleep(3 * time.Second)
			continue
		}

		for _, msg := range messages {
			msgID, _ := msg["id"].(string)
			if msgID == "" {
				msgID, _ = msg["msgid"].(string)
			}
			if msgID == "" {
				continue
			}
			attempt := seen[msgID]
			if attempt >= 5 {
				continue
			}
			seen[msgID] = attempt + 1

			// 检查收件人
			toList, _ := msg["to"].([]interface{})
			if len(toList) > 0 {
				matched := false
				for _, t := range toList {
					if tmap, ok := t.(map[string]interface{}); ok {
						if addr, ok := tmap["address"].(string); ok && strings.EqualFold(addr, email) {
							matched = true
							break
						}
					}
				}
				if !matched {
					continue
				}
			}

			// 拼正文
			body := ""
			for _, field := range []string{"text", "raw", "content", "intro", "body", "snippet"} {
				if v, ok := msg[field].(string); ok && v != "" {
					body += "\n" + v
				}
			}
			if htmlList, ok := msg["html"].([]interface{}); ok {
				for _, h := range htmlList {
					if hs, ok := h.(string); ok {
						body += "\n" + stripHTML(hs)
					}
				}
			}
			subject, _ := msg["subject"].(string)

			// 获取邮件详情
			if detail, err := p.getMessageDetail(token, msgID); err == nil {
				for _, field := range []string{"text", "raw", "content", "intro", "body", "snippet"} {
					if v, ok := detail[field].(string); ok && v != "" {
						body += "\n" + v
					}
				}
				if htmlList2, ok := detail["html"].([]interface{}); ok {
					for _, h := range htmlList2 {
						if hs, ok := h.(string); ok {
							body += "\n" + stripHTML(hs)
						}
					}
				}
				if s, ok := detail["subject"].(string); ok && s != "" {
					subject = s
				}
			}

			if code := extractVerificationCode(body); code != "" {
				_ = subject
				return code, nil
			}
		}

		// 自动重发逻辑
		if time.Now().After(nextResendAt) {
			nextResendAt = time.Now().Add(35 * time.Second)
		}

		time.Sleep(3 * time.Second)
	}
	return "", fmt.Errorf("Cloudflare 验证码轮询超时 (%v)", timeout)
}

var _ Provider = (*CloudflareProvider)(nil)
