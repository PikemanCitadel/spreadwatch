package exchange

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"strconv"
	"strings"

	"github.com/alex-infra/spreadwatch/internal/models"
	"github.com/gorilla/websocket"
)

type OKXClient struct {
	conn *websocket.Conn
}

type okxResp struct {
	Arg  map[string]string `json:"arg"` 
	Data []okxData         `json:"data"` 
}

type okxData struct {
	Asks [][]string `json:"asks"` 
	Bids [][]string `json:"bids"` 
	InstId string   `json:"instId"` 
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

	for _, s := range symbols {
		inst := strings.ToUpper(s)
		// okx wants - instead of nothing or /
		if !strings.Contains(inst, "-") {
			inst = inst[:3] + "-" + inst[3:]
		}
		sub := map[string]interface{}{
			"op": "subscribe",
			"args": []map[string]string{
				{"channel": "books", "instId": inst},
			},
		}
		if err := o.conn.WriteJSON(sub); err != nil {
			return nil, err
		}
	}

	ch := make(chan models.OrderBook, 100)
	go o.readLoop(ch)
	return ch, nil
}

func (o *OKXClient) readLoop(ch chan models.OrderBook) {
	defer o.conn.Close()
	for {
		_, msg, err := o.conn.ReadMessage()
		if err != nil {
			return
		}

		var resp okxResp
		if err := json.Unmarshal(msg, &resp); err != nil {
			continue
		}

		if len(resp.Data) == 0 {
			continue
		}

		d := resp.Data[0]
		book := models.OrderBook{
			Exchange: "okx",
			Symbol:   d.InstId,
		}

		if len(d.Bids) > 0 {
			book.Bid, _ = strconv.ParseFloat(d.Bids[0][0], 64)
		}
		if len(d.Asks) > 0 {
			book.Ask, _ = strconv.ParseFloat(d.Asks[0][0], 64)
		}

		ch <- book
	}
}
