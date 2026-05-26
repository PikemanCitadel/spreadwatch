package exchange

import (
	"context"
	"errors"
	"github.com/alex-infra/spreadwatch/internal/models"
)

var (
	ErrRateLimit = errors.New("hit exchange rate limit")
	ErrAuth      = errors.New("authentication failed")
)

// Client handles the connection to a single venue.
type Client interface {
	Name() string
	// Subscribe opens a websocket and streams book updates.
	// It should handle reconnection internally unless context is canceled.
	Subscribe(ctx context.Context, symbols []string) (<-chan models.OrderBook, error)
	Close() error
}
