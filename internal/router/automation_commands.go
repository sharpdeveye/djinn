package router

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/sharpdeveye/djinn/internal/automation"
	"github.com/sharpdeveye/djinn/internal/security"
	"github.com/sharpdeveye/djinn/internal/telegram"
)

// RegisterAutomationCommands registers all macOS automation commands.
func RegisterAutomationCommands(r *Router, shell *automation.ShellExecutor, recorder *automation.Recorder) {
	// Screen
	r.Register("screenshot", handleScreenshot, "Capture full screen")
	r.Register("screenregion", handleScreenRegion, "Capture screen region")

	// Input
	r.Register("click", handleClick, "Left click at x y")
	r.Register("doubleclick", handleDoubleClick, "Double click at x y")
	r.Register("rightclick", handleRightClick, "Right click at x y")
	r.Register("type", handleType, "Type text")
	r.Register("key", handleKey, "Press a key")
	r.Register("hotkey", handleHotKey, "Press a key combo")

	// Windows
	r.Register("windows", handleWindows, "List visible windows")
	r.Register("focus", handleFocus, "Focus an application")

	// Shell
	r.Register("shell", handleShell(shell), "Run a shell command")
	r.Register("clipboard", handleGetClipboard, "Get clipboard text")
	r.Register("paste", handleSetClipboard, "Set clipboard text")

	// System
	r.Register("volume", handleVolume, "Get/set volume")
	r.Register("battery", handleBattery, "Get battery level")
	r.Register("lock", handleLock, "Lock the screen")
	r.Register("sysinfo", handleSysInfo, "System information")
	r.Register("open", handleOpen, "Open a URL")
	r.Register("notify", handleNotify, "Send notification")

	// Recording
	r.Register("record", handleRecord(recorder), "Start/stop recording")
	r.Register("replay", handleReplay(recorder), "Replay a recording")

	// Audit
	r.Register("audit", handleAudit(r), "View recent audit log")
}

func handleScreenshot(ctx *Context) error {
	ctx.SendUploadPhoto()
	data, err := automation.Screenshot()
	if err != nil {
		return err
	}
	return ctx.ReplyPhoto(data, "📸 Screenshot")
}

func handleScreenRegion(ctx *Context) error {
	if !RequireArgs(ctx, 4, "/screenregion x y width height") {
		return nil
	}
	x, _ := strconv.Atoi(ctx.Args[0])
	y, _ := strconv.Atoi(ctx.Args[1])
	w, _ := strconv.Atoi(ctx.Args[2])
	h, _ := strconv.Atoi(ctx.Args[3])

	ctx.SendUploadPhoto()
	data, err := automation.ScreenshotRegion(x, y, w, h)
	if err != nil {
		return err
	}
	return ctx.ReplyPhoto(data, fmt.Sprintf("📸 Region %dx%d at (%d,%d)", w, h, x, y))
}

func handleClick(ctx *Context) error {
	if !RequireArgs(ctx, 2, "/click x y") {
		return nil
	}
	x, _ := strconv.Atoi(ctx.Args[0])
	y, _ := strconv.Atoi(ctx.Args[1])
	if err := automation.Click(x, y); err != nil {
		return err
	}
	return ctx.Reply(telegram.SuccessMessage(fmt.Sprintf("Clicked at (%d, %d)", x, y)))
}

func handleDoubleClick(ctx *Context) error {
	if !RequireArgs(ctx, 2, "/doubleclick x y") {
		return nil
	}
	x, _ := strconv.Atoi(ctx.Args[0])
	y, _ := strconv.Atoi(ctx.Args[1])
	if err := automation.DoubleClick(x, y); err != nil {
		return err
	}
	return ctx.Reply(telegram.SuccessMessage(fmt.Sprintf("Double-clicked at (%d, %d)", x, y)))
}

func handleRightClick(ctx *Context) error {
	if !RequireArgs(ctx, 2, "/rightclick x y") {
		return nil
	}
	x, _ := strconv.Atoi(ctx.Args[0])
	y, _ := strconv.Atoi(ctx.Args[1])
	if err := automation.RightClick(x, y); err != nil {
		return err
	}
	return ctx.Reply(telegram.SuccessMessage(fmt.Sprintf("Right-clicked at (%d, %d)", x, y)))
}

func handleType(ctx *Context) error {
	if ctx.RawArgs == "" {
		return ctx.Reply("⚠️ Usage: /type text to type")
	}
	if err := automation.TypeText(ctx.RawArgs); err != nil {
		return err
	}
	return ctx.Reply(telegram.SuccessMessage("Typed: " + telegram.Code(ctx.RawArgs)))
}

func handleKey(ctx *Context) error {
	if !RequireArgs(ctx, 1, "/key keyname (e.g., return, escape, tab)") {
		return nil
	}
	if err := automation.KeyPress(ctx.Args[0]); err != nil {
		return err
	}
	return ctx.Reply(telegram.SuccessMessage("Pressed: " + telegram.Code(ctx.Args[0])))
}

func handleHotKey(ctx *Context) error {
	if !RequireArgs(ctx, 2, "/hotkey modifier key (e.g., /hotkey command c)") {
		return nil
	}
	modifiers := ctx.Args[:len(ctx.Args)-1]
	key := ctx.Args[len(ctx.Args)-1]
	if err := automation.HotKey(modifiers, key); err != nil {
		return err
	}
	combo := strings.Join(modifiers, "+") + "+" + key
	return ctx.Reply(telegram.SuccessMessage("Hotkey: " + telegram.Code(combo)))
}

func handleWindows(ctx *Context) error {
	ctx.SendTyping()
	windows, err := automation.ListWindows()
	if err != nil {
		return err
	}
	return ctx.Reply(automation.FormatWindowList(windows))
}

func handleFocus(ctx *Context) error {
	if ctx.RawArgs == "" {
		return ctx.Reply("⚠️ Usage: /focus AppName")
	}
	if err := automation.FocusWindow(ctx.RawArgs); err != nil {
		return err
	}
	return ctx.Reply(telegram.SuccessMessage("Focused: " + telegram.Code(ctx.RawArgs)))
}

func handleShell(shell *automation.ShellExecutor) HandlerFunc {
	return func(ctx *Context) error {
		if ctx.RawArgs == "" {
			return ctx.Reply("⚠️ Usage: /shell command")
		}
		ctx.SendTyping()
		output, err := shell.Execute(ctx.RawArgs)
		if err != nil {
			return err
		}
		return ctx.Reply(telegram.CodeBlock(output))
	}
}

func handleGetClipboard(ctx *Context) error {
	text, err := automation.GetClipboard()
	if err != nil {
		return err
	}
	if text == "" {
		return ctx.Reply("📋 Clipboard is empty")
	}
	return ctx.Reply("📋 *Clipboard:*\n" + telegram.CodeBlock(telegram.TruncateText(text, 3900)))
}

func handleSetClipboard(ctx *Context) error {
	if ctx.RawArgs == "" {
		return ctx.Reply("⚠️ Usage: /paste text to copy to clipboard")
	}
	if err := automation.SetClipboard(ctx.RawArgs); err != nil {
		return err
	}
	return ctx.Reply(telegram.SuccessMessage("Copied to clipboard"))
}

func handleVolume(ctx *Context) error {
	if len(ctx.Args) == 0 {
		vol, err := automation.GetVolume()
		if err != nil {
			return err
		}
		return ctx.Reply(fmt.Sprintf("🔊 Volume: %d%%", vol))
	}
	level, err := strconv.Atoi(ctx.Args[0])
	if err != nil {
		return ctx.Reply("⚠️ Usage: /volume 50 (0-100)")
	}
	if err := automation.SetVolume(level); err != nil {
		return err
	}
	return ctx.Reply(telegram.SuccessMessage(fmt.Sprintf("Volume set to %d%%", level)))
}

func handleBattery(ctx *Context) error {
	level, err := automation.GetBatteryLevel()
	if err != nil {
		return err
	}
	icon := "🔋"
	if level < 20 {
		icon = "🪫"
	}
	return ctx.Reply(fmt.Sprintf("%s Battery: %d%%", icon, level))
}

func handleLock(ctx *Context) error {
	if err := automation.LockScreen(); err != nil {
		return err
	}
	return ctx.Reply(telegram.SuccessMessage("Screen locked"))
}

func handleSysInfo(ctx *Context) error {
	return ctx.Reply(automation.SystemInfo())
}

func handleOpen(ctx *Context) error {
	if ctx.RawArgs == "" {
		return ctx.Reply("⚠️ Usage: /open https://example.com")
	}
	if err := automation.OpenURL(ctx.RawArgs); err != nil {
		return err
	}
	return ctx.Reply(telegram.SuccessMessage("Opened: " + ctx.RawArgs))
}

func handleNotify(ctx *Context) error {
	if ctx.RawArgs == "" {
		return ctx.Reply("⚠️ Usage: /notify message")
	}
	if err := automation.Notify("Djinn 🧞", ctx.RawArgs); err != nil {
		return err
	}
	return ctx.Reply(telegram.SuccessMessage("Notification sent"))
}

func handleRecord(rec *automation.Recorder) HandlerFunc {
	return func(ctx *Context) error {
		if rec.IsRecording() {
			session, err := rec.Stop()
			if err != nil {
				return err
			}
			return ctx.Reply(telegram.SuccessMessage(
				fmt.Sprintf("Recording stopped: %s (%d actions)", session.Name, len(session.Actions)),
			))
		}
		name := "session"
		if len(ctx.Args) > 0 {
			name = ctx.Args[0]
		}
		if err := rec.Start(name); err != nil {
			return err
		}
		return ctx.Reply("🔴 Recording started: " + telegram.Code(name) + "\nUse /record again to stop.")
	}
}

func handleReplay(rec *automation.Recorder) HandlerFunc {
	return func(ctx *Context) error {
		// For now, replay is a placeholder until we add session persistence.
		return ctx.Reply("⚠️ Session replay requires a saved session. (Coming soon)")
	}
}

func handleAudit(r *Router) HandlerFunc {
	return func(ctx *Context) error {
		_ = r // Access audit through router's audit reference
		// We need to access the audit logger through the context somehow.
		// For now, we read from the audit file directly.
		return ctx.Reply("📋 Use /shell 'tail -20 ~/.djinn/audit.log' to view recent audit entries.")
	}
}

// RegisterAuditCommand registers the audit command with direct access to the logger.
func RegisterAuditCommand(r *Router, audit *security.AuditLogger) {
	r.Register("audit", func(ctx *Context) error {
		ctx.SendTyping()
		recent, err := audit.ReadRecent(15)
		if err != nil {
			return err
		}
		if recent == "" {
			return ctx.Reply("📋 No audit entries yet.")
		}
		return ctx.Reply("📋 *Recent Commands:*\n" + telegram.CodeBlock(recent))
	}, "View recent audit log")
}
