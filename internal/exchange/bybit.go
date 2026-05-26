package exchange

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"strconv"
	"time"

	"github.com/alex-infra/spreadwatch/internal/models"
	"github.com/gorilla/websocket"
)

type bybitFrame struct {
	Topic string `json:"topic"`
	Data  struct {
		Symbol string   `json:"s"`
		Bids   [][]string `json:"b"` // [price, size]
		Asks   [][]string `json:"a"`
	} `json:"data"`
	Ts int64 `json:"ts"`
}

type BybitWatcher struct {
	symbol string
}

func NewBybit(symbol string) *BybitWatcher {
	return &BybitWatcher{symbol: symbol}
}

func (w *BybitWatcher) Watch(ctx context.Context, ch chan<- models.BookUpdate) error {
	// bybit uses linear for basically everything now
	url := "wss://stream.bybit.com/v5/public/linear"

	for {
		conn, _, err := websocket.DefaultDialer.DialContext(ctx, url, nil)
		if err != nil {
			return err
		}

		sub := map[string]interface{}{
			"op":   "subscribe",
			"args": []string{fmt.Sprintf("orderbook.1.%s", w.symbol)},
		}
		if err := conn.WriteJSON(sub); err != nil {
			conn.Close()
			return err
		}

		for {
			var frame bybitFrame
			if err := conn.ReadJSON(&frame); err != nil {
				log.Printf("bybit read err: %v", err)
				conn.Close()
				break
			}

			if len(frame.Data.Bids) == 0 || len(frame.Data.Asks) == 0 {
				continue
			}

			bid, _ := strconv.ParseFloat(frame.Data.Bids[0][0], 64)
			ask, _ := strconv.ParseFloat(frame.Data.Asks[0][0], 64)

			ch <- models.BookUpdate{
				Exchange: "bybit",
				Symbol:   w.symbol,
				Bid:      bid,
				Ask:      ask,
				TS:       frame.Ts,
			}
		}

		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(time.Second * 5):
		}
	}
}
