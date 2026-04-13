// Package scheduler provides a simple cron-like job scheduler.
package scheduler

import (
	"fmt"
	"log"
	"sync"
	"time"
)

// Job represents a scheduled automation task.
type Job struct {
	Name     string `json:"name"`
	Schedule string `json:"schedule"` // Simple format: "every 5m", "every 1h", "daily 09:00"
	Recipe   string `json:"recipe"`   // Recipe name to execute
	Enabled  bool   `json:"enabled"`
}

// Scheduler manages recurring jobs.
type Scheduler struct {
	mu      sync.Mutex
	jobs    []*Job
	stop    chan struct{}
	running bool
	execute func(recipeName string) error
}

// NewScheduler creates a new job scheduler.
func NewScheduler(executeFn func(recipeName string) error) *Scheduler {
	return &Scheduler{
		jobs:    make([]*Job, 0),
		stop:    make(chan struct{}),
		execute: executeFn,
	}
}

// AddJob adds a new scheduled job.
func (s *Scheduler) AddJob(job *Job) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.jobs = append(s.jobs, job)
}

// ListJobs returns all scheduled jobs.
func (s *Scheduler) ListJobs() []*Job {
	s.mu.Lock()
	defer s.mu.Unlock()
	result := make([]*Job, len(s.jobs))
	copy(result, s.jobs)
	return result
}

// RemoveJob removes a job by name.
func (s *Scheduler) RemoveJob(name string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	for i, job := range s.jobs {
		if job.Name == name {
			s.jobs = append(s.jobs[:i], s.jobs[i+1:]...)
			return true
		}
	}
	return false
}

// Start begins the scheduler loop.
func (s *Scheduler) Start() {
	s.running = true
	go s.loop()
}

// Stop shuts down the scheduler.
func (s *Scheduler) Stop() {
	if s.running {
		close(s.stop)
		s.running = false
	}
}

func (s *Scheduler) loop() {
	ticker := time.NewTicker(1 * time.Minute)
	defer ticker.Stop()

	for {
		select {
		case <-s.stop:
			return
		case now := <-ticker.C:
			s.tick(now)
		}
	}
}

func (s *Scheduler) tick(now time.Time) {
	s.mu.Lock()
	jobs := make([]*Job, len(s.jobs))
	copy(jobs, s.jobs)
	s.mu.Unlock()

	for _, job := range jobs {
		if !job.Enabled {
			continue
		}
		if shouldRun(job.Schedule, now) {
			log.Printf("[scheduler] Running job: %s (recipe: %s)", job.Name, job.Recipe)
			if err := s.execute(job.Recipe); err != nil {
				log.Printf("[scheduler] Job %s failed: %v", job.Name, err)
			}
		}
	}
}

// shouldRun checks if a job should run at the given time.
// Supports: "every 5m", "every 1h", "daily HH:MM"
func shouldRun(schedule string, now time.Time) bool {
	// Simple implementation — checks daily schedules at the matching minute.
	if len(schedule) > 6 && schedule[:6] == "daily " {
		timeStr := schedule[6:]
		target, err := time.Parse("15:04", timeStr)
		if err != nil {
			return false
		}
		return now.Hour() == target.Hour() && now.Minute() == target.Minute()
	}
	// "every Xm" — runs every X minutes at minute boundaries.
	if len(schedule) > 6 && schedule[:6] == "every " {
		rest := schedule[6:]
		if rest[len(rest)-1] == 'm' {
			var minutes int
			_, err := fmt.Sscanf(rest, "%dm", &minutes)
			if err != nil || minutes <= 0 {
				return false
			}
			return now.Minute()%minutes == 0
		}
		if rest[len(rest)-1] == 'h' {
			var hours int
			_, err := fmt.Sscanf(rest, "%dh", &hours)
			if err != nil || hours <= 0 {
				return false
			}
			return now.Hour()%hours == 0 && now.Minute() == 0
		}
	}
	return false
}
