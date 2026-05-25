package exchange

import "context"

// OrderBook holds the best bid/ask for a symbol.
type OrderBook struct {
	Exchange string
	Symbol   string
	Bid      float64
	Ask      float64
	Latency  int64 // ms
}

type Connector interface {
	Watch(ctx context.Context, symbol string) (<-chan OrderBook, <-chan error, error)
	Name() string
}
