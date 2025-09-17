package models

import "time"

type Side struct {
	Price  float64
	Amount float64
}

type OrderBook struct {
	Exchange string
	Symbol   string
	Asks     []Side
	Bids     []Side
	Time     time.Time
}
