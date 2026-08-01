package email

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

// defaultTimeout 是所有 provider HTTP 客户端的默认超时。
const defaultTimeout = 30 * time.Second

// newHTTPClient 创建 provider 使用的 HTTP 客户端。
func newHTTPClient() *http.Client {
	return &http.Client{Timeout: defaultTimeout}
}

// request 描述一次 provider HTTP 请求。
// Payload 非 nil 时以 JSON 编码为请求体。
type request struct {
	Method  string
	URL     string
	Headers map[string]string
	Query   map[string]string
	Payload interface{}
	// Label 用于错误信息，例如 "YYDS GET /domains"。
	Label string
	// AllowStatus 返回 true 表示该状态码为成功；nil 表示接受所有状态码。
	AllowStatus func(code int) bool
}

// statusOK 只接受 200。
func statusOK(code int) bool { return code == 200 }

// statusBelow400 接受所有 4xx 以下的状态码。
func statusBelow400(code int) bool { return code < 400 }

// do 发送请求并返回响应体。
func do(client *http.Client, r request) ([]byte, error) {
	var body io.Reader
	if r.Payload != nil {
		encoded, err := json.Marshal(r.Payload)
		if err != nil {
			return nil, err
		}
		body = bytes.NewReader(encoded)
	}

	req, err := http.NewRequest(r.Method, r.URL, body)
	if err != nil {
		return nil, err
	}
	for k, v := range r.Headers {
		req.Header.Set(k, v)
	}
	if len(r.Query) > 0 {
		q := req.URL.Query()
		for k, v := range r.Query {
			q.Set(k, v)
		}
		req.URL.RawQuery = q.Encode()
	}

	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	if r.AllowStatus != nil && !r.AllowStatus(resp.StatusCode) {
		label := r.Label
		if label == "" {
			label = r.Method + " " + r.URL
		}
		if len(raw) > 0 {
			return nil, fmt.Errorf("%s HTTP %d: %s", label, resp.StatusCode, truncate(string(raw), 300))
		}
		return nil, fmt.Errorf("%s HTTP %d", label, resp.StatusCode)
	}
	return raw, nil
}

// truncate 截断字符串，避免错误信息过长。
func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n]
}
