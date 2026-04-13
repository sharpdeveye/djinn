package automation

import (
	"fmt"
	"sync"
	"time"
)

// Action represents a recorded automation action.
type Action struct {
	Type      string    `json:"type"`      // "click", "type", "key", etc.
	Args      []string  `json:"args"`      // action arguments
	Timestamp time.Time `json:"timestamp"` // when the action was recorded
	Delay     time.Duration `json:"delay"` // delay since previous action
}

// Session represents a recorded automation session.
type Session struct {
	Name      string    `json:"name"`
	Actions   []Action  `json:"actions"`
	StartedAt time.Time `json:"started_at"`
}

// Recorder records and replays automation sessions.
type Recorder struct {
	mu        sync.Mutex
	recording bool
	session   *Session
	lastTime  time.Time
}

// NewRecorder creates a new session recorder.
func NewRecorder() *Recorder {
	return &Recorder{}
}

// IsRecording returns true if a recording is in progress.
func (r *Recorder) IsRecording() bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.recording
}

// Start begins recording a new session.
func (r *Recorder) Start(name string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if r.recording {
		return fmt.Errorf("already recording")
	}

	now := time.Now()
	r.recording = true
	r.lastTime = now
	r.session = &Session{
		Name:      name,
		Actions:   make([]Action, 0),
		StartedAt: now,
	}

	return nil
}

// Record adds an action to the current recording.
func (r *Recorder) Record(actionType string, args ...string) {
	r.mu.Lock()
	defer r.mu.Unlock()

	if !r.recording {
		return
	}

	now := time.Now()
	delay := now.Sub(r.lastTime)
	r.lastTime = now

	r.session.Actions = append(r.session.Actions, Action{
		Type:      actionType,
		Args:      args,
		Timestamp: now,
		Delay:     delay,
	})
}

// Stop stops recording and returns the session.
func (r *Recorder) Stop() (*Session, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	if !r.recording {
		return nil, fmt.Errorf("not recording")
	}

	r.recording = false
	session := r.session
	r.session = nil
	return session, nil
}

// Replay executes all actions in a recorded session with original timing.
func Replay(session *Session) error {
	for i, action := range session.Actions {
		// Wait for the recorded delay (skip first action's delay).
		if i > 0 && action.Delay > 0 {
			time.Sleep(action.Delay)
		}

		if err := executeAction(action); err != nil {
			return fmt.Errorf("action %d (%s): %w", i+1, action.Type, err)
		}
	}
	return nil
}

func executeAction(a Action) error {
	switch a.Type {
	case "click":
		if len(a.Args) >= 2 {
			x, y := parseCoords(a.Args[0], a.Args[1])
			return Click(x, y)
		}
	case "doubleclick":
		if len(a.Args) >= 2 {
			x, y := parseCoords(a.Args[0], a.Args[1])
			return DoubleClick(x, y)
		}
	case "type":
		if len(a.Args) >= 1 {
			return TypeText(a.Args[0])
		}
	case "key":
		if len(a.Args) >= 1 {
			return KeyPress(a.Args[0])
		}
	case "focus":
		if len(a.Args) >= 1 {
			return FocusWindow(a.Args[0])
		}
	}
	return nil
}

func parseCoords(xStr, yStr string) (int, int) {
	x, y := 0, 0
	fmt.Sscanf(xStr, "%d", &x)
	fmt.Sscanf(yStr, "%d", &y)
	return x, y
}
