// Package ai provides AI provider interfaces and implementations.
package ai

import "context"

// Role constants for conversation messages.
const (
	RoleSystem    = "system"
	RoleUser      = "user"
	RoleAssistant = "assistant"
)

// Message represents a single message in a conversation.
type Message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

// Provider defines the interface for AI service providers.
type Provider interface {
	// Name returns the display name of the provider.
	Name() string

	// Chat sends a conversation to the AI and returns the response.
	Chat(ctx context.Context, messages []Message) (string, error)

	// ChatWithVision sends a conversation with an image for vision analysis.
	ChatWithVision(ctx context.Context, messages []Message, image []byte) (string, error)

	// SupportsVision returns true if the provider supports image analysis.
	SupportsVision() bool
}

// AgentAction represents a structured action the AI wants to perform.
type AgentAction struct {
	Type   string `json:"type"`   // "click", "type", "key", "hotkey", "scroll", "wait", "done", "screenshot"
	X      int    `json:"x,omitempty"`
	Y      int    `json:"y,omitempty"`
	Text   string `json:"text,omitempty"`
	Key    string `json:"key,omitempty"`
	Reason string `json:"reason,omitempty"` // why the AI chose this action
}

// SystemPrompt is the system prompt for the AI agent.
const SystemPrompt = `You are Djinn (جن), an AI assistant controlling a macOS computer via automation.
You can see the screen through screenshots and perform actions to accomplish the user's goal.

Available actions (respond with JSON):
- {"type": "click", "x": 100, "y": 200, "reason": "clicking the button"}
- {"type": "doubleclick", "x": 100, "y": 200, "reason": "opening the file"}
- {"type": "rightclick", "x": 100, "y": 200, "reason": "opening context menu"}
- {"type": "type", "text": "hello", "reason": "typing into the search field"}
- {"type": "key", "key": "return", "reason": "submitting the form"}
- {"type": "hotkey", "text": "command+c", "reason": "copying selected text"}
- {"type": "scroll", "x": 0, "y": -3, "reason": "scrolling down"}
- {"type": "wait", "reason": "waiting for page to load"}
- {"type": "done", "reason": "task completed successfully"}
- {"type": "screenshot", "reason": "need to see current screen state"}

Rules:
1. Always explain your reasoning in the "reason" field.
2. Take ONE action at a time, then wait for a new screenshot.
3. If you're unsure, take a screenshot first to assess the situation.
4. Use "done" when the goal is achieved.
5. Be precise with click coordinates - aim for the center of UI elements.
6. If something fails, try an alternative approach.`
