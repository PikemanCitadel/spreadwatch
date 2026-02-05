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

