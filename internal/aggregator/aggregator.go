package aggregator

import (
	"fmt"
	"sync"
	"time"
)

type Quote struct {
	Exchange string
	Bid      float64
	Ask      float64
	LastSeen time.Time
}

type Aggregator struct {
	mu     sync.RWMutex
	quotes map[string]map[string]Quote
}

func New() *Aggregator {
	return &Aggregator{
		quotes: make(map[string]map[string]Quote),
	}
}

func (a *Aggregator) Update(exchange, symbol string, bid, ask float64) {
	a.mu.Lock()
	defer a.mu.Unlock()

	if _, ok := a.quotes[symbol]; !ok {
		a.quotes[symbol] = make(map[string]Quote)
	}

	a.quotes[symbol][exchange] = Quote{
		Exchange: exchange,
		Bid:      bid,
		Ask:      ask,
		LastSeen: time.Now(),
	}
}

