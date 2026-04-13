package security

import (
	"fmt"
	"os"
	"sync"
	"time"
)

// AuditLogger writes an append-only log of all commands executed.
type AuditLogger struct {
	mu      sync.Mutex
	file    *os.File
	enabled bool
}

// AuditEntry represents a single audit log entry.
type AuditEntry struct {
	Timestamp time.Time
	UserID    int64
	Username  string
	Command   string
	Args      string
	Result    string
	Duration  time.Duration
}

// NewAuditLogger creates an audit logger that writes to the given file path.
func NewAuditLogger(path string, enabled bool) (*AuditLogger, error) {
	if !enabled {
		return &AuditLogger{enabled: false}, nil
	}

	f, err := os.OpenFile(path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0600)
	if err != nil {
		return nil, fmt.Errorf("open audit log: %w", err)
	}

	return &AuditLogger{
		file:    f,
		enabled: true,
	}, nil
}

// Log writes an audit entry.
func (a *AuditLogger) Log(entry AuditEntry) {
	if !a.enabled || a.file == nil {
		return
	}

	a.mu.Lock()
	defer a.mu.Unlock()

	line := fmt.Sprintf("[%s] user=%d (@%s) cmd=%s args=%q result=%s duration=%s\n",
		entry.Timestamp.Format(time.RFC3339),
		entry.UserID,
		entry.Username,
		entry.Command,
		entry.Args,
		entry.Result,
		entry.Duration,
	)

	_, _ = a.file.WriteString(line)
}

// ReadRecent reads the last N lines from the audit log.
func (a *AuditLogger) ReadRecent(n int) (string, error) {
	if !a.enabled || a.file == nil {
		return "(audit logging disabled)", nil
	}

	a.mu.Lock()
	path := a.file.Name()
	a.mu.Unlock()

	data, err := os.ReadFile(path)
	if err != nil {
		return "", fmt.Errorf("read audit log: %w", err)
	}

	lines := splitLines(string(data))
	if len(lines) > n {
		lines = lines[len(lines)-n:]
	}

	result := ""
	for _, line := range lines {
		result += line + "\n"
	}
	return result, nil
}

// Close closes the audit log file.
func (a *AuditLogger) Close() error {
	if a.file != nil {
		return a.file.Close()
	}
	return nil
}

func splitLines(s string) []string {
	var lines []string
	start := 0
	for i := 0; i < len(s); i++ {
		if s[i] == '\n' {
			line := s[start:i]
			if line != "" {
				lines = append(lines, line)
			}
			start = i + 1
		}
	}
	if start < len(s) {
		lines = append(lines, s[start:])
	}
	return lines
}
