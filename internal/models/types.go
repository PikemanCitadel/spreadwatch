package models

import "time"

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
