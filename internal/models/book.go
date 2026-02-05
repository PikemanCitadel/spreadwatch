package models

import "time"

type Side struct {
	Price  float64
	Amount float64
}

// OrderBook represents a snapshot. We usually care about the top of the book.
type OrderBook struct {
	Exchange string
	Symbol   string
	Asks     []Side
	Bids     []Side
	Seq      int64 // sequence number from the exchange to catch dropped packets
	TS       time.Time
}

func (b *OrderBook) BestBid() float64 {
	if len(b.Bids) == 0 {
		return 0
	}
	return b.Bids[0].Price
}

func (b *OrderBook) BestAsk() float64 {
	if len(b.Asks) == 0 {
		return 0
	}
	return b.Asks[0].Price
}
