// Package security provides access control, rate limiting, auditing, and sandboxing.
package security

import "sync"

// Whitelist controls which Telegram user IDs are allowed to use the bot.
type Whitelist struct {
	mu    sync.RWMutex
	users map[int64]bool
}

// NewWhitelist creates a whitelist from a slice of allowed user IDs.
func NewWhitelist(userIDs []int64) *Whitelist {
	users := make(map[int64]bool, len(userIDs))
	for _, id := range userIDs {
		users[id] = true
	}
	return &Whitelist{users: users}
}

// IsAllowed returns true if the given user ID is whitelisted.
func (w *Whitelist) IsAllowed(userID int64) bool {
	w.mu.RLock()
	defer w.mu.RUnlock()
	return w.users[userID]
}

// Add adds a user ID to the whitelist.
func (w *Whitelist) Add(userID int64) {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.users[userID] = true
}

// Remove removes a user ID from the whitelist.
func (w *Whitelist) Remove(userID int64) {
	w.mu.Lock()
	defer w.mu.Unlock()
	delete(w.users, userID)
}

// List returns all whitelisted user IDs.
func (w *Whitelist) List() []int64 {
	w.mu.RLock()
	defer w.mu.RUnlock()
	ids := make([]int64, 0, len(w.users))
	for id := range w.users {
		ids = append(ids, id)
	}
	return ids
}
