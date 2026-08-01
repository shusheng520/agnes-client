package diagnostics

import (
	"fmt"
	"time"

	"agnes-client/api"
)

type ProbeResult struct {
	Model    string `json:"model"`
	Status   string `json:"status"` // success, fail, skip
	Latency  string `json:"latency"`
	Response string `json:"response"`
	Error    string `json:"error"`
}

type Prober struct{}

func NewProber() *Prober {
	return &Prober{}
}

// ProbeAll is not usable without an API client: use ProbeWithClient instead.
func (p *Prober) ProbeAll() ([]ProbeResult, error) {
	return nil, fmt.Errorf("ProbeAll 需要 API 客户端，请使用 ProbeWithClient")
}

// fmtLatency formats a probe round-trip duration in a human-friendly, sub-second
// aware way (e.g. "342ms", "1.24s") instead of the hour/day formatter.
func fmtLatency(d time.Duration) string {
	ms := d.Milliseconds()
	if ms < 1000 {
		return fmt.Sprintf("%dms", ms)
	}
	return fmt.Sprintf("%.2fs", d.Seconds())
}

func (p *Prober) ProbeWithClient(client *api.Client) ([]ProbeResult, error) {
	models, err := client.ListModels()
	if err != nil {
		return nil, err
	}
	var results []ProbeResult
	for _, m := range models {
		if m.IsMemberOnly {
			results = append(results, ProbeResult{
				Model:  m.ID,
				Status: "skip",
				Error:  "需会员订阅",
			})
			continue
		}
		start := time.Now()
		resp, err := client.Chat(api.ChatRequest{
			Model:     m.ID,
			Messages:  []api.ChatMessage{{Role: "user", Content: "Hi"}},
			MaxTokens: 5,
		})
		elapsed := time.Since(start)
		if err != nil {
			results = append(results, ProbeResult{
				Model:  m.ID,
				Status: "fail",
				Error:  err.Error(),
			})
			continue
		}
		content := ""
		if len(resp.Choices) > 0 {
			content = resp.Choices[0].Message.Content
		}
		results = append(results, ProbeResult{
			Model:    m.ID,
			Status:   "success",
			Latency:  fmtLatency(elapsed),
			Response: content,
		})
	}
	return results, nil
}
