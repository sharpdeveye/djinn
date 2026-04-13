// Package plugin provides a simple script-based plugin system.
package plugin

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// Plugin represents an external plugin that extends Djinn.
type Plugin struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	Command     string `json:"command"`     // Telegram command to trigger it
	ScriptPath  string `json:"script_path"` // Path to the script to execute
	Type        string `json:"type"`        // "shell", "python", "applescript"
}

// Loader discovers and manages plugins.
type Loader struct {
	pluginDir string
	plugins   map[string]*Plugin
}

// NewLoader creates a plugin loader that scans the given directory.
func NewLoader(pluginDir string) *Loader {
	return &Loader{
		pluginDir: pluginDir,
		plugins:   make(map[string]*Plugin),
	}
}

// Load scans the plugin directory and loads all plugin manifests.
func (l *Loader) Load() error {
	if _, err := os.Stat(l.pluginDir); os.IsNotExist(err) {
		return nil // No plugins directory — that's fine.
	}

	entries, err := os.ReadDir(l.pluginDir)
	if err != nil {
		return fmt.Errorf("read plugin dir: %w", err)
	}

	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}

		manifestPath := filepath.Join(l.pluginDir, entry.Name(), "plugin.json")
		if _, err := os.Stat(manifestPath); os.IsNotExist(err) {
			continue
		}

		data, err := os.ReadFile(manifestPath)
		if err != nil {
			continue
		}

		var plugin Plugin
		if err := json.Unmarshal(data, &plugin); err != nil {
			continue
		}

		// Resolve script path relative to plugin directory.
		if !filepath.IsAbs(plugin.ScriptPath) {
			plugin.ScriptPath = filepath.Join(l.pluginDir, entry.Name(), plugin.ScriptPath)
		}

		l.plugins[plugin.Command] = &plugin
	}

	return nil
}

// Get returns a plugin by its command name.
func (l *Loader) Get(command string) (*Plugin, bool) {
	p, ok := l.plugins[command]
	return p, ok
}

// List returns all loaded plugins.
func (l *Loader) List() []*Plugin {
	result := make([]*Plugin, 0, len(l.plugins))
	for _, p := range l.plugins {
		result = append(result, p)
	}
	return result
}

// Execute runs a plugin script and returns its output.
func (l *Loader) Execute(p *Plugin, args string) (string, error) {
	var cmd *exec.Cmd

	switch p.Type {
	case "shell", "bash":
		cmd = exec.Command("bash", p.ScriptPath, args)
	case "python":
		cmd = exec.Command("python3", p.ScriptPath, args)
	case "applescript":
		cmd = exec.Command("osascript", p.ScriptPath, args)
	default:
		// Try to execute directly.
		cmd = exec.Command(p.ScriptPath, args)
	}

	output, err := cmd.CombinedOutput()
	if err != nil {
		return string(output), fmt.Errorf("plugin %s: %w", p.Name, err)
	}

	return strings.TrimSpace(string(output)), nil
}
