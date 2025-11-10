package exchange

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/gorilla/websocket"
	"strconv"
)

type Binance struct{}

func (b *Binance) Name() string { return "binance" }

func (b *Binance) Watch(ctx context.Context, symbol string) (<-chan OrderBook, <-chan error, error) {
	ch := make(chan OrderBook)
	errCh := make(chan error)

	go func() {
		url := fmt.Sprintf("wss://stream.binance.com:9443/ws/%s@bookTicker", symbol)
		c, _, err := websocket.DefaultDialer.Dial(url, nil)
		if err != nil {
			errCh <- err
			return
		}
		defer c.Close()

		for {
			_, msg, err := c.ReadMessage()
			if err != nil {
				errCh <- err
				return
			}

			var raw map[string]interface{}
			json.Unmarshal(msg, &raw)

			bid, _ := strconv.ParseFloat(raw["b"].(string), 64)
			ask, _ := strconv.ParseFloat(raw["a"].(string), 64)

			ch <- OrderBook{
				Exchange: "binance",
				Symbol:   symbol,
				Bid:      bid,
				Ask:      ask,
			}
		}
	}()

	return ch, errCh, nil
}
