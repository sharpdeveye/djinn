package ide

import (
	"fmt"
	"os/exec"
	"strings"
	"time"

	"github.com/sharpdeveye/djinn/internal/automation"
	"github.com/sharpdeveye/djinn/internal/platform"
)

// Antigravity implements IDE for the Antigravity AI coding assistant.
type Antigravity struct{}

func (a *Antigravity) Name() string { return "Antigravity" }

func (a *Antigravity) IsRunning() bool {
	return isProcessRunning("Antigravity")
}

// SendMessage focuses Antigravity and types a message into its chat input.
// Uses the Command Palette (Cmd+Shift+P) to reliably open the chat,
// avoiding the Cmd+L toggle problem that puts focus in the editor.
func (a *Antigravity) SendMessage(message string) error {
	// Step 1: Focus the Antigravity window.
	if err := platform.Current.FocusWindow("Antigravity"); err != nil {
		return fmt.Errorf("focus Antigravity: %w", err)
	}
	time.Sleep(700 * time.Millisecond)

	// Step 2: Prepare clipboard with message BEFORE opening chat.
	oldClipboard, _ := platform.Current.GetClipboard()
	if err := platform.Current.SetClipboard(message); err != nil {
		return fmt.Errorf("set clipboard: %w", err)
	}

	// Step 3: Open Command Palette (Cmd+Shift+P) — this ALWAYS works.
	if err := platform.Current.HotKey([]string{"command", "shift"}, "p"); err != nil {
		return fmt.Errorf("open command palette: %w", err)
	}
	time.Sleep(500 * time.Millisecond)

	// Step 4: Type "focus chat" to find the chat focus command.
	// This searches for commands like "Gemini: Focus Chat Input" or similar.
	if err := platform.Current.TypeText("Focus on Chat View"); err != nil {
		return fmt.Errorf("type search: %w", err)
	}
	time.Sleep(500 * time.Millisecond)

	// Step 5: Press Enter to execute the command — focus goes to chat input.
	if err := platform.Current.KeyPress("return"); err != nil {
		return fmt.Errorf("execute command: %w", err)
	}
	time.Sleep(600 * time.Millisecond)

	// Step 6: Now cursor is IN the chat input. Select all + paste.
	_ = platform.Current.HotKey([]string{"command"}, "a")
	time.Sleep(100 * time.Millisecond)

	if err := platform.Current.HotKey([]string{"command"}, "v"); err != nil {
		return fmt.Errorf("paste message: %w", err)
	}
	time.Sleep(300 * time.Millisecond)

	// Restore clipboard.
	_ = platform.Current.SetClipboard(oldClipboard)

	// Step 7: Submit with Enter.
	if err := platform.Current.KeyPress("return"); err != nil {
		return fmt.Errorf("submit: %w", err)
	}

	return nil
}

// WaitForResponse waits for Antigravity to finish responding.
func (a *Antigravity) WaitForResponse(timeoutSeconds int) (string, error) {
	// Strategy: Take periodic screenshots and check for activity.
	// When the response stabilizes (no change between screenshots), it's done.
	deadline := time.Now().Add(time.Duration(timeoutSeconds) * time.Second)

	// Wait initial processing time.
	time.Sleep(3 * time.Second)

	for time.Now().Before(deadline) {
		// Check if the response is still being generated.
		// We use a heuristic: wait for the cursor or spinner to stop.
		time.Sleep(2 * time.Second)

		// For now, just wait and then capture.
		// A more sophisticated approach would compare screenshots.
		if time.Now().Add(5 * time.Second).After(deadline) {
			break
		}
	}

	// Capture the response via clipboard.
	// Try to select the last response using keyboard shortcuts.
	return a.captureLastResponse()
}

// CaptureResponse captures a screenshot of the Antigravity window.
func (a *Antigravity) CaptureResponse() ([]byte, error) {
	time.Sleep(500 * time.Millisecond)
	return automation.Screenshot()
}

// captureLastResponse tries to copy the last AI response to clipboard.
func (a *Antigravity) captureLastResponse() (string, error) {
	// Strategy: Use Cmd+Shift+C or similar to copy the last response.
	// This is IDE-specific and may need adjustment.

	// Fallback: capture screenshot instead.
	return "[Response captured as screenshot - use /ide screenshot to view]", nil
}

// typeViaClipboard types text by copying it to clipboard and pasting.
// This is more reliable than keystroke simulation for long text.
func typeViaClipboard(text string) error {
	// Save current clipboard.
	oldClipboard, _ := platform.Current.GetClipboard()

	// Set clipboard to our text.
	if err := platform.Current.SetClipboard(text); err != nil {
		return err
	}

	// Paste.
	if err := platform.Current.HotKey([]string{"command"}, "v"); err != nil {
		return err
	}

	// Restore clipboard after a delay.
	time.Sleep(200 * time.Millisecond)
	_ = platform.Current.SetClipboard(oldClipboard)

	return nil
}

// osascriptFocusAntigravity uses AppleScript for precise window targeting.
func osascriptFocusAntigravity() error {
	script := `
		tell application "System Events"
			set frontProcess to first process whose frontmost is true
			set allProcesses to every process whose name contains "Antigravity"
			if length of allProcesses > 0 then
				set frontmost of (item 1 of allProcesses) to true
				return true
			end if
		end tell
		return false
	`
	cmd := exec.Command("osascript", "-e", script)
	output, err := cmd.Output()
	if err != nil {
		return fmt.Errorf("focus Antigravity: %w", err)
	}
	if strings.TrimSpace(string(output)) == "false" {
		return fmt.Errorf("Antigravity is not running")
	}
	return nil
}
