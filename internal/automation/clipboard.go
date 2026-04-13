package automation

import (
	"github.com/sharpdeveye/djinn/internal/platform"
)

// GetClipboard returns the current clipboard text content.
func GetClipboard() (string, error) {
	return platform.Current.GetClipboard()
}

// SetClipboard sets the clipboard text content.
func SetClipboard(text string) error {
	return platform.Current.SetClipboard(text)
}
