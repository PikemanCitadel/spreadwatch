package exchange

import "context"

type OrderBook struct {
	Exchange string
	Symbol   string
	Bid      float64
	Ask      float64
}

type Connector interface {
	Watch(ctx context.Context, symbol string) (<-chan OrderBook, error)
	Name() string
}
