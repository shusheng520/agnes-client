package logger

import (
	"fmt"
	"sync"
	"time"
)

type Level int

const (
	LevelInfo  Level = 0
	LevelWarn  Level = 1
	LevelError Level = 2
)

func (l Level) String() string {
	switch l {
	case LevelInfo:
		return "INFO"
	case LevelWarn:
		return "WARN"
	case LevelError:
		return "ERROR"
	}
	return "UNKNOWN"
}

type Entry struct {
	Time    string `json:"time"`
	Level   string `json:"level"`
	Message string `json:"message"`
}

type Logger struct {
	mu      sync.Mutex
	buffer  []Entry
	cap     int
	onEntry func(Entry)
}

func New(capacity int) *Logger {
	return &Logger{
		buffer: make([]Entry, 0, capacity),
		cap:    capacity,
	}
}

func (l *Logger) OnEntry(fn func(Entry)) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.onEntry = fn
}

func (l *Logger) log(level Level, format string, args ...interface{}) {
	entry := Entry{
		Time:    time.Now().Format("2006-01-02 15:04:05.000"),
		Level:   level.String(),
		Message: fmt.Sprintf(format, args...),
	}

	l.mu.Lock()
	if len(l.buffer) >= l.cap {
		l.buffer = l.buffer[1:]
	}
	l.buffer = append(l.buffer, entry)
	fn := l.onEntry
	l.mu.Unlock()

	if fn != nil {
		fn(entry)
	}
}

func (l *Logger) Info(format string, args ...interface{}) {
	l.log(LevelInfo, format, args...)
}

func (l *Logger) Warn(format string, args ...interface{}) {
	l.log(LevelWarn, format, args...)
}

func (l *Logger) Error(format string, args ...interface{}) {
	l.log(LevelError, format, args...)
}

func (l *Logger) Entries() []Entry {
	l.mu.Lock()
	defer l.mu.Unlock()
	result := make([]Entry, len(l.buffer))
	copy(result, l.buffer)
	return result
}

func (l *Logger) Clear() {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.buffer = make([]Entry, 0, l.cap)
}
