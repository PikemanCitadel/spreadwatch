package engine

import (
	"testing"
	"github.com/alex-infra/spreadwatch/internal/models"
)

func TestCalculateSpread(t *testing.T) {
	e := &Engine{}

	a := models.OrderBook{
		Exchange: "binance",
		Symbol:   "BTCUSDT",
		Asks:     []models.Level{{Price: 50000, Amount: 1}},
		Bids:     []models.Level{{Price: 49990, Amount: 1}},
	}

	b := models.OrderBook{
		Exchange: "bybit",
		Symbol:   "BTCUSDT",
		Asks:     []models.Level{{Price: 50100, Amount: 1}},
		Bids:     []models.Level{{Price: 50050, Amount: 1}},
	}

	// test binance ask vs bybit bid
	gap := e.calculateGap(a, b)
	if gap != 50.0 {
		t.Errorf("expected 50.0 spread, got %f", gap)
	}
}

func TestEmptyBookSafety(t *testing.T) {
	e := &Engine{}
	a := models.OrderBook{Exchange: "empty"}
	b := models.OrderBook{
		Exchange: "okx",
		Asks:     []models.Level{{Price: 100, Amount: 1}},
	}

	// should not panic
	gap := e.calculateGap(a, b)
	if gap != 0 {
		t.Errorf("expected 0 for empty books, got %f", gap)
	}
}
