package email

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strings"
	"time"
	"unicode"
)

var htmlTagRe = regexp.MustCompile(`<[^>]+>`)

func stripHTML(s string) string {
	s = htmlTagRe.ReplaceAllString(s, " ")
	var b strings.Builder
	prevSpace := false
	for _, r := range s {
		if unicode.IsSpace(r) {
			if !prevSpace {
				b.WriteRune(' ')
				prevSpace = true
			}
		} else {
			b.WriteRune(r)
			prevSpace = false
		}
	}
	return strings.TrimSpace(b.String())
}

/*
DuckMail / Mail.tm 兼容临时邮箱。

配置 Options:
  - api_base: API 基础地址（默认 https://api.duckmail.sbs，可设为 https://api.mail.tm）
  - api_key:  可选，私有域需要
*/

const duckmailDefaultBase = "https://api.duckmail.sbs"

type DuckmailProvider struct {
	client  *http.Client
	baseURL string
	apiKey  string
}

func init() {
	Register("duckmail", func(cfg Config) (Provider, error) {
		base := GetOption(cfg.Options, "api_base")
		if base == "" {
			base = duckmailDefaultBase
		}
		return &DuckmailProvider{
			client:  &http.Client{Timeout: 30 * time.Second},
			baseURL: strings.TrimRight(base, "/"),
			apiKey:  GetOption(cfg.Options, "api_key"),
		}, nil
	})
}

func (p *DuckmailProvider) Name() string { return "duckmail" }

func (p *DuckmailProvider) useAPIKey() bool {
	if p.apiKey == "" {
		return false
	}
	base := strings.ToLower(p.baseURL)
	if strings.Contains(base, "mail.tm") && !strings.Contains(base, "duckmail") {
		return false
	}
	return true
}

func (p *DuckmailProvider) duckmailHeaders(contentType bool, bearerToken string) map[string]string {
	h := map[string]string{"Accept": "application/json"}
	if contentType {
		h["Content-Type"] = "application/json"
	}
	token := bearerToken
	if token == "" && p.useAPIKey() {
		token = p.apiKey
	}
	if token != "" {
		h["Authorization"] = "Bearer " + token
	}
	return h
}

type duckmailDomain struct {
	Domain     string `json:"domain"`
	IsPrivate  bool   `json:"isPrivate"`
	IsVerified bool   `json:"isVerified"`
	IsActive   bool   `json:"isActive"`
	OwnerID    string `json:"ownerId,omitempty"`
}

func (p *DuckmailProvider) getDomains() ([]duckmailDomain, error) {
	req, _ := http.NewRequest("GET", p.baseURL+"/domains", nil)
	for k, v := range p.duckmailHeaders(false, "") {
		req.Header.Set(k, v)
	}
	resp, err := p.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("DuckMail 获取域名失败: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("DuckMail 获取域名 HTTP %d", resp.StatusCode)
	}
	var raw json.RawMessage
	if err := json.NewDecoder(resp.Body).Decode(&raw); err != nil {
		return nil, fmt.Errorf("DuckMail 解析域名失败: %w", err)
	}
	// 兼容多种响应格式
	var list []duckmailDomain
	if err := json.Unmarshal(raw, &list); err == nil {
		return list, nil
	}
	var wrapper struct {
		Member []duckmailDomain `json:"hydra:member"`
	}
	if err := json.Unmarshal(raw, &wrapper); err == nil && len(wrapper.Member) > 0 {
		return wrapper.Member, nil
	}
	var dataWrapper struct {
		Data []duckmailDomain `json:"data"`
	}
	if err := json.Unmarshal(raw, &dataWrapper); err == nil && len(dataWrapper.Data) > 0 {
		return dataWrapper.Data, nil
	}
	return nil, fmt.Errorf("DuckMail 域名格式无法解析")
}

func pickDuckmailDomain(domains []duckmailDomain) string {
	for _, d := range domains {
		if d.OwnerID != "" && d.Domain != "" {
			return d.Domain
		}
	}
	for _, d := range domains {
		if d.Domain != "" && !d.IsPrivate && d.IsActive && d.IsVerified {
			return d.Domain
		}
	}
	if len(domains) > 0 && domains[0].Domain != "" {
		return domains[0].Domain
	}
	return ""
}

func (p *DuckmailProvider) CreateEmail(ctx context.Context) (string, string, error) {
	domains, err := p.getDomains()
	if err != nil {
		return "", "", err
	}
	domain := pickDuckmailDomain(domains)
	if domain == "" {
		return "", "", fmt.Errorf("DuckMail 无可用域名")
	}
	username := generateUsername(10)
	address := fmt.Sprintf("%s@%s", username, domain)
	password := generateUsername(16)

	payload := map[string]interface{}{"address": address, "password": password}
	body, _ := json.Marshal(payload)
	req, _ := http.NewRequest("POST", p.baseURL+"/accounts", strings.NewReader(string(body)))
	for k, v := range p.duckmailHeaders(true, "") {
		req.Header.Set(k, v)
	}
	resp, err := p.client.Do(req)
	if err != nil {
		return "", "", fmt.Errorf("DuckMail 创建邮箱失败: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		// 重试不带 expiresIn 的请求
		payload2 := map[string]string{"address": address, "password": password}
		body2, _ := json.Marshal(payload2)
		req2, _ := http.NewRequest("POST", p.baseURL+"/accounts", strings.NewReader(string(body2)))
		for k, v := range p.duckmailHeaders(true, "") {
			req2.Header.Set(k, v)
		}
		resp.Body.Close()
		resp, err = p.client.Do(req2)
		if err != nil {
			return "", "", fmt.Errorf("DuckMail 创建邮箱重试失败: %w", err)
		}
		defer resp.Body.Close()
		if resp.StatusCode != 201 && resp.StatusCode != 200 {
			raw, _ := io.ReadAll(resp.Body)
			return "", "", fmt.Errorf("DuckMail 创建邮箱 HTTP %d: %s", resp.StatusCode, string(raw))
		}
	}

	// 获取 token
	tokenPayload := map[string]string{"address": address, "password": password}
	tokenBody, _ := json.Marshal(tokenPayload)
	tokenReq, _ := http.NewRequest("POST", p.baseURL+"/token", strings.NewReader(string(tokenBody)))
	tokenReq.Header.Set("Content-Type", "application/json")
	tokenReq.Header.Set("Accept", "application/json")
	tokenResp, err := p.client.Do(tokenReq)
	if err != nil {
		return "", "", fmt.Errorf("DuckMail 获取 token 失败: %w", err)
	}
	defer tokenResp.Body.Close()
	if tokenResp.StatusCode != 200 {
		return "", "", fmt.Errorf("DuckMail 获取 token HTTP %d", tokenResp.StatusCode)
	}
	var tokenData struct {
		Token string `json:"token"`
	}
	if json.NewDecoder(tokenResp.Body).Decode(&tokenData); tokenData.Token == "" {
		return "", "", fmt.Errorf("DuckMail token 为空")
	}
	return address, tokenData.Token, nil
}

type duckmailMessage struct {
	ID      string `json:"id"`
	To      []struct {
		Address string `json:"address"`
	} `json:"to"`
	Subject string `json:"subject"`
}

type duckmailMessageDetail struct {
	ID      string `json:"id"`
	Subject string `json:"subject"`
	Text    string `json:"text"`
	HTML    []string `json:"html"`
}

func (p *DuckmailProvider) getMessages(token string) ([]duckmailMessage, error) {
	req, _ := http.NewRequest("GET", p.baseURL+"/messages", nil)
	for k, v := range p.duckmailHeaders(false, token) {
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
	var raw json.RawMessage
	json.NewDecoder(resp.Body).Decode(&raw)
	var list []duckmailMessage
	if json.Unmarshal(raw, &list) == nil {
		return list, nil
	}
	var wrapper struct {
		Member []duckmailMessage `json:"hydra:member"`
	}
	if json.Unmarshal(raw, &wrapper) == nil {
		return wrapper.Member, nil
	}
	var dataWrapper struct {
		Data []duckmailMessage `json:"data"`
	}
	if json.Unmarshal(raw, &dataWrapper) == nil {
		return dataWrapper.Data, nil
	}
	return nil, nil
}

func (p *DuckmailProvider) getMessageDetail(token, msgID string) (*duckmailMessageDetail, error) {
	req, _ := http.NewRequest("GET", p.baseURL+"/messages/"+msgID, nil)
	for k, v := range p.duckmailHeaders(false, token) {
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
	var detail duckmailMessageDetail
	if err := json.NewDecoder(resp.Body).Decode(&detail); err != nil {
		return nil, err
	}
	return &detail, nil
}

func (p *DuckmailProvider) WaitForCode(ctx context.Context, email, token string, timeout time.Duration) (string, error) {
	deadline := time.Now().Add(timeout)
	seen := map[string]bool{}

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
			if msg.ID == "" || seen[msg.ID] {
				continue
			}
			if len(msg.To) > 0 {
				matched := false
				for _, t := range msg.To {
					if strings.EqualFold(t.Address, email) {
						matched = true
						break
					}
				}
				if !matched {
					seen[msg.ID] = true
					continue
				}
			}
			detail, err := p.getMessageDetail(token, msg.ID)
			if err != nil {
				continue
			}
			seen[msg.ID] = true

			body := detail.Text
			for _, h := range detail.HTML {
				body += "\n" + stripHTML(h)
			}
			if code := extractVerificationCode(body); code != "" {
				return code, nil
			}
		}
		time.Sleep(3 * time.Second)
	}
	return "", fmt.Errorf("DuckMail 验证码轮询超时 (%v)", timeout)
}

var _ Provider = (*DuckmailProvider)(nil)
