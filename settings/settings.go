package settings

import (
	"encoding/json"
	"fmt"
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
	path  string
	dir   string
	cache *Settings
}

func NewManager() *Manager {
	cfgDir := filepath.Join(os.Getenv("APPDATA"), "AgnesClient")
	return &Manager{
		path:  filepath.Join(cfgDir, "settings.json"),
		dir:   cfgDir,
		cache: Default(),
	}
}

// Load reads settings from disk. On failure the last known good settings are
// returned together with the error so callers can surface it instead of
// silently falling back to defaults (which would overwrite the file on Save).
func (m *Manager) Load() (*Settings, error) {
	data, err := os.ReadFile(m.path)
	if err != nil {
		if os.IsNotExist(err) {
			return m.cache, nil
		}
		return m.cache, fmt.Errorf("读取设置文件失败 (%s): %w", m.path, err)
	}
	var s Settings
	if err := json.Unmarshal(data, &s); err != nil {
		return m.cache, fmt.Errorf("解析设置文件失败 (%s): %w", m.path, err)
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
	return m.cache, nil
}

func (m *Manager) Save(s *Settings) error {
	m.cache = s
	data, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return fmt.Errorf("序列化设置失败: %w", err)
	}
	if err := os.MkdirAll(m.dir, 0755); err != nil {
		return fmt.Errorf("创建配置目录失败 (%s): %w", m.dir, err)
	}
	if err := os.WriteFile(m.path, data, 0644); err != nil {
		return fmt.Errorf("写入设置文件失败 (%s): %w", m.path, err)
	}
	return nil
}
