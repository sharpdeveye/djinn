// Package config defines the application configuration model and default values.
package config

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
)

// Config holds all Djinn configuration.
type Config struct {
	// Telegram bot token from @BotFather.
	TelegramToken string `json:"telegram_token"`

	// Telegram user IDs allowed to use the bot.
	AllowedUsers []int64 `json:"allowed_users"`

	// AI provider to use: "ollama", "claude", "openai", "gemini".
	AIProvider string `json:"ai_provider"`

	// Ollama configuration.
	OllamaURL   string `json:"ollama_url"`
	OllamaModel string `json:"ollama_model"`

	// API keys for cloud AI providers.
	APIKeys map[string]string `json:"api_keys"`

	// Rate limit: max commands per minute per user.
	RateLimitPerMinute int `json:"rate_limit_per_minute"`

	// Dashboard HTTP port (localhost only).
	DashboardPort int `json:"dashboard_port"`

	// Shell commands whitelist (empty = allow all safe commands).
	ShellWhitelist []string `json:"shell_whitelist"`

	// Dangerous commands that are always blocked.
	ShellBlacklist []string `json:"shell_blacklist"`

	// Enable audit logging.
	AuditEnabled bool `json:"audit_enabled"`

	// Maximum AI agent iterations per task.
	MaxAgentIterations int `json:"max_agent_iterations"`
}

// DefaultConfig returns a Config with safe defaults.
func DefaultConfig() *Config {
	return &Config{
		AIProvider:         "ollama",
		OllamaURL:          "http://localhost:11434",
		OllamaModel:        "llava",
		APIKeys:            make(map[string]string),
		RateLimitPerMinute: 30,
		DashboardPort:      6660,
		ShellWhitelist:     []string{},
		ShellBlacklist: []string{
			"rm -rf /", "rm -rf ~", "mkfs", "dd if=",
			":(){:|:&};:", "chmod -R 777 /", "shutdown",
			"reboot", "halt", "init 0", "init 6",
		},
		AuditEnabled:       true,
		MaxAgentIterations: 20,
	}
}

// Validate checks the config for required fields.
func (c *Config) Validate() error {
	if c.TelegramToken == "" {
		return fmt.Errorf("telegram_token is required")
	}
	if len(c.AllowedUsers) == 0 {
		return fmt.Errorf("at least one allowed_user is required")
	}
	if c.RateLimitPerMinute <= 0 {
		c.RateLimitPerMinute = 30
	}
	if c.MaxAgentIterations <= 0 {
		c.MaxAgentIterations = 20
	}
	return nil
}

// DjinnDir returns the path to the Djinn configuration directory.
// macOS: ~/.djinn
// Windows: %APPDATA%/djinn (future)
func DjinnDir() string {
	if runtime.GOOS == "windows" {
		appData := os.Getenv("APPDATA")
		if appData != "" {
			return filepath.Join(appData, "djinn")
		}
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return ".djinn"
	}
	return filepath.Join(home, ".djinn")
}

// ConfigPath returns the full path to the encrypted config file.
func ConfigPath() string {
	return filepath.Join(DjinnDir(), "config.enc")
}

// AuditLogPath returns the full path to the audit log file.
func AuditLogPath() string {
	return filepath.Join(DjinnDir(), "audit.log")
}
