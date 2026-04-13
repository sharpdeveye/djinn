package ai

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/sharpdeveye/djinn/internal/automation"
	"github.com/sharpdeveye/djinn/internal/telegram"
)

// Agent runs an autonomous vision-action loop.
type Agent struct {
	provider      Provider
	client        *telegram.Client
	maxIterations int
}

// NewAgent creates a new autonomous agent.
func NewAgent(provider Provider, client *telegram.Client, maxIterations int) *Agent {
	return &Agent{
		provider:      provider,
		client:        client,
		maxIterations: maxIterations,
	}
}

// Execute runs the agent loop for a given task.
// It sends progress updates to the user via Telegram.
func (a *Agent) Execute(ctx context.Context, chatID int64, task string) error {
	log.Printf("[agent] Starting task: %s", task)

	// Build initial conversation.
	messages := []Message{
		{Role: RoleSystem, Content: SystemPrompt},
		{Role: RoleUser, Content: "Goal: " + task},
	}

	// Send initial status.
	_, _ = a.client.SendMessage(chatID,
		telegram.Bold("🧞 Agent activated")+"\n"+
			"Goal: "+telegram.Italic(task)+"\n\n"+
			telegram.ProgressMessage(0, a.maxIterations, "Starting..."),
		"Markdown")

	for i := 1; i <= a.maxIterations; i++ {
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
		}

		// Step 1: Take screenshot.
		_, _ = a.client.SendMessage(chatID,
			fmt.Sprintf("📸 Step %d/%d — Capturing screen...", i, a.maxIterations),
			"Markdown")
		screenshot, err := automation.ScreenshotForAI()
		if err != nil {
			_, _ = a.client.SendMessage(chatID,
				"⚠️ Screenshot failed: "+err.Error()+"\n\n"+
					"Grant Screen Recording permission:\n"+
					"System Settings → Privacy & Security → Screen Recording → add Terminal",
				"Markdown")
			return fmt.Errorf("screenshot at iteration %d: %w", i, err)
		}

		// Step 2: Send screenshot + context to AI.
		_, _ = a.client.SendMessage(chatID,
			fmt.Sprintf("🧠 Step %d/%d — AI is analyzing the screen (this may take 1-3 min)...", i, a.maxIterations),
			"Markdown")

		messages = append(messages, Message{
			Role:    RoleUser,
			Content: fmt.Sprintf("[Screenshot %d/%d] What action should I take next to achieve the goal?", i, a.maxIterations),
		})

		response, err := a.provider.ChatWithVision(ctx, messages, screenshot)
		if err != nil {
			_, _ = a.client.SendMessage(chatID,
				"⚠️ AI request failed: "+err.Error()+"\nRetry with /agent",
				"Markdown")
			return fmt.Errorf("AI at iteration %d: %w", i, err)
		}

		// Step 3: Parse the AI's response into an action.
		action, err := parseAction(response)
		if err != nil {
			// AI might have responded with just text. Add it as context and retry.
			messages = append(messages, Message{Role: RoleAssistant, Content: response})
			log.Printf("[agent] Iteration %d: Could not parse action, AI said: %s", i, truncateLog(response, 100))

			// Send the text response to the user.
			_, _ = a.client.SendMessage(chatID,
				fmt.Sprintf("🧞 _Step %d:_ %s", i, telegram.TruncateText(response, 300)),
				"Markdown")
			continue
		}

		// Step 4: Check if done.
		if action.Type == "done" {
			_, _ = a.client.SendMessage(chatID,
				telegram.Bold("✅ Task completed!")+"\n"+
					telegram.Italic(action.Reason),
				"Markdown")
			log.Printf("[agent] Task completed at iteration %d: %s", i, action.Reason)
			return nil
		}

		// Step 5: Execute the action.
		log.Printf("[agent] Iteration %d: %s (%s)", i, action.Type, action.Reason)
		_, _ = a.client.SendMessage(chatID,
			telegram.ProgressMessage(i, a.maxIterations, action.Reason),
			"Markdown")

		if err := executeAgentAction(action); err != nil {
			errMsg := fmt.Sprintf("Action failed: %v", err)
			messages = append(messages, Message{Role: RoleAssistant, Content: response})
			messages = append(messages, Message{Role: RoleUser, Content: errMsg})
			log.Printf("[agent] Action failed at iteration %d: %v", i, err)
			continue
		}

		messages = append(messages, Message{Role: RoleAssistant, Content: response})

		// Wait for UI to settle.
		time.Sleep(500 * time.Millisecond)
	}

	return fmt.Errorf("max iterations (%d) reached without completing the task", a.maxIterations)
}

// parseAction extracts a JSON action from the AI's response.
func parseAction(response string) (*AgentAction, error) {
	// Try to find JSON in the response.
	response = strings.TrimSpace(response)

	// Try direct parse first.
	var action AgentAction
	if err := json.Unmarshal([]byte(response), &action); err == nil && action.Type != "" {
		return &action, nil
	}

	// Look for JSON block in markdown.
	if start := strings.Index(response, "```json"); start >= 0 {
		start += 7
		if end := strings.Index(response[start:], "```"); end >= 0 {
			jsonStr := strings.TrimSpace(response[start : start+end])
			if err := json.Unmarshal([]byte(jsonStr), &action); err == nil && action.Type != "" {
				return &action, nil
			}
		}
	}

	// Look for any JSON object.
	if start := strings.Index(response, "{"); start >= 0 {
		if end := strings.LastIndex(response, "}"); end > start {
			jsonStr := response[start : end+1]
			if err := json.Unmarshal([]byte(jsonStr), &action); err == nil && action.Type != "" {
				return &action, nil
			}
		}
	}

	return nil, fmt.Errorf("no valid action JSON found in response")
}

// executeAgentAction performs the action requested by the AI.
func executeAgentAction(action *AgentAction) error {
	switch action.Type {
	case "click":
		return automation.Click(action.X, action.Y)
	case "doubleclick":
		return automation.DoubleClick(action.X, action.Y)
	case "rightclick":
		return automation.RightClick(action.X, action.Y)
	case "type":
		return automation.TypeText(action.Text)
	case "key":
		return automation.KeyPress(action.Key)
	case "hotkey":
		// Parse "command+c" format.
		parts := strings.Split(action.Text, "+")
		if len(parts) < 2 {
			return fmt.Errorf("invalid hotkey format: %s", action.Text)
		}
		return automation.HotKey(parts[:len(parts)-1], parts[len(parts)-1])
	case "scroll":
		// Scroll is handled as a series of arrow key presses.
		key := "down"
		count := action.Y
		if count < 0 {
			key = "up"
			count = -count
		}
		for j := 0; j < count; j++ {
			if err := automation.KeyPress(key); err != nil {
				return err
			}
		}
		return nil
	case "wait":
		time.Sleep(2 * time.Second)
		return nil
	case "screenshot":
		// No-op: the loop will take a screenshot on the next iteration.
		return nil
	default:
		return fmt.Errorf("unknown action type: %s", action.Type)
	}
}

func truncateLog(s string, max int) string {
	if len(s) <= max {
		return s
	}
	return s[:max] + "..."
}
