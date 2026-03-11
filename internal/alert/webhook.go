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

