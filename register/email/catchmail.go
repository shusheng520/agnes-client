package email

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

const catchmailBase = "https://api.catchmail.io/api/v1"

type CatchmailProvider struct {
	client *http.Client
}

func init() {
	Register("catchmail", func(cfg Config) (Provider, error) {
		return &CatchmailProvider{client: &http.Client{Timeout: 30 * time.Second}}, nil
	})
}

func (p *CatchmailProvider) Name() string { return "catchmail" }

func (p *CatchmailProvider) CreateEmail(ctx context.Context) (string, string, error) {
	email := fmt.Sprintf("%s@catchmail.io", generateUsername(8))
	return email, email, nil
}

type catchmailMsg struct {
	ID        string `json:"id"`
	To        string `json:"to"`
	From      string `json:"from"`
	Subject   string `json:"subject"`
	CreatedAt string `json:"created_at"`
}

type catchmailListResp struct {
	Messages []catchmailMsg `json:"messages"`
}

type catchmailDetailResp struct {
	ID   string `json:"id"`
	Body struct {
		Text string `json:"text"`
		HTML string `json:"html"`
	} `json:"body"`
}

func (p *CatchmailProvider) WaitForCode(ctx context.Context, email, token string, timeout time.Duration) (string, error) {
	deadline := time.Now().Add(timeout)
	addr := fmt.Sprintf("%s/mailbox?address=%s", catchmailBase, email)

	for time.Now().Before(deadline) {
		select {
		case <-ctx.Done():
			return "", ctx.Err()
		default:
		}

		resp, err := p.client.Get(addr)
		if err != nil {
			return "", fmt.Errorf("catchmail 请求失败: %w", err)
		}
		raw, _ := io.ReadAll(resp.Body)
		resp.Body.Close()

		if resp.StatusCode == 200 {
			var list catchmailListResp
			if json.Unmarshal(raw, &list) == nil && len(list.Messages) > 0 {
				msg := list.Messages[len(list.Messages)-1]
				msgURL := fmt.Sprintf("%s/message/%s?mailbox=%s", catchmailBase, msg.ID, email)
				resp2, err2 := p.client.Get(msgURL)
				if err2 == nil {
					raw2, _ := io.ReadAll(resp2.Body)
					resp2.Body.Close()
					var detail catchmailDetailResp
					if json.Unmarshal(raw2, &detail) == nil {
						body := detail.Body.Text
						if body == "" {
							body = detail.Body.HTML
						}
						if code := extractVerificationCode(body); code != "" {
							return code, nil
						}
					}
				}
			}
		}

		time.Sleep(2 * time.Second)
	}
	return "", fmt.Errorf("catchmail 验证码轮询超时 (%v)", timeout)
}

var _ Provider = (*CatchmailProvider)(nil)
