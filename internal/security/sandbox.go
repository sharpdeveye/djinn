package security

import "strings"

// Sandbox validates shell commands against whitelist/blacklist rules.
type Sandbox struct {
	whitelist []string // if non-empty, only these commands are allowed
	blacklist []string // these patterns are always blocked
}

// NewSandbox creates a command sandbox with the given rules.
func NewSandbox(whitelist, blacklist []string) *Sandbox {
	return &Sandbox{
		whitelist: whitelist,
		blacklist: blacklist,
	}
}

// Check validates a command. Returns an error message if blocked, or empty string if allowed.
func (s *Sandbox) Check(command string) string {
	cmd := strings.TrimSpace(command)
	if cmd == "" {
		return "empty command"
	}

	// Check blacklist first (always enforced).
	lower := strings.ToLower(cmd)
	for _, pattern := range s.blacklist {
		if strings.Contains(lower, strings.ToLower(pattern)) {
			return "blocked: command matches blacklist pattern '" + pattern + "'"
		}
	}

	// Check for shell injection patterns.
	if containsInjection(cmd) {
		return "blocked: potential command injection detected"
	}

	// If whitelist is set, command base must be in it.
	if len(s.whitelist) > 0 {
		base := extractCommandBase(cmd)
		allowed := false
		for _, w := range s.whitelist {
			if base == w {
				allowed = true
				break
			}
		}
		if !allowed {
			return "blocked: command '" + base + "' not in whitelist"
		}
	}

	return ""
}

// containsInjection checks for common shell injection patterns.
func containsInjection(cmd string) bool {
	dangerous := []string{
		"$(", "`", "&&", "||", ";", "|", ">", ">>",
		"< /dev", "/dev/null", "/dev/zero",
		"eval ", "exec ",
	}

	// Allow single pipe and redirect for genuine commands.
	// Only block the most dangerous patterns.
	reallyDangerous := []string{
		"$(", "`", "eval ", "exec ",
		"< /dev", "/dev/zero",
	}

	for _, pattern := range reallyDangerous {
		if strings.Contains(cmd, pattern) {
			return true
		}
	}

	// Check for multiple chained commands (potential injection).
	chainCount := 0
	for _, pattern := range dangerous {
		if strings.Contains(cmd, pattern) {
			chainCount++
		}
	}
	return chainCount >= 3
}

// extractCommandBase gets the base command name from a full command string.
func extractCommandBase(cmd string) string {
	parts := strings.Fields(cmd)
	if len(parts) == 0 {
		return ""
	}
	// Handle paths like /usr/bin/ls → ls
	base := parts[0]
	if idx := strings.LastIndex(base, "/"); idx >= 0 {
		base = base[idx+1:]
	}
	return base
}
