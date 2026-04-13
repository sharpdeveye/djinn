//go:build windows

package platform

import "fmt"

// Windows is a stub implementation for future Windows support.
type Windows struct{}

func newPlatform() Platform {
	return &Windows{}
}

var errNotImplemented = fmt.Errorf("windows support is not yet implemented")

func (w *Windows) Screenshot() ([]byte, error)                       { return nil, errNotImplemented }
func (w *Windows) ScreenshotForAI() ([]byte, error)                   { return nil, errNotImplemented }
func (w *Windows) ScreenshotRegion(x, y, wi, h int) ([]byte, error) { return nil, errNotImplemented }
func (w *Windows) Click(x, y int) error                             { return errNotImplemented }
func (w *Windows) DoubleClick(x, y int) error                       { return errNotImplemented }
func (w *Windows) RightClick(x, y int) error                        { return errNotImplemented }
func (w *Windows) MoveMouse(x, y int) error                         { return errNotImplemented }
func (w *Windows) DragMouse(x1, y1, x2, y2 int) error               { return errNotImplemented }
func (w *Windows) TypeText(text string) error                       { return errNotImplemented }
func (w *Windows) KeyPress(key string) error                        { return errNotImplemented }
func (w *Windows) HotKey(modifiers []string, key string) error       { return errNotImplemented }
func (w *Windows) GetClipboard() (string, error)                    { return "", errNotImplemented }
func (w *Windows) SetClipboard(text string) error                   { return errNotImplemented }
func (w *Windows) ListWindows() ([]WindowInfo, error)               { return nil, errNotImplemented }
func (w *Windows) FocusWindow(appName string) error                 { return errNotImplemented }
func (w *Windows) Shell(command string) (string, error)             { return "", errNotImplemented }
func (w *Windows) GetVolume() (int, error)                          { return 0, errNotImplemented }
func (w *Windows) SetVolume(level int) error                        { return errNotImplemented }
func (w *Windows) GetBatteryLevel() (int, error)                    { return 0, errNotImplemented }
func (w *Windows) LockScreen() error                                { return errNotImplemented }
func (w *Windows) OpenURL(url string) error                         { return errNotImplemented }
func (w *Windows) Notify(title, message string) error               { return errNotImplemented }
