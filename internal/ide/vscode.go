package ide

import (
	"fmt"
	"time"

	"github.com/sharpdeveye/djinn/internal/automation"
	"github.com/sharpdeveye/djinn/internal/platform"
)

// VSCode implements IDE for Visual Studio Code with Copilot/AI chat.
type VSCode struct{}

func (v *VSCode) Name() string { return "VS Code" }

func (v *VSCode) IsRunning() bool {
	return isProcessRunning("Code")
}

// SendMessage focuses VS Code and sends a message to its AI chat panel.
func (v *VSCode) SendMessage(message string) error {
	// Step 1: Focus VS Code.
	if err := platform.Current.FocusWindow("Code"); err != nil {
		return fmt.Errorf("focus VS Code: %w", err)
	}
	time.Sleep(500 * time.Millisecond)

	// Step 2: Open the chat panel.
	// VS Code uses Cmd+Shift+I for Copilot chat, or Cmd+Shift+P → Chat.
	if err := platform.Current.HotKey([]string{"command", "shift"}, "i"); err != nil {
		// Fallback: try Ctrl+Cmd+I (older Copilot versions).
		_ = platform.Current.HotKey([]string{"control", "command"}, "i")
	}
	time.Sleep(500 * time.Millisecond)

	// Step 3: Clear and type the message.
	if err := platform.Current.HotKey([]string{"command"}, "a"); err != nil {
		return fmt.Errorf("select all: %w", err)
	}
	time.Sleep(100 * time.Millisecond)

	if err := typeViaClipboard(message); err != nil {
		return fmt.Errorf("type message: %w", err)
	}
	time.Sleep(200 * time.Millisecond)

	// Step 4: Submit.
	if err := platform.Current.KeyPress("return"); err != nil {
		return fmt.Errorf("submit: %w", err)
	}

	return nil
}

// WaitForResponse waits for VS Code AI to finish responding.
func (v *VSCode) WaitForResponse(timeoutSeconds int) (string, error) {
	deadline := time.Now().Add(time.Duration(timeoutSeconds) * time.Second)
	time.Sleep(3 * time.Second)

	for time.Now().Before(deadline) {
		time.Sleep(2 * time.Second)
		if time.Now().Add(5 * time.Second).After(deadline) {
			break
		}
	}

	return "[Response captured as screenshot]", nil
}

// CaptureResponse takes a screenshot of the VS Code window.
func (v *VSCode) CaptureResponse() ([]byte, error) {
	time.Sleep(500 * time.Millisecond)
	return automation.Screenshot()
}
