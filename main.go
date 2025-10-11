package main

import (
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"flag"
)

func main() {
	symbol := flag.String("s", "BTC-USDT", "trading pair")
	flag.Parse()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)

	fmt.Printf("starting tracker for %s...\n", *symbol)

	<-stop
	fmt.Println("shutting down")
}
