package email

import (
	"context"
	"regexp"
	"strings"
	"time"
	"unicode"
)

// pollInterval 是轮询验证码时两次请求的间隔。
const pollInterval = 3 * time.Second

// pollForCode 按固定间隔调用 step，直到拿到验证码、超时或 ctx 取消。
// step 返回空字符串表示本轮未取到验证码，返回的 error 只用于跳过本轮。
func pollForCode(ctx context.Context, provider string, timeout, interval time.Duration, step func() (string, error)) (string, error) {
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		select {
		case <-ctx.Done():
			return "", ctx.Err()
		default:
		}

		if code, err := step(); err == nil && code != "" {
			return code, nil
		}

		time.Sleep(interval)
	}
	return "", timeoutError(provider, timeout)
}

var htmlTagRe = regexp.MustCompile(`<[^>]+>`)

// stripHTML 去掉 HTML 标签并压缩空白。
func stripHTML(s string) string {
	s = htmlTagRe.ReplaceAllString(s, " ")
	var b strings.Builder
	prevSpace := false
	for _, r := range s {
		if unicode.IsSpace(r) {
			if !prevSpace {
				b.WriteRune(' ')
				prevSpace = true
			}
		} else {
			b.WriteRune(r)
			prevSpace = false
		}
	}
	return strings.TrimSpace(b.String())
}

// firstString 返回 m 中第一个非空字符串字段。
func firstString(m map[string]interface{}, keys ...string) string {
	for _, k := range keys {
		if v, ok := m[k].(string); ok && v != "" {
			return v
		}
	}
	return ""
}

// bodyTextFields 是各家 API 里常见的邮件正文字段名。
var bodyTextFields = []string{"text", "raw", "content", "textContent", "text_content", "body", "body_preview", "snippet", "intro"}

// messageBody 从一封邮件（松散 JSON 对象）中拼接可用于提取验证码的正文，
// 包含常见的纯文本字段与 HTML 字段（自动去标签）。
func messageBody(msg map[string]interface{}) string {
	var b strings.Builder
	for _, field := range bodyTextFields {
		if v, ok := msg[field].(string); ok && v != "" {
			b.WriteString("\n")
			b.WriteString(v)
		}
	}
	for _, field := range []string{"html", "htmlContent"} {
		if html := htmlText(msg[field]); html != "" {
			b.WriteString("\n")
			b.WriteString(html)
		}
	}
	return b.String()
}

// htmlText 把 HTML 字段（字符串或字符串数组）转为纯文本。
func htmlText(v interface{}) string {
	switch html := v.(type) {
	case string:
		return stripHTML(html)
	case []interface{}:
		var parts []string
		for _, item := range html {
			if s, ok := item.(string); ok && s != "" {
				parts = append(parts, stripHTML(s))
			}
		}
		return strings.Join(parts, "\n")
	case []string:
		var parts []string
		for _, s := range html {
			if s != "" {
				parts = append(parts, stripHTML(s))
			}
		}
		return strings.Join(parts, "\n")
	}
	return ""
}

// recipientMatches 判断邮件的 to 字段（[{address: ...}, ...]）是否包含 email。
// 当 to 字段缺失或为空时返回 true（无法判断则不过滤）。
func recipientMatches(to interface{}, email string) bool {
	list, ok := to.([]interface{})
	if !ok || len(list) == 0 {
		return true
	}
	for _, item := range list {
		m, ok := item.(map[string]interface{})
		if !ok {
			continue
		}
		if addr, ok := m["address"].(string); ok && strings.EqualFold(addr, email) {
			return true
		}
	}
	return false
}
