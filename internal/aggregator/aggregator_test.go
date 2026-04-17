package aggregator

import (
	"testing"
	"spread-tracker/internal/models"
)

func TestSpreadCalculation(t *testing.T) {
	ob := &models.OrderBook{
		Symbol: "BTC/USDT",
		Bids: []models.PriceLevel{{Price: 50000.0, Amount: 1.0}},
		Asks: []models.PriceLevel{{Price: 50050.0, Amount: 1.0}},
	}

	// fmt.Printf("debug: bid %f ask %f\n", ob.BestBid(), ob.BestAsk())

	expectedSpread := 50.0
	actualSpread := ob.BestAsk() - ob.BestBid()

	if actualSpread != expectedSpread {
		t.Errorf("wanted %f, got %f", expectedSpread, actualSpread)
	}
}

func TestEmptyBook(t *testing.T) {
	ob := &models.OrderBook{}
	if ob.BestBid() != 0 || ob.BestAsk() != 0 {
		t.Error("should handle empty books by returning zero")
	}
}
