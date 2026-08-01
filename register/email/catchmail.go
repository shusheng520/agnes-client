package email

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

const catchmailBase = "https://api.catchmail.io/api/v1"

type CatchmailProvider struct {
	client *http.Client
}

func init() {
	Register("catchmail", func(cfg Config) (Provider, error) {
		return &CatchmailProvider{client: newHTTPClient()}, nil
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
	listURL := fmt.Sprintf("%s/mailbox?address=%s", catchmailBase, email)

	return pollForCode(ctx, "catchmail", timeout, 2*time.Second, func() (string, error) {
		raw, err := do(p.client, request{
			Method:      "GET",
			URL:         listURL,
			Label:       "catchmail GET /mailbox",
			AllowStatus: statusOK,
		})
		if err != nil {
			return "", err
		}

		var list catchmailListResp
		if err := json.Unmarshal(raw, &list); err != nil || len(list.Messages) == 0 {
			return "", err
		}

		msg := list.Messages[len(list.Messages)-1]
		detailRaw, err := do(p.client, request{
			Method:      "GET",
			URL:         fmt.Sprintf("%s/message/%s?mailbox=%s", catchmailBase, msg.ID, email),
			Label:       "catchmail GET /message",
			AllowStatus: statusOK,
		})
		if err != nil {
			return "", err
		}

		var detail catchmailDetailResp
		if err := json.Unmarshal(detailRaw, &detail); err != nil {
			return "", err
		}
		body := detail.Body.Text
		if body == "" {
			body = detail.Body.HTML
		}
		return extractVerificationCode(body), nil
	})
}

var _ Provider = (*CatchmailProvider)(nil)
