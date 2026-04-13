package ide

import (
	"fmt"
	"os/exec"
	"strings"
)

// DetectResult holds information about a detected IDE.
type DetectResult struct {
	Name    string
	Running bool
	IDE     IDE
}

// DetectAll finds all supported IDEs currently running on the system.
func DetectAll() []DetectResult {
	results := []DetectResult{
		{Name: "Antigravity", Running: isProcessRunning("Antigravity"), IDE: &Antigravity{}},
		{Name: "VS Code", Running: isProcessRunning("Code"), IDE: &VSCode{}},
		{Name: "Claude Code", Running: isClaudeCodeRunning(), IDE: &ClaudeCode{}},
	}
	return results
}

// DetectRunning returns only the IDEs that are currently active.
func DetectRunning() []DetectResult {
	all := DetectAll()
	var running []DetectResult
	for _, r := range all {
		if r.Running {
			running = append(running, r)
		}
	}
	return running
}

// FindByName returns the IDE matching the given name (case-insensitive).
func FindByName(name string) (IDE, error) {
	lower := strings.ToLower(name)

	switch {
	case strings.Contains(lower, "antigravity") || lower == "ag":
		return &Antigravity{}, nil
	case strings.Contains(lower, "vscode") || strings.Contains(lower, "code") || lower == "vs":
		return &VSCode{}, nil
	case strings.Contains(lower, "claude") || lower == "cc":
		return &ClaudeCode{}, nil
	default:
		return nil, fmt.Errorf("unknown IDE: %s (supported: antigravity/ag, vscode/vs, claude/cc)", name)
	}
}

// FormatDetectionResults creates a readable list of detected IDEs.
func FormatDetectionResults(results []DetectResult) string {
	var b strings.Builder
	b.WriteString("*🖥️ Detected IDEs*\n\n")

	for _, r := range results {
		status := "⚪ Not running"
		if r.Running {
			status = "🟢 Running"
		}
		b.WriteString(fmt.Sprintf("• *%s* — %s\n", r.Name, status))
	}

	b.WriteString("\nUse: `/ide <name> <message>`")
	return b.String()
}

// isProcessRunning checks if a process with the given name is active.
func isProcessRunning(processName string) bool {
	cmd := exec.Command("pgrep", "-f", processName)
	err := cmd.Run()
	return err == nil
}

// isClaudeCodeRunning checks for Claude Code (terminal-based).
func isClaudeCodeRunning() bool {
	// Claude Code runs as a Node.js process.
	cmd := exec.Command("pgrep", "-f", "claude")
	err := cmd.Run()
	return err == nil
}
