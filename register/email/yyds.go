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
			client:        &http.Client{Timeout: 30 * time.Second},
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
	req, _ := http.NewRequest("GET", yydsAPIBase+path, nil)
	for k, v := range p.authHeaders(false) {
		req.Header.Set(k, v)
	}
	if params != nil {
		q := req.URL.Query()
		for k, v := range params {
			q.Set(k, v)
		}
		req.URL.RawQuery = q.Encode()
	}
	resp, err := p.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("YYDS GET %s HTTP %d", path, resp.StatusCode)
	}
	return io.ReadAll(resp.Body)
}

func (p *YYDSProvider) yydsPost(path string, payload interface{}) ([]byte, error) {
	body, _ := json.Marshal(payload)
	req, _ := http.NewRequest("POST", yydsAPIBase+path, bytes.NewReader(body))
	for k, v := range p.authHeaders(true) {
		req.Header.Set(k, v)
	}
	resp, err := p.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		raw, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("YYDS POST %s HTTP %d: %s", path, resp.StatusCode, string(raw))
	}
	return io.ReadAll(resp.Body)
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
	deadline := time.Now().Add(timeout)
	seen := map[string]bool{}

	for time.Now().Before(deadline) {
		select {
		case <-ctx.Done():
			return "", ctx.Err()
		default:
		}

		messages, err := p.getMessages(email, token)
		if err != nil {
			time.Sleep(3 * time.Second)
			continue
		}

		for _, msg := range messages {
			msgID, _ := msg["id"].(string)
			if msgID == "" || seen[msgID] {
				continue
			}
			toAddrs, _ := msg["to"].([]interface{})
			if len(toAddrs) > 0 {
				matched := false
				for _, t := range toAddrs {
					if tm, ok := t.(map[string]interface{}); ok {
						if addr, ok := tm["address"].(string); ok && strings.EqualFold(addr, email) {
							matched = true
							break
						}
					}
				}
				if !matched {
					seen[msgID] = true
					continue
				}
			}

			detail, err := p.getMessageDetail(msgID, token)
			if err != nil {
				continue
			}
			seen[msgID] = true

			body := ""
			if text, ok := detail["text"].(string); ok {
				body = text
			}
			if htmlList, ok := detail["html"].([]interface{}); ok {
				for _, h := range htmlList {
					if hs, ok := h.(string); ok {
						body += "\n" + stripHTML(hs)
					}
				}
			}
			if code := extractVerificationCode(body); code != "" {
				return code, nil
			}
		}

		time.Sleep(3 * time.Second)
	}
	return "", fmt.Errorf("YYDS 验证码轮询超时 (%v)", timeout)
}

var _ Provider = (*YYDSProvider)(nil)
