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

