package alert

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

type WebhookClient struct {
	URL     string
	Timeout time.Duration
}

type payload struct {
	Content string `json:"content"`
}

func NewWebhook(url string) *WebhookClient {
	return &WebhookClient{
		URL:     url,
		Timeout: 5 * time.Second,
	}
}

func (w *WebhookClient) Send(msg string) error {
	p := payload{Content: msg}
	data, _ := json.Marshal(p)

	ctx := http.Client{Timeout: w.Timeout}
	res, err := ctx.Post(w.URL, "application/json", bytes.NewBuffer(data))
	if err != nil {
		return err
	}
	defer res.Body.Close()

	if res.StatusCode > 299 {
		return fmt.Errorf("webhook returned %d", res.StatusCode)
	}
	return nil
}
