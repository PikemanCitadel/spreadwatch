package models

import "time"

// OrderBook represents a snapshot of the market for a specific pair.
type OrderBook struct {
	Symbol    string
	Exchange  string
	Asks      []PriceLevel
	Bids      []PriceLevel
	Timestamp time.Time
}

type PriceLevel struct {
	Price  float64
	Amount float64
}

func (ob *OrderBook) BestBid() float64 {
	if len(ob.Bids) == 0 {
		return 0
	}
	return ob.Bids[0].Price
}

func (ob *OrderBook) BestAsk() float64 {
	if len(ob.Asks) == 0 {
		return 0
	}
	return ob.Asks[0].Price
}
