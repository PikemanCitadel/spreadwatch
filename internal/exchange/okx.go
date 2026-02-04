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

func (o *OKXClient) Subscribe(ctx context.Context, symbols []string) (chan models.OrderBook, error) {
	u := url.URL{Scheme: "wss", Host: "ws.okx.com:8443", Path: "/ws/v5/public"}
	c, _, err := websocket.DefaultDialer.Dial(u.String(), nil)
	if err != nil {
		return nil, err
	}
	o.conn = c

	ch := make(chan models.OrderBook, 100)
	go o.readLoop(ch)
	return ch, nil
}

func (o *OKXClient) readLoop(ch chan models.OrderBook) {
	defer close(ch)
	for {
		_, msg, err := o.conn.ReadMessage()
		if err != nil {
			return
		}
		// TODO: parse okx specific v5 format
		fmt.Println(string(msg))
	}
}
