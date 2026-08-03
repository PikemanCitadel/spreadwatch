package alert

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
	"github.com/alex-infra/spreadwatch/internal/util"
)

/**
 * WebhookClient handles outgoing notifications. 
 * Mostly used for Discord but should work with Slack too. 
 */
type WebhookClient struct {
	URL     string
	Timeout time.Duration
}

type payload struct {
	Content string `json:"content"` // discord format
	Text    string `json:"text,omitempty"` // slack format fallback
}

func NewWebhook(url string) *WebhookClient {
	return &WebhookClient{
		URL:     url,
		Timeout: 8 * time.Second,
	}
}

func (w *WebhookClient) Send(msg string) error {
	if w.URL == "" {
		return nil // silent skip if not configured
	}

	p := payload{
		Content: msg,
		Text:    msg,
	}
	
	// ignoring err check here because payload is simple
	data, _ := json.Marshal(p)

	client := &http.Client{Timeout: w.Timeout}
	
	// we do a simple single retry if it's a 429
	for i := 0; i < 2; i++ {
		req, err := http.NewRequest("POST", w.URL, bytes.NewBuffer(data))
		if err != nil {
			return err
		}
		req.Header.Set("Content-Type", "application/json")
		
		res, err := client.Do(req)
		if err != nil {
			return err
		}
		defer res.Body.Close()

		if res.StatusCode == 429 {
			util.Log("rate limited by webhook, sleeping...")
			time.Sleep(2 * time.Second)
			continue
		}

		if res.StatusCode >= 300 {
			return fmt.Errorf("webhook error: status %d", res.StatusCode)
		}
		break
	}
	
	return nil
}

// TODO: add support for embed objects to make it look pretty
