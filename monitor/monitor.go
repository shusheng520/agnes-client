package monitor

import (
	"sort"
	"sync"
	"time"
)

// Record 单次请求记录
type Record struct {
	AccountID        string    `json:"accountId"`
	AccountUsername  string    `json:"accountUsername"`
	Model            string    `json:"model"`
	PromptTokens     int       `json:"promptTokens"`
	CompletionTokens int       `json:"completionTokens"`
	TotalTokens      int       `json:"totalTokens"`
	ResponseTimeMs   int64     `json:"responseTimeMs"`
	Timestamp        time.Time `json:"timestamp"`
	Success          bool      `json:"success"`
	Error            string    `json:"error,omitempty"`
	Source           string    `json:"source"` // "app" or "proxy"
}

// AccountStats 账号级统计
type AccountStats struct {
	AccountID            string           `json:"accountId"`
	Username             string           `json:"username"`
	RequestCount         int              `json:"requestCount"`
	SuccessCount         int              `json:"successCount"`
	FailureCount         int              `json:"failureCount"`
	TotalPromptTokens    int64            `json:"totalPromptTokens"`
	TotalCompletionTokens int64           `json:"totalCompletionTokens"`
	TotalTokens          int64            `json:"totalTokens"`
	AvgResponseTimeMs    float64          `json:"avgResponseTimeMs"`
	LastRequestAt        int64            `json:"lastRequestAt"` // unix ms
	Weight               float64          `json:"weight"`        // 请求占比 0-100
	ModelStats           map[string]int64 `json:"modelStats"`    // model -> request count
}

// Snapshot 监控快照，发送给前端
type Snapshot struct {
	Accounts    []AccountStats `json:"accounts"`
	TotalReqs   int            `json:"totalReqs"`
	TotalTokens int64          `json:"totalTokens"`
	PeriodSec   int            `json:"periodSec"` // 统计周期（秒），0 表示累计
}

// Monitor 请求监控器
type Monitor struct {
	mu      sync.RWMutex
	records []Record
	maxRecs int // 保留的最大记录数
	startAt time.Time
}

// New 创建监控器，maxRecords 控制内存使用
func New(maxRecords int) *Monitor {
	return &Monitor{
		records: make([]Record, 0, maxRecords),
		maxRecs: maxRecords,
		startAt: time.Now(),
	}
}

// Record 记录一次请求
func (m *Monitor) Record(accountID, username, model, source string, promptTokens, completionTokens int, responseTimeMs int64, success bool, errMsg string) {
	m.mu.Lock()
	defer m.mu.Unlock()

	r := Record{
		AccountID:        accountID,
		AccountUsername:  username,
		Model:            model,
		PromptTokens:     promptTokens,
		CompletionTokens: completionTokens,
		TotalTokens:      promptTokens + completionTokens,
		ResponseTimeMs:   responseTimeMs,
		Timestamp:        time.Now(),
		Success:          success,
		Error:            errMsg,
		Source:           source,
	}

	m.records = append(m.records, r)
	if len(m.records) > m.maxRecs {
		m.records = m.records[len(m.records)-m.maxRecs:]
	}
}

// GetSnapshot 获取当前监控快照
func (m *Monitor) GetSnapshot() Snapshot {
	m.mu.RLock()
	defer m.mu.RUnlock()

	if len(m.records) == 0 {
		return Snapshot{
			Accounts: []AccountStats{},
		}
	}

	// 按账号聚合
	type accAgg struct {
		id       string
		username string
		reqs     int
		succ     int
		fail     int
		prompt   int64
		complet  int64
		total    int64
		sumMs    int64
		lastTs   int64
		models   map[string]int64
	}
	agg := make(map[string]*accAgg)
	order := make([]string, 0)

	for _, r := range m.records {
		key := r.AccountID
		if key == "" {
			key = "__unknown__"
		}
		a, ok := agg[key]
		if !ok {
			a = &accAgg{
				id:     r.AccountID,
				username: r.AccountUsername,
				models: make(map[string]int64),
			}
			agg[key] = a
			order = append(order, key)
		}

		a.reqs++
		if r.Success {
			a.succ++
		} else {
			a.fail++
		}
		a.prompt += int64(r.PromptTokens)
		a.complet += int64(r.CompletionTokens)
		a.total += int64(r.TotalTokens)
		a.sumMs += r.ResponseTimeMs
		if r.Timestamp.UnixMilli() > a.lastTs {
			a.lastTs = r.Timestamp.UnixMilli()
		}
		if r.Model != "" {
			a.models[r.Model]++
		}
	}

	totalReqs := 0
	result := make([]AccountStats, 0, len(order))

	for _, key := range order {
		a := agg[key]
		totalReqs += a.reqs
		avgMs := float64(0)
		if a.reqs > 0 {
			avgMs = float64(a.sumMs) / float64(a.reqs)
		}
		modelStats := make(map[string]int64, len(a.models))
		for m, c := range a.models {
			modelStats[m] = c
		}
		result = append(result, AccountStats{
			AccountID:             a.id,
			Username:              a.username,
			RequestCount:          a.reqs,
			SuccessCount:          a.succ,
			FailureCount:          a.fail,
			TotalPromptTokens:     a.prompt,
			TotalCompletionTokens: a.complet,
			TotalTokens:           a.total,
			AvgResponseTimeMs:     avgMs,
			LastRequestAt:         a.lastTs,
			ModelStats:            modelStats,
		})
	}

	// 计算权重
	for i := range result {
		if totalReqs > 0 {
			result[i].Weight = float64(result[i].RequestCount) / float64(totalReqs) * 100
		}
	}

	// 按请求数量降序
	sort.Slice(result, func(i, j int) bool {
		return result[i].RequestCount > result[j].RequestCount
	})

	var totalT int64
	for _, a := range result {
		totalT += a.TotalTokens
	}

	periodSec := 0
	if len(m.records) >= 2 {
		periodSec = int(m.records[len(m.records)-1].Timestamp.Sub(m.records[0].Timestamp).Seconds())
	}

	return Snapshot{
		Accounts:    result,
		TotalReqs:   totalReqs,
		TotalTokens: totalT,
		PeriodSec:   periodSec,
	}
}

// Clear 清空记录
func (m *Monitor) Clear() {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.records = make([]Record, 0, m.maxRecs)
}

// Reset 重置全部（含起始时间）
func (m *Monitor) Reset() {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.records = make([]Record, 0, m.maxRecs)
	m.startAt = time.Now()
}
