package email

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"regexp"
	"time"
)

// timeoutError 是各 provider 轮询验证码超时时返回的统一错误。
func timeoutError(provider string, timeout time.Duration) error {
	return fmt.Errorf("%s 验证码轮询超时 (%v)", provider, timeout)
}

// generateUsername 生成随机用户名。
func generateUsername(length int) string {
	b := make([]byte, (length+1)/2)
	rand.Read(b)
	return hex.EncodeToString(b)[:length]
}

var codeRegex = regexp.MustCompile(`\b(\d{6})\b`)

// extractVerificationCode 从邮件正文中提取 6 位验证码。
func extractVerificationCode(body string) string {
	if body == "" {
		return ""
	}
	matches := codeRegex.FindStringSubmatch(body)
	if len(matches) > 1 {
		return matches[1]
	}
	return ""
}
