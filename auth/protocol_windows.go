package auth

import (
	"errors"
	"fmt"
	"net"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"golang.org/x/sys/windows/registry"
)

const (
	ProtocolScheme = "agnes"
	ProtocolDesc   = "Agnes AI OAuth Callback"
	TCPListenPort  = 18888
)

// RegisterProtocol registers the agnes:// protocol handler in Windows registry.
func RegisterProtocol() error {
	exePath, err := os.Executable()
	if err != nil {
		return fmt.Errorf("failed to get executable path: %w", err)
	}
	exePath, err = filepath.Abs(exePath)
	if err != nil {
		return fmt.Errorf("failed to resolve executable path: %w", err)
	}

	keyPath := ProtocolScheme + `\shell\open\command`

	key, _, err := registry.CreateKey(registry.CLASSES_ROOT, ProtocolScheme, registry.ALL_ACCESS)
	if err != nil {
		return fmt.Errorf("failed to create protocol key: %w", err)
	}
	if err := key.SetStringValue("", "URL:"+ProtocolDesc); err != nil {
		key.Close()
		return fmt.Errorf("failed to set protocol description: %w", err)
	}
	if err := key.SetStringValue("URL Protocol", ""); err != nil {
		key.Close()
		return fmt.Errorf("failed to set URL Protocol value: %w", err)
	}
	key.Close()

	cmdKey, _, err := registry.CreateKey(registry.CLASSES_ROOT, keyPath, registry.ALL_ACCESS)
	if err != nil {
		return fmt.Errorf("failed to create command key: %w", err)
	}
	defer cmdKey.Close()
	if err := cmdKey.SetStringValue("", fmt.Sprintf(`"%s" "%%1"`, exePath)); err != nil {
		return fmt.Errorf("failed to set command value: %w", err)
	}

	return nil
}

func IsProtocolRegistered() bool {
	key, err := registry.OpenKey(registry.CLASSES_ROOT, ProtocolScheme, registry.READ)
	if err != nil {
		return false
	}
	defer key.Close()
	return true
}

func ParseCallbackURL(rawURL string) (code, state string, err error) {
	if !strings.HasPrefix(rawURL, ProtocolScheme+"://") {
		return "", "", fmt.Errorf("not an agnes:// URL: %s", rawURL)
	}

	parts := strings.SplitN(rawURL, "?", 2)
	if len(parts) < 2 {
		return "", "", fmt.Errorf("no query string in URL: %s", rawURL)
	}

	params := parseQueryString(parts[1])
	code = params["code"]
	state = params["state"]

	if code == "" {
		return "", "", fmt.Errorf("no code parameter in URL: %s", rawURL)
	}

	return code, state, nil
}

func parseQueryString(query string) map[string]string {
	params := make(map[string]string)
	for _, pair := range strings.Split(query, "&") {
		kv := strings.SplitN(pair, "=", 2)
		if len(kv) == 2 {
			decoded, err := url.QueryUnescape(kv[1])
			if err == nil {
				params[kv[0]] = decoded
			} else {
				params[kv[0]] = kv[1]
			}
		}
	}
	return params
}

func EnsureProtocolRegistered() error {
	if IsProtocolRegistered() {
		return nil
	}
	if err := RegisterProtocol(); err != nil {
		return fmt.Errorf("failed to register agnes:// protocol: %w", err)
	}
	return nil
}

// OpenLoginURL opens the login URL in a completely isolated browser profile.
// Each login gets its own --user-data-dir to prevent session leaking between accounts.
func OpenLoginURL(loginURL string) error {
	// Create a temporary, unique profile directory for this login session
	profileDir, err := os.MkdirTemp("", "agnes-login-")
	if err != nil {
		return fmt.Errorf("failed to create temp profile: %w", err)
	}
	// Note: we do NOT defer cleanup here because the browser needs the profile
	// while the user is logging in. It will be cleaned up on next login or app start.

	chromePaths := []string{
		`C:\Program Files\Google\Chrome\Application\chrome.exe`,
		`C:\Program Files (x86)\Google\Chrome\Application\chrome.exe`,
		os.Getenv("LOCALAPPDATA") + `\Google\Chrome\Application\chrome.exe`,
	}
	for _, p := range chromePaths {
		if _, err := os.Stat(p); err == nil {
			return exec.Command(p,
				"--no-first-run",
				"--no-default-browser-check",
				"--disable-extensions",
				"--user-data-dir="+profileDir,
				loginURL,
			).Start()
		}
	}

	edgePaths := []string{
		`C:\Program Files (x86)\Microsoft\Edge\Application\msedge.exe`,
		`C:\Program Files\Microsoft\Edge\Application\msedge.exe`,
	}
	for _, p := range edgePaths {
		if _, err := os.Stat(p); err == nil {
			return exec.Command(p,
				"--inprivate",
				"--no-first-run",
				"--no-default-browser-check",
				"--disable-extensions",
				"--user-data-dir="+profileDir,
				loginURL,
			).Start()
		}
	}

	// Fallback: default browser (no isolation guarantee)
	return exec.Command("cmd", "/c", "start", "", loginURL).Start()
}

// CleanupOldProfiles removes leftover login profile directories.
func CleanupOldProfiles() error {
	entries, err := os.ReadDir(os.TempDir())
	if err != nil {
		return fmt.Errorf("failed to list temp dir: %w", err)
	}
	var errs []error
	for _, e := range entries {
		if e.IsDir() && strings.HasPrefix(e.Name(), "agnes-login-") {
			if err := os.RemoveAll(filepath.Join(os.TempDir(), e.Name())); err != nil {
				errs = append(errs, err)
			}
		}
	}
	return errors.Join(errs...)
}

// --- TCP-based IPC (replaces broken named pipe) ---

// StartTCPServer starts a localhost TCP server that listens for callback URLs from other instances.
func StartTCPServer(handler func(url string)) {
	go func() {
		listener, err := net.Listen("tcp", fmt.Sprintf("127.0.0.1:%d", TCPListenPort))
		if err != nil {
			debugLog(fmt.Sprintf("TCP server FAILED to start: %v", err))
			return
		}
		debugLog(fmt.Sprintf("TCP server started on 127.0.0.1:%d", TCPListenPort))
		for {
			conn, err := listener.Accept()
			if err != nil {
				debugLog(fmt.Sprintf("TCP accept error: %v", err))
				return
			}
			go func(c net.Conn) {
				defer c.Close()
				buf := make([]byte, 4096)
				n, err := c.Read(buf)
				if err != nil || n == 0 {
					debugLog(fmt.Sprintf("TCP read error: %v, n=%d", err, n))
					return
				}
				callbackURL := string(buf[:n])
				debugLog(fmt.Sprintf("TCP received: %s", callbackURL))
				if callbackURL != "" {
					handler(callbackURL)
				}
			}(conn)
		}
	}()
}

// SendToTCPServer sends the callback URL to the running instance via TCP.
func SendToTCPServer(callbackURL string) error {
	conn, err := net.DialTimeout("tcp", fmt.Sprintf("127.0.0.1:%d", TCPListenPort), 3*time.Second)
	if err != nil {
		return fmt.Errorf("failed to connect to TCP server: %w", err)
	}
	defer conn.Close()
	_, err = conn.Write([]byte(callbackURL))
	return err
}

// Legacy named pipe functions (kept for backward compatibility, but they don't work on Windows Go)

// StartPipeServer is deprecated. Use StartTCPServer instead.
func StartPipeServer(handler func(url string)) {
	// no-op: named pipes don't work with Go's net package on Windows
}

// SendToPipe is deprecated. Use SendToTCPServer instead.
func SendToPipe(callbackURL string) error {
	return fmt.Errorf("named pipes not supported, use TCP")
}

// Signal file approach for inter-process communication (backup)
func WriteCallbackSignal(callbackURL string) error {
	return writeCallbackSignalImpl(callbackURL)
}

func CheckCallbackSignal() (string, error) {
	return checkCallbackSignalImpl()
}

func writeCallbackSignalImpl(callbackURL string) error {
	signalFile := filepath.Join(os.TempDir(), "agnes-oauth-callback.txt")
	return os.WriteFile(signalFile, []byte(callbackURL), 0644)
}

func checkCallbackSignalImpl() (string, error) {
	signalFile := filepath.Join(os.TempDir(), "agnes-oauth-callback.txt")
	data, err := os.ReadFile(signalFile)
	if err != nil {
		return "", err
	}
	os.Remove(signalFile)
	return string(data), nil
}
