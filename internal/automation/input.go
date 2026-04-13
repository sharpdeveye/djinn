package automation

import (
	"github.com/sharpdeveye/djinn/internal/platform"
)

// Click performs a left click at (x, y).
func Click(x, y int) error {
	return platform.Current.Click(x, y)
}

// DoubleClick performs a double click at (x, y).
func DoubleClick(x, y int) error {
	return platform.Current.DoubleClick(x, y)
}

// RightClick performs a right click at (x, y).
func RightClick(x, y int) error {
	return platform.Current.RightClick(x, y)
}

// MoveMouse moves the cursor to (x, y).
func MoveMouse(x, y int) error {
	return platform.Current.MoveMouse(x, y)
}

// DragMouse drags from (x1,y1) to (x2,y2).
func DragMouse(x1, y1, x2, y2 int) error {
	return platform.Current.DragMouse(x1, y1, x2, y2)
}

// TypeText types the given text.
func TypeText(text string) error {
	return platform.Current.TypeText(text)
}

// KeyPress presses a single key.
func KeyPress(key string) error {
	return platform.Current.KeyPress(key)
}

// HotKey presses a key combination.
func HotKey(modifiers []string, key string) error {
	return platform.Current.HotKey(modifiers, key)
}
