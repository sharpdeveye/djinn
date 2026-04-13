package router

import (
	"fmt"
	"time"

	"github.com/sharpdeveye/djinn/internal/ide"
	"github.com/sharpdeveye/djinn/internal/telegram"
)

// RegisterIDECommands registers IDE interaction commands.
func RegisterIDECommands(r *Router) {
	r.Register("ide", handleIDE, "Control AI IDEs")
	r.Register("ides", handleListIDEs, "List detected IDEs")
}

func handleListIDEs(ctx *Context) error {
	ctx.SendTyping()
	results := ide.DetectAll()
	return ctx.Reply(ide.FormatDetectionResults(results))
}

func handleIDE(ctx *Context) error {
	if len(ctx.Args) == 0 {
		// No args: show detected IDEs.
		return handleListIDEs(ctx)
	}

	ideName := ctx.Args[0]

	// Special commands.
	if ideName == "screenshot" || ideName == "ss" {
		return handleIDEScreenshot(ctx)
	}

	if len(ctx.Args) < 2 {
		return ctx.Reply("⚠️ Usage: /ide <name> <message>\n\n" +
			"Examples:\n" +
			"• `/ide ag fix the login bug`\n" +
			"• `/ide vscode add tests for auth`\n" +
			"• `/ide claude refactor the API`\n" +
			"• `/ide screenshot` — capture screen")
	}

	// Find the IDE.
	target, err := ide.FindByName(ideName)
	if err != nil {
		return ctx.Reply("❌ " + err.Error())
	}

	// Check if running.
	if !target.IsRunning() {
		return ctx.Reply(fmt.Sprintf("⚠️ %s does not appear to be running.\nPlease open it first.", target.Name()))
	}

	// Build the message from remaining args.
	message := ""
	for i := 1; i < len(ctx.Args); i++ {
		if i > 1 {
			message += " "
		}
		message += ctx.Args[i]
	}
	// Use raw args for better fidelity (preserves quoted strings).
	if len(ctx.RawArgs) > len(ideName)+1 {
		message = ctx.RawArgs[len(ideName)+1:]
	}

	ctx.SendTyping()
	_, _ = ctx.Client.SendMessage(ctx.ChatID,
		fmt.Sprintf("🧞 Sending to %s:\n%s", telegram.Bold(target.Name()), telegram.Italic(message)),
		"Markdown")

	// Step 1: Send the message.
	if err := target.SendMessage(message); err != nil {
		return fmt.Errorf("send to %s: %w", target.Name(), err)
	}

	// Step 2: Wait for response.
	_, _ = ctx.Client.SendMessage(ctx.ChatID,
		"⏳ Waiting for "+target.Name()+" to respond...",
		"Markdown")

	// Give the IDE time to process, then capture.
	time.Sleep(5 * time.Second)

	// Step 3: Capture response (screenshot for now).
	ctx.SendUploadPhoto()
	screenshot, err := target.CaptureResponse()
	if err != nil {
		return fmt.Errorf("capture response: %w", err)
	}

	return ctx.ReplyPhoto(screenshot, fmt.Sprintf("📸 %s response", target.Name()))
}

func handleIDEScreenshot(ctx *Context) error {
	ctx.SendUploadPhoto()
	// Just take a regular screenshot to see IDE state.
	data, err := screenshot()
	if err != nil {
		return err
	}
	return ctx.ReplyPhoto(data, "📸 Current screen")
}

// screenshot is a helper to avoid import cycles.
func screenshot() ([]byte, error) {
	return ide.DetectAll()[0].IDE.CaptureResponse()
}
