// Package email 提供多种临时邮箱服务商的统一接口。
package email

import (
	"context"
	"fmt"
	"time"
)

// Provider 是临时邮箱服务的统一接口。
type Provider interface {
	// Name 返回提供商名称（唯一标识）。
	Name() string
	// CreateEmail 创建临时邮箱，返回 (email@domain, token, error)。
	// token 用于后续轮询验证码。
	CreateEmail(ctx context.Context) (string, string, error)
	// WaitForCode 轮询邮箱，等待验证码邮件。
	// email 和 token 来自 CreateEmail。
	// timeout 为最大等待时间。
	WaitForCode(ctx context.Context, email, token string, timeout time.Duration) (string, error)
}

// Config 是创建 Provider 所需的配置。
// 不同 provider 需要的字段不同，见各 provider 的注释。
type Config struct {
	// ProviderName 是 provider 的唯一标识。
	ProviderName string
	// Options 是 provider 专有配置键值对。
	Options map[string]string
}

// Constructor 根据 Config 创建 Provider。
type Constructor func(cfg Config) (Provider, error)

var registry = map[string]Constructor{}

// Register 注册 provider 构造器。
func Register(name string, ctor Constructor) {
	if _, ok := registry[name]; ok {
		panic(fmt.Sprintf("email provider %q already registered", name))
	}
	registry[name] = ctor
}

// Get 返回已注册的 provider 列表（不含无法构造的）。
func Get(cfg Config) (Provider, error) {
	ctor, ok := registry[cfg.ProviderName]
	if !ok {
		return nil, fmt.Errorf("未知邮箱提供商: %q（可用: %v）", cfg.ProviderName, List())
	}
	return ctor(cfg)
}

// List 返回所有已注册的 provider 名称。
func List() []string {
	names := make([]string, 0, len(registry))
	for n := range registry {
		names = append(names, n)
	}
	return names
}

// GetOption 从 Options map 中取配置值，返回 Strip 后的结果。
func GetOption(opts map[string]string, key string) string {
	v, _ := opts[key]
	return v
}
