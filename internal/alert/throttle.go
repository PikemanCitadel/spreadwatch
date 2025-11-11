package alert

import (
	"sync"
	"time"
)

// Throttler ensures we don't spam webhooks for the same symbol
// if the price is jumping back and forth across the threshold.
type Throttler struct {
	mu       sync.Mutex
	lastSent map[string]time.Time
	interval time.Duration
}

func NewThrottler(interval time.Duration) *Throttler {
	return &Throttler{
		lastSent: make(map[string]time.Time),
		interval: interval,
	}
}

