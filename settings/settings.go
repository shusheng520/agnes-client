package settings

import (
	"encoding/json"
	"os"
	"path/filepath"
)

type StoredSession struct {
	AccessToken      string `json:"accessToken"`
	UserID           string `json:"userId"`
	Username         string `json:"username"`
	Email            string `json:"email"`
	AuthProvider     string `json:"authProvider"`
	BffPublicBaseURL string `json:"bffPublicBaseUrl"`
}

type Settings struct {
	CustomAgnesPath    string          `json:"customAgnesPath"`
	ProxyEnabled       bool            `json:"proxyEnabled"`
	ProxyPort          int             `json:"proxyPort"`
	Theme              string          `json:"theme"`
	Language           string          `json:"language"`
	Sessions           []StoredSession `json:"sessions,omitempty"`
	ActiveUserID       string          `json:"activeUserId,omitempty"`
	AutoSwitchEnabled  bool            `json:"autoSwitchEnabled"`
	AutoSwitchThreshold float64        `json:"autoSwitchThreshold"`
	// EmailProvider 邮箱服务商配置
	EmailProvider       string            `json:"emailProvider"`
	EmailProviderConfig map[string]string `json:"emailProviderConfig,omitempty"`
}

func Default() *Settings {
	return &Settings{
		ProxyPort:          58968,
		Theme:              "light",
		Language:           "zh",
		AutoSwitchEnabled:  false,
		AutoSwitchThreshold: 0,
	}
}

type Manager struct {
	path string
	cache *Settings
}

func NewManager() *Manager {
	cfgDir := filepath.Join(os.Getenv("APPDATA"), "AgnesClient")
	os.MkdirAll(cfgDir, 0700)
	return &Manager{
		path:  filepath.Join(cfgDir, "settings.json"),
		cache: Default(),
	}
}

func (m *Manager) Load() *Settings {
	data, err := os.ReadFile(m.path)
	if err != nil {
		return m.cache
	}
	var s Settings
	if err := json.Unmarshal(data, &s); err != nil {
		return m.cache
	}
	if s.Theme == "" {
		s.Theme = "light"
	}
	if s.Language == "" {
		s.Language = "zh"
	}
	if s.ProxyPort == 0 {
		s.ProxyPort = 58968
	}
	m.cache = &s
	return m.cache
}

func (m *Manager) Save(s *Settings) error {
	m.cache = s
	data, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}
	// 文件内含账号 access token，仅当前用户可读写
	return os.WriteFile(m.path, data, 0600)
}
