package exchange

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/alex-infra/spreadwatch/internal/models"
	"github.com/gorilla/websocket"
)

type BinanceWatcher struct {
	symbol string
}

func NewBinance(symbol string) *BinanceWatcher {
	return &BinanceWatcher{
		symbol: strings.ToLower(symbol),
	}
}

func (b *BinanceWatcher) Watch(ctx context.Context, ch chan<- models.BookUpdate) error {
	url := fmt.Sprintf("wss://stream.binance.com:9443/ws/%s@bookTicker", b.symbol)
	conn, _, err := websocket.DefaultDialer.DialContext(ctx, url, nil)
	if err != nil {
		return err
	}
	defer conn.Close()

	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
			var msg map[string]interface{}
			err := conn.ReadJSON(&msg)
			if err != nil {
				return err
			}
			// TODO: map msg to models.BookUpdate
		}
	}
}
