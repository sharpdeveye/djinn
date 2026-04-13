package automation

import (
	"fmt"
	"strings"

	"github.com/sharpdeveye/djinn/internal/platform"
)

// ListWindows returns all visible windows.
func ListWindows() ([]platform.WindowInfo, error) {
	return platform.Current.ListWindows()
}

// FocusWindow brings an app to the foreground.
func FocusWindow(appName string) error {
	return platform.Current.FocusWindow(appName)
}

// FormatWindowList creates a readable string of all windows.
func FormatWindowList(windows []platform.WindowInfo) string {
	if len(windows) == 0 {
		return "No visible windows found."
	}

	var b strings.Builder
	b.WriteString(fmt.Sprintf("*🪟 Visible Windows (%d)*\n\n", len(windows)))

	for i, w := range windows {
		title := w.Title
		if len(title) > 40 {
			title = title[:37] + "..."
		}
		if title == "" {
			title = "(untitled)"
		}
		b.WriteString(fmt.Sprintf("%d. *%s* — %s\n   Position: %d,%d  Size: %dx%d\n",
			i+1, w.AppName, title,
			w.Position[0], w.Position[1],
			w.Size[0], w.Size[1],
		))
	}

	return b.String()
}
