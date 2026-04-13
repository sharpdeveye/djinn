package ide

import (
	"fmt"
	"time"

	"github.com/sharpdeveye/djinn/internal/automation"
	"github.com/sharpdeveye/djinn/internal/platform"
)

// ClaudeCode implements IDE for Claude Code (terminal-based AI assistant).
type ClaudeCode struct{}

func (c *ClaudeCode) Name() string { return "Claude Code" }

func (c *ClaudeCode) IsRunning() bool {
	return isClaudeCodeRunning()
}

// SendMessage focuses the terminal running Claude Code and sends a message.
func (c *ClaudeCode) SendMessage(message string) error {
	// Step 1: Focus Terminal / iTerm.
	// Claude Code runs in a terminal, so we need to find and focus it.
	if err := focusClaudeCodeTerminal(); err != nil {
		return fmt.Errorf("focus Claude Code: %w", err)
	}
	time.Sleep(500 * time.Millisecond)

	// Step 2: Type the message via clipboard (more reliable for terminal).
	if err := typeViaClipboard(message); err != nil {
		return fmt.Errorf("type message: %w", err)
	}
	time.Sleep(200 * time.Millisecond)

	// Step 3: Submit with Enter.
	if err := platform.Current.KeyPress("return"); err != nil {
		return fmt.Errorf("submit: %w", err)
	}

	return nil
}

// WaitForResponse waits for Claude Code to finish processing.
func (c *ClaudeCode) WaitForResponse(timeoutSeconds int) (string, error) {
	deadline := time.Now().Add(time.Duration(timeoutSeconds) * time.Second)
	time.Sleep(3 * time.Second)

	for time.Now().Before(deadline) {
		time.Sleep(2 * time.Second)
		if time.Now().Add(5 * time.Second).After(deadline) {
			break
		}
	}

	// Try to capture the response from the terminal.
	// Select all terminal text and copy.
	return c.captureTerminalResponse()
}

// CaptureResponse takes a screenshot of the terminal.
func (c *ClaudeCode) CaptureResponse() ([]byte, error) {
	time.Sleep(500 * time.Millisecond)
	return automation.Screenshot()
}

// captureTerminalResponse copies the terminal output.
func (c *ClaudeCode) captureTerminalResponse() (string, error) {
	// Use Cmd+A to select all, then Cmd+C to copy.
	_ = platform.Current.HotKey([]string{"command"}, "a")
	time.Sleep(100 * time.Millisecond)
	_ = platform.Current.HotKey([]string{"command"}, "c")
	time.Sleep(200 * time.Millisecond)

	text, err := platform.Current.GetClipboard()
	if err != nil {
		return "", err
	}

	// Extract the last response (heuristic).
	return text, nil
}

// focusClaudeCodeTerminal finds and focuses the terminal running Claude Code.
func focusClaudeCodeTerminal() error {
	// Try iTerm first, then Terminal.app.
	if isProcessRunning("iTerm") {
		return platform.Current.FocusWindow("iTerm2")
	}
	if isProcessRunning("Terminal") {
		return platform.Current.FocusWindow("Terminal")
	}
	return fmt.Errorf("no terminal app found running Claude Code")
}
