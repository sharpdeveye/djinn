package config

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

// Exists returns true if the encrypted config file exists.
func Exists() bool {
	_, err := os.Stat(ConfigPath())
	return err == nil
}

// Save encrypts and writes the config to disk with 0600 permissions.
func Save(cfg *Config, passphrase string) error {
	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return fmt.Errorf("marshal config: %w", err)
	}

	key := DeriveKey(passphrase)
	encrypted, err := Encrypt(data, key)
	if err != nil {
		return fmt.Errorf("encrypt config: %w", err)
	}

	dir := filepath.Dir(ConfigPath())
	if err := os.MkdirAll(dir, 0700); err != nil {
		return fmt.Errorf("create config dir: %w", err)
	}

	if err := os.WriteFile(ConfigPath(), encrypted, 0600); err != nil {
		return fmt.Errorf("write config: %w", err)
	}

	return nil
}

// Load decrypts and reads the config from disk.
func Load(passphrase string) (*Config, error) {
	data, err := os.ReadFile(ConfigPath())
	if err != nil {
		return nil, fmt.Errorf("read config: %w", err)
	}

	key := DeriveKey(passphrase)
	decrypted, err := Decrypt(data, key)
	if err != nil {
		return nil, err
	}

	var cfg Config
	if err := json.Unmarshal(decrypted, &cfg); err != nil {
		return nil, fmt.Errorf("unmarshal config: %w", err)
	}

	return &cfg, nil
}

// SavePlaintext writes config as plain JSON (for debugging only).
// The file still gets 0600 permissions.
func SavePlaintext(cfg *Config, path string) error {
	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return fmt.Errorf("marshal config: %w", err)
	}

	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return fmt.Errorf("create dir: %w", err)
	}

	return os.WriteFile(path, data, 0600)
}
