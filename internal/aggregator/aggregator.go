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

func (a *Aggregator) GetArb(symbol string) {
	a.mu.RLock()
	defer a.mu.RUnlock()

	qs := a.quotes[symbol]
	if len(qs) < 2 {
		return
	}

	for e1, q1 := range qs {
		for e2, q2 := range qs {
			if e1 == e2 {
				continue
			}

			// can we buy on e1 and sell on e2?
			if q2.Bid > q1.Ask {
				diff := q2.Bid - q1.Ask
				pct := (diff / q1.Ask) * 100
				fmt.Printf("[ARB] %s: Buy %s (%.2f) -> Sell %s (%.2f) | Profit: %.2f (%.2f%%)\n", 
					symbol, e1, q1.Ask, e2, q2.Bid, diff, pct)
			}
		}
	}
}
