package main

import (
	"context"

	"agnes-client/api"
	"agnes-client/extractor"
)

type App struct {
	ctx     context.Context
	client  *api.Client
	session *extractor.Session
}

func NewApp() *App {
	return &App{}
}

func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
}

type SessionInfo struct {
	UserID      string `json:"userId"`
	Username    string `json:"username"`
	Email       string `json:"email"`
	TokenExpiry int64  `json:"tokenExpiry"`
	ApiBaseURL  string `json:"apiBaseUrl"`
}

type ModelInfo struct {
	ID          string `json:"id"`
	Description string `json:"description"`
}

func (a *App) RefreshSession() (*SessionInfo, error) {
	ext := extractor.New()
	session, err := ext.Extract()
	if err != nil {
		return nil, err
	}

	a.session = session
	a.client = api.New(session.BffPublicBaseURL, session.AccessToken)

	return &SessionInfo{
		UserID:     session.UserInfo.ID,
		Username:   session.UserInfo.Username,
		Email:      session.UserInfo.Email,
		ApiBaseURL: session.BffPublicBaseURL,
	}, nil
}

func (a *App) ListModels() ([]ModelInfo, error) {
	if a.client == nil {
		if _, err := a.RefreshSession(); err != nil {
			return nil, err
		}
	}
	models, err := a.client.ListModels()
	if err != nil {
		return nil, err
	}
	result := make([]ModelInfo, len(models))
	for i, m := range models {
		result[i] = ModelInfo{ID: m.ID, Description: m.Description}
	}
	return result, nil
}

func (a *App) Chat(model string, message string) (string, error) {
	if a.client == nil {
		if _, err := a.RefreshSession(); err != nil {
			return "", err
		}
	}
	resp, err := a.client.Chat(api.ChatRequest{
		Model:    model,
		Messages: []api.ChatMessage{{Role: "user", Content: message}},
		MaxTokens: 4096,
	})
	if err != nil {
		return "", err
	}
	if len(resp.Choices) > 0 {
		return resp.Choices[0].Message.Content, nil
	}
	return "", nil
}

func (a *App) ChatStream(model string, message string, onChunk func(string)) (string, error) {
	if a.client == nil {
		if _, err := a.RefreshSession(); err != nil {
			return "", err
		}
	}
	return a.client.ChatStream(api.ChatRequest{
		Model:    model,
		Messages: []api.ChatMessage{{Role: "user", Content: message}},
		MaxTokens: 4096,
	}, onChunk)
}
