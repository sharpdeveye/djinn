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

// Ollama implements the Provider interface for local Ollama inference.
type Ollama struct {
	baseURL   string
	model     string
	visionModel string
	httpClient *http.Client
}

// ollamaChatRequest is the request body for Ollama's /api/chat endpoint.
type ollamaChatRequest struct {
	Model    string           `json:"model"`
	Messages []ollamaMessage  `json:"messages"`
	Stream   bool             `json:"stream"`
	Options  *ollamaOptions   `json:"options,omitempty"`
}

type ollamaMessage struct {
	Role    string   `json:"role"`
	Content string   `json:"content"`
	Images  []string `json:"images,omitempty"` // base64-encoded images
}

type ollamaOptions struct {
	Temperature float64 `json:"temperature,omitempty"`
	NumPredict  int     `json:"num_predict,omitempty"`
}

// ollamaChatResponse is the response from Ollama's /api/chat endpoint.
type ollamaChatResponse struct {
	Message      ollamaMessage `json:"message"`
	Done         bool          `json:"done"`
	TotalDuration int64        `json:"total_duration"`
}

// NewOllama creates a new Ollama provider.
func NewOllama(baseURL, model string) *Ollama {
	visionModel := model
	// Default to llava for vision if the model doesn't support it natively.
	if model == "llama3" || model == "mistral" || model == "codellama" {
		visionModel = "llava"
	}

	return &Ollama{
		baseURL:     baseURL,
		model:       model,
		visionModel: visionModel,
		httpClient: &http.Client{
			// No global timeout — we use per-request context deadlines instead.
			// Vision requests need 5+ minutes (model loading + image processing).
		},
	}
}

func (o *Ollama) Name() string {
	return "Ollama (" + o.model + ")"
}

func (o *Ollama) SupportsVision() bool {
	return true // Delegates to vision model
}

// Chat sends a text-only conversation to Ollama.
func (o *Ollama) Chat(ctx context.Context, messages []Message) (string, error) {
	// Text-only: 2 minute timeout.
	timeoutCtx, cancel := context.WithTimeout(ctx, 2*time.Minute)
	defer cancel()
	return o.chat(timeoutCtx, o.model, messages, nil)
}

// ChatWithVision sends a conversation with an image to Ollama.
func (o *Ollama) ChatWithVision(ctx context.Context, messages []Message, image []byte) (string, error) {
	// Vision: 5 minute timeout (model loading + image analysis is heavy).
	timeoutCtx, cancel := context.WithTimeout(ctx, 5*time.Minute)
	defer cancel()
	return o.chat(timeoutCtx, o.visionModel, messages, image)
}

func (o *Ollama) chat(ctx context.Context, model string, messages []Message, image []byte) (string, error) {
	ollamaMessages := make([]ollamaMessage, 0, len(messages))

	for _, msg := range messages {
		om := ollamaMessage{
			Role:    msg.Role,
			Content: msg.Content,
		}
		ollamaMessages = append(ollamaMessages, om)
	}

	// Attach image to the last user message if provided.
	if image != nil && len(ollamaMessages) > 0 {
		last := &ollamaMessages[len(ollamaMessages)-1]
		encoded := base64.StdEncoding.EncodeToString(image)
		last.Images = []string{encoded}
	}

	reqBody := ollamaChatRequest{
		Model:    model,
		Messages: ollamaMessages,
		Stream:   false,
		Options: &ollamaOptions{
			Temperature: 0.3, // Low temperature for precise actions
			NumPredict:  1024,
		},
	}

	body, err := json.Marshal(reqBody)
	if err != nil {
		return "", fmt.Errorf("marshal request: %w", err)
	}

	url := o.baseURL + "/api/chat"
	req, err := http.NewRequestWithContext(ctx, "POST", url, bytes.NewReader(body))
	if err != nil {
		return "", fmt.Errorf("create request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := o.httpClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("ollama request: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("read response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("ollama error %d: %s", resp.StatusCode, string(respBody))
	}

	var chatResp ollamaChatResponse
	if err := json.Unmarshal(respBody, &chatResp); err != nil {
		return "", fmt.Errorf("unmarshal response: %w", err)
	}

	return chatResp.Message.Content, nil
}

// Ping checks if Ollama is reachable.
func (o *Ollama) Ping() error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, "GET", o.baseURL+"/api/tags", nil)
	if err != nil {
		return err
	}

	resp, err := o.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("ollama unreachable at %s: %w", o.baseURL, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("ollama returned status %d", resp.StatusCode)
	}
	return nil
}
