# spreadwatch

I got tired of missing arb opportunities because I didn't have a screen open. This tool connects to multiple exchanges via websockets, tracks the top of the book, and yells at you (via webhook/slack) when the spread hits your threshold.

It's meant to run as a background daemon. No UI, just logs and alerts.

## usage

1. Copy `config.example.yaml` to `config.yaml`.
2. Add your exchange pairs and threshold percentages.
3. Run it:

```bash
go build -o spreadwatch ./cmd/spreadwatch
./spreadwatch -config config.yaml
```

## status

- [x] binance/bybit/okx support
- [x] basic spread calc
- [x] discord/slack webhooks
- [ ] proper reconnection logic for okx (they drop connections randomly)
- [ ] support for futures vs spot spreads

I use this daily, but the code is a bit messy in the engine part. PRs welcome if you find a bug in the math.
