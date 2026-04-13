package router

import (
	"fmt"
	"runtime"

	"github.com/sharpdeveye/djinn/internal/telegram"
)

// RegisterCoreCommands registers the built-in commands that don't depend on automation/AI.
// Automation and AI commands are registered by their respective packages.
func RegisterCoreCommands(r *Router) {
	r.Register("start", handleStart, "Start the bot")
	r.Register("help", handleHelp, "Show help message")
	r.Register("status", handleStatus(r), "Show bot status")
	r.Register("ping", handlePing, "Check bot responsiveness")
}

func handleStart(ctx *Context) error {
	return ctx.Reply(telegram.WelcomeMessage("Djinn"))
}

func handleHelp(ctx *Context) error {
	return ctx.Reply(telegram.HelpMessage())
}

func handlePing(ctx *Context) error {
	return ctx.Reply("🏓 Pong!")
}

func handleStatus(r *Router) HandlerFunc {
	return func(ctx *Context) error {
		var memStats runtime.MemStats
		runtime.ReadMemStats(&memStats)

		fields := map[string]string{
			"Uptime":     FormatUptime(r.Uptime()),
			"OS":         runtime.GOOS + "/" + runtime.GOARCH,
			"Go":         runtime.Version(),
			"Goroutines": fmt.Sprintf("%d", runtime.NumGoroutine()),
			"Memory":     fmt.Sprintf("%.1f MB", float64(memStats.Alloc)/1024/1024),
		}

		return ctx.Reply(telegram.StatusMessage("Djinn Status", fields))
	}
}
