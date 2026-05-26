package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/spf13/cobra"
	"go.uber.org/zap"
)

var (
	verbose bool
	pairs   []string
	log     *zap.Logger
)

func init() {
	// default to btc if they don't provide anything
	rootCmd.Flags().StringSliceVarP(&pairs, "pair", "p", []string{"BTC-USDT"}, "pairs to track (can repeat)")
	rootCmd.Flags().BoolVarP(&verbose, "verbose", "v", false, "show more logs")
}

var rootCmd = &cobra.Command{
	Use:   "spread-watch",
	Short: "watch bid/ask spreads across exchanges",
	Run: func(cmd *cobra.Command, args []string) {
		var err error
		if verbose {
			log, _ = zap.NewDevelopment()
		} else {
			log, _ = zap.NewProduction()
		}
		defer log.Sync()

		ctx, cancel := context.WithCancel(context.Background())

		sigChan := make(chan os.Signal, 1)
		signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)

		go func() {
			<-sigChan
			fmt.Println("\nreceived interrupt, cleaning up...")
			cancel()
		}()

		// TODO: actually spawn the watchers here
		// log.Info("starting watchers", zap.Strings("pairs", pairs))

		// fmt.Printf("DEBUG: pairs %v\n", pairs)

		<-ctx.Done()
	},
}

/**
 * entry point for the tool.
 * we use context to kill all websocket workers at once when user hits ctrl+c.
 */
func main() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}
