package exchange

import (
	"context"
	"github.com/alex-infra/spreadwatch/internal/models"
)

type Client interface {
	Name() string
	Subscribe(ctx context.Context, symbols []string) (<-chan models.OrderBook, error)
	Close() error
}
