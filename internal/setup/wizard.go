// Package setup provides the first-run configuration wizard and permission checks.
package setup

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/sharpdeveye/djinn/internal/config"
)

// Wizard guides the user through first-time configuration.
type Wizard struct {
	reader *bufio.Reader
}

// NewWizard creates a new setup wizard.
func NewWizard() *Wizard {
	return &Wizard{
		reader: bufio.NewReader(os.Stdin),
	}
}

// Run executes the interactive setup wizard and returns a configured Config.
func (w *Wizard) Run() (*config.Config, string, error) {
	w.printBanner()

	cfg := config.DefaultConfig()

	// Step 1: Telegram Bot Token
	fmt.Println("\n📱 Step 1: Telegram Bot Token")
	fmt.Println("   Create a bot with @BotFather on Telegram and paste the token here.")
	token, err := w.prompt("   Bot Token: ")
	if err != nil {
		return nil, "", err
	}
	cfg.TelegramToken = strings.TrimSpace(token)

	// Step 2: Allowed Users
	fmt.Println("\n👤 Step 2: Allowed Telegram User IDs")
	fmt.Println("   Send /start to @userinfobot on Telegram to get your ID.")
	fmt.Println("   Enter comma-separated IDs for multiple users.")
	userIDsStr, err := w.prompt("   User ID(s): ")
	if err != nil {
		return nil, "", err
	}
	ids, err := parseUserIDs(userIDsStr)
	if err != nil {
		return nil, "", fmt.Errorf("invalid user IDs: %w", err)
	}
	cfg.AllowedUsers = ids

	// Step 3: AI Provider
	fmt.Println("\n🧠 Step 3: AI Provider")
	fmt.Println("   1) Ollama (local, recommended for privacy)")
	fmt.Println("   2) Claude (Anthropic)")
	fmt.Println("   3) OpenAI")
	fmt.Println("   4) Gemini (Google)")
	choice, err := w.prompt("   Choice [1]: ")
	if err != nil {
		return nil, "", err
	}
	switch strings.TrimSpace(choice) {
	case "2", "claude":
		cfg.AIProvider = "claude"
		key, err := w.prompt("   Claude API Key: ")
		if err != nil {
			return nil, "", err
		}
		cfg.APIKeys["claude"] = strings.TrimSpace(key)
	case "3", "openai":
		cfg.AIProvider = "openai"
		key, err := w.prompt("   OpenAI API Key: ")
		if err != nil {
			return nil, "", err
		}
		cfg.APIKeys["openai"] = strings.TrimSpace(key)
	case "4", "gemini":
		cfg.AIProvider = "gemini"
		key, err := w.prompt("   Gemini API Key: ")
		if err != nil {
			return nil, "", err
		}
		cfg.APIKeys["gemini"] = strings.TrimSpace(key)
	default:
		cfg.AIProvider = "ollama"
		url, err := w.prompt("   Ollama URL [http://localhost:11434]: ")
		if err != nil {
			return nil, "", err
		}
		if u := strings.TrimSpace(url); u != "" {
			cfg.OllamaURL = u
		}
		model, err := w.prompt("   Ollama Model [llava]: ")
		if err != nil {
			return nil, "", err
		}
		if m := strings.TrimSpace(model); m != "" {
			cfg.OllamaModel = m
		}
	}

	// Step 4: Encryption Passphrase
	fmt.Println("\n🔐 Step 4: Encryption Passphrase")
	fmt.Println("   Your config will be encrypted with AES-256.")
	fmt.Println("   Choose a passphrase you'll remember (needed to start the bot).")
	passphrase, err := w.prompt("   Passphrase: ")
	if err != nil {
		return nil, "", err
	}
	passphrase = strings.TrimSpace(passphrase)
	if passphrase == "" {
		return nil, "", fmt.Errorf("passphrase cannot be empty")
	}

	// Save
	if err := cfg.Validate(); err != nil {
		return nil, "", err
	}

	if err := config.Save(cfg, passphrase); err != nil {
		return nil, "", fmt.Errorf("save config: %w", err)
	}

	fmt.Println("\n✅ Configuration saved to " + config.ConfigPath())
	fmt.Println("🧞 Djinn is ready. Starting bot...")

	return cfg, passphrase, nil
}

func (w *Wizard) prompt(label string) (string, error) {
	fmt.Print(label)
	text, err := w.reader.ReadString('\n')
	if err != nil {
		return "", err
	}
	return strings.TrimRight(text, "\n\r"), nil
}

func (w *Wizard) printBanner() {
	fmt.Println()
	fmt.Println("  🧞 ╔═══════════════════════════════════╗")
	fmt.Println("     ║       D J I N N   S E T U P       ║")
	fmt.Println("     ║   The Unseen Servant (جن)          ║")
	fmt.Println("     ╚═══════════════════════════════════╝")
	fmt.Println()
	fmt.Println("  First-time setup. This will create your encrypted config.")
}

func parseUserIDs(input string) ([]int64, error) {
	parts := strings.Split(input, ",")
	var ids []int64
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p == "" {
			continue
		}
		id, err := strconv.ParseInt(p, 10, 64)
		if err != nil {
			return nil, fmt.Errorf("invalid user ID %q: %w", p, err)
		}
		ids = append(ids, id)
	}
	if len(ids) == 0 {
		return nil, fmt.Errorf("no user IDs provided")
	}
	return ids, nil
}
