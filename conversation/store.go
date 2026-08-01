package conversation

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"
)

// ImageAttachment describes an image attached to a message.
type ImageAttachment struct {
	ID      string `json:"id"`
	DataURL string `json:"dataUrl"`
	Name    string `json:"name"`
}

// Message represents a single chat message.
type Message struct {
	Role    string            `json:"role"`
	Content string            `json:"content"`
	Images  []ImageAttachment `json:"images,omitempty"`
}

// Conversation represents a saved conversation.
type Conversation struct {
	ID        string    `json:"id"`
	Title     string    `json:"title"`
	Messages  []Message `json:"messages"`
	Pinned    bool      `json:"pinned"`
	CreatedAt int64     `json:"createdAt"`
	UpdatedAt int64     `json:"updatedAt"`
}

// Store manages conversation persistence on disk.
type Store struct {
	mu  sync.Mutex
	dir string
}

// NewStore creates a conversation store rooted at dir.
func NewStore(dir string) *Store {
	os.MkdirAll(dir, 0700)
	return &Store{dir: dir}
}

// validIDRegex 会话 ID 只允许字母数字、连字符和下划线，防止路径穿越。
var validIDRegex = regexp.MustCompile(`^[A-Za-z0-9_-]{1,64}$`)

// pathFor 返回 ID 对应的文件路径，ID 非法时返回错误。
func (s *Store) pathFor(id string) (string, error) {
	if !validIDRegex.MatchString(id) {
		return "", fmt.Errorf("非法对话 ID: %q", id)
	}
	return filepath.Join(s.dir, id+".json"), nil
}

// List returns all conversations sorted by pinned first, then by updatedAt desc.
func (s *Store) List() []Conversation {
	s.mu.Lock()
	defer s.mu.Unlock()

	entries, err := os.ReadDir(s.dir)
	if err != nil {
		return []Conversation{}
	}

	var result []Conversation
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".json") {
			continue
		}
		id := strings.TrimSuffix(e.Name(), ".json")
		if !validIDRegex.MatchString(id) {
			continue
		}
		conv := s.readLocked(id)
		if conv != nil {
			result = append(result, *conv)
		}
	}

	sort.Slice(result, func(i, j int) bool {
		if result[i].Pinned != result[j].Pinned {
			return result[i].Pinned
		}
		return result[i].UpdatedAt > result[j].UpdatedAt
	})
	return result
}

// Get retrieves a single conversation by ID.
func (s *Store) Get(id string) *Conversation {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.readLocked(id)
}

// Save creates or overwrites a conversation.
func (s *Store) Save(conv Conversation) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if conv.ID == "" {
		conv.ID = newID()
	} else if !validIDRegex.MatchString(conv.ID) {
		return fmt.Errorf("非法对话 ID: %q", conv.ID)
	}
	if conv.Title == "" {
		conv.Title = "新对话"
	}
	now := time.Now().UnixMilli()
	if conv.CreatedAt == 0 {
		conv.CreatedAt = now
	}
	conv.UpdatedAt = now

	return s.writeLocked(conv)
}

// Delete removes a conversation file.
func (s *Store) Delete(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	p, err := s.pathFor(id)
	if err != nil {
		return err
	}
	if err := os.Remove(p); err != nil && !os.IsNotExist(err) {
		return err
	}
	return nil
}

// Rename sets a new title for the conversation.
func (s *Store) Rename(id, title string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	conv := s.readLocked(id)
	if conv == nil {
		return fmt.Errorf("conversation %s not found", id)
	}
	conv.Title = title
	conv.UpdatedAt = time.Now().UnixMilli()
	return s.writeLocked(*conv)
}

// TogglePin toggles the pinned state of a conversation.
func (s *Store) TogglePin(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	conv := s.readLocked(id)
	if conv == nil {
		return fmt.Errorf("conversation %s not found", id)
	}
	conv.Pinned = !conv.Pinned
	conv.UpdatedAt = time.Now().UnixMilli()
	return s.writeLocked(*conv)
}

// readLocked reads a conversation file without locking (caller must hold mu).
func (s *Store) readLocked(id string) *Conversation {
	p, err := s.pathFor(id)
	if err != nil {
		return nil
	}
	data, err := os.ReadFile(p)
	if err != nil {
		return nil
	}
	var conv Conversation
	if err := json.Unmarshal(data, &conv); err != nil {
		return nil
	}
	return &conv
}

// writeLocked writes a conversation file without locking (caller must hold mu).
func (s *Store) writeLocked(conv Conversation) error {
	p, err := s.pathFor(conv.ID)
	if err != nil {
		return err
	}
	data, err := json.MarshalIndent(conv, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(p, data, 0600)
}

// newID 生成随机的对话 ID。
func newID() string {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return fmt.Sprintf("%x", time.Now().UnixNano())
	}
	return hex.EncodeToString(b)
}
