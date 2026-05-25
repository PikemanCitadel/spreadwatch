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

