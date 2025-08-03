# spreadwatch

Simple tool to monitor price differences between exchanges. I got tired of manually checking where the liquidity is, so I hacked this together. It connects to websockets, aggregates the top of the book, and screams if the spread exceeds your threshold.

## usage

Just run it with a config file:

```bash
go build -o spreadwatch .
./spreadwatch -config config.json
```

It currently supports Binance and Kraken. I'll add Coinbase when I have a free weekend.

## config

```json
{
  "pairs": ["BTC/USDT", "ETH/USDT"],
  "threshold_pct": 0.15,
  "poll_interval_ms": 500
}
```

## todo

- handle websocket reconnects better (currently just kills the process)
- add telegram alerts
- fix the race in aggregator.go when closing channels
