package diagnostics

import (
	"time"

	"agnes-client/api"
	"agnes-client/extractor"
)

type ProbeResult struct {
	Model    string `json:"model"`
	Status   string `json:"status"` // success, fail, skip
	Latency  string `json:"latency"`
	Response string `json:"response"`
	Error    string `json:"error"`
}

type Prober struct {
	ext *extractor.AgnesExtractor
}

func NewProber() *Prober {
	return &Prober{ext: extractor.New()}
}

func (p *Prober) ProbeAll() ([]ProbeResult, error) {
	session, err := p.ext.Extract()
	if err != nil {
		return nil, err
	}
	client := api.New(session.BffPublicBaseURL, session.AccessToken)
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
			Latency:  fmtDuration(elapsed),
			Response: content,
		})
	}
	return results, nil
}
