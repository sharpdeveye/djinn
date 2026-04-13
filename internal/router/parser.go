package router

import "strings"

// ParseCommand extracts the command name and arguments from a message.
// Input: "/screenshot region 100 200"
// Output: command="screenshot", args=["region", "100", "200"], rawArgs="region 100 200"
func ParseCommand(text string) (command string, args []string, rawArgs string) {
	text = strings.TrimSpace(text)
	if text == "" || text[0] != '/' {
		return "", nil, text
	}

	// Remove the leading '/'
	text = text[1:]

	// Handle @botname suffix: /command@botname args
	parts := strings.SplitN(text, " ", 2)
	command = parts[0]

	// Strip @botname if present.
	if idx := strings.Index(command, "@"); idx > 0 {
		command = command[:idx]
	}

	command = strings.ToLower(command)

	if len(parts) > 1 {
		rawArgs = strings.TrimSpace(parts[1])
		args = ParseArgs(rawArgs)
	}

	return command, args, rawArgs
}

// ParseArgs splits a raw argument string into individual arguments.
// Supports quoted strings: /type "hello world"
func ParseArgs(raw string) []string {
	var args []string
	var current strings.Builder
	inQuote := false
	quoteChar := byte(0)

	for i := 0; i < len(raw); i++ {
		ch := raw[i]

		if inQuote {
			if ch == quoteChar {
				inQuote = false
				// Add the quoted string as one arg.
				args = append(args, current.String())
				current.Reset()
			} else {
				current.WriteByte(ch)
			}
		} else {
			if ch == '"' || ch == '\'' {
				inQuote = true
				quoteChar = ch
			} else if ch == ' ' || ch == '\t' {
				if current.Len() > 0 {
					args = append(args, current.String())
					current.Reset()
				}
			} else {
				current.WriteByte(ch)
			}
		}
	}

	if current.Len() > 0 {
		args = append(args, current.String())
	}

	return args
}

// RequireArgs checks that exactly n arguments were provided.
func RequireArgs(ctx *Context, n int, usage string) bool {
	if len(ctx.Args) < n {
		_ = ctx.Reply("⚠️ Usage: " + usage)
		return false
	}
	return true
}
