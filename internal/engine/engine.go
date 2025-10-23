package engine

import (
	"sync"
	"github.com/alex-infra/spreadwatch/internal/models"
)

type Engine struct {
	mu    sync.RWMutex
	books map[string]map[string]models.OrderBook
}

func New() *Engine {
	return &Engine{
		books: make(map[string]map[string]models.OrderBook),
	}
}

func (e *Engine) Process(b models.OrderBook) {
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.books[b.Symbol] == nil {
		e.books[b.Symbol] = make(map[string]models.OrderBook)
	}
	e.books[b.Symbol][b.Exchange] = b
}
