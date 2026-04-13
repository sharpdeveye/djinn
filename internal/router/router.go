// Package router dispatches Telegram commands to handler functions.
package router

import (
	"fmt"
	"log"
	"time"

	"github.com/sharpdeveye/djinn/internal/security"
	"github.com/sharpdeveye/djinn/internal/telegram"
)

// HandlerFunc processes a command with parsed arguments.
type HandlerFunc func(ctx *Context) error

// Context carries all information needed to handle a command.
type Context struct {
	Message  *telegram.Message
	Command  string
	Args     []string
	RawArgs  string
	Client   *telegram.Client
	ChatID   int64
	UserID   int64
	Username string
}

// Reply sends a text reply to the user.
func (ctx *Context) Reply(text string) error {
	_, err := ctx.Client.SendMessage(ctx.ChatID, text, "Markdown")
	return err
}

// ReplyHTML sends an HTML-formatted reply.
func (ctx *Context) ReplyHTML(text string) error {
	_, err := ctx.Client.SendMessage(ctx.ChatID, text, "HTML")
	return err
}

// ReplyPhoto sends a photo reply.
func (ctx *Context) ReplyPhoto(photo []byte, caption string) error {
	_, err := ctx.Client.SendPhoto(ctx.ChatID, photo, caption)
	return err
}

// ReplyDocument sends a document reply.
func (ctx *Context) ReplyDocument(data []byte, filename, caption string) error {
	_, err := ctx.Client.SendDocument(ctx.ChatID, data, filename, caption)
	return err
}

// SendTyping shows the "typing..." indicator.
func (ctx *Context) SendTyping() {
	_ = ctx.Client.SendChatAction(ctx.ChatID, "typing")
}

// SendUploadPhoto shows the "uploading photo..." indicator.
func (ctx *Context) SendUploadPhoto() {
	_ = ctx.Client.SendChatAction(ctx.ChatID, "upload_photo")
}

// route holds a registered command and its handler.
type route struct {
	command     string
	handler     HandlerFunc
	description string
}

// Router dispatches incoming messages to registered command handlers.
type Router struct {
	client      *telegram.Client
	whitelist   *security.Whitelist
	rateLimiter *security.RateLimiter
	audit       *security.AuditLogger
	routes      map[string]route
	fallback    HandlerFunc
	startTime   time.Time
}

// New creates a new Router wired to the given dependencies.
func New(
	client *telegram.Client,
	whitelist *security.Whitelist,
	rateLimiter *security.RateLimiter,
	audit *security.AuditLogger,
) *Router {
	return &Router{
		client:      client,
		whitelist:   whitelist,
		rateLimiter: rateLimiter,
		audit:       audit,
		routes:      make(map[string]route),
		startTime:   time.Now(),
	}
}

// Register adds a command handler.
func (r *Router) Register(command string, handler HandlerFunc, description string) {
	r.routes[command] = route{
		command:     command,
		handler:     handler,
		description: description,
	}
}

// SetFallback sets the handler for unrecognized commands / plain text.
func (r *Router) SetFallback(handler HandlerFunc) {
	r.fallback = handler
}

// Handle processes an incoming Telegram update through the security pipeline and dispatches it.
func (r *Router) Handle(update telegram.Update) {
	msg := update.Message
	if msg == nil || msg.From == nil {
		return
	}

	userID := msg.From.ID
	chatID := msg.Chat.ID
	username := msg.From.Username

	// --- Security: Whitelist check ---
	if !r.whitelist.IsAllowed(userID) {
		log.Printf("[router] Rejected message from unauthorized user %d (@%s)", userID, username)
		_, _ = r.client.SendMessage(chatID, "⛔ Access denied. You are not authorized.", "")
		return
	}

	// --- Security: Rate limit check ---
	if !r.rateLimiter.Allow(userID) {
		log.Printf("[router] Rate limited user %d (@%s)", userID, username)
		_, _ = r.client.SendMessage(chatID, "⏳ Rate limit exceeded. Please wait.", "")
		return
	}

	// Parse command and args.
	command, args, rawArgs := ParseCommand(msg.Text)

	ctx := &Context{
		Message:  msg,
		Command:  command,
		Args:     args,
		RawArgs:  rawArgs,
		Client:   r.client,
		ChatID:   chatID,
		UserID:   userID,
		Username: username,
	}

	start := time.Now()
	var result string

	// Dispatch to handler.
	if command != "" {
		if rt, ok := r.routes[command]; ok {
			log.Printf("[router] %d (@%s) → /%s %s", userID, username, command, rawArgs)
			if err := rt.handler(ctx); err != nil {
				result = "error: " + err.Error()
				_ = ctx.Reply(telegram.ErrorMessage(err))
			} else {
				result = "ok"
			}
		} else {
			result = "unknown_command"
			_ = ctx.Reply(fmt.Sprintf("❓ Unknown command: /%s\n\nUse /help for available commands.", command))
		}
	} else if r.fallback != nil {
		// Non-command text (could be natural language for AI).
		log.Printf("[router] %d (@%s) → (text) %s", userID, username, truncate(msg.Text, 50))
		if err := r.fallback(ctx); err != nil {
			result = "error: " + err.Error()
			_ = ctx.Reply(telegram.ErrorMessage(err))
		} else {
			result = "ok"
		}
	}

	// --- Security: Audit log ---
	r.audit.Log(security.AuditEntry{
		Timestamp: time.Now(),
		UserID:    userID,
		Username:  username,
		Command:   command,
		Args:      rawArgs,
		Result:    result,
		Duration:  time.Since(start),
	})
}

// Uptime returns how long the router has been running.
func (r *Router) Uptime() time.Duration {
	return time.Since(r.startTime)
}

func truncate(s string, max int) string {
	if len(s) <= max {
		return s
	}
	return s[:max] + "..."
}

// formatUptime formats a duration as a human-readable string.
func FormatUptime(d time.Duration) string {
	days := int(d.Hours() / 24)
	hours := int(d.Hours()) % 24
	minutes := int(d.Minutes()) % 60

	if days > 0 {
		return fmt.Sprintf("%dd %dh %dm", days, hours, minutes)
	}
	if hours > 0 {
		return fmt.Sprintf("%dh %dm", hours, minutes)
	}
	return fmt.Sprintf("%dm", minutes)
}
