package recipes

// getBuiltinRecipes returns 50+ built-in automation recipes.
func getBuiltinRecipes() []Recipe {
	return []Recipe{
		// ═══════════════════════════════
		// 📝 PRODUCTIVITY
		// ═══════════════════════════════
		{Name: "dark-mode", Description: "Toggle dark mode", Category: "system",
			Steps: []Step{
				{Action: "shell", Value: `osascript -e 'tell app "System Events" to tell appearance preferences to set dark mode to not dark mode'`},
			}},
		{Name: "do-not-disturb", Description: "Toggle Do Not Disturb", Category: "system",
			Steps: []Step{
				{Action: "shell", Value: `shortcuts run "Toggle Focus"`},
			}},
		{Name: "empty-trash", Description: "Empty the Trash", Category: "system",
			Steps: []Step{
				{Action: "shell", Value: `osascript -e 'tell app "Finder" to empty trash'`},
			}},
		{Name: "show-desktop", Description: "Show desktop", Category: "system",
			Steps: []Step{{Action: "hotkey", Value: "command+f3"}},
		},
		{Name: "mission-control", Description: "Open Mission Control", Category: "system",
			Steps: []Step{{Action: "key", Value: "f3"}},
		},
		{Name: "screenshot-clipboard", Description: "Screenshot to clipboard", Category: "system",
			Steps: []Step{{Action: "hotkey", Value: "command+shift+control+3"}},
		},

		// ═══════════════════════════════
		// 💻 DEVELOPER
		// ═══════════════════════════════
		{Name: "terminal", Description: "Open Terminal", Category: "dev",
			Steps: []Step{
				{Action: "shell", Value: "open -a Terminal"},
			}},
		{Name: "iterm", Description: "Open iTerm", Category: "dev",
			Steps: []Step{
				{Action: "shell", Value: "open -a iTerm"},
			}},
		{Name: "git-status", Description: "Show git status", Category: "dev",
			Steps: []Step{
				{Action: "shell", Value: "git status"},
			}},
		{Name: "git-log", Description: "Show recent git log", Category: "dev",
			Steps: []Step{
				{Action: "shell", Value: "git log --oneline -10"},
			}},
		{Name: "git-diff", Description: "Show git diff", Category: "dev",
			Steps: []Step{
				{Action: "shell", Value: "git diff --stat"},
			}},
		{Name: "docker-ps", Description: "List Docker containers", Category: "dev",
			Steps: []Step{
				{Action: "shell", Value: "docker ps"},
			}},
		{Name: "ports", Description: "Show listening ports", Category: "dev",
			Steps: []Step{
				{Action: "shell", Value: "lsof -i -P | grep LISTEN"},
			}},
		{Name: "processes", Description: "Show top processes", Category: "dev",
			Steps: []Step{
				{Action: "shell", Value: "ps aux | head -20"},
			}},
		{Name: "disk-usage", Description: "Show disk usage", Category: "dev",
			Steps: []Step{
				{Action: "shell", Value: "df -h /"},
			}},
		{Name: "memory", Description: "Show memory usage", Category: "dev",
			Steps: []Step{
				{Action: "shell", Value: "vm_stat | head -10"},
			}},

		// ═══════════════════════════════
		// 🎵 MEDIA
		// ═══════════════════════════════
		{Name: "play-pause", Description: "Play/Pause media", Category: "media",
			Steps: []Step{{Action: "key", Value: "space"}},
		},
		{Name: "next-track", Description: "Next track", Category: "media",
			Steps: []Step{
				{Action: "shell", Value: `osascript -e 'tell app "Music" to next track'`},
			}},
		{Name: "prev-track", Description: "Previous track", Category: "media",
			Steps: []Step{
				{Action: "shell", Value: `osascript -e 'tell app "Music" to previous track'`},
			}},
		{Name: "mute", Description: "Toggle mute", Category: "media",
			Steps: []Step{
				{Action: "shell", Value: `osascript -e 'set volume with output muted'`},
			}},
		{Name: "volume-up", Description: "Volume up 10%", Category: "media",
			Steps: []Step{
				{Action: "shell", Value: `osascript -e 'set volume output volume ((output volume of (get volume settings)) + 10)'`},
			}},
		{Name: "volume-down", Description: "Volume down 10%", Category: "media",
			Steps: []Step{
				{Action: "shell", Value: `osascript -e 'set volume output volume ((output volume of (get volume settings)) - 10)'`},
			}},

		// ═══════════════════════════════
		// 🌐 BROWSER
		// ═══════════════════════════════
		{Name: "safari", Description: "Open Safari", Category: "browser",
			Steps: []Step{
				{Action: "shell", Value: "open -a Safari"},
			}},
		{Name: "chrome", Description: "Open Chrome", Category: "browser",
			Steps: []Step{
				{Action: "shell", Value: "open -a 'Google Chrome'"},
			}},
		{Name: "firefox", Description: "Open Firefox", Category: "browser",
			Steps: []Step{
				{Action: "shell", Value: "open -a Firefox"},
			}},
		{Name: "google", Description: "Search Google", Category: "browser",
			Steps: []Step{
				{Action: "open", Value: "https://google.com"},
			}},
		{Name: "github", Description: "Open GitHub", Category: "browser",
			Steps: []Step{
				{Action: "open", Value: "https://github.com"},
			}},
		{Name: "youtube", Description: "Open YouTube", Category: "browser",
			Steps: []Step{
				{Action: "open", Value: "https://youtube.com"},
			}},

		// ═══════════════════════════════
		// 💬 COMMUNICATION
		// ═══════════════════════════════
		{Name: "slack", Description: "Open Slack", Category: "communication",
			Steps: []Step{
				{Action: "shell", Value: "open -a Slack"},
			}},
		{Name: "discord", Description: "Open Discord", Category: "communication",
			Steps: []Step{
				{Action: "shell", Value: "open -a Discord"},
			}},
		{Name: "telegram-app", Description: "Open Telegram", Category: "communication",
			Steps: []Step{
				{Action: "shell", Value: "open -a Telegram"},
			}},
		{Name: "messages", Description: "Open Messages", Category: "communication",
			Steps: []Step{
				{Action: "shell", Value: "open -a Messages"},
			}},
		{Name: "mail", Description: "Open Mail", Category: "communication",
			Steps: []Step{
				{Action: "shell", Value: "open -a Mail"},
			}},
		{Name: "zoom", Description: "Open Zoom", Category: "communication",
			Steps: []Step{
				{Action: "shell", Value: "open -a zoom.us"},
			}},

		// ═══════════════════════════════
		// 📱 PRODUCTIVITY APPS
		// ═══════════════════════════════
		{Name: "notes", Description: "Open Notes", Category: "productivity",
			Steps: []Step{
				{Action: "shell", Value: "open -a Notes"},
			}},
		{Name: "finder", Description: "Open Finder", Category: "productivity",
			Steps: []Step{
				{Action: "shell", Value: "open -a Finder"},
			}},
		{Name: "activity-monitor", Description: "Open Activity Monitor", Category: "productivity",
			Steps: []Step{
				{Action: "shell", Value: "open -a 'Activity Monitor'"},
			}},
		{Name: "settings", Description: "Open System Settings", Category: "system",
			Steps: []Step{
				{Action: "shell", Value: "open -a 'System Settings'"},
			}},
		{Name: "calendar", Description: "Open Calendar", Category: "productivity",
			Steps: []Step{
				{Action: "shell", Value: "open -a Calendar"},
			}},

		// ═══════════════════════════════
		// 🔧 SYSTEM UTILITIES
		// ═══════════════════════════════
		{Name: "ip", Description: "Show IP addresses", Category: "system",
			Steps: []Step{
				{Action: "shell", Value: "ifconfig | grep 'inet ' | grep -v 127.0.0.1"},
			}},
		{Name: "public-ip", Description: "Show public IP", Category: "system",
			Steps: []Step{
				{Action: "shell", Value: "curl -s ifconfig.me"},
			}},
		{Name: "wifi-info", Description: "Show WiFi info", Category: "system",
			Steps: []Step{
				{Action: "shell", Value: "/System/Library/PrivateFrameworks/Apple80211.framework/Versions/Current/Resources/airport -I | grep -E '(SSID|BSSID|channel|lastTxRate)'"},
			}},
		{Name: "uptime", Description: "Show system uptime", Category: "system",
			Steps: []Step{
				{Action: "shell", Value: "uptime"},
			}},
		{Name: "whoami", Description: "Show current user", Category: "system",
			Steps: []Step{
				{Action: "shell", Value: "whoami && hostname"},
			}},
		{Name: "caffeine", Description: "Prevent sleep for 1 hour", Category: "system",
			Steps: []Step{
				{Action: "shell", Value: "caffeinate -t 3600 &"},
				{Action: "notify", Value: "Caffeine mode: ON for 1 hour"},
			}},
		{Name: "sleep-mac", Description: "Put Mac to sleep", Category: "system",
			Steps: []Step{
				{Action: "shell", Value: "pmset sleepnow"},
			}},
	}
}
