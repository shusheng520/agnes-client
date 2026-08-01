package conversation

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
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
	return &Store{dir: dir}
}

// List returns all conversations sorted by pinned first, then by updatedAt desc.
// Conversations that cannot be read are skipped, and the reasons are returned
// alongside the readable ones.
func (s *Store) List() ([]Conversation, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	entries, err := os.ReadDir(s.dir)
	if err != nil {
		if os.IsNotExist(err) {
			return []Conversation{}, nil
		}
		return []Conversation{}, fmt.Errorf("读取对话目录失败 (%s): %w", s.dir, err)
	}

	var result []Conversation
	var readErrs []error
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".json") {
			continue
		}
		id := strings.TrimSuffix(e.Name(), ".json")
		conv, err := s.readLocked(id)
		if err != nil {
			readErrs = append(readErrs, err)
			continue
		}
		result = append(result, *conv)
	}

	sort.Slice(result, func(i, j int) bool {
		if result[i].Pinned != result[j].Pinned {
			return result[i].Pinned
		}
		return result[i].UpdatedAt > result[j].UpdatedAt
	})
	return result, errors.Join(readErrs...)
}

// Get retrieves a single conversation by ID.
func (s *Store) Get(id string) (*Conversation, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.readLocked(id)
}

// Save creates or overwrites a conversation, returning the stored copy with the
// generated ID and timestamps filled in.
func (s *Store) Save(conv Conversation) (Conversation, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if conv.ID == "" {
		conv.ID = fmt.Sprintf("%x", time.Now().UnixNano())
	}
	if conv.Title == "" {
		conv.Title = "新对话"
	}
	now := time.Now().UnixMilli()
	if conv.CreatedAt == 0 {
		conv.CreatedAt = now
	}
	conv.UpdatedAt = now

	if err := s.writeLocked(conv); err != nil {
		return conv, err
	}
	return conv, nil
}

// Delete removes a conversation file.
func (s *Store) Delete(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	p := filepath.Join(s.dir, id+".json")
	if err := os.Remove(p); err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("删除对话失败 (%s): %w", p, err)
	}
	return nil
}

// Rename sets a new title for the conversation.
func (s *Store) Rename(id, title string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	conv, err := s.readLocked(id)
	if err != nil {
		return err
	}
	conv.Title = title
	conv.UpdatedAt = time.Now().UnixMilli()
	return s.writeLocked(*conv)
}

// TogglePin toggles the pinned state of a conversation.
func (s *Store) TogglePin(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	conv, err := s.readLocked(id)
	if err != nil {
		return err
	}
	conv.Pinned = !conv.Pinned
	conv.UpdatedAt = time.Now().UnixMilli()
	return s.writeLocked(*conv)
}

// readLocked reads a conversation file without locking (caller must hold mu).
func (s *Store) readLocked(id string) (*Conversation, error) {
	p := filepath.Join(s.dir, id+".json")
	data, err := os.ReadFile(p)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, fmt.Errorf("对话 %s 不存在", id)
		}
		return nil, fmt.Errorf("读取对话失败 (%s): %w", p, err)
	}
	var conv Conversation
	if err := json.Unmarshal(data, &conv); err != nil {
		return nil, fmt.Errorf("解析对话失败 (%s): %w", p, err)
	}
	return &conv, nil
}

// writeLocked writes a conversation file without locking (caller must hold mu).
func (s *Store) writeLocked(conv Conversation) error {
	if err := os.MkdirAll(s.dir, 0755); err != nil {
		return fmt.Errorf("创建对话目录失败 (%s): %w", s.dir, err)
	}
	p := filepath.Join(s.dir, conv.ID+".json")
	data, err := json.MarshalIndent(conv, "", "  ")
	if err != nil {
		return fmt.Errorf("序列化对话失败: %w", err)
	}
	if err := os.WriteFile(p, data, 0644); err != nil {
		return fmt.Errorf("写入对话失败 (%s): %w", p, err)
	}
	return nil
}
