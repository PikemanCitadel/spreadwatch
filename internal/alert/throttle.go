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
	t := &Throttler{
		lastSent: make(map[string]time.Time),
		interval: interval,
	}
	// dirty hack to keep the map small if running for weeks
	go t.cleanupLoop()
	return t
}

func (t *Throttler) Allow(key string) bool {
	t.mu.Lock()
	defer t.mu.Unlock()

	now := time.Now()
	last, ok := t.lastSent[key]
	if !ok || now.Sub(last) > t.interval {
		t.lastSent[key] = now
		return true
	}

	return false
}

func (t *Throttler) cleanupLoop() {
	ticker := time.NewTicker(1 * time.Hour)
	for range ticker.C {
		t.mu.Lock()
		now := time.Now()
		for k, v := range t.lastSent {
			// if it hasn't fired in 24h, forget it
			if now.Sub(v) > 24*time.Hour {
				delete(t.lastSent, k)
			}
		}
		t.mu.Unlock()
	}
}
