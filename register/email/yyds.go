package email

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

/*
YYDS 临时邮箱。

配置 Options:
  - api_key:        API 密钥（与 jwt 二选一）
  - jwt:            JWT token（与 api_key 二选一）
  - default_domain: 固定域名（可选，留空自动选已验证域名）
*/

const yydsAPIBase = "https://maliapi.215.im/v1"

type YYDSProvider struct {
	client        *http.Client
	apiKey        string
	jwt           string
	defaultDomain string
}

func init() {
	Register("yyds", func(cfg Config) (Provider, error) {
		apiKey := GetOption(cfg.Options, "api_key")
		jwt := GetOption(cfg.Options, "jwt")
		if apiKey == "" && jwt == "" {
			return nil, fmt.Errorf("YYDS 需要配置 api_key 或 jwt")
		}
		return &YYDSProvider{
			client:        newHTTPClient(),
			apiKey:        apiKey,
			jwt:           jwt,
			defaultDomain: GetOption(cfg.Options, "default_domain"),
		}, nil
	})
}

func (p *YYDSProvider) Name() string { return "yyds" }

func (p *YYDSProvider) authHeaders(contentType bool) map[string]string {
	h := map[string]string{}
	if contentType {
		h["Content-Type"] = "application/json"
	}
	if p.jwt != "" {
		h["Authorization"] = "Bearer " + p.jwt
	} else if p.apiKey != "" {
		h["X-API-Key"] = p.apiKey
	}
	return h
}

func (p *YYDSProvider) yydsGet(path string, params map[string]string) ([]byte, error) {
	return do(p.client, request{
		Method:      "GET",
		URL:         yydsAPIBase + path,
		Headers:     p.authHeaders(false),
		Query:       params,
		Label:       "YYDS GET " + path,
		AllowStatus: statusOK,
	})
}

func (p *YYDSProvider) yydsPost(path string, payload interface{}) ([]byte, error) {
	return do(p.client, request{
		Method:      "POST",
		URL:         yydsAPIBase + path,
		Headers:     p.authHeaders(true),
		Payload:     payload,
		Label:       "YYDS POST " + path,
		AllowStatus: statusBelow400,
	})
}

type yydsResp struct {
	Success bool            `json:"success"`
	Data    json.RawMessage `json:"data,omitempty"`
	Message string          `json:"message,omitempty"`
}

func (p *YYDSProvider) getDomains() ([]map[string]interface{}, error) {
	data, err := p.yydsGet("/domains", nil)
	if err != nil {
		return nil, err
	}
	var resp yydsResp
	if err := json.Unmarshal(data, &resp); err != nil || !resp.Success {
		return nil, fmt.Errorf("YYDS 获取域名失败: %s", string(data))
	}
	var domains []map[string]interface{}
	json.Unmarshal(resp.Data, &domains)
	return domains, nil
}

func (p *YYDSProvider) pickDomain() string {
	if p.defaultDomain != "" {
		return p.defaultDomain
	}
	domains, err := p.getDomains()
	if err != nil || len(domains) == 0 {
		return ""
	}
	// 优先选已验证的私有域
	for _, d := range domains {
		if verified, _ := d["isVerified"].(bool); verified {
			if isPublic, _ := d["isPublic"].(bool); !isPublic {
				if domain, ok := d["domain"].(string); ok && domain != "" {
					return domain
				}
			}
		}
	}
	// 再选已验证的公共域
	for _, d := range domains {
		if verified, _ := d["isVerified"].(bool); verified {
			if domain, ok := d["domain"].(string); ok && domain != "" {
				return domain
			}
		}
	}
	if len(domains) > 0 {
		if domain, ok := domains[0]["domain"].(string); ok {
			return domain
		}
	}
	return ""
}

func (p *YYDSProvider) CreateEmail(ctx context.Context) (string, string, error) {
	domain := p.pickDomain()
	if domain == "" {
		return "", "", fmt.Errorf("YYDS 无可用域名")
	}
	username := generateUsername(10)
	payload := map[string]interface{}{
		"localPart": username,
		"domain":    domain,
	}
	data, err := p.yydsPost("/accounts", payload)
	if err != nil {
		return "", "", fmt.Errorf("YYDS 创建邮箱失败: %w", err)
	}
	var resp yydsResp
	if err := json.Unmarshal(data, &resp); err != nil || !resp.Success {
		return "", "", fmt.Errorf("YYDS 创建邮箱失败: %s", string(data))
	}
	var acct struct {
		Address string `json:"address"`
		Token   string `json:"token"`
	}
	if err := json.Unmarshal(resp.Data, &acct); err != nil {
		return "", "", fmt.Errorf("YYDS 解析创建结果失败: %w", err)
	}
	address := acct.Address
	if address == "" {
		address = fmt.Sprintf("%s@%s", username, domain)
	}
	token := acct.Token
	if token == "" {
		// 手动获取 token
		tokenPayload := map[string]string{"address": address}
		tokenData, tErr := p.yydsPost("/token", tokenPayload)
		if tErr != nil {
			return address, "", nil
		}
		var tokenResp yydsResp
		if json.Unmarshal(tokenData, &tokenResp); tokenResp.Success {
			var tokenResult struct {
				Token string `json:"token"`
			}
			json.Unmarshal(tokenResp.Data, &tokenResult)
			token = tokenResult.Token
		}
	}
	return address, token, nil
}

func (p *YYDSProvider) getMessages(address, token string) ([]map[string]interface{}, error) {
	data, err := p.yydsGet("/messages", map[string]string{"address": address})
	if err != nil {
		return nil, err
	}
	var resp yydsResp
	if err := json.Unmarshal(data, &resp); err != nil || !resp.Success {
		return nil, fmt.Errorf("YYDS 获取邮件失败: %s", string(data))
	}
	var msgData struct {
		Messages []map[string]interface{} `json:"messages"`
	}
	if err := json.Unmarshal(resp.Data, &msgData); err != nil {
		return nil, err
	}
	return msgData.Messages, nil
}

func (p *YYDSProvider) getMessageDetail(msgID, token string) (map[string]interface{}, error) {
	data, err := p.yydsGet("/messages/"+msgID, nil)
	if err != nil {
		return nil, err
	}
	var resp yydsResp
	if err := json.Unmarshal(data, &resp); err != nil || !resp.Success {
		return nil, fmt.Errorf("YYDS 获取邮件详情失败: %s", string(data))
	}
	var detail map[string]interface{}
	json.Unmarshal(resp.Data, &detail)
	return detail, nil
}

func (p *YYDSProvider) WaitForCode(ctx context.Context, email, token string, timeout time.Duration) (string, error) {
	seen := map[string]bool{}

	return pollForCode(ctx, "YYDS", timeout, pollInterval, func() (string, error) {
		messages, err := p.getMessages(email, token)
		if err != nil {
			return "", err
		}

		for _, msg := range messages {
			msgID, _ := msg["id"].(string)
			if msgID == "" || seen[msgID] {
				continue
			}
			if !recipientMatches(msg["to"], email) {
				seen[msgID] = true
				continue
			}

			detail, err := p.getMessageDetail(msgID, token)
			if err != nil {
				continue
			}
			seen[msgID] = true

			if code := extractVerificationCode(messageBody(detail)); code != "" {
				return code, nil
			}
		}
		return "", nil
	})
}

var _ Provider = (*YYDSProvider)(nil)
