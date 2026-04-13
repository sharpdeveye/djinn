package ai

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

// Claude implements the Provider interface for Anthropic's Claude API.
type Claude struct {
	apiKey     string
	model      string
	httpClient *http.Client
}

type claudeRequest struct {
	Model     string          `json:"model"`
	MaxTokens int             `json:"max_tokens"`
	System    string          `json:"system,omitempty"`
	Messages  []claudeMessage `json:"messages"`
}

type claudeMessage struct {
	Role    string        `json:"role"`
	Content []claudeBlock `json:"content"`
}

type claudeBlock struct {
	Type   string       `json:"type"`
	Text   string       `json:"text,omitempty"`
	Source *claudeImage `json:"source,omitempty"`
}

type claudeImage struct {
	Type      string `json:"type"`
	MediaType string `json:"media_type"`
	Data      string `json:"data"`
}

type claudeResponse struct {
	Content []claudeBlock `json:"content"`
	Error   *claudeError  `json:"error,omitempty"`
}

type claudeError struct {
	Type    string `json:"type"`
	Message string `json:"message"`
}

// NewClaude creates a new Claude provider.
func NewClaude(apiKey string) *Claude {
	return &Claude{
		apiKey: apiKey,
		model:  "claude-sonnet-4-20250514",
		httpClient: &http.Client{
			Timeout: 120 * time.Second,
		},
	}
}

func (c *Claude) Name() string        { return "Claude" }
func (c *Claude) SupportsVision() bool { return true }

func (c *Claude) Chat(ctx context.Context, messages []Message) (string, error) {
	return c.send(ctx, messages, nil)
}

func (c *Claude) ChatWithVision(ctx context.Context, messages []Message, image []byte) (string, error) {
	return c.send(ctx, messages, image)
}

func (c *Claude) send(ctx context.Context, messages []Message, image []byte) (string, error) {
	var system string
	claudeMessages := make([]claudeMessage, 0, len(messages))

	for _, msg := range messages {
		if msg.Role == RoleSystem {
			system = msg.Content
			continue
		}

		blocks := []claudeBlock{{Type: "text", Text: msg.Content}}
		claudeMessages = append(claudeMessages, claudeMessage{
			Role:    msg.Role,
			Content: blocks,
		})
	}

	// Attach image to the last user message.
	if image != nil && len(claudeMessages) > 0 {
		last := &claudeMessages[len(claudeMessages)-1]
		imgBlock := claudeBlock{
			Type: "image",
			Source: &claudeImage{
				Type:      "base64",
				MediaType: "image/jpeg",
				Data:      base64.StdEncoding.EncodeToString(image),
			},
		}
		// Image must come before text in Claude's API.
		last.Content = append([]claudeBlock{imgBlock}, last.Content...)
	}

	reqBody := claudeRequest{
		Model:     c.model,
		MaxTokens: 1024,
		System:    system,
		Messages:  claudeMessages,
	}

	body, err := json.Marshal(reqBody)
	if err != nil {
		return "", fmt.Errorf("marshal: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, "POST", "https://api.anthropic.com/v1/messages", bytes.NewReader(body))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("x-api-key", c.apiKey)
	req.Header.Set("anthropic-version", "2023-06-01")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("claude request: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("read response: %w", err)
	}

	var chatResp claudeResponse
	if err := json.Unmarshal(respBody, &chatResp); err != nil {
		return "", fmt.Errorf("unmarshal: %w", err)
	}

	if chatResp.Error != nil {
		return "", fmt.Errorf("claude error: %s", chatResp.Error.Message)
	}

	for _, block := range chatResp.Content {
		if block.Type == "text" {
			return block.Text, nil
		}
	}

	return "", fmt.Errorf("no text in response")
}
