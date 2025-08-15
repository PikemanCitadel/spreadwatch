package exchange

import "context"

type OrderBook struct {
	Exchange string
	Symbol   string
	Bid      float64
	Ask      float64
}

