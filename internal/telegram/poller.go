package telegram

import (
	"log"
	"time"
)

// UpdateHandler is a function that processes a single Telegram update.
type UpdateHandler func(update Update)

// Poller continuously fetches updates from Telegram using long polling.
type Poller struct {
	client  *Client
	handler UpdateHandler
	offset  int64
	timeout int
	stop    chan struct{}
	done    chan struct{}
}

// NewPoller creates a new long-polling update fetcher.
func NewPoller(client *Client, handler UpdateHandler) *Poller {
	return &Poller{
		client:  client,
		handler: handler,
		offset:  0,
		timeout: 30, // 30-second long poll
		stop:    make(chan struct{}),
		done:    make(chan struct{}),
	}
}

// Start begins the polling loop in a blocking fashion.
// Call Stop() from another goroutine to shut down gracefully.
func (p *Poller) Start() {
	defer close(p.done)
	log.Println("[poller] Starting long-poll loop...")

	for {
		select {
		case <-p.stop:
			log.Println("[poller] Stopped.")
			return
		default:
		}

		updates, err := p.client.GetUpdates(p.offset, p.timeout)
		if err != nil {
			log.Printf("[poller] Error fetching updates: %v", err)
			// Back off on error to avoid hammering the API.
			select {
			case <-p.stop:
				return
			case <-time.After(5 * time.Second):
			}
			continue
		}

		for _, update := range updates {
			p.offset = update.UpdateID + 1
			p.handler(update)
		}
	}
}

// Stop signals the poller to shut down gracefully.
func (p *Poller) Stop() {
	close(p.stop)
	<-p.done
}
