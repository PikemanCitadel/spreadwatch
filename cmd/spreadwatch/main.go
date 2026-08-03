package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/alex-infra/spreadwatch/internal/config"
	"github.com/alex-infra/spreadwatch/internal/engine"
	"github.com/alex-infra/spreadwatch/internal/util"
)

func main() {
	confPath := flag.String("c", "config.yaml", "path to config")
	verbose := flag.Bool("v", false, "noisy logs")
	flag.Parse()

	cfg, err := config.Load(*confPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "config error: %v\n", err)
		os.Exit(1)
	}

	logger := util.NewLogger(*verbose)
	
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// TODO: pass logger to engine, it's currently hardcoded to stdlog
	e := engine.New(cfg)

	go func() {
		if err := e.Run(ctx); err != nil {
			log.Printf("engine crash: %v", err)
			cancel()
		}
	}()

	// fmt.Printf("debug: started with threshold %f\n", cfg.Threshold)

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)

	select {
	case <-sigChan:
		logger.Info("received signal, stopping...")
	case <-ctx.Done():
		logger.Info("context cancelled")
	}

	cancel()
	// wait a bit for ws to close properly
	e.Wait()
	logger.Info("bye")
}
