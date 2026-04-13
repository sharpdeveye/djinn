package automation

import (
	"fmt"

	"github.com/sharpdeveye/djinn/internal/platform"
)

// GetVolume returns the current system volume.
func GetVolume() (int, error) {
	return platform.Current.GetVolume()
}

// SetVolume sets the system volume (0-100).
func SetVolume(level int) error {
	return platform.Current.SetVolume(level)
}

// GetBatteryLevel returns the battery percentage.
func GetBatteryLevel() (int, error) {
	return platform.Current.GetBatteryLevel()
}

// LockScreen locks the screen.
func LockScreen() error {
	return platform.Current.LockScreen()
}

// OpenURL opens a URL in the default browser.
func OpenURL(url string) error {
	return platform.Current.OpenURL(url)
}

// Notify sends a system notification.
func Notify(title, message string) error {
	return platform.Current.Notify(title, message)
}

// SystemInfo gathers system information and returns a formatted string.
func SystemInfo() string {
	vol, volErr := GetVolume()
	batt, battErr := GetBatteryLevel()

	info := "*🖥️ System Info*\n\n"

	if battErr == nil {
		icon := "🔋"
		if batt < 20 {
			icon = "🪫"
		}
		info += fmt.Sprintf("• %s Battery: %d%%\n", icon, batt)
	}

	if volErr == nil {
		icon := "🔊"
		if vol == 0 {
			icon = "🔇"
		} else if vol < 30 {
			icon = "🔈"
		}
		info += fmt.Sprintf("• %s Volume: %d%%\n", icon, vol)
	}

	return info
}
