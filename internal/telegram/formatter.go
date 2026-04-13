package telegram

import "fmt"

// Formatter provides helpers for building rich Telegram messages.

// Bold wraps text in Markdown bold.
func Bold(text string) string {
	return "*" + text + "*"
}

// Italic wraps text in Markdown italic.
func Italic(text string) string {
	return "_" + text + "_"
}

// Code wraps text in inline code.
func Code(text string) string {
	return "`" + text + "`"
}

// CodeBlock wraps text in a code block.
func CodeBlock(text string) string {
	return "```\n" + text + "\n```"
}

// StatusMessage creates a formatted status message.
func StatusMessage(title string, fields map[string]string) string {
	msg := Bold("🧞 " + title) + "\n\n"
	for key, val := range fields {
		msg += fmt.Sprintf("• %s: %s\n", Bold(key), val)
	}
	return msg
}

// ErrorMessage formats an error for display.
func ErrorMessage(err error) string {
	return fmt.Sprintf("❌ %s\n\n%s", Bold("Error"), Code(err.Error()))
}

// SuccessMessage formats a success message.
func SuccessMessage(text string) string {
	return fmt.Sprintf("✅ %s", text)
}

// ProgressMessage formats a progress indicator.
func ProgressMessage(step, total int, description string) string {
	bar := ""
	filled := (step * 10) / total
	for i := 0; i < 10; i++ {
		if i < filled {
			bar += "█"
		} else {
			bar += "░"
		}
	}
	return fmt.Sprintf("%s %d/%d — %s", bar, step, total, Italic(description))
}

// TruncateText truncates text to fit within Telegram's message limit.
func TruncateText(text string, maxLen int) string {
	if maxLen <= 0 {
		maxLen = 4000 // Telegram limit is 4096, leave room for formatting
	}
	if len(text) <= maxLen {
		return text
	}
	return text[:maxLen-20] + "\n\n... (truncated)"
}

// WelcomeMessage returns the bot's welcome message.
func WelcomeMessage(botName string) string {
	return fmt.Sprintf(
		"%s\n\n"+
			"🧞 %s is your invisible servant.\n"+
			"Control your Mac from anywhere.\n\n"+
			"%s\n"+
			"• /screenshot — Capture screen\n"+
			"• /click x y — Click at coordinates\n"+
			"• /type text — Type text\n"+
			"• /shell cmd — Run shell command\n"+
			"• /agent task — AI agent mode\n"+
			"• /ide app msg — Send to AI IDE\n"+
			"• /recipes — List automations\n"+
			"• /status — Bot status\n"+
			"• /help — Full command list\n",
		Bold("Welcome to Djinn 🧞"),
		botName,
		Bold("Quick Commands:"),
	)
}

// HelpMessage returns the full help text.
func HelpMessage() string {
	return Bold("🧞 Djinn — Command Reference") + "\n\n" +
		Bold("📸 Screen") + "\n" +
		"• /screenshot — Full screen capture\n" +
		"• /screenregion x y w h — Region capture\n\n" +
		Bold("🖱️ Input") + "\n" +
		"• /click x y — Left click\n" +
		"• /doubleclick x y — Double click\n" +
		"• /rightclick x y — Right click\n" +
		"• /type text — Type text\n" +
		"• /key keyname — Press key\n" +
		"• /hotkey mod key — Hotkey combo\n\n" +
		Bold("🖥️ Windows") + "\n" +
		"• /windows — List windows\n" +
		"• /focus appname — Focus app\n\n" +
		Bold("💻 Shell") + "\n" +
		"• /shell command — Run command\n" +
		"• /clipboard — Get clipboard\n" +
		"• /paste text — Set clipboard\n\n" +
		Bold("🧠 AI") + "\n" +
		"• /agent task — AI agent mode\n" +
		"• /ide app message — IDE interaction\n\n" +
		Bold("🔧 System") + "\n" +
		"• /volume level — Set volume\n" +
		"• /brightness level — Set brightness\n" +
		"• /battery — Battery status\n" +
		"• /lock — Lock screen\n\n" +
		Bold("📋 Recipes") + "\n" +
		"• /recipes — List all recipes\n" +
		"• /recipe name — Run recipe\n\n" +
		Bold("⚙️ Admin") + "\n" +
		"• /status — Bot status\n" +
		"• /audit — Recent commands\n" +
		"• /help — This message\n"
}
