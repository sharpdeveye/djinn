// Package automation provides high-level macOS automation functions
// that use the platform abstraction layer.
package automation

import (
	"github.com/sharpdeveye/djinn/internal/platform"
)

// Screenshot captures the full screen.
func Screenshot() ([]byte, error) {
	return platform.Current.Screenshot()
}

// ScreenshotRegion captures a specific screen region.
func ScreenshotRegion(x, y, w, h int) ([]byte, error) {
	return platform.Current.ScreenshotRegion(x, y, w, h)
}

// ScreenshotForAI captures the screen resized for AI vision models (1024px wide).
func ScreenshotForAI() ([]byte, error) {
	return platform.Current.ScreenshotForAI()
}
