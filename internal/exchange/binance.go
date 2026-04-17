package exchange

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"strconv"
	"strings"
	"time"

	"github.com/alex-infra/spreadwatch/internal/models"
	"github.com/gorilla/websocket"
)

// BinanceBookTicker represents the raw stream frame from binance
type BinanceBookTicker struct {
	UpdateID uint64 `json:"u"` // order book updateId
	Symbol   string `json:"s"` // symbol
	BidPrice string `json:"b"` // best bid price
	BidQty   string `json:"B"` // best bid qty
	AskPrice string `json:"a"` // best ask price
	AskQty   string `json:"A"` // best ask qty
}

type BinanceWatcher struct {
	symbol string
}

func NewBinance(symbol string) *BinanceWatcher {
	return &BinanceWatcher{
		symbol: strings.ToLower(strings.ReplaceAll(symbol, "/", "")),
	}
}

func (b *BinanceWatcher) Watch(ctx context.Context, ch chan<- models.BookUpdate) error {
	endpoint := fmt.Sprintf("wss://stream.binance.com:9443/ws/%s@bookTicker", b.symbol)

	for {
		log.Printf("connecting to binance: %s", endpoint)
		err := b.stream(ctx, endpoint, ch)
		if err != nil {
			log.Printf("binance error: %v", err)
		}

		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(time.Second * 2):
			// quick retry
			continue
		}
	}
}

func (b *BinanceWatcher) stream(ctx context.Context, url string, ch chan<- models.BookUpdate) error {
	conn, _, err := websocket.DefaultDialer.DialContext(ctx, url, nil)
	if err != nil {
		return err
	}
	defer conn.Close()

	for {
		var raw BinanceBookTicker
		err := conn.ReadJSON(&raw)
		if err != nil {
			return err
		}

		bid, _ := strconv.ParseFloat(raw.BidPrice, 64)
		ask, _ := strconv.ParseFloat(raw.AskPrice, 64)

		// fmt.Printf("DEBUG binance: %f - %f\n", bid, ask)

		select {
		case ch <- models.BookUpdate{
			Exchange: "binance",
			Symbol:   b.symbol,
			Bid:      bid,
			Ask:      ask,
			TS:       time.Now().UnixMilli(),
		}:
		case <-ctx.Done():
			return ctx.Err()
		}
	}
}
