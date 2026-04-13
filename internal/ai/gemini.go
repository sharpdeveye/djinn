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

// Gemini implements the Provider interface for Google's Gemini API.
type Gemini struct {
	apiKey     string
	model      string
	httpClient *http.Client
}

type geminiRequest struct {
	Contents         []geminiContent         `json:"contents"`
	SystemInstruction *geminiContent          `json:"systemInstruction,omitempty"`
	GenerationConfig *geminiGenerationConfig  `json:"generationConfig,omitempty"`
}

type geminiContent struct {
	Role  string       `json:"role,omitempty"`
	Parts []geminiPart `json:"parts"`
}

type geminiPart struct {
	Text       string      `json:"text,omitempty"`
	InlineData *geminiBlob `json:"inlineData,omitempty"`
}

type geminiBlob struct {
	MimeType string `json:"mimeType"`
	Data     string `json:"data"`
}

type geminiGenerationConfig struct {
	Temperature     float64 `json:"temperature"`
	MaxOutputTokens int     `json:"maxOutputTokens"`
}

type geminiResponse struct {
	Candidates []geminiCandidate `json:"candidates"`
	Error      *geminiError      `json:"error,omitempty"`
}

type geminiCandidate struct {
	Content geminiContent `json:"content"`
}

type geminiError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

// NewGemini creates a new Gemini provider.
func NewGemini(apiKey string) *Gemini {
	return &Gemini{
		apiKey: apiKey,
		model:  "gemini-2.5-flash",
		httpClient: &http.Client{
			Timeout: 120 * time.Second,
		},
	}
}

func (g *Gemini) Name() string        { return "Gemini" }
func (g *Gemini) SupportsVision() bool { return true }

func (g *Gemini) Chat(ctx context.Context, messages []Message) (string, error) {
	return g.send(ctx, messages, nil)
}

func (g *Gemini) ChatWithVision(ctx context.Context, messages []Message, image []byte) (string, error) {
	return g.send(ctx, messages, image)
}

func (g *Gemini) send(ctx context.Context, messages []Message, image []byte) (string, error) {
	var systemInstruction *geminiContent
	contents := make([]geminiContent, 0, len(messages))

	for _, msg := range messages {
		if msg.Role == RoleSystem {
			systemInstruction = &geminiContent{
				Parts: []geminiPart{{Text: msg.Content}},
			}
			continue
		}

		role := msg.Role
		if role == RoleAssistant {
			role = "model"
		}

		parts := []geminiPart{{Text: msg.Content}}
		contents = append(contents, geminiContent{
			Role:  role,
			Parts: parts,
		})
	}

	// Attach image to the last user message.
	if image != nil && len(contents) > 0 {
		last := &contents[len(contents)-1]
		imgPart := geminiPart{
			InlineData: &geminiBlob{
				MimeType: "image/jpeg",
				Data:     base64.StdEncoding.EncodeToString(image),
			},
		}
		// Image part before text part.
		last.Parts = append([]geminiPart{imgPart}, last.Parts...)
	}

	reqBody := geminiRequest{
		Contents:         contents,
		SystemInstruction: systemInstruction,
		GenerationConfig: &geminiGenerationConfig{
			Temperature:     0.3,
			MaxOutputTokens: 1024,
		},
	}

	body, err := json.Marshal(reqBody)
	if err != nil {
		return "", fmt.Errorf("marshal: %w", err)
	}

	url := fmt.Sprintf("https://generativelanguage.googleapis.com/v1beta/models/%s:generateContent?key=%s",
		g.model, g.apiKey)

	req, err := http.NewRequestWithContext(ctx, "POST", url, bytes.NewReader(body))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := g.httpClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("gemini request: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("read response: %w", err)
	}

	var chatResp geminiResponse
	if err := json.Unmarshal(respBody, &chatResp); err != nil {
		return "", fmt.Errorf("unmarshal: %w", err)
	}

	if chatResp.Error != nil {
		return "", fmt.Errorf("gemini error %d: %s", chatResp.Error.Code, chatResp.Error.Message)
	}

	if len(chatResp.Candidates) == 0 {
		return "", fmt.Errorf("no candidates in response")
	}

	for _, part := range chatResp.Candidates[0].Content.Parts {
		if part.Text != "" {
			return part.Text, nil
		}
	}

	return "", fmt.Errorf("no text in response")
}
