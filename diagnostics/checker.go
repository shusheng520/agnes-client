package diagnostics

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"

	"agnes-client/extractor"
)

type CheckResult struct {
	Name    string `json:"name"`
	Status  string `json:"status"`
	Message string `json:"message"`
}

type Checker struct {
	extractor *extractor.AgnesExtractor
}

func NewChecker() *Checker {
	return &Checker{extractor: extractor.New()}
}

func (c *Checker) RunAll(customPath string) []CheckResult {
	return []CheckResult{
		c.checkAgnesDir(customPath),
		c.checkLocalState(customPath),
		c.checkSessionFile(customPath),
		c.checkDPAPI(customPath),
		c.checkDecrypt(customPath),
		c.checkToken(customPath),
	}
}

func (c *Checker) resolvePath(customPath string) string {
	if customPath != "" {
		return customPath
	}
	return os.Getenv("APPDATA") + "\\AgnesCode"
}

func (c *Checker) checkAgnesDir(customPath string) CheckResult {
	p := c.resolvePath(customPath)
	info, err := os.Stat(p)
	if err != nil {
		return CheckResult{"AgnesCode 目录", "fail", "目录不存在: " + p}
	}
	if !info.IsDir() {
		return CheckResult{"AgnesCode 目录", "fail", "路径不是目录"}
	}
	return CheckResult{"AgnesCode 目录", "pass", "已找到: " + p}
}

func (c *Checker) checkLocalState(customPath string) CheckResult {
	p := filepath.Join(c.resolvePath(customPath), "Local State")
	data, err := os.ReadFile(p)
	if err != nil {
		return CheckResult{"Local State", "fail", "无法读取: " + err.Error()}
	}
	var state struct {
		OsCrypt *struct {
			EncryptedKey string `json:"encrypted_key"`
		} `json:"os_crypt"`
	}
	if err := json.Unmarshal(data, &state); err != nil {
		return CheckResult{"Local State", "fail", "JSON 解析失败: " + err.Error()}
	}
	if state.OsCrypt == nil || state.OsCrypt.EncryptedKey == "" {
		return CheckResult{"Local State", "fail", "未找到 os_crypt.encrypted_key"}
	}
	decoded, err := base64.StdEncoding.DecodeString(state.OsCrypt.EncryptedKey)
	if err != nil {
		return CheckResult{"Local State", "fail", "Base64 解码失败"}
	}
	if !strings.HasPrefix(string(decoded), "DPAPI") {
		return CheckResult{"Local State", "warn", "非标准 DPAPI 格式"}
	}
	return CheckResult{"Local State", "pass", "加密密钥格式正确 (" + fmtSize(len(decoded)) + ")"}
}

func (c *Checker) checkSessionFile(customPath string) CheckResult {
	p := filepath.Join(c.resolvePath(customPath), "code-auth-session.v1")
	data, err := os.ReadFile(p)
	if err != nil {
		return CheckResult{"会话文件", "fail", "无法读取: " + err.Error()}
	}
	if len(data) < 15 {
		return CheckResult{"会话文件", "fail", "文件过短 (" + fmtSize(len(data)) + ")"}
	}
	prefix := string(data[:3])
	if prefix != "v10" && prefix != "v11" {
		return CheckResult{"会话文件", "fail", "未知加密格式: " + prefix}
	}
	return CheckResult{"会话文件", "pass", fmt.Sprintf("已找到 (格式 %s, %s)", prefix, fmtSize(len(data)))}
}

func (c *Checker) checkDPAPI(customPath string) CheckResult {
	p := filepath.Join(c.resolvePath(customPath), "Local State")
	data, err := os.ReadFile(p)
	if err != nil {
		return CheckResult{"DPAPI 解密", "fail", "无法读取 Local State"}
	}
	var state struct {
		OsCrypt *struct {
			EncryptedKey string `json:"encrypted_key"`
		} `json:"os_crypt"`
	}
	json.Unmarshal(data, &state)
	decoded, _ := base64.StdEncoding.DecodeString(state.OsCrypt.EncryptedKey)
	blob := decoded[5:]

	var in = struct {
		cbData uint32
		pbData *byte
	}{uint32(len(blob)), &blob[0]}
	var out struct {
		cbData uint32
		pbData *byte
	}

	crypt32 := windows.NewLazySystemDLL("crypt32")
	proc := crypt32.NewProc("CryptUnprotectData")
	ret, _, _ := proc.Call(
		uintptr(unsafe.Pointer(&in)),
		0, 0, 0, 0, 0,
		uintptr(unsafe.Pointer(&out)),
	)
	if ret == 0 {
		return CheckResult{"DPAPI 解密", "fail", "CryptUnprotectData 失败"}
	}
	key := make([]byte, out.cbData)
	copy(key, unsafe.Slice(out.pbData, out.cbData))
	windows.LocalFree(windows.Handle(unsafe.Pointer(out.pbData)))
	return CheckResult{"DPAPI 解密", "pass", fmt.Sprintf("密钥解密成功 (%d 字节)", len(key))}
}

func (c *Checker) checkDecrypt(customPath string) CheckResult {
	session, err := c.extractor.Extract()
	if err != nil {
		return CheckResult{"会话解密", "fail", "解密失败: " + err.Error()}
	}
	return CheckResult{"会话解密", "pass", fmt.Sprintf("用户: %s (%s)", session.UserInfo.Username, session.UserInfo.Email)}
}

func (c *Checker) checkToken(customPath string) CheckResult {
	session, err := c.extractor.Extract()
	if err != nil {
		return CheckResult{"Token 有效期", "fail", "无法获取 token"}
	}
	parts := strings.Split(session.AccessToken, ".")
	if len(parts) != 3 {
		return CheckResult{"Token 有效期", "warn", "非标准 JWT 格式"}
	}
	payloadBytes, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return CheckResult{"Token 有效期", "warn", "无法解码 JWT"}
	}
	var payload struct {
		Exp int64 `json:"exp"`
	}
	json.Unmarshal(payloadBytes, &payload)
	expTime := time.Unix(payload.Exp, 0)
	remaining := time.Until(expTime)
	if remaining <= 0 {
		return CheckResult{"Token 有效期", "fail", "Token 已过期"}
	}
	if remaining < 24*time.Hour {
		return CheckResult{"Token 有效期", "warn", fmt.Sprintf("即将过期，剩余 %s", fmtDuration(remaining))}
	}
	return CheckResult{"Token 有效期", "pass", fmt.Sprintf("剩余 %s", fmtDuration(remaining))}
}

func fmtSize(b int) string {
	if b < 1024 {
		return fmt.Sprintf("%dB", b)
	}
	return fmt.Sprintf("%dKB", b/1024)
}

func fmtDuration(d time.Duration) string {
	h := int(d.Hours())
	d2 := h / 24
	h2 := h % 24
	if d2 > 0 {
		return fmt.Sprintf("%d天 %d小时", d2, h2)
	}
	return fmt.Sprintf("%d小时", h)
}
