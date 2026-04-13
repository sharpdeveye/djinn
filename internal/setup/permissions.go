package setup

import (
	"fmt"
	"os/exec"
	"runtime"
	"strings"
)

// CheckPermissions verifies that Djinn has the required macOS permissions.
// Returns a list of missing permissions.
func CheckPermissions() []string {
	if runtime.GOOS != "darwin" {
		return nil // Only macOS needs these checks.
	}

	var missing []string

	if !hasAccessibilityPermission() {
		missing = append(missing, "Accessibility")
	}

	if !hasScreenRecordingPermission() {
		missing = append(missing, "Screen Recording")
	}

	return missing
}

// PrintPermissionGuide displays instructions for granting missing permissions.
func PrintPermissionGuide(missing []string) {
	if len(missing) == 0 {
		return
	}

	fmt.Println()
	fmt.Println("⚠️  Missing macOS permissions:")
	fmt.Println()

	for _, perm := range missing {
		fmt.Printf("   ❌ %s\n", perm)
	}

	fmt.Println()
	fmt.Println("   To grant permissions:")
	fmt.Println("   1. Open System Settings → Privacy & Security")
	fmt.Println("   2. For each missing permission:")
	fmt.Println("      - Find the permission category on the left")
	fmt.Println("      - Click the + button")
	fmt.Println("      - Add the Terminal (or iTerm) application")
	fmt.Println("   3. Restart Djinn after granting permissions")
	fmt.Println()
}

// hasAccessibilityPermission checks if the process has accessibility access.
func hasAccessibilityPermission() bool {
	// Use AppleScript to check; if it fails, we likely don't have permission.
	cmd := exec.Command("osascript", "-e", `tell application "System Events" to get name of first process`)
	output, err := cmd.CombinedOutput()
	if err != nil {
		return false
	}
	return strings.TrimSpace(string(output)) != ""
}

// hasScreenRecordingPermission checks if the process can capture the screen.
func hasScreenRecordingPermission() bool {
	// Try a minimal screencapture. If it succeeds, we have permission.
	cmd := exec.Command("screencapture", "-x", "-t", "jpg", "/dev/null")
	err := cmd.Run()
	return err == nil
}
