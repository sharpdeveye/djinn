// Package ide provides automation for AI coding IDEs.
// This is Djinn's killer feature — remote control of Antigravity, VS Code, Claude Code from Telegram.
package ide

// IDE defines the interface for interacting with an AI coding assistant.
type IDE interface {
	// Name returns the display name of the IDE.
	Name() string

	// IsRunning checks if the IDE process is currently running.
	IsRunning() bool

	// SendMessage focuses the IDE and sends a message to its AI chat.
	SendMessage(message string) error

	// WaitForResponse waits for the AI to finish responding and captures the output.
	WaitForResponse(timeoutSeconds int) (string, error)

	// CaptureResponse takes a screenshot of the IDE's AI response area.
	CaptureResponse() ([]byte, error)
}

// InteractionResult holds the result of an IDE interaction.
type InteractionResult struct {
	IDE      string // which IDE was used
	Prompt   string // what was sent
	Response string // text response (if capturable)
	Image    []byte // screenshot of response (if text capture not possible)
	Error    error
}
