package exchange

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"

	"github.com/alex-infra/spreadwatch/internal/models"
	"github.com/gorilla/websocket"
)

type OKXClient struct {
	conn *websocket.Conn
}

func NewOKXClient() *OKXClient {
	return &OKXClient{}
}

