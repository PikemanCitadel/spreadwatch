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

