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
			client:  newHTTPClient(),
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
	raw, err := do(p.client, request{
		Method:      "GET",
		URL:         p.baseURL + "/domains",
		Headers:     p.duckmailHeaders(false, ""),
		Label:       "DuckMail 获取域名",
		AllowStatus: statusOK,
	})
	if err != nil {
		return nil, err
	}
	domains, ok := jsonx.UnmarshalList[duckmailDomain](raw)
	if !ok {
		return nil, fmt.Errorf("DuckMail 域名格式无法解析")
	}
	return domains, nil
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

	credentials := map[string]string{"address": address, "password": password}
	create := request{
		Method:      "POST",
		URL:         p.baseURL + "/accounts",
		Headers:     p.duckmailHeaders(true, ""),
		Payload:     credentials,
		Label:       "DuckMail 创建邮箱",
		AllowStatus: statusBelow400,
	}
	if _, err := do(p.client, create); err != nil {
		// 重试一次，部分实例首次创建会瞬时失败
		create.AllowStatus = func(code int) bool { return code == 200 || code == 201 }
		if _, retryErr := do(p.client, create); retryErr != nil {
			return "", "", fmt.Errorf("DuckMail 创建邮箱重试失败: %w", retryErr)
		}
	}

	// 获取 token
	tokenRaw, err := do(p.client, request{
		Method: "POST",
		URL:    p.baseURL + "/token",
		Headers: map[string]string{
			"Content-Type": "application/json",
			"Accept":       "application/json",
		},
		Payload:     credentials,
		Label:       "DuckMail 获取 token",
		AllowStatus: statusOK,
	})
	if err != nil {
		return "", "", err
	}
	var tokenData struct {
		Token string `json:"token"`
	}
	if json.Unmarshal(tokenRaw, &tokenData); tokenData.Token == "" {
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

// addressedTo 判断邮件收件人是否包含 email（收件人缺失时视为匹配）。
func (m duckmailMessage) addressedTo(email string) bool {
	if len(m.To) == 0 {
		return true
	}
	for _, t := range m.To {
		if strings.EqualFold(t.Address, email) {
			return true
		}
	}
	return false
}

type duckmailMessageDetail struct {
	ID      string `json:"id"`
	Subject string `json:"subject"`
	Text    string `json:"text"`
	HTML    []string `json:"html"`
}

func (p *DuckmailProvider) getMessages(token string) ([]duckmailMessage, error) {
	raw, err := do(p.client, request{
		Method:      "GET",
		URL:         p.baseURL + "/messages",
		Headers:     p.duckmailHeaders(false, token),
		Label:       "DuckMail 获取邮件列表",
		AllowStatus: statusOK,
	})
	if err != nil {
		return nil, err
	}
	list, _ := jsonx.UnmarshalList[duckmailMessage](raw)
	return list, nil
}

func (p *DuckmailProvider) getMessageDetail(token, msgID string) (*duckmailMessageDetail, error) {
	raw, err := do(p.client, request{
		Method:      "GET",
		URL:         p.baseURL + "/messages/" + msgID,
		Headers:     p.duckmailHeaders(false, token),
		Label:       "DuckMail 获取邮件详情",
		AllowStatus: statusOK,
	})
	if err != nil {
		return nil, err
	}
	var detail duckmailMessageDetail
	if err := json.Unmarshal(raw, &detail); err != nil {
		return nil, err
	}
	return &detail, nil
}

func (p *DuckmailProvider) WaitForCode(ctx context.Context, email, token string, timeout time.Duration) (string, error) {
	seen := map[string]bool{}

	return pollForCode(ctx, "DuckMail", timeout, pollInterval, func() (string, error) {
		messages, err := p.getMessages(token)
		if err != nil {
			return "", err
		}

		for _, msg := range messages {
			if msg.ID == "" || seen[msg.ID] {
				continue
			}
			if !msg.addressedTo(email) {
				seen[msg.ID] = true
				continue
			}
			detail, err := p.getMessageDetail(token, msg.ID)
			if err != nil {
				continue
			}
			seen[msg.ID] = true

			body := detail.Text + "\n" + htmlText(detail.HTML)
			if code := extractVerificationCode(body); code != "" {
				return code, nil
			}
		}
		return "", nil
	})
}

var _ Provider = (*DuckmailProvider)(nil)
