package extractor

import (
	"crypto/aes"
	"crypto/cipher"
	"encoding/base64"
	"encoding/json"
	"os"
	"path/filepath"
)

type Session struct {
	AccessToken string `json:"accessToken"`
	UserInfo    struct {
		ID           string `json:"id"`
		Username     string `json:"username"`
		Email        string `json:"email"`
		AuthProvider string `json:"auth_provider"`
	} `json:"userInfo"`
	NewapiReady         bool   `json:"newapiReady"`
	NewapiInitialized   bool   `json:"newapiInitialized"`
	BffPublicBaseURL    string `json:"bffPublicBaseUrl"`
}

type AgnesExtractor struct {
	appDataDir string
}

func New() *AgnesExtractor {
	appData := os.Getenv("APPDATA")
	return &AgnesExtractor{appDataDir: appData}
}

func (e *AgnesExtractor) Extract() (*Session, error) {
	localStatePath := filepath.Join(e.appDataDir, "AgnesCode", "Local State")
	sessionPath := filepath.Join(e.appDataDir, "AgnesCode", "code-auth-session.v1")

	key, err := e.extractKey(localStatePath)
	if err != nil {
		return nil, err
	}

	return e.decryptSession(sessionPath, key)
}

func (e *AgnesExtractor) extractKey(localStatePath string) ([]byte, error) {
	data, err := os.ReadFile(localStatePath)
	if err != nil {
		return nil, err
	}

	var state struct {
		OsCrypt struct {
			EncryptedKey string `json:"encrypted_key"`
		} `json:"os_crypt"`
	}
	if err := json.Unmarshal(data, &state); err != nil {
		return nil, err
	}

	decoded, err := base64.StdEncoding.DecodeString(state.OsCrypt.EncryptedKey)
	if err != nil {
		return nil, err
	}

	// Strip "DPAPI" (5-byte header)
	blob := decoded[5:]

	return decryptDPAPI(blob)
}

func (e *AgnesExtractor) decryptSession(sessionPath string, key []byte) (*Session, error) {
	data, err := os.ReadFile(sessionPath)
	if err != nil {
		return nil, err
	}

	// Format: "v10" (3B) + nonce (12B) + ciphertext + tag (16B)
	nonce := data[3:15]
	encrypted := data[15:]
	tag := encrypted[len(encrypted)-16:]
	ct := encrypted[:len(encrypted)-16]

	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}

	plaintext, err := gcm.Open(nil, nonce, append(ct, tag...), nil)
	if err != nil {
		return nil, err
	}

	var session Session
	if err := json.Unmarshal(plaintext, &session); err != nil {
		return nil, err
	}
	return &session, nil
}
