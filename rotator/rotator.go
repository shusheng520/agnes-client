package rotator

import (
	"sync"
)

// Account 表示一个可轮转的账号
type Account struct {
	UserID      string
	Username    string
	Email       string
	AccessToken string
	BffURL      string
}

// Rotator 账号循环轮转管理器
type Rotator struct {
	mu        sync.RWMutex
	accounts  []Account
	current   int
	threshold float64 // 额度阈值，低于此值触发切换
	enabled   bool    // 是否启用自动切换
	exhausted bool    // 所有账号额度均耗尽
}

// New 创建轮转器，activeUserID 指定初始活跃账号
func New(sessions []Account, activeUserID string) *Rotator {
	r := &Rotator{
		accounts:  sessions,
		threshold: 0,
		enabled:   false,
	}
	if activeUserID != "" {
		for i, a := range sessions {
			if a.UserID == activeUserID {
				r.current = i
				break
			}
		}
	}
	return r
}

// GetCurrent 返回当前活跃账号
func (r *Rotator) GetCurrent() *Account {
	r.mu.RLock()
	defer r.mu.RUnlock()
	if len(r.accounts) == 0 {
		return nil
	}
	a := r.accounts[r.current]
	return &a
}

// Advance 切换到下一个账号（不管额度），循环
func (r *Rotator) Advance() *Account {
	r.mu.Lock()
	defer r.mu.Unlock()
	if len(r.accounts) == 0 {
		return nil
	}
	if len(r.accounts) == 1 {
		r.exhausted = true
		a := r.accounts[0]
		return &a
	}
	start := r.current
	r.current = (r.current + 1) % len(r.accounts)
	if r.current == start {
		r.exhausted = true
	}
	a := r.accounts[r.current]
	return &a
}

// AdvancePastThreshold 切换到下一个额度 > 阈值的账号
// creditsMap: userID → totalBalance
// 返回新账号；如果全部耗尽返回 nil
func (r *Rotator) AdvancePastThreshold(creditsMap map[string]float64) *Account {
	r.mu.Lock()
	defer r.mu.Unlock()

	if len(r.accounts) == 0 {
		return nil
	}

	start := r.current
	for i := 0; i < len(r.accounts); i++ {
		r.current = (r.current + 1) % len(r.accounts)
		if r.current == start {
			// 绕了一圈，所有账号都试过了
			r.exhausted = true
			a := r.accounts[r.current]
			return &a
		}
		a := r.accounts[r.current]
		if bal, ok := creditsMap[a.UserID]; ok && bal > r.threshold {
			r.exhausted = false
			return &a
		}
	}
	return nil
}

// SetActive 手动设置当前账号（由 UI 切换时调用）
func (r *Rotator) SetActive(userID string) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	for i, a := range r.accounts {
		if a.UserID == userID {
			r.current = i
			r.exhausted = false
			return true
		}
	}
	return false
}

// Reset 重新加载账号列表（号池变更时调用）
func (r *Rotator) Reset(sessions []Account, activeUserID string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.accounts = sessions
	r.current = 0
	r.exhausted = false
	if activeUserID != "" {
		for i, a := range sessions {
			if a.UserID == activeUserID {
				r.current = i
				break
			}
		}
	}
}

// IsEnabled 是否启用自动切换
func (r *Rotator) IsEnabled() bool {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return r.enabled
}

// SetEnabled 启用/停用自动切换
func (r *Rotator) SetEnabled(enabled bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.enabled = enabled
	if !enabled {
		r.exhausted = false
	}
}

// GetThreshold 获取额度阈值
func (r *Rotator) GetThreshold() float64 {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return r.threshold
}

// SetThreshold 设置额度阈值
func (r *Rotator) SetThreshold(t float64) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.threshold = t
}

// IsExhausted 是否所有账号都已耗尽
func (r *Rotator) IsExhausted() bool {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return r.exhausted
}

// ResetExhausted 重置耗尽状态（号池变更后调用）
func (r *Rotator) ResetExhausted() {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.exhausted = false
}

// Count 返回账号总数
func (r *Rotator) Count() int {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return len(r.accounts)
}

// GetAccounts 返回当前账号列表快照
func (r *Rotator) GetAccounts() []Account {
	r.mu.RLock()
	defer r.mu.RUnlock()
	result := make([]Account, len(r.accounts))
	copy(result, r.accounts)
	return result
}

// GetStatus 返回状态快照，用于前端展示
type Status struct {
	Enabled        bool    `json:"enabled"`
	Threshold      float64 `json:"threshold"`
	CurrentUserID  string  `json:"currentUserId"`
	CurrentIndex   int     `json:"currentIndex"`
	TotalAccounts  int     `json:"totalAccounts"`
	Exhausted      bool    `json:"exhausted"`
}

func (r *Rotator) GetStatus() Status {
	r.mu.RLock()
	defer r.mu.RUnlock()
	uid := ""
	if len(r.accounts) > r.current {
		uid = r.accounts[r.current].UserID
	}
	return Status{
		Enabled:        r.enabled,
		Threshold:      r.threshold,
		CurrentUserID:  uid,
		CurrentIndex:   r.current,
		TotalAccounts:  len(r.accounts),
		Exhausted:      r.exhausted,
	}
}
