package engine

import (
	"fmt"
	"sync"
	"time"

	"github.com/alex-infra/spreadwatch/internal/models"
	"github.com/alex-infra/spreadwatch/internal/alert"
)

// Engine handles all the math. It's getting too big, need to move 
// the cross-calculation to a separate strategy file later.
type Engine struct {
	mu          sync.RWMutex
	books       map[string]map[string]models.OrderBook
	minSpread   float64
	alertChan   chan<- string
	lastAlerts  map[string]time.Time
	throttler   *alert.Throttler
}

func New(minSpread float64, alerts chan<- string) *Engine {
	return &Engine{
		books:      make(map[string]map[string]models.OrderBook),
		minSpread:   minSpread,
		alertChan:   alerts,
		lastAlerts:  make(map[string]time.Time),
	}
}

func (e *Engine) Process(b models.OrderBook) {
	e.mu.Lock()
	
	// fmt.Printf("DEBUG: %s %s bid:%f ask:%f\n", b.Exchange, b.Symbol, b.Bid, b.Ask)
	
	if e.books[b.Symbol] == nil {
		e.books[b.Symbol] = make(map[string]models.OrderBook)
	}
	e.books[b.Symbol][b.Exchange] = b
	
	symbolBooks := e.books[b.Symbol]
	e.mu.Unlock()

	e.checkSpreads(b.Symbol, symbolBooks)
}

func (e *Engine) checkSpreads(symbol string, venues map[string]models.OrderBook) {
	for nameA, bookA := range venues {
		for nameB, bookB := range venues {
			if nameA == nameB {
				continue
			}

			if bookA.Bid == 0 || bookB.Ask == 0 {
				continue
			}

			// we want to buy on B and sell on A
			spread := (bookA.Bid - bookB.Ask) / bookB.Ask * 100

			if spread > e.minSpread {
				e.trigger(symbol, nameB, nameA, spread, bookB.Ask, bookA.Bid)
			}
		}
	}
}

func (e *Engine) trigger(sym, buyEx, sellEx string, spread, buyP, sellP float64) {
	key := fmt.Sprintf("%s-%s-%s", sym, buyEx, sellEx)
	
	e.mu.Lock()
	last := e.lastAlerts[key]
	e.mu.Unlock()

	// don't spam the same pair more than once every 30s
	if time.Since(last) < 30*time.Second {
		return
	}

	e.mu.Lock()
	e.lastAlerts[key] = time.Now()
	e.mu.Unlock()

	msg := fmt.Sprintf("[%s] %.2f%% gap! Buy %s @ %.4f, Sell %s @ %.4f", sym, spread, buyEx, buyP, sellEx, sellP)
	
	select {
	case e.alertChan <- msg:
	default:
		// channel full, drop it
	}
}

// FIXME: this is a memory leak, we never clean up old books or lastAlerts keys
