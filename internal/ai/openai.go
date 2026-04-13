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

// OpenAI implements the Provider interface for OpenAI's API.
type OpenAI struct {
	apiKey     string
	model      string
	httpClient *http.Client
}

type openaiRequest struct {
	Model    string          `json:"model"`
	Messages []openaiMessage `json:"messages"`
	MaxTokens int            `json:"max_tokens"`
}

type openaiMessage struct {
	Role    string          `json:"role"`
	Content json.RawMessage `json:"content"` // string or array of content parts
}

type openaiContentPart struct {
	Type     string          `json:"type"`
	Text     string          `json:"text,omitempty"`
	ImageURL *openaiImageURL `json:"image_url,omitempty"`
}

type openaiImageURL struct {
	URL    string `json:"url"`
	Detail string `json:"detail,omitempty"`
}

type openaiResponse struct {
	Choices []openaiChoice `json:"choices"`
	Error   *openaiError   `json:"error,omitempty"`
}

type openaiChoice struct {
	Message struct {
		Content string `json:"content"`
	} `json:"message"`
}

type openaiError struct {
	Message string `json:"message"`
}

// NewOpenAI creates a new OpenAI provider.
func NewOpenAI(apiKey string) *OpenAI {
	return &OpenAI{
		apiKey: apiKey,
		model:  "gpt-4o",
		httpClient: &http.Client{
			Timeout: 120 * time.Second,
		},
	}
}

func (o *OpenAI) Name() string        { return "OpenAI (GPT-4o)" }
func (o *OpenAI) SupportsVision() bool { return true }

func (o *OpenAI) Chat(ctx context.Context, messages []Message) (string, error) {
	return o.send(ctx, messages, nil)
}

func (o *OpenAI) ChatWithVision(ctx context.Context, messages []Message, image []byte) (string, error) {
	return o.send(ctx, messages, image)
}

func (o *OpenAI) send(ctx context.Context, messages []Message, image []byte) (string, error) {
	oaiMessages := make([]openaiMessage, 0, len(messages))

	for i, msg := range messages {
		isLast := i == len(messages)-1

		if isLast && image != nil && msg.Role == RoleUser {
			// Build multimodal content for the last user message.
			parts := []openaiContentPart{
				{
					Type: "image_url",
					ImageURL: &openaiImageURL{
						URL:    "data:image/jpeg;base64," + base64.StdEncoding.EncodeToString(image),
						Detail: "high",
					},
				},
				{
					Type: "text",
					Text: msg.Content,
				},
			}
			partsJSON, _ := json.Marshal(parts)
			oaiMessages = append(oaiMessages, openaiMessage{
				Role:    msg.Role,
				Content: partsJSON,
			})
		} else {
			contentJSON, _ := json.Marshal(msg.Content)
			oaiMessages = append(oaiMessages, openaiMessage{
				Role:    msg.Role,
				Content: contentJSON,
			})
		}
	}

	reqBody := openaiRequest{
		Model:     o.model,
		Messages:  oaiMessages,
		MaxTokens: 1024,
	}

	body, err := json.Marshal(reqBody)
	if err != nil {
		return "", fmt.Errorf("marshal: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, "POST", "https://api.openai.com/v1/chat/completions", bytes.NewReader(body))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+o.apiKey)

	resp, err := o.httpClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("openai request: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("read response: %w", err)
	}

	var chatResp openaiResponse
	if err := json.Unmarshal(respBody, &chatResp); err != nil {
		return "", fmt.Errorf("unmarshal: %w", err)
	}

	if chatResp.Error != nil {
		return "", fmt.Errorf("openai error: %s", chatResp.Error.Message)
	}

	if len(chatResp.Choices) == 0 {
		return "", fmt.Errorf("no choices in response")
	}

	return chatResp.Choices[0].Message.Content, nil
}
