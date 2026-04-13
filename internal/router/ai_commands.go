package router

import (
	"context"
	"sync"

	"github.com/sharpdeveye/djinn/internal/ai"
	"github.com/sharpdeveye/djinn/internal/telegram"
)

// agentTracker tracks running agent sessions per user so they can be cancelled.
type agentTracker struct {
	mu      sync.Mutex
	cancels map[int64]context.CancelFunc // userID → cancel function
}

var tracker = &agentTracker{
	cancels: make(map[int64]context.CancelFunc),
}

func (t *agentTracker) Start(userID int64) (context.Context, context.CancelFunc) {
	t.mu.Lock()
	defer t.mu.Unlock()

	// Cancel any existing agent for this user.
	if cancel, ok := t.cancels[userID]; ok {
		cancel()
	}

	ctx, cancel := context.WithCancel(context.Background())
	t.cancels[userID] = cancel
	return ctx, cancel
}

func (t *agentTracker) Stop(userID int64) bool {
	t.mu.Lock()
	defer t.mu.Unlock()

	if cancel, ok := t.cancels[userID]; ok {
		cancel()
		delete(t.cancels, userID)
		return true
	}
	return false
}

func (t *agentTracker) Cleanup(userID int64) {
	t.mu.Lock()
	defer t.mu.Unlock()
	delete(t.cancels, userID)
}

func (t *agentTracker) IsRunning(userID int64) bool {
	t.mu.Lock()
	defer t.mu.Unlock()
	_, ok := t.cancels[userID]
	return ok
}

// RegisterAICommands registers AI-related commands.
func RegisterAICommands(r *Router, provider ai.Provider, agent *ai.Agent, memory *ai.Memory) {
	r.Register("agent", handleAgent(agent), "AI agent mode")
	r.Register("stop", handleStop, "Stop running agent")
	r.Register("ask", handleAsk(provider, memory), "Ask AI a question")
	r.Register("clear", handleClear(memory), "Clear conversation history")

	// Set fallback to AI chat for plain text messages.
	r.SetFallback(handleFallbackAI(provider, memory))
}

func handleAgent(agent *ai.Agent) HandlerFunc {
	return func(ctx *Context) error {
		if ctx.RawArgs == "" {
			return ctx.Reply("⚠️ Usage: /agent <task description>\n\n" +
				"Example: /agent open Safari and search for Go programming\n" +
				"Use /stop to cancel a running agent.")
		}

		if tracker.IsRunning(ctx.UserID) {
			return ctx.Reply("⚠️ An agent is already running. Use /stop first.")
		}

		ctx.SendTyping()

		// Create cancellable context.
		agentCtx, cancel := tracker.Start(ctx.UserID)

		// Run agent in background so /stop can be received.
		go func() {
			defer cancel()
			defer tracker.Cleanup(ctx.UserID)

			err := agent.Execute(agentCtx, ctx.ChatID, ctx.RawArgs)
			if err != nil {
				if agentCtx.Err() == context.Canceled {
					_, _ = ctx.Client.SendMessage(ctx.ChatID,
						"🛑 Agent stopped by user.", "Markdown")
				} else {
					_, _ = ctx.Client.SendMessage(ctx.ChatID,
						"❌ Agent error: "+err.Error(), "Markdown")
				}
			}
		}()

		return nil
	}
}

var handleStop HandlerFunc = func(ctx *Context) error {
	if tracker.Stop(ctx.UserID) {
		return ctx.Reply("🛑 Agent stopped.")
	}
	return ctx.Reply("ℹ️ No agent is currently running.")
}

func handleAsk(provider ai.Provider, memory *ai.Memory) HandlerFunc {
	return func(ctx *Context) error {
		if ctx.RawArgs == "" {
			return ctx.Reply("⚠️ Usage: /ask <question>")
		}

		ctx.SendTyping()

		// Build messages from memory.
		messages := memory.Get(ctx.UserID)
		if len(messages) == 0 {
			messages = []ai.Message{
				{Role: ai.RoleSystem, Content: "You are Djinn, a helpful AI assistant. Be concise."},
			}
		}
		messages = append(messages, ai.Message{Role: ai.RoleUser, Content: ctx.RawArgs})

		response, err := provider.Chat(context.Background(), messages)
		if err != nil {
			return err
		}

		// Save to memory.
		memory.Add(ctx.UserID, ai.Message{Role: ai.RoleUser, Content: ctx.RawArgs})
		memory.Add(ctx.UserID, ai.Message{Role: ai.RoleAssistant, Content: response})

		return ctx.Reply(telegram.TruncateText(response, 4000))
	}
}

func handleClear(memory *ai.Memory) HandlerFunc {
	return func(ctx *Context) error {
		memory.Clear(ctx.UserID)
		return ctx.Reply(telegram.SuccessMessage("Conversation history cleared."))
	}
}

func handleFallbackAI(provider ai.Provider, memory *ai.Memory) HandlerFunc {
	return func(ctx *Context) error {
		if ctx.Message.Text == "" {
			return nil
		}

		ctx.SendTyping()

		messages := memory.Get(ctx.UserID)
		if len(messages) == 0 {
			messages = []ai.Message{
				{Role: ai.RoleSystem, Content: "You are Djinn (جن), a helpful AI assistant controlling a Mac. Be concise and helpful."},
			}
		}
		messages = append(messages, ai.Message{Role: ai.RoleUser, Content: ctx.Message.Text})

		response, err := provider.Chat(context.Background(), messages)
		if err != nil {
			return ctx.Reply("🧞 AI is unavailable: " + err.Error() + "\n\nUse /help for commands.")
		}

		memory.Add(ctx.UserID, ai.Message{Role: ai.RoleUser, Content: ctx.Message.Text})
		memory.Add(ctx.UserID, ai.Message{Role: ai.RoleAssistant, Content: response})

		return ctx.Reply(telegram.TruncateText(response, 4000))
	}
}
