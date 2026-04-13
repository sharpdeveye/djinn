package ai

import "sync"

// Memory maintains per-user conversation history.
type Memory struct {
	mu       sync.RWMutex
	sessions map[int64][]Message // keyed by user ID
	maxLen   int                  // max messages per session
}

// NewMemory creates a new conversation memory store.
func NewMemory(maxMessagesPerSession int) *Memory {
	return &Memory{
		sessions: make(map[int64][]Message),
		maxLen:   maxMessagesPerSession,
	}
}

// Add appends a message to a user's conversation history.
func (m *Memory) Add(userID int64, msg Message) {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.sessions[userID] = append(m.sessions[userID], msg)

	// Trim if exceeding max length (keep system message + recent).
	if len(m.sessions[userID]) > m.maxLen {
		msgs := m.sessions[userID]
		// Keep the first message (system prompt) and the most recent ones.
		kept := make([]Message, 0, m.maxLen)
		if msgs[0].Role == RoleSystem {
			kept = append(kept, msgs[0])
			kept = append(kept, msgs[len(msgs)-(m.maxLen-1):]...)
		} else {
			kept = append(kept, msgs[len(msgs)-m.maxLen:]...)
		}
		m.sessions[userID] = kept
	}
}

// Get returns the conversation history for a user.
func (m *Memory) Get(userID int64) []Message {
	m.mu.RLock()
	defer m.mu.RUnlock()

	msgs := m.sessions[userID]
	if msgs == nil {
		return nil
	}

	// Return a copy to prevent race conditions.
	result := make([]Message, len(msgs))
	copy(result, msgs)
	return result
}

// Clear removes a user's conversation history.
func (m *Memory) Clear(userID int64) {
	m.mu.Lock()
	defer m.mu.Unlock()
	delete(m.sessions, userID)
}

// HasHistory returns true if the user has existing conversation history.
func (m *Memory) HasHistory(userID int64) bool {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return len(m.sessions[userID]) > 0
}
