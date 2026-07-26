package email

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync"
	"time"
)

/*
CloudMail（maillab/cloud-mail）临时邮箱。

配置 Options:
  - url:           CloudMail 服务地址（必填）
  - admin_email:   管理员邮箱（必填）
  - admin_password: 管理员密码（必填）
  - domains:       可用域名列表，逗号分隔（必填）
*/

type CloudmailProvider struct {
	client        *http.Client
	url           string
	adminEmail    string
	adminPassword string
	domains       []string
	domainIndex   int

	mu          sync.Mutex
	publicToken string
	tokenConfig string // cache key
	accountIDs  map[string]string
}

func init() {
	Register("cloudmail", func(cfg Config) (Provider, error) {
		url := GetOption(cfg.Options, "url")
		adminEmail := GetOption(cfg.Options, "admin_email")
		adminPassword := GetOption(cfg.Options, "admin_password")
		domainsStr := GetOption(cfg.Options, "domains")
		if url == "" || adminEmail == "" || adminPassword == "" || domainsStr == "" {
			return nil, fmt.Errorf("CloudMail 需要配置 url、admin_email、admin_password、domains")
		}
		domains := strings.FieldsFunc(domainsStr, func(r rune) bool { return r == ',' || r == '，' || r == ' ' })
		return &CloudmailProvider{
			client:        &http.Client{Timeout: 30 * time.Second},
			url:           strings.TrimRight(url, "/"),
			adminEmail:    adminEmail,
			adminPassword: adminPassword,
			domains:       domains,
			accountIDs:    make(map[string]string),
		}, nil
	})
}

func (p *CloudmailProvider) Name() string { return "cloudmail" }

func (p *CloudmailProvider) cmLogin() (string, error) {
	payload := map[string]string{"email": p.adminEmail, "password": p.adminPassword}
	body, _ := json.Marshal(payload)
	resp, err := p.client.Post(p.url+"/api/login", "application/json", bytes.NewReader(body))
	if err != nil {
		return "", fmt.Errorf("CloudMail 登录失败: %w", err)
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}
	var result struct {
		Code int                    `json:"code"`
		Data map[string]interface{} `json:"data"`
	}
	if json.Unmarshal(data, &result); result.Code != 200 || result.Data == nil {
		return "", fmt.Errorf("CloudMail 登录失败: %s", string(data))
	}
	token, _ := result.Data["token"].(string)
	if token == "" {
		return "", fmt.Errorf("CloudMail 登录响应缺少 token")
	}
	return token, nil
}

func (p *CloudmailProvider) genPublicToken() (string, error) {
	payload := map[string]string{"email": p.adminEmail, "password": p.adminPassword}
	body, _ := json.Marshal(payload)
	resp, err := p.client.Post(p.url+"/api/public/genToken", "application/json", bytes.NewReader(body))
	if err != nil {
		return "", fmt.Errorf("CloudMail 获取公开 token 失败: %w", err)
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}
	var result struct {
		Code int                    `json:"code"`
		Data map[string]interface{} `json:"data"`
	}
	if json.Unmarshal(data, &result); result.Code != 200 || result.Data == nil {
		return "", fmt.Errorf("CloudMail 获取公开 token 失败: %s", string(data))
	}
	token, _ := result.Data["token"].(string)
	if token == "" {
		return "", fmt.Errorf("CloudMail 公开 token 为空")
	}
	return token, nil
}

func (p *CloudmailProvider) getSharedToken() string {
	p.mu.Lock()
	defer p.mu.Unlock()
	cacheKey := p.url + "|" + p.adminEmail + "|" + p.adminPassword
	if p.publicToken != "" && p.tokenConfig == cacheKey {
		return p.publicToken
	}
	token, err := p.genPublicToken()
	if err != nil {
		return ""
	}
	p.publicToken = token
	p.tokenConfig = cacheKey
	return token
}

func (p *CloudmailProvider) refreshSharedToken() string {
	p.mu.Lock()
	defer p.mu.Unlock()
	token, err := p.genPublicToken()
	if err != nil {
		return ""
	}
	p.publicToken = token
	p.tokenConfig = p.url + "|" + p.adminEmail + "|" + p.adminPassword
	return token
}

func (p *CloudmailProvider) addAddress(address string) (string, error) {
	jwt, err := p.cmLogin()
	if err != nil {
		return "", err
	}
	payload := map[string]string{"email": address, "token": ""}
	body, _ := json.Marshal(payload)
	req, _ := http.NewRequest("POST", p.url+"/api/account/add", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", jwt)
	resp, err := p.client.Do(req)
	if err != nil {
		return "", fmt.Errorf("CloudMail 添加邮箱失败: %w", err)
	}
	defer resp.Body.Close()
	data, _ := io.ReadAll(resp.Body)
	var result struct {
		Code int                    `json:"code"`
		Data map[string]interface{} `json:"data"`
	}
	if json.Unmarshal(data, &result); result.Code != 200 {
		return "", fmt.Errorf("CloudMail 添加邮箱失败: %s", string(data))
	}
	accountID := ""
	if result.Data != nil {
		accountID, _ = result.Data["accountId"].(string)
		if accountID == "" {
			id, _ := result.Data["id"].(string)
			accountID = id
		}
	}
	return accountID, nil
}

func (p *CloudmailProvider) publicEmailList(publicToken, toEmail string) ([]map[string]interface{}, error) {
	payload := map[string]interface{}{"size": 20}
	if toEmail != "" {
		payload["toEmail"] = toEmail
	}
	body, _ := json.Marshal(payload)
	req, _ := http.NewRequest("POST", p.url+"/api/public/emailList", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", publicToken)
	resp, err := p.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	data, _ := io.ReadAll(resp.Body)
	var result struct {
		Code int           `json:"code"`
		Data []map[string]interface{} `json:"data"`
	}
	if json.Unmarshal(data, &result); result.Code != 200 {
		return nil, fmt.Errorf("CloudMail 查询邮件失败: %s", string(data))
	}
	if len(result.Data) > 0 {
		return result.Data, nil
	}
	// 可能 data 是对象含 list
	var result2 struct {
		Code int `json:"code"`
		Data struct {
			List []map[string]interface{} `json:"list"`
		} `json:"data"`
	}
	if json.Unmarshal(data, &result2); result2.Code == 200 && len(result2.Data.List) > 0 {
		return result2.Data.List, nil
	}
	return nil, nil
}

func (p *CloudmailProvider) CreateEmail(ctx context.Context) (string, string, error) {
	if len(p.domains) == 0 {
		return "", "", fmt.Errorf("CloudMail 未配置 domains")
	}
	p.mu.Lock()
	domain := p.domains[p.domainIndex%len(p.domains)]
	p.domainIndex++
	p.mu.Unlock()

	username := generateUsername(10)
	address := fmt.Sprintf("%s@%s", username, domain)
	accountID, err := p.addAddress(address)
	if err != nil {
		return "", "", err
	}
	if accountID != "" {
		p.mu.Lock()
		p.accountIDs[address] = accountID
		p.mu.Unlock()
	}
	// cloudmail 用 email 地址作为 token（通过公开 token 查询）
	return address, address, nil
}

func (p *CloudmailProvider) WaitForCode(ctx context.Context, email, token string, timeout time.Duration) (string, error) {
	deadline := time.Now().Add(timeout)
	seen := map[string]int{}
	nextResendAt := time.Now().Add(35 * time.Second)

	publicToken := p.getSharedToken()

	for time.Now().Before(deadline) {
		select {
		case <-ctx.Done():
			return "", ctx.Err()
		default:
		}

		if publicToken == "" {
			publicToken = p.getSharedToken()
			if publicToken == "" {
				time.Sleep(3 * time.Second)
				continue
			}
		}

		messages, err := p.publicEmailList(publicToken, email)
		if err != nil {
			errStr := err.Error()
			if strings.Contains(errStr, "token") || strings.Contains(errStr, "401") || strings.Contains(errStr, "unauthorized") {
				publicToken = p.refreshSharedToken()
			}
			time.Sleep(3 * time.Second)
			continue
		}

		for _, msg := range messages {
			msgID, _ := msg["emailId"].(string)
			if msgID == "" {
				msgID, _ = msg["id"].(string)
			}
			if msgID == "" {
				continue
			}
			attempt := seen[msgID]
			if attempt >= 5 {
				continue
			}
			seen[msgID] = attempt + 1

			body := ""
			for _, field := range []string{"content", "text", "textContent", "text_content", "body", "snippet", "intro"} {
				if v, ok := msg[field].(string); ok && v != "" {
					body += "\n" + v
				}
			}
			if htmlVal, ok := msg["html"].(string); ok && htmlVal != "" {
				body += "\n" + stripHTML(htmlVal)
			} else if htmlList, ok := msg["html"].([]interface{}); ok {
				for _, h := range htmlList {
					if hs, ok := h.(string); ok {
						body += "\n" + stripHTML(hs)
					}
				}
			}
			if htmlVal2, ok := msg["htmlContent"].(string); ok && htmlVal2 != "" {
				body += "\n" + stripHTML(htmlVal2)
			}
			subject, _ := msg["subject"].(string)

			_ = subject
			if code := extractVerificationCode(body); code != "" {
				return code, nil
			}
		}

		if time.Now().After(nextResendAt) {
			nextResendAt = time.Now().Add(35 * time.Second)
		}

		time.Sleep(3 * time.Second)
	}
	return "", fmt.Errorf("CloudMail 验证码轮询超时 (%v)", timeout)
}

var _ Provider = (*CloudmailProvider)(nil)
