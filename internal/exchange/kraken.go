package exchange

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
)

type KrakenClient struct {
	client *http.Client
}

func NewKraken() *KrakenClient {
	return &KrakenClient{client: &http.Client{}}
}

func (k *KrakenClient) GetPair(symbol string) (float64, float64, error) {
	resp, err := k.client.Get("https://api.kraken.com/0/public/Ticker?pair=" + symbol)
	if err != nil {
		return 0, 0, err
	}
	defer resp.Body.Close()

	var r struct {
		Result map[string]struct {
			A []string `json:"a"` // ask
			B []string `json:"b"` // bid
		} `json:"result"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&r); err != nil {
		return 0, 0, err
	}

	for _, v := range r.Result {
		ask, _ := strconv.ParseFloat(v.A[0], 64)
		bid, _ := strconv.ParseFloat(v.B[0], 64)
		return bid, ask, nil
	}

	return 0, 0, fmt.Errorf("no data for %s", symbol)
}
