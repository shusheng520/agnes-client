package email

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"agnes-client/internal/jsonx"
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
			client:          newHTTPClient(),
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
	return do(p.client, request{
		Method:      "GET",
		URL:         p.apiBase + path,
		Headers:     p.cfHeaders(false),
		Label:       "Cloudflare GET " + path,
		AllowStatus: statusOK,
	})
}

func (p *CloudflareProvider) cfPost(path string, payload interface{}) ([]byte, error) {
	return do(p.client, request{
		Method:      "POST",
		URL:         p.apiBase + path,
		Headers:     p.cfHeaders(true),
		Payload:     payload,
		Label:       "Cloudflare POST " + path,
		AllowStatus: statusBelow400,
	})
}

// mailboxHeaders 是读取邮箱（列表/详情）时的鉴权头，用邮箱 token 而非 API key。
func (p *CloudflareProvider) mailboxHeaders(token string) map[string]string {
	h := map[string]string{"Authorization": "Bearer " + token}
	if p.customAuth != "" {
		h["x-custom-auth"] = p.customAuth
	}
	return h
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
	list, ok := jsonx.UnmarshalList[cfDomain](data)
	if !ok {
		return nil, fmt.Errorf("Cloudflare 域名格式异常: %s", truncate(string(data), 200))
	}
	return list, nil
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
	data, err := do(p.client, request{
		Method:      "GET",
		URL:         p.apiBase + "/api/mails",
		Headers:     p.mailboxHeaders(token),
		Label:       "Cloudflare 获取邮件列表",
		AllowStatus: statusOK,
	})
	if err != nil {
		return nil, err
	}
	list, _ := jsonx.UnmarshalList[map[string]interface{}](data)
	return list, nil
}

func (p *CloudflareProvider) getMessageDetail(token, msgID string) (map[string]interface{}, error) {
	data, err := do(p.client, request{
		Method:      "GET",
		URL:         p.apiBase + "/api/mail/" + msgID,
		Headers:     p.mailboxHeaders(token),
		Label:       "Cloudflare 获取邮件详情",
		AllowStatus: statusOK,
	})
	if err != nil {
		return nil, err
	}
	var result map[string]interface{}
	if json.Unmarshal(data, &result) != nil {
		return nil, fmt.Errorf("Cloudflare 邮件详情解析失败")
	}
	if inner, ok := result["data"].(map[string]interface{}); ok {
		return inner, nil
	}
	return result, nil
}

func (p *CloudflareProvider) WaitForCode(ctx context.Context, email, token string, timeout time.Duration) (string, error) {
	attempts := map[string]int{}

	return pollForCode(ctx, "Cloudflare", timeout, pollInterval, func() (string, error) {
		messages, err := p.getMessages(token)
		if err != nil {
			return "", err
		}

		for _, msg := range messages {
			msgID := firstString(msg, "id", "msgid")
			if msgID == "" || attempts[msgID] >= 5 {
				continue
			}
			attempts[msgID]++

			if !recipientMatches(msg["to"], email) {
				continue
			}

			body := messageBody(msg)
			if detail, err := p.getMessageDetail(token, msgID); err == nil {
				body += messageBody(detail)
			}

			if code := extractVerificationCode(body); code != "" {
				return code, nil
			}
		}
		return "", nil
	})
}

var _ Provider = (*CloudflareProvider)(nil)
