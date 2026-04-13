// Package platform provides a cross-platform abstraction for OS-level operations.
// Each supported OS implements this interface in a build-tagged file.
package platform

// Platform defines the contract for OS-level operations.
type Platform interface {
	// Screenshot captures the entire screen and returns JPEG bytes.
	Screenshot() ([]byte, error)

	// ScreenshotForAI captures the screen resized for AI vision (1024px wide).
	ScreenshotForAI() ([]byte, error)

	// ScreenshotRegion captures a specific screen region.
	ScreenshotRegion(x, y, w, h int) ([]byte, error)

	// Click performs a left mouse click at the given coordinates.
	Click(x, y int) error

	// DoubleClick performs a double click at the given coordinates.
	DoubleClick(x, y int) error

	// RightClick performs a right click at the given coordinates.
	RightClick(x, y int) error

	// MoveMouse moves the mouse cursor to the given coordinates.
	MoveMouse(x, y int) error

	// DragMouse drags from (x1,y1) to (x2,y2).
	DragMouse(x1, y1, x2, y2 int) error

	// TypeText types the given text string.
	TypeText(text string) error

	// KeyPress presses a single key (e.g., "return", "escape", "tab").
	KeyPress(key string) error

	// HotKey presses a key combination (e.g., HotKey("command", "c") for Cmd+C).
	HotKey(modifiers []string, key string) error

	// GetClipboard returns the current clipboard text content.
	GetClipboard() (string, error)

	// SetClipboard sets the clipboard text content.
	SetClipboard(text string) error

	// ListWindows returns information about all visible windows.
	ListWindows() ([]WindowInfo, error)

	// FocusWindow brings the specified application to the foreground.
	FocusWindow(appName string) error

	// Shell executes a shell command and returns its output.
	Shell(command string) (string, error)

	// GetVolume returns the current system volume (0-100).
	GetVolume() (int, error)

	// SetVolume sets the system volume (0-100).
	SetVolume(level int) error

	// GetBatteryLevel returns the battery percentage.
	GetBatteryLevel() (int, error)

	// LockScreen locks the screen.
	LockScreen() error

	// OpenURL opens a URL in the default browser.
	OpenURL(url string) error

	// Notify sends a macOS notification.
	Notify(title, message string) error
}

// WindowInfo holds information about a visible window.
type WindowInfo struct {
	AppName  string
	Title    string
	PID      int
	Position [2]int // x, y
	Size     [2]int // width, height
}

// Current returns the Platform implementation for the current OS.
// This is set by the build-tagged files (darwin.go, windows.go).
var Current Platform

func init() {
	Current = newPlatform()
}
