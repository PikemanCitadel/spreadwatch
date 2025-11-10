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

