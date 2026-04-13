package automation

import (
	"fmt"
	"time"

	"github.com/sharpdeveye/djinn/internal/platform"
	"github.com/sharpdeveye/djinn/internal/security"
	"github.com/sharpdeveye/djinn/internal/telegram"
)

// ShellExecutor handles sandboxed shell command execution.
type ShellExecutor struct {
	sandbox *security.Sandbox
}

// NewShellExecutor creates a new executor with the given sandbox rules.
func NewShellExecutor(sandbox *security.Sandbox) *ShellExecutor {
	return &ShellExecutor{sandbox: sandbox}
}

// Execute runs a shell command through the sandbox and returns the result.
func (s *ShellExecutor) Execute(command string) (string, error) {
	// Check sandbox rules.
	if reason := s.sandbox.Check(command); reason != "" {
		return "", fmt.Errorf("🚫 %s", reason)
	}

	start := time.Now()
	output, err := platform.Current.Shell(command)
	duration := time.Since(start)

	if err != nil {
		return "", err
	}

	// Truncate for Telegram.
	output = telegram.TruncateText(output, 4000)

	// Add execution info footer.
	output += fmt.Sprintf("\n\n⏱️ %s", duration.Round(time.Millisecond))

	return output, nil
}
