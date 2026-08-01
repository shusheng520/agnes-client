package email

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"time"

	"agnes-client/internal/jsonx"
)

/*
CloudMail（maillab/cloud-mail）临时邮箱。

配置 Options:
  - url:           CloudMail 服务地址（必填）
  - admin_email:   管理员邮箱（必填）
  - admin_password: 管理员密码（必填）
  - domains:       可用域名列表，逗号分隔（必填）
*/

type CloudmailProvider struct {
	client        *http.Client
	url           string
	adminEmail    string
	adminPassword string
	domains       []string
	domainIndex   int

	mu          sync.Mutex
	publicToken string
	tokenConfig string // cache key
	accountIDs  map[string]string
}

func init() {
	Register("cloudmail", func(cfg Config) (Provider, error) {
		url := GetOption(cfg.Options, "url")
		adminEmail := GetOption(cfg.Options, "admin_email")
		adminPassword := GetOption(cfg.Options, "admin_password")
		domainsStr := GetOption(cfg.Options, "domains")
		if url == "" || adminEmail == "" || adminPassword == "" || domainsStr == "" {
			return nil, fmt.Errorf("CloudMail 需要配置 url、admin_email、admin_password、domains")
		}
		domains := strings.FieldsFunc(domainsStr, func(r rune) bool { return r == ',' || r == '，' || r == ' ' })
		return &CloudmailProvider{
			client:        newHTTPClient(),
			url:           strings.TrimRight(url, "/"),
			adminEmail:    adminEmail,
			adminPassword: adminPassword,
			domains:       domains,
			accountIDs:    make(map[string]string),
		}, nil
	})
}

func (p *CloudmailProvider) Name() string { return "cloudmail" }

// cmTokenAt 向登录类接口（/api/login、/api/public/genToken）提交管理员凭据并取回 token。
func (p *CloudmailProvider) cmTokenAt(path, label string) (string, error) {
	data, err := do(p.client, request{
		Method:  "POST",
		URL:     p.url + path,
		Headers: map[string]string{"Content-Type": "application/json"},
		Payload: map[string]string{"email": p.adminEmail, "password": p.adminPassword},
		Label:   label,
	})
	if err != nil {
		return "", fmt.Errorf("%s: %w", label, err)
	}
	var result cmResponse
	if json.Unmarshal(data, &result); result.Code != 200 || result.Data == nil {
		return "", fmt.Errorf("%s: %s", label, string(data))
	}
	token, _ := result.Data["token"].(string)
	if token == "" {
		return "", fmt.Errorf("%s: 响应缺少 token", label)
	}
	return token, nil
}

// cmResponse 是 CloudMail 的通用包装响应。
type cmResponse struct {
	Code int                    `json:"code"`
	Data map[string]interface{} `json:"data"`
}

func (p *CloudmailProvider) cmLogin() (string, error) {
	return p.cmTokenAt("/api/login", "CloudMail 登录失败")
}

func (p *CloudmailProvider) genPublicToken() (string, error) {
	return p.cmTokenAt("/api/public/genToken", "CloudMail 获取公开 token 失败")
}

// tokenCacheKey 标识缓存的公开 token 对应的配置。
func (p *CloudmailProvider) tokenCacheKey() string {
	return p.url + "|" + p.adminEmail + "|" + p.adminPassword
}

func (p *CloudmailProvider) getSharedToken() string {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.publicToken != "" && p.tokenConfig == p.tokenCacheKey() {
		return p.publicToken
	}
	return p.regenerateTokenLocked()
}

func (p *CloudmailProvider) refreshSharedToken() string {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.regenerateTokenLocked()
}

// regenerateTokenLocked 重新申请公开 token 并写入缓存（调用方需持有 mu）。
func (p *CloudmailProvider) regenerateTokenLocked() string {
	token, err := p.genPublicToken()
	if err != nil {
		return ""
	}
	p.publicToken = token
	p.tokenConfig = p.tokenCacheKey()
	return token
}

func (p *CloudmailProvider) addAddress(address string) (string, error) {
	jwt, err := p.cmLogin()
	if err != nil {
		return "", err
	}
	data, err := do(p.client, request{
		Method: "POST",
		URL:    p.url + "/api/account/add",
		Headers: map[string]string{
			"Content-Type":  "application/json",
			"Authorization": jwt,
		},
		Payload: map[string]string{"email": address, "token": ""},
		Label:   "CloudMail 添加邮箱失败",
	})
	if err != nil {
		return "", fmt.Errorf("CloudMail 添加邮箱失败: %w", err)
	}
	var result cmResponse
	if json.Unmarshal(data, &result); result.Code != 200 {
		return "", fmt.Errorf("CloudMail 添加邮箱失败: %s", string(data))
	}
	if result.Data == nil {
		return "", nil
	}
	return firstString(result.Data, "accountId", "id"), nil
}

func (p *CloudmailProvider) publicEmailList(publicToken, toEmail string) ([]map[string]interface{}, error) {
	payload := map[string]interface{}{"size": 20}
	if toEmail != "" {
		payload["toEmail"] = toEmail
	}
	data, err := do(p.client, request{
		Method: "POST",
		URL:    p.url + "/api/public/emailList",
		Headers: map[string]string{
			"Content-Type":  "application/json",
			"Authorization": publicToken,
		},
		Payload: payload,
		Label:   "CloudMail 查询邮件失败",
	})
	if err != nil {
		return nil, err
	}
	var status struct {
		Code int `json:"code"`
	}
	if json.Unmarshal(data, &status); status.Code != 200 {
		return nil, fmt.Errorf("CloudMail 查询邮件失败: %s", string(data))
	}
	// data 可能是数组，也可能是 {list: [...]} 对象
	list, _ := jsonx.UnmarshalList[map[string]interface{}](data)
	return list, nil
}

func (p *CloudmailProvider) CreateEmail(ctx context.Context) (string, string, error) {
	if len(p.domains) == 0 {
		return "", "", fmt.Errorf("CloudMail 未配置 domains")
	}
	p.mu.Lock()
	domain := p.domains[p.domainIndex%len(p.domains)]
	p.domainIndex++
	p.mu.Unlock()

	username := generateUsername(10)
	address := fmt.Sprintf("%s@%s", username, domain)
	accountID, err := p.addAddress(address)
	if err != nil {
		return "", "", err
	}
	if accountID != "" {
		p.mu.Lock()
		p.accountIDs[address] = accountID
		p.mu.Unlock()
	}
	// cloudmail 用 email 地址作为 token（通过公开 token 查询）
	return address, address, nil
}

func (p *CloudmailProvider) WaitForCode(ctx context.Context, email, token string, timeout time.Duration) (string, error) {
	attempts := map[string]int{}
	publicToken := p.getSharedToken()

	return pollForCode(ctx, "CloudMail", timeout, pollInterval, func() (string, error) {
		if publicToken == "" {
			if publicToken = p.getSharedToken(); publicToken == "" {
				return "", fmt.Errorf("CloudMail 公开 token 获取失败")
			}
		}

		messages, err := p.publicEmailList(publicToken, email)
		if err != nil {
			if isAuthError(err) {
				publicToken = p.refreshSharedToken()
			}
			return "", err
		}

		for _, msg := range messages {
			msgID := firstString(msg, "emailId", "id")
			if msgID == "" || attempts[msgID] >= 5 {
				continue
			}
			attempts[msgID]++

			if code := extractVerificationCode(messageBody(msg)); code != "" {
				return code, nil
			}
		}
		return "", nil
	})
}

// isAuthError 判断错误是否为 token 失效导致。
func isAuthError(err error) bool {
	msg := strings.ToLower(err.Error())
	return strings.Contains(msg, "token") || strings.Contains(msg, "401") || strings.Contains(msg, "unauthorized")
}

var _ Provider = (*CloudmailProvider)(nil)
