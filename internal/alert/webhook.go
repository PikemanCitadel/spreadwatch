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

