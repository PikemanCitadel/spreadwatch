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

