package recipes

import (
	"fmt"
	"time"

	"github.com/sharpdeveye/djinn/internal/automation"
	"github.com/sharpdeveye/djinn/internal/platform"
)

// Execute runs all steps in a recipe sequentially.
func Execute(recipe *Recipe) error {
	for i, step := range recipe.Steps {
		if err := executeStep(step); err != nil {
			return fmt.Errorf("step %d (%s): %w", i+1, step.Action, err)
		}
		if step.Delay > 0 {
			time.Sleep(time.Duration(step.Delay) * time.Millisecond)
		}
	}
	return nil
}

func executeStep(step Step) error {
	switch step.Action {
	case "shell":
		_, err := platform.Current.Shell(step.Value)
		return err
	case "focus":
		return automation.FocusWindow(step.Value)
	case "type":
		return automation.TypeText(step.Value)
	case "key":
		return automation.KeyPress(step.Value)
	case "hotkey":
		// Parse "command+c" format.
		parts := splitHotkey(step.Value)
		if len(parts) < 2 {
			return fmt.Errorf("invalid hotkey: %s", step.Value)
		}
		return automation.HotKey(parts[:len(parts)-1], parts[len(parts)-1])
	case "click":
		x, y := 0, 0
		fmt.Sscanf(step.Value, "%d,%d", &x, &y)
		return automation.Click(x, y)
	case "wait":
		ms := 1000
		fmt.Sscanf(step.Value, "%d", &ms)
		time.Sleep(time.Duration(ms) * time.Millisecond)
		return nil
	case "notify":
		return platform.Current.Notify("Djinn Recipe", step.Value)
	case "open":
		return platform.Current.OpenURL(step.Value)
	case "clipboard":
		return platform.Current.SetClipboard(step.Value)
	default:
		return fmt.Errorf("unknown step action: %s", step.Action)
	}
}

func splitHotkey(s string) []string {
	var parts []string
	current := ""
	for _, c := range s {
		if c == '+' {
			if current != "" {
				parts = append(parts, current)
				current = ""
			}
		} else {
			current += string(c)
		}
	}
	if current != "" {
		parts = append(parts, current)
	}
	return parts
}
