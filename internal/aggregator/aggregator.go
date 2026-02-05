package aggregator

import (
	"fmt"
	"sync"
	"time"
)

type Quote struct {
	Exchange string
	Bid      float64
	Ask      float64
	LastSeen time.Time
}

type Aggregator struct {
	mu     sync.RWMutex
	quotes map[string]map[string]Quote
}

