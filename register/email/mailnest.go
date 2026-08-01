package email

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

/*
MailNest（迈巢）Outlook 临时邮箱（付费）。

配置 Options:
  - api_key:      MailNest API 密钥（必填）
  - project_code: 项目代码（可选，默认 x-ai001）
*/

const mailnestAPI = "https://mailnest.top"
const mailnestDefaultProject = "x-ai001"

type MailnestProvider struct {
	client      *http.Client
	apiKey      string
	projectCode string
}

func init() {
	Register("mailnest", func(cfg Config) (Provider, error) {
		apiKey := GetOption(cfg.Options, "api_key")
		if apiKey == "" {
			return nil, fmt.Errorf("MailNest 需要配置 api_key")
		}
		projectCode := GetOption(cfg.Options, "project_code")
		if projectCode == "" {
			projectCode = mailnestDefaultProject
		}
		return &MailnestProvider{
			client:      newHTTPClient(),
			apiKey:      apiKey,
			projectCode: projectCode,
		}, nil
	})
}

func (p *MailnestProvider) Name() string { return "mailnest" }

func (p *MailnestProvider) mnPost(path string, payload interface{}) ([]byte, error) {
	return do(p.client, request{
		Method: "POST",
		URL:    mailnestAPI + path,
		Headers: map[string]string{
			"Authorization": "Bearer " + p.apiKey,
			"Content-Type":  "application/json",
		},
		Payload: payload,
		Label:   "MailNest POST " + path,
	})
}

type mnResponse struct {
	Code    string          `json:"code"`
	Message string          `json:"message,omitempty"`
	Data    json.RawMessage `json:"data,omitempty"`
}

func (p *MailnestProvider) CreateEmail(ctx context.Context) (string, string, error) {
	payload := map[string]interface{}{
		"project_code": p.projectCode,
		"count":        1,
	}
	data, err := p.mnPost("/api/v1/email/temporary/buy", payload)
	if err != nil {
		return "", "", fmt.Errorf("MailNest 买号失败: %w", err)
	}
	var resp mnResponse
	if err := json.Unmarshal(data, &resp); err != nil {
		return "", "", fmt.Errorf("MailNest 响应解析失败: %w", err)
	}
	if resp.Code != "00000" {
		return "", "", fmt.Errorf("MailNest 买号失败: %s", string(data))
	}
	var emails []struct {
		Email string `json:"email"`
	}
	if err := json.Unmarshal(resp.Data, &emails); err != nil || len(emails) == 0 {
		return "", "", fmt.Errorf("MailNest 买号无邮箱返回: %s", string(data))
	}
	return emails[0].Email, emails[0].Email, nil
}

func (p *MailnestProvider) WaitForCode(ctx context.Context, email, token string, timeout time.Duration) (string, error) {
	seen := map[string]bool{}

	return pollForCode(ctx, "MailNest", timeout, pollInterval, func() (string, error) {
		data, err := p.mnPost("/api/v1/email/receive", map[string]string{"email": email})
		if err != nil {
			return "", err
		}
		var resp mnResponse
		if err := json.Unmarshal(data, &resp); err != nil {
			return "", err
		}
		if resp.Code != "00000" {
			return "", fmt.Errorf("MailNest 收信失败: %s", string(data))
		}
		var mails []map[string]interface{}
		json.Unmarshal(resp.Data, &mails)

		for _, mail := range mails {
			mailID := firstString(mail, "id", "message_id")
			preview := firstString(mail, "body_preview", "text", "body")
			subject, _ := mail["subject"].(string)
			fingerprint := mailID
			if fingerprint == "" {
				fingerprint = subject + "|" + truncate(preview, 80)
			}
			if fingerprint == "" || seen[fingerprint] {
				continue
			}
			seen[fingerprint] = true

			if code := extractVerificationCode(subject + "\n" + preview); code != "" {
				return code, nil
			}
		}
		return "", nil
	})
}

var _ Provider = (*MailnestProvider)(nil)
