package engine

import (
	"testing"
	"github.com/alex-infra/spreadwatch/internal/models"
)

func TestCalculateSpread(t *testing.T) {
	e := &Engine{}

	a := models.OrderBook{
		Exchange: "ex1",
		Asks:     []models.Level{{Price: 100, Amount: 1}},
		Bids:     []models.Level{{Price: 99, Amount: 1}},
	}

	b := models.OrderBook{
		Exchange: "ex2",
		Asks:     []models.Level{{Price: 102, Amount: 1}},
		Bids:     []models.Level{{Price: 101, Amount: 1}},
	}

	spread := e.calculateGap(a, b)
	if spread != 1.0 {
		t.Errorf("expected 1.0, got %f", spread)
	}
}
