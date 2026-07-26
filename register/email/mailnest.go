package email

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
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
			client:      &http.Client{Timeout: 30 * time.Second},
			apiKey:      apiKey,
			projectCode: projectCode,
		}, nil
	})
}

func (p *MailnestProvider) Name() string { return "mailnest" }

func (p *MailnestProvider) mnPost(path string, payload interface{}) ([]byte, error) {
	body, _ := json.Marshal(payload)
	req, _ := http.NewRequest("POST", mailnestAPI+path, bytes.NewReader(body))
	req.Header.Set("Authorization", "Bearer "+p.apiKey)
	req.Header.Set("Content-Type", "application/json")
	resp, err := p.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	return io.ReadAll(resp.Body)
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
	deadline := time.Now().Add(timeout)
	seen := map[string]bool{}

	for time.Now().Before(deadline) {
		select {
		case <-ctx.Done():
			return "", ctx.Err()
		default:
		}

		payload := map[string]string{"email": email}
		data, err := p.mnPost("/api/v1/email/receive", payload)
		if err != nil {
			time.Sleep(3 * time.Second)
			continue
		}
		var resp mnResponse
		if err := json.Unmarshal(data, &resp); err != nil || resp.Code != "00000" {
			time.Sleep(3 * time.Second)
			continue
		}
		var mails []map[string]interface{}
		json.Unmarshal(resp.Data, &mails)

		for _, mail := range mails {
			mailID, _ := mail["id"].(string)
			if mailID == "" {
				mailID, _ = mail["message_id"].(string)
			}
			preview, _ := mail["body_preview"].(string)
			if preview == "" {
				preview, _ = mail["text"].(string)
			}
			if preview == "" {
				preview, _ = mail["body"].(string)
			}
			subject, _ := mail["subject"].(string)
			fingerprint := mailID
			if fingerprint == "" {
				fingerprint = subject + "|" + preview
				if len(preview) > 80 {
					fingerprint = subject + "|" + preview[:80]
				}
			}
			if fingerprint == "" || seen[fingerprint] {
				continue
			}
			seen[fingerprint] = true

			bodyText := subject + "\n" + preview
			if code := extractVerificationCode(bodyText); code != "" {
				return code, nil
			}
		}

		time.Sleep(3 * time.Second)
	}
	return "", fmt.Errorf("MailNest 验证码轮询超时 (%v)", timeout)
}

var _ Provider = (*MailnestProvider)(nil)
