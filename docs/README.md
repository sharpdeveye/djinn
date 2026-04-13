# 🧞 Djinn — جن — The Unseen Servant

> *Self-hosted macOS remote control agent via Telegram with AI integration*

[![Go](https://img.shields.io/badge/Go-1.26+-00ADD8?style=flat-square&logo=go)](https://golang.org)
[![License](https://img.shields.io/badge/License-MIT-blue?style=flat-square)](LICENSE)
[![Platform](https://img.shields.io/badge/Platform-macOS-lightgrey?style=flat-square&logo=apple)](https://www.apple.com/macos)

**Djinn** (from Arabic جن — an invisible spirit that serves its master) lets you remotely control your Mac via Telegram. Send commands from your phone, automate tasks with AI, and even control AI coding assistants like Antigravity, VS Code, and Claude Code — all from Telegram.

```
┌──────────┐     Telegram      ┌──────────────┐     macOS APIs     ┌─────────────┐
│  You      │ ◄──────────────► │    Djinn      │ ◄───────────────► │  Your Mac   │
│  (Phone)  │   Bot API        │  (Go Agent)   │  osascript/CLI    │  IDE / Apps │
└──────────┘                   └──────────────┘                    └─────────────┘
                                     │
                               ┌─────┴─────┐
                               │  Ollama    │
                               │  (Local AI)│
                               └───────────┘
```

## ✨ Features

### 🖥️ Remote Control
- **Screenshot** — Capture full screen or specific regions
- **Click/Type/Key** — Full mouse and keyboard simulation
- **Window Management** — List, focus, and resize windows
- **Shell Commands** — Sandboxed command execution
- **Clipboard** — Read and write clipboard content
- **System Controls** — Volume, brightness, battery, lock screen

### 🧠 AI Integration
- **Ollama** (local, primary) — Private, on-device AI
- **Claude** — Anthropic's Claude API  
- **OpenAI** — GPT-4o with vision
- **Gemini** — Google's multimodal AI
- **Agent Mode** — Autonomous vision-action loop: screenshot → AI → execute → repeat

### 🔥 IDE Integration (Killer Feature)
- **Antigravity** — Send prompts, get AI responses
- **VS Code** — Copilot chat automation
- **Claude Code** — Terminal-based interaction
- Remote AI pair programming from your phone!

### 📋 50+ Recipes
Pre-built automations across 7 categories: system, dev, media, browser, communication, productivity, utilities.

### 🔒 Security
- **AES-256 encrypted** configuration
- **Whitelist** — Only authorized Telegram users
- **Rate limiting** — Token bucket per user
- **Audit logging** — Every command logged
- **Shell sandboxing** — Dangerous commands blocked

### 📦 Extras
- **Web Dashboard** — Real-time monitoring at `localhost:6660`
- **Scheduler** — Cron-style recurring automations
- **Plugins** — Script-based extensibility (shell, Python, AppleScript)
- **Session Recording** — Record and replay automation sequences

## 🚀 Quick Start

### Prerequisites
- macOS 12+ (Monterey or later)
- Go 1.21+
- [Ollama](https://ollama.ai) (optional, for AI features)
- A Telegram Bot Token (from [@BotFather](https://t.me/BotFather))

### Build & Run
```bash
# Clone
git clone https://github.com/sharpdeveye/djinn.git
cd djinn

# Build
make build

# Run (first time will launch setup wizard)
./djinn
```

### First Run
Djinn will guide you through an interactive setup:
1. Enter your Telegram Bot Token
2. Enter your Telegram User ID (from [@userinfobot](https://t.me/userinfobot))
3. Choose your AI provider (Ollama recommended)
4. Set an encryption passphrase

Your config is encrypted with AES-256 and stored at `~/.djinn/config.enc`.

## 📖 Commands

| Command | Description |
|---------|-------------|
| `/screenshot` | Capture full screen |
| `/click x y` | Left click at coordinates |
| `/type text` | Type text |
| `/key return` | Press a key |
| `/hotkey command c` | Key combination |
| `/shell ls -la` | Run shell command |
| `/windows` | List visible windows |
| `/focus Safari` | Focus an application |
| `/clipboard` | Get clipboard text |
| `/agent open Safari` | AI agent mode |
| `/ide ag fix bug` | Send to Antigravity |
| `/recipe dark-mode` | Run a recipe |
| `/recipes` | List all recipes |
| `/volume 50` | Set volume |
| `/battery` | Battery level |
| `/status` | Bot status |
| `/help` | Full command list |

## 🏗️ Architecture

```
djinn/
├── cmd/djinn/          — Entry point
├── internal/
│   ├── config/         — Encrypted config management
│   ├── security/       — Whitelist, rate limiter, audit, sandbox
│   ├── telegram/       — Zero-dep Telegram Bot API client
│   ├── ai/             — Multi-provider AI (Ollama, Claude, OpenAI, Gemini)
│   ├── platform/       — Cross-platform OS abstraction
│   ├── automation/     — macOS automation (screenshot, input, shell)
│   ├── ide/            — AI IDE integration (Antigravity, VS Code, Claude Code)
│   ├── recipes/        — 50+ built-in automation recipes
│   ├── router/         — Command dispatch engine
│   ├── dashboard/      — Embedded web dashboard
│   ├── scheduler/      — Cron-style job scheduler
│   ├── plugin/         — Script-based plugin system
│   └── setup/          — First-run wizard & permissions
└── docs/               — Documentation
```

**Zero external dependencies.** Pure Go standard library + native macOS tools.

## 🔐 Security Model

- Config encrypted with **AES-256-GCM** + SHA-256 derived key
- File permissions enforced at **0600** (owner-only)
- Only **whitelisted Telegram user IDs** can interact
- **Rate limiting** prevents abuse (30 commands/minute default)
- **Shell sandboxing** blocks dangerous commands (`rm -rf /`, `dd`, etc.)
- **Audit logging** records every command with timestamps
- **No public IP exposure** — uses Telegram long polling (no webhooks)

## 📄 License

MIT License — see [LICENSE](LICENSE) for details.

---

*Built with 🧞 by [@sharpdeveye](https://github.com/sharpdeveye)*
