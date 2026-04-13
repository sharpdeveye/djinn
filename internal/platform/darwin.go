//go:build darwin

package platform

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"time"
)

// Darwin implements Platform for macOS using osascript and native CLI tools.
type Darwin struct{}

func newPlatform() Platform {
	return &Darwin{}
}

// Screenshot captures the full screen as JPEG bytes.
func (d *Darwin) Screenshot() ([]byte, error) {
	tmpFile := fmt.Sprintf("/tmp/djinn_screenshot_%d.jpg", time.Now().UnixNano())
	defer os.Remove(tmpFile)

	cmd := exec.Command("screencapture", "-x", "-t", "jpg", "-C", tmpFile)
	if err := cmd.Run(); err != nil {
		return nil, fmt.Errorf("screencapture: %w", err)
	}

	data, err := os.ReadFile(tmpFile)
	if err != nil {
		return nil, fmt.Errorf("read screenshot: %w", err)
	}
	return data, nil
}

// ScreenshotForAI captures the screen and resizes it to be efficient for AI vision models.
// Uses macOS sips to resize to 1024px width (preserves aspect ratio).
func (d *Darwin) ScreenshotForAI() ([]byte, error) {
	tmpFile := fmt.Sprintf("/tmp/djinn_ai_screenshot_%d.jpg", time.Now().UnixNano())
	defer os.Remove(tmpFile)

	// Capture at full resolution first.
	cmd := exec.Command("screencapture", "-x", "-t", "jpg", "-C", tmpFile)
	if err := cmd.Run(); err != nil {
		return nil, fmt.Errorf("screencapture: %w", err)
	}

	// Resize to 1024px width using sips (macOS built-in, preserves aspect ratio).
	resizeCmd := exec.Command("sips", "--resampleWidth", "1024", "-s", "formatOptions", "60", tmpFile)
	if err := resizeCmd.Run(); err != nil {
		// If resize fails, fall back to full-size image.
		data, readErr := os.ReadFile(tmpFile)
		if readErr != nil {
			return nil, fmt.Errorf("read screenshot: %w", readErr)
		}
		return data, nil
	}

	data, err := os.ReadFile(tmpFile)
	if err != nil {
		return nil, fmt.Errorf("read resized screenshot: %w", err)
	}
	return data, nil
}

// ScreenshotRegion captures a specific region of the screen.
func (d *Darwin) ScreenshotRegion(x, y, w, h int) ([]byte, error) {
	tmpFile := fmt.Sprintf("/tmp/djinn_screenshot_%d.jpg", time.Now().UnixNano())
	defer os.Remove(tmpFile)

	rect := fmt.Sprintf("%d,%d,%d,%d", x, y, x+w, y+h)
	cmd := exec.Command("screencapture", "-x", "-t", "jpg", "-R", rect, tmpFile)
	if err := cmd.Run(); err != nil {
		return nil, fmt.Errorf("screencapture region: %w", err)
	}

	data, err := os.ReadFile(tmpFile)
	if err != nil {
		return nil, fmt.Errorf("read screenshot: %w", err)
	}
	return data, nil
}

// Click performs a left mouse click using osascript.
func (d *Darwin) Click(x, y int) error {
	// Try cliclick first (more reliable), fall back to osascript.
	if cliclickAvailable() {
		return runCommand("cliclick", "c:"+strconv.Itoa(x)+","+strconv.Itoa(y))
	}
	return d.osascriptClick("click", x, y)
}

// DoubleClick performs a double click.
func (d *Darwin) DoubleClick(x, y int) error {
	if cliclickAvailable() {
		return runCommand("cliclick", "dc:"+strconv.Itoa(x)+","+strconv.Itoa(y))
	}
	return d.osascriptClick("double click", x, y)
}

// RightClick performs a right click.
func (d *Darwin) RightClick(x, y int) error {
	if cliclickAvailable() {
		return runCommand("cliclick", "rc:"+strconv.Itoa(x)+","+strconv.Itoa(y))
	}
	return d.osascriptClick("right click", x, y)
}

// MoveMouse moves the cursor to (x, y).
func (d *Darwin) MoveMouse(x, y int) error {
	if cliclickAvailable() {
		return runCommand("cliclick", "m:"+strconv.Itoa(x)+","+strconv.Itoa(y))
	}
	script := fmt.Sprintf(`
		do shell script "printf '\\e[?1003h'"
		tell application "System Events"
			set mouseLoc to {%d, %d}
		end tell
	`, x, y)
	return runOsascript(script)
}

// DragMouse drags from one point to another.
func (d *Darwin) DragMouse(x1, y1, x2, y2 int) error {
	if cliclickAvailable() {
		from := strconv.Itoa(x1) + "," + strconv.Itoa(y1)
		to := strconv.Itoa(x2) + "," + strconv.Itoa(y2)
		return runCommand("cliclick", "dd:"+from, "du:"+to)
	}
	return fmt.Errorf("drag requires cliclick; install via: brew install cliclick")
}

// TypeText types text using cliclick (preferred) or osascript.
func (d *Darwin) TypeText(text string) error {
	if cliclickAvailable() {
		return runCommand("cliclick", "t:"+text)
	}

	// Escape special characters for AppleScript.
	escaped := strings.ReplaceAll(text, "\\", "\\\\")
	escaped = strings.ReplaceAll(escaped, "\"", "\\\"")

	script := fmt.Sprintf(`tell application "System Events" to keystroke "%s"`, escaped)
	return runOsascriptChecked(script)
}

// KeyPress presses a single key.
func (d *Darwin) KeyPress(key string) error {
	if cliclickAvailable() {
		cliclickKey, ok := keyNameToCliclick(key)
		if ok {
			return runCommand("cliclick", "kp:"+cliclickKey)
		}
	}

	keyCode, ok := keyNameToCode(key)
	if ok {
		script := fmt.Sprintf(`tell application "System Events" to key code %d`, keyCode)
		return runOsascriptChecked(script)
	}
	// Try as keystroke for single characters.
	script := fmt.Sprintf(`tell application "System Events" to keystroke "%s"`, key)
	return runOsascriptChecked(script)
}

// HotKey presses a key combination.
func (d *Darwin) HotKey(modifiers []string, key string) error {
	if cliclickAvailable() {
		cliclickKey, ok := keyNameToCliclick(key)
		if !ok {
			cliclickKey = key
		}
		modParts := make([]string, 0, len(modifiers))
		for _, mod := range modifiers {
			switch strings.ToLower(mod) {
			case "command", "cmd":
				modParts = append(modParts, "cmd")
			case "shift":
				modParts = append(modParts, "shift")
			case "option", "alt":
				modParts = append(modParts, "alt")
			case "control", "ctrl":
				modParts = append(modParts, "ctrl")
			}
		}
		spec := strings.Join(modParts, ",") + ":" + cliclickKey
		return runCommand("cliclick", "kp:"+spec)
	}

	modParts := make([]string, 0, len(modifiers))
	for _, mod := range modifiers {
		switch strings.ToLower(mod) {
		case "command", "cmd":
			modParts = append(modParts, "command down")
		case "shift":
			modParts = append(modParts, "shift down")
		case "option", "alt":
			modParts = append(modParts, "option down")
		case "control", "ctrl":
			modParts = append(modParts, "control down")
		}
	}

	modStr := strings.Join(modParts, ", ")
	script := fmt.Sprintf(`tell application "System Events" to keystroke "%s" using {%s}`, key, modStr)
	return runOsascriptChecked(script)
}

// GetClipboard returns clipboard text via pbpaste.
func (d *Darwin) GetClipboard() (string, error) {
	cmd := exec.Command("pbpaste")
	output, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("pbpaste: %w", err)
	}
	return string(output), nil
}

// SetClipboard sets clipboard text via pbcopy.
func (d *Darwin) SetClipboard(text string) error {
	cmd := exec.Command("pbcopy")
	cmd.Stdin = strings.NewReader(text)
	return cmd.Run()
}

// ListWindows returns all visible windows using AppleScript.
func (d *Darwin) ListWindows() ([]WindowInfo, error) {
	script := `
		tell application "System Events"
			set windowList to ""
			set allProcesses to (every process whose visible is true)
			repeat with proc in allProcesses
				set procName to name of proc
				try
					set wins to every window of proc
					repeat with w in wins
						set winTitle to name of w
						set winPos to position of w
						set winSize to size of w
						set windowList to windowList & procName & "|" & winTitle & "|" & (item 1 of winPos) & "," & (item 2 of winPos) & "|" & (item 1 of winSize) & "," & (item 2 of winSize) & "\n"
					end repeat
				end try
			end repeat
			return windowList
		end tell
	`
	output, err := execOsascript(script)
	if err != nil {
		return nil, fmt.Errorf("list windows: %w", err)
	}

	var windows []WindowInfo
	for _, line := range strings.Split(output, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		parts := strings.SplitN(line, "|", 4)
		if len(parts) < 4 {
			continue
		}

		w := WindowInfo{
			AppName: parts[0],
			Title:   parts[1],
		}

		// Parse position.
		if posParts := strings.SplitN(parts[2], ",", 2); len(posParts) == 2 {
			w.Position[0], _ = strconv.Atoi(strings.TrimSpace(posParts[0]))
			w.Position[1], _ = strconv.Atoi(strings.TrimSpace(posParts[1]))
		}

		// Parse size.
		if sizeParts := strings.SplitN(parts[3], ",", 2); len(sizeParts) == 2 {
			w.Size[0], _ = strconv.Atoi(strings.TrimSpace(sizeParts[0]))
			w.Size[1], _ = strconv.Atoi(strings.TrimSpace(sizeParts[1]))
		}

		windows = append(windows, w)
	}

	return windows, nil
}

// FocusWindow brings an app to the foreground.
func (d *Darwin) FocusWindow(appName string) error {
	script := fmt.Sprintf(`
		tell application "%s"
			activate
		end tell
	`, appName)
	return runOsascript(script)
}

// Shell runs a shell command and returns its output.
func (d *Darwin) Shell(command string) (string, error) {
	cmd := exec.Command("bash", "-c", command)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	// Enforce a 30-second timeout.
	done := make(chan error, 1)
	go func() {
		done <- cmd.Run()
	}()

	select {
	case err := <-done:
		output := stdout.String()
		if stderr.Len() > 0 {
			if output != "" {
				output += "\n"
			}
			output += stderr.String()
		}
		if err != nil {
			return output, fmt.Errorf("command failed: %w\n%s", err, output)
		}
		return output, nil
	case <-time.After(30 * time.Second):
		_ = cmd.Process.Kill()
		return "", fmt.Errorf("command timed out after 30 seconds")
	}
}

// GetVolume returns the current system volume (0-100).
func (d *Darwin) GetVolume() (int, error) {
	output, err := execOsascript(`output volume of (get volume settings)`)
	if err != nil {
		return 0, err
	}
	vol, err := strconv.Atoi(strings.TrimSpace(output))
	if err != nil {
		return 0, fmt.Errorf("parse volume: %w", err)
	}
	return vol, nil
}

// SetVolume sets the system volume (0-100).
func (d *Darwin) SetVolume(level int) error {
	if level < 0 {
		level = 0
	}
	if level > 100 {
		level = 100
	}
	script := fmt.Sprintf(`set volume output volume %d`, level)
	return runOsascript(script)
}

// GetBatteryLevel returns the battery percentage.
func (d *Darwin) GetBatteryLevel() (int, error) {
	cmd := exec.Command("pmset", "-g", "batt")
	output, err := cmd.Output()
	if err != nil {
		return 0, fmt.Errorf("pmset: %w", err)
	}

	// Parse output like: "100%"
	s := string(output)
	idx := strings.Index(s, "%")
	if idx < 1 {
		return 0, fmt.Errorf("could not parse battery level")
	}

	// Find the start of the number.
	start := idx - 1
	for start > 0 && s[start-1] >= '0' && s[start-1] <= '9' {
		start--
	}
	level, err := strconv.Atoi(s[start:idx])
	if err != nil {
		return 0, fmt.Errorf("parse battery: %w", err)
	}
	return level, nil
}

// LockScreen locks the screen using pmset.
func (d *Darwin) LockScreen() error {
	return runCommand("pmset", "displaysleepnow")
}

// OpenURL opens a URL in the default browser.
func (d *Darwin) OpenURL(url string) error {
	return runCommand("open", url)
}

// Notify sends a macOS notification.
func (d *Darwin) Notify(title, message string) error {
	script := fmt.Sprintf(`display notification "%s" with title "%s"`,
		strings.ReplaceAll(message, "\"", "\\\""),
		strings.ReplaceAll(title, "\"", "\\\""),
	)
	return runOsascript(script)
}

// --- Helpers ---

func (d *Darwin) osascriptClick(action string, x, y int) error {
	script := fmt.Sprintf(`
		tell application "System Events"
			%s at {%d, %d}
		end tell
	`, action, x, y)
	return runOsascript(script)
}

func runOsascript(script string) error {
	cmd := exec.Command("osascript", "-e", script)
	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("osascript: %w: %s", err, string(output))
	}
	return nil
}

func execOsascript(script string) (string, error) {
	cmd := exec.Command("osascript", "-e", script)
	output, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("osascript: %w", err)
	}
	return strings.TrimSpace(string(output)), nil
}

func runCommand(name string, args ...string) error {
	cmd := exec.Command(name, args...)
	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("%s: %w: %s", name, err, string(output))
	}
	return nil
}

func cliclickAvailable() bool {
	_, err := exec.LookPath("cliclick")
	return err == nil
}

// runOsascriptChecked runs an osascript and wraps permission errors with a helpful message.
func runOsascriptChecked(script string) error {
	cmd := exec.Command("osascript", "-e", script)
	output, err := cmd.CombinedOutput()
	if err != nil {
		outStr := string(output)
		// Detect macOS Accessibility permission denial (error 1002).
		if strings.Contains(outStr, "1002") || strings.Contains(outStr, "not allowed to send keystrokes") {
			return fmt.Errorf("🔒 Accessibility permission required.\n\n" +
				"Fix: System Settings → Privacy & Security → Accessibility\n" +
				"→ Add your Terminal app (or iTerm) and toggle ON.\n" +
				"Then restart Djinn.\n\n" +
				"Alternatively, install cliclick: brew install cliclick")
		}
		return fmt.Errorf("osascript: %w: %s", err, outStr)
	}
	return nil
}

// keyNameToCode maps common key names to macOS key codes.
func keyNameToCode(name string) (int, bool) {
	codes := map[string]int{
		"return": 36, "enter": 36,
		"tab": 48,
		"space": 49,
		"delete": 51, "backspace": 51,
		"escape": 53, "esc": 53,
		"up": 126, "down": 125, "left": 123, "right": 124,
		"home": 115, "end": 119,
		"pageup": 116, "pagedown": 121,
		"f1": 122, "f2": 120, "f3": 99, "f4": 118,
		"f5": 96, "f6": 97, "f7": 98, "f8": 100,
		"f9": 101, "f10": 109, "f11": 103, "f12": 111,
	}
	code, ok := codes[strings.ToLower(name)]
	return code, ok
}

// keyNameToCliclick maps key names to cliclick key identifiers.
func keyNameToCliclick(name string) (string, bool) {
	keys := map[string]string{
		"return": "return", "enter": "return",
		"tab": "tab",
		"space": "space",
		"delete": "delete", "backspace": "delete",
		"escape": "esc", "esc": "esc",
		"up": "arrow-up", "down": "arrow-down",
		"left": "arrow-left", "right": "arrow-right",
		"home": "home", "end": "end",
		"pageup": "page-up", "pagedown": "page-down",
		"f1": "f1", "f2": "f2", "f3": "f3", "f4": "f4",
		"f5": "f5", "f6": "f6", "f7": "f7", "f8": "f8",
		"f9": "f9", "f10": "f10", "f11": "f11", "f12": "f12",
	}
	key, ok := keys[strings.ToLower(name)]
	return key, ok
}
